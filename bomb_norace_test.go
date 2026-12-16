// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

//go:build !race

package vpx_test

// bombAddressSpace is the address-space limit of the bomb child (see bomb_race_test.go for the
// race build's).
const bombAddressSpace = 2 << 30
