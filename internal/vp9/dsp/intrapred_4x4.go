// Copyright (c) 2026, The govpx authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence, in
// third_party/govpx/LICENSE.
//
// Derived from github.com/thesyncim/govpx v0.5.3, internal/vp9/dsp/intrapred_4x4.go.
// Where govpx cites a libvpx source file, that file is libvpx's, under the
// licence and patent grant in third_party/libvpx/.

package dsp

// VpxD207Predictor4x4 mirrors vpx_d207_predictor_4x4_c. Left-only.
func VpxD207Predictor4x4(dst []uint8, stride int, above, left []uint8) {
	_ = above
	I, J, K, L := int(left[0]), int(left[1]), int(left[2]), int(left[3])
	dst[0*stride+0] = avg2(I, J)
	dst[0*stride+2] = avg2(J, K)
	dst[0*stride+1] = avg3(I, J, K)
	dst[0*stride+3] = avg3(J, K, L)
	dst[1*stride+0] = avg2(J, K)
	dst[1*stride+1] = avg3(J, K, L)
	dst[1*stride+2] = avg2(K, L)
	dst[1*stride+3] = avg3(K, L, L)
	dst[2*stride+0] = avg2(K, L)
	dst[2*stride+1] = avg3(K, L, L)
	dst[2*stride+2] = uint8(L)
	dst[2*stride+3] = uint8(L)
	dst[3*stride+0] = uint8(L)
	dst[3*stride+1] = uint8(L)
	dst[3*stride+2] = uint8(L)
	dst[3*stride+3] = uint8(L)
}

// VpxD63Predictor4x4 mirrors vpx_d63_predictor_4x4_c. Above-only.
// Reads above[0..6].
func VpxD63Predictor4x4(dst []uint8, stride int, aboveFull, left []uint8) {
	_ = left
	above := aboveFull[1:]
	A, B, C, D := int(above[0]), int(above[1]), int(above[2]), int(above[3])
	E, F, G := int(above[4]), int(above[5]), int(above[6])
	dst[0*stride+0] = avg2(A, B)
	dst[0*stride+1] = avg2(B, C)
	dst[2*stride+0] = avg2(B, C)
	dst[0*stride+2] = avg2(C, D)
	dst[2*stride+1] = avg2(C, D)
	dst[0*stride+3] = avg2(D, E)
	dst[2*stride+2] = avg2(D, E)
	dst[2*stride+3] = avg2(E, F)
	dst[1*stride+0] = avg3(A, B, C)
	dst[1*stride+1] = avg3(B, C, D)
	dst[3*stride+0] = avg3(B, C, D)
	dst[1*stride+2] = avg3(C, D, E)
	dst[3*stride+1] = avg3(C, D, E)
	dst[1*stride+3] = avg3(D, E, F)
	dst[3*stride+2] = avg3(D, E, F)
	dst[3*stride+3] = avg3(E, F, G)
}

// VpxD45Predictor4x4 mirrors vpx_d45_predictor_4x4_c. Above-only.
// Note: differs from VP8 — last cell is the above_right pixel, not an
// AVG3.
func VpxD45Predictor4x4(dst []uint8, stride int, aboveFull, left []uint8) {
	_ = left
	above := aboveFull[1:]
	A, B, C, D := int(above[0]), int(above[1]), int(above[2]), int(above[3])
	E, F, G, H := int(above[4]), int(above[5]), int(above[6]), int(above[7])
	dst[0*stride+0] = avg3(A, B, C)
	dst[0*stride+1] = avg3(B, C, D)
	dst[1*stride+0] = avg3(B, C, D)
	dst[0*stride+2] = avg3(C, D, E)
	dst[1*stride+1] = avg3(C, D, E)
	dst[2*stride+0] = avg3(C, D, E)
	dst[0*stride+3] = avg3(D, E, F)
	dst[1*stride+2] = avg3(D, E, F)
	dst[2*stride+1] = avg3(D, E, F)
	dst[3*stride+0] = avg3(D, E, F)
	dst[1*stride+3] = avg3(E, F, G)
	dst[2*stride+2] = avg3(E, F, G)
	dst[3*stride+1] = avg3(E, F, G)
	dst[2*stride+3] = avg3(F, G, H)
	dst[3*stride+2] = avg3(F, G, H)
	dst[3*stride+3] = uint8(H) // differs from vp8 (which used avg3(G, H, H))
}

// VpxD117Predictor4x4 mirrors vpx_d117_predictor_4x4_c. Above + left,
// reads the corner byte.
func VpxD117Predictor4x4(dst []uint8, stride int, aboveFull, left []uint8) {
	I, J, K := int(left[0]), int(left[1]), int(left[2])
	X := int(aboveFull[0])
	above := aboveFull[1:]
	A, B, C, D := int(above[0]), int(above[1]), int(above[2]), int(above[3])
	dst[0*stride+0] = avg2(X, A)
	dst[2*stride+1] = avg2(X, A)
	dst[0*stride+1] = avg2(A, B)
	dst[2*stride+2] = avg2(A, B)
	dst[0*stride+2] = avg2(B, C)
	dst[2*stride+3] = avg2(B, C)
	dst[0*stride+3] = avg2(C, D)
	dst[3*stride+0] = avg3(K, J, I)
	dst[2*stride+0] = avg3(J, I, X)
	dst[1*stride+0] = avg3(I, X, A)
	dst[3*stride+1] = avg3(I, X, A)
	dst[1*stride+1] = avg3(X, A, B)
	dst[3*stride+2] = avg3(X, A, B)
	dst[1*stride+2] = avg3(A, B, C)
	dst[3*stride+3] = avg3(A, B, C)
	dst[1*stride+3] = avg3(B, C, D)
}

// VpxD135Predictor4x4 mirrors vpx_d135_predictor_4x4_c. Above + left,
// reads the corner byte. libvpx's DST(x, y) macro is column-then-row;
// we map that to dst[y*stride + x].
func VpxD135Predictor4x4(dst []uint8, stride int, aboveFull, left []uint8) {
	I, J, K, L := int(left[0]), int(left[1]), int(left[2]), int(left[3])
	X := int(aboveFull[0])
	above := aboveFull[1:]
	A, B, C, D := int(above[0]), int(above[1]), int(above[2]), int(above[3])
	// DST(0,3) = AVG3(J,K,L)
	dst[3*stride+0] = avg3(J, K, L)
	// DST(1,3) = DST(0,2) = AVG3(I,J,K)
	dst[3*stride+1] = avg3(I, J, K)
	dst[2*stride+0] = avg3(I, J, K)
	// DST(2,3) = DST(1,2) = DST(0,1) = AVG3(X,I,J)
	dst[3*stride+2] = avg3(X, I, J)
	dst[2*stride+1] = avg3(X, I, J)
	dst[1*stride+0] = avg3(X, I, J)
	// DST(3,3) = DST(2,2) = DST(1,1) = DST(0,0) = AVG3(A,X,I)
	dst[3*stride+3] = avg3(A, X, I)
	dst[2*stride+2] = avg3(A, X, I)
	dst[1*stride+1] = avg3(A, X, I)
	dst[0*stride+0] = avg3(A, X, I)
	// DST(3,2) = DST(2,1) = DST(1,0) = AVG3(B,A,X)
	dst[2*stride+3] = avg3(B, A, X)
	dst[1*stride+2] = avg3(B, A, X)
	dst[0*stride+1] = avg3(B, A, X)
	// DST(3,1) = DST(2,0) = AVG3(C,B,A)
	dst[1*stride+3] = avg3(C, B, A)
	dst[0*stride+2] = avg3(C, B, A)
	// DST(3,0) = AVG3(D,C,B)
	dst[0*stride+3] = avg3(D, C, B)
}

// VpxD153Predictor4x4 mirrors vpx_d153_predictor_4x4_c. Above + left,
// reads the corner byte. libvpx's DST(x, y) maps to dst[y*stride + x].
func VpxD153Predictor4x4(dst []uint8, stride int, aboveFull, left []uint8) {
	I, J, K, L := int(left[0]), int(left[1]), int(left[2]), int(left[3])
	X := int(aboveFull[0])
	above := aboveFull[1:]
	A, B, C := int(above[0]), int(above[1]), int(above[2])
	// DST(0,0) = DST(2,1) = AVG2(I, X)
	dst[0*stride+0] = avg2(I, X)
	dst[1*stride+2] = avg2(I, X)
	// DST(0,1) = DST(2,2) = AVG2(J, I)
	dst[1*stride+0] = avg2(J, I)
	dst[2*stride+2] = avg2(J, I)
	// DST(0,2) = DST(2,3) = AVG2(K, J)
	dst[2*stride+0] = avg2(K, J)
	dst[3*stride+2] = avg2(K, J)
	// DST(0,3) = AVG2(L, K)
	dst[3*stride+0] = avg2(L, K)
	// DST(3,0) = AVG3(A, B, C)
	dst[0*stride+3] = avg3(A, B, C)
	// DST(2,0) = AVG3(X, A, B)
	dst[0*stride+2] = avg3(X, A, B)
	// DST(1,0) = DST(3,1) = AVG3(I, X, A)
	dst[0*stride+1] = avg3(I, X, A)
	dst[1*stride+3] = avg3(I, X, A)
	// DST(1,1) = DST(3,2) = AVG3(J, I, X)
	dst[1*stride+1] = avg3(J, I, X)
	dst[2*stride+3] = avg3(J, I, X)
	// DST(1,2) = DST(3,3) = AVG3(K, J, I)
	dst[2*stride+1] = avg3(K, J, I)
	dst[3*stride+3] = avg3(K, J, I)
	// DST(1,3) = AVG3(L, K, J)
	dst[3*stride+1] = avg3(L, K, J)
}
