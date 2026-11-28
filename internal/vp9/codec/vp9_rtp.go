// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/codec/vp9_rtp.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package codec

import (
	vp9rtp "github.com/go-avkit/vpx/internal/vp9/rtp"
)

const (
	// VP9RTPMaxReferenceIndices is the maximum number of reference-index
	// entries in a VP9 RTP payload descriptor or scalability-structure entry.
	VP9RTPMaxReferenceIndices = vp9rtp.MaxReferenceIndices
	// VP9RTPMaxSpatialLayers is the maximum number of spatial layers described
	// by a VP9 RTP scalability structure.
	VP9RTPMaxSpatialLayers = vp9rtp.MaxSpatialLayers
)

// AssembleVP9RTPFrameInto writes the raw VP9 frame carried by payloads into
// dst and returns the frame length. On [ErrBufferTooSmall], the returned
// length is the required capacity.
func AssembleVP9RTPFrameInto(dst []byte, payloads []RTPPayloadFragment) (int, error) {
	return vp9rtp.AssembleFrameInto(dst, payloads)
}

// AssembleVP9RTPFrame returns the raw VP9 frame carried by an ordered set of
// RTP payload bodies.
func AssembleVP9RTPFrame(payloads []RTPPayloadFragment) ([]byte, error) {
	return vp9rtp.AssembleFrame(payloads)
}

// DecodeRTP assembles one ordered set of VP9 RTP payload bodies and decodes
// the resulting raw VP9 frame. The decoded image is returned by NextFrame when
// the frame is visible.
func (d *VP9Decoder) DecodeRTP(payloads []RTPPayloadFragment) error {
	return d.DecodeRTPWithPTS(payloads, 0)
}

// DecodeRTPWithPTS is DecodeRTP with an explicit presentation timestamp.
func (d *VP9Decoder) DecodeRTPWithPTS(payloads []RTPPayloadFragment, pts uint64) error {
	if d.isClosed() {
		return ErrClosed
	}
	frame, err := AssembleVP9RTPFrame(payloads)
	if err != nil {
		return err
	}
	return d.DecodeWithPTS(frame, pts)
}

// DecodeRTPInto assembles one ordered set of VP9 RTP payload bodies into
// frameBuf and decodes the resulting raw VP9 frame. On ErrBufferTooSmall, the
// returned integer is the required frameBuf capacity. The decoded image is
// returned by NextFrame when the frame is visible.
func (d *VP9Decoder) DecodeRTPInto(frameBuf []byte, payloads []RTPPayloadFragment) (int, error) {
	return d.DecodeRTPIntoWithPTS(frameBuf, payloads, 0)
}

// DecodeRTPIntoWithPTS is DecodeRTPInto with an explicit presentation
// timestamp.
func (d *VP9Decoder) DecodeRTPIntoWithPTS(frameBuf []byte, payloads []RTPPayloadFragment, pts uint64) (int, error) {
	if d.isClosed() {
		return 0, ErrClosed
	}
	n, err := AssembleVP9RTPFrameInto(frameBuf, payloads)
	if err != nil {
		return n, err
	}
	return n, d.DecodeWithPTS(frameBuf[:n], pts)
}
