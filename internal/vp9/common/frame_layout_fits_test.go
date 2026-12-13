// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package common

import (
	"math"
	"testing"
)

func TestPlaneFullLenSaturates(t *testing.T) {
	if got := planeFullLen(math.MaxInt, 2, 0); got != math.MaxInt {
		t.Fatalf("planeFullLen(MaxInt, 2, 0) = %d, want MaxInt", got)
	}
	if got := planeFullLen(math.MaxInt/2+1, 2, 0); got != math.MaxInt {
		t.Fatalf("planeFullLen just over the limit = %d, want MaxInt", got)
	}
	if got := planeFullLen(math.MaxInt/2, 2, 0); got != math.MaxInt-1 {
		t.Fatalf("planeFullLen just under the limit = %d, want MaxInt-1", got)
	}
	if got := planeFullLen(1, math.MaxInt-5, 5); got != math.MaxInt {
		t.Fatalf("planeFullLen at exactly MaxInt = %d, want MaxInt", got)
	}
	if got := planeFullLen(100, 3, 5); got != 305 {
		t.Fatalf("planeFullLen(100, 3, 5) = %d, want 305", got)
	}
	if got := planeFullLen(0, 3, 5); got != 5 {
		t.Fatalf("planeFullLen(0, 3, 5) = %d, want 5", got)
	}
}

func TestFrameLayoutFits(t *testing.T) {
	old := MaxFrameBytes
	t.Cleanup(func() { MaxFrameBytes = old })
	MaxFrameBytes = 1000
	// The total Y + 2*UV + 31 must be at most 1000 at one byte a sample; at two bytes a sample the
	// samples count twice.
	cases := []struct {
		y, uv, bytes int
		want         bool
	}{
		{y: 600, uv: 184, bytes: 1, want: true},  // 999
		{y: 601, uv: 184, bytes: 1, want: true},  // 1000
		{y: 602, uv: 184, bytes: 1, want: false}, // 1001
		{y: 600, uv: 185, bytes: 1, want: false}, // 1001
		{y: 200, uv: 100, bytes: 2, want: true},  // 2*(200+200)+62 = 862
		{y: 300, uv: 100, bytes: 2, want: false}, // 2*(300+200)+62 = 1062
		{y: 0, uv: 0, bytes: 1, want: true},
		{y: math.MaxInt, uv: 1, bytes: 1, want: false},
		{y: 1, uv: math.MaxInt, bytes: 1, want: false},
	}
	for _, c := range cases {
		l := FrameLayout{YFullLen: c.y, UVFullLen: c.uv}
		if got := l.Fits(c.bytes); got != c.want {
			t.Errorf("Fits(%d) with Y=%d UV=%d = %v, want %v", c.bytes, c.y, c.uv, got, c.want)
		}
	}
}

// TestSaturatedLayoutNeverFits: whatever the dimensions, a layout whose plane length saturated is
// refused, with the default limit.
func TestSaturatedLayoutNeverFits(t *testing.T) {
	l := FrameLayout{YFullLen: math.MaxInt, UVFullLen: 10}
	for _, b := range []int{1, 2} {
		if l.Fits(b) {
			t.Errorf("saturated layout fits at %d bytes a sample", b)
		}
	}
	if !(FrameLayout{YFullLen: 1 << 20, UVFullLen: 1 << 18}).Fits(2) {
		t.Error("a small layout does not fit")
	}
}
