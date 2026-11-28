// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/decoder/assign_mv.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package decoder

import (
	"github.com/go-avkit/vpx/internal/vp9/bitstream"
	"github.com/go-avkit/vpx/internal/vp9/common"
)

// IsMvValid mirrors libvpx's is_mv_valid. An MV component crosses
// into "corrupt" territory when it touches the saturation bound.
func IsMvValid(mv MV) bool {
	return int(mv.Row) > MvLow && int(mv.Row) < MvUpp &&
		int(mv.Col) > MvLow && int(mv.Col) < MvUpp
}

// CopyMvPair mirrors libvpx's copy_mv_pair memcpy.
func CopyMvPair(dst, src *[2]MV) { *dst = *src }

// ZeroMvPair mirrors libvpx's zero_mv_pair memset.
func ZeroMvPair(dst *[2]MV) { *dst = [2]MV{} }

// AssignMv mirrors libvpx's assign_mv. Writes the final MV pair
// into `mv`, picks based on `mode`, and returns 1 if every decoded
// component lands inside [MvLow+1, MvUpp-1] — matches the libvpx
// validity gate the frame-corrupt path consults.
//
// Inputs:
//   - mode      : decoded inter PREDICTION_MODE (NEARESTMV..NEWMV).
//   - mv        : output pair, 2 slots — both written for compound.
//   - refMv     : per-ref `best_ref_mvs[i]` from the MV-ref search.
//   - nearNearest: the (NEARESTMV/NEARMV) candidate output of the
//     ref-search; libvpx fills it in dec_find_mv_refs.
//   - isCompound: 1 when ref_frame[1] > INTRA_FRAME (i.e. two halves).
//   - allowHp   : frame-level allow-high-precision-MV flag.
//   - r         : boolean range coder; only consumed when mode==NEWMV.
//   - fc        : entropy context (Nmvc carries the MV PMF rows).
func AssignMv(
	mode common.PredictionMode,
	mv, refMv, nearNearest *[2]MV,
	isCompound int,
	allowHp bool,
	r *bitstream.Reader,
	fc *FrameContext,
) int {
	switch mode {
	case common.NewMv:
		ret := 1
		halves := 1 + isCompound
		for i := range halves {
			ReadMv(r, &mv[i], &refMv[i], &fc.Nmvc, allowHp)
			if !IsMvValid(mv[i]) {
				ret = 0
			}
		}
		return ret
	case common.NearMv, common.NearestMv:
		CopyMvPair(mv, nearNearest)
		return 1
	case common.ZeroMv:
		ZeroMvPair(mv)
		return 1
	}
	return 0
}
