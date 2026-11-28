// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vpx/codecapi/timing.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package codecapi

import (
	"runtime"
)

// RuntimeProcYield performs a brief non-preemptive CPU spin pause during
// wavefront/worker waits.
//
//go:noinline
func RuntimeProcYield(cycles uint32) {
	for i := range cycles {
		if i == ^uint32(0) {
			runtime.Gosched()
		}
	}
}

const (
	LibvpxTimestampTicksPerSecond = int64(10000000)
	LibvpxInitialFirstTimestamp   = int64(0x7fffffff)
	MaxInt64Value                 = int64(^uint64(0) >> 1)
)
