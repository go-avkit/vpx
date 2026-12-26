// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package codec

import (
	"bytes"
	"math"
	"math/rand"
	"slices"
	"testing"

	"github.com/go-avkit/vpx/internal/vp9/common"
	vp9dec "github.com/go-avkit/vpx/internal/vp9/decoder"
	"github.com/go-avkit/vpx/internal/vp9/tables"
)

// A caller's reference may end at the last visible sample of each plane, without the padding of its
// last row. Blocks of the last mode-info row have the pixels of libvpx all the same, through the
// whole-block path, the loop over the planes of one reference (unequal chroma strides) and the loop
// of two references.
func TestSetReferenceFramePredictsTheLastRow(t *testing.T) {
	const w = 128
	rng := rand.New(rand.NewSource(55))
	for _, h := range []int{96, 97, 98, 99, 104} {
		for n := range 120 {
			b := newBlock420(rng, w, h)
			b.bsize = common.Block8x8
			b.miRow, b.miCol = (h-1)>>3, rng.Intn(w/8)
			b.d.lifecycle, b.d.width, b.d.height = vp9DecoderActive, w, h
			src := [2]Image{b.ref.img, newBlock420(rng, w, h).ref.img}
			if n%3 == 1 { // unequal chroma strides
				src[0].VStride += 3
				src[0].V = make([]byte, ((h+1)/2-1)*src[0].VStride+w/2)
				rng.Read(src[0].V)
			}
			refs := 1 + b2i(n%3 == 2)
			for i, ref := range []ReferenceFrame{ReferenceLast, ReferenceGolden}[:refs] {
				if err := b.d.SetReferenceFrame(ref, src[i]); err != nil {
					t.Fatal(err)
				}
			}
			b.mi.SbType, b.mi.Mode = b.bsize, common.NewMv
			b.mi.InterpFilter = uint8(rng.Intn(3))
			b.mi.RefFrame = [2]int8{vp9dec.LastFrame, vp9dec.NoRefFrame}
			b.mi.Mv[0] = vp9dec.MV{Row: int16(-rng.Intn(48 * 8)), Col: int16(rng.Intn(129) - 64)}
			if n < 3 {
				b.mi.Mv[0] = vp9dec.MV{Row: -48*8 + 5, Col: 11}
			}
			if refs == 2 {
				b.mi.RefFrame[1] = vp9dec.GoldenFrame
				b.mi.Mv[1] = vp9dec.MV{Row: int16(rng.Intn(129) - 64), Col: int16(rng.Intn(129) - 64)}
			}
			hdr := &vp9dec.UncompressedHeader{Width: w, Height: uint32(h)}
			hdr.InterRef.RefIndex = [3]uint8{vp9LastRefSlot, vp9GoldenRefSlot, vp9AltRefSlot}
			if !b.d.reconstructVP9InterPredictBlock(hdr, b.mi, b.miRow, b.miCol, b.bsize) || b.d.unsupportedReconstruct {
				t.Fatalf("h=%d: the block was refused: %+v", h, b.mi)
			}

			out := b.output()
			for p := range 3 {
				ss := min(p, 1)
				pw, ph := (w+ss)>>ss, (h+ss)>>ss
				x0, y0, size := b.miCol*8>>ss, b.miRow*8>>ss, 8>>ss
				want := make([]byte, size*size)
				for i := range refs {
					plane, stride := vp9ReferencePlane(&vp9ReferenceFrame{img: src[i], valid: true}, p)
					lvDecBuildInterPredictors(newLVPlane(blockOf(plane, stride, 0, 0, pw, ph), pw, ph),
						x0, y0, size, size, int(b.mi.Mv[i].Row), int(b.mi.Mv[i].Col), ss, ss,
						tables.FilterKernels[b.mi.InterpFilter], want, size, i == 1)
				}
				outStride := w >> ss
				rows := min(size, ph-y0)
				if got := blockOf(out[p], outStride, x0, y0, size, rows); !bytes.Equal(got, want[:size*rows]) {
					t.Fatalf("h=%d case %d plane %d differs from libvpx: %+v\n got %d\nwant %d", h, n%3, p, b.mi, got, want[:size*rows])
				}
			}
		}
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// highBDReference is a 4:2:0 image whose planes end at the last visible sample.
func highBDReference(rng *rand.Rand, w, h, stride int, bitDepth uint8) Image {
	uvW, uvH, uvStride := (w+1)/2, (h+1)/2, (stride+1)/2
	plane := func(n int) []uint16 {
		s := make([]uint16, n)
		for i := range s {
			s[i] = uint16(rng.Intn(1 << bitDepth))
		}
		return s
	}
	return Image{Width: w, Height: h, BitDepth: bitDepth,
		YStride: stride, UStride: uvStride, VStride: uvStride,
		Y16: plane((h-1)*stride + w), U16: plane((uvH-1)*uvStride + uvW), V16: plane((uvH-1)*uvStride + uvW)}
}

// A 10-bit or 12-bit reference is one a stream of the same depth, and of that depth only, predicts
// from, down to its last row.
func TestSetReferenceFrameHighBitDepth(t *testing.T) {
	const w, h = 64, 57 // one luma row in the last mode-info row
	for _, bitDepth := range []uint8{uint8(vp9dec.Bits10), uint8(vp9dec.Bits12)} {
		d, err := NewVP9Decoder(VP9DecoderOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if err := d.prepareVP9OutputFrameFormat(w, h, 1, 1, bitDepth); err != nil {
			t.Fatal(err)
		}
		d.lifecycle, d.width, d.height = vp9DecoderActive, w, h
		for p := 1; p < 3; p++ {
			d.planes[p].SubsamplingX, d.planes[p].SubsamplingY = 1, 1
		}
		src := highBDReference(rand.New(rand.NewSource(10)), w, h, w+6, bitDepth)
		if err := d.SetReferenceFrame(ReferenceLast, src); err != nil {
			t.Fatal(err)
		}

		hdr := &vp9dec.UncompressedHeader{Width: w, Height: h}
		hdr.BitDepthColor.SubsamplingX, hdr.BitDepthColor.SubsamplingY = 1, 1
		for _, depth := range []uint8{uint8(vp9dec.Bits8), uint8(vp9dec.Bits10), uint8(vp9dec.Bits12)} {
			hdr.BitDepthColor.BitDepth = depth
			if got := vp9RefMatchesHeaderFormat(&d.refFrames[vp9LastRefSlot], hdr); got != (depth == bitDepth) {
				t.Errorf("a %d-bit reference matches a %d-bit header: %v", bitDepth, depth, got)
			}
		}

		hdr.BitDepthColor.BitDepth = bitDepth
		mi := &vp9dec.NeighborMi{SbType: common.Block8x8, Mode: common.NewMv}
		mi.RefFrame = [2]int8{vp9dec.LastFrame, vp9dec.NoRefFrame}
		const miRow, miCol = 7, 3
		if !d.reconstructVP9InterPredictBlockHighBD(hdr, mi, miRow, miCol, common.Block8x8) || d.unsupportedReconstruct {
			t.Fatalf("the %d-bit block was refused", bitDepth)
		}
		for p, want := range [][]uint16{src.Y16[56*src.YStride+24:][:8], src.U16[28*src.UStride+12:][:4], src.V16[28*src.VStride+12:][:4]} {
			out, stride := d.vp9OutputPlane16(p)
			ss := min(p, 1)
			if got := out[(56>>ss)*stride+24>>ss:][:8>>ss]; !slices.Equal(got, want) {
				t.Errorf("%d-bit plane %d: the last row is %d, want %d", bitDepth, p, got, want)
			}
		}
	}
}

// The stored reference holds the visible samples and nothing else: neither the caller's padding,
// whatever its stride, nor the caller's memory.
func TestReferenceStoreKeepsVisibleSamplesOnly(t *testing.T) {
	const w, h = 5, 3
	rng := rand.New(rand.NewSource(3))
	for _, sub := range []ChromaSubsampling{Subsampling420, Subsampling422, Subsampling440, Subsampling444} {
		uvW, uvH := sub.ChromaDimensions(w, h)
		var f vp9ReferenceFrame
		for _, stride := range []int{w, 40, 9} { // a second and a third image over the first
			src := Image{Width: w, Height: h, Subsampling: sub, YStride: stride, UStride: stride + 1, VStride: stride + 2,
				Y: make([]byte, (h-1)*stride+w), U: make([]byte, (uvH-1)*(stride+1)+uvW), V: make([]byte, (uvH-1)*(stride+2)+uvW)}
			rng.Read(src.Y)
			rng.Read(src.U)
			rng.Read(src.V)
			want := [3][]byte{blockOf(src.Y, stride, 0, 0, w, h), blockOf(src.U, stride+1, 0, 0, uvW, uvH), blockOf(src.V, stride+2, 0, 0, uvW, uvH)}
			f.store(src)
			clear(src.Y)
			clear(src.U)
			clear(src.V)
			got := f.img
			if !bytes.Equal(got.Y, want[0]) || !bytes.Equal(got.U, want[1]) || !bytes.Equal(got.V, want[2]) {
				t.Errorf("subsampling %v, stride %d: the planes are not the visible samples", sub, stride)
			}
			if got.YStride != w || got.UStride != uvW || got.VStride != uvW || got.Width != w || got.Height != h || got.Subsampling != sub {
				t.Errorf("subsampling %v, stride %d: geometry %+v", sub, stride, got)
			}
			if !f.valid || f.bitDepthValue() != 8 || f.renderWidth != w || f.renderHeight != h {
				t.Errorf("subsampling %v, stride %d: valid=%v depth=%d render=%dx%d", sub, stride, f.valid, f.bitDepthValue(), f.renderWidth, f.renderHeight)
			}
		}
	}
}

// A one-row image can declare any stride without a sample to show for it: the stride sizes nothing.
func TestReferenceStoreIgnoresTheSizeOfAStride(t *testing.T) {
	const stride = math.MaxInt
	var f vp9ReferenceFrame
	f.store(Image{Width: 2, Height: 1, Y: []byte{1, 2}, U: []byte{3}, V: []byte{4}, YStride: stride, UStride: stride, VStride: stride})
	if got := len(f.img.Y) + len(f.img.U) + len(f.img.V); got != 4 || f.img.YStride != 2 {
		t.Errorf("%d samples stored with a luma stride of %d, want 4 and 2", got, f.img.YStride)
	}
}
