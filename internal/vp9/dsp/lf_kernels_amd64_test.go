//go:build amd64

package dsp

import (
	"bytes"
	"math/rand"
	"testing"

	"github.com/go-videodsp/kernels/cpu"
)

// lfSingle describes one single (eight-line) edge wrapper, the scalar port it
// must equal, and the exact pixel footprint of the edge: `before` pixels
// before the edge offset and `after` pixels from it on, across the filtered
// direction.
type lfSingle struct {
	name   string
	kernel func([]uint8, int, int, uint8, uint8, uint8) bool
	scalar func([]uint8, int, int, uint8, uint8, uint8)
	vert   bool // vertical edge: the filter runs along the row
	before int
	after  int
}

func lfSingles() []lfSingle {
	return []lfSingle{
		{"H4", lfKernelH4, vpxLpfHorizontal4Scalar, false, 4, 3},
		{"V4", lfKernelV4, vpxLpfVertical4Scalar, true, 4, 3},
		{"H8", lfKernelH8, vpxLpfHorizontal8Scalar, false, 4, 3},
		{"V8", lfKernelV8, vpxLpfVertical8Scalar, true, 4, 3},
		{"H16", lfKernelH16, func(p []uint8, s, pitch int, b, l, h uint8) { mbLpfHorizontalEdgeW(p, s, pitch, b, l, h, 1) }, false, 8, 7},
		{"V16", lfKernelV16, func(p []uint8, s, pitch int, b, l, h uint8) { mbLpfVerticalEdgeW(p, s, pitch, b, l, h, 8) }, true, 8, 7},
	}
}

// TestLfKernelSingleMatchesScalar runs each single-edge wrapper and the scalar
// port on identical planes (exact footprint, so any pixel the kernel touches
// outside it faults the slice bound or shows as a difference) and requires
// byte equality. It also requires that the wrapper reported running (the AVX2
// kernel, not the scalar fallback) and that the cases exercise the filter:
// some planes change, some do not.
func TestLfKernelSingleMatchesScalar(t *testing.T) {
	for _, c := range lfSingles() {
		if !cpu.HasAVX2 {
			// Without AVX2 the wrapper must decline and leave the plane alone.
			p := make([]uint8, 64*16)
			if c.kernel(p, 8*16+8, 16, 255, 63, 7) {
				t.Fatalf("%s ran without AVX2", c.name)
			}
			continue
		}
		r := rand.New(rand.NewSource(41))
		changed, kept := 0, 0
		for it := 0; it < 4000; it++ {
			pitch := 16 + r.Intn(50)
			var off, n int
			if c.vert {
				off = c.before
				n = off + c.after + 7*pitch + 1
			} else {
				off = c.before * pitch
				n = off + c.after*pitch + 8
			}
			p := make([]uint8, n)
			base, amp := r.Intn(256), 1+r.Intn(1<<uint(r.Intn(8)))
			for i := range p {
				p[i] = uint8(min(base+r.Intn(amp), 255))
			}
			b, l, h := uint8(r.Intn(256)), uint8(r.Intn(64)), uint8(r.Intn(8))
			orig := bytes.Clone(p)
			q := bytes.Clone(p)
			if !c.kernel(p, off, pitch, b, l, h) {
				t.Fatalf("%s: wrapper declined with AVX2 present (pitch %d)", c.name, pitch)
			}
			c.scalar(q, off, pitch, b, l, h)
			if !bytes.Equal(p, q) {
				t.Fatalf("%s it %d pitch %d: kernel differs from the scalar port", c.name, it, pitch)
			}
			if bytes.Equal(p, orig) {
				kept++
			} else {
				changed++
			}
		}
		if changed < 400 || kept < 100 {
			t.Fatalf("%s: %d planes changed, %d kept: the cases do not exercise both outcomes", c.name, changed, kept)
		}
	}
}

// TestLfKernelSingleSmallPitch: a pitch under 16 keeps the scalar path, so the
// wrapper must decline and leave the plane untouched.
func TestLfKernelSingleSmallPitch(t *testing.T) {
	for _, c := range lfSingles() {
		const pitch = 15
		p := make([]uint8, 24*pitch)
		for i := range p {
			p[i] = uint8(i * 7)
		}
		orig := bytes.Clone(p)
		if c.kernel(p, 8*pitch+8, pitch, 255, 63, 7) {
			t.Fatalf("%s: wrapper ran with pitch %d", c.name, pitch)
		}
		if !bytes.Equal(p, orig) {
			t.Fatalf("%s: wrapper modified the plane while declining", c.name)
		}
	}
}
