// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/dsp/transform_wide_arm64.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build goexperiment.simd && arm64 && !purego

package dsp

func inverseDCTWideGo(input []int16, dst []byte, stride, n, rows int) bool {
	if n == 8 {
		return inverseDCT8ARM(input, dst, stride, rows)
	}
	return false
}
