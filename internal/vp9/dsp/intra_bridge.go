// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/dsp/intra_bridge.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package dsp

import "github.com/go-avkit/vpx/internal/pixel"

// The SIMD bridge only accepts complete rows. Invalid windows retain the
// original predictor's partial-write/panic behavior.
func intraBridgeWindow(dst []byte, stride, bs int) bool {
	return pixel.Enabled && stride >= bs && len(dst) >= bs && stride <= (len(dst)-bs)/(bs-1)
}
func intraBridgeDisjoint(dst []byte, stride, bs int, edge []byte, count int) bool {
	return intraBridgeWindow(dst, stride, bs) && len(edge) >= count
}
