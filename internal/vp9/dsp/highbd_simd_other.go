// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/dsp/highbd_simd_other.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build !goexperiment.simd || !arm64 || purego

package dsp

func highbdConvolveAvgSIMD(src []uint16, srcOff, srcStride int,
	dst []uint16, dstOff, dstStride int, w, h int,
) bool {
	return false
}

func highbdConvolve8HorizSIMD(src []uint16, srcOff, srcStride int,
	dst []uint16, dstOff, dstStride int,
	xFilters *[16][8]int16, x0Q4, xStepQ4, w, h, bd int, avg bool,
) bool {
	return false
}

func highbdConvolve8VertSIMD(src []uint16, srcOff, srcStride int,
	dst []uint16, dstOff, dstStride int,
	yFilters *[16][8]int16, y0Q4, yStepQ4, w, h, bd int, avg bool,
) bool {
	return false
}
