// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/decoder/reconstruct.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package decoder

import (
	"encoding/binary"
	"errors"
	"github.com/go-avkit/vpx/internal/pixel"
	"github.com/go-avkit/vpx/internal/vp8/common"
	"github.com/go-avkit/vpx/internal/vp8/dsp"
	"github.com/go-avkit/vpx/internal/vp8/tables"
)

var (
	ErrReconstructGridBufferTooSmall      = errors.New("govpx: VP8 reconstruction grid buffer too small")
	ErrUnsupportedIntraReconstructionMode = errors.New("govpx: unsupported VP8 intra reconstruction mode")
	ErrUnsupportedInterReconstructionMode = errors.New("govpx: unsupported VP8 inter reconstruction mode")
)

type MacroblockResidual struct {
	DQCoeff [25 * 16]int16
}

type IntraPredictorRefs struct {
	YAbove []byte
	YLeft  []byte
	UAbove []byte
	ULeft  []byte
	VAbove []byte
	VLeft  []byte

	YTopLeft byte
	UTopLeft byte
	VTopLeft byte

	UpAvailable   bool
	LeftAvailable bool
}

type IntraPredictorScratch struct {
	YAbove [20]byte
	YLeft  [16]byte
	UAbove [8]byte
	ULeft  [8]byte
	VAbove [8]byte
	VLeft  [8]byte
}

type IntraReconstructionScratch struct {
	Refs     IntraPredictorScratch
	Residual MacroblockResidual
}

func (r *MacroblockResidual) Block(index int) *[16]int16 {
	return (*[16]int16)(r.DQCoeff[index*16 : index*16+16])
}

func BuildIntraPredictorRefs(img *common.Image, mbRow int, mbCol int, scratch *IntraPredictorScratch) IntraPredictorRefs {
	yRow := mbRow * 16
	yCol := mbCol * 16
	uvRow := mbRow * 8
	uvCol := mbCol * 8
	upAvailable := mbRow > 0
	leftAvailable := mbCol > 0
	codedWidth := codedImageWidth(img)
	codedHeight := codedImageHeight(img)

	buildAbove(scratch.YAbove[:], img.Y, img.YFull, img.YOrigin, img.YStride, codedWidth, yRow, yCol, img.YBorder, upAvailable)
	buildLeft(scratch.YLeft[:], img.Y, img.YFull, img.YOrigin, img.YStride, codedHeight, yRow, yCol, img.YBorder, leftAvailable)
	uvWidth := (codedWidth + 1) >> 1
	uvHeight := (codedHeight + 1) >> 1
	buildAbove(scratch.UAbove[:], img.U, img.UFull, img.UOrigin, img.UStride, uvWidth, uvRow, uvCol, img.UVBorder, upAvailable)
	buildLeft(scratch.ULeft[:], img.U, img.UFull, img.UOrigin, img.UStride, uvHeight, uvRow, uvCol, img.UVBorder, leftAvailable)
	buildAbove(scratch.VAbove[:], img.V, img.VFull, img.VOrigin, img.VStride, uvWidth, uvRow, uvCol, img.UVBorder, upAvailable)
	buildLeft(scratch.VLeft[:], img.V, img.VFull, img.VOrigin, img.VStride, uvHeight, uvRow, uvCol, img.UVBorder, leftAvailable)

	return IntraPredictorRefs{
		YAbove:        scratch.YAbove[:],
		YLeft:         scratch.YLeft[:],
		UAbove:        scratch.UAbove[:],
		ULeft:         scratch.ULeft[:],
		VAbove:        scratch.VAbove[:],
		VLeft:         scratch.VLeft[:],
		YTopLeft:      topLeftSample(img.Y, img.YFull, img.YOrigin, img.YStride, yRow, yCol, img.YBorder, upAvailable, leftAvailable),
		UTopLeft:      topLeftSample(img.U, img.UFull, img.UOrigin, img.UStride, uvRow, uvCol, img.UVBorder, upAvailable, leftAvailable),
		VTopLeft:      topLeftSample(img.V, img.VFull, img.VOrigin, img.VStride, uvRow, uvCol, img.UVBorder, upAvailable, leftAvailable),
		UpAvailable:   upAvailable,
		LeftAvailable: leftAvailable,
	}
}

func transformMacroblockTokensLuma(tokens *MacroblockTokens, dequant *common.MacroblockDequant, is4x4 bool, out *MacroblockResidual) {
	hasY2 := !is4x4 && tokens.EOB[24] > 0
	if hasY2 {
		clearYResidualBlocks(out)
		var y2 [16]int16
		if tokens.EOB[24] > 1 {
			dsp.DequantizeBlockDisjoint(&tokens.QCoeff[24], &dequant.Y2, &y2)
			dsp.InverseWalsh4x4(&y2, out.DQCoeff[:])
		} else {
			y2[0] = tokens.QCoeff[24][0] * dequant.Y2[0]
			dsp.DCOnlyInverseWalsh4x4(y2[0], out.DQCoeff[:])
		}
	}

	yDequant := &dequant.Y1
	if !is4x4 {
		yDequant = &dequant.Y1DC
	}
	for i := range 16 {
		eob := tokens.EOB[i]
		if eob == 0 {
			continue
		}
		block := out.Block(i)
		if !hasY2 {
			if eob == 1 {
				block[0] = 0
			} else {
				clearResidualBlock(block)
			}
		}
		dequantizeInto(&tokens.QCoeff[i], yDequant, eob, block)
	}
}

// dequantIDCTAddMacroblock is the fused dequant+IDCT+add path used by the
// decoder reconstruction hot paths. It mirrors libvpx v1.16.0
// vp8/decoder/decodeframe.c decode_macroblock composed with
// vp8/common/arm/neon/idct_blk_neon.c vp8_dequant_idct_add_y_block_neon and
// vp8_dequant_idct_add_uv_block_neon: for non-4x4 macroblocks the inverse
// Walsh transform seeds the per-block DC coefficients directly into
// qcoeff[i*16] (dequant.Y1DC[0] == 1 preserves them through the fused
// multiply), and the residual is then dequantized and transformed in
// horizontally adjacent block pairs straight from the token coefficients —
// no intermediate residual buffer.
func dequantIDCTAddMacroblock(tokens *MacroblockTokens, dequant *common.MacroblockDequant, is4x4 bool, y []byte, yStride int, u []byte, uStride int, v []byte, vStride int) {
	dequantIDCTAddMacroblockRaw(&tokens.QCoeff, &tokens.EOB, 0, dequant, is4x4, y, yStride, u, uStride, v, vStride)
}

// dequantIDCTAddMacroblockRaw is the buffer-level core of
// dequantIDCTAddMacroblock: it consumes a raw qcoeff/eob pair (both the
// decoder MacroblockTokens and the encoder MacroblockCoefficients layouts)
// plus an explicit luma EOB floor. The decoder token reader already applies
// the +skipDC promotion when it records luma EOBs for second-order
// macroblocks, so decoder callers pass floor 0; encoder callers reading the
// quantizer output directly pass floor 1 for non-4x4 macroblocks, which is
// the same promotion ConvertMacroblockCoefficients applied when it staged
// tokens (max(eob, 1) on the 16 luma blocks).
func dequantIDCTAddMacroblockRaw(qcoeff *[25][16]int16, eob *[25]uint8, lumaEOBFloor uint8, dequant *common.MacroblockDequant, is4x4 bool, y []byte, yStride int, u []byte, uStride int, v []byte, vStride int) {
	if !is4x4 && eob[24] > 0 {
		e0 := binary.LittleEndian.Uint64(eob[0:8])
		e1 := binary.LittleEndian.Uint64(eob[8:16])
		if (e0|e1)&0xFEFEFEFEFEFEFEFE == 0 {
			if eob[24] == 1 {
				dc := (qcoeff[24][0]*dequant.Y2[0] + 3) >> 3
				delta := (int(int32(dc)*int32(dequant.Y1DC[0])) + 4) >> 3
				if delta != 0 {
					pixel.AddConstant16x16InPlace(y, yStride, delta)
				}
				dequantIDCTAddChromaBlocks(qcoeff, eob, &dequant.UV, u, uStride, v, vStride)
				return
			}
			if dequant.Y1DC[0] == 1 {
				if !pixel.DequantWalshAddLumaDC16x16InPlace(y, yStride, &qcoeff[24], &dequant.Y2) {
					var y2, dcs [16]int16
					dsp.DequantizeBlockDisjoint(&qcoeff[24], &dequant.Y2, &y2)
					dsp.InverseWalsh4x4To16(&y2, &dcs)
					pixel.AddLumaDC16x16InPlace(y, yStride, &dcs)
				}
				dequantIDCTAddChromaBlocks(qcoeff, eob, &dequant.UV, u, uStride, v, vStride)
				return
			}
		}
	}
	yDequant := &dequant.Y1
	seeded := false
	if !is4x4 {
		yDequant = &dequant.Y1DC
		if eob[24] > 0 {
			seedLumaDCFromY2(qcoeff, eob, dequant)
			seeded = true
		}
	}
	dequantIDCTAddLumaBlocks(qcoeff, eob, lumaEOBFloor, yDequant, seeded, y, yStride)
	if seeded {
		unseedLumaDC(qcoeff)
	}
	dequantIDCTAddChromaBlocks(qcoeff, eob, &dequant.UV, u, uStride, v, vStride)
}

// seedLumaDCFromY2 mirrors libvpx decode_macroblock's second-order handling:
// vp8_short_inv_walsh4x4 (or the DC-only variant) writes the 16 per-block DC
// values into the luma coefficient blocks at stride 16 (dequant.Y1DC[0] == 1
// carries them through the fused multiply unchanged, exactly as libvpx).
func seedLumaDCFromY2(qcoeff *[25][16]int16, eob *[25]uint8, dequant *common.MacroblockDequant) {
	if eob[24] > 1 {
		var y2 [16]int16
		dsp.DequantizeBlockDisjoint(&qcoeff[24], &dequant.Y2, &y2)
		dsp.InverseWalsh4x4ToLumaDC(&y2, qcoeff)
	} else {
		dc := (qcoeff[24][0]*dequant.Y2[0] + 3) >> 3
		for i := range 16 {
			qcoeff[i][0] = dc
		}
	}
}

// unseedLumaDC restores the luma DC coefficient slots to their token-decode
// state after the fused reconstruction consumed the seeded Walsh DCs. Under
// the second-order transform the token pass never writes position 0
// (skip_dc), so the original value is always zero; zeroing keeps the tokens
// pristine for callers that reconstruct the same coefficients more than once
// (encoder analysis) and keeps the dirty-mask clearing contract unchanged.
func unseedLumaDC(qcoeff *[25][16]int16) {
	for i := range 16 {
		qcoeff[i][0] = 0
	}
}

// dequantIDCTAddLumaBlocks mirrors vp8_dequant_idct_add_y_block_neon: the 16
// luma blocks dispatch in horizontally adjacent pairs. A pair with any
// EOB > 1 runs the full fused kernel (int16 wrapping dequant of both
// blocks); otherwise the DC-only pair path applies ((q*dq)+4)>>3 computed in
// int precision, matching idct_dequant_0_2x_neon.
func dequantIDCTAddLumaBlocks(qcoeff *[25][16]int16, eob *[25]uint8, eobFloor uint8, yDequant *[16]int16, seeded bool, y []byte, yStride int) {
	for row := range 4 {
		rowBlock := row * 4
		rowOff := row * 4 * yStride
		for col := 0; col < 4; col += 2 {
			b := rowBlock + col
			eob0 := max(eob[b], eobFloor)
			eob1 := max(eob[b+1], eobFloor)
			if eob0 == 0 && eob1 == 0 {
				continue
			}
			off := rowOff + col*4
			if eob0 > 1 && eob1 > 1 {
				dsp.DequantIDCTAddFull2xBlocks(&qcoeff[b], &qcoeff[b+1], yDequant, y[off:], yStride)
				continue
			}
			if eob0 > 1 {
				dsp.DequantIDCTAddFull1x(&qcoeff[b], yDequant, y[off:], yStride)
				if eob1 != 0 || seeded {
					dc1 := int32(qcoeff[b+1][0]) * int32(yDequant[0])
					dsp.DCOnlyIDCT4x4AddInt32(dc1, y[off+4:], yStride, y[off+4:], yStride)
				}
				continue
			}
			if eob1 > 1 {
				if eob0 != 0 || seeded {
					dc0 := int32(qcoeff[b][0]) * int32(yDequant[0])
					dsp.DCOnlyIDCT4x4AddInt32(dc0, y[off:], yStride, y[off:], yStride)
				}
				dsp.DequantIDCTAddFull1x(&qcoeff[b+1], yDequant, y[off+4:], yStride)
				continue
			}
			var dc0, dc1 int32
			if eob0 != 0 || seeded {
				dc0 = int32(qcoeff[b][0]) * int32(yDequant[0])
			}
			if eob1 != 0 || seeded {
				dc1 = int32(qcoeff[b+1][0]) * int32(yDequant[0])
			}
			if pixel.DCPairNative {
				dsp.DCOnlyIDCT4x4AddPairInPlaceInt32(dc0, dc1, y[off:], yStride)
			} else {
				dsp.DCOnlyIDCT4x4AddPairInt32(dc0, dc1, y[off:], yStride, y[off:], yStride)
			}
		}
	}
}

// dequantIDCTAddChromaBlocks mirrors vp8_dequant_idct_add_uv_block_neon:
// chroma dispatches in the pairs (16,17), (18,19), (20,21), (22,23) with the
// same full-vs-DC pair policy as luma.
func dequantIDCTAddChromaBlocks(qcoeff *[25][16]int16, eob *[25]uint8, uvDequant *[16]int16, u []byte, uStride int, v []byte, vStride int) {
	dequantIDCTAddChromaPair(qcoeff, eob, uvDequant, 16, u, uStride)
	dequantIDCTAddChromaPair(qcoeff, eob, uvDequant, 18, u[4*uStride:], uStride)
	dequantIDCTAddChromaPair(qcoeff, eob, uvDequant, 20, v, vStride)
	dequantIDCTAddChromaPair(qcoeff, eob, uvDequant, 22, v[4*vStride:], vStride)
}

func dequantIDCTAddChromaPair(qcoeff *[25][16]int16, eob *[25]uint8, uvDequant *[16]int16, b int, dst []byte, stride int) {
	eob0 := eob[b]
	eob1 := eob[b+1]
	if eob0 == 0 && eob1 == 0 {
		return
	}
	if eob0 > 1 && eob1 > 1 {
		dsp.DequantIDCTAddFull2xBlocks(&qcoeff[b], &qcoeff[b+1], uvDequant, dst, stride)
		return
	}
	if eob0 > 1 {
		dsp.DequantIDCTAddFull1x(&qcoeff[b], uvDequant, dst, stride)
		if eob1 != 0 {
			dc1 := int32(qcoeff[b+1][0]) * int32(uvDequant[0])
			dsp.DCOnlyIDCT4x4AddInt32(dc1, dst[4:], stride, dst[4:], stride)
		}
		return
	}
	if eob1 > 1 {
		if eob0 != 0 {
			dc0 := int32(qcoeff[b][0]) * int32(uvDequant[0])
			dsp.DCOnlyIDCT4x4AddInt32(dc0, dst, stride, dst, stride)
		}
		dsp.DequantIDCTAddFull1x(&qcoeff[b+1], uvDequant, dst[4:], stride)
		return
	}
	var dc0, dc1 int32
	if eob0 != 0 {
		dc0 = int32(qcoeff[b][0]) * int32(uvDequant[0])
	}
	if eob1 != 0 {
		dc1 = int32(qcoeff[b+1][0]) * int32(uvDequant[0])
	}
	if pixel.DCPairNative {
		dsp.DCOnlyIDCT4x4AddPairInPlaceInt32(dc0, dc1, dst, stride)
	} else {
		dsp.DCOnlyIDCT4x4AddPairInt32(dc0, dc1, dst, stride, dst, stride)
	}
}

func PredictIntraY16x16(mode common.MBPredictionMode, dst []byte, stride int, above []byte, left []byte, topLeft byte, upAvailable bool, leftAvailable bool) bool {
	switch mode {
	case common.DCPred:
		dsp.IntraDCPredict16x16(dst, stride, above, left, upAvailable, leftAvailable)
	case common.VPred:
		dsp.IntraVerticalPredict16x16(dst, stride, above)
	case common.HPred:
		dsp.IntraHorizontalPredict16x16(dst, stride, left)
	case common.TMPred:
		dsp.IntraTMPredict16x16(dst, stride, above, left, topLeft)
	default:
		return false
	}
	return true
}

func PredictIntraUV8x8(mode common.MBPredictionMode, dst []byte, stride int, above []byte, left []byte, topLeft byte, upAvailable bool, leftAvailable bool) bool {
	switch mode {
	case common.DCPred:
		dsp.IntraDCPredict8x8(dst, stride, above, left, upAvailable, leftAvailable)
	case common.VPred:
		dsp.IntraVerticalPredict8x8(dst, stride, above)
	case common.HPred:
		dsp.IntraHorizontalPredict8x8(dst, stride, left)
	case common.TMPred:
		dsp.IntraTMPredict8x8(dst, stride, above, left, topLeft)
	default:
		return false
	}
	return true
}

func PredictIntraY4x4(modes *[16]common.BPredictionMode, dst []byte, stride int, above []byte, left []byte, topLeft byte) bool {
	for block := range 16 {
		if ok := predictIntraY4x4Block((*modes)[block], dst, stride, above, left, topLeft, block); !ok {
			return false
		}
	}
	return true
}

func ReconstructWholeBlockIntraMacroblock(mode *MacroblockMode, tokens *MacroblockTokens, dequant *common.MacroblockDequant, refs IntraPredictorRefs, y []byte, yStride int, u []byte, uStride int, v []byte, vStride int, scratch *MacroblockResidual) bool {
	if mode.Is4x4 || mode.Mode == common.BPred {
		return false
	}
	if !PredictIntraY16x16(mode.Mode, y, yStride, refs.YAbove, refs.YLeft, refs.YTopLeft, refs.UpAvailable, refs.LeftAvailable) {
		return false
	}
	if !PredictIntraUV8x8(mode.UVMode, u, uStride, refs.UAbove, refs.ULeft, refs.UTopLeft, refs.UpAvailable, refs.LeftAvailable) {
		return false
	}
	if !PredictIntraUV8x8(mode.UVMode, v, vStride, refs.VAbove, refs.VLeft, refs.VTopLeft, refs.UpAvailable, refs.LeftAvailable) {
		return false
	}
	if mode.MBSkipCoeff {
		return true
	}
	dequantIDCTAddMacroblock(tokens, dequant, false, y, yStride, u, uStride, v, vStride)
	return true
}

func ReconstructIntraMacroblock(mode *MacroblockMode, tokens *MacroblockTokens, dequant *common.MacroblockDequant, refs IntraPredictorRefs, y []byte, yStride int, u []byte, uStride int, v []byte, vStride int, scratch *MacroblockResidual) bool {
	if mode.Is4x4 || mode.Mode == common.BPred {
		return ReconstructBPredIntraMacroblock(mode, tokens, dequant, refs, y, yStride, u, uStride, v, vStride, scratch)
	}
	return ReconstructWholeBlockIntraMacroblock(mode, tokens, dequant, refs, y, yStride, u, uStride, v, vStride, scratch)
}

func ReconstructKeyFrameIntraGrid(img *common.Image, rows int, cols int, modes []MacroblockMode, tokens []MacroblockTokens, dequants *[common.MaxMBSegments]common.MacroblockDequant, scratch *IntraReconstructionScratch) error {
	if rows < 0 || cols < 0 {
		return ErrReconstructGridBufferTooSmall
	}
	if rows != 0 && cols > int(^uint(0)>>1)/rows {
		return ErrReconstructGridBufferTooSmall
	}
	required := rows * cols
	if img == nil || dequants == nil || scratch == nil || len(modes) < required || len(tokens) < required {
		return ErrReconstructGridBufferTooSmall
	}
	if !imageHasMacroblockGrid(img, rows, cols) {
		return ErrReconstructGridBufferTooSmall
	}

	for row := range rows {
		if err := reconstructKeyFrameIntraGridRow(img, row, cols, modes, tokens, dequants, scratch); err != nil {
			return err
		}
	}
	return nil
}

func reconstructKeyFrameIntraGridRow(img *common.Image, row int, cols int, modes []MacroblockMode, tokens []MacroblockTokens, dequants *[common.MaxMBSegments]common.MacroblockDequant, scratch *IntraReconstructionScratch) error {
	yRow := row * 16 * img.YStride
	uRow := row * 8 * img.UStride
	vRow := row * 8 * img.VStride
	for col := range cols {
		index := row*cols + col
		mode := &modes[index]
		if mode.SegmentID >= common.MaxMBSegments {
			return ErrUnsupportedIntraReconstructionMode
		}
		refs := BuildIntraPredictorRefs(img, row, col, &scratch.Refs)
		yOff := yRow + col*16
		uOff := uRow + col*8
		vOff := vRow + col*8
		if !ReconstructIntraMacroblock(mode, &tokens[index], &(*dequants)[mode.SegmentID], refs, img.Y[yOff:], img.YStride, img.U[uOff:], img.UStride, img.V[vOff:], img.VStride, &scratch.Residual) {
			return ErrUnsupportedIntraReconstructionMode
		}
	}
	extendIntraRightEdgeForRow(img, row)
	return nil
}

func ReconstructInterFrameGridWithConfig(img *common.Image, last *common.Image, golden *common.Image, alt *common.Image, rows int, cols int, modes []MacroblockMode, tokens []MacroblockTokens, dequants *[common.MaxMBSegments]common.MacroblockDequant, scratch *IntraReconstructionScratch, cfg InterPredictionConfig) error {
	if rows < 0 || cols < 0 {
		return ErrReconstructGridBufferTooSmall
	}
	if rows != 0 && cols > int(^uint(0)>>1)/rows {
		return ErrReconstructGridBufferTooSmall
	}
	required := rows * cols
	if img == nil || last == nil || golden == nil || alt == nil || dequants == nil || scratch == nil || len(modes) < required || len(tokens) < required {
		return ErrReconstructGridBufferTooSmall
	}
	if !imageHasMacroblockGrid(img, rows, cols) || !imageHasMacroblockGrid(last, rows, cols) || !imageHasMacroblockGrid(golden, rows, cols) || !imageHasMacroblockGrid(alt, rows, cols) {
		return ErrReconstructGridBufferTooSmall
	}

	// Cache frame-level reference state once per reference image to
	// amortize codedWidth/Height resolution, plane lookups, and
	// origin/border math out of the per-MB inter-predictor builder.
	lastState := newFrameInterRefState(last, cfg)
	goldenState := newFrameInterRefState(golden, cfg)
	altState := newFrameInterRefState(alt, cfg)

	for row := range rows {
		if err := reconstructInterFrameGridRow(img, last, golden, alt, &lastState, &goldenState, &altState, row, cols, modes, tokens, dequants, scratch, cfg); err != nil {
			return err
		}
	}
	return nil
}

func reconstructInterFrameGridRow(img *common.Image, last *common.Image, golden *common.Image, alt *common.Image, lastState *InterFrameRefState, goldenState *InterFrameRefState, altState *InterFrameRefState, row int, cols int, modes []MacroblockMode, tokens []MacroblockTokens, dequants *[common.MaxMBSegments]common.MacroblockDequant, scratch *IntraReconstructionScratch, cfg InterPredictionConfig) error {
	yRow := row * 16 * img.YStride
	uRow := row * 8 * img.UStride
	vRow := row * 8 * img.VStride
	rowBase := row * cols
	rowModes := modes[rowBase : rowBase+cols]
	rowTokens := tokens[rowBase : rowBase+cols]
	for col := 0; col < cols; col++ {
		mode := &rowModes[col]
		if mode.SegmentID >= common.MaxMBSegments {
			return ErrUnsupportedInterReconstructionMode
		}
		yOff := yRow + col*16
		uOff := uRow + col*8
		vOff := vRow + col*8
		if mode.RefFrame == common.IntraFrame {
			refs := BuildIntraPredictorRefs(img, row, col, &scratch.Refs)
			if !ReconstructIntraMacroblock(mode, &rowTokens[col], &(*dequants)[mode.SegmentID], refs, img.Y[yOff:], img.YStride, img.U[uOff:], img.UStride, img.V[vOff:], img.VStride, &scratch.Residual) {
				return ErrUnsupportedInterReconstructionMode
			}
			continue
		}

		var refState *InterFrameRefState
		var ref *common.Image
		switch mode.RefFrame {
		case common.LastFrame:
			refState = lastState
			ref = last
		case common.GoldenFrame:
			refState = goldenState
			ref = golden
		case common.AltRefFrame:
			refState = altState
			ref = alt
		default:
			return ErrUnsupportedInterReconstructionMode
		}
		if ref != img && mode.Mode == common.ZeroMV && mode.MBSkipCoeff && !mode.Is4x4 && mode.MV.IsZero() {
			run := zeroMVSkippedRunLength(rowModes, col, cols, mode.RefFrame)
			if run > 1 {
				if copyZeroMVInterMacroblockRunFast(refState, img.Y[yOff:], img.YStride, img.U[uOff:], img.UStride, img.V[vOff:], img.VStride, row, col, run) {
					col += run - 1
					continue
				}
			}
			if run == 1 && copyZeroMVInterMacroblockFast(refState, img.Y[yOff:], img.YStride, img.U[uOff:], img.UStride, img.V[vOff:], img.VStride, row, col) {
				continue
			}
		}
		if mode.Mode == common.SplitMV {
			if !reconstructSplitMVInterMacroblockFast(refState, mode, &rowTokens[col], &(*dequants)[mode.SegmentID], img.Y[yOff:], img.YStride, img.U[uOff:], img.UStride, img.V[vOff:], img.VStride, &scratch.Residual, row, col, cfg) {
				return ErrUnsupportedInterReconstructionMode
			}
			continue
		}
		if !reconstructWholeMVInterMacroblockFast(refState, mode, &rowTokens[col], &(*dequants)[mode.SegmentID], img.Y[yOff:], img.YStride, img.U[uOff:], img.UStride, img.V[vOff:], img.VStride, &scratch.Residual, row, col) {
			return ErrUnsupportedInterReconstructionMode
		}
	}
	extendIntraRightEdgeForRow(img, row)
	return nil
}

func zeroMVSkippedRunLength(rowModes []MacroblockMode, start int, cols int, ref common.MVReferenceFrame) int {
	if start < 0 || start >= cols {
		return 0
	}
	// The caller already validated rowModes[start]. Start scanning at the next
	// MB so the hot skipped-ZeroMV path does not re-check the current mode.
	run := 1
	for col := start + 1; col < cols; col++ {
		mode := &rowModes[col]
		if mode.SegmentID >= common.MaxMBSegments ||
			mode.RefFrame != ref ||
			mode.Mode != common.ZeroMV ||
			mode.Is4x4 ||
			!mode.MBSkipCoeff ||
			!mode.MV.IsZero() {
			break
		}
		run++
	}
	return run
}

type splitMVChromaVector struct {
	row int
	col int
}

func referencePlane(visible []byte, full []byte, origin int, border int) ([]byte, int, int) {
	if len(full) == 0 {
		return visible, 0, 0
	}
	return full, origin, border
}

func wholeMVPlaneOffset(plane []byte, stride int, codedWidth int, codedHeight int, row int, col int, width int, height int, xOffset int, yOffset int, origin int, border int, cfg InterPredictionConfig) (int, bool) {
	if xOffset|yOffset != 0 {
		if cfg.UseBilinear {
			width++
			height++
		} else {
			row -= 2
			col -= 2
			width += 5
			height += 5
		}
	}
	if !imageHasReferenceBlock(plane, stride, codedWidth, codedHeight, row, col, width, height, origin, border) {
		return 0, false
	}
	return origin + row*stride + col, true
}

func predictSplitMVLuma8x4(plane []byte, planeStride int, codedWidth int, codedHeight int,
	origin int, border int, dst []byte, dstStride int, mbRow int, mbCol int,
	block int, mv MotionVector, cfg InterPredictionConfig,
) bool {
	blockRow := block >> 2
	blockCol := block & 3
	srcRow := mbRow*16 + blockRow*4 + int(mv.Row>>3)
	srcCol := mbCol*16 + blockCol*4 + int(mv.Col>>3)
	xOffset := int(mv.Col) & 7
	yOffset := int(mv.Row) & 7
	offset, ok := wholeMVPlaneOffset(plane, planeStride, codedWidth, codedHeight,
		srcRow, srcCol, 8, 4, xOffset, yOffset, origin, border, cfg)
	if !ok {
		return false
	}
	predictInter8x4(plane[offset:], planeStride, xOffset, yOffset,
		dst[yBlockOffset(block, dstStride):], dstStride, cfg)
	return true
}

func predictSplitMVLuma8x8(plane []byte, planeStride int, codedWidth int, codedHeight int,
	origin int, border int, dst []byte, dstStride int, mbRow int, mbCol int,
	block int, mv MotionVector, cfg InterPredictionConfig,
) bool {
	blockRow := block >> 2
	blockCol := block & 3
	srcRow := mbRow*16 + blockRow*4 + int(mv.Row>>3)
	srcCol := mbCol*16 + blockCol*4 + int(mv.Col>>3)
	xOffset := int(mv.Col) & 7
	yOffset := int(mv.Row) & 7
	offset, ok := wholeMVPlaneOffset(plane, planeStride, codedWidth, codedHeight,
		srcRow, srcCol, 8, 8, xOffset, yOffset, origin, border, cfg)
	if !ok {
		return false
	}
	predictInter8x8(plane[offset:], planeStride, xOffset, yOffset,
		dst[yBlockOffset(block, dstStride):], dstStride, cfg)
	return true
}

func predictSplitMVChroma8x4(plane []byte, planeStride int, codedWidth int, codedHeight int,
	origin int, border int, dst []byte, dstStride int, mbRow int, mbCol int,
	block int, mv splitMVChromaVector, cfg InterPredictionConfig,
) bool {
	blockRow := block >> 1
	blockCol := block & 1
	srcRow := mbRow*8 + blockRow*4 + (mv.row >> 3)
	srcCol := mbCol*8 + blockCol*4 + (mv.col >> 3)
	xOffset := mv.col & 7
	yOffset := mv.row & 7
	offset, ok := wholeMVPlaneOffset(plane, planeStride, codedWidth, codedHeight,
		srcRow, srcCol, 8, 4, xOffset, yOffset, origin, border, cfg)
	if !ok {
		return false
	}
	predictInter8x4(plane[offset:], planeStride, xOffset, yOffset,
		dst[uvBlockOffset(block, dstStride):], dstStride, cfg)
	return true
}

func predictInter8x8(src []byte, srcStride int, xOffset int, yOffset int, dst []byte, dstStride int, cfg InterPredictionConfig) {
	if xOffset|yOffset == 0 {
		dsp.Copy8x8(src, srcStride, dst, dstStride)
		return
	}
	if cfg.UseBilinear {
		dsp.BilinearPredict8x8(src, srcStride, xOffset, yOffset, dst, dstStride)
		return
	}
	dsp.SixTapPredict8x8(src, srcStride, xOffset, yOffset, dst, dstStride)
}

func predictInter8x4(src []byte, srcStride int, xOffset int, yOffset int, dst []byte, dstStride int, cfg InterPredictionConfig) {
	if xOffset|yOffset == 0 {
		dsp.Copy8x4(src, srcStride, dst, dstStride)
		return
	}
	if cfg.UseBilinear {
		dsp.BilinearPredict8x4(src, srcStride, xOffset, yOffset, dst, dstStride)
		return
	}
	dsp.SixTapPredict8x4(src, srcStride, xOffset, yOffset, dst, dstStride)
}

func predictInter4x4(src []byte, srcStride int, xOffset int, yOffset int, dst []byte, dstStride int, cfg InterPredictionConfig) {
	if xOffset|yOffset == 0 {
		copyInter4x4(src, srcStride, dst, dstStride)
		return
	}
	if cfg.UseBilinear {
		dsp.BilinearPredict4x4(src, srcStride, xOffset, yOffset, dst, dstStride)
		return
	}
	dsp.SixTapPredict4x4(src, srcStride, xOffset, yOffset, dst, dstStride)
}

func copyInter4x4(src []byte, srcStride int, dst []byte, dstStride int) {
	for row := range 4 {
		copy(dst[row*dstStride:row*dstStride+4], src[row*srcStride:row*srcStride+4])
	}
}

func splitChromaMotionVector(mode *MacroblockMode, block int) (int, int) {
	yBlock := (block>>1)*8 + (block&1)*2
	row := splitChromaMotionVectorComponent(
		mode.BlockMV[yBlock].Row,
		mode.BlockMV[yBlock+1].Row,
		mode.BlockMV[yBlock+4].Row,
		mode.BlockMV[yBlock+5].Row,
	)
	col := splitChromaMotionVectorComponent(
		mode.BlockMV[yBlock].Col,
		mode.BlockMV[yBlock+1].Col,
		mode.BlockMV[yBlock+4].Col,
		mode.BlockMV[yBlock+5].Col,
	)
	return row, col
}

func splitChromaMotionVectorComponent(a int16, b int16, c int16, d int16) int {
	sum := int(a) + int(b) + int(c) + int(d)
	// Branchless rounding away from zero by 4 before the /8: sign-mask
	// flips +4 to -4 when sum is negative.
	mask := sum >> intSignShiftDec
	return (sum + 4 + 8*mask) / 8
}

func fullPixelChromaMotionVector(row int, col int, cfg InterPredictionConfig) (int, int) {
	if !cfg.FullPixel {
		return row, col
	}
	return row &^ 7, col &^ 7
}

func macroblockMotionVectorEdges(mbRow int, mbCol int, codedWidth int, codedHeight int) (int, int, int, int) {
	mbRows := codedHeight >> 4
	mbCols := codedWidth >> 4
	top := -(mbRow * 16) << 3
	bottom := (mbRows - 1 - mbRow) * 16 << 3
	left := -(mbCol * 16) << 3
	right := (mbCols - 1 - mbCol) * 16 << 3
	return top, bottom, left, right
}

func clampUMVComponent(v int, lowEdge int, highEdge int) int {
	if v < lowEdge-(19<<3) {
		return lowEdge - (16 << 3)
	}
	if v > highEdge+(18<<3) {
		return highEdge + (16 << 3)
	}
	return v
}

func clampChromaUMVComponent(v int, lowEdge int, highEdge int) int {
	if 2*v < lowEdge-(19<<3) {
		return (lowEdge - (16 << 3)) >> 1
	}
	if 2*v > highEdge+(18<<3) {
		return (highEdge + (16 << 3)) >> 1
	}
	return v
}

func ReconstructBPredIntraMacroblock(mode *MacroblockMode, tokens *MacroblockTokens, dequant *common.MacroblockDequant, refs IntraPredictorRefs, y []byte, yStride int, u []byte, uStride int, v []byte, vStride int, scratch *MacroblockResidual) bool {
	if !mode.Is4x4 || mode.Mode != common.BPred {
		return false
	}
	if !PredictIntraUV8x8(mode.UVMode, u, uStride, refs.UAbove, refs.ULeft, refs.UTopLeft, refs.UpAvailable, refs.LeftAvailable) {
		return false
	}
	if !PredictIntraUV8x8(mode.UVMode, v, vStride, refs.VAbove, refs.VLeft, refs.VTopLeft, refs.UpAvailable, refs.LeftAvailable) {
		return false
	}
	if mode.MBSkipCoeff {
		return PredictIntraY4x4(&mode.BModes, y, yStride, refs.YAbove, refs.YLeft, refs.YTopLeft)
	}

	transformMacroblockTokensLuma(tokens, dequant, true, scratch)
	for block := range 16 {
		if ok := predictIntraY4x4Block(mode.BModes[block], y, yStride, refs.YAbove, refs.YLeft, refs.YTopLeft, block); !ok {
			return false
		}
		if eob := tokens.EOB[block]; eob != 0 {
			if eob == 1 {
				dc := int32(tokens.QCoeff[block][0]) * int32(dequant.Y1[0])
				dsp.DCOnlyIDCT4x4AddInt32(dc, y[yBlockOffset(block, yStride):], yStride, y[yBlockOffset(block, yStride):], yStride)
			} else {
				addTransformBlock(eob, scratch.Block(block), y[yBlockOffset(block, yStride):], yStride)
			}
		}
	}
	dequantIDCTAddChromaBlocks(&tokens.QCoeff, &tokens.EOB, &dequant.UV, u, uStride, v, vStride)
	return true
}

func clearYResidualBlocks(out *MacroblockResidual) {
	clear(out.DQCoeff[:16*16])
}

func clearResidualBlock(block *[16]int16) {
	*block = [16]int16{}
}

func dequantizeInto(qcoeff *[16]int16, dequant *[16]int16, eob uint8, out *[16]int16) {
	if eob == 1 {
		out[0] += qcoeff[0] * dequant[0]
		return
	}
	limit := min(int(eob), 16)
	for i := range limit {
		index := int(tables.DefaultZigZag1D[i])
		out[index] += qcoeff[index] * dequant[index]
	}
}

func extendIntraRightEdgeForRow(img *common.Image, mbRow int) {
	if img == nil {
		return
	}
	codedWidth := codedImageWidth(img)
	codedHeight := codedImageHeight(img)
	extendIntraRightEdgeRows(img.YFull, img.YOrigin, img.YStride, codedWidth, codedHeight, img.YBorder, mbRow*16+14, 2)

	uvWidth := (codedWidth + 1) >> 1
	uvHeight := (codedHeight + 1) >> 1
	extendIntraRightEdgeRows(img.UFull, img.UOrigin, img.UStride, uvWidth, uvHeight, img.UVBorder, mbRow*8+6, 2)
	extendIntraRightEdgeRows(img.VFull, img.VOrigin, img.VStride, uvWidth, uvHeight, img.UVBorder, mbRow*8+6, 2)
}

func extendIntraRightEdgeRows(full []byte, origin int, stride int, width int, height int, border int, startRow int, count int) {
	if len(full) == 0 || origin < 0 || stride <= 0 || width <= 0 || height <= 0 || border < 4 || count <= 0 {
		return
	}
	if stride < width+border {
		return
	}
	for i := range count {
		row := startRow + i
		if uint(row) >= uint(height) {
			continue
		}
		start := origin + row*stride + width
		if start <= 0 || start+4 > len(full) {
			continue
		}
		edge := full[start-1]
		full[start+0] = edge
		full[start+1] = edge
		full[start+2] = edge
		full[start+3] = edge
	}
}

func buildAbove(out []byte, plane []byte, full []byte, origin int, stride int, width int, row int, col int, border int, available bool) {
	if !available {
		for i := range out {
			out[i] = 127
		}
		return
	}
	if hasFullIntraSampleRange(full, origin, stride, width, border, row-1, col, len(out)) {
		copy(out, full[origin+(row-1)*stride+col:])
		return
	}
	src := (row-1)*stride + col
	for i := range out {
		if col+i < width {
			out[i] = plane[src+i]
		} else {
			out[i] = 127
		}
	}
}

func buildLeft(out []byte, plane []byte, full []byte, origin int, stride int, height int, row int, col int, border int, available bool) {
	if !available {
		for i := range out {
			out[i] = 129
		}
		return
	}
	if hasFullIntraVerticalRange(full, origin, stride, height, border, row, col-1, len(out)) {
		src := origin + row*stride + col - 1
		for i := range out {
			out[i] = full[src+i*stride]
		}
		return
	}
	src := row*stride + col - 1
	for i := range out {
		if row+i < height {
			out[i] = plane[src+i*stride]
		} else {
			out[i] = 129
		}
	}
}

func topLeftSample(plane []byte, full []byte, origin int, stride int, row int, col int, border int, upAvailable bool, leftAvailable bool) byte {
	if !upAvailable {
		return 127
	}
	if !leftAvailable {
		return 129
	}
	if hasFullIntraSampleRange(full, origin, stride, col, border, row-1, col-1, 1) {
		return full[origin+(row-1)*stride+col-1]
	}
	return plane[(row-1)*stride+col-1]
}

func hasFullIntraSampleRange(full []byte, origin int, stride int, width int, border int, row int, col int, count int) bool {
	if count < 0 || len(full) == 0 || origin < 0 || stride <= 0 || border <= 0 || row < 0 || col < 0 {
		return false
	}
	if col+count > width+border {
		return false
	}
	start := origin + row*stride + col
	return start >= 0 && start+count <= len(full)
}

func hasFullIntraVerticalRange(full []byte, origin int, stride int, height int, border int, row int, col int, count int) bool {
	if count < 0 || len(full) == 0 || origin < 0 || stride <= 0 || border <= 0 || row < 0 || col < 0 {
		return false
	}
	if row+count > height+border {
		return false
	}
	start := origin + row*stride + col
	return start >= 0 && start+(count-1)*stride < len(full)
}

func imageHasMacroblockGrid(img *common.Image, rows int, cols int) bool {
	if img.YStride <= 0 || img.UStride <= 0 || img.VStride <= 0 {
		return false
	}
	yWidth := cols * 16
	yHeight := rows * 16
	uvWidth := cols * 8
	uvHeight := rows * 8
	if codedImageWidth(img) < yWidth || codedImageHeight(img) < yHeight {
		return false
	}
	return planeHasBlock(img.Y, img.YStride, yWidth, yHeight) &&
		planeHasBlock(img.U, img.UStride, uvWidth, uvHeight) &&
		planeHasBlock(img.V, img.VStride, uvWidth, uvHeight)
}

func planeHasBlock(plane []byte, stride int, width int, height int) bool {
	if width < 0 || height < 0 || stride < width {
		return false
	}
	if height == 0 {
		return true
	}
	need := (height-1)*stride + width
	return need <= len(plane)
}

func imageHasReferenceBlock(plane []byte, stride int, codedWidth int, codedHeight int, row int, col int, width int, height int, origin int, border int) bool {
	if width < 0 || height < 0 || border < 0 || origin < 0 || stride < codedWidth+border*2 {
		return false
	}
	if width > codedWidth+border*2 || height > codedHeight+border*2 {
		return false
	}
	if row < -border || col < -border {
		return false
	}
	if col > codedWidth+border-width || row > codedHeight+border-height {
		return false
	}
	if height == 0 {
		return true
	}
	start := origin + row*stride + col
	if start < 0 {
		return false
	}
	need := start + (height-1)*stride + width
	return need <= len(plane)
}

func codedImageWidth(img *common.Image) int {
	if img.CodedWidth > 0 {
		return img.CodedWidth
	}
	return img.Width
}

func codedImageHeight(img *common.Image) int {
	if img.CodedHeight > 0 {
		return img.CodedHeight
	}
	return img.Height
}

func predictIntraY4x4Block(mode common.BPredictionMode, dst []byte, stride int, above []byte, left []byte, topLeft byte, block int) bool {
	blockRow := block >> 2
	blockCol := block & 3
	y := blockRow * 4
	x := blockCol * 4
	var blockAbove [8]byte
	var blockLeft [4]byte

	if blockRow == 0 {
		copy(blockAbove[:], above[x:x+8])
	} else {
		aboveOff := (y-1)*stride + x
		copy(blockAbove[:4], dst[aboveOff:aboveOff+4])
		if blockCol < 3 {
			copy(blockAbove[4:], dst[aboveOff+4:aboveOff+8])
		} else {
			copy(blockAbove[4:], above[16:20])
		}
	}

	if blockCol == 0 {
		copy(blockLeft[:], left[y:y+4])
	} else {
		for i := range 4 {
			blockLeft[i] = dst[(y+i)*stride+x-1]
		}
	}

	blockTopLeft := topLeft
	switch {
	case blockRow == 0 && blockCol == 0:
	case blockRow == 0:
		blockTopLeft = above[x-1]
	case blockCol == 0:
		blockTopLeft = left[y-1]
	default:
		blockTopLeft = dst[(y-1)*stride+x-1]
	}

	return dsp.Intra4x4Predict(dst[y*stride+x:], stride, mode, blockAbove[:], blockLeft[:], blockTopLeft)
}

func addTransformBlock(eob uint8, coeff *[16]int16, dst []byte, stride int) {
	if eob == 0 {
		return
	}
	if eob == 1 {
		dsp.DCOnlyIDCT4x4Add(coeff[0], dst, stride, dst, stride)
		return
	}
	dsp.IDCT4x4Add(coeff, dst, stride, dst, stride)
}

func yBlockOffset(block int, stride int) int {
	return (block>>2)*4*stride + (block&3)*4
}

func uvBlockOffset(block int, stride int) int {
	return (block>>1)*4*stride + (block&1)*4
}
