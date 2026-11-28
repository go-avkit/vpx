// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vpx/errors/errors.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

// Package errors holds shared sentinel errors for internal VPx packages.
package errors

import (
	"errors"
)

var (
	ErrInvalidData  = errors.New("govpx: invalid VP8 data")
	ErrNeedKeyFrame = errors.New("govpx: need VP8 keyframe")

	ErrBufferTooSmall = errors.New("govpx: output buffer too small")
	ErrFrameRejected  = errors.New("govpx: VP8 frame rejected by decoder options")
	ErrInvalidConfig  = errors.New("govpx: invalid config")

	ErrClosed            = errors.New("govpx: codec is closed")
	ErrInvalidVP9Data    = errors.New("govpx: invalid VP9 data")
	ErrVP9NotImplemented = errors.New("govpx: VP9 packet outside implemented profile 0 scope")
)
