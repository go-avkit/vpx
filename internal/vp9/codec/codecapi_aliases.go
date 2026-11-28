// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/codec/codecapi_aliases.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package codec

import (
	vp8common "github.com/go-avkit/vpx/internal/vp8/common"
	"github.com/go-avkit/vpx/internal/vpx/codecapi"
	vpxerrors "github.com/go-avkit/vpx/internal/vpx/errors"
)

const (
	UpstreamLibvpxVersion        = codecapi.UpstreamLibvpxVersion
	CodecVP8                     = codecapi.CodecVP8
	CodecVP9                     = codecapi.CodecVP9
	maxVP9Dimension              = codecapi.MaxVP9Dimension
	maxARNRFrames                = codecapi.MaxARNRFrames
	defaultDropFramesWaterMark   = codecapi.DefaultDropFramesWaterMark
	libvpxDefaultBufferSizeMs    = codecapi.LibvpxDefaultBufferSizeMs
	libvpxDefaultBufferInitialMs = codecapi.LibvpxDefaultBufferInitialMs
	libvpxDefaultBufferOptimalMs = codecapi.LibvpxDefaultBufferOptimalMs
	maxRateControlOvershootPct   = codecapi.MaxRateControlOvershootPct
	maxRateControlUndershootPct  = codecapi.MaxRateControlUndershootPct

	libvpxTimestampTicksPerSecond = codecapi.LibvpxTimestampTicksPerSecond
	maxInt64Value                 = codecapi.MaxInt64Value
	rowWorkerIdleSpinBudget       = codecapi.RowWorkerIdleSpinBudget
	vp9WorkerIdleSpinBudget       = codecapi.VP9WorkerIdleSpinBudget
	rowWorkerIdleSchedulerBackoff = codecapi.RowWorkerIdleSchedulerBackoff
)

type Codec = codecapi.Codec
type ChromaSubsampling = codecapi.ChromaSubsampling
type Image = codecapi.Image

type ReferenceFrame = codecapi.ReferenceFrame

type PostProcessFlag = codecapi.PostProcessFlag
type VP8Decryptor = codecapi.VP8Decryptor

type EncoderPhaseStats = codecapi.EncoderPhaseStats

type RTPPayloadFragment = codecapi.RTPPayloadFragment

const (
	Subsampling420 = codecapi.Subsampling420
	Subsampling422 = codecapi.Subsampling422
	Subsampling440 = codecapi.Subsampling440
	Subsampling444 = codecapi.Subsampling444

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
)

var (
	ErrFrameRejected = vpxerrors.ErrFrameRejected
	ErrInvalidConfig = vpxerrors.ErrInvalidConfig

	ErrClosed         = vpxerrors.ErrClosed
	ErrInvalidVP9Data = vpxerrors.ErrInvalidVP9Data
)

func runtimeProcYield(cycles uint32) { codecapi.RuntimeProcYield(cycles) }

func publicImageFromVP8(src *vp8common.Image) Image {
	return codecapi.PublicImageFromVP8(src)
}
