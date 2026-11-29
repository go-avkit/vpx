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

## What is not measured: the libvpx column

The design asks for the same table for libvpx, function by function. It could not be produced. The
libvpx 1.14.0 that ffmpeg loads (`libvpx.so.9.0.0`, build-id
`14344138b67ba2a321db9d7933fd5c4a171f8c77`) is stripped, so `perf` shows only addresses. Its debug
symbols come from `debuginfod.ubuntu.com`, whose 6.3 MB download was cut short on every attempt
(from two hosts), and the `ddebs.ubuntu.com` archive does not hold it. Building libvpx from source
with symbols was not done. The `perfgroups` tool reports such addresses under "unresolved" and
never places them in a stage, so a symbolized libvpx report can be fed to the same tool unchanged.
