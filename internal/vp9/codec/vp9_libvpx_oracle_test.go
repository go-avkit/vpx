package codec

import "github.com/go-avkit/vpx/internal/vp9/tables"

// An independent scalar port of what libvpx v1.17.0 runs for one unscaled inter block of the
// decoder, written from the C source and sharing no code with the decoder:
//
//   - vpx_dsp/vpx_convolve.c: convolve_horiz, convolve_avg_horiz, convolve_vert, convolve_avg_vert,
//     vpx_convolve8_c, vpx_convolve8_avg_c, vpx_convolve_copy_c, vpx_convolve_avg_c;
//   - vp9/common/vp9_reconinter.h: inter_predictor, which picks the kernel from
//     sf->predict[subpel_x != 0][subpel_y != 0][ref] (scale_factors.c, unscaled);
//   - vp9/decoder/vp9_decodeframe.c: dec_build_inter_predictors (is_scaled == 0) and
//     build_mc_border, extend_and_predict.
//
// The reference plane is laid out as the decoder's frame buffer is: VP9_DEC_BORDER_IN_PIXELS
// (vpx_scale/yv12config.h) = 32 pixels around the plane aligned to 8, filled with the replicated
// edge pixels of the cropped plane (vpx_extend_frame_borders). A read outside that allocation is
// memory libvpx would read unrelated bytes from: it sets lvPlane.oob, and the caller then compares
// only the pixels inside the visible frame, which libvpx defines.
const lvBorder = 32

type lvPlane struct {
	buf          []byte
	stride       int
	cropW, cropH int
	alignW       int
	alignH       int
	oob          bool
}

// newLVPlane lays the cropW x cropH plane frame (stride cropW) out in a 32-pixel border buffer.
func newLVPlane(frame []byte, cropW, cropH int) *lvPlane {
	p := &lvPlane{cropW: cropW, cropH: cropH, alignW: (cropW + 7) &^ 7, alignH: (cropH + 7) &^ 7}
	p.stride = p.alignW + 2*lvBorder
	p.buf = make([]byte, p.stride*(p.alignH+2*lvBorder))
	cl := func(v, hi int) int { return max(0, min(v, hi-1)) }
	for y := -lvBorder; y < p.alignH+lvBorder; y++ {
		for x := -lvBorder; x < p.alignW+lvBorder; x++ {
			p.buf[(y+lvBorder)*p.stride+x+lvBorder] = frame[cl(y, cropH)*cropW+cl(x, cropW)]
		}
	}
	return p
}

// at is ref_frame[y * stride + x] for (x, y) relative to the plane origin.
func (p *lvPlane) at(x, y int) byte {
	if x < -lvBorder || x >= p.alignW+lvBorder || y < -lvBorder || y >= p.alignH+lvBorder {
		p.oob = true
		return 0
	}
	return p.buf[(y+lvBorder)*p.stride+x+lvBorder]
}

func lvClip(v int) byte  { return byte(max(0, min(v, 255))) }
func lvRound7(v int) int { return (v + 64) >> 7 }

type lvKernel = [tables.SubpelShifts][tables.SubpelTaps]int16

// rd reads the source pointer at (column, row) relative to it.
type lvReader func(x, y int) byte

func lvConvolveHoriz(rd lvReader, dst []byte, ds int, k *lvKernel, x0q4, xstep, w, h int, avg bool) {
	for y := 0; y < h; y++ {
		xq4 := x0q4
		for x := 0; x < w; x++ {
			sum := 0
			for t := 0; t < tables.SubpelTaps; t++ {
				sum += int(rd((xq4>>4)+t-3, y)) * int(k[xq4&15][t])
			}
			v := lvClip(lvRound7(sum))
			if avg {
				dst[y*ds+x] = byte((int(dst[y*ds+x]) + int(v) + 1) >> 1)
			} else {
				dst[y*ds+x] = v
			}
			xq4 += xstep
		}
	}
}

func lvConvolveVert(rd lvReader, dst []byte, ds int, k *lvKernel, y0q4, ystep, w, h int, avg bool) {
	for x := 0; x < w; x++ {
		yq4 := y0q4
		for y := 0; y < h; y++ {
			sum := 0
			for t := 0; t < tables.SubpelTaps; t++ {
				sum += int(rd(x, (yq4>>4)+t-3)) * int(k[yq4&15][t])
			}
			v := lvClip(lvRound7(sum))
			if avg {
				dst[y*ds+x] = byte((int(dst[y*ds+x]) + int(v) + 1) >> 1)
			} else {
				dst[y*ds+x] = v
			}
			yq4 += ystep
		}
	}
}

// lvConvolve8 is vpx_convolve8_c: a horizontal pass into temp[64 * 135] over
// intermediate_height rows starting 3 rows above the block, then a vertical pass from temp + 3 rows.
func lvConvolve8(rd lvReader, dst []byte, ds int, k *lvKernel, x0q4, xstep, y0q4, ystep, w, h int) {
	var temp [64 * 135]byte
	ih := (((h-1)*ystep + y0q4) >> 4) + tables.SubpelTaps
	lvConvolveHoriz(func(x, y int) byte { return rd(x, y-3) }, temp[:], 64, k, x0q4, xstep, w, ih, false)
	lvConvolveVert(func(x, y int) byte { return temp[(y+3)*64+x] }, dst, ds, k, y0q4, ystep, w, h, false)
}

// lvInterPredictor is inter_predictor with sf->predict of an unscaled reference.
func lvInterPredictor(rd lvReader, dst []byte, ds, subX, subY int, k *lvKernel, w, h int, ref bool) {
	switch {
	case subX == 0 && subY == 0: // vpx_convolve_copy_c / vpx_convolve_avg_c
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if ref {
					dst[y*ds+x] = byte((int(dst[y*ds+x]) + int(rd(x, y)) + 1) >> 1)
				} else {
					dst[y*ds+x] = rd(x, y)
				}
			}
		}
	case subY == 0: // vpx_convolve8_horiz_c / vpx_convolve8_avg_horiz_c
		lvConvolveHoriz(rd, dst, ds, k, subX, 16, w, h, ref)
	case subX == 0: // vpx_convolve8_vert_c / vpx_convolve8_avg_vert_c
		lvConvolveVert(rd, dst, ds, k, subY, 16, w, h, ref)
	case !ref:
		lvConvolve8(rd, dst, ds, k, subX, 16, subY, 16, w, h)
	default: // vpx_convolve8_avg_c: convolve8 into temp[64 * 64], then vpx_convolve_avg_c
		var temp [64 * 64]byte
		lvConvolve8(rd, temp[:], 64, k, subX, 16, subY, 16, w, h)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				dst[y*ds+x] = byte((int(dst[y*ds+x]) + int(temp[y*64+x]) + 1) >> 1)
			}
		}
	}
}

// lvBuildMCBorder is build_mc_border: the b_w x b_h block at (x, y) of the w x h plane, with the
// plane's edge pixels replicated, into dst (stride b_w).
func lvBuildMCBorder(p *lvPlane, dst []byte, x, y, bW, bH, w, h int) {
	row := func(r int) int { return max(0, min(r, h-1)) } // ref_row after the y >= h / y > 0 steps
	for i := 0; i < bH; i++ {
		rr := row(y + i)
		left, right := 0, 0
		if x < 0 {
			left = -x
		}
		if left > bW {
			left = bW
		}
		if x+bW > w {
			right = x + bW - w
		}
		if right > bW {
			right = bW
		}
		copyN := bW - left - right
		d := dst[i*bW:]
		for j := 0; j < left; j++ {
			d[j] = p.at(0, rr)
		}
		for j := 0; j < copyN; j++ {
			d[left+j] = p.at(x+left+j, rr)
		}
		for j := 0; j < right; j++ {
			d[left+copyN+j] = p.at(w-1, rr)
		}
	}
}

// lvDecBuildInterPredictors is dec_build_inter_predictors for is_scaled == 0, x == y == 0: it
// predicts the w x h block at plane position (bx, by) with the vector (mvRow, mvCol) of the luma
// grid (scaled by 1 << (1 - subsampling)) into dst, averaging into it when ref.
func lvDecBuildInterPredictors(p *lvPlane, bx, by, w, h, mvRow, mvCol, ssx, ssy int, k *lvKernel,
	dst []byte, ds int, ref bool) {
	scaledRow := mvRow * (1 << (1 - ssy))
	scaledCol := mvCol * (1 << (1 - ssx))
	x0, y0 := bx, by
	x0_16, y0_16 := x0<<4, y0<<4
	subX, subY := scaledCol&15, scaledRow&15
	x0 += scaledCol >> 4
	y0 += scaledRow >> 4
	x0_16 += scaledCol
	y0_16 += scaledRow
	fw, fh := p.cropW, p.cropH
	if scaledCol != 0 || scaledRow != 0 || fw&7 != 0 || fh&7 != 0 {
		y1 := ((y0_16 + (h-1)*16) >> 4) + 1
		x1 := ((x0_16 + (w-1)*16) >> 4) + 1
		xPad, yPad := 0, 0
		if subX != 0 {
			x0 -= 3
			x1 += 4
			xPad = 1
		}
		if subY != 0 {
			y0 -= 3
			y1 += 4
			yPad = 1
		}
		if x0 < 0 || x0 > fw-1 || x1 < 0 || x1 > fw-1 || y0 < 0 || y0 > fh-1 || y1 < 0 || y1 > fh-1 {
			bW, bH := x1-x0+1, y1-y0+1
			borderOffset := yPad*3*bW + xPad*3
			mc := make([]byte, bW*bH)
			lvBuildMCBorder(p, mc, x0, y0, bW, bH, fw, fh)
			lvInterPredictor(func(x, y int) byte { return mc[borderOffset+y*bW+x] },
				dst, ds, subX, subY, k, w, h, ref)
			return
		}
		// back to the block position for the direct read
		if xPad != 0 {
			x0 += 3
		}
		if yPad != 0 {
			y0 += 3
		}
	}
	lvInterPredictor(func(x, y int) byte { return p.at(x0+x, y0+y) }, dst, ds, subX, subY, k, w, h, ref)
}
