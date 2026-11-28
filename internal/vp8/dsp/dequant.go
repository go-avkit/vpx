// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/dsp/dequant.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package dsp

import (
	"github.com/go-avkit/vpx/internal/pixel"
)

// DequantizeBlockDisjoint dequantizes a 4x4 block when dqcoeff is known not to
// partially alias qcoeff or dequant (e.g. a stack-local destination).
func DequantizeBlockDisjoint(qcoeff *[16]int16, dequant *[16]int16, dqcoeff *[16]int16) {
	if pixel.Enabled {
		pixel.Mul16(qcoeff[:], dequant[:], dqcoeff[:], 16)
		return
	}
	for i := range 16 {
		dqcoeff[i] = qcoeff[i] * dequant[i]
	}
}
