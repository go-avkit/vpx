package codec

import (
	"bytes"
	"math/rand"
	"testing"

	"github.com/go-avkit/vpx/internal/vp9/tables"
)

// vp9ConvolveUnscaled is vp9ConvolveUnscaledTmp with a fresh intermediate block, for the tests.
func vp9ConvolveUnscaled(dst []byte, dstStride int, src []byte, srcStride, srcOffset int,
	subpelX, subpelY int, filter *[tables.SubpelShifts][tables.SubpelTaps]int16,
	w, h int, avg bool) bool {
	return vp9ConvolveUnscaledTmp(dst, dstStride, src, srcStride, srcOffset, subpelX, subpelY,
		filter, w, h, avg, new([vp9ConvTmpSize]byte))
}

// refConvolve is vpx_convolve8_c for a step of 16: a horizontal pass over h+7 rows into an
// intermediate block, then a vertical pass; a whole-pel axis is the identity kernel.
func refConvolve(src []byte, stride, off, sx, sy, w, h int, k *[tables.SubpelShifts][tables.SubpelTaps]int16) []byte {
	clip := func(v int) int { return min(max(v, 0), 255) }
	mid := make([]int, w*(h+7))
	for r := 0; r < h+7; r++ {
		for x := 0; x < w; x++ {
			sum := 0
			for t := 0; t < 8; t++ {
				sum += int(k[sx][t]) * int(src[off-3-3*stride+r*stride+x+t])
			}
			mid[r*w+x] = clip((sum + 64) >> 7)
		}
	}
	out := make([]byte, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sum := 0
			for t := 0; t < 8; t++ {
				sum += int(k[sy][t]) * mid[(y+t)*w+x]
			}
			out[y*w+x] = byte(clip((sum + 64) >> 7))
		}
	}
	return out
}

// Every kernel choice (copy, horizontal, vertical, 2-D), plain and averaging, equals the two-pass
// reference; the average is ROUND_POWER_OF_TWO(dst + res, 1), applied once, on the result of the
// second pass (a compound 2-D prediction is two passes, not three).
func TestConvolveUnscaledMatchesReferenceAndAveragesOnce(t *testing.T) {
	rng := rand.New(rand.NewSource(77))
	const stride, rows = 96, 96
	for iter := 0; iter < 300; iter++ {
		src := make([]byte, stride*rows)
		rng.Read(src)
		w := []int{4, 8, 16, 32, 64}[rng.Intn(5)]
		h := []int{4, 8, 16, 32, 64}[rng.Intn(5)]
		off := 3*stride + 3 + rng.Intn(8)
		sx, sy := rng.Intn(16)*rng.Intn(2), rng.Intn(16)*rng.Intn(2)
		k := tables.FilterKernels[rng.Intn(4)]
		want := refConvolve(src, stride, off, sx, sy, w, h, k)

		got := make([]byte, w*h)
		if !vp9ConvolveUnscaled(got, w, src, stride, off, sx, sy, k, w, h, false) {
			t.Fatalf("refused w=%d h=%d sx=%d sy=%d", w, h, sx, sy)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("plain differs w=%d h=%d sx=%d sy=%d", w, h, sx, sy)
		}
		first := make([]byte, w*h)
		rng.Read(first)
		avg := append([]byte(nil), first...)
		if !vp9ConvolveUnscaled(avg, w, src, stride, off, sx, sy, k, w, h, true) {
			t.Fatalf("avg refused w=%d h=%d sx=%d sy=%d", w, h, sx, sy)
		}
		for i := range avg {
			if r := byte((int(first[i]) + int(want[i]) + 1) >> 1); avg[i] != r {
				t.Fatalf("avg[%d] = %d, want %d (w=%d h=%d sx=%d sy=%d)", i, avg[i], r, w, h, sx, sy)
			}
		}
	}
}

// Each refusal guard is asserted on both sides, as a returned false and not as a panic.
func TestConvolveUnscaledRefusalGuards(t *testing.T) {
	src := make([]byte, 64*64)
	dst := make([]byte, 64*64)
	k := tables.FilterKernels[0]
	// A guard that is gone makes the kernel panic; report that as a failed assertion naming the
	// case, not as a crash of the whole test binary.
	panicked := false
	conv := vp9ConvolveUnscaled
	vp9ConvolveUnscaled := func(dst []byte, ds int, src []byte, ss, off, sx, sy int,
		f *[tables.SubpelShifts][tables.SubpelTaps]int16, w, h int, avg bool) (ok bool) {
		defer func() {
			if recover() != nil {
				panicked, ok = true, true
			}
		}()
		return conv(dst, ds, src, ss, off, sx, sy, f, w, h, avg)
	}
	check := func(name string, got, want bool) {
		t.Helper()
		if panicked {
			t.Errorf("%s: the kernel panicked instead of the call returning false", name)
			panicked = false
			return
		}
		if got != want {
			t.Errorf("%s: returned %v, want %v", name, got, want)
		}
	}
	// whole-pel: the offset must lie in src, and dst's stride must hold the width.
	check("copy ok", vp9ConvolveUnscaled(dst, 8, src, 64, 100, 0, 0, k, 8, 8, false), true)
	check("copy offset == len", vp9ConvolveUnscaled(dst, 8, src, 64, len(src), 0, 0, k, 8, 8, false), false)
	check("copy offset past len", vp9ConvolveUnscaled(dst, 8, src, 64, len(src)+5, 0, 0, k, 8, 8, true), false)
	check("copy stride == w", vp9ConvolveUnscaled(dst, 8, src, 64, 100, 0, 0, k, 8, 8, true), true)
	check("copy stride < w", vp9ConvolveUnscaled(dst, 7, src, 64, 100, 0, 0, k, 8, 8, false), false)
	check("copy stride < w avg", vp9ConvolveUnscaled(dst, 7, src, 64, 100, 0, 0, k, 8, 8, true), false)
	// sizes and strides
	check("w == 0", vp9ConvolveUnscaled(dst, 8, src, 64, 100, 0, 0, k, 0, 8, false), false)
	check("h == 0", vp9ConvolveUnscaled(dst, 8, src, 64, 100, 0, 0, k, 8, 0, false), false)
	check("negative src stride", vp9ConvolveUnscaled(dst, 8, src, -64, 100, 0, 0, k, 8, 8, false), false)
	check("offset 3 ok", vp9ConvolveUnscaled(dst, 8, src, 64, 3, 8, 0, k, 8, 8, false), true)
	check("offset 2 before", vp9ConvolveUnscaled(dst, 8, src, 64, 2, 8, 0, k, 8, 8, false), false)
}

// The 2-D intermediate holds 64 x 71: a larger block is refused, 64 x 64 is predicted.
func TestConvolveUnscaledRefuses2DBlockLargerThanTheIntermediate(t *testing.T) {
	const stride = 160
	src := make([]byte, stride*160)
	dst := make([]byte, 128*128)
	k := tables.FilterKernels[0]
	off := 3*stride + 3
	for _, c := range []struct {
		w, h int
		want bool
	}{{64, 64, true}, {65, 8, false}, {8, 65, false}, {64, 65, false}} {
		got, panicked := func() (ok, p bool) {
			defer func() { p = recover() != nil }()
			return vp9ConvolveUnscaled(dst, 128, src, stride, off, 8, 8, k, c.w, c.h, false), false
		}()
		if panicked {
			t.Errorf("2-D %dx%d: panicked instead of returning false", c.w, c.h)
		} else if got != c.want {
			t.Errorf("2-D %dx%d: returned %v, want %v", c.w, c.h, got, c.want)
		}
	}
}

// A window that does not fit is refused, not predicted from a wrapped offset.
func TestConvolveUnscaledRefusesOffsetBeforePlane(t *testing.T) {
	src := make([]byte, 64*64)
	dst := make([]byte, 64)
	k := tables.FilterKernels[0]
	if vp9ConvolveUnscaled(dst, 8, src, 64, 2, 8, 0, k, 8, 8, false) {
		t.Error("accepted a horizontal window that starts before the plane")
	}
	if vp9ConvolveUnscaled(dst, 8, src, 64, 64, 0, 8, k, 8, 8, false) {
		t.Error("accepted a vertical window that starts before the plane")
	}
}
