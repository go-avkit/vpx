package decoder

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/go-avkit/vpx/internal/vp8/common"
)

// lfRowCase is one random picture: planes, modes and filter tables.
type lfRowCase struct {
	rows, cols int
	planes     []byte
	modes      []MacroblockMode
	lfi        common.LoopFilterInfo
}

func newLFRowCase(rng *rand.Rand, rows, cols int) *lfRowCase {
	c := &lfRowCase{rows: rows, cols: cols, modes: make([]MacroblockMode, rows*cols)}
	c.planes = make([]byte, rows*cols*384)
	// Small steps around a base, so that the filter masks are neither all open nor all shut; never a
	// flat picture, which no filter changes.
	base, spread := rng.IntN(200), 4+rng.IntN(37)
	for i := range c.planes {
		c.planes[i] = byte(base + rng.IntN(spread))
	}
	for i := range c.modes {
		c.modes[i] = MacroblockMode{
			Mode:        common.MBPredictionMode(rng.IntN(int(common.MBModeCount))),
			RefFrame:    common.MVReferenceFrame(rng.IntN(int(common.MaxRefFrames))),
			SegmentID:   uint8(rng.IntN(common.MaxMBSegments)),
			MBSkipCoeff: rng.IntN(2) == 0,
		}
	}
	common.InitLoopFilterInfo(&c.lfi, rng.IntN(8))
	common.InitLoopFilterFrame(&c.lfi, 0, common.LoopFilterFrameConfig{
		SegmentationEnabled: true,
		SegmentAbsDelta:     true,
		// One segment is not filtered at all; the others cover the three hev thresholds.
		SegmentLF:           [common.MaxMBSegments]int8{0, int8(1 + rng.IntN(14)), int8(15 + rng.IntN(25)), int8(40 + rng.IntN(24))},
		ModeRefDeltaEnabled: rng.IntN(2) == 0,
		RefDeltas:           [common.MaxRefLFDeltas]int8{2, 0, -2, -2},
		ModeDeltas:          [common.MaxModeLFDeltas]int8{4, -2, 2, 4},
	})
	return c
}

// image returns a view of a fresh copy of the planes, and the copy.
func (c *lfRowCase) image() (*common.Image, []byte) {
	buf := bytes.Clone(c.planes)
	y := c.rows * c.cols * 256
	uv := y / 4
	return &common.Image{
		Y: buf[:y:y], U: buf[y : y+uv : y+uv], V: buf[y+uv:],
		YStride: c.cols * 16, UStride: c.cols * 8, VStride: c.cols * 8,
	}, buf
}

// filterMBs filters the first n macroblocks of a row one macroblock at a time: the reference.
func (c *lfRowCase) filterMBs(img *common.Image, row, n int, frameType common.FrameType) {
	for col := range n {
		mode := &c.modes[row*c.cols+col]
		level := c.lfi.Level[mode.SegmentID][mode.RefFrame][c.lfi.ModeLFLUT[mode.Mode]]
		if level == 0 {
			continue
		}
		applyNormalLoopFilterMB(img, row, col, row*16*img.YStride+col*16, row*8*img.UStride+col*8, row*8*img.VStride+col*8,
			mode, frameType, level, &c.lfi)
	}
}

func lfRowCols() []int {
	return []int{1, 2, 17, lfRowBlock - 1, lfRowBlock, lfRowBlock + 1, 2*lfRowBlock + 3}
}

// TestFilterNormalRowMatchesMacroblocks holds the row call, and both row functions of the decoder,
// to the macroblock-by-macroblock filter.
func TestFilterNormalRowMatchesMacroblocks(t *testing.T) {
	rng := rand.New(rand.NewPCG(8, 27))
	for _, cols := range lfRowCols() {
		for _, frameType := range []common.FrameType{common.KeyFrame, common.InterFrame} {
			for range 4 {
				c := newLFRowCase(rng, 3, cols)
				ref, want := c.image()
				for row := range c.rows {
					c.filterMBs(ref, row, cols, frameType)
				}
				if cols > 2 && bytes.Equal(want, c.planes) {
					t.Fatalf("%d columns: the reference filtered nothing", cols)
				}
				for name, filter := range map[string]func(*common.Image, int) error{
					"row": func(img *common.Image, row int) error {
						return filterNormalRow(img, row, cols, c.modes, frameType, &c.lfi, false)
					},
					"row, checked": func(img *common.Image, row int) error {
						return filterNormalRow(img, row, cols, c.modes, frameType, &c.lfi, true)
					},
					"applyNormalLoopFilterRow": func(img *common.Image, row int) error {
						return applyNormalLoopFilterRow(img, row, cols, c.modes, frameType, &c.lfi)
					},
					"applyNormalLoopFilterRowUnchecked": func(img *common.Image, row int) error {
						applyNormalLoopFilterRowUnchecked(img, row, cols, c.modes, frameType, &c.lfi)
						return nil
					},
				} {
					img, got := c.image()
					for row := range c.rows {
						if err := filter(img, row); err != nil {
							t.Fatalf("%s, %d columns, row %d: %v", name, cols, row, err)
						}
					}
					if !bytes.Equal(got, want) {
						t.Fatalf("%s, %d columns, frame type %d: differs from the macroblock filter", name, cols, frameType)
					}
				}
			}
		}
	}
}

// TestFilterNormalRowStopsAtABadMode: a mode outside the tables is refused with the macroblocks
// before it filtered and nothing after it touched, as the macroblock loop does.
func TestFilterNormalRowStopsAtABadMode(t *testing.T) {
	rng := rand.New(rand.NewPCG(8, 28))
	const cols, row = lfRowBlock + 9, 1
	for _, at := range []int{0, 1, 5, lfRowBlock - 1, lfRowBlock, lfRowBlock + 1, cols - 1} {
		for name, spoil := range map[string]func(*MacroblockMode){
			"segment":   func(m *MacroblockMode) { m.SegmentID = common.MaxMBSegments },
			"reference": func(m *MacroblockMode) { m.RefFrame = common.MaxRefFrames },
			"mode":      func(m *MacroblockMode) { m.Mode = common.MBModeCount },
		} {
			c := newLFRowCase(rng, 2, cols)
			ref, want := c.image()
			c.filterMBs(ref, row, at, common.InterFrame)
			spoil(&c.modes[row*cols+at])
			img, got := c.image()
			err := func() (err error) {
				// A bad mode is an error, not an index out of range.
				defer func() {
					if p := recover(); p != nil {
						err = fmt.Errorf("panic: %v", p)
					}
				}()
				return filterNormalRow(img, row, cols, c.modes, common.InterFrame, &c.lfi, true)
			}()
			if !errors.Is(err, ErrLoopFilterBufferTooSmall) {
				t.Fatalf("bad %s at %d: error %v", name, at, err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("bad %s at %d: the planes differ from the macroblock loop's", name, at)
			}
		}
	}
}

// TestLFRowUsable: planes with two chroma strides keep the macroblock loop, which has one offset per
// plane.
func TestLFRowUsable(t *testing.T) {
	if got := lfRowUsable(&common.Image{UStride: 64, VStride: 64}); got != lfKernels {
		t.Errorf("equal chroma strides: %v, want %v", got, lfKernels)
	}
	if lfRowUsable(&common.Image{UStride: 64, VStride: 72}) {
		t.Error("the row call was chosen for two chroma strides")
	}
}

func BenchmarkFilterNormalRow(b *testing.B) {
	c := newLFRowCase(rand.New(rand.NewPCG(8, 29)), 2, 120)
	img, _ := c.image()
	b.Run("row", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if err := filterNormalRow(img, 1, c.cols, c.modes, common.InterFrame, &c.lfi, false); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("macroblocks", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			c.filterMBs(img, 1, c.cols, common.InterFrame)
		}
	})
}
