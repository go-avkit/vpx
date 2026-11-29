//go:build amd64

package decoder

import "github.com/go-videodsp/kernels/cpu"

// lfKernels is true where the loop-filter edges of internal/vp8/dsp run the
// AVX2 kernels of go-videodsp/kernels, which the per-edge calls use in place of
// the fused macroblock paths of internal/pixel.
var lfKernels = cpu.HasAVX2
