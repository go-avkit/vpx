package boolnorm

import "testing"

// TestShift compares every byte with the definition, a shift that brings the top bit to 0x80, and
// checks that the bits above the byte change nothing.
func TestShift(t *testing.T) {
	for x := uint32(0); x < 256; x++ {
		want := uint8(0)
		for want < 8 && (x<<want)&0x80 == 0 {
			want++
		}
		for _, high := range []uint32{0, 0x100, 0xffffff00} {
			if got := Shift(high | x); got != want {
				t.Errorf("Shift(%#x) = %d, want %d", high|x, got, want)
			}
		}
	}
}
