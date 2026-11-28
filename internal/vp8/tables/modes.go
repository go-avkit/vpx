// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/tables/modes.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package tables

const (
	NumMBSplits   = 4
	SubMVRefCount = 5

	YModeProbCount  = 4
	UVModeProbCount = 3
	BModeProbCount  = 9

	InterModeContextCount = 6
	InterModeContextProbs = 4
)

var DefaultYModeProbs = [YModeProbCount]uint8{112, 86, 140, 37}

var KeyFrameYModeProbs = [YModeProbCount]uint8{145, 156, 163, 128}

var DefaultUVModeProbs = [UVModeProbCount]uint8{162, 101, 204}

var KeyFrameUVModeProbs = [UVModeProbCount]uint8{142, 114, 183}

var DefaultBModeProbs = [BModeProbCount]uint8{120, 90, 79, 133, 87, 85, 80, 111, 151}

var InterModeContexts = [InterModeContextCount][InterModeContextProbs]uint8{
	{7, 1, 1, 143},
	{14, 18, 14, 107},
	{135, 64, 57, 68},
	{60, 56, 128, 65},
	{159, 134, 128, 34},
	{234, 188, 128, 28},
}

var SubMVRefProb3 = [8][3]uint8{
	{147, 136, 18},
	{223, 1, 34},
	{106, 145, 1},
	{208, 1, 1},
	{179, 121, 1},
	{223, 1, 34},
	{179, 121, 1},
	{208, 1, 1},
}

var MBSplitProbs = [NumMBSplits - 1]uint8{110, 111, 150}

var MBSplitOffset = [NumMBSplits][16]uint8{
	{0, 8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 2, 8, 10, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
}

var MBSplitFillCount = [NumMBSplits]uint8{8, 8, 4, 1}

var MBSplitFillOffset = [NumMBSplits][16]uint8{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	{0, 1, 4, 5, 8, 9, 12, 13, 2, 3, 6, 7, 10, 11, 14, 15},
	{0, 1, 4, 5, 2, 3, 6, 7, 8, 9, 12, 13, 10, 11, 14, 15},
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
}

var BModeTree = [18]int16{
	0, 2,
	-1, 4,
	-2, 6,
	8, 12,
	-3, 10,
	-5, -6,
	-4, 14,
	-7, 16,
	-8, -9,
}

var YModeTree = [8]int16{-0, 2, 4, 6, -1, -2, -3, -4}

var KeyFrameYModeTree = [8]int16{-4, 2, 4, 6, -0, -1, -2, -3}

var UVModeTree = [6]int16{-0, 2, -1, 4, -2, -3}

var SmallMVTree = [14]int16{2, 8, 4, 6, -0, -1, -2, -3, 10, 12, -4, -5, -6, -7}
