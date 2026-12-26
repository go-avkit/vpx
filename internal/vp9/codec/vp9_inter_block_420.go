package codec

import (
	"github.com/go-avkit/vpx/internal/vp9/common"
	vp9dec "github.com/go-avkit/vpx/internal/vp9/decoder"
	"github.com/go-videodsp/kernels/mc"
)

// vp9Window420 is the geometry of one prediction: where the block starts in the destination and
// in the reference, its size and the sub-pixel phase of its vector.
type vp9Window420 struct {
	dst, src       int
	bw, bh         int
	phaseX, phaseY int
}

// vp9VisibleWindow computes the window of a bw x bh block at (x0, y0) moved by the 1/16-pel vector
// (mvRow, mvCol), and proves it: with the three samples before and the four after it that an 8-tap
// filter reads, the source lies inside the srcW x srcH visible plane; that plane lies inside srcLen
// bytes; and the destination rows, whole, lie inside dstLen bytes. The taps are counted on both axes
// whatever the phases are, so a whole-pel block at an edge is refused although it would fit. The
// strides are bounded first, so that the 64-bit products cannot wrap.
func vp9VisibleWindow(x0, y0, bw, bh, mvRow, mvCol, dstStride, dstLen, srcStride, srcLen, srcW, srcH int,
) (w vp9Window420, ok bool) {
	const before, after = vp9dec.VP9InterpExtend - 1, vp9dec.VP9InterpExtend
	srcX := x0 + mvCol>>vp9dec.SubpelBitsConst
	srcY := y0 + mvRow>>vp9dec.SubpelBitsConst
	if x0 < 0 || y0 < 0 || srcX < before || srcY < before ||
		srcX+bw+after > srcW || srcY+bh+after > srcH ||
		uint(dstStride) >= 1<<20 || uint(srcStride) >= 1<<20 ||
		x0+bw > dstStride || srcW > srcStride ||
		uint64(y0+bh)*uint64(dstStride) > uint64(dstLen) ||
		uint64(srcH-1)*uint64(srcStride)+uint64(srcW) > uint64(srcLen) {
		return w, false
	}
	return vp9Window420{
		dst: y0*dstStride + x0, src: srcY*srcStride + srcX, bw: bw, bh: bh,
		phaseX: mvCol & (vp9dec.SubpelShifts - 1), phaseY: mvRow & (vp9dec.SubpelShifts - 1),
	}, true
}

// vp9PredictBlock420 predicts the three planes of a single-reference, unscaled, at least 8x8 inter
// block of a 4:2:0 frame whose windows, filter taps included, lie inside the visible reference. U
// and V have the same geometry, so it is computed and proved once for both, as
// dec_build_inter_predictors_sb of libvpx v1.17.0 (vp9/decoder/vp9_decodeframe.c) has it inlined
// into its loop over the planes.
//
// It returns false with nothing written when the block is not one of those: another subsampling, a
// filter out of the table, U and V of different strides, a window that leaves the frame or a buffer
// too short. The caller then runs its loop over the planes, which handles or refuses all of these.
// The caller has checked that ref is valid, 8-bit and the size of the frame.
func (d *VP9Decoder) vp9PredictBlock420(ref *vp9ReferenceFrame, mi *vp9dec.NeighborMi,
	miRow, miCol int, bsize common.BlockSize,
) bool {
	out, img := &d.lastFrame, &ref.img
	if vp9PhaseStatsEnabled || // the loop over the planes keeps the counters
		mi.InterpFilter >= uint8(vp9dec.InterpSwitchable) ||
		bsize < common.Block8x8 || bsize >= common.BlockSizes ||
		d.planes[0].SubsamplingX|d.planes[0].SubsamplingY != 0 ||
		d.planes[1].SubsamplingX&d.planes[1].SubsamplingY&
			d.planes[2].SubsamplingX&d.planes[2].SubsamplingY != 1 ||
		out.UStride != out.VStride || img.UStride != img.VStride {
		return false
	}
	x0, y0 := miCol*common.MiSize, miRow*common.MiSize
	bw := int(common.Num4x4BlocksWideLookup[bsize]) * 4
	bh := int(common.Num4x4BlocksHighLookup[bsize]) * 4
	// A vector counts 1/8 luma pixels, that is 1/16 chroma pixels.
	mvRow, mvCol := int(mi.Mv[0].Row), int(mi.Mv[0].Col)
	y, ok := vp9VisibleWindow(x0, y0, bw, bh, mvRow*2, mvCol*2,
		out.YStride, len(d.frameY), img.YStride, len(img.Y), img.Width, img.Height)
	if !ok {
		return false
	}
	uv, ok := vp9VisibleWindow(x0>>1, y0>>1, bw>>1, bh>>1, mvRow, mvCol,
		out.UStride, min(len(d.frameU), len(d.frameV)), img.UStride, min(len(img.U), len(img.V)),
		(img.Width+1)>>1, (img.Height+1)>>1)
	if !ok {
		return false
	}
	filter := int(mi.InterpFilter)
	mc.VP9Convolve8Direct(&d.frameY[y.dst], out.YStride, &img.Y[y.src], img.YStride,
		&d.convScratch2D, filter, y.phaseX, y.phaseY, y.bw, y.bh, false)
	mc.VP9Convolve8Direct(&d.frameU[uv.dst], out.UStride, &img.U[uv.src], img.UStride,
		&d.convScratch2D, filter, uv.phaseX, uv.phaseY, uv.bw, uv.bh, false)
	mc.VP9Convolve8Direct(&d.frameV[uv.dst], out.UStride, &img.V[uv.src], img.UStride,
		&d.convScratch2D, filter, uv.phaseX, uv.phaseY, uv.bw, uv.bh, false)
	return true
}
