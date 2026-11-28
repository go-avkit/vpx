// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/decoder/references.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package decoder

import (
	"github.com/go-avkit/vpx/internal/vp8/boolcoder"
	"github.com/go-avkit/vpx/internal/vp8/common"
)

// Ported from libvpx v1.16.0 vp8/decoder/decodeframe.c reference refresh
// header parsing.

type RefreshHeader struct {
	RefreshLast   bool
	RefreshGolden bool
	RefreshAltRef bool

	CopyBufferToGolden int
	CopyBufferToAltRef int

	GoldenSignBias bool
	AltRefSignBias bool

	RefreshEntropyProbs bool
}

// ApplyCorruptInterFrameRefresh mirrors libvpx v1.16.0
// vp8/decoder/decodeframe.c error-concealment handling for a corrupt
// inter-frame header: leave only LAST refresh enabled and suppress entropy
// probability refresh.
func ApplyCorruptInterFrameRefresh(state *StateHeader) {
	state.Refresh.RefreshGolden = false
	state.Refresh.RefreshAltRef = false
	state.Refresh.CopyBufferToGolden = 0
	state.Refresh.CopyBufferToAltRef = 0
	state.Refresh.RefreshEntropyProbs = false
	state.Refresh.RefreshLast = true
}

func parseRefreshHeader(br *boolcoder.Decoder, frame FrameHeader) RefreshHeader {
	if frame.FrameType == common.KeyFrame {
		return RefreshHeader{
			RefreshLast:         true,
			RefreshGolden:       true,
			RefreshAltRef:       true,
			RefreshEntropyProbs: br.ReadBit() != 0,
		}
	}

	var h RefreshHeader
	h.RefreshGolden = br.ReadBit() != 0
	h.RefreshAltRef = br.ReadBit() != 0
	if !h.RefreshGolden {
		h.CopyBufferToGolden = int(br.ReadLiteral(2))
	}
	if !h.RefreshAltRef {
		h.CopyBufferToAltRef = int(br.ReadLiteral(2))
	}
	h.GoldenSignBias = br.ReadBit() != 0
	h.AltRefSignBias = br.ReadBit() != 0
	h.RefreshEntropyProbs = br.ReadBit() != 0
	h.RefreshLast = br.ReadBit() != 0
	return h
}
