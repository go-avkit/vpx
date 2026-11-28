// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vpx/buffers/aligned.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package buffers

import (
	"math/bits"
	"reflect"
)

// NewAligned returns a byte slice whose first element is aligned to align.
// It allocates backing memory and is intended for initialization-time buffers.
func NewAligned(size int, align int) []byte {
	if size <= 0 {
		return nil
	}
	if align <= 1 {
		return make([]byte, size)
	}
	if align&(align-1) != 0 {
		align = nextPowerOfTwo(align)
	}
	buf := make([]byte, size+align-1)
	ptr := reflect.ValueOf(buf).Pointer()
	off := int((uintptr(align) - ptr&uintptr(align-1)) & uintptr(align-1))
	return buf[off : off+size]
}

func nextPowerOfTwo(v int) int {
	if v <= 1 {
		return 1
	}
	// Changed from govpx v0.5.3, whose `v >> 32` does not compile where int is 32 bits.
	return 1 << bits.Len(uint(v-1))
}

// EnsureCapacity returns buf sliced to size, growing it with make when needed.
func EnsureCapacity(buf []byte, size int) []byte {
	if cap(buf) < size {
		return make([]byte, size)
	}
	return buf[:size]
}

// EnsureLen returns buf sliced to size, growing it with make when needed.
// Existing elements are not cleared when storage is reused.
func EnsureLen[S ~[]E, E any](buf S, size int) S {
	if cap(buf) < size {
		return make(S, size)
	}
	return buf[:size]
}

// EnsureLenZeroed returns buf sliced to size and cleared. It grows with make
// when needed; reused storage is zeroed before it is returned.
func EnsureLenZeroed[S ~[]E, E any](buf S, size int) S {
	if cap(buf) < size {
		return make(S, size)
	}
	buf = buf[:size]
	clear(buf)
	return buf
}

// ByteSliceAligned reports whether buf starts on an align-byte boundary.
func ByteSliceAligned(buf []byte, align int) bool {
	if align <= 1 || len(buf) == 0 {
		return true
	}
	if align&(align-1) != 0 {
		align = nextPowerOfTwo(align)
	}
	return reflect.ValueOf(buf).Pointer()%uintptr(align) == 0
}

// AlignmentPadding returns the prefix needed to align buf to align bytes.
func AlignmentPadding(buf []byte, align int) int {
	if align <= 1 || len(buf) == 0 {
		return 0
	}
	ptr := reflect.ValueOf(buf).Pointer()
	rem := ptr % uintptr(align)
	if rem == 0 {
		return 0
	}
	return int(uintptr(align) - rem)
}

// AlignOffsetForSlice returns the smallest offset >= off where &buf[offset]
// is aligned to align bytes.
func AlignOffsetForSlice(buf []byte, off, align int) int {
	if align <= 1 || len(buf) == 0 {
		return off
	}
	ptr := reflect.ValueOf(buf).Pointer() + uintptr(off)
	rem := ptr % uintptr(align)
	if rem == 0 {
		return off
	}
	return off + int(uintptr(align)-rem)
}

// Align rounds v up to an align-byte boundary. Callers pass power-of-two
// alignments, matching the VPx frame-buffer layout contracts.
func Align(v, align int) int {
	if align <= 1 {
		return v
	}
	return (v + align - 1) &^ (align - 1)
}

// RoundUp rounds v up to the next multiple of align.
func RoundUp(v, align int) int {
	if align <= 1 {
		return v
	}
	r := v % align
	if r == 0 {
		return v
	}
	return v + align - r
}

// PlaneLen returns the backing bytes needed for rows of a visible-width plane
// stored in a larger stride. It counts only the visible bytes on the last row.
func PlaneLen(stride, rows, visibleWidth int) int {
	if rows <= 0 {
		return 0
	}
	return stride*(rows-1) + visibleWidth
}

// Chroma420Dimensions returns the 4:2:0 chroma plane dimensions for a luma
// rectangle of width by height pixels.
func Chroma420Dimensions(width, height int) (int, int) {
	uvWidth := width/2 + width%2
	uvHeight := height/2 + height%2
	return uvWidth, uvHeight
}

// Fill writes value to every byte in buf.
func Fill(buf []byte, value byte) {
	if len(buf) < 64 {
		for i := range buf {
			buf[i] = value
		}
		return
	}
	buf[0] = value
	for filled := 1; filled < len(buf); {
		filled += copy(buf[filled:], buf[:filled])
	}
}
