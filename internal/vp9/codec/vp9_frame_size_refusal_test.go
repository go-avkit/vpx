// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package codec

import (
	"errors"
	"testing"

	"github.com/go-avkit/vpx/internal/vp9/common"
)

// A frame whose planes do not fit an int is refused, not allocated at a wrapped length. The limit
// is lowered so that a small frame reaches the refusal on any word size.
func TestVP9FrameBufferSizeRefusal(t *testing.T) {
	old := common.MaxFrameBytes
	t.Cleanup(func() { common.MaxFrameBytes = old })

	ext := func(minSize int) (VP9ExternalFrameBuffer, error) {
		return VP9ExternalFrameBuffer{Data: make([]byte, minSize)}, nil
	}
	cases := []struct {
		name     string
		external bool
		bitDepth uint8
	}{
		{"internal 8 bit", false, 8},
		{"external 8 bit", true, 8},
		{"internal high bit depth", false, 10},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := VP9DecoderOptions{}
			if c.external {
				opts.GetFrameBuffer = ext
				opts.ReleaseFrameBuffer = func(VP9ExternalFrameBuffer) {}
			}
			d, err := NewVP9Decoder(opts)
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()

			common.MaxFrameBytes = old
			if err := d.prepareVP9OutputFrameFormat(64, 64, 1, 1, c.bitDepth); err != nil {
				t.Fatalf("64x64 with the default limit: %v", err)
			}
			common.MaxFrameBytes = 1000
			if err := d.prepareVP9OutputFrameFormat(64, 64, 1, 1, c.bitDepth); !errors.Is(err, ErrFrameRejected) {
				t.Fatalf("64x64 over the limit: err = %v, want ErrFrameRejected", err)
			}
		})
	}
}
