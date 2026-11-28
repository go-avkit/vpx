// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/common/scan.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package common

import (
	"github.com/go-avkit/vpx/internal/vp9/tables"
)

// ScanOrder is the trio of tables that drive coefficient entropy coding
// for a particular (TxSize, TxType) pair. All three slices alias into
// internal/vp9/tables storage; ScanOrder values themselves carry no
// allocation cost at use time.
type ScanOrder struct {
	Scan             []int16
	IScan            []int16
	Neighbors        []int16
	ScanArr          *[1024]int16
	NeighborsArr     *[2048]int16
	ScanNeighborsArr *[2048]int16
	ScanMetaArr      *[1024]uint32
}

func init() {
	initScanOrder := func(txSize TxSize, so *ScanOrder) {
		var sa [1024]int16
		var na [2048]int16
		var sna [2048]int16
		var meta [1024]uint32
		copy(sa[:], so.Scan)
		copy(na[:], so.Neighbors)
		for k, nb := range so.Neighbors {
			if k < len(sna) && int(nb) >= 0 && int(nb) < len(so.IScan) {
				sna[k] = so.IScan[nb] - 1
			}
		}
		bt := tables.CoefbandTrans8x8Plus[:]
		if txSize == Tx4x4 {
			bt = tables.CoefbandTrans4x4[:]
		}
		for c := range 1024 {
			nb0 := uint32(sna[2*c]) & 1023
			nb1 := uint32(sna[2*c+1]) & 1023
			var band uint32
			if c < len(bt) {
				band = uint32(bt[c])
			}
			meta[c] = nb0 | (nb1 << 10) | ((band << 3) << 20)
		}
		so.ScanArr = &sa
		so.NeighborsArr = &na
		so.ScanNeighborsArr = &sna
		so.ScanMetaArr = &meta
	}
	for i := range DefaultScanOrders {
		initScanOrder(TxSize(i), &DefaultScanOrders[i])
	}
	for i := range ScanOrders {
		for j := range ScanOrders[i] {
			initScanOrder(TxSize(i), &ScanOrders[i][j])
		}
	}
}

// DefaultScanOrders is libvpx's vp9_default_scan_orders, indexed by
// TxSize. It is the dispatch table used when the block does not have a
// custom intra-prediction-driven scan.
var DefaultScanOrders = [TxSizes]ScanOrder{
	{Scan: tables.DefaultScan4x4[:], IScan: tables.DefaultIScan4x4[:], Neighbors: tables.DefaultScan4x4Neighbors[:]},
	{Scan: tables.DefaultScan8x8[:], IScan: tables.DefaultIScan8x8[:], Neighbors: tables.DefaultScan8x8Neighbors[:]},
	{Scan: tables.DefaultScan16x16[:], IScan: tables.DefaultIScan16x16[:], Neighbors: tables.DefaultScan16x16Neighbors[:]},
	{Scan: tables.DefaultScan32x32[:], IScan: tables.DefaultIScan32x32[:], Neighbors: tables.DefaultScan32x32Neighbors[:]},
}

// ScanOrders is libvpx's vp9_scan_orders, indexed by [TxSize][TxType].
// 32x32 transforms only run DCT_DCT, so all four TxType entries point at
// the same DCT_DCT scan — matching libvpx's table layout.
var ScanOrders = [TxSizes][TxTypes]ScanOrder{
	{ // Tx4x4
		{Scan: tables.DefaultScan4x4[:], IScan: tables.DefaultIScan4x4[:], Neighbors: tables.DefaultScan4x4Neighbors[:]},
		{Scan: tables.RowScan4x4[:], IScan: tables.RowIScan4x4[:], Neighbors: tables.RowScan4x4Neighbors[:]},
		{Scan: tables.ColScan4x4[:], IScan: tables.ColIScan4x4[:], Neighbors: tables.ColScan4x4Neighbors[:]},
		{Scan: tables.DefaultScan4x4[:], IScan: tables.DefaultIScan4x4[:], Neighbors: tables.DefaultScan4x4Neighbors[:]},
	},
	{ // Tx8x8
		{Scan: tables.DefaultScan8x8[:], IScan: tables.DefaultIScan8x8[:], Neighbors: tables.DefaultScan8x8Neighbors[:]},
		{Scan: tables.RowScan8x8[:], IScan: tables.RowIScan8x8[:], Neighbors: tables.RowScan8x8Neighbors[:]},
		{Scan: tables.ColScan8x8[:], IScan: tables.ColIScan8x8[:], Neighbors: tables.ColScan8x8Neighbors[:]},
		{Scan: tables.DefaultScan8x8[:], IScan: tables.DefaultIScan8x8[:], Neighbors: tables.DefaultScan8x8Neighbors[:]},
	},
	{ // Tx16x16
		{Scan: tables.DefaultScan16x16[:], IScan: tables.DefaultIScan16x16[:], Neighbors: tables.DefaultScan16x16Neighbors[:]},
		{Scan: tables.RowScan16x16[:], IScan: tables.RowIScan16x16[:], Neighbors: tables.RowScan16x16Neighbors[:]},
		{Scan: tables.ColScan16x16[:], IScan: tables.ColIScan16x16[:], Neighbors: tables.ColScan16x16Neighbors[:]},
		{Scan: tables.DefaultScan16x16[:], IScan: tables.DefaultIScan16x16[:], Neighbors: tables.DefaultScan16x16Neighbors[:]},
	},
	{ // Tx32x32 — DCT_DCT only; the row/col rows of the table mirror the default.
		{Scan: tables.DefaultScan32x32[:], IScan: tables.DefaultIScan32x32[:], Neighbors: tables.DefaultScan32x32Neighbors[:]},
		{Scan: tables.DefaultScan32x32[:], IScan: tables.DefaultIScan32x32[:], Neighbors: tables.DefaultScan32x32Neighbors[:]},
		{Scan: tables.DefaultScan32x32[:], IScan: tables.DefaultIScan32x32[:], Neighbors: tables.DefaultScan32x32Neighbors[:]},
		{Scan: tables.DefaultScan32x32[:], IScan: tables.DefaultIScan32x32[:], Neighbors: tables.DefaultScan32x32Neighbors[:]},
	},
}

// IntraModeToTxType mirrors libvpx's intra_mode_to_tx_type_lookup —
// each Y intra mode picks the (vertical, horizontal) ADST/DCT pair
// used for that block's transform + scan. Inter blocks and chroma
// planes always use DCT_DCT; the lossless path is forced to DCT_DCT
// too. Indexed by PredictionMode (DcPred..TmPred = 0..9).
var IntraModeToTxType = [IntraModes]TxType{
	DctDct,   // DC_PRED
	AdstDct,  // V_PRED
	DctAdst,  // H_PRED
	DctDct,   // D45_PRED
	AdstAdst, // D135_PRED
	AdstDct,  // D117_PRED
	DctAdst,  // D153_PRED
	DctAdst,  // D207_PRED
	AdstDct,  // D63_PRED
	AdstAdst, // TM_PRED
}

// GetScanPtr is GetScan without the ScanOrder value copy: it returns a
// pointer into the global scan-order dispatch tables, which are never
// mutated after init. Hot per-transform-block callers use this to avoid
// copying three slice headers per block.
func GetScanPtr(txSize TxSize, planeType int, isInter int, lossless bool,
	yMode PredictionMode,
) *ScanOrder {
	if isInter != 0 || planeType != 0 || lossless {
		return &DefaultScanOrders[txSize]
	}
	return &ScanOrders[txSize][IntraModeToTxType[yMode]]
}
