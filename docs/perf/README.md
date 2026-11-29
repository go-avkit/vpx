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

### Entropy decoding at v0.5.0 (2026-11-29)

Fresh `perf record -F 1999 -g` of the v0.5.0 test binary (`BenchmarkDecodeClip`, core 11, load 1.1,
`GOEXPERIMENT=simd`, Go 1.27.4), classified by `tools/perfgroups`. The stage totals below are the
entropy stages only (bool/tokens plus modes/MV); `perfgroups` does not yet name the
`go-videodsp/kernels` symbols, so its "other" row (26 % VP9, 42 % VP8) holds kernel time and is not
used. libvpx's entropy time is the sum of its self times for `vp9_read_mode_info`, `decode_coefs`,
`read_partition`, `read_mv_component` (VP9) and `vp8_decode_mb_tokens`, `GetCoeffs`,
`decode_mode_mvs`, `read_mvcomponent` (VP8).

| | VP9 1 tile ours | VP9 libvpx | VP8 ours | VP8 libvpx |
|---|---|---|---|---|
| bool/tokens | 13.6 % | 10.6 % (`decode_coefs`) | 19.9 % | 23.3 % |
| modes/MV | 17.6 % | 22.4 % | 9.1 % | 12.0 % |
| entropy, share of the frame | 31.2 % | 33.0 % | 29.0 % | 35.3 % |
| entropy, µs per frame | 1664 | 874 | 997 | 805 |
| frame, µs | 5332 | 2648 | 3437 | 2281 |

So entropy decoding is 0.8 ms of the 2.7 ms VP9 gap and 0.2 ms of the 1.2 ms VP8 gap; the rest is
pixel work. Both bool readers were already wide: `vp9/bitstream.Reader` and `vp8/boolcoder.Decoder`
keep a 64-bit window, refill up to eight bytes with one big-endian load, take the renormalisation
shift from `bits.LeadingZeros8`, and the coefficient loops run on a register-local copy
(`ReaderState`, `vp8ReadBoolNoFill`). `Read` and `ReadBit` have no bounds check
(`-d=ssa/check_bce`) and cost 160 to 200 against the inliner's budget of 80
(`-gcflags=-m=2`), so they are calls; they are 1.5 % of VP9 time. A new reader would
therefore change little; the remaining gap is in the structure of the callers
(VP9 `readVP9InterBlockModeInfo` 4.4 %, `readVP9InterModeBlock` 3.5 %, `FindInterMvRefsFieldsIdx`
2.7 %, `DecodeCoefsFastPlaneAfterEOB` 5.8 %; VP8 `ReadVP8MacroblockCoeffs` 9.8 %,
`decodeVP8NonZeroBlockFast` 6.7 %, `FindNearMotionVectors` 5.5 %).

In the per-stage table above, inter prediction and the loop filter make 3.8 of the 4.6 ms per frame (VP9) and 2.2 of the 2.7 ms
(VP8) that separate us from libvpx, so they are the stages the kernels in go-videodsp/kernels are written for.
