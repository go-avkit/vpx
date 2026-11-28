// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/dsp/intra_directional_simd.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build goexperiment.simd && (arm64 || amd64) && !purego

package dsp

import "github.com/go-avkit/vpx/internal/pixel"

// libvpx v1.16.0 reconintra4x4.c uses avg2/avg3/copies. Four quarter
// samples represent all three exactly, including the single rounding.
func intraDirectionalGo(mode int, dst []byte, ds int, above, left []byte, top byte) bool {
	if !pixel.Enabled {
		return false
	}
	var border [16]byte
	copy(border[:8], above)
	copy(border[8:12], left)
	border[12] = top
	pixel.Intra4(dst, ds, &border, &intra4Selectors[mode])
	return true
}
