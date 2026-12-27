// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

// Command perfgroups turns a `perf report --no-children --stdio --sort dso,sym -g none` listing
// into the flat profile table of docs/design/vpx-decoder.md: every function above a threshold, and
// the share of each stage group (bool/tokens, modes/MV, inter prediction, intra, itx,
// reconstruction add, loop filter, copy/alloc, other):
//
//	perfgroups --report port-vp9-1tile.txt --title "VP9 one tile, go-avkit/vpx"
//
// The grouping is by function name, with the rules in Groups. A function that does several stages
// (the VP9 residue readers parse tokens and then add the residue) is put in the stage that
// dominates its name, and that is the table's resolution. A symbol that perf could not name (an
// address, as in a stripped libvpx) is reported under "unresolved", never placed in a stage.
package main

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var osExit = os.Exit

// Stage names, in the order of the table.
const (
	BoolTokens = "bool/tokens"
	ModesMV    = "modes/MV"
	InterPred  = "inter prediction"
	Intra      = "intra"
	ITX        = "itx"
	ReconAdd   = "reconstruction add"
	LoopFilter = "loop filter"
	CopyAlloc  = "copy/alloc"
	Other      = "other"
	Unresolved = "unresolved"
)

// Stages is the table order.
var Stages = []string{BoolTokens, ModesMV, InterPred, Intra, ITX, ReconAdd, LoopFilter, CopyAlloc, Other, Unresolved}

type rule struct {
	stage string
	re    *regexp.Regexp
}

// Groups are tried in order; the first match wins. The names are those of go-avkit/vpx's internal
// packages (their doc comments were read for the pixel.filter* family: they apply interpolation
// taps, so they belong to inter prediction, and the loadLF/storeLF/transpose helpers belong to the
// loop filter).
var Groups = []rule{
	{CopyAlloc, regexp.MustCompile(`^runtime\.|pixel\.(CopyBlock|ExtendPlaneBorder|FillBlock|slicesOverlapExact)|dsp\.(Copy16x16|Copy8x8)|decode\.\(\*Decoder\)\.vpx|codec\.\(\*VP[89]Decoder\)\.finishFrame|^__mem(set|move|cpy)|^vp8_copy_mem|^vpx_convolve_copy|^vp9_setup_(dst|pre)_planes`)},
	// go-videodsp/kernels, by package: lf is the loop filter, mc the interpolation, ipred intra
	// prediction, itx the inverse transforms, cabac the entropy decoder. Its shared bounds guard
	// (bounds.Window) is called from all of them and stays in "other".
	{LoopFilter, regexp.MustCompile(`go-videodsp/kernels/lf\.`)},
	{InterPred, regexp.MustCompile(`go-videodsp/kernels/mc\.`)},
	{Intra, regexp.MustCompile(`go-videodsp/kernels/ipred\.`)},
	{ITX, regexp.MustCompile(`go-videodsp/kernels/itx\.`)},
	{BoolTokens, regexp.MustCompile(`go-videodsp/kernels/cabac\.`)},
	{LoopFilter, regexp.MustCompile(`(?i)loopfilter|lpf|loop_filter|filter_selectively|filter_block_plane|vp9_(build|adjust)_mask|loadLF|storeLF|loadEdge|storeEdge|loadFarEdge|transposeBytes8|Transpose8|flatFilter|vp9FilterSelectively|vp9FilterLoop`)},
	{InterPred, regexp.MustCompile(`pixel\.(filter(Wide8|Narrow8|SixNarrow8|FourNarrow8|VerticalSix8|VerticalFour8|VerticalRowsAllowed)|Filter|narrow8Mode)$|reconstructVP9InterPredict|InterPredictor|(?i:sixTapPredict)|(?i:convolve)|^vp8_filter_block1d|^vp8_sixtap|^vp8_build_inter|dec_build_inter_predictors|^build_mc_border|reconstructWholeMVInter|reconstructInterFrameGridRow|decodeInterMacroblockAt`)},
	{Intra, regexp.MustCompile(`reconstructVP9IntraPredict|BuildIntraPredictor|buildAbove|buildLeft|topLeftSample|intraDC|dcPredictor|TMPredict|pixel\.Sum$`)},
	{ITX, regexp.MustCompile(`(?i)inverse|idct|iadst|walsh|dequantInverse|transformMacroblockTokens`)},
	{ReconAdd, regexp.MustCompile(`pixel\.(AddConstant|DCPair)|dequantIDCTAdd`)},
	{ModesMV, regexp.MustCompile(`ReadVP8MVComponent|ReadVP8InterRefFrame|(?i:ReadVP8InterHeader)|ReadVP8InterModeTail|decodeInterModes|interModeReader|FindNearMotionVectors|FindInterMvRefs|vp9FindInterMvRefs|readVP9Inter(Block|Mode)|readVP9IntraModeBlock|readVP9IntraBlockModeInfo|ReadIntraBlockModeInfo|readVP9SwitchableInterp|readVP9TxSize|storeVP9CurrentFrameMvs|readMvComponent|decoder\.ReadMv|AssignMv|LowerMvPrecision|ClampMv|ReadInterPredictionMode|DecodeInterModeGrid|InterModeContextIdx|ReadPartition|UpdatePartitionContext|ResetSkipContext|GetIntraInterContext|fillVP9DecoderMiGrid|parseVP9InterModeTile|^vp9_read_mode_info|^read_partition|^read_mv(_)?component|^dec_find_mv_refs|^vp8_decode_mode_mvs|^set_offsets|^decode_(block|partition)$`)},
	{BoolTokens, regexp.MustCompile(`boolcoder\.|DecodeCoefs|decodeCoefs|bitstream\.\(\*Reader\)|readVP9ResidueBlock|readVP9InterResiduePlane|DecodeTokenGrid|consumeVP9FirstEOB|vpxReadNoFill|readUnary3|ReadTree|^decode_coefs|^vp[89]_decode_(mb_)?tokens|^vp9_decode_block_tokens|^GetCoeffs|bool_decoder_fill|^vpx_reader_fill`)},
}

// Classify returns the stage of a function name.
func Classify(sym string) string {
	for _, g := range Groups {
		if g.re.MatchString(sym) {
			return g.stage
		}
	}
	return Other
}

// Entry is one line of a report.
type Entry struct {
	Pct   float64
	DSO   string
	Sym   string
	Stage string
}

var lineRE = regexp.MustCompile(`^\s*(\d+\.\d+)%\s+(\S+)\s+\[[.k]\]\s+(\S.*?)\s*$`)
var addrRE = regexp.MustCompile(`^0x[0-9a-f]+$`)

// Parse reads a perf report listing. Lines that are not entries (the header, blank lines) are
// skipped; a listing with no entry at all is an error.
func Parse(r io.Reader) ([]Entry, error) {
	var out []Entry
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		m := lineRE.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		pct, _ := strconv.ParseFloat(m[1], 64) // lineRE admits digits and one point only
		e := Entry{Pct: pct, DSO: m[2], Sym: m[3]}
		if addrRE.MatchString(e.Sym) {
			e.Stage = Unresolved
		} else {
			e.Stage = Classify(e.Sym)
		}
		out = append(out, e)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, errors.New("the report holds no entry")
	}
	return out, nil
}

// short drops the module path of a Go symbol, keeping the package and the function.
func short(sym string) string {
	if i := strings.Index(sym, "/internal/"); i >= 0 {
		return sym[i+len("/internal/"):]
	}
	return sym
}

// Render writes the stage table, then every function at or above min percent, by stage.
func Render(w io.Writer, title string, es []Entry, min float64) {
	totals := map[string]float64{}
	var sum float64
	for _, e := range es {
		totals[e.Stage] += e.Pct
		sum += e.Pct
	}
	fmt.Fprintf(w, "### %s\n\n| stage | share |\n|---|---|\n", title)
	for _, s := range Stages {
		if totals[s] > 0 {
			fmt.Fprintf(w, "| %s | %.1f %% |\n", s, totals[s])
		}
	}
	fmt.Fprintf(w, "| total listed | %.1f %% |\n\n", sum)
	fmt.Fprintf(w, "Functions at or above %.1f %%:\n\n| share | stage | function |\n|---|---|---|\n", min)
	big := slices.Clone(es)
	slices.SortStableFunc(big, func(a, b Entry) int { return cmp.Compare(b.Pct, a.Pct) })
	for _, e := range big {
		if e.Pct >= min {
			fmt.Fprintf(w, "| %.2f %% | %s | `%s` |\n", e.Pct, e.Stage, short(e.Sym))
		}
	}
}

// RootCmd is the command line.
func RootCmd() *cobra.Command {
	var report, title string
	var min float64
	cmd := &cobra.Command{
		Use:           "perfgroups --report FILE --title TEXT",
		Short:         "group a perf report into the decoder stages of the flat profile table",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if report == "" || title == "" {
				return errors.New("--report and --title are required")
			}
			f, err := os.Open(report)
			if err != nil {
				return err
			}
			defer f.Close()
			es, err := Parse(f)
			if err != nil {
				return fmt.Errorf("%s: %w", report, err)
			}
			Render(cmd.OutOrStdout(), title, es, min)
			return nil
		},
	}
	cmd.Flags().StringVar(&report, "report", "", "perf report listing (--no-children --stdio --sort dso,sym -g none)")
	cmd.Flags().StringVar(&title, "title", "", "heading of the table")
	cmd.Flags().Float64Var(&min, "min", 0.5, "list the functions at or above this percentage")
	return cmd
}

func main() {
	if err := RootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "perfgroups:", err)
		osExit(1)
	}
}
