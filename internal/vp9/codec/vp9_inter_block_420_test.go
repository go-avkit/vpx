package codec

import (
	"bytes"
	"math"
	"math/rand"
	"testing"

	"github.com/go-avkit/vpx/internal/vp9/common"
	vp9dec "github.com/go-avkit/vpx/internal/vp9/decoder"
	"github.com/go-avkit/vpx/internal/vp9/tables"
)

// block420 is one 4:2:0 prediction: a decoder with output planes, a borderless reference and a block.
type block420 struct {
	d            *VP9Decoder
	ref          *vp9ReferenceFrame
	mi           *vp9dec.NeighborMi
	miRow, miCol int
	bsize        common.BlockSize
}

func newBlock420(rng *rand.Rand, w, h int) *block420 {
	uvW, uvH := (w+1)>>1, (h+1)>>1
	yStride, uvStride := w+rng.Intn(9), uvW+rng.Intn(9)
	plane := func(n int) []byte { b := make([]byte, n); rng.Read(b); return b }
	b := &block420{d: &VP9Decoder{}, ref: &vp9ReferenceFrame{valid: true}, mi: &vp9dec.NeighborMi{}}
	b.ref.img = Image{Width: w, Height: h,
		Y: plane((h-1)*yStride + w), U: plane((uvH-1)*uvStride + uvW), V: plane((uvH-1)*uvStride + uvW),
		YStride: yStride, UStride: uvStride, VStride: uvStride}
	// The output holds whole 64x64 superblocks, as the decoder's planes do.
	outW, outH := (w+63)&^63, (h+63)&^63
	b.d.lastFrame.YStride, b.d.lastFrame.UStride, b.d.lastFrame.VStride = outW, outW/2, outW/2
	b.d.frameY, b.d.frameU, b.d.frameV = plane(outW*outH), plane(outW*outH/4), plane(outW*outH/4)
	for p := 1; p < 3; p++ {
		b.d.planes[p].SubsamplingX, b.d.planes[p].SubsamplingY = 1, 1
	}
	b.bsize = common.Block16x16
	return b
}

// predict fails the test when the prediction panics: a block it cannot do has to be refused.
func (b *block420) predict(t *testing.T) bool {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("panicked instead of refusing the block: %v", r)
		}
	}()
	return b.d.vp9PredictBlock420(b.ref, b.mi, b.miRow, b.miCol, b.bsize)
}

func (b *block420) output() [3][]byte {
	return [3][]byte{bytes.Clone(b.d.frameY), bytes.Clone(b.d.frameU), bytes.Clone(b.d.frameV)}
}

// A block that is accepted has, in the three planes, the pixels of libvpx's
// dec_build_inter_predictors and no other byte changed; a block that is refused has written nothing.
// Acceptance itself is checked against the rule: windows with their taps inside the visible planes.
func TestPredictBlock420MatchesLibvpx(t *testing.T) {
	rng := rand.New(rand.NewSource(420))
	accepted, refused := 0, 0
	for n := diffCaseCount() / 4; n > 0; n-- {
		w, h := 8+rng.Intn(190), 8+rng.Intn(190)
		b := newBlock420(rng, w, h)
		b.bsize = common.BlockSize(int(common.Block8x8) + rng.Intn(int(common.BlockSizes)-int(common.Block8x8)))
		b.miRow, b.miCol = rng.Intn((h+7)>>3), rng.Intn((w+7)>>3)
		bw := int(common.Num4x4BlocksWideLookup[b.bsize]) * 4
		bh := int(common.Num4x4BlocksHighLookup[b.bsize]) * 4
		if (b.miCol*8+bw) > (w+63)&^63 || (b.miRow*8+bh) > (h+63)&^63 {
			continue // no bitstream places a block across a superblock
		}
		span := [...]int{16, 256, 16383}[rng.Intn(3)]
		mv := vp9dec.MV{Row: int16(rng.Intn(2*span+1) - span), Col: int16(rng.Intn(2*span+1) - span)}
		switch rng.Intn(6) { // every kernel choice: copy, one axis, both
		case 0:
			mv = vp9dec.MV{}
		case 1:
			mv.Row &^= 15
		case 2:
			mv.Col &^= 15
		}
		b.mi.Mv[0] = mv
		b.mi.InterpFilter = uint8(rng.Intn(int(vp9dec.InterpSwitchable)))

		want, inside := b.output(), true
		srcs := [3][]byte{b.ref.img.Y, b.ref.img.U, b.ref.img.V}
		for p := range srcs {
			ss := min(p, 1)
			stride, outStride := b.ref.img.YStride, b.d.lastFrame.YStride
			if p > 0 {
				stride, outStride = b.ref.img.UStride, b.d.lastFrame.UStride
			}
			pw, ph := (w+ss)>>ss, (h+ss)>>ss
			x0, y0, cw, ch := b.miCol*8>>ss, b.miRow*8>>ss, bw>>ss, bh>>ss
			sx, sy := x0+int(mv.Col)>>(3+ss), y0+int(mv.Row)>>(3+ss)
			if sx-3 < 0 || sy-3 < 0 || sx+cw-1+4 > pw-1 || sy+ch-1+4 > ph-1 {
				inside = false
				break
			}
			pred := make([]byte, cw*ch)
			lvDecBuildInterPredictors(newLVPlane(blockOf(srcs[p], stride, 0, 0, pw, ph), pw, ph),
				x0, y0, cw, ch, int(mv.Row), int(mv.Col), ss, ss, tables.FilterKernels[b.mi.InterpFilter], pred, cw, false)
			for r := range ch {
				copy(want[p][(y0+r)*outStride+x0:], pred[r*cw:(r+1)*cw])
			}
		}
		before := b.output()
		if got := b.predict(t); got != inside {
			t.Fatalf("accepted=%v, want %v: %dx%d %+v", got, inside, w, h, b)
		}
		if inside {
			accepted++
		} else {
			refused++
			want = before
		}
		for p, got := range b.output() {
			if !bytes.Equal(got, want[p]) {
				t.Fatalf("plane %d differs (accepted=%v): %dx%d mv=%+v bsize=%d", p, inside, w, h, mv, b.bsize)
			}
		}
	}
	if accepted < 200 || refused < 200 {
		t.Fatalf("%d blocks accepted and %d refused: the cases do not cover both", accepted, refused)
	}
}

// Every reason to leave the block to the loop over the planes refuses it before anything is written,
// and the same block without the defect is accepted.
func TestPredictBlock420RefusesWithoutWriting(t *testing.T) {
	const w, h = 128, 128
	for _, tc := range []struct {
		name string
		edit func(b *block420)
		ok   bool
	}{
		{"nothing wrong", func(b *block420) {}, true},
		{"last filter of the table", func(b *block420) { b.mi.InterpFilter = uint8(vp9dec.InterpSwitchable) - 1 }, true},
		{"switchable filter", func(b *block420) { b.mi.InterpFilter = uint8(vp9dec.InterpSwitchable) }, false},
		{"block below 8x8", func(b *block420) { b.bsize = common.Block8x8 - 1 }, false},
		{"block size out of the table", func(b *block420) { b.bsize = common.BlockSizes }, false},
		{"luma subsampled in x", func(b *block420) { b.d.planes[0].SubsamplingX = 1 }, false},
		{"luma subsampled in y", func(b *block420) { b.d.planes[0].SubsamplingY = 1 }, false},
		{"U full in x", func(b *block420) { b.d.planes[1].SubsamplingX = 0 }, false},
		{"U full in y", func(b *block420) { b.d.planes[1].SubsamplingY = 0 }, false},
		{"V full in x", func(b *block420) { b.d.planes[2].SubsamplingX = 0 }, false},
		{"V full in y", func(b *block420) { b.d.planes[2].SubsamplingY = 0 }, false},
		{"output strides differ", func(b *block420) { b.d.lastFrame.VStride-- }, false},
		{"reference strides differ", func(b *block420) { b.ref.img.VStride-- }, false},
		{"output Y short", func(b *block420) { b.d.frameY = b.d.frameY[:48*b.d.lastFrame.YStride-1] }, false},
		{"output U short", func(b *block420) { b.d.frameU = b.d.frameU[:24*b.d.lastFrame.UStride-1] }, false},
		{"output V short", func(b *block420) { b.d.frameV = b.d.frameV[:24*b.d.lastFrame.UStride-1] }, false},
		{"output V just long enough", func(b *block420) { b.d.frameV = b.d.frameV[:24*b.d.lastFrame.UStride] }, true},
		{"output empty", func(b *block420) { b.d.frameY, b.d.frameU, b.d.frameV = nil, nil, nil }, false},
		{"reference Y short", func(b *block420) { b.ref.img.Y = b.ref.img.Y[:len(b.ref.img.Y)-1] }, false},
		{"reference U short", func(b *block420) { b.ref.img.U = b.ref.img.U[:len(b.ref.img.U)-1] }, false},
		{"reference V short", func(b *block420) { b.ref.img.V = b.ref.img.V[:len(b.ref.img.V)-1] }, false},
		{"reference empty", func(b *block420) { b.ref.img = Image{} }, false},
		{"output stride zero", func(b *block420) { b.d.lastFrame.YStride = 0 }, false},
		{"output stride negative", func(b *block420) { b.d.lastFrame.YStride = -128 }, false},
		{"output stride of 1<<20", func(b *block420) { b.d.lastFrame.YStride = 1 << 20 }, false},
		{"reference stride below the width", func(b *block420) { b.ref.img.YStride = w - 1 }, false},
		{"reference stride of 1<<20", func(b *block420) { b.ref.img.YStride = 1 << 20 }, false},
		{"block before the frame", func(b *block420) { b.miCol, b.mi.Mv[0].Col = -1, 200 }, false},
		{"block above the frame", func(b *block420) { b.miRow, b.mi.Mv[0].Row = -1, 200 }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newBlock420(rand.New(rand.NewSource(1)), w, h)
			b.miRow, b.miCol = 4, 4 // 16x16 at (32, 32): rows up to 48, chroma rows up to 24
			b.mi.Mv[0] = vp9dec.MV{Row: 5, Col: 11}
			tc.edit(b)
			before := b.output()
			if got := b.predict(t); got != tc.ok {
				t.Fatalf("accepted=%v, want %v", got, tc.ok)
			}
			after := b.output()
			for p := range after {
				if same := bytes.Equal(before[p], after[p]); same == tc.ok {
					t.Errorf("plane %d unchanged=%v although accepted=%v", p, same, tc.ok)
				}
			}
		})
	}
}

// The window arithmetic at its limits, one sample either side of each.
func TestVP9VisibleWindowLimits(t *testing.T) {
	type in struct{ x0, y0, mvRow, mvCol, dstLen, srcLen int }
	call := func(i in) (vp9Window420, bool) {
		return vp9VisibleWindow(i.x0, i.y0, 8, 8, i.mvRow, i.mvCol, 64, i.dstLen, 40, i.srcLen, 32, 32)
	}
	const dstLen, srcLen = 64 * 64, 31*40 + 32
	for _, tc := range []struct {
		name string
		in   in
		ok   bool
	}{
		{"three samples before", in{8, 8, -5 * 16, -5 * 16, dstLen, srcLen}, true},
		{"two columns before", in{8, 8, 0, -6 * 16, dstLen, srcLen}, false},
		{"two rows before", in{8, 8, -6 * 16, 0, dstLen, srcLen}, false},
		{"fractions round down before the frame", in{8, 8, 0, -5*16 - 1, dstLen, srcLen}, false},
		{"four samples after", in{16, 16, 4*16 + 15, 4*16 + 15, dstLen, srcLen}, true},
		{"three columns after", in{16, 16, 0, 5 * 16, dstLen, srcLen}, false},
		{"three rows after", in{16, 16, 5 * 16, 0, dstLen, srcLen}, false},
		{"output rows exactly held", in{8, 8, 0, 0, 16 * 64, srcLen}, true},
		{"output one byte short", in{8, 8, 0, 0, 16*64 - 1, srcLen}, false},
		{"reference one byte short", in{8, 8, 0, 0, dstLen, srcLen - 1}, false},
		{"output past its stride", in{57, 8, 0, -48 * 16, dstLen, srcLen}, false},
	} {
		w, ok := call(tc.in)
		if ok != tc.ok {
			t.Errorf("%s: %v, want %v", tc.name, ok, tc.ok)
		}
		if !ok && w != (vp9Window420{}) {
			t.Errorf("%s: a refused window is not empty: %+v", tc.name, w)
		}
	}
	w, ok := call(in{8, 8, -17, 35, dstLen, srcLen})
	want := vp9Window420{dst: 8*64 + 8, src: 6*40 + 10, bw: 8, bh: 8, phaseX: 3, phaseY: 15}
	if !ok || w != want {
		t.Errorf("window %+v (%v), want %+v", w, ok, want)
	}
}

// Each stride has its own bound of 1<<20, below which the 64-bit products cannot wrap. The buffers
// are declared as long as an int allows, so no other condition can refuse the window in its place.
func TestVP9VisibleWindowStrideBounds(t *testing.T) {
	const limit = 1 << 20
	for _, tc := range []struct {
		name                 string
		dstStride, srcStride int
		ok                   bool
	}{
		{"both just below", limit - 1, limit - 1, true},
		{"output at the bound", limit, limit - 1, false},
		{"reference at the bound", limit - 1, limit, false},
	} {
		_, ok := vp9VisibleWindow(8, 8, 8, 8, 0, 0, tc.dstStride, math.MaxInt, tc.srcStride, math.MaxInt, 32, 32)
		if ok != tc.ok {
			t.Errorf("%s: %v, want %v", tc.name, ok, tc.ok)
		}
	}
}

// The block-level entry does use the whole-block path. The two paths give the same pixels when the
// reference holds, to the end of its stride, every row the block starts on, which is so for every
// reference the decoder makes or stores. So this block is not from a bitstream: it starts below the
// visible frame, in the padding of the output, and its vector brings it back inside. The loop over
// the planes skips such a block; the whole-block path, which only needs both windows to be held,
// writes it.
func TestReconstructInterBlockUsesPredictBlock420(t *testing.T) {
	const w, h = 128, 96
	b := newBlock420(rand.New(rand.NewSource(422)), w, h)
	b.miRow, b.miCol = h/8, 4
	b.mi.SbType, b.mi.Mode = b.bsize, common.NewMv
	b.mi.RefFrame = [2]int8{vp9dec.LastFrame, vp9dec.NoRefFrame}
	b.mi.Mv[0] = vp9dec.MV{Row: -48*8 + 5, Col: 11}
	hdr := &vp9dec.UncompressedHeader{Width: w, Height: h}
	start := b.output()
	reset := func() {
		copy(b.d.frameY, start[0])
		copy(b.d.frameU, start[1])
		copy(b.d.frameV, start[2])
	}
	reconstruct := func() [3][]byte {
		t.Helper()
		reset()
		b.d.refFrames[0] = *b.ref
		if !b.d.reconstructVP9InterPredictBlock(hdr, b.mi, b.miRow, b.miCol, b.bsize) || b.d.unsupportedReconstruct {
			t.Fatal("the block was refused")
		}
		return b.output()
	}

	if !b.predict(t) {
		t.Fatal("the whole-block path refused the block")
	}
	want := b.output()
	for p, got := range reconstruct() {
		if bytes.Equal(want[p], start[p]) {
			t.Fatalf("plane %d: the whole-block path wrote nothing", p)
		}
		if !bytes.Equal(got, want[p]) {
			t.Errorf("plane %d is not what the whole-block path writes: the entry did not use it", p)
		}
	}

	// The control: unequal strides select the loop, which leaves the block alone. This pins the loop's
	// skip of a block whose start row the reference does not hold; the skip is not a requirement. If
	// the loop comes to write such a block, the comparison above no longer tells the two paths apart
	// and this test needs another block.
	b.ref.img.VStride--
	for p, got := range reconstruct() {
		if !bytes.Equal(got, start[p]) {
			t.Errorf("plane %d: the loop over the planes wrote the block too", p)
		}
	}
}

// The block-level entry gives the same pixels whether the whole-block path or the loop over the
// planes predicts: unequal U and V strides in the reference select the loop.
func TestReconstructInterBlock420MatchesPlaneLoop(t *testing.T) {
	const w, h = 128, 96
	rng := rand.New(rand.NewSource(421))
	hdr := &vp9dec.UncompressedHeader{Width: w, Height: h}
	for range 400 {
		b := newBlock420(rng, w, h)
		b.miRow, b.miCol = 2+rng.Intn(5), 2+rng.Intn(9)
		b.mi.SbType, b.mi.Mode = b.bsize, common.NewMv
		b.mi.RefFrame = [2]int8{vp9dec.LastFrame, vp9dec.NoRefFrame}
		b.mi.InterpFilter = uint8(rng.Intn(3)) // not bilinear: its whole-pel path comes first
		b.mi.Mv[0] = vp9dec.MV{Row: int16(rng.Intn(65) - 32), Col: int16(rng.Intn(65) - 32)}
		start := b.output()

		run := func() [3][]byte {
			copy(b.d.frameY, start[0])
			copy(b.d.frameU, start[1])
			copy(b.d.frameV, start[2])
			b.d.refFrames[0] = *b.ref
			if !b.d.reconstructVP9InterPredictBlock(hdr, b.mi, b.miRow, b.miCol, b.bsize) || b.d.unsupportedReconstruct {
				t.Fatalf("refused: %+v", b.mi)
			}
			return b.output()
		}
		block := run()
		uvW, uvH := w/2, h/2
		v := make([]byte, uvH*(b.ref.img.VStride+3))
		for r := range uvH {
			copy(v[r*(b.ref.img.VStride+3):], b.ref.img.V[r*b.ref.img.VStride:r*b.ref.img.VStride+uvW])
		}
		b.ref.img.V, b.ref.img.VStride = v, b.ref.img.VStride+3
		if b.predict(t) {
			t.Fatal("unequal strides were accepted: the loop would not be compared")
		}
		loop := run()
		for p := range block {
			if !bytes.Equal(block[p], loop[p]) {
				t.Fatalf("plane %d differs between the two paths: %+v", p, b.mi)
			}
			if bytes.Equal(block[p], start[p]) {
				t.Fatalf("plane %d was not written: %+v", p, b.mi)
			}
		}
	}
}
