// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/codec/vp9_encoder_key_modes.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package codec

import (
	"github.com/go-avkit/vpx/internal/vp9/common"
	vp9dec "github.com/go-avkit/vpx/internal/vp9/decoder"
)

func vp9IntraPredictWidth4x4(bsize, planeBsize common.BlockSize,
	pd *vp9dec.MacroblockdPlane,
) int {
	w := int(common.Num4x4BlocksWideLookup[planeBsize])
	if pd == nil || bsize >= common.Block8x8 {
		return w
	}
	sub8W := max(2>>pd.SubsamplingX, 1)
	if sub8W > w {
		return sub8W
	}
	return w
}
