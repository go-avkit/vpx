//go:build goexperiment.simd && amd64 && !purego

package pixel

import (
	"bytes"
	"testing"
)

// TestWords4x4WithoutAVX2 checks that the 4x4 predictors stay off the vector
// code when the processor lacks AVX2. The two versions agree on every valid
// input, so the test gives them one they read differently: a selector with its
// high bit set, which the byte shuffle reads as zero and the scalar code as an
// index, and a corner table the scalar code does not use.
func TestWords4x4WithoutAVX2(t *testing.T) {
	enabled, corner := Enabled, tm4Corner
	defer func() { Enabled, tm4Corner = enabled, corner }()

	const lo, hi = 0x8070605040302010, 0x20f0d0b090
	var sel [3][16]byte
	for k := range sel {
		for i := range sel[k] {
			sel[k][i] = 0x80 | byte(i%13)
		}
	}
	for i := range tm4Corner {
		tm4Corner[i] = 0
	}

	for _, tc := range []struct {
		name           string
		scalar, vector func(dst []byte)
	}{
		{"Intra4Words",
			func(dst []byte) { Intra4WordsScalar(dst, 4, lo, hi, &sel) },
			func(dst []byte) { Intra4Words(dst, 4, lo, hi, &sel) }},
		{"TM4Words",
			func(dst []byte) { TM4WordsScalar(dst, 4, lo, hi) },
			func(dst []byte) { TM4Words(dst, 4, lo, hi) }},
	} {
		var want, got [16]byte
		tc.scalar(want[:])
		Enabled = false
		tc.vector(got[:])
		if !bytes.Equal(got[:], want[:]) {
			t.Errorf("%s ran the vector code with Enabled false:\n got %v\nwant %v", tc.name, got, want)
		}
		if !enabled {
			continue
		}
		Enabled = true
		tc.vector(got[:])
		if bytes.Equal(got[:], want[:]) {
			t.Errorf("%s: the input does not tell the vector code from the scalar code", tc.name)
		}
	}
}
