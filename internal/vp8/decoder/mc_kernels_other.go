//go:build !amd64

package decoder

// mcKernels is false here: the predictors of internal/vp8/dsp are the fast ones.
const mcKernels = false
