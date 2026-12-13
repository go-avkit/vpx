// Package vpx holds the types shared by the VP8 and VP9 decoders of this
// module: the decoded image and the error sentinels. The decoders are in
// packages vp8 and vp9.
//
// At M0 the decoded picture is [Image], a view of the decoder's frame
// buffer, valid until the next decode call. The design's Picture type
// replaces it in a later milestone.
package vpx

import (
	"github.com/go-avkit/vpx/internal/vpx/codecapi"
	vpxerrors "github.com/go-avkit/vpx/internal/vpx/errors"
	"github.com/go-avkit/vpx/internal/vpx/framecap"
)

// Image is a decoded frame. Its planes alias the decoder's buffers.
type Image = codecapi.Image

// ChromaSubsampling names the chroma layout of an Image.
type ChromaSubsampling = codecapi.ChromaSubsampling

// The chroma layouts the decoders produce.
const (
	Subsampling420 = codecapi.Subsampling420
	Subsampling422 = codecapi.Subsampling422
	Subsampling440 = codecapi.Subsampling440
	Subsampling444 = codecapi.Subsampling444
)

// The error sentinels. Wrap-aware: test with errors.Is.
var (
	ErrInvalidData       = vpxerrors.ErrInvalidData
	ErrInvalidVP9Data    = vpxerrors.ErrInvalidVP9Data
	ErrNeedKeyFrame      = vpxerrors.ErrNeedKeyFrame
	ErrFrameRejected     = vpxerrors.ErrFrameRejected
	ErrInvalidConfig     = vpxerrors.ErrInvalidConfig
	ErrClosed            = vpxerrors.ErrClosed
	ErrVP9NotImplemented = vpxerrors.ErrVP9NotImplemented

	// ErrFrameTooLarge is returned for a frame of more pixels than the decoder's MaxPixels. It
	// matches ErrFrameRejected under errors.Is. The decoder refuses the frame as soon as it has read
	// the header, before it allocates anything for it.
	ErrFrameTooLarge = framecap.ErrFrameTooLarge
)

// DefaultMaxPixels is the bound on width*height that a decoder applies when its Options.MaxPixels
// is zero: the largest luma picture of a VP9 level (35651584 pixels, 16832 at most on a side).
// Set Options.MaxPixels to a larger value to decode bigger frames, or to a negative value to
// remove the bound.
const DefaultMaxPixels = framecap.DefaultMaxPixels
