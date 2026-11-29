# Speed log

Timings: `fractal` (Ryzen 9 7950X), linux/amd64, `GOEXPERIMENT=simd`, one pinned core, load under 3,
interleaved rounds (6) against the previous tag, `BenchmarkDecodeClip` (`bench_test.go`) on the
crowd_run 1080p 300-frame clips, median µs per frame.

| change | VP9 1 tile | VP9 4 tiles | VP8 |
|---|---|---|---|
| v0.1.0 (M0) | 7210 | 7581 | 4969 |
| horizontal 8-tap with VPMADDUBSW (from govpx 43f826d8) | 6944 (1.038x) | 7304 (1.038x) | 4961 (1.002x) |
| VP9 loop filters, AVX2 (`go-videodsp/kernels` v0.22.0: 4, 8 and 16 wide, H and V, Dual edges) | 6090 (1.172x, v0.2.0 7136 in the same run) | 6151 (1.167x, v0.2.0 7180) | not run, VP8 does not use it |

libvpx single core, same clips (M0 protocol): 2623, 2610, 2427.

The loop-filter row was measured at load 2.8 to 3.1 on core 11, six interleaved rounds against a
`v0.2.0` test binary; an earlier run on core 5 at load 3.2 had a noisy v0.2.0 side (7.2 to 14 ms
per frame) and is not used. Kernel speed against the scalar reference, per 16-line edge on Zen 4
(`go-videodsp/kernels` `docs/bench/vp9-lf-zen4-avx2.txt`): H4 8.5x, V4 5.8x, H8 7.7x, V8 5.5x,
H16 7.8x, V16 5.4x. The decoder is still about 2.3 times libvpx's time per frame.

## Tried and not kept

- VP8 six-tap horizontal through the same kernel (taps padded with two zeros): 5131 against
  5295 µs, slower than the existing six-tap kernels, reverted.
- Vertical 8-tap with VPMADDUBSW: needs a byte interleave of two source rows. `simd/archsimd` on
  amd64 (Go 1.27.4) has no byte `InterleaveLo`/`InterleaveHi`, so the interleave costs three
  operations (two shuffles and an or) per half and the kernel does not beat the widening one by
  construction; it needs either an assembly kernel or a byte unpack in archsimd.

## Not done

- F1 (zero-copy hand-out): in this module the decoders already return a view of their frame buffer
  (`Image`), and the copy of `copyVP9ImageToPublic` runs only with `ByteAlignment` or
  post-processing. The copy the design means is made by go-avkit/decode, and the copy/alloc stage
  is 1.7 % (VP9) and 3.1 % (VP8) of the M0 profile, so F1 is worth at most that.
- Loop filter (K1), the parts left: the single-edge `Thr` entry points (`vpxLpf*4/8/16`, one 8-line
  edge) and the high-bit-depth paths still use the scalar or `pixel.LoopFilter` code; the NEON
  kernels are an open issue in `go-videodsp/kernels`. The VP8 filters are untouched.
- The move of the convolution into `go-videodsp/kernels`.
