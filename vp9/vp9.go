// Package vp9 is a VP9 decoder (profiles 0 and 1).
package vp9

import (
	"github.com/go-avkit/vpx"
	"github.com/go-avkit/vpx/internal/vp9/codec"
	"github.com/go-avkit/vpx/internal/vpx/framecap"
)

// Options configures a Decoder.
type Options struct {
	// MaxWidth and MaxHeight refuse frames larger than this; zero is no cap.
	MaxWidth, MaxHeight int
	// MaxPixels refuses a frame of more than this many pixels (width*height) with
	// [vpx.ErrFrameTooLarge], before any buffer is allocated. Zero means
	// [vpx.DefaultMaxPixels]; a negative value removes the bound.
	MaxPixels int
	// Threads of 2 or more enables the tile and loop-filter worker pools.
	Threads int
	// RowMT enables row multithreading when Threads is 2 or more.
	RowMT bool
}

// Decoder decodes VP9 packets. It is not safe for concurrent use.
type Decoder struct{ d *codec.VP9Decoder }

// New returns a decoder.
func New(o Options) (*Decoder, error) {
	d, err := codec.NewVP9Decoder(codec.VP9DecoderOptions{
		MaxWidth: o.MaxWidth, MaxHeight: o.MaxHeight, MaxPixels: framecap.Resolve(o.MaxPixels),
		Threads: o.Threads, DecoderRowMT: o.RowMT,
	})
	if err != nil {
		return nil, err
	}
	return &Decoder{d}, nil
}

// DecodeWithPTS decodes one packet (or superframe).
func (d *Decoder) DecodeWithPTS(packet []byte, pts uint64) error {
	return d.d.DecodeWithPTS(packet, pts)
}

// NextFrame returns the frame the last packet produced, valid until the next decode.
func (d *Decoder) NextFrame() (vpx.Image, bool) { return d.d.NextFrame() }

// LastFrameCorrupted reports whether the last frame was damaged.
func (d *Decoder) LastFrameCorrupted() (corrupted, ok bool) { return d.d.LastFrameCorrupted() }

// Close releases the decoder.
func (d *Decoder) Close() error { return d.d.Close() }
