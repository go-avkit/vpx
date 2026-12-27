//go:build !goexperiment.simd || (!arm64 && !amd64) || purego

package pixel

// Intra4Words writes one directional 4x4 prediction. See Intra4WordsScalar.
func Intra4Words(dst []byte, ds int, lo, hi uint64, sel *[3][16]byte) {
	Intra4WordsScalar(dst, ds, lo, hi, sel)
}

// TM4Words writes one 4x4 TrueMotion prediction. See TM4WordsScalar.
func TM4Words(dst []byte, ds int, lo, hi uint64) { TM4WordsScalar(dst, ds, lo, hi) }
