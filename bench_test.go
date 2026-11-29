// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package vpx_test

import (
	"os"
	"testing"

	"github.com/go-avkit/vpx/vp8"
	"github.com/go-avkit/vpx/vp9"
)

// benchClip decodes the IVF clip named by VPX_BENCH_FILE (VP8 or VP9, told by the IVF fourcc) on
// one thread and reports the decode time per frame. The test binary is run by the speed study's
// interleaving runner; without the variable the benchmark is skipped.
func benchClip(b *testing.B) {
	path := os.Getenv("VPX_BENCH_FILES")
	if path == "" {
		b.Skip("VPX_BENCH_FILES is not set")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	samples, err := ivfSamples(data)
	if err != nil {
		b.Fatal(err)
	}
	isVP8 := string(data[8:12]) == "VP80"
	b.ResetTimer()
	for range b.N {
		if isVP8 {
			d, err := vp8.New(vp8.Options{})
			if err != nil {
				b.Fatal(err)
			}
			for i, s := range samples {
				if err := d.DecodeWithPTS(s, uint64(i)); err != nil {
					b.Fatal(err)
				}
				d.NextFrame()
			}
			d.Close()
		} else {
			d, err := vp9.New(vp9.Options{})
			if err != nil {
				b.Fatal(err)
			}
			for i, s := range samples {
				if err := d.DecodeWithPTS(s, uint64(i)); err != nil {
					b.Fatal(err)
				}
				d.NextFrame()
			}
			d.Close()
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*len(samples)), "ns/frame")
}

func BenchmarkDecodeClip(b *testing.B) { benchClip(b) }
