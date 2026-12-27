package dsp

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"testing"

	"github.com/go-avkit/vpx/internal/pixel"
	"github.com/go-avkit/vpx/internal/vp8/common"
)

// TestIntra4TapsKeepTheSelectors checks that the three folded indices of every
// sample stand for the same four as the table they come from.
func TestIntra4TapsKeepTheSelectors(t *testing.T) {
	for mode := range intra4Selectors {
		for i := range 16 {
			var want, got [16]int
			for k := range 4 {
				want[intra4Selectors[mode][k][i]]++
			}
			got[intra4Taps[mode][0][i]]++
			got[intra4Taps[mode][1][i]]++
			got[intra4Taps[mode][2][i]] += 2
			if got != want {
				t.Errorf("mode %d sample %d: taps %v, want %v", mode, i, got, want)
			}
		}
	}
}

// TestIntra4x4EdgeMatchesReference compares every mode with its definition.
func TestIntra4x4EdgeMatchesReference(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := range 20000 {
		var border [16]byte
		r.Read(border[:13])
		mode := common.BPredictionMode(i % (int(common.BHUPred) + 2))
		stride := 4 + r.Intn(20)
		want := make([]byte, 3*stride+4)
		r.Read(want)
		got := bytes.Clone(want)

		valid := true
		switch {
		case mode == common.BDCPred:
			sum := 4
			for k := range 4 {
				sum += int(border[k]) + int(border[8+k])
			}
			for k := range 16 {
				want[(k>>2)*stride+k&3] = byte(sum >> 3)
			}
		case mode == common.BTMPred:
			for k := range 16 {
				s := int(border[k&3]) + int(border[8+k>>2]) - int(border[12])
				want[(k>>2)*stride+k&3] = byte(min(max(s, 0), 255))
			}
		case mode <= common.BHUPred:
			pixel.Intra4Scalar(want, stride, &border, &intra4Selectors[mode-common.BVEPred])
		default:
			valid = false
		}
		ok := Intra4x4Edge(got, stride, mode, binary.LittleEndian.Uint64(border[:]), binary.LittleEndian.Uint32(border[8:]), border[12])
		if ok != valid || !bytes.Equal(got, want) {
			t.Fatalf("mode %d stride %d border %v: ok %v, want %v\n got %v\nwant %v", mode, stride, border, ok, valid, got, want)
		}
	}
}
