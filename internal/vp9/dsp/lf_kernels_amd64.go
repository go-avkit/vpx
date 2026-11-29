//go:build amd64

package dsp

import (
	"github.com/go-videodsp/kernels/cpu"
	"github.com/go-videodsp/kernels/lf"
)

// The sixteen-line loop filters of go-videodsp/kernels (AVX2). Each reports
// whether it ran; false sends the caller to the paths it had before.

func lfKernelH4Dual(plane []uint8, s, pitch int, b0, l0, h0, b1, l1, h1 uint8) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP9LpfH4Dual(plane, s, pitch, b0, l0, h0, b1, l1, h1)
	return true
}

func lfKernelV4Dual(plane []uint8, s, pitch int, b0, l0, h0, b1, l1, h1 uint8) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP9LpfV4Dual(plane, s, pitch, b0, l0, h0, b1, l1, h1)
	return true
}

func lfKernelH8Dual(plane []uint8, s, pitch int, b0, l0, h0, b1, l1, h1 uint8) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP9LpfH8Dual(plane, s, pitch, b0, l0, h0, b1, l1, h1)
	return true
}

func lfKernelV8Dual(plane []uint8, s, pitch int, b0, l0, h0, b1, l1, h1 uint8) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP9LpfV8Dual(plane, s, pitch, b0, l0, h0, b1, l1, h1)
	return true
}

func lfKernelH16Dual(plane []uint8, s, pitch int, b, l, h uint8) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP9LpfH16Dual(plane, s, pitch, b, l, h)
	return true
}

func lfKernelV16Dual(plane []uint8, s, pitch int, b, l, h uint8) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP9LpfV16Dual(plane, s, pitch, b, l, h)
	return true
}
