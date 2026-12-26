package decoder

import (
	"slices"
	"testing"

	"github.com/go-avkit/vpx/internal/vp9/common"
)

// zeroed returns the indices ResetSkipContext cleared in a buffer of ones.
func zeroed(buf []uint8) []int {
	var out []int
	for i, v := range buf {
		if v == 0 {
			out = append(out, i)
		}
	}
	return out
}

func ones(n int) []uint8 {
	b := make([]uint8, n)
	for i := range b {
		b[i] = 1
	}
	return b
}

func span(from, n int) []int {
	var out []int
	for i := range n {
		out = append(out, from+i)
	}
	return out
}

// Every block size clears a window of its own width and height in 4x4 units, and nothing beside it.
func TestResetSkipContextWindow(t *testing.T) {
	for bsize := common.BlockSize(0); bsize < common.BlockSizes; bsize++ {
		bw := int(common.Num4x4BlocksWideLookup[bsize])
		bh := int(common.Num4x4BlocksHighLookup[bsize])
		planes := []MacroblockdPlane{{AboveContext: ones(48), LeftContext: ones(64)}}
		ResetSkipContext(planes, bsize, 8, 8)
		if got := zeroed(planes[0].AboveContext); !slices.Equal(got, span(16, bw)) {
			t.Errorf("block size %d: above cleared %v, want %v", bsize, got, span(16, bw))
		}
		if got := zeroed(planes[0].LeftContext); !slices.Equal(got, span(16, bh)) {
			t.Errorf("block size %d: left cleared %v, want %v", bsize, got, span(16, bh))
		}
	}
}

func TestClearSkipWindow(t *testing.T) {
	for n := range 33 {
		buf := ones(n + 2)
		clearSkipWindow(buf[1 : 1+n])
		if got := zeroed(buf); !slices.Equal(got, span(1, n)) {
			t.Errorf("width %d: cleared %v, want %v", n, got, span(1, n))
		}
	}
}

// The window of each plane follows from the block position: column miCol*2 above, row miRow*2
// wrapped at the left buffer's length, both shifted by the plane's subsampling.
func TestResetSkipContextPosition(t *testing.T) {
	for _, tc := range []struct {
		name         string
		ssX, ssY     uint8
		miRow, miCol int
		aboveLen     int
		leftLen      int
		above, left  []int
		bsize        common.BlockSize
	}{
		{"luma", 0, 0, 9, 5, 32, 16, span(10, 2), span(2, 2), common.Block8x8},
		{"chroma", 1, 1, 9, 5, 16, 8, span(5, 1), span(1, 1), common.Block8x8},
		{"left not a power of two", 0, 0, 9, 0, 32, 12, span(0, 2), span(6, 2), common.Block8x8},
		{"window ends at the buffer end", 0, 0, 7, 7, 16, 16, span(14, 2), span(14, 2), common.Block8x8},
		{"above too short", 0, 0, 0, 8, 17, 16, nil, span(0, 2), common.Block8x8},
		{"left too short", 0, 0, 1, 0, 32, 3, span(0, 2), nil, common.Block8x8},
		{"no left buffer", 0, 0, 1, 0, 32, 0, span(0, 2), nil, common.Block8x8},
		{"invalid block size", 0, 0, 0, 0, 16, 16, nil, nil, common.BlockInvalid},
	} {
		planes := []MacroblockdPlane{{SubsamplingX: tc.ssX, SubsamplingY: tc.ssY,
			AboveContext: ones(tc.aboveLen), LeftContext: ones(tc.leftLen)}}
		ResetSkipContext(planes, tc.bsize, tc.miRow, tc.miCol)
		if got := zeroed(planes[0].AboveContext); !slices.Equal(got, tc.above) {
			t.Errorf("%s: above cleared %v, want %v", tc.name, got, tc.above)
		}
		if got := zeroed(planes[0].LeftContext); !slices.Equal(got, tc.left) {
			t.Errorf("%s: left cleared %v, want %v", tc.name, got, tc.left)
		}
	}
}
