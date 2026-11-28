// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package boolcoder

import "testing"

// refBool is the boolean decoder of RFC 6386 section 7.3, reading zero bytes past the end.
type refBool struct {
	in       []byte
	pos      int
	value    uint32
	rng      uint32
	bitCount int
}

func newRef(in []byte) *refBool {
	r := &refBool{in: in, rng: 255}
	r.value = uint32(r.next())<<8 | uint32(r.next())
	return r
}

func (r *refBool) next() byte {
	if r.pos >= len(r.in) {
		r.pos++
		return 0
	}
	b := r.in[r.pos]
	r.pos++
	return b
}

func (r *refBool) read(prob uint8) uint8 {
	split := 1 + (((r.rng - 1) * uint32(prob)) >> 8)
	big := split << 8
	var ret uint8
	if r.value >= big {
		ret = 1
		r.rng -= split
		r.value -= big
	} else {
		r.rng = split
	}
	for r.rng < 128 {
		r.value <<= 1
		r.rng <<= 1
		if r.bitCount++; r.bitCount == 8 {
			r.bitCount = 0
			r.value |= uint32(r.next())
		}
	}
	return ret
}

// FuzzReadBool reads any bytes with any probabilities, far past the end of the data, and never panics.
// While the reads stay inside the data (a read takes at most 7 bits) it gives the RFC's decoder's bits.
func FuzzReadBool(f *testing.F) {
	f.Add([]byte{0x80, 0x00, 0xff, 0x12, 0x34, 0x56, 0x78, 0x9a}, []byte{128, 1, 255, 0, 64})
	f.Add([]byte{}, []byte{128})
	f.Add([]byte{0xff}, []byte{0, 255})
	f.Fuzz(func(t *testing.T, data, probs []byte) {
		if len(probs) == 0 {
			probs = []byte{128}
		}
		var d Decoder
		if err := d.Init(data); err != nil {
			return
		}
		ref := newRef(data)
		// The RFC's decoder holds value < range<<8, which a first byte of 0xff breaks from the start;
		// such a stream is not one an encoder writes, and only the no-panic half applies to it.
		inside := (len(data) - 4) * 8 / 7
		if len(data) > 0 && data[0] == 0xff {
			inside = 0
		}
		for i := 0; i < 8*len(data)+64; i++ {
			p := probs[i%len(probs)]
			got := d.ReadBool(p)
			if i < inside {
				if want := ref.read(p); got != want {
					t.Fatalf("read %d, prob %d: %d, RFC 6386 says %d", i, p, got, want)
				}
			}
		}
		d.ReadLiteral(7)
		d.ReadBit()
		_ = d.Err()
		_ = d.Corrupted()
	})
}
