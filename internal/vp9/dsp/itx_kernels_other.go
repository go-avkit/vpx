//go:build !amd64

package dsp

// Without the AVX2 kernels the caller keeps the path it had before.
func itxKernel(input []int16, dst []byte, stride, n, rows, tx int) bool { return false }
