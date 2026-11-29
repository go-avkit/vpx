//go:build amd64

package dsp

import (
	"github.com/go-videodsp/kernels/cpu"
	"github.com/go-videodsp/kernels/lf"
	"github.com/go-videodsp/kernels/mc"
)

// The VP8 loop filters (lf.VP8*) and sub-pixel predictors (mc.VP8*) of
// go-videodsp/kernels, AVX2. Each function reports whether it ran; false sends
// the caller to the paths it had before. The kernels filter sixteen luma lines
// or two times eight chroma lines per call, so a luma edge of count 2 is the
// only one they take; s starts at p3 of the edge (p1 for the simple filter), as
// the dispatch functions of loopfilter_dispatch_other.go expect.

func lfKernelInnerH(s []byte, stride int, blimit, limit, thresh byte, count int) bool {
	if !cpu.HasAVX2 || count != 2 {
		return false
	}
	lf.VP8LoopFilterH(s, 4*stride, stride, blimit, limit, thresh)
	return true
}

func lfKernelInnerV(s []byte, stride int, blimit, limit, thresh byte, count int) bool {
	if !cpu.HasAVX2 || count != 2 {
		return false
	}
	lf.VP8LoopFilterV(s, 4, stride, blimit, limit, thresh)
	return true
}

func lfKernelMBH(s []byte, stride int, blimit, limit, thresh byte, count int) bool {
	if !cpu.HasAVX2 || count != 2 {
		return false
	}
	lf.VP8MBLoopFilterH(s, 4*stride, stride, blimit, limit, thresh)
	return true
}

func lfKernelMBV(s []byte, stride int, blimit, limit, thresh byte, count int) bool {
	if !cpu.HasAVX2 || count != 2 {
		return false
	}
	lf.VP8MBLoopFilterV(s, 4, stride, blimit, limit, thresh)
	return true
}

// The three inner luma edges of a macroblock, at 4, 8 and 12 samples.

func lfKernelInnerEdgesYH(s []byte, stride int, blimit, limit, thresh byte) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP8LoopFilterH(s, 4*stride, stride, blimit, limit, thresh)
	lf.VP8LoopFilterH(s, 8*stride, stride, blimit, limit, thresh)
	lf.VP8LoopFilterH(s, 12*stride, stride, blimit, limit, thresh)
	return true
}

func lfKernelInnerEdgesYV(s []byte, stride int, blimit, limit, thresh byte) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP8LoopFilterV(s, 4, stride, blimit, limit, thresh)
	lf.VP8LoopFilterV(s, 8, stride, blimit, limit, thresh)
	lf.VP8LoopFilterV(s, 12, stride, blimit, limit, thresh)
	return true
}

func lfKernelInnerUVH(u, v []byte, stride int, blimit, limit, thresh byte) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP8LoopFilterUVH(u, v, 4*stride, 4*stride, stride, blimit, limit, thresh)
	return true
}

func lfKernelInnerUVV(u, v []byte, stride int, blimit, limit, thresh byte) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP8LoopFilterUVV(u, v, 4, 4, stride, blimit, limit, thresh)
	return true
}

func lfKernelMBUVH(u, v []byte, stride int, blimit, limit, thresh byte) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP8MBLoopFilterUVH(u, v, 4*stride, 4*stride, stride, blimit, limit, thresh)
	return true
}

func lfKernelMBUVV(u, v []byte, stride int, blimit, limit, thresh byte) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP8MBLoopFilterUVV(u, v, 4, 4, stride, blimit, limit, thresh)
	return true
}

func lfKernelSimpleH(s []byte, stride int, blimit byte) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP8SimpleFilterH(s, 2*stride, stride, blimit)
	return true
}

func lfKernelSimpleV(s []byte, stride int, blimit byte) bool {
	if !cpu.HasAVX2 {
		return false
	}
	lf.VP8SimpleFilterV(s, 2, stride, blimit)
	return true
}

// sixTapKernel is the six-tap predictor of a w x h block; src starts two rows
// and two columns before the block, as for SixTapPredict16x16.
func sixTapKernel(src []byte, srcStride, xoffset, yoffset int, dst []byte, dstStride, w, h int) bool {
	if !cpu.HasAVX2 {
		return false
	}
	mc.VP8SixTap(dst, dstStride, src, 2*srcStride+2, srcStride, xoffset, yoffset, w, h)
	return true
}

// bilinearKernel is the bilinear predictor of a w x h block; src starts at the
// block.
func bilinearKernel(src []byte, srcStride, xoffset, yoffset int, dst []byte, dstStride, w, h int) bool {
	if !cpu.HasAVX2 {
		return false
	}
	mc.VP8Bilinear(dst, dstStride, src, 0, srcStride, xoffset, yoffset, w, h)
	return true
}
