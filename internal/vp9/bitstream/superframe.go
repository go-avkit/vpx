// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/bitstream/superframe.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package bitstream

import (
	vpxerrors "github.com/go-avkit/vpx/internal/vpx/errors"
)

// SuperframeIndex describes the frame slices carried by a VP9 superframe
// index. Count is zero when a packet is not a superframe.
type SuperframeIndex struct {
	Frames [8][]byte
	Count  int
}

// ParseSuperframe parses a trailing VP9 superframe index. It returns Count
// zero when packet is a non-superframe packet.
//
// Ported from libvpx v1.16.0 vp9/decoder/vp9_decoder.c
// vp9_parse_superframe_index.
func ParseSuperframe(packet []byte) (SuperframeIndex, error) {
	var sf SuperframeIndex
	if len(packet) == 0 {
		return sf, vpxerrors.ErrInvalidVP9Data
	}
	marker := packet[len(packet)-1]
	if marker&0xe0 != 0xc0 {
		return sf, nil
	}

	frames := int(marker&0x7) + 1
	sizeBytes := int((marker>>3)&0x3) + 1
	indexSize := 2 + frames*sizeBytes
	if len(packet) < indexSize {
		return sf, vpxerrors.ErrInvalidVP9Data
	}
	indexStart := len(packet) - indexSize
	if packet[indexStart] != marker {
		return sf, vpxerrors.ErrInvalidVP9Data
	}

	offset := 0
	sizeOffset := indexStart + 1
	for i := range frames {
		frameSize := 0
		for j := range sizeBytes {
			frameSize |= int(packet[sizeOffset+i*sizeBytes+j]) << (8 * j)
		}
		if frameSize <= 0 || frameSize > indexStart-offset {
			return sf, vpxerrors.ErrInvalidVP9Data
		}
		sf.Frames[i] = packet[offset : offset+frameSize]
		offset += frameSize
	}
	if offset != indexStart {
		return sf, vpxerrors.ErrInvalidVP9Data
	}
	sf.Count = frames
	return sf, nil
}
