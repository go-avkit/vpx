// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/decoder/dequant.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package decoder

import "github.com/go-avkit/vpx/internal/vp8/common"

// Ported from libvpx v1.16.0:
// - vp8/decoder/decodeframe.c vp8cx_init_de_quantizer
// - vp8/decoder/decodeframe.c vp8_mb_init_dequantizer

func InitSegmentDequants(quant QuantHeader, segmentation *SegmentationHeader, tables *common.FrameDequantTables, out *[common.MaxMBSegments]common.MacroblockDequant) {
	common.BuildFrameDequantTables(common.QuantDeltas{
		Y1DC: int(quant.Y1DCDelta),
		Y2DC: int(quant.Y2DCDelta),
		Y2AC: int(quant.Y2ACDelta),
		UVDC: int(quant.UVDCDelta),
		UVAC: int(quant.UVACDelta),
	}, tables)

	baseQ := int(quant.BaseQIndex)
	for segment := range common.MaxMBSegments {
		qIndex := baseQ
		if segmentation != nil && segmentation.Enabled {
			altQ := int(segmentation.FeatureData[common.MBLvlAltQ][segment])
			if segmentation.AbsDelta {
				qIndex = altQ
			} else {
				qIndex = baseQ + altQ
			}
		}
		common.InitMacroblockDequant(tables, qIndex, &out[segment])
	}
}
