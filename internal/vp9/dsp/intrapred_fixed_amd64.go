// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/dsp/intrapred_fixed_amd64.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build goexperiment.simd && amd64 && !purego

package dsp

import "simd/archsimd"

func intraSumBytes(v archsimd.Uint8x16) int {
	s := v.SumOf8AbsDiff(archsimd.Uint8x16{})
	return int(s.GetElem(0) + s.GetElem(1))
}
