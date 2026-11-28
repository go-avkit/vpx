// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/pixel/enabled_arm64.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

//go:build goexperiment.simd && arm64 && !purego

package pixel

// ASIMD is mandatory on the arm64 platforms supported by Go.
const Enabled = true

// Native 649237be timing selects the general vertical internal-filter body
// on x64; ARM retains its measured exact-width store specialization.
const internalVerticalGeneric = false

// M4 measurements select three-edge row/column reuse.
const internalFused = true

const narrowPixelStats16 = true
const transposeLFColumns16 = true
