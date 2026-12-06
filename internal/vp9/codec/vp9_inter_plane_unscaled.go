package codec

import (
	vp9dec "github.com/go-avkit/vpx/internal/vp9/decoder"
	"github.com/go-avkit/vpx/internal/vp9/tables"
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
		}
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
	// A whole-pel vector reaches vpx_convolve_copy through the dispatcher (key 0), as in libvpx.
	dstOff := y0*dstStride + x0
	vp9dec.InterPredictorWithScratch(src, srcStride, dst[dstOff:], dstStride,
		subpelX, subpelY, tables.FilterKernels[filterIdx],
		vp9dec.SubpelShifts, vp9dec.SubpelShifts, bw, bh, 0, srcOffset, &d.convolveScratch)
	return true
}
