// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

// Package framecap is the default bound on the size of a decoded frame.
//
// A VP8 or VP9 header names the frame size in two 16-bit fields, so a 16-byte packet can ask for
// a frame of 65536x65536 samples, about 6.5 GB at 8 bit 4:2:0 and about 25.8 GB at high bit depth
// 4:4:4. Go's allocator turns that into a fatal out-of-memory, which no caller can recover from.
// The decoders check the size against a bound before they size any buffer.
package framecap

import (
	"fmt"

	vpxerrors "github.com/go-avkit/vpx/internal/vpx/errors"
)

// DefaultMaxPixels is the default bound on width*height of a frame. It is the "Max Luma Picture
// Size" that the WebM project's VP9 level table gives for levels 6, 6.1 and 6.2 (35651584 samples,
// at most 16832 wide or high), so every stream that conforms to a VP9 level decodes under it.
// libvpx's own allocator bound (1<<40 bytes, vpx_mem.c) and dav1d's frame_size_limit (0, no limit)
// are no help as a default: the first is larger than the memory of most hosts and the second is
// off.
const DefaultMaxPixels = 35651584

// ErrFrameTooLarge reports a frame larger than the decoder's MaxPixels. It matches
// vpxerrors.ErrFrameRejected under errors.Is.
var ErrFrameTooLarge = fmt.Errorf("%w: frame has more pixels than MaxPixels", vpxerrors.ErrFrameRejected)

// Check returns ErrFrameTooLarge when width*height is more than maxPixels. A maxPixels of zero
// or less is no bound. The product is taken in int64, so it cannot wrap where int is 32 bits.
func Check(width, height, maxPixels int) error {
	if maxPixels > 0 && int64(width)*int64(height) > int64(maxPixels) {
		return ErrFrameTooLarge
	}
	return nil
}

// Resolve maps the public MaxPixels option to the bound the decoders take: zero is
// DefaultMaxPixels, a negative value is no bound (returned as zero).
func Resolve(opt int) int {
	switch {
	case opt == 0:
		return DefaultMaxPixels
	case opt < 0:
		return 0
	}
	return opt
}
