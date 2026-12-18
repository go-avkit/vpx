package codec

import (
	"github.com/go-videodsp/kernels/mc"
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
	if w <= 0 || h <= 0 || w > vp9ConvMaxW || h > vp9ConvMaxW ||
		uint(filter) > mc.VP9FilterBilinear || uint(subpelX) > 15 || uint(subpelY) > 15 ||
		uint(srcStride) >= 1<<20 || uint(dstStride) >= 1<<20 || dstStride < w {
		return false
	}
	// The window is proved here, once, in plain arithmetic that cannot wrap (w, h <= 64 and
	// both strides under 2^20, so every product is under 2^27; the right-hand sides are
	// compared against len - 1 - offset, never added to the offset).
	rowsBefore, rowsAfter, colsBefore, colsAfter := 0, 0, 0, 0
	if subpelY != 0 {
		rowsBefore, rowsAfter = 3, 4
	}
	if subpelX != 0 {
		colsBefore, colsAfter = 3, 4
	}
	if srcOffset < 0 || srcOffset >= len(src) ||
		srcOffset < rowsBefore*srcStride+colsBefore ||
		(h-1+rowsAfter)*srcStride+(w-1+colsAfter) > len(src)-1-srcOffset ||
		(h-1)*dstStride+w > len(dst) {
		return false
	}
	// The footprint is proved: the trusted kernel entry does the dispatch and nothing else.
	mc.VP9Convolve8Trusted(&dst[0], dstStride, &src[srcOffset], srcStride, scratch, filter, subpelX, subpelY, w, h, avg)
	return true
}
