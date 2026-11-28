// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/pixel/goav1_ops_arm64.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build goexperiment.simd && arm64 && !purego

package pixel

import (
	"simd/archsimd"
)

func loopFilterWide(p []byte, q0, step, outer, n, blimit, limit, thresh, kind int) bool {
	return loopFilterByteWide(p, q0, step, outer, n, blimit, limit, thresh, kind)
}

var lfByteRight1 = archsimd.BroadcastInt8x16(-1)
var lfByteRight3 = archsimd.BroadcastInt8x16(-3)

func lfByteShift1(v archsimd.Int8x16) archsimd.Int8x16  { return v.Shift(lfByteRight1) }
func lfByteShift3(v archsimd.Int8x16) archsimd.Int8x16  { return v.Shift(lfByteRight3) }
func lfByteHalf(v archsimd.Uint8x16) archsimd.Uint8x16  { return v.Shift(lfByteRight1) }
func lfByteLE(a, b archsimd.Uint8x16) archsimd.Mask8x16 { return a.LessEqual(b) }
func lfByteGT(a, b archsimd.Uint8x16) archsimd.Mask8x16 { return a.Greater(b) }
func lfTruncSigned(v archsimd.Int16x8) archsimd.Int8x16 { return v.TruncToInt8() }

func lfByteNot(v archsimd.Mask8x16) archsimd.Mask8x16 { return v.Not() }

func widenHi8(v archsimd.Uint8x16) archsimd.Uint16x8 {
	return v.HiToLo().ExtendLo8ToUint16()
}
