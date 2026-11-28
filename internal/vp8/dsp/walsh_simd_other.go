// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/dsp/walsh_simd_other.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package dsp

// Pure-Go fallback dispatcher for the InverseWalsh4x4 SIMD entry point.
// Mirrors libvpx v1.16.0 vp8/common/idctllm.c vp8_short_inv_walsh4x4_c
// exactly via inverseWalsh4x4Scalar.

func inverseWalsh4x4SIMD(input *[16]int16, mbDQCoeff []int16) {
	if !inverse4Go(input, nil, 0, nil, 0, true, mbDQCoeff) {
		inverseWalsh4x4Scalar(input, mbDQCoeff)
	}
}
