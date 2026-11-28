// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/dsp/variance.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package dsp

import (
	"github.com/go-avkit/vpx/internal/pixel"
)

func SSE16x16(src []byte, srcStride int, ref []byte, refStride int) int {
	return int(pixel.SSE16(src, srcStride, ref, refStride, 16))
}

func SSE8x8(src []byte, srcStride int, ref []byte, refStride int) int {
	return int(pixel.SSE8(src, srcStride, ref, refStride, 8))
}

func SSE4x4(src []byte, srcStride int, ref []byte, refStride int) int {
	if sse, ok := sse4RowsGo(src, srcStride, ref, refStride, 4); ok {
		return sse
	}
	_, sse := varianceBlock(src, srcStride, ref, refStride, 4, 4)
	return sse
}

func varianceBlock(src []byte, srcStride int, ref []byte, refStride int, width int, height int) (int, int) {
	if width == 16 && height == 16 {
		return varianceBlock16x16(src, srcStride, ref, refStride)
	}
	if (width == 16 || width == 8 || width == 4) && height > 0 {
		return varianceBlockSized(src, srcStride, ref, refStride, width, height)
	}
	return varianceBlockGeneric(src, srcStride, ref, refStride, width, height)
}

// varianceBlockGeneric is the size-agnostic scalar fallback used by
// varianceBlock when the width is not in {4, 8, 16} or height is zero.
// Tests also reference it directly as the parity oracle.
func varianceBlockGeneric(src []byte, srcStride int, ref []byte, refStride int, width int, height int) (int, int) {
	sum := 0
	sse := 0
	for y := range height {
		srcRow := src[y*srcStride:]
		refRow := ref[y*refStride:]
		for x := range width {
			diff := int(srcRow[x]) - int(refRow[x])
			sum += diff
			sse += diff * diff
		}
	}
	return sum, sse
}
