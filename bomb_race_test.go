// Copyright (c) 2026, go-avkit
// SPDX-License-Identifier: BSD-3-Clause

//go:build race

package vpx_test

// bombAddressSpace is the address-space limit of the bomb child. The race detector's runtime maps
// shadow memory for every arena the heap grows into and the cgo runtime reserves a stack per
// thread, all of it counted by RLIMIT_AS, so a 2 GiB limit leaves a race build with no room for
// the thread the GC or the watchdog asks for next: pthread_create fails and the child aborts
// (exit 2) before it decodes anything, on a schedule that depends on how many threads are alive.
// 4 GiB stays under the 6 GiB a frame of 65536x65536 asks for (12 GiB in profile 2), so the limit
// still refuses an unbounded frame by itself; 40 of 40 child runs pass at 3, 4 and 5 GiB on a
// 32-core host, against 6 of 20 at 2 GiB. The watchdog (512 MiB from the system) and GOMEMLIMIT
// are the same in both builds.
const bombAddressSpace = 4 << 30
