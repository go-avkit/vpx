// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/decoder/refframe.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package decoder

import (
	"github.com/go-avkit/vpx/internal/vp9/bitstream"
	"github.com/go-avkit/vpx/internal/vp9/common"
)

// SegFeatureActive mirrors libvpx's segfeature_active in
// vp9/common/vp9_seg_common.h. Returns true iff segmentation is
// enabled AND the given feature is masked on for that segment.
func SegFeatureActive(seg *SegmentationParams, segID int, feature int) bool {
	if !seg.Enabled {
		return false
	}
	return seg.FeatureMask[segID]&(1<<uint(feature)) != 0
}

// GetSegData mirrors get_segdata in vp9_seg_common.h — the per-segment
// feature value (qindex delta, lf delta, ref frame, etc.).
func GetSegData(seg *SegmentationParams, segID int, feature int) int16 {
	return seg.FeatureData[segID][feature]
}

// ReadSkipWithSeg mirrors read_skip. If SEG_LVL_SKIP is active for
// this segment the per-block bit isn't sent; libvpx returns 1
// unconditionally in that case.
func ReadSkipWithSeg(r *bitstream.Reader, seg *SegmentationParams, segID int,
	fc *FrameContext, above, left *NeighborMi,
) int {
	if SegFeatureActive(seg, segID, SegLvlSkip) {
		return 1
	}
	ctx := GetSkipContext(above, left)
	return int(r.Read(uint32(fc.SkipProbs[ctx])))
}

// DecGetSegmentId mirrors libvpx's dec_get_segment_id — the
// per-block-row minimum over a [yMis × xMis] window of the input
// segment-id map. Returns MaxSegments if the window is empty; libvpx
// asserts < MaxSegments in caller scope.
func DecGetSegmentId(segmentIDs []uint8, miCols, miOffset, xMis, yMis int) int {
	segID := MaxSegments
	for y := range yMis {
		for x := range xMis {
			v := int(segmentIDs[miOffset+y*miCols+x])
			if v < segID {
				segID = v
			}
		}
	}
	return segID
}

// ReadSegmentIDProb mirrors read_segment_id. Same wire format as the
// existing ReadSegmentId, but reads directly out of the seg params
// rather than asking the caller to extract TreeProbs first. Kept as
// a thin wrapper so call sites mirror the C source.
func ReadSegmentIDProb(r *bitstream.Reader, seg *SegmentationParams) int {
	return r.ReadTree(common.SegmentTree[:], seg.TreeProbs[:])
}
