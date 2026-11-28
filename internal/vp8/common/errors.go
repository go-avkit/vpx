// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/common/errors.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package common

import "errors"

// Stable Go errors for VP8 frame validation modeled on libvpx v1.16.0
// vp8/common/alloccommon.c frame-size checks.

var ErrInvalidFrameSize = errors.New("govpx: invalid VP8 frame size")
