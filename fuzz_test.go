// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package vpx_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-avkit/vpx"
	"github.com/go-avkit/vpx/vp8"
	"github.com/go-avkit/vpx/vp9"
)

// The fuzz targets feed a decoder any two packets in a row, a first one that may start a stream
// and a second that may continue it. The decoder must return, whatever it returns, and the size
// cap bounds what it allocates.
//
// The bound is MaxPixels, the option a caller sets, and not MaxWidth and MaxHeight: those refuse a
// wide header first and the size cap is never reached (vpx#25 review).
const fuzzPixels = 512 * 512

// fuzzCapSeeds are headers one side past the fuzz bound, and ones far past it. Each is refused by
// the size cap and by nothing earlier, which TestFuzzSeedsReachCap asserts.
func fuzzCapSeeds() (vp8 [][]byte, vp9 [][]byte) {
	vp8 = [][]byte{vp8KeyFrameHeader(513, 512), vp8KeyFrameHeader(16383, 16383)}
	vp9 = [][]byte{vp9KeyFrameHeader(0, 513, 512), vp9KeyFrameHeader(0, 65536, 65536), vp9KeyFrameHeader(2, 16384, 16384)}
	return vp8, vp9
}

func FuzzVP8Decode(f *testing.F) {
	f.Add([]byte{}, []byte{})
	s8, _ := fuzzCapSeeds()
	for _, s := range s8 {
		f.Add(s, []byte{})
	}
	f.Fuzz(func(t *testing.T, a, b []byte) {
		for _, th := range []int{0, 2} {
			d, err := vp8.New(vp8.Options{MaxPixels: fuzzPixels, Threads: th})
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
	_, s9 := fuzzCapSeeds()
	for _, s := range s9 {
		f.Add(s, []byte{})
	}
	f.Fuzz(func(t *testing.T, a, b []byte) {
		for _, th := range []int{0, 2} {
			d, err := vp9.New(vp9.Options{MaxPixels: fuzzPixels, Threads: th, RowMT: th > 1})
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

// TestFuzzSeedsReachCap proves the cap seeds get as far as the size check: each is refused with
// ErrFrameTooLarge, under the options the fuzz targets use, and not by an earlier check.
func TestFuzzSeedsReachCap(t *testing.T) {
	s8, s9 := fuzzCapSeeds()
	for i, s := range s8 {
		d, err := vp8.New(vp8.Options{MaxPixels: fuzzPixels})
		if err != nil {
			t.Fatal(err)
		}
		if err := d.DecodeWithPTS(s, 0); !errors.Is(err, vpx.ErrFrameTooLarge) {
			t.Errorf("vp8 seed %d: err = %v, want ErrFrameTooLarge", i, err)
		}
		d.Close()
	}
	for i, s := range s9 {
		d, err := vp9.New(vp9.Options{MaxPixels: fuzzPixels})
		if err != nil {
			t.Fatal(err)
		}
		if err := d.DecodeWithPTS(s, 0); !errors.Is(err, vpx.ErrFrameTooLarge) {
			t.Errorf("vp9 seed %d: err = %v, want ErrFrameTooLarge", i, err)
		}
		d.Close()
	}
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
