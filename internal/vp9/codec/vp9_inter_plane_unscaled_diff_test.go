package codec

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-avkit/vpx/internal/vp9/common"
	vp9dec "github.com/go-avkit/vpx/internal/vp9/decoder"
	"github.com/go-avkit/vpx/internal/vp9/tables"
)

// The oracle is libvpx v1.17.0 dec_build_inter_predictors (vp9/decoder/vp9_decodeframe.c) for an
// unscaled reference: the 8-tap separable convolution (vpx_convolve8_c: horizontal pass rounded
// and clamped to 8 bits, then vertical) of a source in which build_mc_border has replicated the
// frame's edge pixels without limit.
func clampInt(v, lo, hi int) int { return max(lo, min(v, hi)) }

type diffCase struct {
	W, H, ss, ssy       int
	bsize               common.BlockSize
	miRow, miCol        int
	mv                  vp9dec.MV
	filter              uint8
	x0, y0, bw, bh      int
	srcW, srcH          int
	srcStride, srcAlloc int
}

// oracle predicts the block with the libvpx port of vp9_libvpx_oracle_test.go into a bw*bh array,
// on a plane with the decoder's real 32-pixel border. When first is not nil the prediction is the
// compound one: it is averaged into a copy of first (the second reference of libvpx). oob reports
// that libvpx read past its border, where only the visible pixels are defined.
func (c *diffCase) oracle(frame []byte, first []byte) (out []byte, oob bool) {
	p := newLVPlane(frame, c.srcW, c.srcH)
	out = make([]byte, c.bw*c.bh)
	if first != nil {
		copy(out, first)
	}
	lvDecBuildInterPredictors(p, c.x0, c.y0, c.bw, c.bh, int(c.mv.Row), int(c.mv.Col), c.ss, c.ssy,
		tables.FilterKernels[c.filter], out, c.bw, first != nil)
	return out, p.oob
}

// sameBlock compares got with want; when oob only the pixels inside the visible frame count.
func (c *diffCase) sameBlock(got, want []byte, oob bool) bool {
	for i := range want {
		if oob && (c.x0+i%c.bw >= c.srcW || c.y0+i/c.bw >= c.srcH) {
			continue
		}
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func randomDiffCase(rng *rand.Rand) (diffCase, bool) {
	var c diffCase
	c.W = 8 + rng.Intn(128)
	c.H = 8 + rng.Intn(128)
	if rng.Intn(2) == 0 { // multiples of 8: libvpx skips build_mc_border for a whole-pel vector
		c.W &^= 7
		c.H &^= 7
	}
	c.ss, c.ssy = rng.Intn(2), rng.Intn(2)
	c.bsize = common.BlockSize(int(common.Block8x8) + rng.Intn(int(common.BlockSizes)-int(common.Block8x8)))
	c.miCol = rng.Intn((c.W + 7) >> 3)
	c.miRow = rng.Intn((c.H + 7) >> 3)
	pd := &vp9dec.MacroblockdPlane{SubsamplingX: uint8(c.ss), SubsamplingY: uint8(c.ssy)}
	pb := vp9dec.GetPlaneBlockSize(c.bsize, pd)
	if pb >= common.BlockSizes {
		return c, false
	}
	c.bw = int(common.Num4x4BlocksWideLookup[pb]) * 4
	c.bh = int(common.Num4x4BlocksHighLookup[pb]) * 4
	c.x0 = (c.miCol * common.MiSize) >> c.ss
	c.y0 = (c.miRow * common.MiSize) >> c.ssy
	c.srcW = (c.W + (1 << c.ss) - 1) >> c.ss
	c.srcH = (c.H + (1 << c.ssy) - 1) >> c.ssy
	c.filter = uint8(rng.Intn(4))
	span := [...]int{64, 1024, 16383}[rng.Intn(3)]
	rv := func() int16 {
		v := rng.Intn(2*span+1) - span
		if rng.Intn(4) == 0 {
			v &^= 7 // whole-pel in luma
		}
		return int16(v)
	}
	c.mv = vp9dec.MV{Row: rv(), Col: rv()}
	// A share of the cases is exactly whole-pel (mv = 0) or whole-pel on one axis, so that every
	// kernel choice (copy, horizontal only, vertical only, 2-D) and the whole-pel shortcut of
	// the unscaled path are reached even in the short run.
	switch rng.Intn(8) {
	case 0, 1:
		c.mv = vp9dec.MV{}
	case 2:
		c.mv.Row = 0
	case 3:
		c.mv.Col = 0
	}
	return c, true
}

// planeSetup builds the reference plane for a case: tight (stride = width, no border, as an
// external image) or with a replicated border of 32 pixels (the decoder's) around it.
type planeSetup struct {
	frame   []byte // srcW x srcH, stride srcW: what the oracle reads
	view    []byte // what the predictor is given as `src`
	stride  int
	ref     *vp9ReferenceFrame
	dst     []byte
	dstStrd int
}

func (c *diffCase) setup(rng *rand.Rand, border bool) *planeSetup {
	s := &planeSetup{frame: make([]byte, c.srcW*c.srcH)}
	rng.Read(s.frame)
	if !border {
		s.view, s.stride = s.frame, c.srcW
	} else {
		// A whole-pel 64-wide block may overhang the frame by up to 56 pixels (plus 8 taps). The
		// decoder's own border is 32: pixels past it are outside the visible frame and never
		// displayed or referenced, so the oracle comparison needs a border that covers the overhang.
		const b = lvBorder // VP9_DEC_BORDER_IN_PIXELS: the decoder's real border; a block that overhangs more is extended
		stride := c.srcW + 2*b
		full := make([]byte, stride*(c.srcH+2*b))
		for y := -b; y < c.srcH+b; y++ {
			for x := -b; x < c.srcW+b; x++ {
				full[(y+b)*stride+x+b] = s.frame[clampInt(y, 0, c.srcH-1)*c.srcW+clampInt(x, 0, c.srcW-1)]
			}
		}
		origin := b*stride + b
		s.view, s.stride = full[origin:], stride
		s.ref = &vp9ReferenceFrame{internal: &vp9InternalFrameLease{yFull: full},
			yOrigin: int32(origin), yBorder: b, valid: true}
	}
	s.dstStrd = c.x0 + c.bw + 8
	s.dst = make([]byte, s.dstStrd*(c.y0+c.bh+2))
	return s
}

func (c *diffCase) params(s *planeSetup, pd *vp9dec.MacroblockdPlane, mi *vp9dec.NeighborMi, dst []byte) *vp9InterPredictPlaneParams {
	p := &vp9InterPredictPlaneParams{
		hdr: &vp9dec.UncompressedHeader{Width: uint32(c.W), Height: uint32(c.H)},
		pd:  pd, mi: mi, dst: dst, src: s.view, bsize: c.bsize, miRow: c.miRow, miCol: c.miCol,
		srcBaseX: c.x0, srcBaseY: c.y0, dstBaseX: c.x0, dstBaseY: c.y0, bw: c.bw, bh: c.bh,
		dstStride: s.dstStrd, dstRows: len(dst) / s.dstStrd, srcStride: s.stride,
		srcRows: len(s.view) / s.stride, srcWidth: c.srcW, srcHeight: c.srcH,
	}
	if s.ref != nil {
		p.srcFull, p.srcOrigin = s.ref.internal.yFull, int(s.ref.yOrigin)
		p.srcBorderX, p.srcBorderY = int(s.ref.yBorder), int(s.ref.yBorder)
	}
	return p
}

func blockOf(dst []byte, stride, x0, y0, bw, bh int) []byte {
	out := make([]byte, 0, bw*bh)
	for y := 0; y < bh; y++ {
		out = append(out, dst[(y0+y)*stride+x0:(y0+y)*stride+x0+bw]...)
	}
	return out
}

func diffCaseCount() int {
	if testing.Short() {
		return 4000
	}
	return 60000
}

// The new unscaled plane predictor, the general predictor and the libvpx oracle agree on random
// frames, block sizes (4:4:4, 4:2:0, 4:4:0 and 4:2:2 chroma), filters and vectors up to +-16383,
// with and without a reference border, including blocks past the frame edges (where
// build_mc_border runs) and whole-pel vectors on frames whose size is a multiple of 8.
func TestPredictPlaneUnscaledMatchesGeneralAndLibvpx(t *testing.T) {
	rng := rand.New(rand.NewSource(1517))
	ran := 0
	for ran < diffCaseCount() {
		c, ok := randomDiffCase(rng)
		if !ok {
			continue
		}
		ran++
		for _, border := range []bool{false, true} {
			s := c.setup(rng, border)
			pd := &vp9dec.MacroblockdPlane{SubsamplingX: uint8(c.ss), SubsamplingY: uint8(c.ssy)}
			mi := &vp9dec.NeighborMi{InterpFilter: c.filter}
			want, oob := c.oracle(s.frame, nil)

			dNew := &VP9Decoder{}
			dstNew := make([]byte, len(s.dst))
			if !dNew.vp9PredictPlaneUnscaled(s.ref, 0, mi, pd, dstNew, s.dstStrd, s.view, s.stride,
				c.x0, c.y0, c.bw, c.bh, c.srcW, c.srcH, c.mv) {
				t.Fatalf("new path refused %+v border=%v", c, border)
			}
			dstOld := make([]byte, len(s.dst))
			dOld := &VP9Decoder{}
			if !dOld.reconstructVP9InterPredictPlaneAt(c.params(s, pd, mi, dstOld), 0, 0, c.bw, c.bh, c.mv) {
				t.Fatalf("general path refused %+v border=%v", c, border)
			}
			if got := blockOf(dstNew, s.dstStrd, c.x0, c.y0, c.bw, c.bh); !c.sameBlock(got, want, oob) {
				t.Fatalf("new path differs from libvpx oracle: %+v border=%v", c, border)
			}
			if !bytes.Equal(dstNew, dstOld) {
				t.Fatalf("new path differs from the general path: %+v border=%v", c, border)
			}
		}
	}
}

// Compound prediction (the second reference averages into the first: ROUND_POWER_OF_TWO(a+b, 1))
// is reachable only through the general predictor; it matches the oracle.
func TestPredictPlaneGeneralCompoundAverageMatchesLibvpx(t *testing.T) {
	rng := rand.New(rand.NewSource(1518))
	for ran := 0; ran < diffCaseCount()/4; {
		c, ok := randomDiffCase(rng)
		if !ok {
			continue
		}
		ran++
		s := c.setup(rng, rng.Intn(2) == 0)
		pd := &vp9dec.MacroblockdPlane{SubsamplingX: uint8(c.ss), SubsamplingY: uint8(c.ssy)}
		mi := &vp9dec.NeighborMi{InterpFilter: c.filter}
		rng.Read(s.dst)
		first := blockOf(s.dst, s.dstStrd, c.x0, c.y0, c.bw, c.bh)
		p := c.params(s, pd, mi, s.dst)
		p.avg = 1
		if !(&VP9Decoder{}).reconstructVP9InterPredictPlaneAt(p, 0, 0, c.bw, c.bh, c.mv) {
			t.Fatalf("general path refused %+v", c)
		}
		want, oob := c.oracle(s.frame, first)
		if got := blockOf(s.dst, s.dstStrd, c.x0, c.y0, c.bw, c.bh); !c.sameBlock(got, want, oob) {
			t.Fatalf("compound average differs from libvpx: %+v", c)
		}
	}
}

// A whole-pel vector, on a frame whose size is a multiple of 8, with a block that reaches past the
// crop edge of a reference that has no border: libvpx reads its replicated border; a plane without
// one must be extended, never read out of range (before this was bounded it panicked in
// pixel.CopyBlock, or read the next row).
func TestPredictPlaneBorderlessWholePelPastCropEdgeIsBounded(t *testing.T) {
	for _, tc := range []struct {
		name         string
		size         int // the frame is size x size, a multiple of 8
		x0, y0, w, h int // an aligned block, as the bitstream places it
		bsize        common.BlockSize
	}{
		{"64x64 over a 40x40 frame", 40, 0, 0, 64, 64, common.Block64x64},
		{"right edge", 72, 64, 0, 64, 64, common.Block64x64},
		{"bottom edge", 72, 0, 64, 64, 64, common.Block64x64},
		{"corner", 72, 64, 64, 32, 32, common.Block32x32},
		{"16x16 over a 8x8 frame", 8, 0, 0, 16, 16, common.Block16x16},
		{"in frame", 64, 0, 0, 64, 64, common.Block64x64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := diffCase{W: tc.size, H: tc.size, srcW: tc.size, srcH: tc.size, x0: tc.x0, y0: tc.y0,
				bw: tc.w, bh: tc.h, bsize: tc.bsize, miRow: tc.y0 / 8, miCol: tc.x0 / 8}
			s := c.setup(rand.New(rand.NewSource(7)), false)
			pd := &vp9dec.MacroblockdPlane{}
			mi := &vp9dec.NeighborMi{}
			want, oob := c.oracle(s.frame, nil)

			dst := make([]byte, len(s.dst))
			if !(&VP9Decoder{}).vp9PredictPlaneUnscaled(nil, 0, mi, pd, dst, s.dstStrd, s.view, s.stride,
				c.x0, c.y0, c.bw, c.bh, c.srcW, c.srcH, vp9dec.MV{}) {
				t.Fatal("refused a block that libvpx predicts")
			}
			if got := blockOf(dst, s.dstStrd, c.x0, c.y0, c.bw, c.bh); !c.sameBlock(got, want, oob) {
				t.Fatal("unscaled path: not the replicated edge")
			}
			dst2 := make([]byte, len(s.dst))
			if !(&VP9Decoder{}).reconstructVP9InterPredictPlaneAt(c.params(s, pd, mi, dst2), 0, 0, c.bw, c.bh, vp9dec.MV{}) {
				t.Fatal("general path refused a block that libvpx predicts")
			}
			if !bytes.Equal(dst, dst2) {
				t.Fatal("general path differs from the unscaled path")
			}
		})
	}
}

func TestVP9SourceWindowFits(t *testing.T) {
	const big = int(^uint(0) >> 1)
	for _, tc := range []struct {
		name                       string
		srcX, off, stride, n, w, h int
		want                       bool
	}{
		{"inside", 8, 8, 64, 64 * 64, 16, 16, true},
		{"exact end", 48, 48 + 48*64, 64, 64 * 64, 16, 16, true},
		{"one row short", 48, 48 + 49*64, 64, 64 * 64, 16, 16, false},
		{"past the stride", 56, 56, 64, 64 * 64, 16, 16, false},
		{"negative column", -1, 0, 64, 64 * 64, 8, 8, false},
		{"negative offset", 0, -1, 64, 64 * 64, 8, 8, false},
		{"stride below width", 0, 0, 4, 64, 8, 8, false},
		{"huge offset does not overflow", 0, big, 64, 64 * 64, 8, 8, false},
		{"huge stride does not overflow", 0, 0, big, 64, 8, 8, false},
		// (h-1)*stride is exactly 2^bits, which wraps to 0 and would pass the bound.
		{"stride times rows wraps to zero", 0, 0, big/8 + 1, 64, 8, 17, false},
		// 4*(big/2+2) = 2^bits + 4 wraps to 4, a small positive value that would pass the bound.
		{"stride times rows wraps to a small value", 0, 0, big/2 + 2, 64, 8, 5, false},
	} {
		if got := vp9SourceWindowFits(tc.srcX, tc.off, tc.stride, tc.n, tc.w, tc.h); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The dispatch condition, both ways, read from the source: vp9PredictPlaneUnscaled and
// vp9PredictBlock420 are each called once, and only in reconstructVP9InterPredictBlock, below the
// high-bit-depth return and inside the conditions single reference, at least 8x8, all planes,
// reference the size of the frame (not scaled). Compound, sub-8x8, scaled and high-bit-depth blocks
// therefore take the general path.
func TestUnscaledPlaneDispatchCondition(t *testing.T) {
	for _, callee := range []string{"vp9PredictPlaneUnscaled", "vp9PredictBlock420"} {
		t.Run(callee, func(t *testing.T) { checkUnscaledDispatch(t, callee) })
	}
}

func checkUnscaledDispatch(t *testing.T, callee string) {
	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			var conds []string
			var stack []ast.Node
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if n == nil {
					stack = stack[:len(stack)-1]
					return true
				}
				stack = append(stack, n)
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != callee {
					return true
				}
				calls++
				if fn.Name.Name != "reconstructVP9InterPredictBlock" {
					t.Errorf("%s calls %s", fn.Name.Name, callee)
				}
				src, _ := os.ReadFile(name)
				for i, s := range stack {
					if is, ok := s.(*ast.IfStmt); ok {
						cond := string(src[fset.Position(is.Cond.Pos()).Offset:fset.Position(is.Cond.End()).Offset])
						if i+1 < len(stack) && stack[i+1] == ast.Node(is.Cond) {
							continue // the call is the condition itself (`if !d.callee(...)`)
						}
						// The call must sit in the then-branch: in an else it runs when the guard fails.
						if i+1 < len(stack) && stack[i+1] != ast.Node(is.Body) {
							t.Errorf("the call is not in the then-branch of `if %s`", cond)
						}
						conds = append(conds, cond)
					}
				}
				// The high-bit-depth branch is an earlier top-level statement that returns.
				highbd := false
				for _, st := range fn.Body.List {
					if st.Pos() >= stack[1].Pos() && st.End() <= stack[1].End() {
						break
					}
					if is, ok := st.(*ast.IfStmt); ok {
						c := string(src[fset.Position(is.Cond.Pos()).Offset:fset.Position(is.Cond.End()).Offset])
						if strings.Contains(c, "BitDepth > vp9dec.Bits8") && !strings.HasPrefix(c, "!") &&
							!strings.Contains(c, "||") && len(is.Body.List) > 0 {
							// The branch must return: falling through would reach the call.
							if _, ret := is.Body.List[len(is.Body.List)-1].(*ast.ReturnStmt); ret {
								highbd = true
							}
						}
					}
				}
				if !highbd {
					t.Errorf("no high-bit-depth early return before the call")
				}
				return true
			})
			if fn.Name.Name == "reconstructVP9InterPredictBlock" {
				if len(conds) == 0 {
					t.Errorf("the call is not inside any if")
				}
				// Each required guard must appear, unnegated, in an enclosing condition with no
				// disjunction (an || would let the call run without the guard).
				for _, want := range []string{"nrefs == 1", "mi.SbType >= common.Block8x8",
					"d.predictPlaneMode == vp9PredictAllPlanes",
					"ref.img.Width == int(hdr.Width)", "ref.img.Height == int(hdr.Height)"} {
					found := false
					for _, c := range conds {
						i := strings.Index(c, want)
						if i >= 0 && !strings.Contains(c, "||") && !strings.HasPrefix(c, "!") &&
							!(i > 0 && c[i-1] == '!') {
							found = true
						}
					}
					if !found {
						t.Errorf("the call is not guarded by %q (guards: %s)", want, strings.Join(conds, " && "))
					}
				}
			}
		}
	}
	if calls != 1 {
		t.Errorf("%s is called %d times, want 1", callee, calls)
	}
}

// A block that starts before the plane or past its last byte is refused and never indexes out of
// range. The refusal is asserted: a panic in the predictor is reported as a failure of this test.
func TestPredictPlaneUnscaledRefusesStartOutsidePlaneWithoutPanic(t *testing.T) {
	for _, c := range []struct {
		name   string
		x0, y0 int
	}{
		{"column before the plane", -1, 0},
		{"column and row before the plane", -8, -8},
		{"row before the plane", 0, -1},
		{"row after the plane", 0, 64},
	} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: the predictor panicked: %v", c.name, r)
				}
			}()
			f := newPlaneFixture()
			if f.predict(c.x0, c.y0, 8, 8, vp9dec.MV{}) {
				t.Errorf("%s: accepted", c.name)
			}
		}()
	}
}
