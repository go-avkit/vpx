//go:build amd64

package dsp

import (
	"github.com/go-videodsp/kernels/cpu"
	"github.com/go-videodsp/kernels/mc"
)

// The step-16 8-tap convolutions of go-videodsp/kernels (AVX2). Each reports
// whether it ran; false sends the caller to the paths it had before. src[off]
// is the first-tap sample of the first output. The kernels take the widths 4,
// 8, 16 and the multiples of 32, and the filters they can prove exact (not the
// full-sample row, whose 128 does not fit a signed byte).

func convKernelWidth(w int) bool { return w == 4 || w == 8 || w == 16 || (w > 0 && w%32 == 0) }

func convKernelH(src []byte, ss int, dst []byte, ds int, taps *[8]int16, off, w, h int) bool {
	if !cpu.HasAVX2 || !convKernelWidth(w) || taps[3] == 128 {
		return false
	}
	mc.VP9Convolve8H(dst, ds, src, off, ss, taps, w, h)
	return true
}

func convKernelV(src []byte, ss int, dst []byte, ds int, taps *[8]int16, off, w, h int) bool {
	if !cpu.HasAVX2 || !convKernelWidth(w) || taps[3] == 128 {
		return false
	}
	mc.VP9Convolve8V(dst, ds, src, off, ss, taps, w, h)
	return true
}

func convKernelAvgH(src []byte, ss int, dst []byte, ds int, taps *[8]int16, off, w, h int) bool {
	if !cpu.HasAVX2 || !convKernelWidth(w) || taps[3] == 128 {
		return false
	}
	mc.VP9Convolve8AvgH(dst, ds, src, off, ss, taps, w, h)
	return true
}

func convKernelAvgV(src []byte, ss int, dst []byte, ds int, taps *[8]int16, off, w, h int) bool {
	if !cpu.HasAVX2 || !convKernelWidth(w) || taps[3] == 128 {
		return false
	}
	mc.VP9Convolve8AvgV(dst, ds, src, off, ss, taps, w, h)
	return true
}
