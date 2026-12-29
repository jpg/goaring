// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

#include "textflag.h"

// Arrays with bitsets. SI is the place in the array, R8 the last place with a
// whole vector of 32 values left, and DI the bitset.

// WINDOW loads a vector of values in Z0 and looks up those that are within 2,048
// of the bitset word of the first. In a long array that is usually all of them. K1
// gets the lanes that were looked up, and K2 those whose bit, xored with Z9, is
// set. The window ends inside the bitset, so it may start before the first value.
// The shift turns the bit of each value to the bottom of its lane.
#define WINDOW \
	MOVWLZX      (SI), AX       \
	SHRL         $6, AX         \
	MOVL         $992, BX       \
	CMPL         AX, BX         \
	CMOVLHI      BX, AX         \
	LEAQ         (DI)(AX*8), BX \
	SHLL         $6, AX         \
	VPBROADCASTW AX, Z1         \
	VMOVDQU16    (SI), Z0       \
	VPSUBW       Z1, Z0, Z1     \
	VPCMPUW      $1, Z8, Z1, K1 \
	VPSRLW       $4, Z1, Z2     \
	VMOVDQA64    Z2, Z3         \
	VMOVDQU64    (BX), Z4       \
	VPERMI2W     64(BX), Z4, Z2 \
	VMOVDQU64    128(BX), Z5    \
	VPERMI2W     192(BX), Z5, Z3 \
	VPTESTMW     Z7, Z1, K2     \
	VMOVDQU16    Z3, K2, Z2     \
	VPSHRDVW     Z0, Z2, Z2 \
	VPXORQ       Z9, Z2, Z2     \
	VPTESTMW     Z6, Z2, K1, K2

#define CONSTANTS \
	VPBROADCASTD ·lanes1(SB), Z6 \
	VPSLLW       $10, Z6, Z7     \
	VPSLLW       $11, Z6, Z8

// NEXT moves past the values that were looked up, and loops if a vector is left.
#define NEXT \
	KMOVD   K1, AX         \
	CMPL    AX, $-1        \
	JNE     some           \
	ADDQ    $64, SI        \
	CMPQ    SI, R8         \
	JLS     loop           \
	JMP     done           \
some: \
	POPCNTL AX, AX         \
	LEAQ    (SI)(AX*2), SI \
	CMPQ    SI, R8         \
	JLS     loop

// func countBitsAVX512(a *uint16, n int, w *words) (k, i int)
TEXT ·countBitsAVX512(SB), NOSPLIT, $0-40
	MOVQ  a+0(FP), SI
	MOVQ  n+8(FP), R8
	MOVQ  w+16(FP), DI
	LEAQ  -64(SI)(R8*2), R8
	XORL  CX, CX
	CONSTANTS
	VPXOR Y9, Y9, Y9

loop:
	WINDOW
	KMOVD   K2, AX
	POPCNTL AX, AX
	ADDQ    AX, CX
	NEXT

done:
	MOVQ CX, k+24(FP)
	SUBQ a+0(FP), SI
	SHRQ $1, SI
	MOVQ SI, i+32(FP)
	VZEROUPPER
	RET

// func filterBitsAVX512(dst, a *uint16, n int, w *words, flip uint64) (k, i int)
//
// It writes whole vectors, but never further into dst than it has read in a.
TEXT ·filterBitsAVX512(SB), NOSPLIT, $0-56
	MOVQ         dst+0(FP), DX
	MOVQ         a+8(FP), SI
	MOVQ         n+16(FP), R8
	MOVQ         w+24(FP), DI
	LEAQ         -64(SI)(R8*2), R8
	CONSTANTS
	VPBROADCASTQ flip+32(FP), Z9

loop:
	WINDOW
	VPCOMPRESSW.Z Z0, K2, Z0
	VMOVDQU16     Z0, (DX)
	KMOVD         K2, AX
	POPCNTL       AX, AX
	LEAQ          (DX)(AX*2), DX
	NEXT

done:
	SUBQ dst+0(FP), DX
	SHRQ $1, DX
	MOVQ DX, k+40(FP)
	SUBQ a+8(FP), SI
	SHRQ $1, SI
	MOVQ SI, i+48(FP)
	VZEROUPPER
	RET
