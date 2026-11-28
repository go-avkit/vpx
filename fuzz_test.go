// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package vpx_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-avkit/vpx/vp8"
	"github.com/go-avkit/vpx/vp9"
)

// The fuzz targets feed a decoder any two packets in a row, a first one that may start a stream
// and a second that may continue it. The decoder must return, whatever it returns, and the size
// cap bounds what it allocates.
const fuzzSide = 512

func FuzzVP8Decode(f *testing.F) {
	f.Add([]byte{}, []byte{})
	f.Fuzz(func(t *testing.T, a, b []byte) {
		for _, th := range []int{0, 2} {
			d, err := vp8.New(vp8.Options{MaxWidth: fuzzSide, MaxHeight: fuzzSide, Threads: th})
			if err != nil {
				t.Fatal(err)
			}
			for i, p := range [][]byte{a, b} {
				if d.DecodeWithPTS(p, uint64(i)) == nil {
					d.NextFrame()
					d.LastFrameCorrupted()
				}
			}
			d.Close()
		}
	})
}

func FuzzVP9Decode(f *testing.F) {
	f.Add([]byte{}, []byte{})
	f.Fuzz(func(t *testing.T, a, b []byte) {
		for _, th := range []int{0, 2} {
			d, err := vp9.New(vp9.Options{MaxWidth: fuzzSide, MaxHeight: fuzzSide, Threads: th, RowMT: th > 1})
			if err != nil {
				t.Fatal(err)
			}
			for i, p := range [][]byte{a, b} {
				if d.DecodeWithPTS(p, uint64(i)) == nil {
					d.NextFrame()
					d.LastFrameCorrupted()
				}
			}
			d.Close()
		}
	})
}

// seedVectors are small vectors whose first two packets are the seeds.
var seedVectors = map[string]string{
	"vp80": "vp80-00-comprehensive-001.ivf",
	"vp90": "vp90-2-02-size-08x08.webm",
}

// TestWriteFuzzSeeds writes the seeds of the two decoder fuzz targets from the vectors. It runs only
// when VPX_WRITE_CORPUS names the directory to write them into (the module root).
func TestWriteFuzzSeeds(t *testing.T) {
	root := os.Getenv("VPX_WRITE_CORPUS")
	dir := os.Getenv("LIBVPX_VECTORS_DIR")
	if root == "" || dir == "" {
		t.Skip("VPX_WRITE_CORPUS and LIBVPX_VECTORS_DIR are not both set")
	}
	for prefix, target := range map[string]string{"vp80": "FuzzVP8Decode", "vp90": "FuzzVP9Decode"} {
		in, err := samples(filepath.Join(dir, seedVectors[prefix]))
		if err != nil || len(in) < 2 {
			t.Fatalf("%s: %d packets, %v", seedVectors[prefix], len(in), err)
		}
		out := filepath.Join(root, "testdata", "fuzz", target)
		if err := os.MkdirAll(out, 0o755); err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf("go test fuzz v1\n[]byte(%q)\n[]byte(%q)\n", in[0], in[1])
		if err := os.WriteFile(filepath.Join(out, "first-two-packets"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
