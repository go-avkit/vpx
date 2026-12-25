package codec

import (
	"testing"

	vp9dec "github.com/go-avkit/vpx/internal/vp9/decoder"
)

// planeFixture is a 64x64 reference plane holding the ramp 4*x (so a half-pel filter of it is
// 4*x+2 inside the frame) and a destination of the same size.
type planeFixture struct {
	d      *VP9Decoder
	mi     *vp9dec.NeighborMi
	pd     *vp9dec.MacroblockdPlane
	src    []byte
	dst    []byte
	stride int
}

func newPlaneFixture() *planeFixture {
	const n = 64
	f := &planeFixture{
		d: &VP9Decoder{}, mi: &vp9dec.NeighborMi{}, pd: &vp9dec.MacroblockdPlane{},
		src: make([]byte, n*n), dst: make([]byte, n*n), stride: n,
	}
	for y := range n {
		for x := range n {
			f.src[y*n+x] = byte(4 * x)
		}
	}
	return f
}

func (f *planeFixture) predict(x0, y0, bw, bh int, mv vp9dec.MV) bool {
	return f.d.vp9PredictPlaneUnscaled(nil, 0, f.mi, f.pd, f.dst, f.stride, f.src, f.stride,
		x0, y0, bw, bh, 64, 64, mv)
}

// The kernel is called unchecked, so a plane too small for the block's footprint, or a stride
// the proof does not cover, is refused. The first case is the exact size, which is accepted.
func TestPredictPlaneUnscaledRefusesShortFootprint(t *testing.T) {
	const lastDst = (8+7)*64 + 8 + 8 // one past the last sample of an 8x8 block at (8,8)
	for _, c := range []struct {
		name   string
		shrink func(f *planeFixture)
		accept bool
	}{
		{"destination of the exact size", func(f *planeFixture) { f.dst = f.dst[:lastDst] }, true},
		{"destination one sample short", func(f *planeFixture) { f.dst = f.dst[:lastDst-1] }, false},
		{"source one sample short of the frame", func(f *planeFixture) { f.src = f.src[:len(f.src)-1] }, false},
		{"stride narrower than the block", func(f *planeFixture) { f.stride = 4 }, false},
		// Planes large enough for the block at that stride, so the refusal is the only thing
		// that stops the kernel.
		{"stride beyond the proof", func(f *planeFixture) {
			f.stride, f.src, f.dst = 1<<20, make([]byte, 21<<20), make([]byte, 21<<20)
		}, false},
	} {
		f := newPlaneFixture()
		c.shrink(f)
		if got := f.predict(8, 8, 8, 8, vp9dec.MV{Col: 4}); got != c.accept {
			t.Errorf("%s: predict = %v, want %v", c.name, got, c.accept)
		}
	}
}

// A whole-pel vector copies the shifted source window.
func TestPredictPlaneUnscaledWholePelCopies(t *testing.T) {
	f := newPlaneFixture()
	if !f.predict(8, 8, 8, 8, vp9dec.MV{Col: 8}) { // 8/8 pel = one pixel to the right
		t.Fatal("predict refused an in-frame block")
	}
	for y := range 8 {
		for x := range 8 {
			if got, want := f.dst[(8+y)*f.stride+8+x], f.src[(8+y)*f.stride+8+x+1]; got != want {
				t.Fatalf("(%d,%d): %d, want %d", x, y, got, want)
			}
		}
	}
}

// A half-pel vector filters: the ramp 4*x becomes 4*x+2.
func TestPredictPlaneUnscaledHalfPelFilters(t *testing.T) {
	f := newPlaneFixture()
	if !f.predict(8, 8, 8, 8, vp9dec.MV{Col: 4}) {
		t.Fatal("predict refused an in-frame block")
	}
	for x := range 8 {
		got, want := int(f.dst[8*f.stride+8+x]), 4*(8+x)+2
		if got < want-1 || got > want+1 {
			t.Fatalf("x=%d: %d, want %d +-1", x, got, want)
		}
	}
}

// A switchable filter index is not a kernel: the block is marked unsupported and nothing is read.
func TestPredictPlaneUnscaledSwitchableIsUnsupported(t *testing.T) {
	f := newPlaneFixture()
	f.mi.InterpFilter = uint8(vp9dec.InterpSwitchable)
	if !f.predict(8, 8, 8, 8, vp9dec.MV{Col: 4}) {
		t.Fatal("predict returned false for an unsupported filter, which the caller reads as a bad stream")
	}
	if !f.d.unsupportedReconstruct {
		t.Error("the decoder was not marked unsupported")
	}
	for i, v := range f.dst {
		if v != 0 {
			t.Fatalf("dst[%d] = %d written for an unsupported filter", i, v)
		}
	}
}

// A source offset outside the plane is refused, below as well as above.
func TestPredictPlaneUnscaledRefusesOffsetOutsideSource(t *testing.T) {
	for _, c := range []struct {
		name   string
		x0, y0 int
	}{
		{"before the plane", -1, 0},
		{"after the plane", 0, 64},
	} {
		f := newPlaneFixture()
		if f.predict(c.x0, c.y0, 8, 8, vp9dec.MV{}) {
			t.Errorf("%s: accepted", c.name)
		}
	}
}

// A window of non-positive width that leaves the frame cannot be extended and is refused.
func TestPredictPlaneUnscaledRefusesEmptyExtension(t *testing.T) {
	f := newPlaneFixture()
	if f.predict(100, 8, -4, 8, vp9dec.MV{Col: 8}) {
		t.Error("a window of negative width was accepted")
	}
	if f.predict(8, 100, 8, -4, vp9dec.MV{Row: 8}) {
		t.Error("a window of negative height was accepted")
	}
}
