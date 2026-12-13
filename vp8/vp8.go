// Package vp8 is a VP8 decoder.
package vp8

import (
	"github.com/go-avkit/vpx"
	"github.com/go-avkit/vpx/internal/vp8/codec"
	"github.com/go-avkit/vpx/internal/vpx/framecap"
)

// Options configures a Decoder.
type Options struct {
	// MaxWidth and MaxHeight refuse key frames larger than this; zero is no cap.
	MaxWidth, MaxHeight int
	// MaxPixels refuses a key frame of more than this many pixels (width*height) with
	// [vpx.ErrFrameTooLarge], before any buffer is allocated. Zero means
	// [vpx.DefaultMaxPixels]; a negative value removes the bound.
	MaxPixels int
	// Threads of 2 or more enables the two-stage row pipeline.
	Threads int
}

// Decoder decodes VP8 packets. It is not safe for concurrent use.
type Decoder struct{ d *codec.VP8Decoder }

// New returns a decoder.
func New(o Options) (*Decoder, error) {
	d, err := codec.NewVP8Decoder(codec.DecoderOptions{MaxWidth: o.MaxWidth, MaxHeight: o.MaxHeight,
		MaxPixels: framecap.Resolve(o.MaxPixels), Threads: o.Threads})
	if err != nil {
		return nil, err
	}
	return &Decoder{d}, nil
}

// DecodeWithPTS decodes one packet.
func (d *Decoder) DecodeWithPTS(packet []byte, pts uint64) error {
	return d.d.DecodeWithPTS(packet, pts)
}

// NextFrame returns the frame the last packet produced, valid until the next decode.
func (d *Decoder) NextFrame() (vpx.Image, bool) { return d.d.NextFrame() }

// LastFrameCorrupted reports whether the last frame was damaged.
func (d *Decoder) LastFrameCorrupted() (corrupted, ok bool) { return d.d.LastFrameCorrupted() }

// Close releases the decoder.
func (d *Decoder) Close() error { return d.d.Close() }
