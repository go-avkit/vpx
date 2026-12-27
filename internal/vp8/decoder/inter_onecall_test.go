package decoder

import (
	"bytes"
	"math/rand"
	"testing"

	"github.com/go-avkit/vpx/internal/vp8/common"
)

// randomReference returns a reference frame whose every byte, borders included, is random.
func randomReference(t *testing.T, r *rand.Rand, width, height int) *common.FrameBuffer {
	t.Helper()
	fb := new(common.FrameBuffer)
	if err := fb.Resize(width, height, 32, 32); err != nil {
		t.Fatal(err)
	}
	r.Read(fb.Img.YFull)
	r.Read(fb.Img.UFull)
	r.Read(fb.Img.VFull)
	return fb
}

// interTarget is one macroblock's destination; the planes end at its last pixel.
type interTarget struct {
	y, u, v                   []byte
	yStride, uStride, vStride int
}

func newInterTarget(r *rand.Rand, yStride, uStride, vStride int) *interTarget {
	d := &interTarget{
		y: make([]byte, 15*yStride+16), u: make([]byte, 7*uStride+8), v: make([]byte, 7*vStride+8),
		yStride: yStride, uStride: uStride, vStride: vStride,
	}
	r.Read(d.y)
	r.Read(d.u)
	r.Read(d.v)
	return d
}

func (d *interTarget) clone() *interTarget {
	c := *d
	c.y, c.u, c.v = bytes.Clone(d.y), bytes.Clone(d.u), bytes.Clone(d.v)
	return &c
}

// TestInterOneCallMatchesPlanes predicts random macroblocks with the one call for the three
// planes and with the calls per plane, which must accept the same vectors and write the same bytes.
func TestInterOneCallMatchesPlanes(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	ref := randomReference(t, r, 80, 64)
	accepted, refused := 0, 0
	for i := range 20000 {
		cfg := InterPredictionConfig{FullPixel: i%8 == 0}
		one := newFrameInterRefState(&ref.Img, cfg)
		one.oneCall = true // also where the kernels do not run: the call has a portable path
		planes := one
		planes.oneCall = false

		mode := MacroblockMode{
			Mode: common.NewMV, RefFrame: common.LastFrame, MBSkipCoeff: r.Intn(2) == 0,
			MV: MotionVector{Row: int16(r.Intn(1200) - 600), Col: int16(r.Intn(1200) - 600)},
		}
		switch r.Intn(4) {
		case 0:
			mode.MV.Row &^= 7
		case 1:
			mode.MV.Col &^= 7
		case 2:
			mode.MV.Row &^= 15
			mode.MV.Col &^= 15
		}
		var tokens MacroblockTokens
		var dequant common.MacroblockDequant
		for b := range 25 {
			tokens.EOB[b] = uint8(r.Intn(2))
			tokens.QCoeff[b][0] = int16(r.Intn(64) - 32)
		}
		for c := range 16 {
			dequant.Y1[c], dequant.Y1DC[c], dequant.Y2[c], dequant.UV[c] = 20, 20, 30, 25
		}
		tokensPlanes := tokens

		uStride := 8 + r.Intn(30)
		vStride := uStride
		if i%5 == 0 {
			vStride++ // one stride cannot describe both planes: the calls per plane run
		}
		got := newInterTarget(r, 16+r.Intn(60), uStride, vStride)
		want := got.clone()
		row, col := r.Intn(4), r.Intn(5)

		var scratch MacroblockResidual
		gotOK := reconstructWholeMVInterMacroblockFast(&one, &mode, &tokens, &dequant,
			got.y, got.yStride, got.u, got.uStride, got.v, got.vStride, &scratch, row, col)
		wantOK := reconstructWholeMVInterMacroblockFast(&planes, &mode, &tokensPlanes, &dequant,
			want.y, want.yStride, want.u, want.uStride, want.v, want.vStride, &scratch, row, col)
		if gotOK != wantOK {
			t.Fatalf("case %d, macroblock %d,%d, vector %+v: accepted %v, want %v", i, row, col, mode.MV, gotOK, wantOK)
		}
		if !bytes.Equal(got.y, want.y) || !bytes.Equal(got.u, want.u) || !bytes.Equal(got.v, want.v) {
			t.Fatalf("case %d, macroblock %d,%d, vector %+v, skip %v: pixels differ", i, row, col, mode.MV, mode.MBSkipCoeff)
		}
		if gotOK {
			accepted++
		} else {
			refused++
		}
	}
	if accepted < 10000 {
		t.Fatalf("only %d vectors accepted (%d refused): the comparison covers too little", accepted, refused)
	}
}

// TestInterOneCallConditions checks which references the one call may predict from.
func TestInterOneCallConditions(t *testing.T) {
	ref := randomReference(t, rand.New(rand.NewSource(2)), 80, 64)
	strides, origins := ref.Img, ref.Img
	strides.VStride--
	origins.VOrigin++
	for _, c := range []struct {
		name string
		img  common.Image
		cfg  InterPredictionConfig
		want bool
	}{
		{"six-tap", ref.Img, InterPredictionConfig{}, mcKernels},
		{"bilinear", ref.Img, InterPredictionConfig{UseBilinear: true}, false},
		{"chroma strides differ", strides, InterPredictionConfig{}, false},
		{"chroma origins differ", origins, InterPredictionConfig{}, false},
	} {
		if got := newFrameInterRefState(&c.img, c.cfg).oneCall; got != c.want {
			t.Errorf("%s: oneCall = %v, want %v", c.name, got, c.want)
		}
	}
}
