//go:build !amd64

package dsp

// Without the AVX2 kernels the callers keep the paths they had before.

func lfKernelInnerH(s []byte, stride int, blimit, limit, thresh byte, count int) bool { return false }
func lfKernelInnerV(s []byte, stride int, blimit, limit, thresh byte, count int) bool { return false }
func lfKernelMBH(s []byte, stride int, blimit, limit, thresh byte, count int) bool    { return false }
func lfKernelMBV(s []byte, stride int, blimit, limit, thresh byte, count int) bool    { return false }

func lfKernelInnerEdgesYH(s []byte, stride int, blimit, limit, thresh byte) bool { return false }
func lfKernelInnerEdgesYV(s []byte, stride int, blimit, limit, thresh byte) bool { return false }

func lfKernelInnerUVH(u, v []byte, stride int, blimit, limit, thresh byte) bool { return false }
func lfKernelInnerUVV(u, v []byte, stride int, blimit, limit, thresh byte) bool { return false }
func lfKernelMBUVH(u, v []byte, stride int, blimit, limit, thresh byte) bool    { return false }
func lfKernelMBUVV(u, v []byte, stride int, blimit, limit, thresh byte) bool    { return false }

func lfKernelSimpleH(s []byte, stride int, blimit byte) bool { return false }
func lfKernelSimpleV(s []byte, stride int, blimit byte) bool { return false }

func sixTapKernel(src []byte, srcStride, xoffset, yoffset int, dst []byte, dstStride, w, h int) bool {
	return false
}

func bilinearKernel(src []byte, srcStride, xoffset, yoffset int, dst []byte, dstStride, w, h int) bool {
	return false
}
