// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/decoder/convolve_dispatch.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package decoder

import (
	"github.com/go-avkit/vpx/internal/vp9/dsp"
	"github.com/go-avkit/vpx/internal/vp9/tables"
)

// InterPredictorWithScratch is InterPredictor with caller-owned convolve
// scratch. The scratch is used for 2-D subpel prediction and SIMD compound
// one-axis averaging paths; nil keeps the package-level fallback pool used by
// existing callers.
func InterPredictorWithScratch(
	src []byte, srcStride int, dst []byte, dstStride int,
	subpelX, subpelY int,
	filter *[tables.SubpelShifts][tables.SubpelTaps]int16,
	xStepQ4, yStepQ4, w, h int,
	ref int,
	srcOffset int,
	scratch *dsp.Convolve8Scratch,
) {
	key := ref
	if uint(ref) > 1 {
		panic("govpx/vp9/decoder: invalid inter predictor ref")
	}
	if subpelX != 0 || xStepQ4 != SubpelShifts {
		key |= 4
	}
	if subpelY != 0 || yStepQ4 != SubpelShifts {
		key |= 2
	}

	switch key {
	case 0:
		dsp.VpxConvolveCopy(src, srcStride, dst, dstStride, w, h, srcOffset)
	case 1:
		dsp.VpxConvolveAvg(src, srcStride, dst, dstStride, w, h, srcOffset)
	case 2:
		dsp.VpxConvolve8Vert(src, srcStride, dst, dstStride, filter,
			subpelX, xStepQ4, subpelY, yStepQ4, w, h, srcOffset)
	case 3:
		if scratch != nil {
			dsp.VpxConvolve8AvgVertWithScratch(src, srcStride, dst, dstStride,
				filter, subpelX, xStepQ4, subpelY, yStepQ4, w, h, srcOffset, scratch)
			return
		}
		dsp.VpxConvolve8AvgVert(src, srcStride, dst, dstStride, filter,
			subpelX, xStepQ4, subpelY, yStepQ4, w, h, srcOffset)
	case 4:
		dsp.VpxConvolve8Horiz(src, srcStride, dst, dstStride, filter,
			subpelX, xStepQ4, subpelY, yStepQ4, w, h, srcOffset)
	case 5:
		if scratch != nil {
			dsp.VpxConvolve8AvgHorizWithScratch(src, srcStride, dst, dstStride,
				filter, subpelX, xStepQ4, subpelY, yStepQ4, w, h, srcOffset, scratch)
			return
		}
		dsp.VpxConvolve8AvgHoriz(src, srcStride, dst, dstStride, filter,
			subpelX, xStepQ4, subpelY, yStepQ4, w, h, srcOffset)
	case 6:
		dsp.VpxConvolve8WithScratch(src, srcStride, dst, dstStride, filter,
			subpelX, xStepQ4, subpelY, yStepQ4, w, h, srcOffset, scratch)
	case 7:
		dsp.VpxConvolve8AvgWithScratch(src, srcStride, dst, dstStride, filter,
			subpelX, xStepQ4, subpelY, yStepQ4, w, h, srcOffset, scratch)
	}
}
