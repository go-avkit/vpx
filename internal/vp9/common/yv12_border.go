// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/common/yv12_border.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package common

// VP9 YV12 border constants. Verbatim ports of vpx_scale/yv12config.h:
//
//	#define VP8BORDERINPIXELS       32   (line 23)
//	#define VP9INNERBORDERINPIXELS  96   (line 24)
//	#define VP9_INTERP_EXTEND        4   (line 25)
//	#define VP9_ENC_BORDER_IN_PIXELS 160 (line 26)
//	#define VP9_DEC_BORDER_IN_PIXELS 32  (line 27)
//
// The encoder always allocates VP9_ENC_BORDER_IN_PIXELS of padding per
// plane (vp9/encoder/vp9_encoder.c:1297 et al.). The decoder uses
// VP9_DEC_BORDER_IN_PIXELS. The int-pro motion search's worst-case
// reach (bw>>1 = 32 for BLOCK_64X64) fits inside the smaller decoder
// border, but on the encoder side libvpx provisions the full 160
// pixels so all hot paths share one allocation.
const (
	VP8BorderInPixels      = 32
	VP9InnerBorderInPixels = 96
	VP9InterpExtend        = 4
	VP9EncBorderInPixels   = 160
	VP9DecBorderInPixels   = 32
)
