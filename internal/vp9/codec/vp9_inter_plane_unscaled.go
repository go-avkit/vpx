package codec

import (
	vp9dec "github.com/go-avkit/vpx/internal/vp9/decoder"
	"github.com/go-videodsp/kernels/mc"
)

// vp9SourceWindowFits reports whether the w x h block whose top-left pixel is at column srcX and
// offset srcOffset of a plane of stride srcStride and length srcLen lies wholly inside that plane,
// without wrapping into the next row. libvpx skips build_mc_border for a whole-pel vector on a frame
// whose size is a multiple of 8, because its reference always has a replicated 80-pixel border; a
// reference without one (an external image) does not, and a block past the crop edge would read out
// of range. Both inter-plane predictors test it so that case takes the edge-replicating path, whose
// pixels are those libvpx's border holds.
func vp9SourceWindowFits(srcX, srcOffset, srcStride, srcLen, w, h int) bool {
	if srcX < 0 || w < 0 || h < 1 || srcStride < w || srcX > srcStride-w || srcOffset < 0 || srcLen < w {
		return false
	}
	// (h-1)*srcStride must not wrap: any value above srcLen cannot fit anyway.
	if h > 1 && srcStride > srcLen/(h-1) {
		return false
	}
	return srcOffset <= srcLen-w-(h-1)*srcStride
}

// vp9PredictPlaneUnscaled predicts one plane of a single-reference, unscaled, at least 8x8 inter
// block. It is dec_build_inter_predictors of libvpx v1.17.0
// (vp9/decoder/vp9_decodeframe.c) for is_scaled == 0, ref == 0, x == y == 0, w == bw, h == bh:
//
//   - there is no per-plane parameter block, only the values the unscaled path reads;
//   - the vector is not clamped: libvpx clamps (clamp_mv_to_umv_border_sb) only when the
//     reference is scaled, and scaled_mv is mv * (1 << (1 - subsampling)). A block pushed past the
//     border reads replicated edge pixels either way;
//   - dstRows and srcRows are not computed: the caller has proved (y0+bh)*dstStride <= len(dst)
//     and (y0+1)*srcStride <= len(src), which is all the checks they fed;
//   - the block's footprint is proved here once and the kernel is called without further checks;
//     a destination or source too small for it, dstStride < bw, or a stride of 1<<20 or more is
//     refused;
//   - PRECONDITION, not tested here: 1 <= bw, bh <= 64. The kernel is unchecked and its 2-D
//     pass filters through a scratch block of mc.VP9ConvScratch bytes, sized for 64x64, the
//     largest VP9 block. The one caller derives bw and bh from a block size below
//     vp9dec.BlockSizes; a new caller must hold the same bound;
//   - the reference's border description (vp9ReferencePlaneBorder) is read only when the source
//     window leaves the frame, as build_mc_border is only reached then.
func (d *VP9Decoder) vp9PredictPlaneUnscaled(
	ref *vp9ReferenceFrame, plane int, mi *vp9dec.NeighborMi, pd *vp9dec.MacroblockdPlane,
	dst []byte, dstStride int, src []byte, srcStride int,
	x0, y0, bw, bh, srcWidth, srcHeight int, mv vp9dec.MV,
) bool {
	if vp9PhaseStatsEnabled {
		d.vp9PhaseIncInterPredictPlane()
	}
	filterIdx := int(mi.InterpFilter)
	if filterIdx >= int(vp9dec.InterpSwitchable) {
		d.markVP9Unsupported()
		return true
	}
	// The block itself must start inside the plane; the edge handling below only repairs the part of
	// its window that leaves the frame.
	if x0 < 0 || y0 < 0 || y0*srcStride+x0 >= len(src) {
		return false
	}
	mvCol := int(mv.Col) << uint(1-int(pd.SubsamplingX))
	mvRow := int(mv.Row) << uint(1-int(pd.SubsamplingY))
	subpelX := mvCol & (vp9dec.SubpelShifts - 1)
	subpelY := mvRow & (vp9dec.SubpelShifts - 1)
	srcX := x0 + mvCol>>vp9dec.SubpelBitsConst
	srcY := y0 + mvRow>>vp9dec.SubpelBitsConst
	srcOffset := srcY*srcStride + srcX
	// visible records that the window and its taps lie inside the visible frame, which the frame
	// plane itself must then hold.
	visible := false
	if mvCol != 0 || mvRow != 0 || (srcWidth&0x7) != 0 || (srcHeight&0x7) != 0 ||
		!vp9SourceWindowFits(srcX, srcOffset, srcStride, len(src), bw, bh) {
		x1 := srcX + bw
		y1 := srcY + bh
		extX0, extY0 := srcX, srcY
		xPad, yPad := 0, 0
		if subpelX != 0 {
			extX0 -= vp9dec.VP9InterpExtend - 1
			x1 += vp9dec.VP9InterpExtend
			xPad = 1
		}
		if subpelY != 0 {
			extY0 -= vp9dec.VP9InterpExtend - 1
			y1 += vp9dec.VP9InterpExtend
			yPad = 1
		}
		if extX0 < 0 || extX0 > srcWidth-1 || x1 < 0 || x1 > srcWidth-1 ||
			extY0 < 0 || extY0 > srcHeight-1 || y1 < 0 || y1 > srcHeight-1 {
			srcFull, srcOrigin, srcBorderX, srcBorderY := vp9ReferencePlaneBorder(ref, plane)
			if len(srcFull) > 0 &&
				extX0 >= -srcBorderX && x1 < srcWidth+srcBorderX &&
				extY0 >= -srcBorderY && y1 < srcHeight+srcBorderY &&
				srcOrigin+extY0*srcStride+extX0 >= 0 &&
				srcOrigin+y1*srcStride+x1 < len(srcFull) {
				src = srcFull
				srcOffset = srcOrigin + srcY*srcStride + srcX
			} else {
				extW := x1 - extX0 + 1
				extH := y1 - extY0 + 1
				if extW <= 0 || extH <= 0 {
					return false
				}
				borderOffset := yPad*(vp9dec.VP9InterpExtend-1)*extW +
					xPad*(vp9dec.VP9InterpExtend-1)
				src, srcStride, srcOffset = d.vp9ExtendInterPredictSource(
					src, srcStride, srcWidth, srcHeight, extX0, extY0, extW, extH,
					borderOffset)
			}
		} else {
			visible = true
		}
	}
	// The kernel is called without checks, so the block's footprint is proved here. The source
	// window is held, according to the branch taken: a whole-pel one by vp9SourceWindowFits, one
	// that leaves the frame by the border test or by the size of the extended copy, and one inside
	// the frame by the frame plane holding it, tested below with the destination. The strides are
	// bounded first, so that the 64-bit products cannot wrap.
	if uint(srcStride) >= 1<<20 || uint(dstStride) >= 1<<20 || dstStride < bw ||
		uint64(y0+bh-1)*uint64(dstStride)+uint64(x0+bw) > uint64(len(dst)) ||
		visible && uint64(srcHeight-1)*uint64(srcStride)+uint64(srcWidth) > uint64(len(src)) {
		return false
	}
	if srcOffset < 0 || srcOffset >= len(src) {
		return false
	}
	if vp9PhaseStatsEnabled {
		key := 0
		if subpelX != 0 {
			key |= 4
		}
		if subpelY != 0 {
			key |= 2
		}
		d.vp9PhaseCountInterPredictor(key)
	}
	// One kernel per prediction, chosen by (subpelX != 0, subpelY != 0) as libvpx's
	// sf->predict[][][0]; a whole-pel vector is a copy.
	mc.VP9Convolve8Direct(&dst[y0*dstStride+x0], dstStride, &src[srcOffset], srcStride,
		&d.convScratch2D, filterIdx, subpelX, subpelY, bw, bh, false)
	return true
}
