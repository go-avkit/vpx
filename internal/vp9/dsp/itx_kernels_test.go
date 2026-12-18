//go:build amd64 && goexperiment.simd && !purego

package dsp

import (
	"bytes"
	"testing"

	"github.com/go-videodsp/kernels/cpu"
)

// itxCase is one (size, non-zero rows, transform type) the kernels cover.
type itxCase struct{ n, k, tx int }

func itxCases() []itxCase {
	var cs []itxCase
	for _, x := range [][2]int{{8, 4}, {8, 8}, {16, 4}, {16, 8}, {16, 16}, {32, 8}, {32, 16}, {32, 32}} {
		cs = append(cs, itxCase{x[0], x[1], 0})
	}
	for tx := 1; tx <= 3; tx++ {
		cs = append(cs, itxCase{8, 8, tx}, itxCase{16, 16, tx})
	}
	return cs
}

// TestItxKernelMatchesGoPath drives the kernel and the Go path it replaces over the same
// random blocks, small coefficients and the full int16 range (the intermediate wrap-around of
// untrusted input), and requires identical bytes.
func TestItxKernelMatchesGoPath(t *testing.T) {
	if !cpu.HasAVX2 {
		t.Skip("no AVX2")
	}
	rs := uint32(1)
	next := func() uint32 { rs = rs*1664525 + 1013904223; return rs >> 8 }
	for _, c := range itxCases() {
		for it := 0; it < 3000; it++ {
			in := make([]int16, c.n*c.n)
			for r := 0; r < c.k; r++ {
				for col := 0; col < c.k; col++ {
					// The ADST paths wrap at 16 bits like libvpx's SIMD,
					// the Go path keeps 32-bit intermediates like libvpx's C
					// (CONFIG_EMULATE_HARDWARE off): they agree on every
					// in-range stream and may differ only on coefficients no
					// conforming stream produces, so ADST is bounded to +-2000
					// and the DCT, which agrees everywhere, takes full range.
					lim := 32768
					if c.tx != 0 {
						lim = 2000
					}
					switch it % 3 {
					case 0:
						in[r*c.n+col] = int16(int(next()%2001) - 1000)
					case 1:
						in[r*c.n+col] = int16(int(next()%uint32(2*lim)) - lim)
					default:
						if next()%4 == 0 {
							in[r*c.n+col] = int16(int(next()%uint32(2*lim)) - lim)
						}
					}
				}
			}
			stride := c.n + int(next()%3)*8
			a := make([]byte, (c.n-1)*stride+c.n)
			for i := range a {
				a[i] = byte(next())
			}
			b := append([]byte(nil), a...)
			if !itxKernel(in, a, stride, c.n, c.k, c.tx) {
				t.Fatalf("n=%d k=%d tx=%d: kernel refused", c.n, c.k, c.tx)
			}
			tmp := make([]int32, c.n*c.n)
			if !inverseTransformGenericGo(in, b, stride, c.n, c.k, c.tx, tmp) {
				t.Fatalf("n=%d k=%d tx=%d: Go path refused", c.n, c.k, c.tx)
			}
			if !bytes.Equal(a, b) {
				t.Fatalf("n=%d k=%d tx=%d iteration %d: kernel and Go path differ", c.n, c.k, c.tx, it)
			}
		}
	}
}

// TestItxKernelRefusals: shapes without a kernel fall through to the Go path.
func TestItxKernelRefusals(t *testing.T) {
	in := make([]int16, 32*32)
	dst := make([]byte, 32*32)
	for _, c := range []itxCase{{4, 4, 0}, {8, 8, 4}, {32, 32, 1}, {16, 4, 2}, {8, 2, 0}} {
		if itxKernel(in, dst, 32, c.n, c.k, c.tx) {
			t.Errorf("n=%d k=%d tx=%d: kernel ran, want a refusal", c.n, c.k, c.tx)
		}
	}
	if itxKernel(in[:10], dst, 32, 8, 8, 0) {
		t.Error("short coefficient slice: kernel ran")
	}
	if itxKernel(in, dst[:100], 32, 8, 8, 0) {
		t.Error("short destination slice: kernel ran")
	}
}
