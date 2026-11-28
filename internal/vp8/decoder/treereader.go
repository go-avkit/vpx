// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/decoder/treereader.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package decoder

import (
	"github.com/go-avkit/vpx/internal/vp8/boolcoder"
	"github.com/go-avkit/vpx/internal/vp8/tables"
)

func ReadTree(br *boolcoder.Decoder, tree []int16, probs []uint8) int {
	i := int16(0)
	for {
		prob := probs[i>>1]
		next := tree[i+int16(br.ReadBool(prob))]
		if next <= 0 {
			return int(-next)
		}
		i = next
	}
}

func ReadYMode(br *boolcoder.Decoder, probs []uint8) int {
	return ReadTree(br, tables.YModeTree[:], probs)
}

func ReadKeyFrameYMode(br *boolcoder.Decoder, probs []uint8) int {
	return ReadTree(br, tables.KeyFrameYModeTree[:], probs)
}

func ReadUVMode(br *boolcoder.Decoder, probs []uint8) int {
	return ReadTree(br, tables.UVModeTree[:], probs)
}

func ReadBMode(br *boolcoder.Decoder, probs []uint8) int {
	return ReadTree(br, tables.BModeTree[:], probs)
}
