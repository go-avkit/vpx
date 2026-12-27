# vpx

VP8 and VP9 decoders in pure Go, no cgo. Packages `vp8` and `vp9` decode
packets to planar YUV (VP9 profiles 0 and 1; profiles 2 and 3 return
`vpx.ErrVP9NotImplemented`). The shared `vpx` package holds `Image` and the
error sentinels.

```go
d, err := vp9.New(vp9.Options{MaxWidth: 4096, MaxHeight: 2304, Threads: 4, RowMT: true})
// ...
if err := d.DecodeWithPTS(packet, pts); err == nil {
	if img, ok := d.NextFrame(); ok { /* img is valid until the next decode */ }
}
```

## Frame-size bound

A decoder refuses a frame of more than `Options.MaxPixels` pixels, with
`vpx.ErrFrameTooLarge` (which also satisfies `errors.Is(err, vpx.ErrFrameRejected)`), before it
sizes any buffer: a 16-byte header can otherwise ask for gigabytes. The default, `0`, is
`vpx.DefaultMaxPixels` = 35 651 584 (8192 x 4352), the largest luma picture of VP9 levels 6 to 6.2,
so every level-conformant stream decodes under it. A negative value removes the bound; raise it
for a stream beyond level 6.2. `MaxWidth` and `MaxHeight` still apply.

## Status: v0.1.0 (M0)

This release is a port of the decoder subset of
[govpx](https://github.com/thesyncim/govpx) v0.5.3 (BSD-3-Clause), extracted by
`tools/portgovpx` (a per-declaration closure of the decoder, written in Go with a
test), so that every later change is made here and measured against libvpx.
The design is in [docs/design/vpx-decoder.md](docs/design/vpx-decoder.md).

At M0 the decoded picture is `vpx.Image`, a view of the decoder's buffers; the
design's `Picture` type replaces it later. The package has no extra behaviour
over govpx v0.5.3: the same 376 libvpx test vectors decode to the same md5 of
every picture, with 0 and with 4 threads.

Changes from govpx v0.5.3 (each is also noted in the file): `internal/vpx/buffers/aligned.go`
rounds up to a power of two with `math/bits`, because govpx's `v >> 32` does not compile
for 32-bit targets.

Since v0.3.0 the amd64 hot loops come from
[go-videodsp/kernels](https://github.com/go-videodsp/kernels) (AVX2, chosen at run time by
`cpu.HasAVX2`, the previous code as the fallback): the VP9 loop filters (whole row loops in one call,
falling back to the per-edge loop when the kernel declines) and 8-tap convolutions, and
since v0.5.0 the VP8 loop filters (the normal filter by macroblock rows in one call since v0.5.28)
and six-tap/bilinear predictors (a six-tap macroblock with one motion vector in one call since
v0.5.29). Since v0.5.30 VP8 intra macroblocks away from the frame's edges are predicted straight
from the frame, without first copying their borders. Since v0.5.33 the candidate motion vectors of a
VP8 macroblock are worked out only when its mode needs them. On a Ryzen 9 7950X, one core, crowd_run 1080p,
v0.5.0 decoded VP8 in 3437 µs per frame against 4942 for v0.4.0 (1.44x); later gains are in the
table of [docs/perf/speed-log.md](docs/perf/speed-log.md).

## Tests

- `LIBVPX_VECTORS_DIR=DIR go test ./...` decodes libvpx's 376 decoder vectors and
  compares every picture's md5 with libvpx's. `go run ./tools/vpxfetch
  --manifests testdata/libvpx --dir DIR` (a module of its own, in `tools/`)
  downloads them. Without the variable the vector tests are skipped and say so.
- Fuzz targets with committed corpora: `FuzzReadBool` (the boolean decoder against
  RFC 6386, far past the end of the data), `FuzzVP8Decode` and `FuzzVP9Decode`
  (any two packets; the size cap bounds allocation).
- The ported tree (`internal/`) is not held to the 100 % coverage gate of the
  sibling repositories: it is measured by the vectors. Hand-written code is.

## Licences

BSD-3-Clause, see `LICENSE`. Derived files cite their govpx path
(`third_party/govpx/`), and where govpx cites a libvpx source file, that file's
licence and patent grant are in `third_party/libvpx/`. The AV1-derived SIMD
kernels carry goav1's licence in `third_party/goav1/` and the AOM patent grant is
`PATENTS`.
