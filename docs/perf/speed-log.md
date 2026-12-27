# Speed log

Timings: `fractal` (Ryzen 9 7950X), linux/amd64, `GOEXPERIMENT=simd`, one pinned core, load under 3,
interleaved rounds (6) against the previous tag, `BenchmarkDecodeClip` (`bench_test.go`) on the
crowd_run 1080p 300-frame clips, median µs per frame.

| change | VP9 1 tile | VP9 4 tiles | VP8 |
|---|---|---|---|
| v0.1.0 (M0) | 7210 | 7581 | 4969 |
| horizontal 8-tap with VPMADDUBSW (from govpx 43f826d8) | 6944 (1.038x) | 7304 (1.038x) | 4961 (1.002x) |
| VP9 loop filters, AVX2 (`go-videodsp/kernels` v0.22.0: 4, 8 and 16 wide, H and V, Dual edges) | 6090 (1.172x, v0.2.0 7136 in the same run) | 6151 (1.167x, v0.2.0 7180) | not run, VP8 does not use it |
| VP9 8-tap convolution, AVX2 (`go-videodsp/kernels` v0.23.0 `mc`: horizontal, vertical, and their averaging forms; the 2-D paths run through them) | 5332 (1.181x, v0.3.0 6296 in the same run) | 5373 (1.182x, v0.3.0 6351) | not run, VP8 does not use it |
| VP8 loop filters, AVX2 (`go-videodsp/kernels` v0.24.0 `lf`: inner, macroblock and simple edges, 16 luma lines or 2 x 8 chroma lines per call; they replace the fused macroblock paths of `internal/pixel`) | not affected | not affected | 4327 (1.142x, v0.4.0 4942 in the same run) |
| VP8 six-tap and bilinear prediction, AVX2 (`go-videodsp/kernels` v0.25.0 `mc`: widths 4, 8, 16) | not affected | not affected | 3437 (1.438x, v0.4.0 4942) |
| VP9 inter prediction: `vp9InterPredictPlaneParams` filled field by field instead of from a composite literal (perf annotate: the literal was built in a temporary and copied with 16-byte loads of 8-byte stores, a store-forwarding stall worth 6 % of the clip) | 5156 (1.034x, v0.5.0 5331; a first run 1.037x) | not run | not affected |
| VP9 modes: `FrameRefSignBias` built as one 32-bit word (was byte stores read back as a word), and `readVP9InterBlockModeInfo` writes `mi.Mv` directly instead of through a local copied at the end (same store-forwarding stall) | 4956 (1.017x, previous row 5038 in the same run) | not run | not affected |
| VP9 4x4 and 8x8 8-tap blocks (`go-videodsp/kernels` v0.32.1: two-row horizontal kernels, fused 2-D kernels, bounds proof inlined into `VP9Convolve8Into`; kernels v0.32.0 in the base) | 4734 (1.043x, base 4939; 27 interleaved rounds, core 3, load 1 to 1.3) | not run | not affected |
| VP9 inverse transform, int16 AVX2 (`go-videodsp/kernels` v0.33.1 `itx.VP9InverseAdd`: 8x8, 16x16 and 32x32 DCT by eob tier, 8x8 and 16x16 ADST; generated from libvpx v1.17.0 C; vpx v0.5.17) | 1.058x wall min (5.556 s to 5.252 s for the 3-iteration clip run; instructions:u -7.7 %, cycles:u -5.5 %; 11 interleaved rounds, core 3, load under 3, base v0.5.16; about 250 µs per frame saved) | not run | not affected |
| VP9 loop-filter entries without the `bounds.Window` call and the double dispatch (`go-videodsp/kernels` v0.34.1, kernels#63; vpx v0.5.18) | 1.013x wall min (5.164 s to 5.100 s for the 3-iteration crowd-vp9-1tile run, about 53 µs per frame (64 ms over 1200 decoded frames); instructions:u -1.8 % (78.10 G to 76.68 G), cycles:u -1.2 %; 9 interleaved rounds, 2 binary copies each, core 3, load under 1, base v0.5.17) | not run | not affected |
| VP9 single 8-line loop-filter edges in AVX2 (`go-videodsp/kernels` v0.35.0, kernels#64: `VP9LpfH4/V4/H8/V8/H16/V16`; vpx v0.5.19) | 1.056x wall min (6.847 s to 6.486 s for the 3-iteration crowd-vp9-1tile run, about 300 µs per frame (361 ms over 1200 decoded frames); instructions:u -6.4 % (102.24 G to 95.66 G), branch-misses:u -19 %; 9 interleaved rounds, 2 binary copies each, core 3, load about 5 (wall spread 20-30 %, instructions spread 0.001 %), base v0.5.18) | not run | not affected |
| VP9 loop-filter row loops in the kernels (`go-videodsp/kernels` kernels#67, released as v0.38.0, `lf.VP9LpfVertRow2` and `lf.VP9LpfHorizRow`: the whole `filter_selectively_vert_row2` / `filter_selectively_horiz` loop of a row in one call, one bounds proof per row; vpx falls back to its per-edge loop when the kernel declines) | 1.040x wall median (about 174 µs per frame: 4.575 ms to 4.401 ms over 12 runs each; min to min 4.417 ms to 4.340 ms, 76 µs); instructions:u -2.0 % (74.74 G to 73.25 G for the 4 x 300-frame run, both binary copies agree to 0.001 %); 12 interleaved runs, 3 binary copies each, core 3, load 6 to 8 (wall spread 7 %), base vpx main 36e089c | not run | not affected |
| VP9 skip-context reset computes each plane's above/left position in place, as `dec_reset_skip_context` does, instead of returning two arrays by value from `vp9PlaneContextOffsets` on the mode-parse path | 1.019x wall median (4430 to 4349 µs per frame; fastest run 4271 to 4221); instructions:u -1.1 % (61.09 M to 60.44 M per frame), cycles:u -1.8 % (19.58 M to 19.23 M); 45 runs per side (15 interleaved rounds, 3 binary copies each), 1200 frames per run, core 3, each run started at load of at most 8, base main 30c4374. The copy medians of the two sides overlap on wall time (4397-4460 against 4343-4395 µs); instructions do not | not run | not affected |
| VP9 skip-context reset clears each above/left window (1, 2, 4, 8 or 16 bytes) with one store instead of a byte loop | wall time: not measurable (2.6 s runs, copy differences -7 to -45 ms, A/A floor 33 ms); cycles:u -0.56 % (median of the copies, 8.684 G to 8.635 G per run), all 5 copies below all 5 base copies (8.631-8.661 G against 8.682-8.766 G); instructions:u -0.24 % (22.931 G to 22.876 G). One decode of the 300-frame clip per run, 30 shuffled rounds, 5 binary copies each, one pinned core of an EPYC 7702 VM (not `fractal`), built without `GOEXPERIMENT=simd`, load 6.1 to 6.6, base v0.5.23 | not run | not affected |
| VP9 loop-filter row walk in assembly (`go-videodsp/kernels` v0.39.2, kernels#76: the loop over the edges of a row, not only the edges, runs in the kernel) | wall time: not measurable (2.6 s runs, copy differences -20 to -107 ms, A/A floor 48 ms: one copy of five is under the floor); cycles:u -2.7 % (median of the copies, 8.663 G to 8.425 G per run), all 5 copies below all 5 base copies (8.421-8.549 G against 8.622-8.753 G); instructions:u -3.1 % (22.931 G to 22.210 G). One decode of the 300-frame clip per run, 30 shuffled rounds, 5 binary copies each, one pinned core of an EPYC 7702 VM (not `fractal`), built without `GOEXPERIMENT=simd`, load 7.2 to 2.3, base v0.5.23. Measured on kernels commit d3b980a; v0.39.2 has the same assembly and differs in the Go code of the per-edge entries | not run | not affected |
| VP9 single-reference 4:2:0 inter blocks predicted by one call for the three planes, with one window computed and proved for U and V together | 1.052x wall (median of the copies, 2.697 s to 2.564 s per run; all 5 copies faster, by 115 to 152 ms, A/A floor 76 ms); cycles:u -5.1 % (8.661 G to 8.222 G), all 5 copies below all 5 base copies (8.206-8.245 G against 8.584-8.707 G); instructions:u -5.0 % (22.876 G to 21.735 G). One decode of the 300-frame clip per run, 30 shuffled rounds, 5 binary copies each, one pinned core of an EPYC 7702 VM (not `fractal`), built without `GOEXPERIMENT=simd`, load 3.5 to 2.6, base v0.5.24. Second measurement: the first, on another VM and against v0.5.23, was not accepted (one copy of five 7.5 % slower, A/A floor 335 ms; instructions -5.0 %) | not run | not affected |
| VP8 normal loop filter by macroblock row (`go-videodsp/kernels` v0.40.0, kernels#78, `lf.VP8FilterRow`: one call and one bounds proof per plane for up to 128 macroblocks, instead of one per edge) | not affected | not affected | 1.132x wall (median of the copies, 2.983 s to 2.634 s per run; all 5 copies faster, by 338 to 361 ms, A/A floor 128 ms); cycles:u -11.8 % (9.308 G to 8.210 G), all 5 copies below all 5 base copies (8.201-8.214 G against 9.301-9.351 G); instructions:u -13.9 % (25.530 G to 21.978 G). One decode of the 300-frame clip per run, 30 shuffled rounds, 5 binary copies each, one pinned core of an EPYC 7702 VM (not `fractal`), built without `GOEXPERIMENT=simd`, load 6.5 to 4.1, base v0.5.27 |
| VP8 inter macroblock with one motion vector predicted by one call for its three planes (`go-videodsp/kernels` v0.41.0, kernels#79, `mc.VP8SixTapMB`), instead of one call and one bounds proof per plane | not affected | not affected | wall: all 5 copies faster, by 71 to 111 ms (2.842-2.884 s to 2.768-2.773 s per run, A/A floor 42 ms); cycles:u -2.6 % (median of the copies, 9.261 G to 9.022 G), all 5 copies below all 5 base copies (9.016-9.027 G against 9.256-9.382 G); instructions:u -3.2 % (25.530 G to 24.711 G). One decode of the 300-frame clip per run, 30 shuffled rounds, 5 binary copies each, one pinned core of an EPYC 7702 VM (not `fractal`), built without `GOEXPERIMENT=simd`, load 4.5 to 3.7. Measured on v0.5.27, without the row above: the two gains were not measured together |
| VP8 intra macroblocks away from the frame's edges predicted straight from the frame, instead of from borders copied into a scratch first; the 4x4 predictors take their border as two words | not affected | not affected | Built WITH `GOEXPERIMENT=simd`: all 5 copies faster, by 118 to 145 ms (2.052-2.067 s to 1.917-1.934 s per run, A/A floor 42 ms); cycles:u -6.3 % (median of the copies, 6.768 G to 6.344 G), all 5 copies below all 5 base copies (6.316-6.350 G against 6.749-6.800 G); instructions:u -7.0 % (17.015 G to 15.828 G); load 7.7 to 7.7. Built without it: all 5 copies faster, by 192 to 205 ms (2.462-2.482 s to 2.263-2.277 s, A/A floor 32 ms); cycles:u -8.6 % (8.031 G to 7.340 G), all 5 copies below all 5 base copies (7.319-7.370 G against 7.983-8.086 G); instructions:u -7.9 % (21.159 G to 19.495 G); load 7.7 to 6.9. One decode of the 300-frame clip per run, 30 shuffled rounds, 5 binary copies each, one pinned core of an EPYC 7702 VM (not `fractal`), base v0.5.29. Three earlier runs (two with simd, one without) ended above the load limit of 8 and gave no figure |
| VP8 normal loop filter, inner luma edges: the three inner edges of a macroblock filtered by one kernel call per direction (`go-videodsp/kernels` v0.41.1, kernels#80, inside `lf.VP8FilterRow`), instead of one call per edge | not affected | not affected | all 5 copies faster, by 36 to 48 ms (1.909-1.917 s to 1.865-1.874 s per run, A/A floor 11 ms); cycles:u -2.3 % (median of the copies, 6.259 G to 6.118 G), all 5 copies below all 5 base copies (6.112-6.131 G against 6.245-6.281 G); instructions:u -2.6 % (15.83 G to 15.42 G). One decode of the 300-frame clip per run, 30 shuffled rounds, 5 binary copies each, one pinned core of an EPYC 7702 VM (not `fractal`), built with `GOEXPERIMENT=simd`, load 4.7 to 4.2, base v0.5.30. On synthetic rows (`VP8FilterRow` alone) one copy of three took 15 % more cycles than the base on mixed content; it did not come back in 8 further copies on the same VM or 24 on `fractal`, and is not explained. One earlier run of the clip gave no figure; the figures here are those of the run that followed it |
| VP8 inter macroblock with one motion vector: `//go:nosplit` removed, so that a program built without optimisation (`-gcflags='all=-N -l'`) links. A correction, not a speed-up | not affected | not affected | wall time: not measurable (copy differences +0.1 to +2.4 ms on runs of 1.85 s, A/A floor 4.2 ms); cycles:u: the copies of the two sides overlap (6.084-6.090 G against 6.085-6.090 G); instructions:u +0.04 % (15.418 G to 15.424 G), the stack check the directive left out. One decode of the 300-frame clip per run, 30 shuffled rounds, 5 binary copies each, one pinned core of an EPYC 7702 VM (not `fractal`), built with `GOEXPERIMENT=simd`, load 1.4 to 2.4, base v0.5.31. Four earlier runs gave no figure (two ended above the load limit of 8, two were stopped before the end); the figures here are those of the fifth |
| VP8 inter modes and vectors read only as far as each mode needs: a macroblock's candidate vectors are worked out once its first mode bit says it is not ZEROMV, as `read_mb_modes_mv` does (libvpx v1.17.0, `vp8/decoder/decodemv.c`), and its header bits are read in one call; before, every inter macroblock had its candidates worked out first | not affected | not affected | all 5 copies faster, by 24 to 43 ms (1.879-1.900 s to 1.854-1.857 s per run, A/A floor 20 ms); cycles:u -1.4 % (median of the copies, 6.109 G to 6.025 G), all 5 copies below all 5 base copies (6.021-6.036 G against 6.099-6.188 G); instructions:u -1.4 % (15.424 G to 15.203 G). One decode of the 300-frame clip per run, 30 shuffled rounds, 5 binary copies each, one pinned core of an EPYC 7702 VM (not `fractal`), built with `GOEXPERIMENT=simd`, load 5.8 to 12.1 on 32 cores, base v0.5.32 |
| VP8 boolean decoder: the renormalisation shift read from a 256-byte table, as libvpx does (`vp8_norm`), where `GOAMD64` is below v3 and `bits.LeadingZeros8` compiles to `BSR`; and shifts written so that the compiler emits no check for a shift past the operand's width | not changed: the same change to the VP9 readers was measured and left out. cycles:u overlap (6.561-6.699 G against 6.632-6.666 G for the base), wall time not measurable (copy differences -36 to +18 ms, A/A floor 44 ms), instructions:u -0.6 %; load 4.3 to 7.8 on 32 cores | not run | all 5 copies faster, by 78 to 87 ms (1.858-1.870 s to 1.779-1.786 s per run, A/A floor 29 ms); cycles:u -4.1 % (median of the copies), all 5 copies below all 5 base copies (5.796-5.818 G against 6.048-6.084 G); instructions:u -2.0 % (15.203 G to 14.901 G); load 6.8 to 3.2 on 32 cores. One decode of the 300-frame clip per run, 30 shuffled rounds, 5 binary copies each, one pinned core of an EPYC 7702 VM (Zen 2, not `fractal`), built with `GOEXPERIMENT=simd`, base v0.5.33. The binary measured also had the VP9 change. On `fractal` (Zen 4), 15 runs of each of 3 copies: no difference that can be measured (4.436-4.528 G against 4.489-4.613 G) |

libvpx single core, same clips (M0 protocol): 2623, 2610, 2427.

## Against libvpx v1.17.0 on an EPYC 7702 (v0.5.33)

The ratio depends on the processor. The last cycles:u ratios taken on `fractal` (Zen 4), on the same
clips and also with `GOEXPERIMENT=simd`, are lower: 1.17x for VP9 1 tile (v0.5.26, 16.86 against
14.44 M per frame) and 1.18x for VP8 (v0.5.31, 14.87 against 12.57 M per frame). They come from one
binary of each decoder and from older versions, so the two processors were not compared on one
version. The v0.5.20 ratios further down are older still.

On an EPYC 7702 VM (Zen 2), v0.5.33. One decode of each 300-frame clip per run, 30 shuffled rounds, 3
binary copies each, one pinned core, `GOEXPERIMENT=simd`, `GOAMD64=v1`, load of at most 16 on 32
cores, `vpxdec --threads=1 --noblit`; medians, libvpx / vpx:

| clip | wall (ms) | cycles:u (G) | instructions:u (G) |
|---|---|---|---|
| crowd VP8 | 1400 / 1872 (1.34x) | 4.558 / 6.111 (1.34x) | 11.889 / 15.203 (1.28x) |
| crowd VP9 1 tile | 1737 / 2143 (1.23x) | 5.576 / 6.913 (1.24x) | 13.740 / 15.784 (1.15x) |
| crowd VP9 4 tiles | 1714 / 2070 (1.21x) | 5.693 / 6.904 (1.21x) | 13.759 / 15.805 (1.15x) |

These are from before the VP8 table above, which was not measured in the same rounds as libvpx.

## Against libvpx v1.17.0 (VP9 1 tile, v0.5.20)

About 1.2 times libvpx on wall time, 1.29 times on user-space cycles. v0.5.19 was run in the same
rounds as a control. Per frame, medians of 45 runs (15 interleaved rounds, 3 binary copies each of
v0.5.19, v0.5.20 and libvpx), each run 1200 frames (4 passes of crowd-vp9-1tile; libvpx decodes the
4x concatenation `crowd4.ivf` with `vpxdec --threads=1`), core 3 of `fractal`, Go 1.27.5,
`GOEXPERIMENT=simd`, `GOAMD64=v1`, each run started at a 1-minute load of at most 8 (shared machine).

| | v0.5.19 | v0.5.20 | libvpx v1.17.0 |
|---|---|---|---|
| wall, fastest run (µs) | 4290 (1.22x) | 4243 (1.21x) | 3521 |
| wall, median (µs) | 4533 (1.15x) | 4467 (1.13x) | 3944 |
| cycles:u (M) | 20.02 (1.30x) | 19.76 (1.29x) | 15.37 |
| instructions:u (M) | 62.28 (1.34x) | 61.09 (1.32x) | 46.35 |

The median wall ratio flatters vpx: the `vpxdec` runs had about 0.5 s of system time per run at the
median (0.15 to 0.70 s; the Go runs about 25 ms), so use the fastest-run or cycles ratio. In the
round measured the same way for v0.5.19 alone, the ratios were 1.22x wall median, 1.24x fastest
run, 1.31x cycles and 1.34x instructions.

The loop-filter row was measured at load 2.8 to 3.1 on core 11, six interleaved rounds against a
`v0.2.0` test binary; an earlier run on core 5 at load 3.2 had a noisy v0.2.0 side (7.2 to 14 ms
per frame) and is not used. Kernel speed against the scalar reference, per 16-line edge on Zen 4
(`go-videodsp/kernels` `docs/bench/vp9-lf-zen4-avx2.txt`): H4 8.5x, V4 5.8x, H8 7.7x, V8 5.5x,
H16 7.8x, V16 5.4x. The decoder is still about 2.3 times libvpx's time per frame.

The convolution row was measured on core 14 at load 2.0 to 2.6, six interleaved rounds against the
`v0.3.0` test binary, `BenchmarkDecodeClip`. Kernel speed against the scalar reference per block on
Zen 4 (`go-videodsp/kernels` `docs/bench/vp9-conv-zen4-avx2.txt`): H and V 2.5x (4x4), 8x (8x8),
24x (16x16), 67x (32x32), 88x (64x64); 2-D 64x64 61x. The 752 libvpx vectors (both test
functions) pass. The horizontal kernel is tried before the `VPMADDUBSW` one of M1; the vertical
pass and the two averaging forms are new. The split of the gain between them was not measured.

The two VP8 rows were measured on core 11 at load 3 to 4, seven interleaved rounds of the
`v0.4.0` test binary, the loop-filter-only build and the full build, `BenchmarkDecodeClip` on the
VP8 crowd_run clip (best of seven: 4926, 4321, 3427). The loop filters take 615 µs off a frame and
the predictors a further 890 µs; the vector tests pass 376/376 with and without
`GOEXPERIMENT=simd`, 0 and 4 threads. VP9 on its 1-tile clip is unchanged (2463 against 2482 µs, noise). The VP8 decoder is now about 1.5
times libvpx's 2281 µs per frame. Not wired: the simple-filter fused paths of the decoder
(`pixel.LoopFilterSimple*`) still run first, as the clip uses the normal filter and the two were
not compared.

## Tried and not kept

- VP8 six-tap horizontal through the same kernel (taps padded with two zeros): 5131 against
  5295 µs, slower than the existing six-tap kernels, reverted.
- Vertical 8-tap with VPMADDUBSW: needs a byte interleave of two source rows. `simd/archsimd` on
  amd64 (Go 1.27.4) has no byte `InterleaveLo`/`InterleaveHi`, so the interleave costs three
  operations (two shuffles and an or) per half and the kernel does not beat the widening one by
  construction; it needs either an assembly kernel or a byte unpack in archsimd.
- VP9 inter ref-MV search rewritten by hand in libvpx's shape (plan §16 candidate 3): the block's
  fields set once instead of passed on every call, and the sub-8x8 candidate skips of
  `append_sub8x8_mvs_for_idx`. No measurable gain on the VP9 1-tile crowd clip (Ryzen 9 7950X,
  go1.27.5, one core, load 6 to 8, three copies of each binary, interleaved, per frame): 61.11 M
  against 61.14 M instructions, 20.14 M against 19.89 M cycles and 4.54 ms against 4.49 ms, the last
  two within the spread of the copies. The search's share of instructions went from 2.71 % to
  2.50 %, while `readVP9InterBlockModeInfo`, into which the new code inlines, went from 4.79 % to
  5.20 %. The algorithm was mostly there already: the port stops at the first candidate unless the
  mode is NEARMV and does not search for ZEROMV, as `dec_find_mv_refs` and
  `read_inter_block_mode_info` do (libvpx v1.17.0). Not kept: the gap that is left is in the code
  the Go compiler makes, not in the number of candidates visited.
- VP8 candidate motion vectors held as 32-bit words, like the `as_int` of libvpx's `int_mv`:
  `FindNearMotionVectors` writes a vector as two int16 halves and copies it as one word a few
  instructions later, a load no single store can forward, and the two lines concerned hold 2.4 % of
  the cycles of the crowd VP8 clip in a profile (Ryzen 9 7950X). Against v0.5.27 on an EPYC 7702
  (go1.27.5, one core, load 5.3 to 3.5, five copies of each binary, 30 interleaved rounds), whole
  runs: 25.502 G against 25.530 G user instructions, 9.412 G against 9.444 G user cycles (medians of
  the copies, -0.3 %), and a time difference that is not measurable (floor 76 ms on 2.90 s). One of
  the five copies took more cycles than two of the base copies, and the rule set before the run was
  that all of them take fewer. Not kept.
- VP8 inter macroblocks: the three destination planes described once per macroblock row and moved
  along it, instead of built again for every macroblock. Against the head of #60 (3f4495a) on an
  EPYC 7702 (go1.27.5, `GOEXPERIMENT=simd`, one core, load 1.6 to 8.3 on 32 cores, five copies of
  each binary, 30 interleaved rounds), whole runs: 15.339 G against 15.424 G user instructions
  (-0.55 %), 6.225 G against 6.303 G user cycles (medians of the copies, -1.2 %), and a time
  difference that is not measurable (-49 to +23 ms, floor 61 ms). Two of the five copies took more
  cycles than the lowest base copy (6.188-6.297 G against 6.248-6.322 G), and the rule set before
  the run was that all of them take fewer. An earlier run was cut off before it gave any figure.
  Not kept.

## Not done

- F1 (zero-copy hand-out): in this module the decoders already return a view of their frame buffer
  (`Image`), and the copy of `copyVP9ImageToPublic` runs only with `ByteAlignment` or
  post-processing. The copy the design means is made by go-avkit/decode, and the copy/alloc stage
  is 1.7 % (VP9) and 3.1 % (VP8) of the M0 profile, so F1 is worth at most that.
- Loop filter (K1), the parts left: the high-bit-depth paths still use the scalar or
  `pixel.LoopFilter` code; the NEON kernels are an open issue in `go-videodsp/kernels`. The
  single-edge `Thr` entry points (one 8-line edge) went to AVX2 in vpx v0.5.19 (kernels v0.35.0)
  and the row loops to one kernels call in vpx v0.5.20 (kernels v0.38.0); see the rows above.
- Convolution, the parts left. The unscaled inter path no longer goes through the decoder's
  separate horizontal, vertical and 2-D layers (vpx#29, v0.5.10): `vp9ConvolveUnscaledTmp` makes
  one call to `mc.VP9Convolve8Into` (kernels v0.30.0), which proves the window once, takes the
  taps by index, and runs the 2-D form as a horizontal pass into the decoder's own
  `convScratch2D` (71x64, never cleared: the zeroed stack intermediate of `mc.VP9Convolve8` cost
  about as much as the passes at 4x4 and 8x8) then the vertical pass, with the compound average
  applied in that second pass, so a 2-D average is two passes and not three. Fusing the average
  into the vertical pass in the old layered design was measured 1.004x on the 1-tile clip and not
  kept; the direct entry subsumes it. Measured on fractal, alone (load 0.2), core 3,
  `GOAMD64=v1 GOEXPERIMENT=simd`, crowd-vp9-1tile, 9 interleaved rounds, 3 binary copies per
  variant: v0.5.9 5079 / 5080 / 5082 median us/frame, v0.5.10 4895 / 4927 / 4949, 5080 to 4927 =
  -3.0 %. The call refuses (returns false, the caller falls back) an offset that precedes the
  plane, a non-positive size, a filter index outside 0..3 (the 4-tap set, index 4, is refused), a
  subpel position outside 0..15, a 2-D block larger than 64x64 and, for a whole-pel copy, an
  offset past the plane or a destination stride under the width; each bound is a test. Scaled
  references and non-unit steps keep the old code. NEON kernels: go-videodsp/kernels#42.
- Trusted convolve entry (kernels v0.32.2 `mc.VP9Convolve8Trusted`): `vp9ConvolveUnscaledTmp`
  proves the window once in plain arithmetic and no longer lets the kernel prove it again. Measured
  on fractal (load 0.1), core 3, `GOAMD64=v1 GOEXPERIMENT=simd`, crowd-vp9-1tile, 27 interleaved
  rounds, one binary per variant: v0.5.13 median 4812 / best 4644, this change 4798 / 4588 us/frame
  (-0.3 % median, -1.2 % best). The plan's 150-220 us estimate was not reached: the second proof
  was about 14 us at the median, inside the round-to-round noise (about 2 %).
- Transform scratch sized to the block: `inverseTransformGenericGo` zeroed a 4 KiB `[1024]int32` for
  every 4x4, 8x8 and 16x16 block too. The column pass reads rows the row pass did not write (when
  `rows` < n), so the zeroing is required; it now covers n*n entries (64 B, 256 B, 1 KiB, 4 KiB).
  fractal (load 0.1), core 3, crowd-vp9-1tile, 27 interleaved rounds: v0.5.13 median 4758 / best
  4729, this change 4741 / 4691 us/frame (-0.4 % median, -0.8 % best), inside the noise (about 2 %).
  `inverseTransformGenericGo` is 2.4 % flat of the profile, so 1 % of it is the most this could give.
- Mode and MV parse, two more store-forwarding stalls (generator patches, `patches_stalls.go`).
  `FindInterMvRefsFieldsIdx` returned its candidate pair as a `[2]MV` filled with 4-byte stores and
  reloaded by the caller's return copy with one 8-byte load (half of that function's cycles in perf
  annotate): it now returns `(MV, MV, int)`. `storeVP9CurrentFrameMvs` built a `MvRef` temporary
  (2-byte plus 8-byte stores) and reloaded it with an 8-byte plus a 2-byte load per element (70 % of
  its cycles): the first row is now written by field stores. Output is bit-identical (decode tests,
  `FuzzVP9Decode`). fractal (load 0.4), core 3, crowd-vp9-1tile, 11 interleaved rounds, one binary
  per variant, `perf stat`: instructions:u 84.670 G -> 84.590 G (-0.09 %, spread 0.001 %), cycles:u
  min 24.416 G -> 24.236 G (-0.7 %), wall min 5513 -> 5473 ms (-0.7 %, about 33 us/frame of 1199).
  The plan's 240 us ceiling for these two functions was not reached; the rest of the mode and MV
  parse excess over libvpx is instruction count (the logic around the bool reads), not a stall.
