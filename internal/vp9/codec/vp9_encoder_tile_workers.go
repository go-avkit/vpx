// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/codec/vp9_encoder_tile_workers.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package codec

import (
	"sync/atomic"
)

// vp9RowMTSync mirrors libvpx's VP9RowMTSync (vp9/encoder/vp9_ethread.h). It
// tracks the latest column index encoded for each SB row inside a tile column
// and exposes Read / Write primitives matching vp9_row_mt_sync_read /
// vp9_row_mt_sync_write. SyncRange (libvpx's sync_range) caps how far ahead a
// row can advance before publishing progress. Fast path is a single atomic
// Load; when a row genuinely waits on the row above, it parks on a
// pre-allocated buffered channel instead of spinning.
type vp9RowMTSync struct {
	curCol     []atomic.Int32
	rowWaiting []atomic.Bool
	rowWake    []chan struct{}
	rows       int
	syncRange  int
	aborted    atomic.Bool
}

// vp9RowMTSyncDefaultRange mirrors libvpx's row_mt_sync->sync_range = 1 init in
// vp9_row_mt_sync_mem_alloc. A range of one means each completed SB column
// signals the row below; larger values reduce signalling frequency at the cost
// of more wavefront slack.
const vp9RowMTSyncDefaultRange = 1

func (s *vp9RowMTSync) reset(rows int) {
	if s == nil || rows <= 0 {
		return
	}
	if cap(s.curCol) < rows {
		s.curCol = make([]atomic.Int32, rows)
		s.rowWaiting = make([]atomic.Bool, rows)
		s.rowWake = make([]chan struct{}, rows)
		for r := range s.rowWake {
			s.rowWake[r] = make(chan struct{}, 1)
		}
	} else {
		s.curCol = s.curCol[:rows]
		s.rowWaiting = s.rowWaiting[:rows]
		s.rowWake = s.rowWake[:rows]
	}
	for r := range s.curCol {
		s.curCol[r].Store(-1)
		s.rowWaiting[r].Store(false)
		select {
		case <-s.rowWake[r]:
		default:
		}
	}
	s.rows = rows
	if s.syncRange == 0 {
		s.syncRange = vp9RowMTSyncDefaultRange
	}
	s.aborted.Store(false)
}

func (s *vp9RowMTSync) abort() {
	if s == nil {
		return
	}
	s.aborted.Store(true)
	for r := range s.rowWake {
		if s.rowWake[r] != nil {
			select {
			case s.rowWake[r] <- struct{}{}:
			default:
			}
		}
	}
}

func (s *vp9RowMTSync) release() {
	if s == nil {
		return
	}
	s.curCol = s.curCol[:0]
	s.rowWaiting = s.rowWaiting[:0]
	s.rowWake = s.rowWake[:0]
	s.rows = 0
}

// read mirrors vp9_row_mt_sync_read. It blocks until the row above has reached
// column position c - syncRange + 1, ensuring the above and above-right SBs
// are encoded before the caller proceeds.
func (s *vp9RowMTSync) read(r, c int) {
	if s == nil || r <= 0 || r >= s.rows {
		return
	}
	nsync := s.syncRange
	if nsync <= 0 || (c&(nsync-1)) != 0 {
		return
	}
	target := int32(c - nsync + 1)
	if s.curCol[r-1].Load() >= target {
		return
	}
	for range 16 {
		if s.curCol[r-1].Load() >= target {
			return
		}
	}
	for s.curCol[r-1].Load() < target {
		if s.aborted.Load() {
			return
		}
		s.rowWaiting[r-1].Store(true)
		if s.curCol[r-1].Load() >= target {
			s.rowWaiting[r-1].Store(false)
			return
		}
		if s.aborted.Load() {
			return
		}
		<-s.rowWake[r-1]
	}
}

// write mirrors vp9_row_mt_sync_write. It records the row's current column
// position and broadcasts to waiters when crossing a syncRange boundary or
// when the row finishes. cols is the SB column count for the tile.
func (s *vp9RowMTSync) write(r, c, cols int) {
	if s == nil || r < 0 || r >= s.rows {
		return
	}
	nsync := s.syncRange
	if nsync <= 0 {
		return
	}
	var cur int32
	sig := true
	if c < cols-1 {
		cur = int32(c)
		if c%nsync != nsync-1 {
			sig = false
		}
	} else {
		cur = int32(cols + nsync)
	}
	if !sig {
		return
	}
	s.curCol[r].Store(cur)
	if s.rowWaiting[r].Load() && s.rowWaiting[r].Swap(false) {
		select {
		case s.rowWake[r] <- struct{}{}:
		default:
		}
	}
}
