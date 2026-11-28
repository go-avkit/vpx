// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vpx/codecapi/worker_wake.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package codecapi

const EncoderCacheLineSize = 64

const (
	RowWorkerIdleSpinBudget       = 2048
	VP9WorkerIdleSpinBudget       = 2048
	RowWorkerIdleSchedulerBackoff = 4096
	WorkerWakeShutdownEpoch       = ^uint64(0)
)
