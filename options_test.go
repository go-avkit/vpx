// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package vpx_test

import (
	"testing"

	"github.com/go-avkit/vpx/vp8"
	"github.com/go-avkit/vpx/vp9"
)

// A negative thread count or size cap is refused by New, with no decoder.
func TestNewRefusesBadOptions(t *testing.T) {
	for _, o := range []vp8.Options{{Threads: -1}, {MaxWidth: -1}, {MaxHeight: -1}} {
		if d, err := vp8.New(o); err == nil || d != nil {
			t.Errorf("vp8.New(%+v) = %v, %v; want a refusal", o, d, err)
		}
	}
	if d, err := vp8.New(vp8.Options{Threads: 2, MaxWidth: 64, MaxHeight: 64}); err != nil || d == nil {
		t.Fatalf("vp8.New(valid) = %v, %v", d, err)
	} else {
		d.Close()
	}

	for _, o := range []vp9.Options{{Threads: -1}} {
		if d, err := vp9.New(o); err == nil || d != nil {
			t.Errorf("vp9.New(%+v) = %v, %v; want a refusal", o, d, err)
		}
	}
	if d, err := vp9.New(vp9.Options{Threads: 2, RowMT: true, MaxWidth: 64, MaxHeight: 64}); err != nil || d == nil {
		t.Fatalf("vp9.New(valid) = %v, %v", d, err)
	} else {
		d.Close()
	}
}
