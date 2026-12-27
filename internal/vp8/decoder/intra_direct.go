package decoder

import (
	"encoding/binary"

	"github.com/go-avkit/vpx/internal/vp8/common"
	"github.com/go-avkit/vpx/internal/vp8/dsp"
)

// reconstructIntraAt predicts and reconstructs the intra macroblock at row,
// col of img. It reports false for a mode it does not know.
//
// A macroblock with decoded neighbours above, to the left and above right has
// its whole border in the frame, one row and one column before its own
// samples, and is predicted from there. The others go through
// BuildIntraPredictorRefs, which makes up the samples the frame lacks. Both
// ways write the same samples; the second is the reference of the first.
func reconstructIntraAt(img *common.Image, row, col int, mode *MacroblockMode, tokens *MacroblockTokens, dequant *common.MacroblockDequant, scratch *IntraReconstructionScratch) bool {
	yOff := row*16*img.YStride + col*16
	uOff := row*8*img.UStride + col*8
	vOff := row*8*img.VStride + col*8
	if row > 0 && col > 0 && col*16+20 <= codedImageWidth(img) && row*16+16 <= codedImageHeight(img) {
		return reconstructIntraInside(mode, tokens, dequant,
			img.Y[yOff-img.YStride-1:], img.YStride,
			img.U[uOff-img.UStride-1:], img.UStride,
			img.V[vOff-img.VStride-1:], img.VStride, &scratch.Residual)
	}
	refs := BuildIntraPredictorRefs(img, row, col, &scratch.Refs)
	return ReconstructIntraMacroblock(mode, tokens, dequant, refs, img.Y[yOff:], img.YStride, img.U[uOff:], img.UStride, img.V[vOff:], img.VStride, &scratch.Residual)
}

// reconstructIntraInside is reconstructIntraAt for a macroblock whose border
// is in the frame. y, u and v start at the corner sample: the row above
// follows it, and row r of the macroblock starts at (r+1)*stride+1.
func reconstructIntraInside(mode *MacroblockMode, tokens *MacroblockTokens, dequant *common.MacroblockDequant, y []byte, yStride int, u []byte, uStride int, v []byte, vStride int, scratch *MacroblockResidual) bool {
	if mode.Is4x4 || mode.Mode == common.BPred {
		if !mode.Is4x4 || mode.Mode != common.BPred {
			return false
		}
		if !predictIntra8x8At(mode.UVMode, u, uStride) || !predictIntra8x8At(mode.UVMode, v, vStride) {
			return false
		}
		return reconstructIntra4x4At(mode, tokens, dequant, y, yStride, u, uStride, v, vStride, scratch)
	}
	if !predictIntra16x16At(mode.Mode, y, yStride) || !predictIntra8x8At(mode.UVMode, u, uStride) || !predictIntra8x8At(mode.UVMode, v, vStride) {
		return false
	}
	if !mode.MBSkipCoeff {
		dequantIDCTAddMacroblock(tokens, dequant, false, y[yStride+1:], yStride, u[uStride+1:], uStride, v[vStride+1:], vStride)
	}
	return true
}

func reconstructIntra4x4At(mode *MacroblockMode, tokens *MacroblockTokens, dequant *common.MacroblockDequant, y []byte, yStride int, u []byte, uStride int, v []byte, vStride int, scratch *MacroblockResidual) bool {
	residual := !mode.MBSkipCoeff
	if residual {
		transformMacroblockTokensLuma(tokens, dequant, true, scratch)
	}
	// The blocks of the last column below the first row have no decoded
	// samples above right: all of them use those of the macroblock row above.
	aboveRight := uint64(binary.LittleEndian.Uint32(y[17:])) << 32
	for block := range 16 {
		at := (block>>2)*4*yStride + (block&3)*4
		p := y[at:]
		// Two loads, not one of eight bytes: the samples come from two blocks,
		// just written, and a load across two stores waits for both.
		right := aboveRight
		if block&3 != 3 {
			right = uint64(binary.LittleEndian.Uint32(p[5:])) << 32
		}
		above := uint64(binary.LittleEndian.Uint32(p[1:])) | right
		left := uint32(p[yStride]) | uint32(p[2*yStride])<<8 | uint32(p[3*yStride])<<16 | uint32(p[4*yStride])<<24
		dst := p[yStride+1:]
		if !dsp.Intra4x4Edge(dst, yStride, mode.BModes[block], above, left, p[0]) {
			return false
		}
		if !residual {
			continue
		}
		switch eob := tokens.EOB[block]; eob {
		case 0:
		case 1:
			dc := int32(tokens.QCoeff[block][0]) * int32(dequant.Y1[0])
			dsp.DCOnlyIDCT4x4AddInt32(dc, dst, yStride, dst, yStride)
		default:
			addTransformBlock(eob, scratch.Block(block), dst, yStride)
		}
	}
	if residual {
		dequantIDCTAddChromaBlocks(&tokens.QCoeff, &tokens.EOB, &dequant.UV, u[uStride+1:], uStride, v[vStride+1:], vStride)
	}
	return true
}

const everyByte = 0x0101010101010101

// sumBytes adds the eight bytes of x.
func sumBytes(x uint64) uint64 {
	const lanes = 0x00ff00ff00ff00ff
	return (x&lanes + x>>8&lanes) * 0x0001000100010001 >> 48
}

func fill16x16(dst []byte, stride int, lo, hi uint64) {
	for r := range 16 {
		d := dst[r*stride:][:16]
		binary.LittleEndian.PutUint64(d, lo)
		binary.LittleEndian.PutUint64(d[8:], hi)
	}
}

// predictIntra16x16At predicts the 16x16 block whose corner sample is p[0].
func predictIntra16x16At(mode common.MBPredictionMode, p []byte, stride int) bool {
	above := p[1:17]
	dst := p[stride+1:]
	switch mode {
	case common.DCPred:
		sum := sumBytes(binary.LittleEndian.Uint64(above)) + sumBytes(binary.LittleEndian.Uint64(above[8:]))
		for r := 1; r <= 16; r++ {
			sum += uint64(p[r*stride])
		}
		dc := (sum + 16) >> 5 * everyByte
		fill16x16(dst, stride, dc, dc)
	case common.VPred:
		fill16x16(dst, stride, binary.LittleEndian.Uint64(above), binary.LittleEndian.Uint64(above[8:]))
	case common.HPred:
		for r := 1; r <= 16; r++ {
			d := p[r*stride:][:17]
			x := uint64(d[0]) * everyByte
			binary.LittleEndian.PutUint64(d[1:], x)
			binary.LittleEndian.PutUint64(d[9:], x)
		}
	case common.TMPred:
		var left [16]byte
		for r := range left {
			left[r] = p[(r+1)*stride]
		}
		dsp.IntraTMPredict16x16(dst, stride, above, left[:], p[0])
	default:
		return false
	}
	return true
}

// predictIntra8x8At predicts the 8x8 block whose corner sample is p[0].
func predictIntra8x8At(mode common.MBPredictionMode, p []byte, stride int) bool {
	above := p[1:9]
	dst := p[stride+1:]
	switch mode {
	case common.DCPred, common.VPred:
		x := binary.LittleEndian.Uint64(above)
		if mode == common.DCPred {
			sum := sumBytes(x)
			for r := 1; r <= 8; r++ {
				sum += uint64(p[r*stride])
			}
			x = (sum + 8) >> 4 * everyByte
		}
		for r := range 8 {
			binary.LittleEndian.PutUint64(dst[r*stride:], x)
		}
	case common.HPred:
		for r := 1; r <= 8; r++ {
			d := p[r*stride:][:9]
			binary.LittleEndian.PutUint64(d[1:], uint64(d[0])*everyByte)
		}
	case common.TMPred:
		var left [8]byte
		for r := range left {
			left[r] = p[(r+1)*stride]
		}
		dsp.IntraTMPredict8x8(dst, stride, above, left[:], p[0])
	default:
		return false
	}
	return true
}
