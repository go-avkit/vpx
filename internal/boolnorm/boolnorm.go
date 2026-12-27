// Package boolnorm gives the shift that renormalises the range of the VP8 and VP9 boolean decoders.
//
// After each decoded bit the range is shifted left until its top bit is set again. The shift is
// the number of leading zeros of the range seen as a byte. libvpx reads it from a 256-byte table
// (vp8_norm in vp8/common/entropy.c, vpx_norm in vpx_dsp/prob.c).
//
// Go has an instruction for it on arm64 (CLZ) and at GOAMD64=v3 (LZCNT), and there Shift is
// bits.LeadingZeros8. Below v3 the compiler can only use BSR, which some amd64 processors run
// slowly, and there Shift reads a table as libvpx does.
//
// The compiler does not know that the result is small, so a caller that writes x << s gets a
// compare and a mask against shifts past the width of x. Written x << (s & 31) for 32 bits, or
// x << (s & 63) for 64, the same shift is one instruction.
package boolnorm
