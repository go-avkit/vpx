//go:build !amd64

package decoder

// Without the AVX2 kernels the fused macroblock paths stay.
const lfKernels = false
