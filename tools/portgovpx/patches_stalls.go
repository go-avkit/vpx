package main

import "strings"

// Patches that were first made by hand in the generated files (vpx v0.3.0 to v0.5.1) and are now
// carried by the generator, so that a regeneration reproduces them. TestRegenerationMatchesCommitted
// is the gate.

// paramField is one field of a vp9InterPredictPlaneParams literal.
type paramField struct{ key, val string }

// paramsLiteralPatch turns the composite literal `params := vp9InterPredictPlaneParams{...}` at the
// given indentation into field stores into a zeroed variable. The literal is built in a temporary
// and copied with 16-byte loads of 8-byte stores, a store-forwarding stall.
func paramsLiteralPatch(indent string, comment string, fields []paramField) Patch {
	width := 0
	for _, f := range fields {
		width = max(width, len(f.key)+1)
	}
	var old, nw strings.Builder
	old.WriteString(indent + "params := vp9InterPredictPlaneParams{\n")
	nw.WriteString(comment)
	nw.WriteString(indent + "var params vp9InterPredictPlaneParams\n")
	for _, f := range fields {
		k := f.key + ":"
		old.WriteString(indent + "\t" + k + strings.Repeat(" ", width+1-len(k)) + f.val + ",\n")
		nw.WriteString(indent + "params." + f.key + " = " + f.val + "\n")
	}
	old.WriteString(indent + "}\n")
	return Patch{old.String(), nw.String()}
}

// unscaledPlanePatch replaces, in the single-reference unscaled >= 8x8 loop, the reference-border
// lookup, the parameter block (litOld is its literal) and the call to
// reconstructVP9InterPredictPlaneAt by one call to vp9PredictPlaneUnscaled
// (internal/vp9/codec/vp9_inter_plane_unscaled.go, not generated). That loop is the 99 % case:
// the block of 25 field stores and the callee's entry stores were about 9 % of the 1-tile clip.
func unscaledPlanePatch(litOld string) Patch {
	const i = "\t\t\t\t"
	return Patch{
		i + "srcFull, srcOrigin, srcBorderX, srcBorderY := vp9ReferencePlaneBorder(ref, plane)\n" + litOld +
			i + "if !d.reconstructVP9InterPredictPlaneAt(&params, 0, 0, bw, bh, mv) {\n" + i + "\treturn false\n" + i + "}\n",
		i + "// libvpx dec_build_inter_predictors, is_scaled == 0: no parameter block, no vector clamp.\n" +
			i + "if !d.vp9PredictPlaneUnscaled(ref, plane, mi, pd, dst, dstStride, src, srcStride,\n" +
			i + "\tx0, y0, bw, bh, srcWidth, srcHeight, mv) {\n" + i + "\treturn false\n" + i + "}\n",
	}
}

func vp9ModesPatches() []Patch {
	common := func(dstRows, srcRows string, sf, dstBase, avg bool) []paramField {
		f := []paramField{{"hdr", "hdr"}, {"pd", "pd"}, {"mi", "mi"}}
		if sf {
			f = append(f, paramField{"sf", "sf"})
		}
		f = append(f, paramField{"dst", "dst"}, paramField{"src", "src"}, paramField{"srcFull", "srcFull"},
			paramField{"bsize", "bsize"}, paramField{"miRow", "miRow"}, paramField{"miCol", "miCol"},
			paramField{"srcBaseX", "x0"}, paramField{"srcBaseY", "y0"})
		if dstBase {
			f = append(f, paramField{"dstBaseX", "x0"}, paramField{"dstBaseY", "y0"})
		}
		f = append(f, paramField{"bw", "bw"}, paramField{"bh", "bh"}, paramField{"dstStride", "dstStride"},
			paramField{"dstRows", dstRows}, paramField{"srcStride", "srcStride"}, paramField{"srcRows", srcRows},
			paramField{"srcWidth", "srcWidth"}, paramField{"srcHeight", "srcHeight"}, paramField{"srcOrigin", "srcOrigin"},
			paramField{"srcBorderX", "srcBorderX"}, paramField{"srcBorderY", "srcBorderY"})
		if avg {
			f = append(f, paramField{"avg", "vp9dec.BoolInt(avg)"})
		}
		return f
	}
	const stall = "\t\t\t\t// Field stores into a zeroed variable, not a composite literal: the literal\n" +
		"\t\t\t\t// is built in a temporary and copied with 16-byte loads of 8-byte stores\n" +
		"\t\t\t\t// (store-forwarding stalls, about 6 % of the 1-tile clip in perf annotate).\n"
	return append(vp9MvParsePatches(), []Patch{
		// readVP9ResidueBlock computes the context offsets of the plane in hand, not those of all
		// three planes up front (vpx v0.5.11).
		{"\taboveOffsets, leftOffsets := d.vp9PlaneContextOffsets(miRow, miCol)\n\tmiRows := int((hdr.Height + 7) >> 3)\n",
			"\tmiRows := int((hdr.Height + 7) >> 3)\n"},
		{"\t\taboveBase := aboveOffsets[plane]\n\t\tleftBase := leftOffsets[plane]\n",
			"\t\t// Context offsets of this plane only (the other planes' are not needed).\n" +
				"\t\taboveBase := (miCol * 2) >> pd.SubsamplingX\n" +
				"\t\tvar leftBase int\n" +
				"\t\tif n := len(pd.LeftContext); n&(n-1) == 0 {\n" +
				"\t\t\tleftBase = ((miRow * 2) >> pd.SubsamplingY) & (n - 1)\n" +
				"\t\t} else {\n" +
				"\t\t\tleftBase = ((miRow * 2) >> pd.SubsamplingY) % n\n" +
				"\t\t}\n"},
		{"\tvar mv, refMv, nearNearest [2]vp9dec.MV\n", "\tvar refMv, nearNearest [2]vp9dec.MV\n"},
		{"\tif vp9dec.AssignMv(mi.Mode, &mv, &refMv, &nearNearest,\n",
			"\t// AssignMv writes the 4-byte vectors straight into mi.Mv: filling a local pair and copying it\n" +
				"\t// with one 8-byte load right after cannot be store-forwarded (perf annotate: a fifth of\n" +
				"\t// this function's time sat on that copy).\n" +
				"\tmi.Mv = [2]vp9dec.MV{}\n" +
				"\tif vp9dec.AssignMv(mi.Mode, &mi.Mv, &refMv, &nearNearest,\n"},
		{"\t\t\td.countVP9NewMv(mv[ref], refMv[ref])\n", "\t\t\td.countVP9NewMv(mi.Mv[ref], refMv[ref])\n"},
		{"\tmi.Mv = mv\n\treturn true\n", "\treturn true\n"},
		unscaledPlanePatch(paramsLiteralPatch("\t\t\t\t", stall, common("len(dst) / dstStride", "len(src) / srcStride", false, true, false)).Old),
		// A 4:2:0 block whose windows lie inside the frame is predicted by one call for the three
		// planes (internal/vp9/codec/vp9_inter_block_420.go, not generated); the loop is the fallback.
		{"\t\t\tfor plane := range vp9dec.MaxMbPlane {\n\t\t\t\tpd := &d.planes[plane]\n\t\t\t\tplaneBsize",
			"\t\t\t// A 4:2:0 block inside the frame: one geometry for Y, one for U and V.\n" +
				"\t\t\tif d.vp9PredictBlock420(ref, mi, miRow, miCol, bsize) {\n\t\t\t\treturn true\n\t\t\t}\n" +
				"\t\t\tfor plane := range vp9dec.MaxMbPlane {\n\t\t\t\tpd := &d.planes[plane]\n\t\t\t\tplaneBsize"},
		paramsLiteralPatch("\t\t\t", "", common("dstRows", "srcRows", true, true, true)),
		paramsLiteralPatch("\t\t", "", common("dstRows", "srcRows", true, false, true)),
		// An unscaled reference takes one kernel call (vp9ConvolveUnscaledTmp, hand-written); only a
		// scaled one still needs the stepped convolutions of the dispatcher.
		{"\tvp9dec.InterPredictorWithScratch(src, srcStride,\n\t\tdst[dstY*dstStride+dstX:], dstStride,\n",
			"\tif !scaled {\n\t\treturn vp9ConvolveUnscaledTmp(dst[dstY*dstStride+dstX:], dstStride, src, srcStride,\n" +
				"\t\t\tsrcOffset, subpelX, subpelY, int(filterIdx), predW, predH, avg != 0, &d.convScratch2D)\n\t}\n" +
				"\tvp9dec.InterPredictorWithScratch(src, srcStride,\n\t\tdst[dstY*dstStride+dstX:], dstStride,\n"},
		// A whole-pel vector on a frame whose size is a multiple of 8 skips the edge handling, which
		// is sound only when the reference has a border; test the window against the plane so that a
		// borderless reference takes the edge-replicating path (see vp9SourceWindowFits).
		{"\tif scaled || scaledMV.Col != 0 || scaledMV.Row != 0 ||\n\t\t(srcWidth&0x7) != 0 || (srcHeight&0x7) != 0 {\n",
			"\tif scaled || scaledMV.Col != 0 || scaledMV.Row != 0 ||\n\t\t(srcWidth&0x7) != 0 || (srcHeight&0x7) != 0 ||\n" +
				"\t\t!vp9SourceWindowFits(srcX, srcOffset, srcStride, len(src), predW, predH) {\n"},
	}...)
}

// vp9MvRefsPatches: the MV-candidate scan returns its pair as (MV, MV, int), not as a [2]MV. The
// array was filled with 4-byte stores and returned through the stack, then reloaded with one 8-byte
// load, a store-forwarding stall (half of FindInterMvRefsFieldsIdx's cycles in perf annotate).
func vp9MvRefsPatches() []Patch {
	return []Patch{
		{"\tblock int,\n) ([2]MV, int) {\n", "\tblock int,\n) (MV, MV, int) {\n"},
		{"\treturn out, count\n}\n", "\treturn out[0], out[1], count\n}\n"},
		{"func InterModeMvCandidate(refs [2]MV, count int,", "func InterModeMvCandidate(ref0, ref1 MV, count int,"},
		{"\t\t\treturn refs[1]\n", "\t\t\treturn ref1\n"},
		{"\t\treturn refs[0]\n", "\t\treturn ref0\n"},
	}
}

// vp9MvParsePatches follow vp9MvRefsPatches in the callers of the scan, and write the frame's
// motion vectors of a block (storeVP9CurrentFrameMvs) by field stores: the composite temporary was
// built with a 2-byte and an 8-byte store and reloaded as an 8-byte and a 2-byte load for every
// element, a store-forwarding stall (70 % of the function's cycles in perf annotate).
func vp9MvParsePatches() []Patch {
	return []Patch{
		{"\tsignBias [vp9dec.MaxRefFrames]uint8,\n) ([2]vp9dec.MV, int) {\n", "\tsignBias [vp9dec.MaxRefFrames]uint8,\n) (vp9dec.MV, vp9dec.MV, int) {\n"},
		{"\tblock int,\n) ([2]vp9dec.MV, int) {\n", "\tblock int,\n) (vp9dec.MV, vp9dec.MV, int) {\n"},
		{"refList, _ := d.vp9FindInterMvRefsForBlock(", "best, _, _ := d.vp9FindInterMvRefsForBlock("},
		{"\t\t\t\t\t\tbest := refList[0]\n", ""},
		{"refList, refCount := d.vp9FindInterMvRefs(", "ref0, ref1, refCount := d.vp9FindInterMvRefs("},
		{"InterModeMvCandidate(refList, refCount, mi.Mode)", "InterModeMvCandidate(ref0, ref1, refCount, mi.Mode)"},
		{"refList, refCount := d.vp9FindInterMvRefsForBlock(", "ref0, ref1, refCount := d.vp9FindInterMvRefsForBlock("},
		{"\t\tmiRow, miCol, bsize, mode, refFrame, signBias, block)\n\tswitch block {\n",
			"\t\tmiRow, miCol, bsize, mode, refFrame, signBias, block)\n\trefList := [2]vp9dec.MV{ref0, ref1}\n\tswitch block {\n"},
		{"\tv := vp9dec.MvRef{RefFrame: mi.RefFrame, Mv: mi.Mv}\n\tfirstRow := d.curFrameMvs[miRow*miCols+miCol : miRow*miCols+xEnd]\n\tfor x := range firstRow {\n\t\tfirstRow[x] = v\n\t}\n",
			"\trf0, rf1 := mi.RefFrame[0], mi.RefFrame[1]\n\tm0, m1 := mi.Mv[0], mi.Mv[1]\n" +
				"\tfirstRow := d.curFrameMvs[miRow*miCols+miCol : miRow*miCols+xEnd]\n\tfor x := range firstRow {\n" +
				"\t\te := &firstRow[x]\n\t\te.RefFrame[0], e.RefFrame[1] = rf0, rf1\n\t\te.Mv[0], e.Mv[1] = m0, m1\n\t}\n"},
	}
}

func vp9HeaderPatches() []Patch {
	return []Patch{
		{"import (\n\t\"errors\"\n\t\"github.com/thesyncim/govpx/internal/vp9/common\"\n)",
			"import (\n\t\"encoding/binary\"\n\t\"errors\"\n\n\t\"github.com/thesyncim/govpx/internal/vp9/common\"\n)"},
		{"\tvar signBias [MaxRefFrames]uint8\n\tfor i := range common.RefsPerFrame {\n\t\tsignBias[LastFrame+i] = hdr.InterRef.SignBias[i]\n\t}\n",
			"\t// Built as one 32-bit store: byte stores followed by the 4-byte reload of the returned array\n" +
				"\t// cannot be forwarded and stalled every inter block (perf annotate, 2 % of the 1-tile clip).\n" +
				"\tconst _ = uint(MaxRefFrames - 4) // the word below holds exactly four bytes\n" +
				"\tconst _ = uint(4 - MaxRefFrames) // (both directions: MaxRefFrames == 4)\n" +
				"\tconst _ = uint(LastFrame - 1)    // slot 0 is intra, slots 1 to 3 are the references\n" +
				"\tconst _ = uint(1 - LastFrame)    // (LastFrame == 1)\n" +
				"\tconst _ = uint(common.RefsPerFrame - 3)\n" +
				"\tconst _ = uint(3 - common.RefsPerFrame)\n" +
				"\tsb := &hdr.InterRef.SignBias\n" +
				"\tword := uint32(sb[0])<<8 | uint32(sb[1])<<16 | uint32(sb[2])<<24\n" +
				"\tvar signBias [MaxRefFrames]uint8\n" +
				"\tbinary.LittleEndian.PutUint32(signBias[:], word)\n"},
	}
}

// pixelMaddPatches try the VPMADDUBSW horizontal 8-tap kernels (internal/pixel/filter_madd_avx2.go,
// which is not generated) before the existing kernels, and give arm64 the stub the call needs.
func pixelMaddPatches() (arm64, wide, narrow []Patch) {
	try := func(fn string) string {
		return "\tif step == 1 && " + fn + "(src, ss, dst, ds, w, h, taps) {\n\t\treturn true\n\t}\n"
	}
	const mode = "\tmode := narrow8Mode(taps)\n"
	arm64 = []Patch{{"// filterWide8 implements ARM64 NEON 8-tap and 2-tap subpixel convolution using\n",
		"// filterHorizMadd8 is the amd64 VPMADDUBSW kernel; arm64 has no counterpart.\n" +
			"func filterHorizMadd8(src []byte, ss int, dst []byte, ds, w, h int, taps []int16) bool {\n\treturn false\n}\n\n" +
			"// filterWide8 implements ARM64 NEON 8-tap and 2-tap subpixel convolution using\n"}}
	wide = []Patch{{mode, try("filterHorizMadd") + mode}}
	narrow = []Patch{{mode, try("filterHorizMadd8") + mode}}
	return
}
