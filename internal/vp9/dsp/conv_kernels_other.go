//go:build !amd64

package dsp

// Without the AVX2 kernels the callers keep the paths they had before.

func convKernelH(src []byte, ss int, dst []byte, ds int, taps *[8]int16, off, w, h int) bool {
	return false
}
func convKernelV(src []byte, ss int, dst []byte, ds int, taps *[8]int16, off, w, h int) bool {
	return false
}
func convKernelAvgH(src []byte, ss int, dst []byte, ds int, taps *[8]int16, off, w, h int) bool {
	return false
}
func convKernelAvgV(src []byte, ss int, dst []byte, ds int, taps *[8]int16, off, w, h int) bool {
	return false
}
