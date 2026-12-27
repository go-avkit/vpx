//go:build !amd64 || amd64.v3

package boolnorm

import "math/bits"

// Shift returns the number of leading zeros of the low byte of rng, 8 when that byte is 0.
func Shift(rng uint32) uint8 { return uint8(bits.LeadingZeros8(uint8(rng))) }
