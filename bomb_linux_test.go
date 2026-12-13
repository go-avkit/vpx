// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

package vpx_test

import "syscall"

// limitAddressSpace sets RLIMIT_AS, the limit `ulimit -v` sets: an allocation past it fails and
// the Go runtime throws a fatal out-of-memory.
func limitAddressSpace(bytes uint64) error {
	return syscall.Setrlimit(syscall.RLIMIT_AS, &syscall.Rlimit{Cur: bytes, Max: bytes})
}
