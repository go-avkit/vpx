package decoder

import (
	"bytes"
	"math/rand"
	"testing"

	"github.com/go-avkit/vpx/internal/vp8/common"
)

func cloneFrame(t *testing.T, fb *common.FrameBuffer, width, height int) *common.FrameBuffer {
	t.Helper()
	c := new(common.FrameBuffer)
	if err := c.Resize(width, height, 32, 32); err != nil {
		t.Fatal(err)
	}
	copy(c.Img.YFull, fb.Img.YFull)
	copy(c.Img.UFull, fb.Img.UFull)
	copy(c.Img.VFull, fb.Img.VFull)
	return c
}

func randomIntraMode(r *rand.Rand) MacroblockMode {
	mode := MacroblockMode{
		Mode:        common.MBPredictionMode(r.Intn(int(common.BPred) + 1)),
		UVMode:      common.MBPredictionMode(r.Intn(int(common.TMPred) + 1)),
		MBSkipCoeff: r.Intn(3) == 0,
	}
	mode.Is4x4 = mode.Mode == common.BPred
	for b := range mode.BModes {
		mode.BModes[b] = common.BPredictionMode(r.Intn(int(common.BHUPred) + 1))
	}
	switch r.Intn(40) { // modes no stream decodes to
	case 0:
		mode.Is4x4 = !mode.Is4x4
	case 1:
		mode.UVMode = common.BPred
	case 2:
		mode.BModes[r.Intn(16)] = common.BHUPred + 1
	case 3:
		mode.Mode = common.BPred + 1
	}
	return mode
}

func randomIntraTokens(r *rand.Rand) *MacroblockTokens {
	tokens := new(MacroblockTokens)
	for b := range tokens.EOB {
		switch r.Intn(3) {
		case 1:
			tokens.EOB[b] = 1
			tokens.QCoeff[b][0] = int16(r.Intn(60) - 30)
		case 2:
			tokens.EOB[b] = uint8(2 + r.Intn(15))
			for c := range tokens.QCoeff[b] {
				tokens.QCoeff[b][c] = int16(r.Intn(30) - 15)
			}
		}
	}
	return tokens
}

// TestIntraDirectMatchesRefs reconstructs macroblocks at every position of
// small frames from the frame and from built references, which must accept the
// same modes and leave the same frame, borders included.
func TestIntraDirectMatchesRefs(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	var dequant common.MacroblockDequant
	for c := range 16 {
		dequant.Y1[c], dequant.Y1DC[c], dequant.Y2[c], dequant.UV[c] = 20, 20, 30, 25
	}
	accepted, refused := 0, 0
	for _, size := range [][2]int{{64, 48}, {70, 50}, {16, 16}, {33, 17}} {
		width, height := size[0], size[1]
		cols, rows := (width+15)/16, (height+15)/16
		for i := range 400 * rows * cols {
			row, col := i/cols%rows, i%cols
			direct := randomReference(t, r, width, height)
			refs := cloneFrame(t, direct, width, height)
			mode := randomIntraMode(r)
			tokens := randomIntraTokens(r)

			var a, b IntraReconstructionScratch
			got := reconstructIntraAt(&direct.Img, row, col, &mode, tokens, &dequant, &a)
			img := &refs.Img
			y, u, v := row*16*img.YStride+col*16, row*8*img.UStride+col*8, row*8*img.VStride+col*8
			want := ReconstructIntraMacroblock(&mode, tokens, &dequant, BuildIntraPredictorRefs(img, row, col, &b.Refs),
				img.Y[y:], img.YStride, img.U[u:], img.UStride, img.V[v:], img.VStride, &b.Residual)
			if got != want {
				t.Fatalf("%dx%d row %d col %d mode %+v: accepted %v, want %v", width, height, row, col, mode, got, want)
			}
			if !bytes.Equal(direct.Img.YFull, img.YFull) || !bytes.Equal(direct.Img.UFull, img.UFull) || !bytes.Equal(direct.Img.VFull, img.VFull) {
				t.Fatalf("%dx%d row %d col %d mode %+v: the frames differ", width, height, row, col, mode)
			}
			if got {
				accepted++
			} else {
				refused++
			}
		}
	}
	if accepted < 1000 || refused < 100 {
		t.Fatalf("%d macroblocks accepted and %d refused: the test covers too little", accepted, refused)
	}
}

// TestIntraDirectReadsTheFrame checks which macroblocks are predicted without
// building references: those leave the reference scratch as it was.
func TestIntraDirectReadsTheFrame(t *testing.T) {
	const cols, rows = 5, 4
	r := rand.New(rand.NewSource(2))
	fb := randomReference(t, r, cols*16, rows*16)
	mode := MacroblockMode{Mode: common.DCPred, UVMode: common.DCPred, MBSkipCoeff: true}
	var dequant common.MacroblockDequant
	for row := range rows {
		for col := range cols {
			var scratch IntraReconstructionScratch
			for i := range scratch.Refs.YAbove {
				scratch.Refs.YAbove[i] = 0xa5
			}
			before := scratch.Refs
			if !reconstructIntraAt(&fb.Img, row, col, &mode, new(MacroblockTokens), &dequant, &scratch) {
				t.Fatalf("row %d col %d refused", row, col)
			}
			inside := row > 0 && col > 0 && col < cols-1
			if direct := scratch.Refs == before; direct != inside {
				t.Errorf("row %d col %d: predicted from the frame %v, want %v", row, col, direct, inside)
			}
		}
	}
}
