// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/pixel/scalar.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

// Scalar entry points for non-experimental and purego builds.
//go:build !goexperiment.simd || (!arm64 && !amd64) || purego

package pixel

func Stats(src []byte, ss int, ref []byte, rs, w, h int) (sum int, sse uint32) {
	return StatsScalar(src, ss, ref, rs, w, h)
}

func Filter(src []byte, ss int, dst []byte, ds, w, h, step int, taps []int16) {
	FilterScalar(src, ss, dst, ds, w, h, step, taps)
}
func FilterBilinear(src []byte, ss int, dst []byte, ds, w, h, step int, t0, t1 uint8) {
	taps := [2]int16{int16(t0), int16(t1)}
	FilterScalar(src, ss, dst, ds, w, h, step, taps[:])
}
func Average(src []byte, ss int, dst []byte, ds, w, h int) { AverageScalar(src, ss, dst, ds, w, h) }

func AddConstant8x8InPlace(dst []byte, stride, delta int) {
	AddConstantScalar(dst, stride, dst, stride, 8, 8, delta)
}
func AddConstant16x16InPlace(dst []byte, stride, delta int) {
	AddConstantScalar(dst, stride, dst, stride, 16, 16, delta)
}
func AddLumaDC16x16InPlace(dst []byte, stride int, dcs *[16]int16) {
	for br := range 4 {
		for bc := range 4 {
			delta := (int(dcs[br*4+bc]) + 4) >> 3
			if delta != 0 {
				off := br*4*stride + bc*4
				AddConstantScalar(dst[off:], stride, dst[off:], stride, 4, 4, delta)
			}
		}
	}
}

func AddConstant(pred []byte, ps int, dst []byte, ds, w, h, delta int) {
	AddConstantScalar(pred, ps, dst, ds, w, h, delta)
}
func TMPredict(dst []byte, ds int, above, left []byte, top byte, w int) {
	TMPredictScalar(dst, ds, above, left, top, w)
}

func Sum(src []byte, ss, w, h int) (sum int) { return SumScalar(src, ss, w, h) }

func FillBlock(dst []byte, ds, w, h int, v byte)     { FillBlockScalar(dst, ds, w, h, v) }
func RepeatRow(dst []byte, ds int, a []byte, w int)  { RepeatRowScalar(dst, ds, a, w) }
func Horizontal(dst []byte, ds int, l []byte, w int) { HorizontalScalar(dst, ds, l, w) }
func Mul16(a, b, out []int16, n int)                 { Mul16Scalar(a, b, out, n) }
