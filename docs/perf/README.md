# Flat profile of the decoders (M0)

Where the time goes in go-avkit/vpx v0.1.0, single thread, on the reference host (`fractal`,
linux/amd64, `GOEXPERIMENT=simd`, load 1 to 2). `perf record -F 1999 -g`, then
`perf report --no-children --stdio --sort dso,sym -g none`; the raw reports are in `raw/`.

- [`port-vp9-1tile.md`](port-vp9-1tile.md): VP9, one tile, 7.34 ms per frame under perf.
- [`port-vp8.md`](port-vp8.md): VP8.

The tables are produced by `tools/perfgroups` (`perfgroups --report raw/port-vp9-1tile.txt
--title ...`): every function at or above 0.5 %, and the share of each stage. A function is put in
the stage its name says; the VP9 residue readers (`readVP9ResidueBlock`, `readVP9InterResiduePlane`)
parse tokens and also add the residue, and are counted under bool/tokens, so reconstruction add is
slightly understated and bool/tokens slightly overstated for VP9.

| stage | VP9 1 tile | VP8 |
|---|---|---|
| inter prediction | 45.9 % | 33.3 % |
| loop filter | 25.3 % | 34.3 % |
| modes/MV | 11.9 % | 6.4 % |
| bool/tokens | 9.1 % | 13.6 % |
| itx | 4.2 % | 2.6 % |
| copy/alloc | 1.7 % | 3.1 % |
| intra | 1.2 % | 3.1 % |
| reconstruction add | 0.2 % | 1.5 % |
| other | 0.4 % | 2.1 % |

Inter prediction and the loop filter are 71 % of VP9 and 68 % of VP8 time: the interpolation
kernels (`pixel.filterWide8`, `filterNarrow8`, `filterSixNarrow8`) and the loop-filter helpers are
where a gap with libvpx would have to be closed.

## Per stage against libvpx (2026-11-29)

libvpx v1.17.0 built from source with symbols (nasm 2.16.03, `vpxdec`), `perf record` on the same
crowd_run 1080p 300-frame clips, one pinned core; the reports are `raw/libvpx-vp9-1tile.txt` and
`raw/libvpx-vp8.txt`, classified by the same `perfgroups` rules (extended with libvpx's symbol names).
Microseconds per frame are the stage share times the measured total: libvpx 2648 (VP9 1 tile) and
2281 (VP8); ours the M0 shares (v0.1.0) times its 7210 and 4969. libvpx's "other" holds its intra
predictors and reconstruction add, which the rules do not name.

| stage | VP9 ours | VP9 libvpx | ratio | VP8 ours | VP8 libvpx | ratio |
|---|---|---|---|---|---|---|
| inter prediction | 3310 | 638 | 5.2x | 1655 | 440 | 3.8x |
| loop filter | 1824 | 704 | 2.6x | 1704 | 684 | 2.5x |
| modes/MV | 858 | 755 | 1.1x | 318 | 274 | 1.2x |
| bool/tokens | 656 | 318 | 2.1x | 676 | 557 | 1.2x |
| itx | 303 | 77 | 3.9x | 129 | 151 | 0.9x |
| copy/alloc | 123 | 98 | 1.3x | 154 | 34 | 4.5x |
| intra + recon add + other | 130 | 58 | 2.2x | 333 | 139 | 2.4x |

### Per stage at v0.5.0 (2026-11-29)

The v0.5.0 profiles (`raw/v050-*.txt`) with `tools/perfgroups` taught the `go-videodsp/kernels`
packages (`lf.` is the loop filter, `mc.` interpolation, `ipred.` intra, `itx.` transforms,
`cabac.` entropy), so the kernel time now lands in its stage instead of "other". Microseconds per
frame are the stage share times the measured frame (ours 5332 VP9 1 tile and 3437 VP8; libvpx
2648 and 2281, classified by the same rules from `raw/libvpx-*.txt`).

| stage | VP9 ours | VP9 libvpx | gap | VP8 ours | VP8 libvpx | gap |
|---|---|---|---|---|---|---|
| inter prediction | 1760 | 638 | +1122 | 632 | 440 | +192 |
| loop filter | 922 | 704 | +218 | 1114 | 684 | +430 |
| bool/tokens | 725 | 318 | +407 | 684 | 557 | +127 |
| modes/MV | 938 | 755 | +183 | 313 | 274 | +39 |
| itx | 331 | 77 | +254 | 155 | 151 | +4 |
| copy/alloc | 309 | 98 | +211 | 100 | 34 | +66 |
| intra + recon add + other | 342 | 58 | +284 | 436 | 139 | +297 |

For VP9 the largest gap by far is inter prediction (1.1 ms of 2.7), then entropy (bool/tokens plus
modes/MV, 0.6 ms); for VP8 it is the loop filter (0.43 ms), then inter prediction and entropy.
What is left in "other" (4.5 % VP9, 6.2 % VP8): `bounds.Window`, the kernels' shared bounds
guard called from `lf`, `mc` and `itx` (3.3 % and 2.8 %, so it cannot be attributed to a stage
from the symbol alone), and `vp9/dsp.convKernelH` (0.5 %). libvpx's "other" holds its intra
predictors, reconstruction add and `vp8_decode_frame`, which the rules do not name, so the last
row mixes three of our rows.

### Entropy decoding at v0.5.0 (2026-11-29)

Fresh `perf record -F 1999 -g` of the v0.5.0 test binary (`BenchmarkDecodeClip`, core 11, load 1.1,
`GOEXPERIMENT=simd`, Go 1.27.4), classified by `tools/perfgroups`. The stage totals below are the
entropy stages only (bool/tokens plus modes/MV); `perfgroups` does not yet name the
`go-videodsp/kernels` symbols in this first pass (the per-stage table above is the corrected one).
libvpx's shares are by the same rules (`vp9_read_mode_info`, `decode_block`, `set_offsets`,
`read_partition` and the MV readers count as modes/MV).

| | VP9 1 tile ours | VP9 libvpx | VP8 ours | VP8 libvpx |
|---|---|---|---|---|
| bool/tokens | 13.6 % | 12.0 % | 19.9 % | 24.4 % |
| modes/MV | 17.6 % | 28.5 % | 9.1 % | 12.0 % |
| entropy, share of the frame | 31.2 % | 40.5 % | 29.0 % | 36.4 % |
| entropy, µs per frame | 1664 | 1073 | 997 | 830 |
| frame, µs | 5332 | 2648 | 3437 | 2281 |

So entropy decoding is 0.6 ms of the 2.7 ms VP9 gap and 0.17 ms of the 1.2 ms VP8 gap; the rest is
pixel work. Both bool readers were already wide: `vp9/bitstream.Reader` and `vp8/boolcoder.Decoder`
keep a 64-bit window, refill up to eight bytes with one big-endian load, take the renormalisation
shift from `bits.LeadingZeros8` (VP8 since v0.5.34 from `internal/boolnorm`: a table on amd64 below
`GOAMD64=v3`, where that call compiles to `BSR`), and the coefficient loops run on a register-local copy
(`ReaderState`, `vp8ReadBoolNoFill`). `Read` and `ReadBit` have no bounds check
(`-d=ssa/check_bce`) and cost 160 to 200 against the inliner's budget of 80
(`-gcflags=-m=2`), so they are calls; they are 1.5 % of VP9 time. A new reader would
therefore change little; the remaining gap is in the structure of the callers
(VP9 `readVP9InterBlockModeInfo` 4.4 %, `readVP9InterModeBlock` 3.5 %, `FindInterMvRefsFieldsIdx`
2.7 %, `DecodeCoefsFastPlaneAfterEOB` 5.8 %; VP8 `ReadVP8MacroblockCoeffs` 9.8 %,
`decodeVP8NonZeroBlockFast` 6.7 %, `FindNearMotionVectors` 5.5 %).

In the per-stage table above, inter prediction and the loop filter make 3.8 of the 4.6 ms per frame (VP9) and 2.2 of the 2.7 ms
(VP8) that separate us from libvpx, so they are the stages the kernels in go-videodsp/kernels are written for.
