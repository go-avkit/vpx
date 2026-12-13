// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package framecap

import (
	"errors"
	"math"
	"testing"

	vpxerrors "github.com/go-avkit/vpx/internal/vpx/errors"
)

func TestCheck(t *testing.T) {
	for _, c := range []struct {
		w, h, max int
		refused   bool
	}{
		{64, 64, 4096, false},
		{64, 64, 4095, true},
		{65536, 65536, DefaultMaxPixels, true},
		{65536, 65536, 0, false},  // no bound
		{65536, 65536, -1, false}, // no bound
		{1, 1, 1, false},
		// The product overflows a 32-bit int; it must still be refused.
		{math.MaxInt32, math.MaxInt32, DefaultMaxPixels, true},
	} {
		err := Check(c.w, c.h, c.max)
		if (err != nil) != c.refused {
			t.Errorf("Check(%d, %d, %d) = %v, refused want %v", c.w, c.h, c.max, err, c.refused)
		}
		if err != nil && (!errors.Is(err, ErrFrameTooLarge) || !errors.Is(err, vpxerrors.ErrFrameRejected)) {
			t.Errorf("Check(%d, %d, %d) = %v, want ErrFrameTooLarge wrapping ErrFrameRejected", c.w, c.h, c.max, err)
		}
	}
}

func TestResolve(t *testing.T) {
	for _, c := range []struct{ in, want int }{{0, DefaultMaxPixels}, {-1, 0}, {-7, 0}, {1, 1}, {1 << 20, 1 << 20}} {
		if got := Resolve(c.in); got != c.want {
			t.Errorf("Resolve(%d) = %d, want %d", c.in, got, c.want)
		}
	}
}
