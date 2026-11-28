// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/pixel/kernels_simd.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build goexperiment.simd && (arm64 || amd64) && !purego

package pixel

import (
	"encoding/binary"
	"simd/archsimd"
)

func Stats(src []byte, ss int, ref []byte, rs, w, h int) (int, uint32) {
	if !Enabled {
		return StatsScalar(src, ss, ref, rs, w, h)
	}

	if (w == 4 && h%4 == 0 || w == 8 || w >= 16 && w%16 == 0) && w <= 64 {
		if h <= 4096 {
			sse, sum := pixelStatsSIMD(src, ss, ref, rs, w, h)
			return int(sum), sse
		}
		return statsTallSIMD(src, ss, ref, rs, w, h)
	}

	var sums, squares archsimd.Int32x4
	tailSum := 0
	var tailSSE uint32
	for y := range h {
		a, b := src[y*ss:], ref[y*rs:]
		x := 0
		for ; x+8 <= w; x += 8 {
			d := widen8(load8(a[x:])).Sub(widen8(load8(b[x:])))
			sums = sums.Add(sumDiff16(d))
			squares = squares.Add(square8(d))
		}
		if x+4 <= w {
			d := LoadPixels4(a[x:]).Sub(LoadPixels4(b[x:]))
			sums = sums.Add(d)
			squares = squares.Add(d.Mul(d))
			x += 4
		}
		for ; x < w; x++ {
			d := int(a[x]) - int(b[x])
			tailSum += d
			tailSSE += uint32(d * d)
		}
	}
	return int(sum32(sums)) + tailSum, uint32(sum32(squares)) + tailSSE
}

// FilterBilinear runs a nonnegative 2-tap bilinear filter (t0+t1 <= 128)
// directly without slice-tap dispatch overhead.
func FilterBilinear(src []byte, ss int, dst []byte, ds, w, h, step int, t0, t1 uint8) {
	if Enabled && (w == 4 || w%8 == 0) && (step == 1 || step == ss) &&
		filterLinearFast(src, ss, dst, ds, w, h, step, t0, t1) {
		return
	}
	taps := [2]int16{int16(t0), int16(t1)}
	if Enabled && filterLinear8(src, ss, dst, ds, w, h, step, taps[:]) {
		return
	}
	FilterScalar(src, ss, dst, ds, w, h, step, taps[:])
}

// Filter uses widening int32 products: negative filter lobes cannot overflow
// or saturate before the codec's single rounding and clipping operation.
func Filter(src []byte, ss int, dst []byte, ds, w, h, step int, taps []int16) {
	if !Enabled {
		FilterScalar(src, ss, dst, ds, w, h, step, taps)
		return
	}

	if len(taps) == 6 && filterSixNarrow8(src, ss, dst, ds, w, h, step, taps) {
		return
	}

	if len(taps) == 2 && filterLinear8(src, ss, dst, ds, w, h, step, taps) {
		return
	}

	if filterWide8(src, ss, dst, ds, w, h, step, taps) {
		return
	}

	if filterNarrow8(src, ss, dst, ds, w, h, step, taps) {
		return
	}

	if step == ss && filterVertical8(src, ss, dst, ds, w, h, taps) {
		return
	}

	if w == 4 {
		bias := archsimd.BroadcastInt32x4(64)
		var c [8]archsimd.Int32x4
		for k, v := range taps {
			c[k] = archsimd.BroadcastInt32x4(int32(v))
		}
		for y := range h {
			sum := bias
			for k := range taps {
				sum = sum.Add(LoadPixels4(src[y*ss+k*step:]).Mul(c[k]))
			}
			StorePixels4(dst[y*ds:], sum.ShiftAllRight(7))
		}
		return
	}

	var c [8]archsimd.Int16x8
	for i, v := range taps {
		c[i] = archsimd.BroadcastInt16x8(v)
	}
	bias := archsimd.BroadcastInt32x4(64)
	for y := range h {
		a, b := src[y*ss:], dst[y*ds:]
		x := 0
		for ; x+8 <= w; x += 8 {
			var lo, hi archsimd.Int32x4
			if step == 1 {
				lo, hi = u8SumRowX(a[x:], &c, len(taps))
			} else {
				lo, hi = u8SumColY(a[x:], step, &c, len(taps))
			}
			lo, hi = lo.Add(bias), hi.Add(bias)
			store8(b[x:], lo.ShiftAllRight(7), hi.ShiftAllRight(7))
		}
		for ; x < w; x++ {
			v := 64
			for k, c := range taps {
				v += int(a[x+k*step]) * int(c)
			}
			b[x] = byte(min(max(v>>7, 0), 255))
		}
	}
}
func Average(src []byte, ss int, dst []byte, ds, w, h int) {
	if !Enabled {
		AverageScalar(src, ss, dst, ds, w, h)
		return
	}

	// Small rows contain no vector packet. Avoid rechecking the packet loop
	// at every row while retaining the original scalar read/store order.
	if w < 8 {
		for y := range h {
			a, b := src[y*ss:], dst[y*ds:]
			for x := range w {
				b[x] = byte((int(a[x]) + int(b[x]) + 1) >> 1)
			}
		}
		return
	}

	for y := range h {
		a, b := src[y*ss:], dst[y*ds:]
		x := 0
		for ; x+8 <= w; x += 8 {
			v := load8(a[x:]).Average(load8(b[x:]))
			storeBytes8(b[x:], v)
		}
		for ; x < w; x++ {
			b[x] = byte((int(a[x]) + int(b[x]) + 1) >> 1)
		}
	}
}

func AddConstant8x8InPlace(dst []byte, stride, delta int) {
	if !Enabled || stride < 8 || len(dst) < 8 || (stride <= 1<<20 && len(dst) < 7*stride+8) || (stride > 1<<20 && stride > (len(dst)-8)/7) {
		AddConstantScalar(dst, stride, dst, stride, 8, 8, delta)
		return
	}
	if delta == 0 {
		return
	}
	_ = dst[7*stride+7]
	d0, d1, d2, d3 := dst[0:], dst[2*stride:], dst[4*stride:], dst[6*stride:]
	if delta > 0 {
		d := uint8(255)
		if delta < 255 {
			d = uint8(delta)
		}
		dv := archsimd.BroadcastUint8x16(d)
		v0 := archsimd.BroadcastUint64x2(binary.LittleEndian.Uint64(d0)).SetElem(1, binary.LittleEndian.Uint64(d0[stride:])).ReshapeToUint8s().AddSaturated(dv).ReshapeToUint64s()
		v1 := archsimd.BroadcastUint64x2(binary.LittleEndian.Uint64(d1)).SetElem(1, binary.LittleEndian.Uint64(d1[stride:])).ReshapeToUint8s().AddSaturated(dv).ReshapeToUint64s()
		v2 := archsimd.BroadcastUint64x2(binary.LittleEndian.Uint64(d2)).SetElem(1, binary.LittleEndian.Uint64(d2[stride:])).ReshapeToUint8s().AddSaturated(dv).ReshapeToUint64s()
		v3 := archsimd.BroadcastUint64x2(binary.LittleEndian.Uint64(d3)).SetElem(1, binary.LittleEndian.Uint64(d3[stride:])).ReshapeToUint8s().AddSaturated(dv).ReshapeToUint64s()
		binary.LittleEndian.PutUint64(d0, v0.GetElem(0))
		binary.LittleEndian.PutUint64(d0[stride:], v0.GetElem(1))
		binary.LittleEndian.PutUint64(d1, v1.GetElem(0))
		binary.LittleEndian.PutUint64(d1[stride:], v1.GetElem(1))
		binary.LittleEndian.PutUint64(d2, v2.GetElem(0))
		binary.LittleEndian.PutUint64(d2[stride:], v2.GetElem(1))
		binary.LittleEndian.PutUint64(d3, v3.GetElem(0))
		binary.LittleEndian.PutUint64(d3[stride:], v3.GetElem(1))
		return
	}
	mag := -delta
	d := uint8(255)
	if mag < 255 {
		d = uint8(mag)
	}
	dv := archsimd.BroadcastUint8x16(d)
	v0 := archsimd.BroadcastUint64x2(binary.LittleEndian.Uint64(d0)).SetElem(1, binary.LittleEndian.Uint64(d0[stride:])).ReshapeToUint8s().SubSaturated(dv).ReshapeToUint64s()
	v1 := archsimd.BroadcastUint64x2(binary.LittleEndian.Uint64(d1)).SetElem(1, binary.LittleEndian.Uint64(d1[stride:])).ReshapeToUint8s().SubSaturated(dv).ReshapeToUint64s()
	v2 := archsimd.BroadcastUint64x2(binary.LittleEndian.Uint64(d2)).SetElem(1, binary.LittleEndian.Uint64(d2[stride:])).ReshapeToUint8s().SubSaturated(dv).ReshapeToUint64s()
	v3 := archsimd.BroadcastUint64x2(binary.LittleEndian.Uint64(d3)).SetElem(1, binary.LittleEndian.Uint64(d3[stride:])).ReshapeToUint8s().SubSaturated(dv).ReshapeToUint64s()
	binary.LittleEndian.PutUint64(d0, v0.GetElem(0))
	binary.LittleEndian.PutUint64(d0[stride:], v0.GetElem(1))
	binary.LittleEndian.PutUint64(d1, v1.GetElem(0))
	binary.LittleEndian.PutUint64(d1[stride:], v1.GetElem(1))
	binary.LittleEndian.PutUint64(d2, v2.GetElem(0))
	binary.LittleEndian.PutUint64(d2[stride:], v2.GetElem(1))
	binary.LittleEndian.PutUint64(d3, v3.GetElem(0))
	binary.LittleEndian.PutUint64(d3[stride:], v3.GetElem(1))
}

func AddConstant16x16InPlace(dst []byte, stride, delta int) {
	if !Enabled || stride < 16 || len(dst) < 16 || (stride <= 1<<20 && len(dst) < 15*stride+16) || (stride > 1<<20 && stride > (len(dst)-16)/15) {
		AddConstantScalar(dst, stride, dst, stride, 16, 16, delta)
		return
	}
	if delta == 0 {
		return
	}
	_ = dst[15*stride+15]
	off := 0
	if delta > 0 {
		d := uint8(255)
		if delta < 255 {
			d = uint8(delta)
		}
		dv := archsimd.BroadcastUint8x16(d)
		for range 16 {
			p := (*[16]byte)(dst[off : off+16])
			archsimd.LoadUint8x16Array(p).AddSaturated(dv).StoreArray(p)
			off += stride
		}
		return
	}
	mag := -delta
	d := uint8(255)
	if mag < 255 {
		d = uint8(mag)
	}
	dv := archsimd.BroadcastUint8x16(d)
	for range 16 {
		p := (*[16]byte)(dst[off : off+16])
		archsimd.LoadUint8x16Array(p).SubSaturated(dv).StoreArray(p)
		off += stride
	}
}

// AddLumaDC16x16InPlace adds 16 per-4x4-block DC residuals ((dcs[b]+4)>>3) to
// a 16x16 luma macroblock in-place using 16-byte SIMD saturated arithmetic
// (4 horizontally adjacent 4x4 blocks per vector).
func AddLumaDC16x16InPlace(dst []byte, stride int, dcs *[16]int16) {
	if !Enabled || stride < 16 || len(dst) < 16 || (stride <= 1<<20 && len(dst) < 15*stride+16) || (stride > 1<<20 && stride > (len(dst)-16)/15) {
		for br := range 4 {
			for bc := range 4 {
				delta := (int(dcs[br*4+bc]) + 4) >> 3
				if delta != 0 {
					off := br*4*stride + bc*4
					AddConstantScalar(dst[off:], stride, dst[off:], stride, 4, 4, delta)
				}
			}
		}
		return
	}
	_ = dst[15*stride+15]
	c4 := archsimd.BroadcastInt16x8(4)
	zero := archsimd.Int16x8{}
	dLo := lfShift3(archsimd.LoadInt16x8Array((*[8]int16)(dcs[0:8])).Add(c4))
	dHi := lfShift3(archsimd.LoadInt16x8Array((*[8]int16)(dcs[8:16])).Add(c4))

	posLo := satInt16ToUint8(dLo)
	posHi := satInt16ToUint8(dHi)
	negLo := satInt16ToUint8(zero.Sub(dLo))
	negHi := satInt16ToUint8(zero.Sub(dHi))

	tpLo := zipBytesLo(posLo, posLo)
	tpHi := zipBytesLo(posHi, posHi)
	tnLo := zipBytesLo(negLo, negLo)
	tnHi := zipBytesLo(negHi, negHi)

	pv0, pv1 := tpLo.InterleaveLo(tpLo).ReshapeToUint8s(), tpLo.InterleaveHi(tpLo).ReshapeToUint8s()
	pv2, pv3 := tpHi.InterleaveLo(tpHi).ReshapeToUint8s(), tpHi.InterleaveHi(tpHi).ReshapeToUint8s()
	nv0, nv1 := tnLo.InterleaveLo(tnLo).ReshapeToUint8s(), tnLo.InterleaveHi(tnLo).ReshapeToUint8s()
	nv2, nv3 := tnHi.InterleaveLo(tnHi).ReshapeToUint8s(), tnHi.InterleaveHi(tnHi).ReshapeToUint8s()

	apply4 := func(off int, pv, nv archsimd.Uint8x16) {
		p0 := (*[16]byte)(dst[off : off+16])
		p1 := (*[16]byte)(dst[off+stride : off+stride+16])
		p2 := (*[16]byte)(dst[off+2*stride : off+2*stride+16])
		p3 := (*[16]byte)(dst[off+3*stride : off+3*stride+16])
		archsimd.LoadUint8x16Array(p0).AddSaturated(pv).SubSaturated(nv).StoreArray(p0)
		archsimd.LoadUint8x16Array(p1).AddSaturated(pv).SubSaturated(nv).StoreArray(p1)
		archsimd.LoadUint8x16Array(p2).AddSaturated(pv).SubSaturated(nv).StoreArray(p2)
		archsimd.LoadUint8x16Array(p3).AddSaturated(pv).SubSaturated(nv).StoreArray(p3)
	}
	apply4(0, pv0, nv0)
	apply4(4*stride, pv1, nv1)
	apply4(8*stride, pv2, nv2)
	apply4(12*stride, pv3, nv3)
}

// DequantWalshAddLumaDC16x16InPlace fuses Y2 dequantization, 4x4 inverse
// Walsh-Hadamard transform, and 16x16 luma DC-only residual addition into one
// register-resident SIMD pass with zero intermediate stack arrays.
func DequantWalshAddLumaDC16x16InPlace(dst []byte, stride int, y2q *[16]int16, y2dq *[16]int16) bool {
	if !Enabled || stride < 16 || len(dst) < 16 || (stride <= 1<<20 && len(dst) < 15*stride+16) || (stride > 1<<20 && stride > (len(dst)-16)/15) {
		return false
	}
	_ = dst[15*stride+15]
	p0 := archsimd.LoadInt16x8Array((*[8]int16)(y2q[0:8])).Mul(archsimd.LoadInt16x8Array((*[8]int16)(y2dq[0:8])))
	p1 := archsimd.LoadInt16x8Array((*[8]int16)(y2q[8:16])).Mul(archsimd.LoadInt16x8Array((*[8]int16)(y2dq[8:16])))
	in0 := p0.ExtendLo4ToInt32()
	in1 := high4(p0)
	in2 := p1.ExtendLo4ToInt32()
	in3 := high4(p1)
	a, b, c, d := in0.Add(in3), in1.Add(in2), in1.Sub(in2), in0.Sub(in3)
	out0 := a.Add(b).ShiftAllLeft(16).ShiftAllRight(16)
	out1 := c.Add(d).ShiftAllLeft(16).ShiftAllRight(16)
	out2 := a.Sub(b).ShiftAllLeft(16).ShiftAllRight(16)
	out3 := d.Sub(c).ShiftAllLeft(16).ShiftAllRight(16)
	in0, in1, in2, in3 = Transpose4(out0, out1, out2, out3)
	a, b, c, d = in0.Add(in3), in1.Add(in2), in1.Sub(in2), in0.Sub(in3)
	bias3 := archsimd.BroadcastInt32x4(3)
	bias4 := archsimd.BroadcastInt32x4(4)
	// Final Walsh shift (+3)>>3, truncated to int16, then DC residual shift (+4)>>3.
	r0 := a.Add(b).Add(bias3).ShiftAllRight(3).ShiftAllLeft(16).ShiftAllRight(16).Add(bias4).ShiftAllRight(3)
	r1 := c.Add(d).Add(bias3).ShiftAllRight(3).ShiftAllLeft(16).ShiftAllRight(16).Add(bias4).ShiftAllRight(3)
	r2 := a.Sub(b).Add(bias3).ShiftAllRight(3).ShiftAllLeft(16).ShiftAllRight(16).Add(bias4).ShiftAllRight(3)
	r3 := d.Sub(c).Add(bias3).ShiftAllRight(3).ShiftAllLeft(16).ShiftAllRight(16).Add(bias4).ShiftAllRight(3)
	r0, r1, r2, r3 = Transpose4(r0, r1, r2, r3)

	zero := archsimd.Int32x4{}
	max255 := archsimd.BroadcastInt32x4(255)
	splat := archsimd.BroadcastUint32x4(0x01010101)
	apply4 := func(off int, row archsimd.Int32x4) {
		// Each int32 lane holds 0..255 in byte 0; splat each lane's byte 0 across its 4 bytes.
		pv32 := row.Max(zero).Min(max255).ToBits().Mul(splat).ReshapeToUint8s()
		nv32 := zero.Sub(row).Max(zero).Min(max255).ToBits().Mul(splat).ReshapeToUint8s()
		q0 := (*[16]byte)(dst[off : off+16])
		q1 := (*[16]byte)(dst[off+stride : off+stride+16])
		q2 := (*[16]byte)(dst[off+2*stride : off+2*stride+16])
		q3 := (*[16]byte)(dst[off+3*stride : off+3*stride+16])
		archsimd.LoadUint8x16Array(q0).AddSaturated(pv32).SubSaturated(nv32).StoreArray(q0)
		archsimd.LoadUint8x16Array(q1).AddSaturated(pv32).SubSaturated(nv32).StoreArray(q1)
		archsimd.LoadUint8x16Array(q2).AddSaturated(pv32).SubSaturated(nv32).StoreArray(q2)
		archsimd.LoadUint8x16Array(q3).AddSaturated(pv32).SubSaturated(nv32).StoreArray(q3)
	}
	apply4(0, r0)
	apply4(4*stride, r1)
	apply4(8*stride, r2)
	apply4(12*stride, r3)
	return true
}

func AddConstant(pred []byte, ps int, dst []byte, ds, w, h, delta int) {
	if !Enabled {
		AddConstantScalar(pred, ps, dst, ds, w, h, delta)
		return
	}
	if w <= 0 || h <= 0 {
		return
	}
	if delta == 0 && ps == ds && len(pred) > 0 && len(dst) > 0 && &pred[0] == &dst[0] {
		return
	}
	_ = pred[(h-1)*ps+w-1]
	_ = dst[(h-1)*ds+w-1]
	canBatchRows := ps >= w && ds >= w &&
		((&pred[0] == &dst[0] && ps == ds) || !slicesOverlap(pred, dst, (h-1)*ps+w, (h-1)*ds+w))

	// Saturating 8-bit add/sub (UQADD/UQSUB on ARM64, PADDUSB/PSUBUSB on AMD64)
	// processes 16 pixels per instruction without widening to int32.
	if delta >= 0 {
		d := uint8(255)
		if delta < 255 {
			d = uint8(delta)
		}
		dv := archsimd.BroadcastUint8x16(d)
		if canBatchRows && w == 4 && h == 4 {
			v := archsimd.LoadUint32x4Array(&[4]uint32{
				binary.LittleEndian.Uint32(pred[0:]),
				binary.LittleEndian.Uint32(pred[ps:]),
				binary.LittleEndian.Uint32(pred[2*ps:]),
				binary.LittleEndian.Uint32(pred[3*ps:]),
			}).ReshapeToUint8s().AddSaturated(dv).ReshapeToUint32s()
			binary.LittleEndian.PutUint32(dst[0:], v.GetElem(0))
			binary.LittleEndian.PutUint32(dst[ds:], v.GetElem(1))
			binary.LittleEndian.PutUint32(dst[2*ds:], v.GetElem(2))
			binary.LittleEndian.PutUint32(dst[3*ds:], v.GetElem(3))
			return
		}
		if canBatchRows && w == 8 {
			if h == 8 {
				p0, p1, p2, p3 := pred[0:], pred[2*ps:], pred[4*ps:], pred[6*ps:]
				v0 := archsimd.LoadUint64x2Array(&[2]uint64{binary.LittleEndian.Uint64(p0), binary.LittleEndian.Uint64(p0[ps:])}).ReshapeToUint8s().AddSaturated(dv).ReshapeToUint64s()
				v1 := archsimd.LoadUint64x2Array(&[2]uint64{binary.LittleEndian.Uint64(p1), binary.LittleEndian.Uint64(p1[ps:])}).ReshapeToUint8s().AddSaturated(dv).ReshapeToUint64s()
				v2 := archsimd.LoadUint64x2Array(&[2]uint64{binary.LittleEndian.Uint64(p2), binary.LittleEndian.Uint64(p2[ps:])}).ReshapeToUint8s().AddSaturated(dv).ReshapeToUint64s()
				v3 := archsimd.LoadUint64x2Array(&[2]uint64{binary.LittleEndian.Uint64(p3), binary.LittleEndian.Uint64(p3[ps:])}).ReshapeToUint8s().AddSaturated(dv).ReshapeToUint64s()
				d0, d1, d2, d3 := dst[0:], dst[2*ds:], dst[4*ds:], dst[6*ds:]
				binary.LittleEndian.PutUint64(d0, v0.GetElem(0))
				binary.LittleEndian.PutUint64(d0[ds:], v0.GetElem(1))
				binary.LittleEndian.PutUint64(d1, v1.GetElem(0))
				binary.LittleEndian.PutUint64(d1[ds:], v1.GetElem(1))
				binary.LittleEndian.PutUint64(d2, v2.GetElem(0))
				binary.LittleEndian.PutUint64(d2[ds:], v2.GetElem(1))
				binary.LittleEndian.PutUint64(d3, v3.GetElem(0))
				binary.LittleEndian.PutUint64(d3[ds:], v3.GetElem(1))
				return
			}
			po, do := 0, 0
			y := 0
			for ; y+1 < h; y += 2 {
				v := archsimd.LoadUint64x2Array(&[2]uint64{
					binary.LittleEndian.Uint64(pred[po:]),
					binary.LittleEndian.Uint64(pred[po+ps:]),
				}).ReshapeToUint8s().AddSaturated(dv).ReshapeToUint64s()
				binary.LittleEndian.PutUint64(dst[do:], v.GetElem(0))
				binary.LittleEndian.PutUint64(dst[do+ds:], v.GetElem(1))
				po += 2 * ps
				do += 2 * ds
			}
			if y < h {
				storeBytes8(dst[do:], load8(pred[po:]).AddSaturated(dv))
			}
			return
		}
		for y := range h {
			po, do := y*ps, y*ds
			x := 0
			for ; x+16 <= w; x += 16 {
				archsimd.LoadUint8x16Array((*[16]byte)(pred[po+x : po+x+16])).AddSaturated(dv).StoreArray((*[16]byte)(dst[do+x : do+x+16]))
			}
			for ; x+8 <= w; x += 8 {
				storeBytes8(dst[do+x:], load8(pred[po+x:]).AddSaturated(dv))
			}
			for ; x < w; x += 4 {
				StorePixels4(dst[do+x:], LoadPixels4(pred[po+x:]).Add(archsimd.BroadcastInt32x4(int32(delta))))
			}
		}
		return
	}

	d := uint8(255)
	if -delta < 255 {
		d = uint8(-delta)
	}
	dv := archsimd.BroadcastUint8x16(d)
	if canBatchRows && w == 4 && h == 4 {
		v := archsimd.LoadUint32x4Array(&[4]uint32{
			binary.LittleEndian.Uint32(pred[0:]),
			binary.LittleEndian.Uint32(pred[ps:]),
			binary.LittleEndian.Uint32(pred[2*ps:]),
			binary.LittleEndian.Uint32(pred[3*ps:]),
		}).ReshapeToUint8s().SubSaturated(dv).ReshapeToUint32s()
		binary.LittleEndian.PutUint32(dst[0:], v.GetElem(0))
		binary.LittleEndian.PutUint32(dst[ds:], v.GetElem(1))
		binary.LittleEndian.PutUint32(dst[2*ds:], v.GetElem(2))
		binary.LittleEndian.PutUint32(dst[3*ds:], v.GetElem(3))
		return
	}
	if canBatchRows && w == 8 {
		if h == 8 {
			p0, p1, p2, p3 := pred[0:], pred[2*ps:], pred[4*ps:], pred[6*ps:]
			v0 := archsimd.LoadUint64x2Array(&[2]uint64{binary.LittleEndian.Uint64(p0), binary.LittleEndian.Uint64(p0[ps:])}).ReshapeToUint8s().SubSaturated(dv).ReshapeToUint64s()
			v1 := archsimd.LoadUint64x2Array(&[2]uint64{binary.LittleEndian.Uint64(p1), binary.LittleEndian.Uint64(p1[ps:])}).ReshapeToUint8s().SubSaturated(dv).ReshapeToUint64s()
			v2 := archsimd.LoadUint64x2Array(&[2]uint64{binary.LittleEndian.Uint64(p2), binary.LittleEndian.Uint64(p2[ps:])}).ReshapeToUint8s().SubSaturated(dv).ReshapeToUint64s()
			v3 := archsimd.LoadUint64x2Array(&[2]uint64{binary.LittleEndian.Uint64(p3), binary.LittleEndian.Uint64(p3[ps:])}).ReshapeToUint8s().SubSaturated(dv).ReshapeToUint64s()
			d0, d1, d2, d3 := dst[0:], dst[2*ds:], dst[4*ds:], dst[6*ds:]
			binary.LittleEndian.PutUint64(d0, v0.GetElem(0))
			binary.LittleEndian.PutUint64(d0[ds:], v0.GetElem(1))
			binary.LittleEndian.PutUint64(d1, v1.GetElem(0))
			binary.LittleEndian.PutUint64(d1[ds:], v1.GetElem(1))
			binary.LittleEndian.PutUint64(d2, v2.GetElem(0))
			binary.LittleEndian.PutUint64(d2[ds:], v2.GetElem(1))
			binary.LittleEndian.PutUint64(d3, v3.GetElem(0))
			binary.LittleEndian.PutUint64(d3[ds:], v3.GetElem(1))
			return
		}
		po, do := 0, 0
		y := 0
		for ; y+1 < h; y += 2 {
			v := archsimd.LoadUint64x2Array(&[2]uint64{
				binary.LittleEndian.Uint64(pred[po:]),
				binary.LittleEndian.Uint64(pred[po+ps:]),
			}).ReshapeToUint8s().SubSaturated(dv).ReshapeToUint64s()
			binary.LittleEndian.PutUint64(dst[do:], v.GetElem(0))
			binary.LittleEndian.PutUint64(dst[do+ds:], v.GetElem(1))
			po += 2 * ps
			do += 2 * ds
		}
		if y < h {
			storeBytes8(dst[do:], load8(pred[po:]).SubSaturated(dv))
		}
		return
	}
	for y := range h {
		po, do := y*ps, y*ds
		x := 0
		for ; x+16 <= w; x += 16 {
			archsimd.LoadUint8x16Array((*[16]byte)(pred[po+x : po+x+16])).SubSaturated(dv).StoreArray((*[16]byte)(dst[do+x : do+x+16]))
		}
		for ; x+8 <= w; x += 8 {
			storeBytes8(dst[do+x:], load8(pred[po+x:]).SubSaturated(dv))
		}
		for ; x < w; x += 4 {
			StorePixels4(dst[do+x:], LoadPixels4(pred[po+x:]).Add(archsimd.BroadcastInt32x4(int32(delta))))
		}
	}
}
func TMPredict(dst []byte, ds int, above, left []byte, top byte, w int) {
	if !Enabled {
		TMPredictScalar(dst, ds, above, left, top, w)
		return
	}

	if TMNative {
		if w == 4 {
			TMPredict4Native(dst, ds, above, left, top, false)
			return
		}
		TMPredictNative(dst, ds, above, left, top, w)
		return
	}

	if (w == 8 || w == 16) && tmpredictBytesX64(dst, ds, above, left, top, w) {
		return
	}

	if (w == 8 || w == 16) && TMPredictBytes(dst, ds, above, left, top, w) {
		return
	}

	t := archsimd.BroadcastInt32x4(int32(top))
	for y := range w {
		v := archsimd.BroadcastInt32x4(int32(left[y])).Sub(t)
		for x := 0; x < w; x += 4 {
			StorePixels4(dst[y*ds+x:], LoadPixels4(above[x:]).Add(v))
		}
	}
}

func loadN(b []byte, n int) archsimd.Uint8x16 {
	if n == 4 {
		return archsimd.Uint32x4{}.SetElem(0, binary.LittleEndian.Uint32(b)).ReshapeToUint8s()
	}
	return load8(b)
}

// slicesOverlap reports whether the first na elements of a and first nb
// elements of b overlap, using only O(1) safe pointer equality.
// Two slices sharing a backing array share the same tail element &s[:cap(s)][cap(s)-1]
// unless cap-clipped via 3-index slicing; callers do not pass cap-clipped
// aliases of the same backing buffer.
func slicesOverlap[T any](a, b []T, na, nb int) bool {
	if na <= 0 || nb <= 0 {
		return false
	}
	if &a[0] == &b[0] {
		return true
	}
	ca, cb := cap(a), cap(b)
	if &a[:ca][ca-1] == &b[:cb][cb-1] {
		if ca >= cb {
			return ca-cb < na
		}
		return cb-ca < nb
	}
	return false
}

// slicesOverlapExact extends slicesOverlap to handle small 3-index cap-clipped
// backing aliases (e.g. unit tests constructing buf[0:n:n] and buf[k:k+n:k+n]).
// On real codec planes (where at least one slice exceeds 256 elements), this
// still runs in O(1).
func slicesOverlapExact[T any](a, b []T, na, nb int) bool {
	if slicesOverlap(a, b, na, nb) {
		return true
	}
	if na <= 0 || nb <= 0 || cap(a) > 25000 || cap(b) > 25000 || (len(a) != cap(a) && len(b) != cap(b)) {
		return false
	}
	a0, b0 := &a[0], &b[0]
	for i := 1; i < na; i++ {
		if &a[i] == b0 {
			return true
		}
	}
	for j := 1; j < nb; j++ {
		if &b[j] == a0 {
			return true
		}
	}
	return false
}

func Sum(src []byte, ss, w, h int) int {
	if !Enabled {
		return SumScalar(src, ss, w, h)
	}

	var a archsimd.Int32x4
	tail := 0
	for y := range h {
		x := 0
		for ; x+8 <= w; x += 8 {
			v := widen8(load8(src[y*ss+x:]))
			a = a.Add(v.ExtendLo4ToInt32()).Add(high4(v))
		}
		for ; x < w; x++ {
			tail += int(src[y*ss+x])
		}
	}
	return int(sum32(a)) + tail
}

func Intra4(dst []byte, ds int, border *[16]byte, indices *[4][16]byte) {
	if !Enabled {
		Intra4Scalar(dst, ds, border, indices)
		return
	}

	v := archsimd.LoadUint8x16Array(border)
	var lo, hi archsimd.Int16x8
	for i := range 4 {
		p := permute16(v, archsimd.LoadUint8x16Array(&indices[i]))
		lo = lo.Add(widen8(p))
		hi = hi.Add(widen8(highBytes(p)))
	}
	round := archsimd.BroadcastInt16x8(2)
	a := packBytes(lo.Add(round).ShiftAllRight(2)).ReshapeToUint64s().GetElem(0)
	b := packBytes(hi.Add(round).ShiftAllRight(2)).ReshapeToUint64s().GetElem(0)
	binary.LittleEndian.PutUint32(dst, uint32(a))
	binary.LittleEndian.PutUint32(dst[ds:], uint32(a>>32))
	binary.LittleEndian.PutUint32(dst[2*ds:], uint32(b))
	binary.LittleEndian.PutUint32(dst[3*ds:], uint32(b>>32))
}
func FillBlock(dst []byte, ds, w, h int, value byte) {
	if !Enabled {
		FillBlockScalar(dst, ds, w, h, value)
		return
	}

	// Prove the full fixed-width window before stores. Declining retains
	// the original row-by-row bounds and partial-write panic behavior.
	if fillFixedRows && h > 1 && h <= 64 && uint(ds)>>30 == 0 && (w == 4 || w == 8 || w == 16) && (h-1)*ds+w <= len(dst) {
		v := archsimd.BroadcastUint8x16(value)
		if h&3 == 0 {
			d2, d3 := 2*ds, 3*ds
			switch w {
			case 16:
				for row := 0; row < h; row += 4 {
					at := dst[row*ds:]
					v.Store(at)
					v.Store(at[ds:])
					v.Store(at[d2:])
					v.Store(at[d3:])
				}
			case 8:
				word := v.ReshapeToUint64s().GetElem(0)
				for row := 0; row < h; row += 4 {
					at := dst[row*ds:]
					binary.LittleEndian.PutUint64(at, word)
					binary.LittleEndian.PutUint64(at[ds:], word)
					binary.LittleEndian.PutUint64(at[d2:], word)
					binary.LittleEndian.PutUint64(at[d3:], word)
				}
			case 4:
				word := v.ReshapeToUint32s().GetElem(0)
				for row := 0; row < h; row += 4 {
					at := dst[row*ds:]
					binary.LittleEndian.PutUint32(at, word)
					binary.LittleEndian.PutUint32(at[ds:], word)
					binary.LittleEndian.PutUint32(at[d2:], word)
					binary.LittleEndian.PutUint32(at[d3:], word)
				}
			}
			return
		}
		switch w {
		case 16:
			for row := range h {
				v.Store(dst[row*ds:])
			}
		case 8:
			word := v.ReshapeToUint64s().GetElem(0)
			for row := range h {
				binary.LittleEndian.PutUint64(dst[row*ds:], word)
			}
		case 4:
			word := v.ReshapeToUint32s().GetElem(0)
			for row := range h {
				binary.LittleEndian.PutUint32(dst[row*ds:], word)
			}
		}
		return
	}
	v := archsimd.BroadcastUint8x16(value)
	for y := range h {
		v.StorePart(dst[y*ds : y*ds+w])
	}
}
func RepeatRow(dst []byte, ds int, above []byte, w int) {
	if !Enabled {
		RepeatRowScalar(dst, ds, above, w)
		return
	}
	v := loadN(above, min(w, 8))
	if w == 16 {
		v = archsimd.LoadUint8x16(above)
	}
	for y := range w {
		v.StorePart(dst[y*ds : y*ds+w])
	}
}
func Horizontal(dst []byte, ds int, left []byte, w int) {
	if !Enabled {
		HorizontalScalar(dst, ds, left, w)
		return
	}
	for y := range w {
		v := archsimd.BroadcastUint8x16(left[y])
		v.StorePart(dst[y*ds : y*ds+w])
	}
}

func Mul16(a, b, out []int16, n int) {
	if !Enabled {
		Mul16Scalar(a, b, out, n)
		return
	}
	if n == 16 && len(a) >= 16 && len(b) >= 16 && len(out) >= 16 {
		// Load both halves before storing so partial aliasing between inputs
		// and out is always safe without an overlap check.
		a0 := archsimd.LoadInt16x8Array((*[8]int16)(a[0:8]))
		b0 := archsimd.LoadInt16x8Array((*[8]int16)(b[0:8]))
		a1 := archsimd.LoadInt16x8Array((*[8]int16)(a[8:16]))
		b1 := archsimd.LoadInt16x8Array((*[8]int16)(b[8:16]))
		a0.Mul(b0).StoreArray((*[8]int16)(out[0:8]))
		a1.Mul(b1).StoreArray((*[8]int16)(out[8:16]))
		return
	}
	i := 0
	for ; i+8 <= n; i += 8 {
		archsimd.LoadInt16x8(a[i:]).Mul(archsimd.LoadInt16x8(b[i:])).Store(out[i:])
	}
	for ; i < n; i++ {
		out[i] = a[i] * b[i]
	}
}

// Batch exceptionally tall strips to keep the signed vector sum exact in
// int32. Width is at most 64, so a batch sums at most 64*4096*255. SSE
// intentionally wraps modulo 2^32, matching StatsScalar.
func statsTallSIMD(src []byte, ss int, ref []byte, rs, w, h int) (int, uint32) {
	var totalSum int
	var totalSSE uint32
	for h > 4096 {
		sse, sum := pixelStatsSIMD(src, ss, ref, rs, w, 4096)
		totalSum += int(sum)
		totalSSE += sse
		src, ref = src[4096*ss:], ref[4096*rs:]
		h -= 4096
	}
	sse, sum := pixelStatsSIMD(src, ss, ref, rs, w, h)
	return totalSum + int(sum), totalSSE + sse
}
