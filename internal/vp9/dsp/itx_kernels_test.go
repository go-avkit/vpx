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

// itxScalarRef runs the scalar port of libvpx's C (the eob-tiered idct*_AddScalar and
// iht*_AddScalar) on dst.
func itxScalarRef(in []int16, dst []byte, stride int, c itxCase) {
	switch {
	case c.tx != 0 && c.n == 8:
		iht8x8_64AddScalar(in, dst, stride, c.tx)
	case c.tx != 0:
		iht16x16_256AddScalar(in, dst, stride, c.tx)
	case c.n == 8 && c.k == 4:
		idct8x8_12AddScalar(in, dst, stride)
	case c.n == 8:
		idct8x8_64AddScalar(in, dst, stride)
	case c.n == 16 && c.k == 4:
		idct16x16_10AddScalar(in, dst, stride)
	case c.n == 16 && c.k == 8:
		idct16x16_38AddScalar(in, dst, stride)
	case c.n == 16:
		idct16x16_256AddScalar(in, dst, stride)
	case c.k == 8:
		idct32x32_34AddScalar(in, dst, stride)
	case c.k == 16:
		idct32x32_135AddScalar(in, dst, stride)
	default:
		idct32x32_1024AddScalar(in, dst, stride)
	}
}

// TestItxKernelMatchesGoPath drives the kernel and the scalar port of libvpx's C over the same
// random blocks, small coefficients and the full int16 range (the intermediate wrap-around of
// untrusted input), and requires identical bytes. (The older Int32x4 Go path drifts from the
// scalar port by a few blocks in 2000 on out-of-range ADST input; the kernel does not.)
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
					lim := 32768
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
			itxScalarRef(in, b, stride, c)
			if !bytes.Equal(a, b) {
				t.Fatalf("n=%d k=%d tx=%d iteration %d: kernel and scalar libvpx port differ", c.n, c.k, c.tx, it)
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
