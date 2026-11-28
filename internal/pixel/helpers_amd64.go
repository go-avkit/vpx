// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/pixel/helpers_amd64.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build goexperiment.simd && amd64 && !purego

package pixel

import (
	"encoding/binary"
	"simd/archsimd"
)

func load8(b []byte) archsimd.Uint8x16 {
	return archsimd.Uint64x2{}.SetElem(0, binary.LittleEndian.Uint64(b)).ReshapeToUint8s()
}
func storeBytes8(b []byte, v archsimd.Uint8x16) {
	binary.LittleEndian.PutUint64(b, v.ReshapeToUint64s().GetElem(0))
}

func widen8(v archsimd.Uint8x16) archsimd.Int16x8 { return v.ExtendLo8ToUint16().BitsToInt16() }
func high4(v archsimd.Int16x8) archsimd.Int32x4 {
	return v.ToBits().ReshapeToUint32s().BitsToInt32().PermuteScalars(2, 3, 0, 1).ToBits().ReshapeToUint16s().BitsToInt16().ExtendLo4ToInt32()
}
func mac(lo, hi archsimd.Int32x4, v, c archsimd.Int16x8) (archsimd.Int32x4, archsimd.Int32x4) {
	c32 := c.ExtendLo4ToInt32()
	return lo.Add(v.ExtendLo4ToInt32().Mul(c32)), hi.Add(high4(v).Mul(c32))
}
func packBytes(v archsimd.Int16x8) archsimd.Uint8x16 {
	return v.Max(archsimd.LoadInt16x8Array(&packZero16)).Min(archsimd.BroadcastInt16x8(255)).ToBits().ReshapeToUint8s().PermuteOrZero(archsimd.LoadInt8x16Array(&packByteIndices))
}
func store8(b []byte, lo, hi archsimd.Int32x4) {
	storeBytes8(b, packBytes(lo.SaturateToInt16Concat(hi)))
}

// A VEX load avoids Go 1.27's legacy MOVUPS from its zero XMM register
// while a caller still has live AVX2 vectors.
var packZero16 [8]int16

var packByteIndices = [16]int8{0, 2, 4, 6, 8, 10, 12, 14, -128, -128, -128, -128, -128, -128, -128, -128}

func StorePixels4(s []byte, v archsimd.Int32x4) {
	binary.LittleEndian.PutUint32(s, packBytes(v.SaturateToInt16Concat(v)).ReshapeToUint32s().GetElem(0))
}
func sum32(v archsimd.Int32x4) int32 {
	v = v.Add(v.PermuteScalars(2, 3, 0, 1))
	return v.Add(v.PermuteScalars(1, 0, 3, 2)).GetElem(0)
}

func highBytes(v archsimd.Uint8x16) archsimd.Uint8x16 {
	return v.ReshapeToUint32s().PermuteScalars(2, 3, 0, 1).ReshapeToUint8s()
}

func permute16(v, i archsimd.Uint8x16) archsimd.Uint8x16 { return v.PermuteOrZero(i.BitsToInt8()) }

func filterVertical8(src []byte, ss int, dst []byte, ds, w, h int, taps []int16) bool { return false }

func RoundTransform4(v archsimd.Int32x4) archsimd.Int32x4 {
	return v.Add(archsimd.BroadcastInt32x4(8192)).ShiftAllRight(14)
}
func WrapTransform4(v archsimd.Int32x4) archsimd.Int32x4 { return v.ShiftAllLeft(16).ShiftAllRight(16) }

func mulAdd16(sum, a, b archsimd.Int16x8) archsimd.Int16x8 { return a.Mul(b).Add(sum) }
func filterShift7(v archsimd.Int16x8) archsimd.Int16x8     { return v.ShiftAllRight(7) }

func filterVerticalNarrow8(src []byte, ss int, dst []byte, ds, w, h int, taps []int16, mode int) bool {
	return false
}

func MulAdd4(a, b, c archsimd.Int32x4) archsimd.Int32x4 { return a.Mul(b).Add(c) }
func MulAdd8(a, b, c archsimd.Int32x8) archsimd.Int32x8 { return a.Mul(b).Add(c) }

func zipBytesLo(a, b archsimd.Uint8x16) archsimd.Uint16x8 {
	return a.ExtendLo8ToUint16().Or(b.ExtendLo8ToUint16().ShiftAllLeft(8))
}

func zipBytesHi(a, b archsimd.Uint8x16) archsimd.Uint16x8 {
	return zipBytesLo(highBytes(a), highBytes(b))
}

func square8(v archsimd.Int16x8) archsimd.Int32x4 { return v.DotProductPairs(v) }
func sumDiff16(v archsimd.Int16x8) archsimd.Int32x4 {
	return v.DotProductPairs(archsimd.BroadcastInt16x8(1))
}

func lfShift3(v archsimd.Int16x8) archsimd.Int16x8 { return v.ShiftAllRight(3) }
func lfShift1(v archsimd.Int16x8) archsimd.Int16x8 { return v.ShiftAllRight(1) }

func satInt16ToUint8(v archsimd.Int16x8) archsimd.Uint8x16 {
	return v.Max(archsimd.Int16x8{}).Min(archsimd.BroadcastInt16x8(255)).ToBits().ReshapeToUint8s().PermuteOrZero(archsimd.LoadInt8x16Array(&packByteIndices))
}

// These compile-time-disabled ARM specializations retain the ordinary
// implementation here, without changing amd64's selected instruction bodies.
func loadLFColumns16(p []byte, off, pitch int) (archsimd.Uint8x16, archsimd.Uint8x16, archsimd.Uint8x16, archsimd.Uint8x16, archsimd.Uint8x16, archsimd.Uint8x16, archsimd.Uint8x16, archsimd.Uint8x16) {
	return loadLFColumns[[8]byte](p, off, pitch, 16)
}
