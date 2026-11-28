// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/bitstream/load_generic.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package bitstream

import "encoding/binary"

// load64BE reads 8 bytes big-endian from b at offset i.
func load64BE(b []byte, i int) uint64 {
	return binary.BigEndian.Uint64(b[i:])
}
