package codec

import (
	"github.com/go-videodsp/kernels/mc"

	"github.com/go-avkit/vpx/internal/vp9/tables"
)

const (
	vp9ConvMaxW        = 64
	vp9ConvScratchSize = mc.VP9ConvScratch // the 2-D intermediate: 64 x 71
)

// vp9ConvolveUnscaledTmp predicts a w x h block of an unscaled reference the way libvpx's
// sf->predict[subpel_x != 0][subpel_y != 0][avg] does: it picks the kernel from the two
// fractional-position flags and the average flag, and calls it once.
//
// src[srcOffset] is the sample at the block position (whole-pel part of the vector applied);
// the kernels take the position of the first tap, so the offset is moved back 3 columns for a
// horizontal pass and 3 rows for a vertical one. Each kernel proves its own window once, before
// touching dst, and panics when it does not fit, so a caller that cannot prove the window itself
// gets false instead: the offset must not precede the plane.
//
// filter is the libvpx interpolation filter index (0 regular, 1 smooth, 2 sharp, 3 bilinear), the
// order of mc.VP9Filter*. The 2-D forms run a horizontal pass into scratch (the decoder's
// convScratch), then the vertical pass, with the average (dst + res + 1) >> 1 applied in that
// second pass: a compound 2-D prediction is two passes, not three.
func vp9ConvolveUnscaledTmp(
	dst []byte, dstStride int, src []byte, srcStride, srcOffset int,
	subpelX, subpelY int, filter int,
	w, h int, avg bool, scratch *[vp9ConvScratchSize]byte,
) bool {
	offX, offY := 0, 0
	if subpelX != 0 {
		offX = tables.SubpelTaps/2 - 1
	}
	if subpelY != 0 {
		offY = tables.SubpelTaps/2 - 1
	}
	if srcOffset-offX-offY*srcStride < 0 || srcStride < 0 || w <= 0 || h <= 0 ||
		filter < 0 || filter > mc.VP9FilterBilinear || subpelX < 0 || subpelX > 15 || subpelY < 0 || subpelY > 15 {
		return false
	}
	if subpelX == 0 && subpelY == 0 && (srcOffset >= len(src) || dstStride < w) {
		return false
	}
	if subpelX != 0 && subpelY != 0 && (w > vp9ConvMaxW || h > vp9ConvMaxW) {
		return false // the 2-D intermediate holds 64 x 71
	}
	// One kernel entry: one bounds proof for the window, the taps by index, the 2-D
	// intermediate in the decoder's block (never cleared).
	mc.VP9Convolve8Into(dst, dstStride, src, srcOffset, srcStride, scratch, filter, subpelX, subpelY, w, h, avg)
	return true
}
