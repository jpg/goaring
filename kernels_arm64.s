// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

#include "textflag.h"
#include "neon_arm64.h"

// All of these work on 64 bytes at a time in V16 to V19 and count in the same
// pass. A byte has at most 8 bits set, so the byte counts of four vectors add up
// to at most 32, and those of four such steps, to at most 128. That fits in a
// byte, so the sideways sum is needed only once every 256 bytes.

// COUNT adds the byte counts of V16 to V19 to those in V24.
#define COUNT COUNTIN(V24)

#define COUNTIN(SUMS) \
	VCNT V16.B16, V20.B16          \
	VCNT V17.B16, V21.B16          \
	VCNT V18.B16, V22.B16          \
	VCNT V19.B16, V23.B16          \
	VADD V20.B16, V21.B16, V20.B16 \
	VADD V22.B16, V23.B16, V22.B16 \
	VADD V20.B16, V22.B16, V20.B16 \
	VADD V20.B16, SUMS.B16, SUMS.B16

// SUM adds the bytes of V24 to R4, and clears V24.
#define SUM \
	VUADDLV V24.B16, V25           \
	FMOVD   F25, R5                \
	ADD     R5, R4, R4             \
	VEOR    V24.B16, V24.B16, V24.B16

// LOAD reads the next 64 bytes of x and y and combines them with OP, which
// computes its third argument as the second op the first.
#define LOAD(OP) \
	VLD1.P 64(R1), [V0.B16, V1.B16, V2.B16, V3.B16] \
	VLD1.P 64(R2), [V4.B16, V5.B16, V6.B16, V7.B16] \
	OP     V4.B16, V0.B16, V16.B16 \
	OP     V5.B16, V1.B16, V17.B16 \
	OP     V6.B16, V2.B16, V18.B16 \
	OP     V7.B16, V3.B16, V19.B16

// LOADANDNOT does the same for x without y.
#define LOADANDNOT \
	VLD1.P 64(R1), [V0.B16, V1.B16, V2.B16, V3.B16] \
	VLD1.P 64(R2), [V4.B16, V5.B16, V6.B16, V7.B16] \
	ANDNOT(4, 0, 16)               \
	ANDNOT(5, 1, 17)               \
	ANDNOT(6, 2, 18)               \
	ANDNOT(7, 3, 19)

#define STORE \
	VST1.P [V16.B16, V17.B16, V18.B16, V19.B16], 64(R0)

// STEPS makes the whole of a bitset with LOADS, which reads the next 64 bytes, and
// counts it in R4.
#define STEPS(LOADS) \
	MOVD $32, R3                   \
	MOVD ZR, R4                    \
	VEOR V24.B16, V24.B16, V24.B16 \
loop: \
	LOADS                          \
	STORE                          \
	COUNT                          \
	LOADS                          \
	STORE                          \
	COUNT                          \
	LOADS                          \
	STORE                          \
	COUNT                          \
	LOADS                          \
	STORE                          \
	COUNT                          \
	SUM                            \
	SUBS $1, R3, R3                \
	BNE  loop

// COMBINE is the body of a function that combines x and y with LOADS, a LOAD.
#define COMBINE(LOADS) \
	MOVD dst+0(FP), R0             \
	MOVD x+8(FP), R1               \
	MOVD y+16(FP), R2              \
	STEPS(LOADS)                   \
	MOVD R4, ret+24(FP)            \
	RET

// WITH combines V16 to V19 with the next 64 bytes from R.
#define WITH(OP, R) \
	VLD1.P 64(R), [V0.B16, V1.B16, V2.B16, V3.B16] \
	OP     V0.B16, V16.B16, V16.B16 \
	OP     V1.B16, V17.B16, V17.B16 \
	OP     V2.B16, V18.B16, V18.B16 \
	OP     V3.B16, V19.B16, V19.B16

// LOADEIGHT reads the next 64 bytes of eight bitsets and combines them with OP.
#define LOADEIGHT(OP) \
	VLD1.P 64(R6), [V16.B16, V17.B16, V18.B16, V19.B16] \
	WITH(OP, R7)                   \
	WITH(OP, R8)                   \
	WITH(OP, R9)                   \
	WITH(OP, R10)                  \
	WITH(OP, R11)                  \
	WITH(OP, R12)                  \
	WITH(OP, R13)

// EIGHT is the body of a function that combines eight bitsets with LOADS, a LOADEIGHT.
#define EIGHT(LOADS) \
	MOVD dst+0(FP), R0             \
	MOVD xs+8(FP), R1              \
	LDP  0(R1), (R6, R7)           \
	LDP  16(R1), (R8, R9)          \
	LDP  32(R1), (R10, R11)        \
	LDP  48(R1), (R12, R13)        \
	STEPS(LOADS)                   \
	MOVD R4, ret+16(FP)            \
	RET

// func andNEON(dst, x, y *words) int
TEXT ·andNEON(SB), NOSPLIT, $0-32
	COMBINE(LOAD(VAND))

// func orNEON(dst, x, y *words) int
TEXT ·orNEON(SB), NOSPLIT, $0-32
	COMBINE(LOAD(VORR))

// func xorNEON(dst, x, y *words) int
TEXT ·xorNEON(SB), NOSPLIT, $0-32
	COMBINE(LOAD(VEOR))

// func andNotNEON(dst, x, y *words) int
TEXT ·andNotNEON(SB), NOSPLIT, $0-32
	COMBINE(LOADANDNOT)

// func andEightNEON(dst *words, xs *[8]*words) int
TEXT ·andEightNEON(SB), NOSPLIT, $0-24
	EIGHT(LOADEIGHT(VAND))

// func orEightNEON(dst *words, xs *[8]*words) int
TEXT ·orEightNEON(SB), NOSPLIT, $0-24
	EIGHT(LOADEIGHT(VORR))

// func andCountNEON(x, y *words) int
TEXT ·andCountNEON(SB), NOSPLIT, $0-24
	MOVD x+0(FP), R1
	MOVD y+8(FP), R2
	MOVD $32, R3
	MOVD ZR, R4
	VEOR V24.B16, V24.B16, V24.B16

loop:
	LOAD(VAND)
	COUNT
	LOAD(VAND)
	COUNT
	LOAD(VAND)
	COUNT
	LOAD(VAND)
	COUNT
	SUM
	SUBS $1, R3, R3
	BNE  loop
	MOVD R4, ret+16(FP)
	RET

// POPCOUNT adds the byte counts of the next 128 bytes to those in V24 and V25.
#define POPCOUNT \
	VLD1.P 64(R1), [V16.B16, V17.B16, V18.B16, V19.B16] \
	COUNTIN(V24)                                        \
	VLD1.P 64(R1), [V16.B16, V17.B16, V18.B16, V19.B16] \
	COUNTIN(V25)

// func popcountNEON(w *uint64, blocks int) int
//
// With so little else to do, it helps to add to two vectors in turn, to sum them
// only every 512 bytes, and to keep the total in a vector, V26, until the end.
TEXT ·popcountNEON(SB), NOSPLIT, $0-24
	MOVD w+0(FP), R1
	MOVD blocks+8(FP), R3
	VEOR V24.B16, V24.B16, V24.B16
	VEOR V25.B16, V25.B16, V25.B16
	VEOR V26.B16, V26.B16, V26.B16
	ADD  $1, R3, R4
	LSR  $1, R4, R4   // the pairs of blocks, the first of which may lack one
	TBNZ $0, R3, half

loop:
	POPCOUNT
	POPCOUNT

half:
	POPCOUNT
	POPCOUNT
	VUADDLV V24.B16, V24
	VUADDLV V25.B16, V25
	VADD V24.D2, V26.D2, V26.D2
	VADD V25.D2, V26.D2, V26.D2
	VEOR V24.B16, V24.B16, V24.B16
	VEOR V25.B16, V25.B16, V25.B16
	SUBS $1, R4, R4
	BNE  loop
	VMOV V26.D[0], R4
	MOVD R4, ret+16(FP)
	RET

// func increasingNEON(a *uint16, n int) bool
TEXT ·increasingNEON(SB), NOSPLIT, $0-17
	MOVD a+0(FP), R1
	MOVD n+8(FP), R3
	ADD  $2, R1, R2
	VEOR V24.B16, V24.B16, V24.B16

	// R3 is the pairs of neighbours left to compare, V24 has a bit set once a value
	// is not below the next.
	SUB  $1, R3, R3
	SUBS $32, R3, R3
	BLT  rest

loop:
	VLD1.P 64(R1), [V0.H8, V1.H8, V2.H8, V3.H8]
	VLD1.P 64(R2), [V4.H8, V5.H8, V6.H8, V7.H8]
	CMHSH(4, 0, 0)
	CMHSH(5, 1, 1)
	CMHSH(6, 2, 2)
	CMHSH(7, 3, 3)
	VORR   V0.B16, V1.B16, V0.B16
	VORR   V2.B16, V3.B16, V2.B16
	VORR   V0.B16, V2.B16, V0.B16
	VORR   V0.B16, V24.B16, V24.B16
	SUBS   $32, R3, R3
	BGE    loop

rest:
	ADDS $32, R3, R3
	BEQ  done

vector:
	SUBS $8, R3, R3
	BGE  whole
	ADD  R3<<1, R1, R1 // the last vector takes in some pairs again
	ADD  R3<<1, R2, R2
	MOVD ZR, R3

whole:
	VLD1.P 16(R1), [V0.H8]
	VLD1.P 16(R2), [V4.H8]
	CMHSH(4, 0, 0)
	VORR   V0.B16, V24.B16, V24.B16
	CBNZ   R3, vector

done:
	UMAXVH(24, 24)
	FMOVS  F24, R0
	CMP    $0, R0
	CSET   EQ, R0
	MOVB   R0, ret+16(FP)
	RET
