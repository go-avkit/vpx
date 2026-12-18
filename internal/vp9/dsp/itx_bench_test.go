package dsp

import "testing"

// Per-call cost of the VP9 inverse transforms, same shapes and coefficient
// pattern as gav-vpx-measure/itxbench/itxbench.c (libvpx v1.17.0), so the two
// tables can be set side by side.

func itxBenchIn(n, k int) []int16 {
	in := make([]int16, n*n)
	rs := uint32(12345)
	for r := 0; r < k; r++ {
		for c := 0; c < k; c++ {
			rs = rs*1664525 + 1013904223
			in[r*n+c] = int16(int(rs>>8)%401 - 200)
		}
	}
	return in
}

func benchItx(b *testing.B, n, k int, f func(in []int16, dst []byte, stride int)) {
	in := itxBenchIn(n, k)
	dst := make([]byte, 64*64)
	for i := range dst {
		dst[i] = 128
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f(in, dst, 64)
	}
}

func BenchmarkItx(b *testing.B) {
	type c struct {
		name string
		n, k int
		f    func([]int16, []byte, int)
	}
	cases := []c{
		{"idct4x4_16", 4, 4, Idct4x4_16Add},
		{"idct8x8_64", 8, 8, Idct8x8_64Add},
		{"idct8x8_12", 8, 4, Idct8x8_12Add},
		{"idct16x16_256", 16, 16, Idct16x16_256Add},
		{"idct16x16_38", 16, 8, Idct16x16_38Add},
		{"idct16x16_10", 16, 4, Idct16x16_10Add},
		{"idct32x32_1024", 32, 32, Idct32x32_1024Add},
		{"idct32x32_135", 32, 16, Idct32x32_135Add},
		{"idct32x32_34", 32, 8, Idct32x32_34Add},
	}
	for t := 1; t <= 3; t++ {
		t := t
		cases = append(cases,
			c{"iht4x4_16_t" + string(rune('0'+t)), 4, 4, func(i []int16, d []byte, s int) { Iht4x4_16Add(i, d, s, t) }},
			c{"iht8x8_64_t" + string(rune('0'+t)), 8, 8, func(i []int16, d []byte, s int) { Iht8x8_64Add(i, d, s, t) }},
			c{"iht16x16_256_t" + string(rune('0'+t)), 16, 16, func(i []int16, d []byte, s int) { Iht16x16_256Add(i, d, s, t) }},
		)
	}
	for _, x := range cases {
		b.Run(x.name, func(b *testing.B) { benchItx(b, x.n, x.k, x.f) })
	}
}
