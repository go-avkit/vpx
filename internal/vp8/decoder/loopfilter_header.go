// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/decoder/loopfilter_header.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package decoder

import (
	"github.com/go-avkit/vpx/internal/vp8/boolcoder"
	"github.com/go-avkit/vpx/internal/vp8/common"
)

// Ported from libvpx v1.16.0 vp8/decoder/decodeframe.c loop-filter header
// parsing.

type LoopFilterType int

const (
	NormalLoopFilter LoopFilterType = iota
	SimpleLoopFilter
)

type LoopFilterHeader struct {
	Type           LoopFilterType
	Level          uint8
	SharpnessLevel uint8

	DeltaEnabled bool
	DeltaUpdate  bool

	RefDeltas  [common.MaxRefLFDeltas]int8
	ModeDeltas [common.MaxModeLFDeltas]int8
}

func parseLoopFilterHeaderWithPrevious(br *boolcoder.Decoder, previous LoopFilterHeader) LoopFilterHeader {
	var h LoopFilterHeader
	h.RefDeltas = previous.RefDeltas
	h.ModeDeltas = previous.ModeDeltas
	h.Type = LoopFilterType(br.ReadBit())
	h.Level = uint8(br.ReadLiteral(6))
	h.SharpnessLevel = uint8(br.ReadLiteral(3))

	h.DeltaEnabled = br.ReadBit() != 0
	if !h.DeltaEnabled {
		return h
	}

	h.DeltaUpdate = br.ReadBit() != 0
	if !h.DeltaUpdate {
		return h
	}

	for i := range h.RefDeltas {
		if br.ReadBit() != 0 {
			h.RefDeltas[i] = readSignedLiteral(br, 6)
		}
	}
	for i := range h.ModeDeltas {
		if br.ReadBit() != 0 {
			h.ModeDeltas[i] = readSignedLiteral(br, 6)
		}
	}
	return h
}
