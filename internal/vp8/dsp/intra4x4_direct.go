package dsp

import (
	"encoding/binary"

	"github.com/go-avkit/vpx/internal/pixel"
	"github.com/go-avkit/vpx/internal/vp8/common"
)

// intra4Taps is intra4Selectors with the two equal indices of each sample
// folded into one centre tap: {p, q, m} for (p + 2*m + q + 2) >> 2.
var intra4Taps = foldIntra4Selectors(&intra4Selectors)

func foldIntra4Selectors(from *[8][4][16]byte) (to [8][3][16]byte) {
	for mode := range from {
		s, d := &from[mode], &to[mode]
		for i := range 16 {
			// The indices of a sample are sorted by border position, so equal
			// ones are neighbours.
			a, b, c, e := s[0][i], s[1][i], s[2][i], s[3][i]
			switch {
			case a == b:
				d[0][i], d[1][i], d[2][i] = c, e, a
			case b == c:
				d[0][i], d[1][i], d[2][i] = a, e, b
			default:
				d[0][i], d[1][i], d[2][i] = a, b, c
			}
		}
	}
	return to
}

// Intra4x4Edge predicts one 4x4 luma block from its border held in words:
// above is the eight samples above and above right, left the four samples to
// the left from top to bottom, both little endian. It reports false, and
// writes nothing, for a mode that is not a 4x4 mode.
func Intra4x4Edge(dst []byte, stride int, mode common.BPredictionMode, above uint64, left uint32, corner byte) bool {
	switch {
	case mode == common.BDCPred:
		const lanes = 0x00ff00ff00ff00ff
		x := above&0xffffffff | uint64(left)<<32
		sum := (x&lanes + x>>8&lanes) * 0x0001000100010001 >> 48
		dc := uint32((sum+4)>>3) * 0x01010101
		binary.LittleEndian.PutUint32(dst, dc)
		binary.LittleEndian.PutUint32(dst[stride:], dc)
		binary.LittleEndian.PutUint32(dst[2*stride:], dc)
		binary.LittleEndian.PutUint32(dst[3*stride:], dc)
	case mode == common.BTMPred:
		pixel.TM4Words(dst, stride, above, uint64(left)|uint64(corner)<<32)
	case mode >= common.BVEPred && mode <= common.BHUPred:
		pixel.Intra4Words(dst, stride, above, uint64(left)|uint64(corner)<<32, &intra4Taps[mode-common.BVEPred])
	default:
		return false
	}
	return true
}
