//go:build goexperiment.simd && (arm64 || amd64) && !purego

package pixel

import (
	"encoding/binary"
	"simd/archsimd"
)

var (
	tm4Above  = [16]byte{0, 1, 2, 3, 0, 1, 2, 3, 0, 1, 2, 3, 0, 1, 2, 3}
	tm4Left   = [16]byte{8, 8, 8, 8, 9, 9, 9, 9, 10, 10, 10, 10, 11, 11, 11, 11}
	tm4Corner = [16]byte{12, 12, 12, 12, 12, 12, 12, 12, 12, 12, 12, 12, 12, 12, 12, 12}
)

// Intra4Words writes one directional 4x4 prediction. See Intra4WordsScalar for
// the arithmetic, which stays in bytes here: the rounding average of p and q
// less their odd bit is their floor average, and the rounding average of that
// with m is (p + 2*m + q + 2) >> 2.
func Intra4Words(dst []byte, ds int, lo, hi uint64, sel *[3][16]byte) {
	if !Enabled {
		Intra4WordsScalar(dst, ds, lo, hi, sel)
		return
	}
	v := words4(lo, hi)
	p := permute16(v, archsimd.LoadUint8x16Array(&sel[0]))
	q := permute16(v, archsimd.LoadUint8x16Array(&sel[1]))
	m := permute16(v, archsimd.LoadUint8x16Array(&sel[2]))
	floor := p.Average(q).Sub(p.Xor(q).And(archsimd.BroadcastUint8x16(1)))
	store4x4(dst, ds, floor.Average(m))
}

// TM4Words writes one 4x4 TrueMotion prediction. left-corner is applied as two
// saturating steps of which one is always zero, so the sum is clamped once.
func TM4Words(dst []byte, ds int, lo, hi uint64) {
	if !Enabled {
		TM4WordsScalar(dst, ds, lo, hi)
		return
	}
	v := words4(lo, hi)
	a := permute16(v, archsimd.LoadUint8x16Array(&tm4Above))
	l := permute16(v, archsimd.LoadUint8x16Array(&tm4Left))
	t := permute16(v, archsimd.LoadUint8x16Array(&tm4Corner))
	store4x4(dst, ds, a.AddSaturated(l.SubSaturated(t)).SubSaturated(t.SubSaturated(l)))
}

func words4(lo, hi uint64) archsimd.Uint8x16 {
	return archsimd.Uint64x2{}.SetElem(0, lo).SetElem(1, hi).ReshapeToUint8s()
}

func store4x4(dst []byte, ds int, v archsimd.Uint8x16) {
	w := v.ReshapeToUint64s()
	a, b := w.GetElem(0), w.GetElem(1)
	binary.LittleEndian.PutUint32(dst, uint32(a))
	binary.LittleEndian.PutUint32(dst[ds:], uint32(a>>32))
	binary.LittleEndian.PutUint32(dst[2*ds:], uint32(b))
	binary.LittleEndian.PutUint32(dst[3*ds:], uint32(b>>32))
}
