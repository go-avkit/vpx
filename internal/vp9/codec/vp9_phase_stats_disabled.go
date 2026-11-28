// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/codec/vp9_phase_stats_disabled.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build !govpx_phase_stats

package codec

const vp9PhaseStatsEnabled = false

type vp9DecoderPhaseStatsOptions struct{}

func (d *VP9Decoder) setVP9PhaseStats(*EncoderPhaseStats) {}

func (d *VP9Decoder) vp9PhaseIncInterPredictPlane() {}

func (d *VP9Decoder) vp9PhaseCountInterPredictor(int) {}
