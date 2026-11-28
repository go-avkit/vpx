// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/pixel/scalar_reference.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

// Independent scalar pixel kernels, also used for CPUs without AVX2.
package pixel

import (
	"encoding/binary"
)

var filterClipLUT = func() [512]byte {
	var lut [512]byte
	for i := range 512 {
		v := i - 128
		if v < 0 {
			v = 0
		} else if v > 255 {
			v = 255
		}
		lut[i] = byte(v)
	}
	return lut
}()

func StatsScalar(src []byte, ss int, ref []byte, rs, w, h int) (sum int, sse uint32) {
	if w <= 0 || h <= 0 {
		return 0, 0
	}
	switch w {
	case 16:
		var sum0, sum1, sse0, sse1, sse2, sse3 int
		si, ri := 0, 0
		for range h {
			s := (*[16]byte)(src[si : si+16])
			r := (*[16]byte)(ref[ri : ri+16])
			d0 := int(s[0]) - int(r[0])
			d1 := int(s[1]) - int(r[1])
			d2 := int(s[2]) - int(r[2])
			d3 := int(s[3]) - int(r[3])
			sum0 += d0 + d1 + d2 + d3
			sse0 += d0 * d0
			sse1 += d1 * d1
			sse2 += d2 * d2
			sse3 += d3 * d3
			d4 := int(s[4]) - int(r[4])
			d5 := int(s[5]) - int(r[5])
			d6 := int(s[6]) - int(r[6])
			d7 := int(s[7]) - int(r[7])
			sum1 += d4 + d5 + d6 + d7
			sse0 += d4 * d4
			sse1 += d5 * d5
			sse2 += d6 * d6
			sse3 += d7 * d7
			d8 := int(s[8]) - int(r[8])
			d9 := int(s[9]) - int(r[9])
			d10 := int(s[10]) - int(r[10])
			d11 := int(s[11]) - int(r[11])
			sum0 += d8 + d9 + d10 + d11
			sse0 += d8 * d8
			sse1 += d9 * d9
			sse2 += d10 * d10
			sse3 += d11 * d11
			d12 := int(s[12]) - int(r[12])
			d13 := int(s[13]) - int(r[13])
			d14 := int(s[14]) - int(r[14])
			d15 := int(s[15]) - int(r[15])
			sum1 += d12 + d13 + d14 + d15
			sse0 += d12 * d12
			sse1 += d13 * d13
			sse2 += d14 * d14
			sse3 += d15 * d15
			si += ss
			ri += rs
		}
		return sum0 + sum1, uint32(sse0 + sse1 + sse2 + sse3)
	case 32, 64:
		var sum0, sum1, sse0, sse1, sse2, sse3 int
		si, ri := 0, 0
		for range h {
			sRow := src[si : si+w]
			rRow := ref[ri : ri+w]
			for x := 0; x < w; x += 16 {
				s := (*[16]byte)(sRow[x : x+16])
				r := (*[16]byte)(rRow[x : x+16])
				d0 := int(s[0]) - int(r[0])
				d1 := int(s[1]) - int(r[1])
				d2 := int(s[2]) - int(r[2])
				d3 := int(s[3]) - int(r[3])
				sum0 += d0 + d1 + d2 + d3
				sse0 += d0 * d0
				sse1 += d1 * d1
				sse2 += d2 * d2
				sse3 += d3 * d3
				d4 := int(s[4]) - int(r[4])
				d5 := int(s[5]) - int(r[5])
				d6 := int(s[6]) - int(r[6])
				d7 := int(s[7]) - int(r[7])
				sum1 += d4 + d5 + d6 + d7
				sse0 += d4 * d4
				sse1 += d5 * d5
				sse2 += d6 * d6
				sse3 += d7 * d7
				d8 := int(s[8]) - int(r[8])
				d9 := int(s[9]) - int(r[9])
				d10 := int(s[10]) - int(r[10])
				d11 := int(s[11]) - int(r[11])
				sum0 += d8 + d9 + d10 + d11
				sse0 += d8 * d8
				sse1 += d9 * d9
				sse2 += d10 * d10
				sse3 += d11 * d11
				d12 := int(s[12]) - int(r[12])
				d13 := int(s[13]) - int(r[13])
				d14 := int(s[14]) - int(r[14])
				d15 := int(s[15]) - int(r[15])
				sum1 += d12 + d13 + d14 + d15
				sse0 += d12 * d12
				sse1 += d13 * d13
				sse2 += d14 * d14
				sse3 += d15 * d15
			}
			si += ss
			ri += rs
		}
		return sum0 + sum1, uint32(sse0 + sse1 + sse2 + sse3)
	case 8:
		var sum0, sum1, sse0, sse1, sse2, sse3 int
		si, ri := 0, 0
		for range h {
			s := src[si : si+8]
			r := ref[ri : ri+8]
			_ = s[7]
			_ = r[7]
			d0 := int(s[0]) - int(r[0])
			d1 := int(s[1]) - int(r[1])
			d2 := int(s[2]) - int(r[2])
			d3 := int(s[3]) - int(r[3])
			sum0 += d0 + d1 + d2 + d3
			sse0 += d0 * d0
			sse1 += d1 * d1
			sse2 += d2 * d2
			sse3 += d3 * d3
			d4 := int(s[4]) - int(r[4])
			d5 := int(s[5]) - int(r[5])
			d6 := int(s[6]) - int(r[6])
			d7 := int(s[7]) - int(r[7])
			sum1 += d4 + d5 + d6 + d7
			sse0 += d4 * d4
			sse1 += d5 * d5
			sse2 += d6 * d6
			sse3 += d7 * d7
			si += ss
			ri += rs
		}
		return sum0 + sum1, uint32(sse0 + sse1 + sse2 + sse3)
	case 4:
		var sum0, sse0, sse1, sse2, sse3 int
		si, ri := 0, 0
		for range h {
			s := src[si : si+4]
			r := ref[ri : ri+4]
			_ = s[3]
			_ = r[3]
			d0 := int(s[0]) - int(r[0])
			d1 := int(s[1]) - int(r[1])
			d2 := int(s[2]) - int(r[2])
			d3 := int(s[3]) - int(r[3])
			sum0 += d0 + d1 + d2 + d3
			sse0 += d0 * d0
			sse1 += d1 * d1
			sse2 += d2 * d2
			sse3 += d3 * d3
			si += ss
			ri += rs
		}
		return sum0, uint32(sse0 + sse1 + sse2 + sse3)
	}
	if w&7 == 0 {
		var sum0, sum1, sse0, sse1, sse2, sse3 int
		si, ri := 0, 0
		for range h {
			s := src[si : si+w]
			r := ref[ri : ri+w]
			for x := 0; x < w; x += 8 {
				sx := s[x : x+8]
				rx := r[x : x+8]
				_ = sx[7]
				_ = rx[7]
				d0 := int(sx[0]) - int(rx[0])
				d1 := int(sx[1]) - int(rx[1])
				d2 := int(sx[2]) - int(rx[2])
				d3 := int(sx[3]) - int(rx[3])
				sum0 += d0 + d1 + d2 + d3
				sse0 += d0 * d0
				sse1 += d1 * d1
				sse2 += d2 * d2
				sse3 += d3 * d3
				d4 := int(sx[4]) - int(rx[4])
				d5 := int(sx[5]) - int(rx[5])
				d6 := int(sx[6]) - int(rx[6])
				d7 := int(sx[7]) - int(rx[7])
				sum1 += d4 + d5 + d6 + d7
				sse0 += d4 * d4
				sse1 += d5 * d5
				sse2 += d6 * d6
				sse3 += d7 * d7
			}
			si += ss
			ri += rs
		}
		return sum0 + sum1, uint32(sse0 + sse1 + sse2 + sse3)
	}
	si, ri := 0, 0
	for range h {
		s := src[si : si+w]
		r := ref[ri : ri+w]
		for x := range w {
			d := int(s[x]) - int(r[x])
			sum += d
			sse += uint32(d * d)
		}
		si += ss
		ri += rs
	}
	return
}

func filter2HorizSWAR(src []byte, ss int, dst []byte, ds, w, h, t0, t1 int) {
	const (
		maskFE   = uint64(0xfefefefefefefefe)
		mask00FF = uint64(0x00ff00ff00ff00ff)
		maskFF00 = uint64(0xff00ff00ff00ff00)
		bias64   = uint64(0x0040004000400040)
	)
	si, di := 0, 0
	if t0 == 64 && t1 == 64 {
		for range h {
			s := src[si : si+w+1]
			d := dst[di : di+w]
			x := 0
			for ; x+7 < w; x += 8 {
				a := binary.LittleEndian.Uint64(s[x:])
				b := binary.LittleEndian.Uint64(s[x+1:])
				binary.LittleEndian.PutUint64(d[x:], (a|b)-(((a^b)&maskFE)>>1))
			}
			for ; x < w; x++ {
				d[x] = byte((int(s[x]) + int(s[x+1]) + 1) >> 1)
			}
			si += ss
			di += ds
		}
		return
	}
	f0, f1 := uint64(t0), uint64(t1)
	for range h {
		s := src[si : si+w+1]
		d := dst[di : di+w]
		x := 0
		for ; x+7 < w; x += 8 {
			w0 := binary.LittleEndian.Uint64(s[x:])
			w1 := binary.LittleEndian.Uint64(s[x+1:])
			lo := (((w0&mask00FF)*f0 + (w1&mask00FF)*f1 + bias64) >> 7) & mask00FF
			hi := ((((w0>>8)&mask00FF)*f0 + ((w1>>8)&mask00FF)*f1 + bias64) << 1) & maskFF00
			binary.LittleEndian.PutUint64(d[x:], lo|hi)
		}
		for ; x < w; x++ {
			d[x] = byte((int(s[x])*t0 + int(s[x+1])*t1 + 64) >> 7)
		}
		si += ss
		di += ds
	}
}

func filter2VertSWAR(src []byte, ss int, dst []byte, ds, w, h, step, t0, t1 int) {
	const (
		maskFE   = uint64(0xfefefefefefefefe)
		mask00FF = uint64(0x00ff00ff00ff00ff)
		maskFF00 = uint64(0xff00ff00ff00ff00)
		bias64   = uint64(0x0040004000400040)
	)
	si, di := 0, 0
	if t0 == 64 && t1 == 64 {
		for range h {
			r0 := src[si : si+w]
			r1 := src[si+step : si+step+w]
			d := dst[di : di+w]
			x := 0
			for ; x+7 < w; x += 8 {
				a := binary.LittleEndian.Uint64(r0[x:])
				b := binary.LittleEndian.Uint64(r1[x:])
				binary.LittleEndian.PutUint64(d[x:], (a|b)-(((a^b)&maskFE)>>1))
			}
			for ; x < w; x++ {
				d[x] = byte((int(r0[x]) + int(r1[x]) + 1) >> 1)
			}
			si += ss
			di += ds
		}
		return
	}
	f0, f1 := uint64(t0), uint64(t1)
	for range h {
		r0 := src[si : si+w]
		r1 := src[si+step : si+step+w]
		d := dst[di : di+w]
		x := 0
		for ; x+7 < w; x += 8 {
			w0 := binary.LittleEndian.Uint64(r0[x:])
			w1 := binary.LittleEndian.Uint64(r1[x:])
			lo := (((w0&mask00FF)*f0 + (w1&mask00FF)*f1 + bias64) >> 7) & mask00FF
			hi := ((((w0>>8)&mask00FF)*f0 + ((w1>>8)&mask00FF)*f1 + bias64) << 1) & maskFF00
			binary.LittleEndian.PutUint64(d[x:], lo|hi)
		}
		for ; x < w; x++ {
			d[x] = byte((int(r0[x])*t0 + int(r1[x])*t1 + 64) >> 7)
		}
		si += ss
		di += ds
	}
}

func filter8HorizSWAR(src []byte, ss int, dst []byte, ds, w, h, t0, t1, t2, t3, t4, t5, t6, t7 int) {
	const (
		mask00FF = uint64(0x00ff00ff00ff00ff)
		bias4040 = uint64(0x4040404040404040)
	)
	n0, p1, n2, p3 := uint64(-t0), uint64(t1), uint64(-t2), uint64(t3)
	p4, n5, p6, n7 := uint64(t4), uint64(-t5), uint64(t6), uint64(-t7)
	lut := &filterClipLUT
	si, di := 0, 0
	for range h {
		s := src[si : si+w+7]
		d := dst[di : di+w]
		x := 0
		for ; x+7 < w; x += 8 {
			w0 := binary.LittleEndian.Uint64(s[x:])
			w1 := binary.LittleEndian.Uint64(s[x+1:])
			w2 := binary.LittleEndian.Uint64(s[x+2:])
			w3 := binary.LittleEndian.Uint64(s[x+3:])
			w4 := binary.LittleEndian.Uint64(s[x+4:])
			w5 := binary.LittleEndian.Uint64(s[x+5:])
			w6 := binary.LittleEndian.Uint64(s[x+6:])
			w7 := binary.LittleEndian.Uint64(s[x+7:])
			accLo := bias4040 + (w1&mask00FF)*p1 + (w3&mask00FF)*p3 + (w4&mask00FF)*p4 + (w6&mask00FF)*p6 -
				(w0&mask00FF)*n0 - (w2&mask00FF)*n2 - (w5&mask00FF)*n5 - (w7&mask00FF)*n7
			accHi := bias4040 + ((w1>>8)&mask00FF)*p1 + ((w3>>8)&mask00FF)*p3 + ((w4>>8)&mask00FF)*p4 + ((w6>>8)&mask00FF)*p6 -
				((w0>>8)&mask00FF)*n0 - ((w2>>8)&mask00FF)*n2 - ((w5>>8)&mask00FF)*n5 - ((w7>>8)&mask00FF)*n7
			out := uint64(lut[(accLo>>7)&0x1ff]) |
				uint64(lut[(accHi>>7)&0x1ff])<<8 |
				uint64(lut[(accLo>>23)&0x1ff])<<16 |
				uint64(lut[(accHi>>23)&0x1ff])<<24 |
				uint64(lut[(accLo>>39)&0x1ff])<<32 |
				uint64(lut[(accHi>>39)&0x1ff])<<40 |
				uint64(lut[(accLo>>55)&0x1ff])<<48 |
				uint64(lut[(accHi>>55)&0x1ff])<<56
			binary.LittleEndian.PutUint64(d[x:], out)
		}
		for ; x < w; x++ {
			v := int(s[x])*t0 + int(s[x+1])*t1 + int(s[x+2])*t2 + int(s[x+3])*t3 +
				int(s[x+4])*t4 + int(s[x+5])*t5 + int(s[x+6])*t6 + int(s[x+7])*t7 + 64
			d[x] = byte(min(max(v>>7, 0), 255))
		}
		si += ss
		di += ds
	}
}

func filter8VertSWAR(src []byte, ss int, dst []byte, ds, w, h, step, t0, t1, t2, t3, t4, t5, t6, t7 int) {
	const (
		mask00FF = uint64(0x00ff00ff00ff00ff)
		bias4040 = uint64(0x4040404040404040)
	)
	n0, p1, n2, p3 := uint64(-t0), uint64(t1), uint64(-t2), uint64(t3)
	p4, n5, p6, n7 := uint64(t4), uint64(-t5), uint64(t6), uint64(-t7)
	lut := &filterClipLUT
	si, di := 0, 0
	s1, s2, s3, s4, s5, s6, s7 := step, 2*step, 3*step, 4*step, 5*step, 6*step, 7*step
	for range h {
		r0 := src[si : si+w]
		r1 := src[si+s1 : si+s1+w]
		r2 := src[si+s2 : si+s2+w]
		r3 := src[si+s3 : si+s3+w]
		r4 := src[si+s4 : si+s4+w]
		r5 := src[si+s5 : si+s5+w]
		r6 := src[si+s6 : si+s6+w]
		r7 := src[si+s7 : si+s7+w]
		d := dst[di : di+w]
		x := 0
		for ; x+7 < w; x += 8 {
			w0 := binary.LittleEndian.Uint64(r0[x:])
			w1 := binary.LittleEndian.Uint64(r1[x:])
			w2 := binary.LittleEndian.Uint64(r2[x:])
			w3 := binary.LittleEndian.Uint64(r3[x:])
			w4 := binary.LittleEndian.Uint64(r4[x:])
			w5 := binary.LittleEndian.Uint64(r5[x:])
			w6 := binary.LittleEndian.Uint64(r6[x:])
			w7 := binary.LittleEndian.Uint64(r7[x:])
			accLo := bias4040 + (w1&mask00FF)*p1 + (w3&mask00FF)*p3 + (w4&mask00FF)*p4 + (w6&mask00FF)*p6 -
				(w0&mask00FF)*n0 - (w2&mask00FF)*n2 - (w5&mask00FF)*n5 - (w7&mask00FF)*n7
			accHi := bias4040 + ((w1>>8)&mask00FF)*p1 + ((w3>>8)&mask00FF)*p3 + ((w4>>8)&mask00FF)*p4 + ((w6>>8)&mask00FF)*p6 -
				((w0>>8)&mask00FF)*n0 - ((w2>>8)&mask00FF)*n2 - ((w5>>8)&mask00FF)*n5 - ((w7>>8)&mask00FF)*n7
			out := uint64(lut[(accLo>>7)&0x1ff]) |
				uint64(lut[(accHi>>7)&0x1ff])<<8 |
				uint64(lut[(accLo>>23)&0x1ff])<<16 |
				uint64(lut[(accHi>>23)&0x1ff])<<24 |
				uint64(lut[(accLo>>39)&0x1ff])<<32 |
				uint64(lut[(accHi>>39)&0x1ff])<<40 |
				uint64(lut[(accLo>>55)&0x1ff])<<48 |
				uint64(lut[(accHi>>55)&0x1ff])<<56
			binary.LittleEndian.PutUint64(d[x:], out)
		}
		for ; x < w; x++ {
			v := int(r0[x])*t0 + int(r1[x])*t1 + int(r2[x])*t2 + int(r3[x])*t3 +
				int(r4[x])*t4 + int(r5[x])*t5 + int(r6[x])*t6 + int(r7[x])*t7 + 64
			d[x] = byte(min(max(v>>7, 0), 255))
		}
		si += ss
		di += ds
	}
}

func FilterScalar(src []byte, ss int, dst []byte, ds, w, h, step int, taps []int16) {
	if w <= 0 || h <= 0 {
		return
	}
	switch len(taps) {
	case 8:
		t0, t1, t2, t3 := int(taps[0]), int(taps[1]), int(taps[2]), int(taps[3])
		t4, t5, t6, t7 := int(taps[4]), int(taps[5]), int(taps[6]), int(taps[7])
		if step == 1 {
			if t0|t1|t2|t5|t6|t7 == 0 {
				if t3 >= 0 && t4 >= 0 && t3+t4 == 128 && w >= 8 {
					filter2HorizSWAR(src[3:], ss, dst, ds, w, h, t3, t4)
					return
				}
				si, di := 3, 0
				for range h {
					s := src[si : si+w+1]
					d := dst[di : di+w]
					x := 0
					for ; x+3 < w; x += 4 {
						s0, s1, s2, s3, s4 := int(s[x]), int(s[x+1]), int(s[x+2]), int(s[x+3]), int(s[x+4])
						d[x] = byte(min(max((s0*t3+s1*t4+64)>>7, 0), 255))
						d[x+1] = byte(min(max((s1*t3+s2*t4+64)>>7, 0), 255))
						d[x+2] = byte(min(max((s2*t3+s3*t4+64)>>7, 0), 255))
						d[x+3] = byte(min(max((s3*t3+s4*t4+64)>>7, 0), 255))
					}
					for ; x < w; x++ {
						d[x] = byte(min(max((int(s[x])*t3+int(s[x+1])*t4+64)>>7, 0), 255))
					}
					si += ss
					di += ds
				}
				return
			}
			if w >= 8 && t0 <= 0 && t1 >= 0 && t2 <= 0 && t3 >= 0 && t4 >= 0 && t5 <= 0 && t6 >= 0 && t7 <= 0 &&
				(t1+t3+t4+t6)*255 <= 49087 && -(t0+t2+t5+t7)*255 <= 16448 {
				filter8HorizSWAR(src, ss, dst, ds, w, h, t0, t1, t2, t3, t4, t5, t6, t7)
				return
			}
			si, di := 0, 0
			for range h {
				s := src[si : si+w+7]
				d := dst[di : di+w]
				for x := range w {
					v := int(s[x])*t0 + int(s[x+1])*t1 + int(s[x+2])*t2 + int(s[x+3])*t3 +
						int(s[x+4])*t4 + int(s[x+5])*t5 + int(s[x+6])*t6 + int(s[x+7])*t7 + 64
					d[x] = byte(min(max(v>>7, 0), 255))
				}
				si += ss
				di += ds
			}
			return
		}
		if t0|t1|t2|t5|t6|t7 == 0 {
			if t3 >= 0 && t4 >= 0 && t3+t4 == 128 && w >= 8 {
				filter2VertSWAR(src[3*step:], ss, dst, ds, w, h, step, t3, t4)
				return
			}
			si, di := 3*step, 0
			for range h {
				r0 := src[si : si+w]
				r1 := src[si+step : si+step+w]
				d := dst[di : di+w]
				for x := range w {
					d[x] = byte(min(max((int(r0[x])*t3+int(r1[x])*t4+64)>>7, 0), 255))
				}
				si += ss
				di += ds
			}
			return
		}
		if w >= 8 && t0 <= 0 && t1 >= 0 && t2 <= 0 && t3 >= 0 && t4 >= 0 && t5 <= 0 && t6 >= 0 && t7 <= 0 &&
			(t1+t3+t4+t6)*255 <= 49087 && -(t0+t2+t5+t7)*255 <= 16448 {
			filter8VertSWAR(src, ss, dst, ds, w, h, step, t0, t1, t2, t3, t4, t5, t6, t7)
			return
		}
		si, di := 0, 0
		s1, s2, s3, s4, s5, s6, s7 := step, 2*step, 3*step, 4*step, 5*step, 6*step, 7*step
		for range h {
			r0 := src[si : si+w]
			r1 := src[si+s1 : si+s1+w]
			r2 := src[si+s2 : si+s2+w]
			r3 := src[si+s3 : si+s3+w]
			r4 := src[si+s4 : si+s4+w]
			r5 := src[si+s5 : si+s5+w]
			r6 := src[si+s6 : si+s6+w]
			r7 := src[si+s7 : si+s7+w]
			d := dst[di : di+w]
			for x := range w {
				v := int(r0[x])*t0 + int(r1[x])*t1 + int(r2[x])*t2 + int(r3[x])*t3 +
					int(r4[x])*t4 + int(r5[x])*t5 + int(r6[x])*t6 + int(r7[x])*t7 + 64
				d[x] = byte(min(max(v>>7, 0), 255))
			}
			si += ss
			di += ds
		}
		return
	case 2:
		t0, t1 := int(taps[0]), int(taps[1])
		if step == 1 {
			if t0 >= 0 && t1 >= 0 && t0+t1 == 128 && w >= 8 {
				filter2HorizSWAR(src, ss, dst, ds, w, h, t0, t1)
				return
			}
			si, di := 0, 0
			for range h {
				s := src[si : si+w+1]
				d := dst[di : di+w]
				for x := range w {
					d[x] = byte(min(max((int(s[x])*t0+int(s[x+1])*t1+64)>>7, 0), 255))
				}
				si += ss
				di += ds
			}
			return
		}
		if t0 >= 0 && t1 >= 0 && t0+t1 == 128 && w >= 8 {
			filter2VertSWAR(src, ss, dst, ds, w, h, step, t0, t1)
			return
		}
		si, di := 0, 0
		for range h {
			r0 := src[si : si+w]
			r1 := src[si+step : si+step+w]
			d := dst[di : di+w]
			for x := range w {
				d[x] = byte(min(max((int(r0[x])*t0+int(r1[x])*t1+64)>>7, 0), 255))
			}
			si += ss
			di += ds
		}
		return
	case 6:
		t0, t1, t2, t3, t4, t5 := int(taps[0]), int(taps[1]), int(taps[2]), int(taps[3]), int(taps[4]), int(taps[5])
		si, di := 0, 0
		if step == 1 {
			for range h {
				s := src[si : si+w+5]
				d := dst[di : di+w]
				x := 0
				for ; x+3 < w; x += 4 {
					s0, s1, s2, s3, s4, s5 := int(s[x]), int(s[x+1]), int(s[x+2]), int(s[x+3]), int(s[x+4]), int(s[x+5])
					s6, s7, s8 := int(s[x+6]), int(s[x+7]), int(s[x+8])
					d[x] = byte(min(max((s0*t0+s1*t1+s2*t2+s3*t3+s4*t4+s5*t5+64)>>7, 0), 255))
					d[x+1] = byte(min(max((s1*t0+s2*t1+s3*t2+s4*t3+s5*t4+s6*t5+64)>>7, 0), 255))
					d[x+2] = byte(min(max((s2*t0+s3*t1+s4*t2+s5*t3+s6*t4+s7*t5+64)>>7, 0), 255))
					d[x+3] = byte(min(max((s3*t0+s4*t1+s5*t2+s6*t3+s7*t4+s8*t5+64)>>7, 0), 255))
				}
				for ; x < w; x++ {
					v := int(s[x])*t0 + int(s[x+1])*t1 + int(s[x+2])*t2 + int(s[x+3])*t3 + int(s[x+4])*t4 + int(s[x+5])*t5 + 64
					d[x] = byte(min(max(v>>7, 0), 255))
				}
				si += ss
				di += ds
			}
			return
		}
		s1, s2, s3, s4, s5 := step, 2*step, 3*step, 4*step, 5*step
		for range h {
			r0 := src[si : si+w]
			r1 := src[si+s1 : si+s1+w]
			r2 := src[si+s2 : si+s2+w]
			r3 := src[si+s3 : si+s3+w]
			r4 := src[si+s4 : si+s4+w]
			r5 := src[si+s5 : si+s5+w]
			d := dst[di : di+w]
			for x := range w {
				v := int(r0[x])*t0 + int(r1[x])*t1 + int(r2[x])*t2 + int(r3[x])*t3 + int(r4[x])*t4 + int(r5[x])*t5 + 64
				d[x] = byte(min(max(v>>7, 0), 255))
			}
			si += ss
			di += ds
		}
		return
	}
	for y := range h {
		for x := range w {
			v := 64
			for k, c := range taps {
				v += int(src[y*ss+x+k*step]) * int(c)
			}
			dst[y*ds+x] = byte(min(max(v>>7, 0), 255))
		}
	}
}

func AverageScalar(src []byte, ss int, dst []byte, ds, w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	const maskFE = uint64(0xfefefefefefefefe)
	si, di := 0, 0
	for range h {
		s := src[si : si+w]
		d := dst[di : di+w]
		x := 0
		for ; x+7 < w; x += 8 {
			a := binary.LittleEndian.Uint64(s[x:])
			b := binary.LittleEndian.Uint64(d[x:])
			avg := (a | b) - (((a ^ b) & maskFE) >> 1)
			binary.LittleEndian.PutUint64(d[x:], avg)
		}
		for ; x < w; x++ {
			d[x] = byte((int(s[x]) + int(d[x]) + 1) >> 1)
		}
		si += ss
		di += ds
	}
}

func AddConstantScalar(pred []byte, ps int, dst []byte, ds, w, h, delta int) {
	if w <= 0 || h <= 0 {
		return
	}
	if delta == 0 {
		if &pred[0] != &dst[0] || ps != ds {
			pi, di := 0, 0
			for range h {
				copy(dst[di:di+w], pred[pi:pi+w])
				pi += ps
				di += ds
			}
		}
		return
	}
	pi, di := 0, 0
	if w&7 == 0 {
		for range h {
			p := pred[pi : pi+w]
			d := dst[di : di+w]
			for x := 0; x < w; x += 8 {
				px := p[x : x+8]
				dx := d[x : x+8]
				_ = px[7]
				_ = dx[7]
				dx[0] = byte(min(max(int(px[0])+delta, 0), 255))
				dx[1] = byte(min(max(int(px[1])+delta, 0), 255))
				dx[2] = byte(min(max(int(px[2])+delta, 0), 255))
				dx[3] = byte(min(max(int(px[3])+delta, 0), 255))
				dx[4] = byte(min(max(int(px[4])+delta, 0), 255))
				dx[5] = byte(min(max(int(px[5])+delta, 0), 255))
				dx[6] = byte(min(max(int(px[6])+delta, 0), 255))
				dx[7] = byte(min(max(int(px[7])+delta, 0), 255))
			}
			pi += ps
			di += ds
		}
		return
	}
	if w == 4 {
		for range h {
			p := pred[pi : pi+4]
			d := dst[di : di+4]
			_ = p[3]
			_ = d[3]
			d[0] = byte(min(max(int(p[0])+delta, 0), 255))
			d[1] = byte(min(max(int(p[1])+delta, 0), 255))
			d[2] = byte(min(max(int(p[2])+delta, 0), 255))
			d[3] = byte(min(max(int(p[3])+delta, 0), 255))
			pi += ps
			di += ds
		}
		return
	}
	for range h {
		p := pred[pi : pi+w]
		d := dst[di : di+w]
		for x := range w {
			d[x] = byte(min(max(int(p[x])+delta, 0), 255))
		}
		pi += ps
		di += ds
	}
}

func TMPredictScalar(dst []byte, ds int, above, left []byte, top byte, w int) {
	for y := range w {
		for x := range w {
			dst[y*ds+x] = byte(min(max(int(above[x])+int(left[y])-int(top), 0), 255))
		}
	}
}

func SumScalar(src []byte, ss, w, h int) (sum int) {
	if w <= 0 || h <= 0 {
		return 0
	}
	var s0, s1, s2, s3 int
	si := 0
	for range h {
		s := src[si : si+w]
		x := 0
		for ; x+7 < w; x += 8 {
			sx := s[x : x+8]
			_ = sx[7]
			s0 += int(sx[0]) + int(sx[4])
			s1 += int(sx[1]) + int(sx[5])
			s2 += int(sx[2]) + int(sx[6])
			s3 += int(sx[3]) + int(sx[7])
		}
		for ; x < w; x++ {
			s0 += int(s[x])
		}
		si += ss
	}
	return s0 + s1 + s2 + s3
}

func Intra4Scalar(dst []byte, ds int, b *[16]byte, indices *[4][16]byte) {
	for i := range 16 {
		sum := 2 + int(b[indices[0][i]]) + int(b[indices[1][i]]) + int(b[indices[2][i]]) + int(b[indices[3][i]])
		dst[(i>>2)*ds+(i&3)] = byte(sum >> 2)
	}
}

func FillBlockScalar(dst []byte, ds, w, h int, v byte) {
	if w > 0 && h > 0 && ds >= 0 && len(dst) >= w && (h == 1 || ds <= (len(dst)-w)/(h-1)) {
		v64 := uint64(v) * 0x0101010101010101
		di := 0
		for range h {
			d := dst[di : di+w]
			x := 0
			for ; x+7 < w; x += 8 {
				binary.LittleEndian.PutUint64(d[x:], v64)
			}
			for ; x < w; x++ {
				d[x] = v
			}
			di += ds
		}
		return
	}
	for y := range h {
		for x := range w {
			dst[y*ds+x] = v
		}
	}
}

func RepeatRowScalar(dst []byte, ds int, a []byte, w int) {
	src := a[:w]
	di := 0
	for range w {
		copy(dst[di:di+w], src)
		di += ds
	}
}

func HorizontalScalar(dst []byte, ds int, l []byte, w int) {
	if w <= 0 {
		return
	}
	l = l[:w]
	di := 0
	for y := range w {
		v := l[y]
		v64 := uint64(v) * 0x0101010101010101
		d := dst[di : di+w]
		x := 0
		for ; x+7 < w; x += 8 {
			binary.LittleEndian.PutUint64(d[x:], v64)
		}
		for ; x < w; x++ {
			d[x] = v
		}
		di += ds
	}
}

func Mul16Scalar(a, b, out []int16, n int) {
	if n <= 0 {
		return
	}
	a = a[:n]
	b = b[:n]
	out = out[:n]
	i := 0
	for ; i+3 < n; i += 4 {
		out[i] = a[i] * b[i]
		out[i+1] = a[i+1] * b[i+1]
		out[i+2] = a[i+2] * b[i+2]
		out[i+3] = a[i+3] * b[i+3]
	}
	for ; i < n; i++ {
		out[i] = a[i] * b[i]
	}
}
