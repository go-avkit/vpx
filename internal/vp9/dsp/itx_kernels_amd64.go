//go:build amd64

package dsp

import "github.com/go-videodsp/kernels/itx"

// The VP9 inverse transform and add of go-videodsp/kernels (AVX2, 16-bit lanes,
// generated from libvpx's inv_txfm.c). It reports whether it ran; false sends
// the caller to the path it had before. rows is the number of leading
// coefficient rows the eob tier of the block leaves non-zero, which is the k of
// the kernel (libvpx's idct8x8_12, idct16x16_38, idct32x32_135, ... promise the
// same top-left k x k).
func itxKernel(input []int16, dst []byte, stride, n, rows, tx int) bool {
	return itx.VP9InverseAdd(input, dst, stride, n, rows, tx)
}
