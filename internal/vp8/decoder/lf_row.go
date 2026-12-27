package decoder

import (
	"github.com/go-avkit/vpx/internal/vp8/common"
	"github.com/go-videodsp/kernels/lf"
)

// lfRowBlock is the number of macroblocks handed to one lf.VP8FilterRow call:
// a 1920-pixel row in one call, wider rows in several.
const lfRowBlock = 128

// lfRowUsable reports whether filterNormalRow may replace the per-macroblock
// loop: the AVX2 kernels run, and one stride describes both chroma planes.
func lfRowUsable(img *common.Image) bool {
	return lfKernels && img.UStride == img.VStride
}

// filterNormalRow applies the normal loop filter to one macroblock row, as
// vp8_loop_filter_row_normal of libvpx does. Its result is that of
// applyNormalLoopFilterMB on each macroblock in turn; only the way the edges
// are described to the kernels differs.
//
// With check set, a mode outside the tables stops the row with
// ErrLoopFilterBufferTooSmall once the macroblocks before it are filtered, as
// applyNormalLoopFilterRow does.
func filterNormalRow(img *common.Image, row, cols int, modes []MacroblockMode, frameType common.FrameType, lfi *common.LoopFilterInfo, check bool) error {
	yRow := row * 16 * img.YStride
	uRow := row * 8 * img.UStride
	vRow := row * 8 * img.VStride
	hev := &lfi.HEVThreshLUT[frameType]
	outer := lf.VP8Edges(0)
	if row > 0 {
		outer = lf.VP8Top
	}

	var mbs [lfRowBlock]lf.VP8MBFilter
	for first := 0; first < cols; first += lfRowBlock {
		n := min(cols-first, lfRowBlock)
		var err error
		for i := range n {
			mode := &modes[row*cols+first+i]
			if check && !validLoopFilterMode(mode) {
				n, err = i, ErrLoopFilterBufferTooSmall
				break
			}
			level := lfi.Level[mode.SegmentID][mode.RefFrame][lfi.ModeLFLUT[mode.Mode]]
			if level == 0 {
				mbs[i] = lf.VP8MBFilter{}
				continue
			}
			edges := outer
			if first+i > 0 {
				edges |= lf.VP8Left
			}
			if !loopFilterSkipsInnerEdges(mode) {
				edges |= lf.VP8Inner
			}
			mbs[i] = lf.VP8MBFilter{
				MBLimit: lfi.MBLimit[level],
				BLimit:  lfi.BLimit[level],
				Limit:   lfi.Limit[level],
				Thresh:  lfi.HEVThresh[hev[level]],
				Edges:   edges,
			}
		}
		lf.VP8FilterRow(img.Y, img.U, img.V, yRow+first*16, uRow+first*8, vRow+first*8, img.YStride, img.UStride, mbs[:n])
		if err != nil {
			return err
		}
	}
	return nil
}
