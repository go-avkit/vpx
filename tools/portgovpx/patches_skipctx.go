package main

// The skipped-block reset of the entropy contexts takes the block position and computes each plane's
// offsets where it uses them, as libvpx's set_skip_context does with its context pointers. govpx
// returned the offsets of all three planes as two [3]int by value: the callee stored them scalar by
// scalar and the caller copied them with 16-byte loads right after, a store-forwarding stall in
// readVP9InterModeBlock.

// skipCtxCallers is the govpx call pair that skipCtxCall replaces.
const skipCtxCallers = "\t\taboveOffsets, leftOffsets := d.vp9PlaneContextOffsets(miRow, miCol)\n" +
	"\t\tvp9dec.ResetSkipContext(d.planes[:], reconBsize, aboveOffsets[:], leftOffsets[:])\n"

const skipCtxCall = "\t\tvp9dec.ResetSkipContext(d.planes[:], reconBsize, miRow, miCol)\n"

// skipCtxSite patches one call pair, told apart from its twin by the text before and after it.
func skipCtxSite(before, after string) Patch {
	return Patch{before + skipCtxCallers + after, before + skipCtxCall + after}
}

func vp9SkipCtxModesPatches() []Patch {
	const after = "\t\tif !d.unsupportedReconstruct {\n"
	return []Patch{
		skipCtxSite("", after+"\t\t\td.reconstructVP9IntraPredictBlock("),
		skipCtxSite("", after+"\t\t\tif isInter != 0 {\n"),
	}
}

func vp9SkipCtxRowMTPatches() []Patch {
	before := func(uvMode string) string {
		return ", " + uvMode + ") {\n\t\treturn false\n\t}\n\treconBsize := vp9dec.ModeInfoDecodeBSize(bsize)\n" +
			"\tif mi.Skip != 0 {\n\t\tif !storage.setResidueParsed(miCols, miRow, miCol, false) {\n\t\t\treturn false\n\t\t}\n"
	}
	return []Patch{
		skipCtxSite(before("out.UvMode"), ""),
		skipCtxSite(before("uvMode"), ""),
	}
}

func vp9SkipCtxPlanePatches() []Patch {
	return []Patch{
		{"func ResetSkipContext(planes []MacroblockdPlane, bsize common.BlockSize, aboveOffsets, leftOffsets []int) {\n",
			"//\n// The position is the block's mode-info row and column; each plane's offsets are computed where\n" +
				"// they are used (libvpx set_skip_context). The left context wraps at its length.\n" +
				"func ResetSkipContext(planes []MacroblockdPlane, bsize common.BlockSize, miRow, miCol int) {\n"},
		{"\t\tif i < len(aboveOffsets) && len(pd.AboveContext) >= aboveOffsets[i]+bw {\n" +
			"\t\t\tfor j := range bw {\n\t\t\t\tpd.AboveContext[aboveOffsets[i]+j] = 0\n\t\t\t}\n\t\t}\n" +
			"\t\tif i < len(leftOffsets) && len(pd.LeftContext) >= leftOffsets[i]+bh {\n" +
			"\t\t\tfor j := range bh {\n\t\t\t\tpd.LeftContext[leftOffsets[i]+j] = 0\n\t\t\t}\n\t\t}\n",
			"\t\tabove := (miCol * 2) >> pd.SubsamplingX\n" +
				"\t\tif len(pd.AboveContext) >= above+bw {\n" +
				"\t\t\tfor j := range bw {\n\t\t\t\tpd.AboveContext[above+j] = 0\n\t\t\t}\n\t\t}\n" +
				"\t\tvar left int\n" +
				"\t\tif n := len(pd.LeftContext); n&(n-1) == 0 {\n" +
				"\t\t\tleft = ((miRow * 2) >> pd.SubsamplingY) & (n - 1)\n" +
				"\t\t} else {\n" +
				"\t\t\tleft = ((miRow * 2) >> pd.SubsamplingY) % n\n" +
				"\t\t}\n" +
				"\t\tif len(pd.LeftContext) >= left+bh {\n" +
				"\t\t\tfor j := range bh {\n\t\t\t\tpd.LeftContext[left+j] = 0\n\t\t\t}\n\t\t}\n"},
	}
}
