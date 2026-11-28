// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/codec/codecapi_aliases.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

// Shared codec API aliases for libvpx v1.16.0 VP8 codec implementation.
package codec

import (
	vp8common "github.com/go-avkit/vpx/internal/vp8/common"
	vp8dec "github.com/go-avkit/vpx/internal/vp8/decoder"
	"github.com/go-avkit/vpx/internal/vpx/codecapi"
	vpxerrors "github.com/go-avkit/vpx/internal/vpx/errors"
)

const (
	UpstreamLibvpxVersion = codecapi.UpstreamLibvpxVersion
	CodecVP8              = codecapi.CodecVP8
	CodecVP9              = codecapi.CodecVP9
	maxVP8Dimension       = codecapi.MaxVP8Dimension
	maxQuantizer          = codecapi.MaxQuantizer
)

type Image = codecapi.Image
type StreamInfo = codecapi.StreamInfo
type ReferenceFlags = codecapi.ReferenceFlags
type ReferenceFrame = codecapi.ReferenceFrame
type FrameInfo = codecapi.FrameInfo

type PostProcessFlag = codecapi.PostProcessFlag
type VP8Decryptor = codecapi.VP8Decryptor

type RTPPayloadFragment = codecapi.RTPPayloadFragment

const (
	ReferenceFlagLast   = codecapi.ReferenceFlagLast
	ReferenceFlagGolden = codecapi.ReferenceFlagGolden
	ReferenceFlagAltRef = codecapi.ReferenceFlagAltRef
	ReferenceLast       = codecapi.ReferenceLast
	ReferenceGolden     = codecapi.ReferenceGolden
	ReferenceAltRef     = codecapi.ReferenceAltRef

	RateControlVBR = codecapi.RateControlVBR
	RateControlCBR = codecapi.RateControlCBR
	RateControlCQ  = codecapi.RateControlCQ
	RateControlQ   = codecapi.RateControlQ

	RealtimeFrameDropUnchanged = codecapi.RealtimeFrameDropUnchanged
	RealtimeFrameDropDisabled  = codecapi.RealtimeFrameDropDisabled
	RealtimeFrameDropEnabled   = codecapi.RealtimeFrameDropEnabled

	DeadlineBestQuality = codecapi.DeadlineBestQuality
	DeadlineGoodQuality = codecapi.DeadlineGoodQuality
	DeadlineRealtime    = codecapi.DeadlineRealtime

	ScalingNormal    = codecapi.ScalingNormal
	ScalingFourFive  = codecapi.ScalingFourFive
	ScalingThreeFive = codecapi.ScalingThreeFive
	ScalingOneTwo    = codecapi.ScalingOneTwo

	TunePSNR = codecapi.TunePSNR
	TuneSSIM = codecapi.TuneSSIM

	EncodeForceKeyFrame     = codecapi.EncodeForceKeyFrame
	EncodeInvisibleFrame    = codecapi.EncodeInvisibleFrame
	EncodeNoReferenceLast   = codecapi.EncodeNoReferenceLast
	EncodeNoReferenceGolden = codecapi.EncodeNoReferenceGolden
	EncodeNoReferenceAltRef = codecapi.EncodeNoReferenceAltRef
	EncodeNoUpdateLast      = codecapi.EncodeNoUpdateLast
	EncodeNoUpdateGolden    = codecapi.EncodeNoUpdateGolden
	EncodeNoUpdateAltRef    = codecapi.EncodeNoUpdateAltRef
	EncodeNoUpdateEntropy   = codecapi.EncodeNoUpdateEntropy
	EncodeForceGoldenFrame  = codecapi.EncodeForceGoldenFrame
	EncodeForceAltRefFrame  = codecapi.EncodeForceAltRefFrame

	PostProcessDeblock      = codecapi.PostProcessDeblock
	PostProcessDemacroblock = codecapi.PostProcessDemacroblock
	PostProcessAddNoise     = codecapi.PostProcessAddNoise
	PostProcessMFQE         = codecapi.PostProcessMFQE
	allPostProcessFlags     = codecapi.AllPostProcessFlags

	encoderCacheLineSize    = codecapi.EncoderCacheLineSize
	rowWorkerIdleSpinBudget = codecapi.RowWorkerIdleSpinBudget
)

var (
	ErrInvalidData  = vpxerrors.ErrInvalidData
	ErrNeedKeyFrame = vpxerrors.ErrNeedKeyFrame

	ErrFrameRejected = vpxerrors.ErrFrameRejected
	ErrInvalidConfig = vpxerrors.ErrInvalidConfig

	ErrClosed = vpxerrors.ErrClosed
)

func peekVP8FrameHeader(packet []byte) (vp8dec.FrameHeader, StreamInfo, error) {
	return codecapi.PeekVP8FrameHeader(packet)
}

func publicImageFromVP8(src *vp8common.Image) Image {
	return codecapi.PublicImageFromVP8(src)
}
