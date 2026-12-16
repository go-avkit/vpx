// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package vpx_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-avkit/vpx"
	"github.com/go-avkit/vpx/vp8"
	"github.com/go-avkit/vpx/vp9"
)

// A frame-size bomb is a packet of a few bytes whose header names a huge frame. With no size bound
// the decoder asks for gigabytes, and Go turns that into a fatal out-of-memory that no caller can
// recover from (vpx#26). These tests assert the REFUSAL and its effect: the bytes the decoder
// allocates stay small. The measuring runs in a child process of this test binary, under
// GOMEMLIMIT, under an address-space limit where the platform has one (Linux), and under a watchdog
// that kills it when its memory grows past bombCeiling, so a decoder without the bound fails the
// test instead of taking the host's memory.

const (
	bombChildEnv = "VPX_BOMB_CHILD"
	bombCeiling  = 512 << 20 // the watchdog's bound on the child's memory from the system
	bombAllocMax = 4 << 20   // the most a refused bomb may allocate, in bytes
)

// bitWriter writes most-significant bit first, as a VP9 uncompressed header is read.
type bitWriter struct {
	b    []byte
	nbit int
}

func (w *bitWriter) put(v uint32, n int) {
	for i := n - 1; i >= 0; i-- {
		if w.nbit%8 == 0 {
			w.b = append(w.b, 0)
		}
		if v>>uint(i)&1 != 0 {
			w.b[len(w.b)-1] |= 0x80 >> uint(w.nbit%8)
		}
		w.nbit++
	}
}

// vp9KeyFrameHeader is the start of a VP9 key frame of width x height, padded to 16 bytes, in
// profile 0 (8 bit 4:2:0) or profile 2 (10 bit 4:2:0).
func vp9KeyFrameHeader(profile, width, height int) []byte {
	var w bitWriter
	w.put(2, 2)                    // frame_marker
	w.put(uint32(profile&1), 1)    // profile_low_bit
	w.put(uint32(profile>>1&1), 1) // profile_high_bit
	w.put(0, 1)                    // show_existing_frame
	w.put(0, 1)                    // frame_type: key frame
	w.put(1, 1)                    // show_frame
	w.put(0, 1)                    // error_resilient_mode
	w.put(0x498342, 24)            // sync code
	if profile >= 2 {
		w.put(0, 1) // ten_or_twelve_bit: 10 bit
	}
	w.put(2, 3)                 // color_space
	w.put(0, 1)                 // color_range
	w.put(uint32(width-1), 16)  // frame_width_minus_1
	w.put(uint32(height-1), 16) // frame_height_minus_1
	w.put(0, 1)                 // render_and_frame_size_different
	// The rest of the uncompressed header, all zero: refresh_frame_context, frame_parallel,
	// frame_context_idx (4 bits); the loop filter (10); the quantizer (11); segmentation_enabled,
	// one tile-columns bit and the tile-rows bit (3). Then header_size_in_bytes of 1, so that the
	// decoder goes on to size its frame buffers, and one byte of compressed header.
	w.put(0, 28)
	w.put(48, 16)
	for len(w.b) < 15+48 {
		w.b = append(w.b, 0)
	}
	return w.b
}

// vp8KeyFrameHeader is a VP8 key frame tag and start code naming width x height (at most 16383),
// followed by zeros.
func vp8KeyFrameHeader(width, height int) []byte {
	const firstPart = 8
	tag := uint32(1<<4 | firstPart<<5) // key frame, version 0, shown
	b := []byte{byte(tag), byte(tag >> 8), byte(tag >> 16), 0x9d, 0x01, 0x2a,
		byte(width), byte(width >> 8), byte(height), byte(height >> 8)}
	return append(b, make([]byte, 16)...)
}

// bombs are the packets the child decodes: name, decoder and header.
type bomb struct {
	name   string
	vp9    bool
	packet []byte
}

func bombs() []bomb {
	return []bomb{
		{"vp9 profile 0 65536x65536", true, vp9KeyFrameHeader(0, 65536, 65536)},
		{"vp9 profile 2 65536x65536", true, vp9KeyFrameHeader(2, 65536, 65536)},
		{"vp9 profile 0 16384x16384", true, vp9KeyFrameHeader(0, 16384, 16384)},
		{"vp8 16383x16383", false, vp8KeyFrameHeader(16383, 16383)},
	}
}

// TestFrameSizeBomb runs the bombs in a child process under GOMEMLIMIT, an address-space limit and
// a watchdog, and requires the child to report that every bomb was refused with ErrFrameTooLarge
// and that none allocated more than bombAllocMax.
func TestFrameSizeBomb(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestFrameSizeBombChild$", "-test.v")
	cmd.Env = append(os.Environ(), bombChildEnv+"=1", "GOMEMLIMIT=256MiB")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	for _, l := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(l, "bomb ") {
			t.Log(l)
		}
	}
	if err != nil {
		t.Fatalf("the child did not finish (%v); its output:\n%s", err, headTail(out.String(), 2000, 1500))
	}
}

// headTail keeps the start of a crash dump, which names the cause (the fatal error or the failed
// system call), and its end, which names the goroutine that was running.
func headTail(s string, head, tail int) string {
	if len(s) > head+tail {
		return s[:head] + "\n...\n" + s[len(s)-tail:]
	}
	return s
}

// TestFrameSizeBombChild is the child of TestFrameSizeBomb; it does nothing otherwise.
func TestFrameSizeBombChild(t *testing.T) {
	if os.Getenv(bombChildEnv) != "1" {
		t.Skip("child of TestFrameSizeBomb")
	}
	if err := limitAddressSpace(bombAddressSpace); err != nil {
		t.Logf("no address-space limit: %v", err)
	}

	// The watchdog: a decoder with no bound would take gigabytes; stop it at bombCeiling.
	var peak atomic.Uint64
	go func() {
		var m runtime.MemStats
		for {
			runtime.ReadMemStats(&m)
			if m.Sys > peak.Load() {
				peak.Store(m.Sys)
			}
			if m.Sys > bombCeiling {
				fmt.Printf("bomb WATCHDOG: the process holds %d MiB from the system, over %d MiB\n", m.Sys>>20, bombCeiling>>20)
				os.Exit(3)
			}
			time.Sleep(time.Millisecond)
		}
	}()

	for _, b := range bombs() {
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		var err error
		if b.vp9 {
			var d *vp9.Decoder
			if d, err = vp9.New(vp9.Options{}); err != nil {
				t.Fatal(err)
			}
			err = d.DecodeWithPTS(b.packet, 0)
			d.Close()
		} else {
			var d *vp8.Decoder
			if d, err = vp8.New(vp8.Options{}); err != nil {
				t.Fatal(err)
			}
			err = d.DecodeWithPTS(b.packet, 0)
			d.Close()
		}
		runtime.ReadMemStats(&after)
		alloc := after.TotalAlloc - before.TotalAlloc
		fmt.Printf("bomb %-28s err=%v allocated=%d bytes peak_sys=%d MiB\n", b.name, err, alloc, peak.Load()>>20)
		if !errors.Is(err, vpx.ErrFrameTooLarge) || !errors.Is(err, vpx.ErrFrameRejected) {
			t.Errorf("%s: err = %v, want ErrFrameTooLarge (and so ErrFrameRejected)", b.name, err)
		}
		if alloc > bombAllocMax {
			t.Errorf("%s: allocated %d bytes, over %d", b.name, alloc, bombAllocMax)
		}
	}
}

// TestFrameSizeCapOption checks the three settings of MaxPixels on a frame of 64x64: a bound under
// the frame refuses it, a bound at the frame size does not, and a negative bound removes the bound.
// The frame is refused or not at the header, so a decode error that is not ErrFrameTooLarge is
// fine for an accepted one.
func TestFrameSizeCapOption(t *testing.T) {
	pkt9 := vp9KeyFrameHeader(0, 64, 64)
	pkt8 := vp8KeyFrameHeader(64, 64)
	for _, c := range []struct {
		max     int
		refused bool
	}{{64*64 - 1, true}, {64 * 64, false}, {-1, false}, {0, false}} {
		d9, err := vp9.New(vp9.Options{MaxPixels: c.max})
		if err != nil {
			t.Fatal(err)
		}
		d8, err := vp8.New(vp8.Options{MaxPixels: c.max})
		if err != nil {
			t.Fatal(err)
		}
		for name, err := range map[string]error{"vp9": d9.DecodeWithPTS(pkt9, 0), "vp8": d8.DecodeWithPTS(pkt8, 0)} {
			if got := errors.Is(err, vpx.ErrFrameTooLarge); got != c.refused {
				t.Errorf("%s MaxPixels=%d: ErrFrameTooLarge = %v (err %v), want %v", name, c.max, got, err, c.refused)
			}
		}
		d9.Close()
		d8.Close()
	}
}

// TestDefaultMaxPixels pins the default: the largest luma picture of a VP9 level, and a bound that
// is not the 16-bit dimension limit.
func TestDefaultMaxPixels(t *testing.T) {
	if vpx.DefaultMaxPixels != 35651584 {
		t.Fatalf("DefaultMaxPixels = %d", vpx.DefaultMaxPixels)
	}
	// 16833 x 2118 is one column over the bound; the frames under it are not decoded here, because
	// they would be allocated (the conformance vectors decode under the default).
	for _, c := range [][2]int{{16833, 2118}, {8192, 4353}} {
		d, err := vp9.New(vp9.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if err := d.DecodeWithPTS(vp9KeyFrameHeader(0, c[0], c[1]), 0); !errors.Is(err, vpx.ErrFrameTooLarge) {
			t.Errorf("%dx%d: err = %v, want ErrFrameTooLarge", c[0], c[1], err)
		}
		d.Close()
	}
}
