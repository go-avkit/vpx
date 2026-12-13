// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

//go:build !linux

package vpx_test

import "errors"

// limitAddressSpace has no portable form off Linux; the watchdog bounds the child there.
func limitAddressSpace(uint64) error { return errors.New("RLIMIT_AS is not set on this platform") }
