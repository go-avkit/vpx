package pixel

import "encoding/binary"

// The 4x4 predictors below take their border as two words, as the frame holds
// it, instead of a [16]byte the caller has to fill first:
//
//	lo  bytes 0-7   the eight samples above and above right, left to right
//	hi  bytes 0-3   the four samples to the left, top to bottom (indices 8-11)
//	    byte  4     the corner (index 12)
//
// The indices are those of Intra4's border.

// Intra4WordsScalar is the reference of Intra4Words: every sample is
// (p + 2*m + q + 2) >> 2 with p, q and m picked by sel[0], sel[1] and sel[2].
func Intra4WordsScalar(dst []byte, ds int, lo, hi uint64, sel *[3][16]byte) {
	var b [16]byte
	binary.LittleEndian.PutUint64(b[:], lo)
	binary.LittleEndian.PutUint64(b[8:], hi)
	for i := range 16 {
		p, q, m := int(b[sel[0][i]&15]), int(b[sel[1][i]&15]), int(b[sel[2][i]&15])
		dst[(i>>2)*ds+i&3] = byte((p + 2*m + q + 2) >> 2)
	}
}

// TM4WordsScalar is the reference of TM4Words: above + left - corner, clamped.
func TM4WordsScalar(dst []byte, ds int, lo, hi uint64) {
	corner := int(hi >> 32 & 255)
	for r := range 4 {
		d := int(hi>>(8*r)&255) - corner
		row := dst[r*ds:][:4]
		for c := range row {
			row[c] = byte(min(max(int(lo>>(8*c)&255)+d, 0), 255))
		}
	}
}
