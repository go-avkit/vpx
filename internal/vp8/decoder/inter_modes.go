// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package decoder

import (
	"github.com/go-avkit/vpx/internal/vp8/boolcoder"
	"github.com/go-avkit/vpx/internal/vp8/common"
	"github.com/go-avkit/vpx/internal/vp8/tables"
)

// interModeReader reads the modes and motion vectors of an inter frame. It gives
// what decodeInterMacroblockAt gives, but works out a macroblock's candidate
// vectors only once its first mode bit says they are needed, as libvpx's
// read_mb_modes_mv does (vp8/decoder/decodemv.c).
//
// It leaves two arrays of a MacroblockMode as they were, where
// decodeInterMacroblockAt clears them: BModes of an inter macroblock and BlockMV
// of one that is not SPLITMV. BModes means something only with BPred, and
// BlockMV only with SPLITMV.
type interModeReader struct {
	br           *boolcoder.Decoder
	segmentation *SegmentationHeader // nil when segmentation is off
	header       ModeHeader
	probs        *ModeProbs
	signBias     [common.MaxRefFrames]bool

	// How far a vector may point, in the units of a vector, for the
	// macroblock being read.
	top, bottom, left, right int
}

// mbEdgeStep is what a move of one macroblock changes in interModeReader's
// limits, and how far beyond the frame's edge they lie: 16 pixels of 8 units.
const mbEdgeStep = 16 << 3

// decodeInterModes reads the modes of a rows x cols inter frame into modes,
// which holds at least that many.
func decodeInterModes(br *boolcoder.Decoder, rows int, cols int, segmentation *SegmentationHeader, modeHeader ModeHeader, probs *ModeProbs, signBias [common.MaxRefFrames]bool, modes []MacroblockMode) {
	r := interModeReader{br: br, header: modeHeader, probs: probs, signBias: signBias}
	if segmentation != nil && segmentation.Enabled {
		r.segmentation = segmentation
	}
	// The macroblocks outside the frame count as intra ones without a vector.
	var outside MacroblockMode
	r.top = -mbEdgeStep
	r.bottom = rows * mbEdgeStep
	for row := range rows {
		cur := modes[row*cols:][:cols]
		var aboveRow []MacroblockMode
		if row > 0 {
			aboveRow = modes[(row-1)*cols:][:cols]
		}
		r.left = -mbEdgeStep
		r.right = cols * mbEdgeStep
		left, aboveLeft := &outside, &outside
		for col := range cur {
			above := &outside
			if col < len(aboveRow) {
				above = &aboveRow[col]
			}
			r.read(above, left, aboveLeft, &cur[col])
			left, aboveLeft = &cur[col], above
			r.left -= mbEdgeStep
			r.right -= mbEdgeStep
		}
		r.top -= mbEdgeStep
		r.bottom -= mbEdgeStep
	}
}

// stillInter is 1 for an inter macroblock whose vector is zero, else 0.
func stillInter(m *MacroblockMode) uint8 {
	if m.RefFrame != common.IntraFrame && m.MV == (MotionVector{}) {
		return 1
	}
	return 0
}

// read reads one macroblock into out.
func (r *interModeReader) read(above, left, aboveLeft, out *MacroblockMode) {
	br := r.br
	if r.segmentation == nil {
		out.SegmentID = 0
	} else if r.segmentation.UpdateMap {
		out.SegmentID = readMacroblockSegmentID(br, r.segmentation.TreeProbs)
	}

	still := 2*stillInter(above) + 2*stillInter(left) + stillInter(aboveLeft)
	header := br.ReadVP8InterHeader(r.header.MBNoCoeffSkip, r.header.ProbSkipFalse,
		r.header.ProbIntra, r.header.ProbLast, r.header.ProbGolden, tables.InterModeContexts[still][0])
	out.MBSkipCoeff = header&boolcoder.InterHeaderSkip != 0
	out.Partition = 0
	out.MV = MotionVector{}
	refFrame := common.MVReferenceFrame(header & boolcoder.InterHeaderRefMask)
	if refFrame == common.IntraFrame {
		decodeInterIntraMacroblockMode(br, r.probs, out)
		return
	}
	out.RefFrame = refFrame
	out.UVMode = 0
	out.Is4x4 = false
	if header&boolcoder.InterHeaderMode == 0 {
		out.Mode = common.ZeroMV
		return
	}

	nearest, near, counts := r.nearVectors(above, left, aboveLeft, refFrame, still)
	switch br.ReadVP8InterModeTail(tables.InterModeContexts[counts.Nearest][1],
		tables.InterModeContexts[counts.Near][2], tables.InterModeContexts[counts.Split][3]) {
	case 1:
		out.Mode = common.NearestMV
		out.MV = r.clamp(nearest)
	case 2:
		out.Mode = common.NearMV
		out.MV = r.clamp(near)
	case 3:
		out.Mode = common.NewMV
		out.MV = addMotionVectors(r.best(nearest, counts), DecodeMotionVector(br, &r.probs.MV))
	default:
		out.Mode = common.SplitMV
		decodeSplitMotionVectors(br, r.probs, left, above, r.best(nearest, counts), out)
	}
}

// nearVectors gives the two candidate vectors of a macroblock that refers to
// refFrame, and the counts that choose its mode's probabilities. still is what
// the neighbours without motion weigh.
func (r *interModeReader) nearVectors(above, left, aboveLeft *MacroblockMode, refFrame common.MVReferenceFrame, still uint8) (nearest, near MotionVector, counts InterModeCounts) {
	// vectors[0] stays zero, so that the first vector found, which is not
	// zero, differs from it.
	var vectors [4]MotionVector
	var weights [4]uint8
	n := 0
	if above.RefFrame != common.IntraFrame && above.MV != (MotionVector{}) {
		n = 1
		vectors[1] = r.bias(above, refFrame)
		weights[1] = 2
	}
	if left.RefFrame != common.IntraFrame && left.MV != (MotionVector{}) {
		mv := r.bias(left, refFrame)
		if mv != vectors[n] {
			n++
			vectors[n&3] = mv
		}
		weights[n&3] += 2
	}
	if aboveLeft.RefFrame != common.IntraFrame && aboveLeft.MV != (MotionVector{}) {
		mv := r.bias(aboveLeft, refFrame)
		if mv != vectors[n&3] {
			n++
			vectors[n&3] = mv
		}
		weights[n&3]++
	}
	// Three vectors, the third the same as the first.
	if n == 3 && vectors[3] == vectors[1] {
		weights[1]++
	}

	counts = InterModeCounts{Intra: still, Nearest: weights[1], Near: weights[2],
		Split: 2*splitModeCount(above) + 2*splitModeCount(left) + splitModeCount(aboveLeft)}
	nearest, near = vectors[1], vectors[2]
	if counts.Near > counts.Nearest {
		counts.Nearest, counts.Near = counts.Near, counts.Nearest
		nearest, near = near, nearest
	}
	return nearest, near, counts
}

// best is the vector that a NEWMV or SPLITMV macroblock's own ones are coded
// against.
func (r *interModeReader) best(nearest MotionVector, counts InterModeCounts) MotionVector {
	if counts.Nearest < counts.Intra {
		nearest = MotionVector{}
	}
	return r.clamp(nearest)
}

// bias is m's vector, turned round when m's reference frame and refFrame lie on
// opposite sides of the frame in time.
func (r *interModeReader) bias(m *MacroblockMode, refFrame common.MVReferenceFrame) MotionVector {
	return biasMotionVector(m.MV, m.RefFrame, refFrame, r.signBias)
}

func (r *interModeReader) clamp(mv MotionVector) MotionVector {
	return MotionVector{
		Row: int16(min(max(int(mv.Row), r.top), r.bottom)),
		Col: int16(min(max(int(mv.Col), r.left), r.right)),
	}
}
