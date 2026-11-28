// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/common/mode_helpers.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package common

// BlockModeFromMacroblockMode maps VP8 macroblock prediction modes to the
// block-prediction mode used by neighboring B_PRED context lookups.
func BlockModeFromMacroblockMode(mode MBPredictionMode) BPredictionMode {
	switch mode {
	case VPred:
		return BVEPred
	case HPred:
		return BHEPred
	case TMPred:
		return BTMPred
	default:
		return BDCPred
	}
}

// IsWholeInterMacroblockMode reports whether mode predicts the whole
// macroblock with one inter vector rather than SPLITMV sub-block vectors.
func IsWholeInterMacroblockMode(mode MBPredictionMode) bool {
	switch mode {
	case ZeroMV, NearestMV, NearMV, NewMV:
		return true
	default:
		return false
	}
}
