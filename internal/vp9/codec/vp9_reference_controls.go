// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/codec/vp9_reference_controls.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package codec

// SetReferenceFrame replaces a VP9 decoder reference slot with src. ref must
// be [ReferenceLast], [ReferenceGolden], or [ReferenceAltRef]; src must match
// the stream dimensions established by a successfully decoded frame and provide
// valid I420 strides.
func (d *VP9Decoder) SetReferenceFrame(ref ReferenceFrame, src Image) error {
	if d.isClosed() {
		return ErrClosed
	}
	slot, ok := vp9PublicReferenceFrameSlot(ref)
	if !ok || !d.vp9ReferenceFramesInitialized() ||
		!src.ValidForEncode(d.width, d.height) {
		return ErrInvalidConfig
	}
	d.releaseVP9ReferenceFrame(slot)
	d.refFrames[slot].store(src)
	return nil
}

// CopyReferenceFrame copies a VP9 decoder reference slot into dst. ref must be
// [ReferenceLast], [ReferenceGolden], or [ReferenceAltRef]; dst must be
// non-nil, match the active stream dimensions, and provide valid I420 strides.
func (d *VP9Decoder) CopyReferenceFrame(ref ReferenceFrame, dst *Image) error {
	if d.isClosed() {
		return ErrClosed
	}
	if dst == nil {
		return ErrInvalidConfig
	}
	slot, ok := vp9PublicReferenceFrameSlot(ref)
	if !ok || !d.vp9ReferenceFramesInitialized() ||
		!dst.ValidForEncode(d.width, d.height) ||
		!d.refFrames[slot].valid {
		return ErrInvalidConfig
	}
	copyVP9ImageToPublic(dst, d.refFrames[slot].img)
	return nil
}

// CopyCurrentFrame copies the most recently shown VP9 frame into dst without
// consuming the decoder's NextFrame queue. This mirrors libvpx's
// VP9_GET_REFERENCE control, which exposes the current show-frame buffer rather
// than one of the LAST/GOLDEN/ALTREF reference slots.
func (d *VP9Decoder) CopyCurrentFrame(dst *Image) error {
	if d.isClosed() {
		return ErrClosed
	}
	if dst == nil || !d.isActive() || !d.lastInfo.ShowFrame ||
		!dst.ValidForEncode(d.lastFrame.Width, d.lastFrame.Height) {
		return ErrInvalidConfig
	}
	copyVP9ImageToPublic(dst, d.lastFrame)
	return nil
}

func (d *VP9Decoder) vp9ReferenceFramesInitialized() bool {
	return d.isActive() && d.width > 0 && d.height > 0
}

func vp9PublicReferenceFrameSlot(ref ReferenceFrame) (int, bool) {
	switch ref {
	case ReferenceLast:
		return vp9LastRefSlot, true
	case ReferenceGolden:
		return vp9GoldenRefSlot, true
	case ReferenceAltRef:
		return vp9AltRefSlot, true
	default:
		return 0, false
	}
}
