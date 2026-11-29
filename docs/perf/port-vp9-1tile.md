### VP9 one tile, go-avkit/vpx v0.1.0 (single thread)

| stage | share |
|---|---|
| bool/tokens | 9.1 % |
| modes/MV | 11.9 % |
| inter prediction | 45.9 % |
| intra | 1.2 % |
| itx | 4.2 % |
| reconstruction add | 0.2 % |
| loop filter | 25.3 % |
| copy/alloc | 1.7 % |
| other | 0.4 % |
| unresolved | 0.1 % |
| total listed | 100.1 % |

Functions at or above 0.5 %:

| share | stage | function |
|---|---|---|
| 20.47 % | inter prediction | `pixel.filterWide8` |
| 11.14 % | inter prediction | `pixel.filterNarrow8` |
| 8.14 % | inter prediction | `vp9/codec.(*VP9Decoder).reconstructVP9InterPredictBlock` |
| 5.58 % | loop filter | `pixel.loopFilter8` |
| 3.80 % | bool/tokens | `vp9/decoder.DecodeCoefsFastPlaneAfterEOB` |
| 2.93 % | modes/MV | `vp9/codec.(*VP9Decoder).readVP9InterBlockModeInfo` |
| 2.58 % | loop filter | `pixel.loopFilterNonFlatBytes` |
| 2.50 % | loop filter | `pixel.loopFilterWide` |
| 2.28 % | inter prediction | `pixel.Filter` |
| 2.26 % | modes/MV | `vp9/codec.(*VP9Decoder).readVP9InterModeBlock` |
| 1.98 % | loop filter | `pixel.LoopFilter` |
| 1.78 % | modes/MV | `vp9/decoder.FindInterMvRefsFieldsIdx` |
| 1.69 % | bool/tokens | `vp9/codec.(*VP9Decoder).readVP9ResidueBlock` |
| 1.61 % | inter prediction | `pixel.narrow8Mode` |
| 1.57 % | modes/MV | `vp9/codec.(*VP9Decoder).storeVP9CurrentFrameMvs` |
| 1.45 % | bool/tokens | `vp9/codec.(*VP9Decoder).readVP9InterResiduePlane` |
| 1.31 % | itx | `vp9/dsp.inverseDCT16AVX2` |
| 1.25 % | copy/alloc | `runtime.memmove` |
| 1.21 % | loop filter | `pixel.loopFilterNonFlat` |
| 1.14 % | itx | `vp9/dsp.idct32Vec` |
| 1.13 % | intra | `vp9/codec.(*VP9Decoder).reconstructVP9IntraPredictTx` |
| 1.05 % | itx | `vp9/dsp.inverseTransformGenericGo` |
| 0.99 % | loop filter | `pixel.storeEdgeTile` |
| 0.85 % | inter prediction | `vp9/dsp.VpxConvolve8WithScratch` |
| 0.83 % | loop filter | `pixel.storeLFByteTileRows[go.shape.[4]uint8]` |
| 0.81 % | loop filter | `pixel.loadLFColumnTile[go.shape.[8]uint8]` |
| 0.76 % | bool/tokens | `vp9/bitstream.(*Reader).Read` |
| 0.76 % | loop filter | `pixel.loopFilterByteWide` |
| 0.70 % | loop filter | `pixel.storeEdgeTile14` |
| 0.66 % | loop filter | `vp9/codec.vp9FilterSelectivelyVertRow2` |
| 0.61 % | modes/MV | `vp9/decoder.readMvComponentFast` |
| 0.60 % | loop filter | `vp9/codec.vp9FilterSelectivelyHoriz` |
| 0.57 % | loop filter | `pixel.loopFilterWide16` |
| 0.51 % | modes/MV | `vp9/codec.(*VP9Decoder).vp9FindInterMvRefs` |
