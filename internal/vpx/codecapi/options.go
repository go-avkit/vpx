// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vpx/codecapi/options.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package codecapi

import (
	vpxrtp "github.com/go-avkit/vpx/internal/vpx/rtp"
)

// RTPPayloadFragment is one RTP payload body plus the RTP marker-bit value
// the caller should put in the RTP header for that body.
type RTPPayloadFragment = vpxrtp.PayloadFragment

// RateControlMode selects the encoder bitrate-control strategy.
type RateControlMode int

const (
	// RateControlVBR selects variable bitrate mode.
	RateControlVBR RateControlMode = iota
	// RateControlCBR selects constant bitrate mode.
	RateControlCBR
	// RateControlCQ selects constrained-quality mode.
	RateControlCQ
	// RateControlQ selects libvpx VPX_Q constant-quality mode.
	RateControlQ
)

// RealtimeFrameDropMode selects how SetRealtimeTarget changes frame dropping.
type RealtimeFrameDropMode int

const (
	// RealtimeFrameDropUnchanged leaves the current frame-drop setting intact.
	RealtimeFrameDropUnchanged RealtimeFrameDropMode = iota
	// RealtimeFrameDropDisabled disables realtime frame dropping.
	RealtimeFrameDropDisabled
	// RealtimeFrameDropEnabled enables realtime frame dropping.
	RealtimeFrameDropEnabled
)

// Deadline selects the encoder speed/quality operating mode.
type Deadline int

const (
	// DeadlineBestQuality favors quality and exhaustive decisions.
	DeadlineBestQuality Deadline = iota
	// DeadlineGoodQuality favors quality with bounded speed features.
	DeadlineGoodQuality
	// DeadlineRealtime favors low-latency realtime decisions.
	DeadlineRealtime
)

// ScalingMode mirrors libvpx's vpx_scaling_mode_t enum (vpx/vp8cx.h).
type ScalingMode int

const (
	ScalingNormal    ScalingMode = 0
	ScalingFourFive  ScalingMode = 1
	ScalingThreeFive ScalingMode = 2
	ScalingOneTwo    ScalingMode = 3
)

// Tuning selects the encoder's visual quality model.
type Tuning int

const (
	TunePSNR Tuning = iota
	TuneSSIM
)

// EncodeFlags controls per-frame reference and packet behavior.
type EncodeFlags uint32

const (
	EncodeForceKeyFrame EncodeFlags = 1 << iota
	EncodeInvisibleFrame
	EncodeNoReferenceLast
	EncodeNoReferenceGolden
	EncodeNoReferenceAltRef
	EncodeNoUpdateLast
	EncodeNoUpdateGolden
	EncodeNoUpdateAltRef
	EncodeNoUpdateEntropy
	EncodeForceGoldenFrame
	EncodeForceAltRefFrame
)

// PostProcessFlag selects optional libvpx-style decoder postprocessing.
type PostProcessFlag uint32

const (
	PostProcessDeblock PostProcessFlag = 1 << iota
	PostProcessDemacroblock
	PostProcessAddNoise
	PostProcessMFQE

	AllPostProcessFlags = PostProcessDeblock | PostProcessDemacroblock | PostProcessAddNoise | PostProcessMFQE
)

// VP8Decryptor mirrors libvpx v1.16.0 vpx_decrypt_cb (vpx/vpx_decoder.h).
type VP8Decryptor func(state any, src []byte, dst []byte, count int)
