// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package boolcoder

import (
	"math/rand/v2"
	"testing"
)

// slowInterModeTail is ReadVP8InterModeTail with one ReadBool per bit.
func slowInterModeTail(d *Decoder, p1, p2, p3 uint8) uint8 {
	if d.ReadBool(p1) == 0 {
		return 1
	}
	if d.ReadBool(p2) == 0 {
		return 2
	}
	return 3 + d.ReadBool(p3)
}

// checkInterMode reads data to its end and beyond with the two calls for an
// inter macroblock and with ReadBool alone, and reports the first difference in
// what they give or in Err. ops chooses the probabilities and what is read
// between the calls. seen counts the values that the calls gave.
func checkInterMode(t *testing.T, data, ops []byte, seen *[2][16]int) {
	t.Helper()
	defer failOnPanic(t)
	var got, want Decoder
	if err := got.Init(data); err != nil {
		return
	}
	want = got
	at := 0
	op := func() uint8 {
		at++
		return ops[at%len(ops)] + uint8(at/len(ops))
	}
	for step := 0; step < 8*len(data)+16; step++ {
		var g, w uint8
		switch kind := op() % 8; {
		case kind < 3:
			skip, a, b, c, d, e := op()&1 != 0, op(), op(), op(), op(), op()
			g = got.ReadVP8InterHeader(skip, a, b, c, d, e)
			w = want.readVP8InterHeaderSlow(skip, a, b, c, d, e)
			seen[0][g&15]++
		case kind < 6:
			a, b, c := op(), op(), op()
			g = got.ReadVP8InterModeTail(a, b, c)
			w = slowInterModeTail(&want, a, b, c)
			seen[1][g&15]++
		default:
			p := op()
			g, w = got.ReadBool(p), want.ReadBool(p)
		}
		if g != w {
			t.Fatalf("%d bytes, step %d: %d, one bit at a time %d", len(data), step, g, w)
		}
		if (got.Err() == nil) != (want.Err() == nil) {
			t.Fatalf("%d bytes, step %d: Err %v, one bit at a time %v", len(data), step, got.Err(), want.Err())
		}
	}
	// The probabilities above can use very few bits: go on to the end with
	// reads of about one bit each.
	for i := range 8*len(data) + 64 {
		if g, w := got.ReadBool(128), want.ReadBool(128); g != w {
			t.Fatalf("%d bytes, bit %d after the calls: %d, want %d", len(data), i, g, w)
		}
		if (got.Err() == nil) != (want.Err() == nil) {
			t.Fatalf("%d bytes, bit %d after the calls: Err %v, want %v", len(data), i, got.Err(), want.Err())
		}
	}
}

func TestInterModeReadsWhatReadBoolReads(t *testing.T) {
	rng := rand.New(rand.NewPCG(8, 27))
	var seen [2][16]int
	for round := range 4000 {
		data := make([]byte, 1+round%80)
		ops := make([]byte, 1+rng.IntN(60))
		for i := range data {
			data[i] = byte(rng.Uint32())
		}
		for i := range ops {
			ops[i] = byte(rng.Uint32())
		}
		checkInterMode(t, data, ops, &seen)
	}
	// Both skip values with each reference frame, and each inter one with
	// both values of the first mode bit.
	for _, v := range []int{0, 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15} {
		if seen[0][v] == 0 {
			t.Errorf("no header gave %d", v)
		}
	}
	for v := 1; v <= 4; v++ {
		if seen[1][v] == 0 {
			t.Errorf("no mode gave %d", v)
		}
	}
}

// TestInterHeaderValues reads one header whose bits are all known: a
// probability of 255 on zero bytes gives 0, and one of 0 on 0xfe bytes gives 1.
func TestInterHeaderValues(t *testing.T) {
	ones := make([]byte, 32)
	for i := range ones {
		ones[i] = 0xfe
	}
	var d Decoder
	if err := d.Init(make([]byte, 32)); err != nil {
		t.Fatal(err)
	}
	if got := d.ReadVP8InterHeader(true, 255, 255, 255, 255, 255); got != 0 {
		t.Errorf("zero bits: %d", got)
	}
	if err := d.Init(ones); err != nil {
		t.Fatal(err)
	}
	if got := d.ReadVP8InterHeader(true, 1, 1, 1, 1, 1); got != InterHeaderSkip|InterHeaderMode|3 {
		t.Errorf("one bits: %d", got)
	}
}

// failOnPanic, deferred, turns a read past the buffer into a test failure.
func failOnPanic(t *testing.T) {
	t.Helper()
	if r := recover(); r != nil {
		t.Errorf("panic: %v", r)
	}
}

// TestInterModeRefill calls the two reads with every number of bits left in the
// register, far from the end of the buffer and on both sides of the last
// position from which eight bytes can be loaded. Away from the end a call loads
// bytes when the register is below its limit, and only then.
func TestInterModeRefill(t *testing.T) {
	rng := rand.New(rand.NewPCG(27, 12))
	calls := []struct {
		name  string
		limit int
		fast  func(d *Decoder, p [5]uint8) uint8
		slow  func(d *Decoder, p [5]uint8) uint8
	}{
		{"header", 32,
			func(d *Decoder, p [5]uint8) uint8 {
				return d.ReadVP8InterHeader(true, p[0], p[1], p[2], p[3], p[4])
			},
			func(d *Decoder, p [5]uint8) uint8 {
				return d.readVP8InterHeaderSlow(true, p[0], p[1], p[2], p[3], p[4])
			}},
		{"tail", 24,
			func(d *Decoder, p [5]uint8) uint8 { return d.ReadVP8InterModeTail(p[0], p[1], p[2]) },
			func(d *Decoder, p [5]uint8) uint8 { return slowInterModeTail(d, p[0], p[1], p[2]) }},
	}
	for _, call := range calls {
		for _, left := range []int{40, 9, 8, 7, 1, 0} {
			for round := range 64 * 300 {
				// Any register is one that reads can leave when its range is
				// 128 to 255, its first byte is below the range, and it holds
				// count+8 bits with zeros after them.
				count := round%64 - 7
				data := make([]byte, left)
				for i := range data {
					data[i] = byte(rng.Uint32())
				}
				got := Decoder{buf: data, count: count, rng: 128 + rng.Uint32N(128)}
				got.value = uint64(rng.Uint32N(got.rng))<<56 | rng.Uint64()>>8
				got.value &= ^uint64(0) << (56 - count)
				var p [5]uint8
				for i := range p {
					p[i] = uint8(rng.Uint32())
				}
				pos, want := got.pos, got
				func() {
					defer failOnPanic(t)
					if g, w := call.fast(&got, p), call.slow(&want, p); g != w {
						t.Errorf("%s, %d bits in the register, %d bytes left: %d, want %d", call.name, count, left, g, w)
					}
				}()
				if loaded := got.pos != pos; left >= 8 && loaded != (count < call.limit) {
					t.Errorf("%s, %d bits in the register, %d bytes left: loaded is %v", call.name, count, left, loaded)
				}
				for i := range 8*left + 80 {
					if g, w := got.ReadBool(128), want.ReadBool(128); g != w || (got.Err() == nil) != (want.Err() == nil) {
						t.Errorf("%s, %d bits in the register, %d bytes left, bit %d after: %d, Err %v, want %d, Err %v",
							call.name, count, left, i, g, got.Err(), w, want.Err())
						break
					}
				}
				if t.Failed() {
					return
				}
			}
		}
	}
}

func FuzzInterMode(f *testing.F) {
	f.Add([]byte{0x80, 0x00, 0xff, 0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc}, []byte{128, 1, 255, 0, 64})
	f.Add([]byte{0xff}, []byte{0, 255})
	f.Add(make([]byte, 40), []byte{3, 200, 7})
	f.Fuzz(func(t *testing.T, data, ops []byte) {
		if len(ops) == 0 || len(data) > 4096 {
			return
		}
		var seen [2][16]int
		checkInterMode(t, data, ops, &seen)
	})
}
