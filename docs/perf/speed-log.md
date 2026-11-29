# Speed log

Timings: `fractal` (Ryzen 9 7950X), linux/amd64, `GOEXPERIMENT=simd`, one pinned core, load under 3,
interleaved rounds (6) against the previous tag, `BenchmarkDecodeClip` (`bench_test.go`) on the
crowd_run 1080p 300-frame clips, median µs per frame.

| change | VP9 1 tile | VP9 4 tiles | VP8 |
|---|---|---|---|
| v0.1.0 (M0) | 7210 | 7581 | 4969 |
| horizontal 8-tap with VPMADDUBSW (from govpx 43f826d8) | 6944 (1.038x) | 7304 (1.038x) | 4961 (1.002x) |

libvpx single core, same clips (M0 protocol): 2623, 2610, 2427.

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
- Loop filter (K1) and the move of the convolution into `go-videodsp/kernels`.
