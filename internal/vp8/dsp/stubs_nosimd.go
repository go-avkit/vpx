// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/dsp/stubs_nosimd.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build !goexperiment.simd || (!arm64 && !amd64) || purego

package dsp

// libvpx v1.16.0 reconintra4x4.c scalar dispatch.
func intraDirectionalGo(_ int, _ []byte, _ int, _ []byte, _ []byte, _ byte) bool { return false }

// Arithmetic follows libvpx v1.16.0 vp8/common/idctllm.c.
func inverse4Go(_ *[16]int16, _ []byte, _ int, _ []byte, _ int, _ bool, _ []int16) bool { return false }

func inverseWalsh4ToLumaDCGo(_ *[16]int16, _ *[25][16]int16) bool { return false }

func dequantInverse4BlocksGo(_ *[16]int16, _ *[16]int16, _ *[16]int16, _ []byte, _ int) bool {
	return false
}

func dequantInverse4SingleGo(_ *[16]int16, _ *[16]int16, _ []byte, _ int) bool { return false }
