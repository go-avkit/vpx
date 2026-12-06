package codec

import (
	"github.com/go-videodsp/kernels/mc"

	"github.com/go-avkit/vpx/internal/pixel"
	"github.com/go-avkit/vpx/internal/vp9/tables"
	"github.com/go-avkit/vpx/internal/vpx/buffers"
)

const (
	vp9ConvMaxW    = 64
	vp9ConvTmpSize = vp9ConvMaxW * (vp9ConvMaxW + 7) // the 2-D intermediate: h+7 rows of w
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
// The 2-D forms run a horizontal pass into tmp (the decoder's convTmp), then the vertical pass, with the
// average (dst + res + 1) >> 1 applied in that second pass: a compound 2-D prediction is two
// passes, not three.
func vp9ConvolveUnscaledTmp(
	dst []byte, dstStride int, src []byte, srcStride, srcOffset int,
	subpelX, subpelY int, filter *[tables.SubpelShifts][tables.SubpelTaps]int16,
	w, h int, avg bool, tmp *[vp9ConvTmpSize]byte,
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
		// mc.VP9Convolve8 keeps its intermediate block in a 64 x 71 stack array that Go
		// zeroes on every call (4544 bytes, about 8 % of the 1-tile clip in perf annotate:
		// one rep stos). Two exported passes through a block the decoder owns and never
		// clears give the same pixels (libvpx's convolve: 8-bit rounded horizontal rows
		// -3..h+4, then the vertical pass) for one more bounds proof.
		if w > vp9ConvMaxW || h > vp9ConvMaxW {
			return false
		}
		rows := h + tables.SubpelTaps - 1
		t := tmp[:rows*w]
		mc.VP9Convolve8H(t, w, src, off, srcStride, &filter[subpelX], w, rows)
		if avg {
			mc.VP9Convolve8AvgV(dst, dstStride, t, 0, w, &filter[subpelY], w, h)
		} else {
			mc.VP9Convolve8V(dst, dstStride, t, 0, w, &filter[subpelY], w, h)
		}
	}
	return true
}
