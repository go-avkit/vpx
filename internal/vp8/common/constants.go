// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/common/constants.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package common

const (
	DCPredSimThresh = 0
	DCPredCntThresh = 3

	MBFeatureTreeProbs = 3
	MaxMBSegments      = 4

	MaxRefLFDeltas  = 4
	MaxModeLFDeltas = 4

	SegmentDeltaData = 0
	SegmentAbsData   = 1

	SegmentAltQ  = 0x01
	SegmentAltLF = 0x02
)

const (
	MinQ        = 0
	MaxQ        = 127
	QIndexRange = MaxQ + 1

	NumYV12Buffers = 4
	MaxPartitions  = 9
)
