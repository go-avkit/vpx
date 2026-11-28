// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/dsp/recon.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package dsp

import (
	"github.com/go-avkit/vpx/internal/pixel"
)

func Copy8x4(src []byte, srcStride int, dst []byte, dstStride int) {
	copyBlock(src, srcStride, dst, dstStride, 8, 4)
}

func Copy8x8(src []byte, srcStride int, dst []byte, dstStride int) {
	if pixel.Copy8Rows(src, srcStride, dst, dstStride) {
		return
	}
	copyBlock(src, srcStride, dst, dstStride, 8, 8)
}

func Copy16x16(src []byte, srcStride int, dst []byte, dstStride int) {
	if pixel.Copy16Rows(src, srcStride, dst, dstStride) {
		return
	}
	copyBlock(src, srcStride, dst, dstStride, 16, 16)
}

func copyBlock(src []byte, srcStride int, dst []byte, dstStride int, width int, height int) {
	for y := range height {
		copy(dst[y*dstStride:y*dstStride+width], src[y*srcStride:y*srcStride+width])
	}
}
