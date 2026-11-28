// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/decoder/macroblock.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package decoder

import "github.com/go-avkit/vpx/internal/vp8/common"

// Ported macroblock mode metadata from libvpx v1.16.0 vp8/common/blockd.h.

type MacroblockMode struct {
	Mode     common.MBPredictionMode
	UVMode   common.MBPredictionMode
	RefFrame common.MVReferenceFrame
	MV       MotionVector

	Is4x4       bool
	MBSkipCoeff bool
	SegmentID   uint8
	Partition   uint8

	BModes  [16]common.BPredictionMode
	BlockMV [16]MotionVector
}
