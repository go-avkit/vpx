// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/pixel/stubs_nonarm64.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build !goexperiment.simd || !arm64 || purego

package pixel

const (
	fillFixedRows     = false
	IntraDCFillNative = false
	NativeLFByAxis    = false
	TMNative          = false
)

func Intra4x4DCFill(dst []byte, ds int, above, left []byte) bool { return false }

func IntraDCFill(dst []byte, ds int, above, left []byte, n int, up, lf bool) bool { return false }

func CanLoopFilterMacroHorizontal16(p []byte, pitch int, mblimit, blimit byte) bool                 { return false }
func LoopFilterMacroHorizontal16Unchecked(p []byte, pitch int, mblimit, blimit, limit, thresh byte) {}

func CanLoopFilterMacroVertical16(p []byte, pitch int, mblimit, blimit byte) bool                 { return false }
func LoopFilterMacroVertical16Unchecked(p []byte, pitch int, mblimit, blimit, limit, thresh byte) {}

// TMPredict4Native retains libvpx v1.16.0 vpx_dsp/intrapred.c semantics
// through the existing generic pixel implementation.
func TMPredict4Native(dst []byte, ds int, above, left []byte, top byte, publicChecked bool) {
	if publicChecked {
		_ = above[3]
		_ = left[3]
		_ = dst[3*ds+3]
	}
	TMPredict(dst, ds, above, left, top, 4)
}

func TMPredictBytes(dst []byte, ds int, above, left []byte, top byte, w int) bool { return false }

// TMPredictNative preserves the original generic pixel semantics on other builds.
func TMPredictNative(dst []byte, ds int, above, left []byte, top byte, w int) {
	TMPredict(dst, ds, above, left, top, w)
}
