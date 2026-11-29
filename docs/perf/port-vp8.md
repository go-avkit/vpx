### VP8, go-avkit/vpx v0.1.0 (single thread)

| stage | share |
|---|---|
| bool/tokens | 13.6 % |
| modes/MV | 6.4 % |
| inter prediction | 33.3 % |
| intra | 3.1 % |
| itx | 2.6 % |
| reconstruction add | 1.5 % |
| loop filter | 34.3 % |
| copy/alloc | 3.1 % |
| other | 2.1 % |
| unresolved | 0.1 % |
| total listed | 100.0 % |

Functions at or above 0.5 %:

| share | stage | function |
|---|---|---|
| 14.67 % | inter prediction | `pixel.filterSixNarrow8` |
| 7.54 % | loop filter | `pixel.loopFilterMacroInternalFusedVertical` |
| 6.59 % | bool/tokens | `vp8/boolcoder.(*Decoder).ReadVP8MacroblockCoeffs` |
| 5.41 % | inter prediction | `pixel.filterVerticalSix8` |
| 4.77 % | bool/tokens | `vp8/boolcoder.decodeVP8NonZeroBlockFast` |
| 4.21 % | loop filter | `pixel.loadLFColumnTile[go.shape.[8]uint8]` |
| 3.54 % | modes/MV | `vp8/decoder.FindNearMotionVectors` |
| 3.40 % | loop filter | `pixel.loadLFUVColumns` |
| 3.16 % | loop filter | `pixel.loopFilterUVBytes` |
| 2.78 % | inter prediction | `vp8/dsp.sixTapPredictGo` |
| 2.44 % | loop filter | `vp8/decoder.applyNormalLoopFilterMB` |
| 2.26 % | inter prediction | `pixel.Filter` |
| 2.09 % | loop filter | `pixel.loopFilterMacroInternalFusedHorizontal` |
| 2.00 % | loop filter | `pixel.storeLFByteTileRows[go.shape.[6]uint8]` |
| 1.86 % | loop filter | `pixel.transposeBytes8` |
| 1.56 % | modes/MV | `vp8/boolcoder.(*Decoder).ReadVP8MVComponent` |
| 1.52 % | copy/alloc | `runtime.memmove` |
| 1.48 % | inter prediction | `vp8/decoder.reconstructInterFrameGridRow` |
| 1.46 % | inter prediction | `pixel.filterFourNarrow8` |
| 1.38 % | inter prediction | `vp8/decoder.reconstructWholeMVInterMacroblockFast` |
| 1.12 % | loop filter | `pixel.loopFilterByteWide` |
| 1.06 % | loop filter | `pixel.LoopFilterUV8` |
| 1.04 % | inter prediction | `pixel.filterVerticalFour8` |
| 0.95 % | bool/tokens | `vp8/boolcoder.(*Decoder).ReadBool` |
| 0.87 % | loop filter | `pixel.loadLFColumns[go.shape.[8]uint8]` |
| 0.82 % | loop filter | `pixel.loopFilterBytes` |
| 0.78 % | intra | `vp8/decoder.BuildIntraPredictorRefs` |
| 0.76 % | intra | `vp8/decoder.buildLeft` |
| 0.72 % | inter prediction | `vp8/decoder.decodeInterMacroblockAt` |
| 0.68 % | reconstruction add | `pixel.DCPairInPlaceInt32Native` |
| 0.66 % | inter prediction | `vp8/dsp.SixTapPredict16x16` |
| 0.65 % | reconstruction add | `pixel.AddConstant` |
| 0.64 % | loop filter | `pixel.loopFilterWide` |
| 0.57 % | modes/MV | `vp8/boolcoder.(*Decoder).ReadVP8InterRefFrame` |
| 0.55 % | loop filter | `pixel.storeLFUV` |
| 0.53 % | modes/MV | `vp8/decoder.ReadInterPredictionMode` |
| 0.51 % | itx | `vp8/decoder.dequantIDCTAddLumaBlocks` |
| 0.50 % | bool/tokens | `vp8/boolcoder.(*Decoder).readVP8MacroblockCoeffsSlow` |
