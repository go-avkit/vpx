// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp8/common/enums.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package common

type FrameType uint8

const (
	KeyFrame FrameType = iota
	InterFrame
)

type MBPredictionMode uint8

const (
	DCPred MBPredictionMode = iota
	VPred
	HPred
	TMPred
	BPred
	NearestMV
	NearMV
	ZeroMV
	NewMV
	SplitMV
	MBModeCount
)

type MBLvlFeature uint8

const (
	MBLvlAltQ MBLvlFeature = iota
	MBLvlAltLF
	MBLvlMax
)

type BPredictionMode uint8

const (
	BDCPred BPredictionMode = iota
	BTMPred
	BVEPred
	BHEPred
	BLDPred
	BRDPred
	BVRPred
	BVLPred
	BHDPred
	BHUPred
	Left4x4
	Above4x4
	Zero4x4
	New4x4
	BModeCount
)

type MVReferenceFrame uint8

const (
	IntraFrame MVReferenceFrame = iota
	LastFrame
	GoldenFrame
	AltRefFrame
	MaxRefFrames
)

type TokenPartition uint8

const (
	OnePartition TokenPartition = iota
	TwoPartition
	FourPartition
	EightPartition
)

type ClampType uint8
