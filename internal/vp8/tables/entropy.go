// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/tables/entropy.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package tables

const (
	ZeroToken       = 0
	OneToken        = 1
	TwoToken        = 2
	ThreeToken      = 3
	FourToken       = 4
	DCTValCategory1 = 5
	DCTValCategory2 = 6
	DCTValCategory3 = 7
	DCTValCategory4 = 8
	DCTValCategory5 = 9
	DCTValCategory6 = 10
	DCTEOBToken     = 11

	MaxEntropyTokens       = 12
	EntropyNodes           = 11
	ProbUpdateBaselineCost = 7
	MaxProb                = 255
	DCTMaxValue            = 2048
	BlockTypes             = 4
	CoefBands              = 8
	PrevCoefContexts       = 3
)

var BoolNorm = [256]uint8{
	0, 7, 6, 6, 5, 5, 5, 5, 4, 4, 4, 4, 4, 4, 4, 4,
	3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3,
	2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2,
	2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2,
	1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
	1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
	1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
	1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
}

var CoefBandsTable = [16]uint8{
	0, 1, 2, 3, 6, 4, 5, 6,
	6, 6, 6, 6, 6, 6, 6, 7,
}

var DefaultZigZag1D = [16]int16{
	0, 1, 4, 8, 5, 2, 3, 6,
	9, 12, 13, 10, 7, 11, 14, 15,
}

var (
	Cat3Prob = [3]uint8{173, 148, 140}
	Cat4Prob = [4]uint8{176, 155, 140, 135}
	Cat5Prob = [5]uint8{180, 157, 141, 134, 130}
	Cat6Prob = [11]uint8{254, 254, 243, 230, 196, 177, 153, 140, 133, 130, 129}
)
