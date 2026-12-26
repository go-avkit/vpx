// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package codec

import "github.com/go-avkit/vpx/internal/vpx/buffers"

// store keeps a copy of the visible samples of src, an image the caller gives, in planes whose
// stride is their visible width. libvpx does the same: vp9_set_reference_dec copies the visible part
// into a frame buffer of its own.
//
// The planes of src may end at their last visible sample, and U and V may have different strides.
// The predictors read a reference row by its stride, so a copy with the layout of src would leave
// them without the end of its last row.
func (f *vp9ReferenceFrame) store(src Image) {
	w, h := src.Width, src.Height
	uvW, uvH := src.Subsampling.ChromaDimensions(w, h)
	img := Image{
		Width:       w,
		Height:      h,
		YStride:     w,
		UStride:     uvW,
		VStride:     uvW,
		Subsampling: src.Subsampling,
		BitDepth:    src.BitDepth,
	}
	if src.BitDepth > 8 {
		if f.highbd == nil {
			f.highbd = &vp9RefHighBDPlanes{}
		}
		hb := f.highbd
		hb.y16 = buffers.EnsureLen(hb.y16, w*h)
		hb.u16 = buffers.EnsureLen(hb.u16, uvW*uvH)
		hb.v16 = buffers.EnsureLen(hb.v16, uvW*uvH)
		copyPlane16(hb.y16, w, src.Y16, src.YStride, w, h)
		copyPlane16(hb.u16, uvW, src.U16, src.UStride, uvW, uvH)
		copyPlane16(hb.v16, uvW, src.V16, src.VStride, uvW, uvH)
		img.Y16, img.U16, img.V16 = hb.y16, hb.u16, hb.v16
	} else {
		f.y = buffers.EnsureCapacity(f.y, w*h)
		f.u = buffers.EnsureCapacity(f.u, uvW*uvH)
		f.v = buffers.EnsureCapacity(f.v, uvW*uvH)
		buffers.CopyPlane(f.y, w, src.Y, src.YStride, w, h)
		buffers.CopyPlane(f.u, uvW, src.U, src.UStride, uvW, uvH)
		buffers.CopyPlane(f.v, uvW, src.V, src.VStride, uvW, uvH)
		img.Y, img.U, img.V = f.y, f.u, f.v
	}
	f.storeInternalWithRenderAndBitDepth(img, nil, w, h, int(src.EffectiveBitDepth()), 0, 0, 0, 0, 0, 0)
}
