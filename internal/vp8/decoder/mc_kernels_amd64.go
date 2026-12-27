//go:build amd64

package decoder

import "github.com/go-videodsp/kernels/cpu"

// mcKernels is true where mc.VP8SixTapMB runs the AVX2 predictors of
// go-videodsp/kernels: a macroblock with one motion vector is then predicted in
// one call, not in one per plane.
var mcKernels = cpu.HasAVX2
