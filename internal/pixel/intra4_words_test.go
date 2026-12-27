package pixel

import (
	"bytes"
	"math/rand"
	"testing"
)

// TestWords4x4MatchScalar compares the 4x4 predictors taking their border in
// words with their scalar references, on random and on extreme samples, and
// checks that they write nothing outside the block.
func TestWords4x4MatchScalar(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	sample := func(i int) uint64 {
		if i%2 == 0 {
			return uint64(r.Intn(2) * 255)
		}
		return uint64(r.Intn(256))
	}
	for i := range 20000 {
		var lo, hi uint64
		for b := range 8 {
			lo |= sample(i) << (8 * b)
			hi |= sample(i) << (8 * b)
		}
		var sel [3][16]byte
		for k := range sel {
			for j := range sel[k] {
				sel[k][j] = byte(r.Intn(13))
			}
		}
		stride := 4 + r.Intn(20)
		want := make([]byte, 3*stride+4)
		r.Read(want)
		got := bytes.Clone(want)
		if i%4 < 2 {
			Intra4WordsScalar(want, stride, lo, hi, &sel)
			Intra4Words(got, stride, lo, hi, &sel)
		} else {
			TM4WordsScalar(want, stride, lo, hi)
			TM4Words(got, stride, lo, hi)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("case %d stride %d lo %#x hi %#x sel %v:\n got %v\nwant %v", i, stride, lo, hi, sel, got, want)
		}
	}
}
