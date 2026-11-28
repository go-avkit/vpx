// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vpx/codecapi/streaminfo.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package codecapi

import (
	vp8dec "github.com/go-avkit/vpx/internal/vp8/decoder"

	vpxerrors "github.com/go-avkit/vpx/internal/vpx/errors"
)

// StreamInfo describes the VP8 frame-header fields that can be read
// without fully decoding a packet.
type StreamInfo struct {
	Width              int
	Height             int
	Profile            int
	KeyFrame           bool
	ShowFrame          bool
	FirstPartitionSize int
}

// ReferenceFlags is a bit mask of VP8 reference buffers.
type ReferenceFlags uint8

const (
	ReferenceFlagLast ReferenceFlags = 1 << iota
	ReferenceFlagGolden
	ReferenceFlagAltRef
)

// ReferenceFrame selects one VP8 reference buffer.
type ReferenceFrame ReferenceFlags

const (
	ReferenceLast   ReferenceFrame = ReferenceFrame(ReferenceFlagLast)
	ReferenceGolden ReferenceFrame = ReferenceFrame(ReferenceFlagGolden)
	ReferenceAltRef ReferenceFrame = ReferenceFrame(ReferenceFlagAltRef)
)

// FrameInfo describes the most recently decoded VP8 frame.
type FrameInfo struct {
	Width             int
	Height            int
	KeyFrame          bool
	ShowFrame         bool
	Corrupted         bool
	Quantizer         int
	InternalQuantizer int
	RefUpdates        ReferenceFlags
	RefUsed           ReferenceFlags
	PTS               uint64
}

func PeekVP8FrameHeader(packet []byte) (vp8dec.FrameHeader, StreamInfo, error) {
	header, err := vp8dec.ParseFrameHeader(packet)
	if err != nil {
		return vp8dec.FrameHeader{}, StreamInfo{}, vpxerrors.ErrInvalidData
	}
	return header, StreamInfoFromInternal(vp8dec.StreamInfoFromFrameHeader(header)), nil
}

func StreamInfoFromInternal(info vp8dec.StreamInfo) StreamInfo {
	return StreamInfo{
		Width:              info.Width,
		Height:             info.Height,
		Profile:            info.Profile,
		KeyFrame:           info.KeyFrame,
		ShowFrame:          info.ShowFrame,
		FirstPartitionSize: info.FirstPartitionSize,
	}
}
