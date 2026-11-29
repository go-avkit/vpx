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

Inter prediction and the loop filter make 3.8 of the 4.6 ms per frame (VP9) and 2.2 of the 2.7 ms
(VP8) that separate us from libvpx, so they are the stages the kernels in go-videodsp/kernels are written for.
