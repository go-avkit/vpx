// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

//go:build goexperiment.simd && amd64 && !purego

package pixel

import (
	"bytes"
	"math/rand/v2"
	"testing"
)

// vp9Taps are the libvpx 8-tap kernels of the regular, sharp and smooth families and the 4-tap
// and bilinear rows the decoders also feed to these kernels.
var vp9Taps = [][]int16{
	{0, 1, -5, 126, 8, -3, 1, 0}, {-1, 3, -10, 122, 18, -6, 2, 0}, {-1, 4, -13, 118, 27, -9, 3, -1},
	{-1, 4, -16, 112, 37, -11, 4, -1}, {-1, 5, -18, 105, 48, -14, 4, -1}, {-1, 5, -19, 97, 58, -16, 5, -1},
	{-1, 6, -19, 88, 68, -18, 5, -1}, {-1, 6, -19, 78, 78, -19, 6, -1},
	{-3, -1, 32, 64, 38, 1, -3, 0}, {-2, -2, 29, 63, 41, 2, -3, 0}, {-2, -2, 26, 63, 43, 4, -4, 0},
	{-1, -3, 24, 62, 46, 5, -4, -1}, {-1, -3, 21, 60, 49, 7, -4, -1}, {-1, -4, 18, 59, 51, 9, -4, 0},
	{-1, -4, 16, 57, 53, 12, -4, -1}, {-1, -4, 14, 55, 55, 14, -4, -1},
	{-3, 7, -17, 119, 28, -11, 5, -1}, {-4, 11, -23, 111, 47, -17, 8, -3}, {-4, 12, -26, 100, 66, -22, 11, -3},
	{0, 0, 0, 64, 64, 0, 0, 0}, {0, 0, 0, 120, 8, 0, 0, 0}, {0, 0, -6, 126, 8, -2, 0, 0},
}

func randTaps(r *rand.Rand) []int16 {
	for {
		t := make([]int16, 8)
		sum := 0
		for i := range t {
			t[i] = int16(r.IntN(61) - 20)
			sum += int(t[i])
		}
		t[3] += int16(128 - sum)
		return t
	}
}

// TestMaddKernelsAgainstScalar checks the VPMADDUBSW kernels, horizontal and vertical, against the
// scalar reference on extremal, random and smooth inputs; src is cut exactly at the footprint, so
// a read past it faults the bounds check, not just corrupts a neighbour.
func TestMaddKernelsAgainstScalar(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	taps := append([][]int16{}, vp9Taps...)
	for range 200 {
		taps = append(taps, randTaps(r))
	}
	ran := 0
	for _, tp := range taps {
		for _, w := range []int{4, 8, 16, 24, 32, 64} {
			for _, h := range []int{1, 5, 8, 16} {
				for _, vert := range []bool{false, true} {
					ss := w + 16
					step := 1
					if vert {
						step = ss
					}
					n := (h-1)*ss + w + 7*step
					for pat := range 4 {
						src := make([]byte, n)
						for i := range src {
							switch pat {
							case 0:
								src[i] = byte(r.IntN(256))
							case 1:
								src[i] = byte(255 * (r.IntN(2)))
							case 2: // the sign pattern of the taps maximises each partial sum
								k := i % 8
								if vert {
									k = i / ss % 8
								}
								if (tp[k] > 0) == (i%2 == 0 || vert) {
									src[i] = 255
								}
							default:
								src[i] = byte(100 + r.IntN(20))
							}
						}
						want := make([]byte, (h-1)*w+w)
						FilterScalar(src, ss, want, w, w, h, step, tp)
						for name, f := range map[string]func([]byte, int, []byte, int, int, int, int, []int16) bool{
							"wide": filterWide8, "narrow": filterNarrow8,
						} {
							got := make([]byte, len(want))
							if !f(src, ss, got, w, w, h, step, tp) {
								continue
							}
							ran++
							if !bytes.Equal(got, want) {
								t.Fatalf("%s w=%d h=%d vert=%v taps=%v pat=%d: kernel differs from scalar", name, w, h, vert, tp, pat)
							}
						}
					}
				}
			}
		}
	}
	if ran == 0 {
		t.Fatal("no kernel ran")
	}
}
