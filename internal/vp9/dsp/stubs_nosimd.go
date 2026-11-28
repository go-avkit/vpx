// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/dsp/stubs_nosimd.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build !goexperiment.simd || (!arm64 && !amd64) || purego

package dsp

func intraTM32Fixed(_ []byte, _ int, _, _ []byte, _ byte) bool     { return false }
func intraVFixed(_ []byte, _, _ int, _ []byte) bool                { return false }
func intraHFixed(_ []byte, _, _ int, _ []byte) bool                { return false }
func intraDCFixed(_ []byte, _, _ int, _, _ []byte, _, _ bool) bool { return false }

func inverseTransformGo(_ []int16, _ []byte, _ int, _ int, _ int, _ int) bool { return false }
func inverseWHTGo(_ []int16, _ []byte, _ int, _ bool) bool                    { return false }
