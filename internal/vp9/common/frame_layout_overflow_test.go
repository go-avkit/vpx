// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package common

import (
	"math"
	"testing"
)

// TestFrameLayoutPlaneLengthDoesNotWrap pins YFullLen and UVFullLen to at least the stride times
// the frame height of the plane. On a 32-bit build the product of a header-sized frame wraps
// without the saturation, and the layout asks for a buffer far smaller than the frame.
func TestFrameLayoutPlaneLengthDoesNotWrap(t *testing.T) {
	dims := []int{1, 100, 16384, 40000, 46000, 50000, 65535}
	shifts := [][2]uint8{{1, 1}, {0, 0}, {1, 0}, {0, 1}}
	for _, w := range dims {
		for _, h := range dims {
			for _, ss := range shifts {
				for _, align := range []int{0, 64} {
					l := NewDecoderFrameLayoutSubsampled(w, h, align, ss[0], ss[1])
					checkPlane(t, "Y", w, h, l.YStride, h, l.YFullLen)
					checkPlane(t, "UV", w, h, l.UVStride, h>>ss[1], l.UVFullLen)
				}
			}
		}
	}
}

// checkPlane fails the test if a full length is below the stride times the plane's rows, held in
// 64 bits, or is not positive.
func checkPlane(t *testing.T, name string, w, h, stride, rows, full int) {
	t.Helper()
	if stride <= 0 || full <= 0 {
		t.Fatalf("%s %dx%d: stride %d, full length %d", name, w, h, stride, full)
	}
	need := int64(stride) * int64(rows)
	if need > int64(math.MaxInt) {
		need = int64(math.MaxInt)
	}
	if int64(full) < need {
		t.Fatalf("%s %dx%d: full length %d is below stride %d * %d rows = %d (wrapped)",
			name, w, h, full, stride, rows, need)
	}
}
