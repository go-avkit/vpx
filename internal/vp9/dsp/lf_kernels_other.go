//go:build !amd64

package dsp

// Without the AVX2 kernels the callers keep the paths they had before.

func lfKernelH4Dual(plane []uint8, s, pitch int, b0, l0, h0, b1, l1, h1 uint8) bool { return false }
func lfKernelV4Dual(plane []uint8, s, pitch int, b0, l0, h0, b1, l1, h1 uint8) bool { return false }
func lfKernelH8Dual(plane []uint8, s, pitch int, b0, l0, h0, b1, l1, h1 uint8) bool { return false }
func lfKernelV8Dual(plane []uint8, s, pitch int, b0, l0, h0, b1, l1, h1 uint8) bool { return false }
func lfKernelH16Dual(plane []uint8, s, pitch int, b, l, h uint8) bool               { return false }
func lfKernelV16Dual(plane []uint8, s, pitch int, b, l, h uint8) bool               { return false }

func lfKernelH4(plane []uint8, s, pitch int, b, l, h uint8) bool  { return false }
func lfKernelV4(plane []uint8, s, pitch int, b, l, h uint8) bool  { return false }
func lfKernelH8(plane []uint8, s, pitch int, b, l, h uint8) bool  { return false }
func lfKernelV8(plane []uint8, s, pitch int, b, l, h uint8) bool  { return false }
func lfKernelH16(plane []uint8, s, pitch int, b, l, h uint8) bool { return false }
func lfKernelV16(plane []uint8, s, pitch int, b, l, h uint8) bool { return false }
