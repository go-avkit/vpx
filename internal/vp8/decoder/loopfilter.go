// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/decoder/loopfilter.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package decoder

import (
	"errors"
	"github.com/go-avkit/vpx/internal/pixel"

	"github.com/go-avkit/vpx/internal/vp8/common"
	"github.com/go-avkit/vpx/internal/vp8/dsp"
)

var ErrLoopFilterBufferTooSmall = errors.New("govpx: VP8 loop filter buffer too small")

// ApplyLoopFilterUnchecked is the decoder hot-path variant. The caller must
// already have validated the image grid and produced trusted macroblock modes.
func ApplyLoopFilterUnchecked(img *common.Image, rows int, cols int, modes []MacroblockMode, frameType common.FrameType, header LoopFilterHeader, segmentation SegmentationHeader, lfi *common.LoopFilterInfo) {
	if header.Level == 0 {
		return
	}

	common.InitLoopFilterInfo(lfi, int(header.SharpnessLevel))
	common.InitLoopFilterFrame(lfi, int(header.Level), loopFilterFrameConfig(header, segmentation))

	if header.Type == SimpleLoopFilter {
		applySimpleLoopFilterGridUnchecked(img, rows, cols, modes, lfi)
		return
	}
	applyNormalLoopFilterGridUnchecked(img, rows, cols, modes, frameType, lfi)
}

func applyNormalLoopFilterGridUnchecked(img *common.Image, rows int, cols int, modes []MacroblockMode, frameType common.FrameType, lfi *common.LoopFilterInfo) {
	for row := range rows {
		applyNormalLoopFilterRowUnchecked(img, row, cols, modes, frameType, lfi)
	}
}

func applySimpleLoopFilterGridUnchecked(img *common.Image, rows int, cols int, modes []MacroblockMode, lfi *common.LoopFilterInfo) {
	for row := range rows {
		applySimpleLoopFilterRowUnchecked(img, row, cols, modes, lfi)
	}
}

func applyNormalLoopFilterRow(img *common.Image, row int, cols int, modes []MacroblockMode, frameType common.FrameType, lfi *common.LoopFilterInfo) error {
	yRow := row * 16 * img.YStride
	uRow := row * 8 * img.UStride
	vRow := row * 8 * img.VStride
	for col := range cols {
		index := row*cols + col
		mode := &modes[index]
		if !validLoopFilterMode(mode) {
			return ErrLoopFilterBufferTooSmall
		}
		level := lfi.Level[mode.SegmentID][mode.RefFrame][lfi.ModeLFLUT[mode.Mode]]
		if level == 0 {
			continue
		}

		yOff := yRow + col*16
		uOff := uRow + col*8
		vOff := vRow + col*8
		applyNormalLoopFilterMB(img, row, col, yOff, uOff, vOff, mode, frameType, level, lfi)
	}
	return nil
}

func applyNormalLoopFilterRowUnchecked(img *common.Image, row int, cols int, modes []MacroblockMode, frameType common.FrameType, lfi *common.LoopFilterInfo) {
	yRow := row * 16 * img.YStride
	uRow := row * 8 * img.UStride
	vRow := row * 8 * img.VStride
	for col := range cols {
		mode := &modes[row*cols+col]
		level := lfi.Level[mode.SegmentID][mode.RefFrame][lfi.ModeLFLUT[mode.Mode]]
		if level == 0 {
			continue
		}

		yOff := yRow + col*16
		uOff := uRow + col*8
		vOff := vRow + col*8
		applyNormalLoopFilterMB(img, row, col, yOff, uOff, vOff, mode, frameType, level, lfi)
	}
}

func applySimpleLoopFilterRow(img *common.Image, row int, cols int, modes []MacroblockMode, lfi *common.LoopFilterInfo) error {
	yRow := row * 16 * img.YStride
	for col := range cols {
		index := row*cols + col
		mode := &modes[index]
		if !validLoopFilterMode(mode) {
			return ErrLoopFilterBufferTooSmall
		}
		level := lfi.Level[mode.SegmentID][mode.RefFrame][lfi.ModeLFLUT[mode.Mode]]
		if level == 0 {
			continue
		}

		yOff := yRow + col*16
		applySimpleLoopFilterMB(img, row, col, yOff, mode, level, lfi)
	}
	return nil
}

func applySimpleLoopFilterRowUnchecked(img *common.Image, row int, cols int, modes []MacroblockMode, lfi *common.LoopFilterInfo) {
	yRow := row * 16 * img.YStride
	for col := range cols {
		mode := &modes[row*cols+col]
		level := lfi.Level[mode.SegmentID][mode.RefFrame][lfi.ModeLFLUT[mode.Mode]]
		if level == 0 {
			continue
		}

		yOff := yRow + col*16
		applySimpleLoopFilterMB(img, row, col, yOff, mode, level, lfi)
	}
}

func loopFilterFrameConfig(header LoopFilterHeader, segmentation SegmentationHeader) common.LoopFilterFrameConfig {
	return LoopFilterFrameConfig(header, segmentation)
}

// LoopFilterFrameConfig translates parsed VP8 loop-filter header state into
// the immutable frame-level tables used by common.InitLoopFilterFrame.
func LoopFilterFrameConfig(header LoopFilterHeader, segmentation SegmentationHeader) common.LoopFilterFrameConfig {
	cfg := common.LoopFilterFrameConfig{
		SegmentationEnabled: segmentation.Enabled,
		SegmentAbsDelta:     segmentation.AbsDelta,
		ModeRefDeltaEnabled: header.DeltaEnabled,
		RefDeltas:           header.RefDeltas,
		ModeDeltas:          header.ModeDeltas,
	}
	for segment := range common.MaxMBSegments {
		cfg.SegmentLF[segment] = segmentation.FeatureData[common.MBLvlAltLF][segment]
	}
	return cfg
}

func validLoopFilterMode(mode *MacroblockMode) bool {
	return int(mode.SegmentID) < common.MaxMBSegments &&
		mode.RefFrame >= 0 &&
		mode.RefFrame < common.MaxRefFrames &&
		mode.Mode >= 0 &&
		mode.Mode < common.MBModeCount
}

func applyNormalLoopFilterMB(img *common.Image, row int, col int, yOff int, uOff int, vOff int, mode *MacroblockMode, frameType common.FrameType, level byte, lfi *common.LoopFilterInfo) {
	skipLF := loopFilterSkipsInnerEdges(mode)
	hev := lfi.HEVThresh[lfi.HEVThreshLUT[frameType][level]]
	mblim := lfi.MBLimit[level]
	blim := lfi.BLimit[level]
	lim := lfi.Limit[level]

	fusedV := false
	if pixel.NativeLFByAxis {
		if macroInternalLoopFilter && col > 0 && !skipLF {
			p := img.Y[yOff-4:]
			fusedV = pixel.CanLoopFilterMacroVertical16(p, img.YStride, mblim, blim)
			if fusedV {
				pixel.LoopFilterMacroVertical16Unchecked(p, img.YStride, mblim, blim, lim, hev)
			}
		}
	} else {
		fusedV = macroInternalLoopFilter && col > 0 && !skipLF && pixel.LoopFilterMacroInternal16(img.Y[yOff-4:], 1, img.YStride, int(mblim), int(blim), int(lim), int(hev))
	}
	if col > 0 {
		if !fusedV {
			dsp.MBLoopFilterVerticalEdge(img.Y[yOff-4:], img.YStride, mblim, lim, hev, 2)
		}
		dsp.MBLoopFilterVerticalEdgeUV(img.U[uOff-4:], img.V[vOff-4:], img.UStride, mblim, lim, hev)
	}
	if !skipLF {
		if !fusedV {
			dsp.LoopFilterVerticalEdgesY(img.Y[yOff:], img.YStride, blim, lim, hev)
		}
		dsp.LoopFilterVerticalEdgeUV(img.U[uOff:], img.V[vOff:], img.UStride, blim, lim, hev)
	}

	fusedH := false
	if pixel.NativeLFByAxis {
		if macroInternalLoopFilter && row > 0 && !skipLF {
			p := img.Y[yOff-4*img.YStride:]
			fusedH = pixel.CanLoopFilterMacroHorizontal16(p, img.YStride, mblim, blim)
			if fusedH {
				pixel.LoopFilterMacroHorizontal16Unchecked(p, img.YStride, mblim, blim, lim, hev)
			}
		}
	} else {
		fusedH = macroInternalLoopFilter && row > 0 && !skipLF && pixel.LoopFilterMacroInternal16(img.Y[yOff-4*img.YStride:], img.YStride, 1, int(mblim), int(blim), int(lim), int(hev))
	}
	if row > 0 {
		if !fusedH {
			dsp.MBLoopFilterHorizontalEdge(img.Y[yOff-4*img.YStride:], img.YStride, mblim, lim, hev, 2)
		}
		dsp.MBLoopFilterHorizontalEdgeUV(img.U[uOff-4*img.UStride:], img.V[vOff-4*img.VStride:], img.UStride, mblim, lim, hev)
	}
	if !skipLF {
		if !fusedH {
			dsp.LoopFilterHorizontalEdgesY(img.Y[yOff:], img.YStride, blim, lim, hev)
		}
		dsp.LoopFilterHorizontalEdgeUV(img.U[uOff:], img.V[vOff:], img.UStride, blim, lim, hev)
	}
}

func applySimpleLoopFilterMB(img *common.Image, row int, col int, yOff int, mode *MacroblockMode, level byte, lfi *common.LoopFilterInfo) {
	skipLF := loopFilterSkipsInnerEdges(mode)
	mblim := lfi.MBLimit[level]
	blim := lfi.BLimit[level]

	if col > 0 && !skipLF && pixel.LoopFilterSimpleVertical4All16(img.Y[yOff-2:], img.YStride, mblim, blim) {
		// All 4 vertical edges filtered in a single 16x16 SIMD transpose.
	} else {
		if col > 0 {
			dsp.LoopFilterSimpleVerticalEdge(img.Y[yOff-2:], img.YStride, mblim)
		}
		if !skipLF {
			if !pixel.LoopFilterSimpleVertical3Inner16(img.Y[yOff+2:], img.YStride, blim) {
				dsp.LoopFilterSimpleVerticalEdge(img.Y[yOff+2:], img.YStride, blim)
				dsp.LoopFilterSimpleVerticalEdge(img.Y[yOff+6:], img.YStride, blim)
				dsp.LoopFilterSimpleVerticalEdge(img.Y[yOff+10:], img.YStride, blim)
			}
		}
	}

	if row > 0 {
		dsp.LoopFilterSimpleHorizontalEdge(img.Y[yOff-2*img.YStride:], img.YStride, mblim)
	}
	if !skipLF {
		if !pixel.LoopFilterSimpleHorizontal3Inner16(img.Y[yOff+2*img.YStride:], img.YStride, blim) {
			dsp.LoopFilterSimpleHorizontalEdge(img.Y[yOff+2*img.YStride:], img.YStride, blim)
			dsp.LoopFilterSimpleHorizontalEdge(img.Y[yOff+6*img.YStride:], img.YStride, blim)
			dsp.LoopFilterSimpleHorizontalEdge(img.Y[yOff+10*img.YStride:], img.YStride, blim)
		}
	}
}

func loopFilterSkipsInnerEdges(mode *MacroblockMode) bool {
	return mode.Mode != common.BPred && mode.Mode != common.SplitMV && mode.MBSkipCoeff
}
