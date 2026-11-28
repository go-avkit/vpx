// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package vpx_test

import (
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-avkit/vpx"
	"github.com/go-avkit/vpx/vp8"
	"github.com/go-avkit/vpx/vp9"
)

// manifests is the directory of libvpx's per-frame md5 files, one NAME.md5 for each decoder test
// vector NAME that libvpx's test/test_vectors.cc lists (vp80, vp90, vp91, vp92 and vp93), copied
// unchanged from https://storage.googleapis.com/downloads.webmproject.org/test_data/libvpx/.
const manifests = "testdata/libvpx"

// vectorCount is how many vectors the manifests hold.
const vectorCount = 376

// reference reads the md5 of every output picture of vector name. A libvpx md5 file has one line per
// picture, "MD5  NAME-WxH-NNNN.i420".
func reference(t testing.TB, name string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(manifests, name+".md5"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) > 0 {
			out = append(out, f[0])
		}
	}
	return out
}

func names(t testing.TB) []string {
	t.Helper()
	m, err := filepath.Glob(filepath.Join(manifests, "*.md5"))
	if err != nil || len(m) == 0 {
		t.Fatalf("manifests: %d, %v", len(m), err)
	}
	var out []string
	for _, p := range m {
		out = append(out, strings.TrimSuffix(filepath.Base(p), ".md5"))
	}
	return out
}

// pictureMD5 is the hash libvpx's test/md5_helper.h computes: the three planes, each cropped to the
// display size with chroma rounded up, 16-bit little endian above 8 bits.
func pictureMD5(img vpx.Image) string {
	h := md5.New()
	cw, ch := img.Subsampling.ChromaDimensions(img.Width, img.Height)
	if img.BitDepth > 8 {
		plane16(h, img.Y16, img.YStride, img.Width, img.Height)
		plane16(h, img.U16, img.UStride, cw, ch)
		plane16(h, img.V16, img.VStride, cw, ch)
	} else {
		plane8(h, img.Y, img.YStride, img.Width, img.Height)
		plane8(h, img.U, img.UStride, cw, ch)
		plane8(h, img.V, img.VStride, cw, ch)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func plane8(h hash.Hash, p []byte, stride, w, rows int) {
	for y := range rows {
		h.Write(p[y*stride : y*stride+w])
	}
}

func plane16(h hash.Hash, p []uint16, stride, w, rows int) {
	row := make([]byte, 2*w)
	for y := range rows {
		for x, v := range p[y*stride : y*stride+w] {
			binary.LittleEndian.PutUint16(row[2*x:], v)
		}
		h.Write(row)
	}
}

// ivfSamples cuts an IVF file (a 32-byte header whose bytes 6-7 give its length, then frames of a
// 4-byte size, an 8-byte pts and the data) into its frames.
func ivfSamples(b []byte) ([][]byte, error) {
	if len(b) < 32 || string(b[:4]) != "DKIF" {
		return nil, errors.New("not an IVF file")
	}
	pos := int(binary.LittleEndian.Uint16(b[6:8]))
	if pos < 32 || pos > len(b) {
		return nil, errors.New("bad IVF header length")
	}
	var out [][]byte
	for pos < len(b) {
		if len(b)-pos < 12 {
			return nil, errors.New("truncated IVF frame header")
		}
		n := int(binary.LittleEndian.Uint32(b[pos:]))
		pos += 12
		if n < 0 || n > len(b)-pos {
			return nil, errors.New("truncated IVF frame")
		}
		out = append(out, b[pos:pos+n])
		pos += n
	}
	return out, nil
}

// webmBlocks lists the frames of the blocks of a WebM file with one track, in file order: the EBML
// elements (ID, size) are walked flat, entering Segment, Cluster and BlockGroup (whatever their
// size, which may be unknown) and skipping the rest, and each SimpleBlock or Block gives one frame
// after its track number, 16-bit timecode and flags byte. Lacing is refused.
func webmBlocks(b []byte) ([][]byte, error) {
	const (
		segment, cluster, blockGroup = 0x18538067, 0x1F43B675, 0xA0
		simpleBlock, block           = 0xA3, 0xA1
	)
	var out [][]byte
	pos := 0
	vint := func(keepMarker bool) (v uint64, unknown bool, err error) {
		if pos >= len(b) || b[pos] == 0 {
			return 0, false, errors.New("bad EBML variable-length integer")
		}
		n := 1
		for b[pos]&(0x80>>(n-1)) == 0 {
			n++
		}
		if pos+n > len(b) {
			return 0, false, errors.New("truncated EBML variable-length integer")
		}
		v = uint64(b[pos])
		if !keepMarker {
			v &= 0xff >> n
		}
		allOnes := b[pos]&(0xff>>n) == 0xff>>n
		for _, c := range b[pos+1 : pos+n] {
			v = v<<8 | uint64(c)
			allOnes = allOnes && c == 0xff
		}
		pos += n
		return v, allOnes, nil
	}
	for pos < len(b) {
		id, _, err := vint(true)
		if err != nil {
			return nil, err
		}
		size, unknown, err := vint(false)
		if err != nil {
			return nil, err
		}
		switch id {
		case segment, cluster, blockGroup:
			continue // enter it
		}
		if unknown || size > uint64(len(b)-pos) {
			return nil, fmt.Errorf("element %#x has size %d past the end of the file", id, size)
		}
		body := b[pos : pos+int(size)]
		pos += int(size)
		if id != simpleBlock && id != block {
			continue
		}
		if len(body) < 4 {
			return nil, errors.New("short block")
		}
		track := 1
		for body[0]&(0x80>>(track-1)) == 0 && track < 8 {
			track++
		}
		if len(body) < track+3 || body[track+2]&0x06 != 0 {
			return nil, errors.New("laced or short block")
		}
		out = append(out, body[track+3:])
	}
	return out, nil
}

func samples(path string) ([][]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if strings.HasSuffix(path, ".ivf") {
		return ivfSamples(b)
	}
	return webmBlocks(b)
}

// decoder is what vp8.Decoder and vp9.Decoder share.
type decoder interface {
	DecodeWithPTS([]byte, uint64) error
	NextFrame() (vpx.Image, bool)
	Close() error
}

func newDecoder(name string, threads int) (decoder, error) {
	if strings.HasPrefix(name, "vp80") {
		return vp8.New(vp8.Options{Threads: threads})
	}
	return vp9.New(vp9.Options{Threads: threads, RowMT: threads >= 2})
}

// decodeSums decodes every sample and returns the pictures' md5s; it stops at the first error.
func decodeSums(name string, in [][]byte, threads int) (sums []string, err error) {
	d, err := newDecoder(name, threads)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	for i, s := range in {
		if err := d.DecodeWithPTS(s, uint64(i)); err != nil {
			return sums, fmt.Errorf("sample %d: %w", i, err)
		}
		if img, ok := d.NextFrame(); ok {
			sums = append(sums, pictureMD5(img))
		}
	}
	return sums, nil
}

// TestLibvpxVectors decodes libvpx's decoder test vectors and compares every picture's md5 with the
// one libvpx states. The streams are not in this repository: set LIBVPX_VECTORS_DIR to a directory
// holding them, as `go run ./tools/vpxfetch --manifests testdata/libvpx --dir DIR` downloads them.
// Every vector must match picture for picture, 4:4:0 ones included; there is no list of known failures.
func TestLibvpxVectors(t *testing.T) { vectorsAt(t, 0) }

// TestLibvpxVectorsThreaded is the same oracle with 4 threads: threads must not change a picture.
func TestLibvpxVectorsThreaded(t *testing.T) { vectorsAt(t, 4) }

func vectorsAt(t *testing.T, threads int) {
	dir := os.Getenv("LIBVPX_VECTORS_DIR")
	if dir == "" {
		t.Skip("LIBVPX_VECTORS_DIR is not set: the libvpx test vectors were NOT run")
	}
	for _, name := range names(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(dir, name)
			if _, err := os.Stat(path); err != nil {
				// With the directory named, a vector that is missing is a hole in the guard, not a skip.
				t.Fatalf("%s is not in %s: this vector was NOT run (tools/vpxfetch downloads them)", name, dir)
			}
			in, err := samples(path)
			if err != nil {
				t.Fatal(err)
			}
			got, err := decodeSums(name, in, threads)
			want := reference(t, name)
			if err != nil {
				t.Errorf("%v, after %d of %d pictures", err, len(got), len(want))
			}
			for i := range want {
				if i >= len(got) {
					t.Errorf("%d pictures, libvpx has %d", len(got), len(want))
					break
				}
				if got[i] != want[i] {
					t.Errorf("first differing picture %d of %d: md5 %s, libvpx %s", i, len(want), got[i], want[i])
					break
				}
			}
			if len(got) > len(want) {
				t.Errorf("%d pictures, libvpx has %d", len(got), len(want))
			}
		})
	}
}

func TestManifestsAreCommitted(t *testing.T) {
	ns := names(t)
	if len(ns) != vectorCount {
		t.Errorf("%d manifests, want %d", len(ns), vectorCount)
	}
	for _, n := range ns {
		if !strings.HasPrefix(n, "vp80-") && !strings.HasPrefix(n, "vp90-") && !strings.HasPrefix(n, "vp91-") &&
			!strings.HasPrefix(n, "vp92-") && !strings.HasPrefix(n, "vp93-") {
			t.Errorf("%s is not a vp80, vp90, vp91, vp92 or vp93 vector", n)
		}
		if len(reference(t, n)) == 0 {
			t.Errorf("%s: empty manifest", n)
		}
	}
}

func TestIVFSamples(t *testing.T) {
	hdr := make([]byte, 32)
	copy(hdr, "DKIF")
	binary.LittleEndian.PutUint16(hdr[6:], 32)
	frame := func(data string) []byte {
		h := make([]byte, 12)
		binary.LittleEndian.PutUint32(h, uint32(len(data)))
		return append(h, data...)
	}
	good := append(append(append([]byte{}, hdr...), frame("ab")...), frame("")...)
	got, err := ivfSamples(good)
	if err != nil || len(got) != 2 || string(got[0]) != "ab" || len(got[1]) != 0 {
		t.Fatalf("ivfSamples = %q, %v", got, err)
	}
	for name, b := range map[string][]byte{
		"short":             hdr[:10],
		"magic":             append([]byte("XXXX"), hdr[4:]...),
		"header too long":   func() []byte { h := append([]byte{}, hdr...); binary.LittleEndian.PutUint16(h[6:], 99); return h }(),
		"header too short":  func() []byte { h := append([]byte{}, hdr...); binary.LittleEndian.PutUint16(h[6:], 8); return h }(),
		"frame header cut":  append(append([]byte{}, hdr...), 1, 2, 3),
		"frame data cut":    good[:len(good)-13],
		"frame size absurd": append(append([]byte{}, hdr...), 0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0, 0),
	} {
		if _, err := ivfSamples(b); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestWebmBlocksRefusals(t *testing.T) {
	for name, b := range map[string][]byte{
		"zero byte":           {0x00},
		"truncated integer":   {0x18, 0x53},
		"size past the end":   {0xA3, 0x85, 1, 2},
		"unknown size":        {0xA3, 0xFF},
		"short block":         {0xA3, 0x82, 0x81, 0},
		"laced block":         {0xA3, 0x86, 0x81, 0, 0, 0x02, 1, 2},
		"truncated size":      {0xA3, 0x40},
		"block shorter track": {0xA3, 0x84, 0x01, 0, 0, 0},
	} {
		if _, err := webmBlocks(b); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	got, err := webmBlocks([]byte{0xA3, 0x85, 0x81, 0, 0, 0, 7, 0xEC, 0x81, 0})
	if err != nil || len(got) != 1 || len(got[0]) != 1 || got[0][0] != 7 {
		t.Errorf("a block and a skipped element: %v, %v", got, err)
	}
}
