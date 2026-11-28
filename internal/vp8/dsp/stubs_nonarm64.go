// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/dsp/stubs_nonarm64.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build !goexperiment.simd || !arm64 || purego

// Ported from libvpx v1.16.0.
package dsp

func sse4RowsGo(_ []byte, _ int, _ []byte, _, _ int) (int, bool) { return 0, false }
