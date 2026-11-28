// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/codec/vp8_rtp.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

// VP8 codec implementation aligned with libvpx v1.16.0.
package codec

import (
	vp8rtp "github.com/go-avkit/vpx/internal/vp8/rtp"
)

// AssembleVP8RTPFrameInto writes the raw VP8 frame carried by payloads into
// dst and returns the frame length. On [ErrBufferTooSmall], the returned
// length is the required capacity.
func AssembleVP8RTPFrameInto(dst []byte, payloads []RTPPayloadFragment) (int, error) {
	return vp8rtp.AssembleFrameInto(dst, payloads)
}

// AssembleVP8RTPFrame returns the raw VP8 frame carried by an ordered set of
// RTP payload bodies.
func AssembleVP8RTPFrame(payloads []RTPPayloadFragment) ([]byte, error) {
	return vp8rtp.AssembleFrame(payloads)
}

// DecodeRTP assembles one ordered set of VP8 RTP payload bodies and decodes
// the resulting raw VP8 frame. The decoded image is returned by NextFrame when
// the frame is visible.
func (d *VP8Decoder) DecodeRTP(payloads []RTPPayloadFragment) error {
	return d.DecodeRTPWithPTS(payloads, 0)
}

// DecodeRTPWithPTS is DecodeRTP with an explicit presentation timestamp.
func (d *VP8Decoder) DecodeRTPWithPTS(payloads []RTPPayloadFragment, pts uint64) error {
	if d.isClosed() {
		return ErrClosed
	}
	frame, err := AssembleVP8RTPFrame(payloads)
	if err != nil {
		return err
	}
	return d.DecodeWithPTS(frame, pts)
}

// DecodeRTPInto assembles one ordered set of VP8 RTP payload bodies into
// frameBuf and decodes the resulting raw VP8 frame. On ErrBufferTooSmall, the
// returned integer is the required frameBuf capacity. The decoded image is
// returned by NextFrame when the frame is visible.
func (d *VP8Decoder) DecodeRTPInto(frameBuf []byte, payloads []RTPPayloadFragment) (int, error) {
	return d.DecodeRTPIntoWithPTS(frameBuf, payloads, 0)
}

// DecodeRTPIntoWithPTS is DecodeRTPInto with an explicit presentation
// timestamp.
func (d *VP8Decoder) DecodeRTPIntoWithPTS(frameBuf []byte, payloads []RTPPayloadFragment, pts uint64) (int, error) {
	if d.isClosed() {
		return 0, ErrClosed
	}
	n, err := AssembleVP8RTPFrameInto(frameBuf, payloads)
	if err != nil {
		return n, err
	}
	return n, d.DecodeWithPTS(frameBuf[:n], pts)
}
