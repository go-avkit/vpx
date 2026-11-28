// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/dsp/clip.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package dsp

import (
	"math/bits"
)

// signShift is the right-shift required to splat an int's sign bit across
// every bit position (i.e. produce -1 for negatives, 0 for non-negatives).
const signShift = bits.UintSize - 1

// ClipPixel saturates v into [0, 255] without conditional branches so the
// caller's inner loop keeps a straight-line shape. Compiles to a couple of
// shifts, an AND-NOT, and an OR on amd64/arm64 and stays well under the
// inliner's budget.
func ClipPixel(v int) uint8 {
	// nMask is all-ones when v < 0, zero otherwise; clearing those bits
	// snaps any negative input to 0.
	nMask := v >> signShift
	v &^= nMask
	// pMask is all-ones when v > 255 (because then 255 - v is negative);
	// in that case we OR in 255 and clear the high bits we computed.
	pMask := (255 - v) >> signShift
	return uint8((v &^ pMask) | (255 & pMask))
}
