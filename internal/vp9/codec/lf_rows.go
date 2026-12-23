package codec

import (
	vp9dec "github.com/go-avkit/vpx/internal/vp9/decoder"
	"github.com/go-videodsp/kernels/lf"
)

// The row loops of the 8-bit loop filter (filter_selectively_vert_row2 and
// filter_selectively_horiz of libvpx's vp9_loopfilter.c) in one call of
// go-videodsp/kernels: one bounds proof for the row instead of a wrapper stack
// per edge, the edges in the order and with the arguments of the loops in
// vp9_decoder_loopfilter.go, which stay as the fallback and the reference. The
// kernels decline, writing nothing, where no vector kernel runs (other
// targets, no AVX2) or when the row does not fit the plane; the caller's loop
// then runs and reports a refusal as it always did.

func lfKernelVertRow2(subsamplingFactor int, plane []byte, offset, pitch int,
	mask16, mask8, mask4, mask4Int uint32, lfi *vp9dec.LoopFilterInfoN, lfl []uint8,
) bool {
	return lf.VP9LpfVertRow2(plane, offset, pitch, mask16, mask8, mask4, mask4Int,
		subsamplingFactor != 0, (*[vp9dec.MaxLoopFilter + 1]lf.VP9Thr)(&lfi.Lfthr), lfl)
}

func lfKernelHorizRow(plane []byte, offset, pitch int,
	mask16, mask8, mask4, mask4Int uint32, lfi *vp9dec.LoopFilterInfoN, lfl []uint8,
) bool {
	return lf.VP9LpfHorizRow(plane, offset, pitch, mask16, mask8, mask4, mask4Int,
		(*[vp9dec.MaxLoopFilter + 1]lf.VP9Thr)(&lfi.Lfthr), lfl)
}
