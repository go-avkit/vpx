// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package boolcoder

// The value ReadVP8InterHeader returns.
const (
	InterHeaderRefMask = 3 // the reference frame: 0 intra, 1 last, 2 golden, 3 altref
	InterHeaderMode    = 4 // the first bit of the inter mode: set when it is not ZEROMV
	InterHeaderSkip    = 8 // the macroblock's skip flag
)

// ReadVP8InterHeader decodes what every macroblock of an inter frame starts
// with after its segment number: the skip flag when hasSkip is set, the
// reference frame, and for an inter macroblock the first bit of its mode. That
// bit's probability depends on the neighbours only, not on the reference frame
// just read, so the caller has it beforehand.
//
// The five reads take at most 35 bits, and the last one starts at most 28 bits
// in, so one refill serves them all. Close to the end of the buffer the reads go
// through ReadBool, which refills when it must and no earlier: Err depends on it.
func (d *Decoder) ReadVP8InterHeader(hasSkip bool, probSkip, probIntra, probLast, probGolden, probMode uint8) uint8 {
	buf := d.buf
	pos := d.pos
	if pos > len(buf)-8 {
		return d.readVP8InterHeaderSlow(hasSkip, probSkip, probIntra, probLast, probGolden, probMode)
	}
	value, rng, count := d.value, d.rng, d.count
	if count < 32 {
		value, count, pos = fillBoolFast(buf, pos, value, count)
	}
	var bit, header uint8
	if hasSkip {
		bit, value, rng, count = vp8ReadBoolNoFill(probSkip, value, rng, count)
		header = bit * InterHeaderSkip
	}
	bit, value, rng, count = vp8ReadBoolNoFill(probIntra, value, rng, count)
	if bit != 0 {
		header++
		bit, value, rng, count = vp8ReadBoolNoFill(probLast, value, rng, count)
		if bit != 0 {
			bit, value, rng, count = vp8ReadBoolNoFill(probGolden, value, rng, count)
			header += 1 + bit
		}
		bit, value, rng, count = vp8ReadBoolNoFill(probMode, value, rng, count)
		header += bit * InterHeaderMode
	}
	d.value, d.rng, d.count, d.pos = value, rng, count, pos
	return header
}

func (d *Decoder) readVP8InterHeaderSlow(hasSkip bool, probSkip, probIntra, probLast, probGolden, probMode uint8) uint8 {
	var header uint8
	if hasSkip {
		header = d.ReadBool(probSkip) * InterHeaderSkip
	}
	if d.ReadBool(probIntra) == 0 {
		return header
	}
	header++
	if d.ReadBool(probLast) != 0 {
		header += 1 + d.ReadBool(probGolden)
	}
	return header + d.ReadBool(probMode)*InterHeaderMode
}

// ReadVP8InterModeTail decodes the rest of an inter mode whose first bit said
// it is not ZEROMV: 1 NEARESTMV, 2 NEARMV, 3 NEWMV, 4 SPLITMV, the values
// ReadVP8InterMode gives.
func (d *Decoder) ReadVP8InterModeTail(p1, p2, p3 uint8) uint8 {
	buf := d.buf
	pos := d.pos
	if pos > len(buf)-8 {
		if d.ReadBool(p1) == 0 {
			return 1
		}
		if d.ReadBool(p2) == 0 {
			return 2
		}
		return 3 + d.ReadBool(p3)
	}
	value, rng, count := d.value, d.rng, d.count
	if count < 24 {
		value, count, pos = fillBoolFast(buf, pos, value, count)
	}
	mode := uint8(1)
	bit, value, rng, count := vp8ReadBoolNoFill(p1, value, rng, count)
	if bit != 0 {
		mode = 2
		bit, value, rng, count = vp8ReadBoolNoFill(p2, value, rng, count)
		if bit != 0 {
			bit, value, rng, count = vp8ReadBoolNoFill(p3, value, rng, count)
			mode = 3 + bit
		}
	}
	d.value, d.rng, d.count, d.pos = value, rng, count, pos
	return mode
}
