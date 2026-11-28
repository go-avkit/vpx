// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/decoder/loopfilter_macro_internal_generic.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build !goexperiment.simd || (!arm64 && !amd64) || purego

// VP8 edge order follows libvpx v1.16.0 vp8/common/loopfilter.c.
package decoder

// The compile-time guard removes the fused call and its slice construction.
const macroInternalLoopFilter = false
