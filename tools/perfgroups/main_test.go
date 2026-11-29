// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `# Overhead  Shared Object      Symbol
# ........  .................  ......
    20.47%  decode-floor.test  [.] github.com/go-avkit/vpx/internal/pixel.filterWide8
     8.14%  decode-floor.test  [.] github.com/go-avkit/vpx/internal/vp9/codec.(*VP9Decoder).reconstructVP9InterPredictBlock
     5.58%  decode-floor.test  [.] github.com/go-avkit/vpx/internal/pixel.loopFilter8
     3.80%  decode-floor.test  [.] github.com/go-avkit/vpx/internal/vp9/decoder.DecodeCoefsFastPlaneAfterEOB
     2.93%  decode-floor.test  [.] github.com/go-avkit/vpx/internal/vp9/codec.(*VP9Decoder).readVP9InterBlockModeInfo
     1.31%  decode-floor.test  [.] github.com/go-avkit/vpx/internal/vp9/dsp.inverseDCT16AVX2
     1.25%  decode-floor.test  [.] runtime.memmove
     0.90%  libvpx.so.9        [.] 0x000000000012ab40
     0.40%  decode-floor.test  [.] some.unknownFunction
`

func TestClassify(t *testing.T) {
	cases := map[string]string{
		"github.com/go-avkit/vpx/internal/pixel.filterWide8":                                    InterPred,
		"github.com/go-avkit/vpx/internal/pixel.filterSixNarrow8":                               InterPred,
		"github.com/go-avkit/vpx/internal/pixel.Filter":                                         InterPred,
		"github.com/go-avkit/vpx/internal/pixel.loopFilter8":                                    LoopFilter,
		"github.com/go-avkit/vpx/internal/pixel.LoopFilter":                                     LoopFilter,
		"github.com/go-avkit/vpx/internal/pixel.transposeBytes8":                                LoopFilter,
		"github.com/go-avkit/vpx/internal/vp9/decoder.DecodeCoefsFastPlaneAfterEOB":             BoolTokens,
		"github.com/go-avkit/vpx/internal/vp9/codec.(*VP9Decoder).readVP9InterBlockModeInfo":    ModesMV,
		"github.com/go-avkit/vpx/internal/vp9/codec.(*VP9Decoder).readVP9ResidueBlock":          BoolTokens,
		"github.com/go-avkit/vpx/internal/vp9/dsp.inverseDCT16AVX2":                             ITX,
		"github.com/go-avkit/vpx/internal/pixel.AddConstant":                                    ReconAdd,
		"github.com/go-avkit/vpx/internal/vp9/codec.(*VP9Decoder).reconstructVP9IntraPredictTx": Intra,
		"runtime.memmove":                                     CopyAlloc,
		"vpx_lpf_horizontal_16_dual_avx2":                     LoopFilter,
		"vp8_mbloop_filter_vertical_edge_sse2":                LoopFilter,
		"vpx_convolve8_vert_avx2":                             InterPred,
		"vp8_filter_block1d16_v6_ssse3.loop":                  InterPred,
		"vp9_read_mode_info":                                  ModesMV,
		"decode_coefs":                                        BoolTokens,
		"__memset_avx512_unaligned_erms":                      CopyAlloc,
		"main.nothing":                                        Other,
		"github.com/go-videodsp/kernels/mc.vp9ConvPass":       InterPred,
		"github.com/go-videodsp/kernels/mc.vp8SixTapHV8.abi0": InterPred,
		"github.com/go-videodsp/kernels/lf.vp8EdgeUV":         LoopFilter,
		"github.com/go-videodsp/kernels/lf.vp9Check":          LoopFilter,
		"github.com/go-videodsp/kernels/ipred.dcFill":         Intra,
		"github.com/go-videodsp/kernels/itx.idct8":            ITX,
		"github.com/go-videodsp/kernels/cabac.decode":         BoolTokens,
		"bounds.Window":                                       Other,
	}
	for sym, want := range cases {
		if got := Classify(sym); got != want {
			t.Errorf("Classify(%q) = %q, want %q", sym, got, want)
		}
	}
}

func TestParseAndRender(t *testing.T) {
	es, err := Parse(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(es) != 9 {
		t.Fatalf("parsed %d entries, want 9", len(es))
	}
	var unres float64
	for _, e := range es {
		if e.Stage == Unresolved {
			unres += e.Pct
		}
	}
	if unres != 0.90 {
		t.Errorf("unresolved = %v, want 0.90", unres)
	}
	var buf bytes.Buffer
	Render(&buf, "T", es, 1.0)
	out := buf.String()
	for _, want := range []string{"### T", "| inter prediction | 28.6 % |", "| loop filter | 5.6 % |", "| unresolved | 0.9 % |", "pixel.filterWide8"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "some.unknownFunction") {
		t.Errorf("a function under the threshold is listed:\n%s", out)
	}
}

func TestShort(t *testing.T) {
	if got := short("github.com/go-avkit/vpx/internal/pixel.Filter"); got != "pixel.Filter" {
		t.Errorf("short = %q", got)
	}
	if got := short("runtime.memmove"); got != "runtime.memmove" {
		t.Errorf("short = %q", got)
	}
}

func TestRenderSortedByShare(t *testing.T) {
	es := []Entry{{Pct: 1, Sym: "a.low", Stage: Other}, {Pct: 9, Sym: "a.high", Stage: Other}, {Pct: 5, Sym: "a.mid", Stage: Other}}
	var buf bytes.Buffer
	Render(&buf, "T", es, 0.5)
	out := buf.String()
	h, m, l := strings.Index(out, "a.high"), strings.Index(out, "a.mid"), strings.Index(out, "a.low")
	if !(h < m && m < l) {
		t.Errorf("not sorted by decreasing share:\n%s", out)
	}
}

func TestParseLongLine(t *testing.T) {
	if _, err := Parse(strings.NewReader(strings.Repeat("x", 2<<20))); err == nil || strings.Contains(err.Error(), "no entry") {
		t.Fatalf("a line over the scanner limit must be a read error, got %v", err)
	}
}

func TestRootCmdErrors(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(empty, []byte("# none\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := RootCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--report", empty, "--title", "X"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), empty) || !strings.Contains(err.Error(), "no entry") {
		t.Errorf("empty report: %v", err)
	}
	cmd = RootCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--report", filepath.Join(dir, "absent"), "--title", "X"})
	if err := cmd.Execute(); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing file: %v", err)
	}
}

func TestParseEmpty(t *testing.T) {
	if _, err := Parse(strings.NewReader("# nothing\n")); err == nil {
		t.Fatal("an empty report must be an error")
	}
}

func TestRootCmd(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "r.txt")
	if err := os.WriteFile(p, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := RootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--report", p, "--title", "X"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "### X") {
		t.Errorf("no title in %q", out.String())
	}
	cmd = RootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--report", p})
	if err := cmd.Execute(); err == nil {
		t.Error("missing --title must fail")
	}
	cmd = RootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--report", filepath.Join(dir, "absent"), "--title", "X"})
	if err := cmd.Execute(); err == nil {
		t.Error("a missing file must fail")
	}
}
