// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package codec

import "github.com/go-avkit/vpx/internal/vpx/framecap"

// checkFrameCap refuses a frame of more than MaxPixels pixels, before any buffer is sized.
func (d *VP8Decoder) checkFrameCap(width, height int) error {
	return framecap.Check(width, height, d.opts.MaxPixels)
}
