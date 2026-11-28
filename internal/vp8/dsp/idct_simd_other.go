// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/dsp/idct_simd_other.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package dsp

import (
	"github.com/go-avkit/vpx/internal/pixel"
)

func idct4x4AddSIMD(input *[16]int16, pred []byte, predStride int, dst []byte, dstStride int) {
	if !inverse4Go(input, pred, predStride, dst, dstStride, false, nil) {
		idct4x4AddScalar(input, pred, predStride, dst, dstStride)
	}
}

func dcOnlyIDCT4x4AddSIMD(inputDC int16, pred []byte, predStride int, dst []byte, dstStride int) {
	if pixel.Enabled {
		pixel.AddConstant(pred, predStride, dst, dstStride, 4, 4, int((inputDC+4)>>3))
	} else {
		dcOnlyIDCT4x4AddScalar(inputDC, pred, predStride, dst, dstStride)
	}
}

func dcOnlyIDCT4x4AddPairSIMD(delta0 int16, delta1 int16, pred []byte, predStride int, dst []byte, dstStride int) {
	if pixel.AddConstantPair4(pred, predStride, dst, dstStride, delta0, delta1) {
		return
	}
	dcOnlyIDCT4x4AddSIMD(delta0<<3, pred, predStride, dst, dstStride)
	dcOnlyIDCT4x4AddSIMD(delta1<<3, pred[4:], predStride, dst[4:], dstStride)
}
