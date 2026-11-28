// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/pixel/goav1_ops_amd64.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build goexperiment.simd && amd64 && !purego

package pixel

import (
	"simd/archsimd"
)

func widenHi8(v archsimd.Uint8x16) archsimd.Uint16x8 {
	return highBytes(v).ExtendLo8ToUint16()
}
