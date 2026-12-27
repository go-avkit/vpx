// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package decoder

import (
	"math/rand/v2"
	"testing"

	"github.com/go-avkit/vpx/internal/vp8/boolcoder"
	"github.com/go-avkit/vpx/internal/vp8/common"
	"github.com/go-avkit/vpx/internal/vp8/tables"
)

// eagerInterModes is the loop DecodeInterModeGrid had: decodeInterMacroblockAt
// for each macroblock, which finds the candidate vectors of every one.
func eagerInterModes(br *boolcoder.Decoder, rows, cols int, segmentation *SegmentationHeader, header ModeHeader, probs *ModeProbs, signBias [common.MaxRefFrames]bool, modes []MacroblockMode) error {
	for row := range rows {
		for col := range cols {
			index := row*cols + col
			var above, left, aboveLeft *MacroblockMode
			if row > 0 {
				above = &modes[index-cols]
			}
			if col > 0 {
				left = &modes[index-1]
			}
			if row > 0 && col > 0 {
				aboveLeft = &modes[index-cols-1]
			}
			if err := decodeInterMacroblockAt(br, row, col, rows, cols, segmentation, header, probs, above, left, aboveLeft, signBias, &modes[index]); err != nil {
				return err
			}
		}
	}
	return nil
}

// meant is m without the arrays that its mode does not use.
func meant(m MacroblockMode) MacroblockMode {
	if m.Mode != common.BPred {
		m.BModes = [16]common.BPredictionMode{}
	}
	if m.Mode != common.SplitMV {
		m.BlockMV = [16]MotionVector{}
	}
	return m
}

// interModeCase draws the headers of one frame. Probabilities are drawn near one
// end or the other as often as in the middle, so that every mode turns up in
// numbers.
func interModeCase(rng *rand.Rand) (seg *SegmentationHeader, header ModeHeader, probs ModeProbs, signBias [common.MaxRefFrames]bool) {
	prob := func() uint8 {
		switch rng.IntN(4) {
		case 0:
			return uint8(rng.IntN(40))
		case 1:
			return uint8(216 + rng.IntN(40))
		}
		return uint8(rng.Uint32())
	}
	header = ModeHeader{MBNoCoeffSkip: rng.IntN(3) != 0, ProbSkipFalse: prob(),
		ProbIntra: uint8(rng.IntN(120)), ProbLast: prob(), ProbGolden: prob()}
	ResetModeProbs(&probs)
	if rng.IntN(2) == 0 {
		for i := range probs.YMode {
			probs.YMode[i] = prob()
		}
		for c := range probs.MV {
			for i := range tables.MVPCount {
				probs.MV[c][i] = prob()
			}
		}
	}
	for i := 1; i < len(signBias); i++ {
		signBias[i] = rng.IntN(2) == 0
	}
	if n := rng.IntN(4); n != 0 {
		seg = &SegmentationHeader{Enabled: n != 1, UpdateMap: rng.IntN(2) == 0}
		for i := range seg.TreeProbs {
			seg.TreeProbs[i] = prob()
		}
	}
	return seg, header, probs, signBias
}

// TestInterModesAreTheEagerOnes reads runs of random frames, each over the modes
// the last one left, with DecodeInterModeGrid and with eagerInterModes, and
// wants the same modes, the same Err and the same bits after them.
func TestInterModesAreTheEagerOnes(t *testing.T) {
	defer failOnPanic(t, "reading random frames")
	rng := rand.New(rand.NewPCG(8, 28))
	var modesSeen [32]int
	var truncated, whole, sameThird, swapped int
	for round := range 1500 {
		rows, cols := 1+rng.IntN(7), 1+rng.IntN(7)
		got := make([]MacroblockMode, rows*cols)
		for i := range got {
			got[i].SegmentID = uint8(rng.IntN(4))
			got[i].Partition = 3
			got[i].Is4x4 = true
			got[i].UVMode = common.TMPred
			got[i].MV = MotionVector{Row: 7, Col: -9}
			for b := range 16 {
				got[i].BModes[b] = common.BPredictionMode(1 + b%9)
				got[i].BlockMV[b] = MotionVector{Row: int16(b + 1), Col: 5}
			}
		}
		want := append([]MacroblockMode(nil), got...)
		for frame := range 3 {
			seg, header, probs, signBias := interModeCase(rng)
			data := make([]byte, 1+rng.IntN(20*rows*cols))
			for i := range data {
				data[i] = byte(rng.Uint32())
			}
			var a, b boolcoder.Decoder
			if err := a.Init(data); err != nil {
				t.Fatal(err)
			}
			b = a
			if err := DecodeInterModeGrid(&a, rows, cols, seg, header, &probs, signBias, got); err != nil {
				t.Fatal(err)
			}
			if err := eagerInterModes(&b, rows, cols, seg, header, &probs, signBias, want); err != nil {
				t.Fatal(err)
			}
			for i := range got {
				if g, w := meant(got[i]), meant(want[i]); g != w {
					t.Fatalf("round %d frame %d, %dx%d, macroblock %d:\n got %+v\nwant %+v", round, frame, rows, cols, i, g, w)
				}
				modesSeen[want[i].Mode]++
			}
			if (a.Err() == nil) != (b.Err() == nil) {
				t.Fatalf("round %d frame %d: Err %v, want %v", round, frame, a.Err(), b.Err())
			}
			if a.Err() != nil {
				truncated++
			} else {
				whole++
			}
			for i := range 40 {
				if g, w := a.ReadBool(128), b.ReadBool(128); g != w {
					t.Fatalf("round %d frame %d: bit %d after the modes is %d, want %d", round, frame, i, g, w)
				}
			}
			same, swap := candidateCases(want, rows, cols, signBias)
			sameThird += same
			swapped += swap
		}
	}
	for m := common.DCPred; m <= common.SplitMV; m++ {
		if modesSeen[m] == 0 {
			t.Errorf("no macroblock had mode %d", m)
		}
	}
	if truncated == 0 || whole == 0 || sameThird == 0 || swapped == 0 {
		t.Errorf("%d frames cut short, %d whole, %d macroblocks whose third vector is the first, %d whose second weighs most: want some of each",
			truncated, whole, sameThird, swapped)
	}
	t.Logf("%d cut short, %d whole, %d third as first, %d swapped, modes %v", truncated, whole, sameThird, swapped, modesSeen)
}

// candidateCases counts the inter macroblocks away from the edges that have
// moving neighbours whose vectors are A, B, A, and those whose left and
// above-left neighbours share a vector that the one above does not have.
func candidateCases(modes []MacroblockMode, rows, cols int, signBias [common.MaxRefFrames]bool) (sameThird, swapped int) {
	for row := 1; row < rows; row++ {
		for col := 1; col < cols; col++ {
			i := row*cols + col
			ref := modes[i].RefFrame
			if ref == common.IntraFrame || modes[i].Mode == common.ZeroMV {
				continue
			}
			var mvs [3]MotionVector
			moving := true
			for k, n := range []*MacroblockMode{&modes[i-cols], &modes[i-1], &modes[i-cols-1]} {
				moving = moving && n.RefFrame != common.IntraFrame && !n.MV.IsZero()
				mvs[k] = biasMotionVector(n.MV, n.RefFrame, ref, signBias)
			}
			if !moving || mvs[0] == mvs[1] {
				continue
			}
			if mvs[2] == mvs[0] {
				sameThird++
			}
			if mvs[2] == mvs[1] {
				swapped++
			}
		}
	}
	return sameThird, swapped
}

// failOnPanic, deferred, makes a panic a failure of the test, which can then say
// what was being read.
func failOnPanic(t *testing.T, what string) {
	if r := recover(); r != nil {
		t.Errorf("%s: panic: %v", what, r)
	}
}

// TestInterModeSegment wants a macroblock's segment to go back to 0 when
// segmentation is off, to stay when it is on without a new map, and to be read
// when there is one.
func TestInterModeSegment(t *testing.T) {
	const old = 2
	for _, c := range []struct {
		name string
		seg  *SegmentationHeader
		want uint8
	}{
		{"no header", nil, 0},
		{"off", &SegmentationHeader{UpdateMap: true}, 0},
		{"on, same map", &SegmentationHeader{Enabled: true}, old},
		{"on, new map", &SegmentationHeader{Enabled: true, UpdateMap: true, TreeProbs: [3]uint8{128, 128, 128}}, 3},
	} {
		t.Run(c.name, func(t *testing.T) {
			defer failOnPanic(t, "reading the modes")
			// All ones: each bit of the segment's tree is 1, which is segment 3.
			data := make([]byte, 64)
			for i := range data {
				data[i] = 0xff
			}
			var br boolcoder.Decoder
			if err := br.Init(data); err != nil {
				t.Fatal(err)
			}
			var probs ModeProbs
			ResetModeProbs(&probs)
			header := ModeHeader{ProbIntra: 128, ProbLast: 128, ProbGolden: 128}
			modes := []MacroblockMode{{SegmentID: old}}
			decodeInterModes(&br, 1, 1, c.seg, header, &probs, [common.MaxRefFrames]bool{}, modes)
			if got := modes[0].SegmentID; got != c.want {
				t.Errorf("segment %d, want %d", got, c.want)
			}
		})
	}
}

// TestInterModeLimits reads NEWMV macroblocks at the corners of the largest
// frame VP8 has, where a limit lies far outside an int16, and of a small one.
func TestInterModeLimits(t *testing.T) {
	for _, size := range [][2]int{{1, 1024}, {1024, 1}, {2, 3}} {
		rows, cols := size[0], size[1]
		r := interModeReader{top: -mbEdgeStep, bottom: rows * mbEdgeStep, left: -mbEdgeStep, right: cols * mbEdgeStep}
		for row := range rows {
			r.left, r.right = -mbEdgeStep, cols*mbEdgeStep
			for col := range cols {
				for _, mv := range []MotionVector{{Row: 32767, Col: -32768}, {Row: -32768, Col: 32767}, {Row: 129, Col: -129}, {Row: -3, Col: 4}} {
					if got, want := r.clamp(mv), clampMotionVectorToModeEdges(mv, row, col, rows, cols); got != want {
						t.Fatalf("%dx%d, macroblock %d,%d, %v: %v, want %v", rows, cols, row, col, mv, got, want)
					}
				}
				r.left -= mbEdgeStep
				r.right -= mbEdgeStep
			}
			r.top -= mbEdgeStep
			r.bottom -= mbEdgeStep
		}
	}
}
