package codec

import (
	"github.com/go-videodsp/kernels/mc"

	"github.com/go-avkit/vpx/internal/pixel"
	"github.com/go-avkit/vpx/internal/vp9/tables"
	"github.com/go-avkit/vpx/internal/vpx/buffers"
)

// vp9ConvolveUnscaled predicts a w x h block of an unscaled reference the way libvpx's
// sf->predict[subpel_x != 0][subpel_y != 0][avg] does: it picks the kernel from the two
// fractional-position flags and the average flag, and calls it once.
//
// src[srcOffset] is the sample at the block position (whole-pel part of the vector applied);
// the kernels take the position of the first tap, so the offset is moved back 3 columns for a
// horizontal pass and 3 rows for a vertical one. Each kernel proves its own window once, before
// touching dst, and panics when it does not fit, so a caller that cannot prove the window itself
// gets false instead: the offset must not precede the plane.
//
// The 2-D forms run a horizontal pass into a stack block, then the vertical pass, with the
// average (dst + res + 1) >> 1 applied in that second pass: a compound 2-D prediction is two
// passes, not three.
func vp9ConvolveUnscaled(
	dst []byte, dstStride int, src []byte, srcStride, srcOffset int,
	subpelX, subpelY int, filter *[tables.SubpelShifts][tables.SubpelTaps]int16,
	w, h int, avg bool,
) bool {
	offX, offY := 0, 0
	if subpelX != 0 {
		offX = tables.SubpelTaps/2 - 1
	}
	if subpelY != 0 {
		offY = tables.SubpelTaps/2 - 1
	}
	off := srcOffset - offX - offY*srcStride
	if off < 0 || srcStride < 0 || w <= 0 || h <= 0 {
		return false
	}
	switch {
	case subpelX == 0 && subpelY == 0:
		if srcOffset >= len(src) || dstStride < w {
			return false
		}
		if avg {
			buffers.AveragePlaneInto(dst, dstStride, src[srcOffset:], srcStride, w, h)
		} else {
			pixel.CopyBlock(src[srcOffset:], srcStride, dst, dstStride, w, h)
		}
	case subpelY == 0:
		if avg {
			mc.VP9Convolve8AvgH(dst, dstStride, src, off, srcStride, &filter[subpelX], w, h)
		} else {
			mc.VP9Convolve8H(dst, dstStride, src, off, srcStride, &filter[subpelX], w, h)
		}
	case subpelX == 0:
		if avg {
			mc.VP9Convolve8AvgV(dst, dstStride, src, off, srcStride, &filter[subpelY], w, h)
		} else {
			mc.VP9Convolve8V(dst, dstStride, src, off, srcStride, &filter[subpelY], w, h)
		}
	default:
		if avg {
			mc.VP9Convolve8Avg(dst, dstStride, src, off, srcStride, &filter[subpelX], &filter[subpelY], w, h)
		} else {
			mc.VP9Convolve8(dst, dstStride, src, off, srcStride, &filter[subpelX], &filter[subpelY], w, h)
		}
	}
	return true
}
