// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/decoder/state.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package decoder

import (
	"errors"

	"github.com/go-avkit/vpx/internal/vp8/boolcoder"
	"github.com/go-avkit/vpx/internal/vp8/common"
	"github.com/go-avkit/vpx/internal/vp8/tables"
)

var ErrTruncatedStateHeader = errors.New("govpx: truncated VP8 state header")

type StateHeader struct {
	ColorSpace int
	ClampType  common.ClampType

	Segmentation   SegmentationHeader
	LoopFilter     LoopFilterHeader
	TokenPartition common.TokenPartition
	Quant          QuantHeader
	Refresh        RefreshHeader
	Probability    CoefficientProbabilityHeader
	Mode           ModeHeader
}

func ParseStateHeaderFromFrameWithReaderAndProbsAndLoopFilter(packet []byte, frame FrameHeader, previousQuant QuantHeader, previousLoopFilter LoopFilterHeader, probs *tables.CoefficientProbs, modeProbs *ModeProbs) (FrameHeader, StateHeader, boolcoder.Decoder, error) {
	return parseStateHeaderFromFrameWithReaderAndProbsAndLoopFilter(packet, frame, previousQuant, previousLoopFilter, probs, modeProbs, false)
}

func ParseStateHeaderFromFrameWithErrorConcealment(packet []byte, frame FrameHeader, previousQuant QuantHeader, previousLoopFilter LoopFilterHeader, probs *tables.CoefficientProbs, modeProbs *ModeProbs) (FrameHeader, StateHeader, boolcoder.Decoder, bool, error) {
	frame, state, br, err := parseStateHeaderFromFrameWithReaderAndProbsAndLoopFilter(packet, frame, previousQuant, previousLoopFilter, probs, modeProbs, true)
	if err != nil {
		return FrameHeader{}, StateHeader{}, boolcoder.Decoder{}, false, err
	}
	corrupted := br.Err() != nil
	if corrupted && !frame.KeyFrame() {
		ApplyCorruptInterFrameRefresh(&state)
	}
	return frame, state, br, corrupted, nil
}

func parseStateHeaderFromFrameWithReaderAndProbsAndLoopFilter(packet []byte, frame FrameHeader, previousQuant QuantHeader, previousLoopFilter LoopFilterHeader, probs *tables.CoefficientProbs, modeProbs *ModeProbs, errorConcealment bool) (FrameHeader, StateHeader, boolcoder.Decoder, error) {
	if len(packet) < frame.HeaderSize {
		return FrameHeader{}, StateHeader{}, boolcoder.Decoder{}, ErrInvalidFrameHeader
	}
	firstPartitionEnd := frame.HeaderSize + frame.FirstPartitionSize
	// libvpx (vp8/decoder/decodeframe.c) only rejects the first-partition
	// length when it overflows or exceeds the remaining packet bytes:
	//
	//   if (!pbi->ec_active && (data + first_partition_length_in_bytes > data_end ||
	//                           data + first_partition_length_in_bytes < data)) {
	//     vpx_internal_error(&pc->error, VPX_CODEC_CORRUPT_FRAME,
	//                        "Truncated packet or corrupt partition 0 length");
	//   }
	//
	// A first_partition_length_in_bytes of zero is legal: the bool
	// decoder is initialized over (data_end - data) regardless, and the
	// remaining state-header bits come from the token partitions below.
	// Treating zero as an error would reject keyframes that libvpx decodes.
	if frame.FirstPartitionSize < 0 || firstPartitionEnd < frame.HeaderSize || firstPartitionEnd > len(packet) {
		if !errorConcealment || frame.FirstPartitionSize < 0 || firstPartitionEnd < frame.HeaderSize {
			return FrameHeader{}, StateHeader{}, boolcoder.Decoder{}, ErrTruncatedStateHeader
		}
		firstPartitionEnd = len(packet)
	}

	// libvpx (vp8/decoder/decodeframe.c vp8_decode_frame) initializes the
	// first-partition bool decoder with the full remaining packet from
	// `data` to `data_end`, not just the declared first_partition_size:
	//
	//   vp8dx_start_decode(bc, data, (unsigned int)(data_end - data), …);
	//
	// Keeping bc bounded by first_partition_size would make govpx reject
	// frames whose first-partition reader silently spills into the token
	// partitions.
	// Match libvpx: hand the bool decoder everything from HeaderSize on.
	// firstPartitionEnd is still computed above for validation, and used
	// downstream by ParsePartitionLayout to slice the token partitions.
	_ = firstPartitionEnd
	var br boolcoder.Decoder
	if err := br.Init(packet[frame.HeaderSize:]); err != nil {
		return FrameHeader{}, StateHeader{}, boolcoder.Decoder{}, err
	}

	var state StateHeader
	loopFilter := previousLoopFilter
	if frame.KeyFrame() {
		if probs != nil {
			*probs = tables.DefaultCoefProbs
		}
		if modeProbs != nil {
			ResetModeProbs(modeProbs)
		}
		loopFilter = LoopFilterHeader{}
		state.ColorSpace = int(br.ReadBit())
		state.ClampType = common.ClampType(br.ReadBit())
	}

	state.Segmentation = parseSegmentationHeader(&br)
	state.LoopFilter = parseLoopFilterHeaderWithPrevious(&br, loopFilter)
	state.TokenPartition = common.TokenPartition(br.ReadLiteral(2))
	state.Quant = parseQuantHeader(&br, previousQuant)
	state.Refresh = parseRefreshHeader(&br, frame)
	state.Probability = parseCoefficientProbabilityHeaderInto(&br, probs)
	state.Mode = parseModeHeaderInto(&br, frame.KeyFrame(), modeProbs)

	if br.Err() != nil && !errorConcealment {
		return FrameHeader{}, StateHeader{}, boolcoder.Decoder{}, ErrTruncatedStateHeader
	}
	return frame, state, br, nil
}
