// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

#include "textflag.h"

// Bitsets. The bits of a byte are counted by looking up its halves in Y14. Y15
// has the low half of every byte.
#define NIBBLES \
	VBROADCASTI128 ·nibbleCounts(SB), Y14 \
	VPBROADCASTD   ·lowNibbles(SB), Y15   \
	VPXOR          Y12, Y12, Y12          \
	VPXOR          Y13, Y13, Y13

// COUNT adds the byte counts of V to those in Y4.
#define COUNT(V) \
	VPAND   Y15, V, Y8    \
	VPSRLW  $4, V, V      \
	VPAND   Y15, V, V     \
	VPSHUFB Y8, Y14, Y8   \
	VPSHUFB V, Y14, V     \
	VPADDB  Y8, Y4, Y4    \
	VPADDB  V, Y4, Y4

// COUNT8 adds the bits of Y0 to Y3, and what LOAD puts there next, to the sums in
// Y13. A byte counts at most 8 for each vector, so 64 in all.
#define COUNT8(LOAD) \
	VPXOR   Y4, Y4, Y4    \
	COUNT(Y0)             \
	COUNT(Y1)             \
	COUNT(Y2)             \
	COUNT(Y3)             \
	LOAD                  \
	COUNT(Y0)             \
	COUNT(Y1)             \
	COUNT(Y2)             \
	COUNT(Y3)             \
	VPSADBW Y12, Y4, Y4   \
	VPADDQ  Y4, Y13, Y13

// SUM adds the sums up in AX.
#define SUM \
	VEXTRACTI128 $1, Y13, X4 \
	VPADDQ  X4, X13, X13     \
	VPSRLDQ $8, X13, X4      \
	VPADDQ  X4, X13, X13     \
	VMOVQ   X13, AX

#define LOAD4(OP, AT) \
	VMOVDQU AT+0(SI)(BX*1), Y0   \
	VMOVDQU AT+32(SI)(BX*1), Y1  \
	VMOVDQU AT+64(SI)(BX*1), Y2  \
	VMOVDQU AT+96(SI)(BX*1), Y3  \
	OP(AT+0(DX)(BX*1), Y0)       \
	OP(AT+32(DX)(BX*1), Y1)      \
	OP(AT+64(DX)(BX*1), Y2)      \
	OP(AT+96(DX)(BX*1), Y3)

#define STORE4(AT) \
	VMOVDQU Y0, AT+0(DI)(BX*1)   \
	VMOVDQU Y1, AT+32(DI)(BX*1)  \
	VMOVDQU Y2, AT+64(DI)(BX*1)  \
	VMOVDQU Y3, AT+96(DI)(BX*1)

#define AND(Y, X) VPAND Y, X, X
#define OR(Y, X) VPOR Y, X, X
#define XOR(Y, X) VPXOR Y, X, X

#define ANDNOT(Y, X) \
	VMOVDQU Y, Y5    \
	VPANDN  X, Y5, X

// NEXT4 is the LOAD of COUNT8 when combining.
#define NEXT4(OP) \
	LOAD4(OP, 128)   \
	STORE4(128)

#define COMBINE(OP) \
	MOVQ dst+0(FP), DI   \
	MOVQ x+8(FP), SI     \
	MOVQ y+16(FP), DX    \
	XORL BX, BX          \
	NIBBLES              \
loop: \
	LOAD4(OP, 0)         \
	STORE4(0)            \
	COUNT8(NEXT4(OP))    \
	ADDQ $256, BX        \
	CMPQ BX, $8192       \
	JNE  loop            \
	SUM                  \
	MOVQ AX, ret+24(FP)  \
	VZEROUPPER           \
	RET

// WITH4 combines Y0 to Y3 with the 128 bytes at AT in the bitset at R.
#define WITH4(OP, R, AT) \
	OP(AT+0(R)(BX*1), Y0)  \
	OP(AT+32(R)(BX*1), Y1) \
	OP(AT+64(R)(BX*1), Y2) \
	OP(AT+96(R)(BX*1), Y3)

// LOADEIGHT4 is LOAD4 for eight bitsets, and stores the result.
#define LOADEIGHT4(OP, AT) \
	LOAD4(OP, AT)      \
	WITH4(OP, R8, AT)  \
	WITH4(OP, R9, AT)  \
	WITH4(OP, R10, AT) \
	WITH4(OP, R11, AT) \
	WITH4(OP, R12, AT) \
	WITH4(OP, R13, AT) \
	STORE4(AT)

// EIGHT is the body of a function that combines eight bitsets with OP.
#define EIGHT(OP) \
	MOVQ dst+0(FP), DI   \
	MOVQ xs+8(FP), CX    \
	MOVQ 0(CX), SI       \
	MOVQ 8(CX), DX       \
	MOVQ 16(CX), R8      \
	MOVQ 24(CX), R9      \
	MOVQ 32(CX), R10     \
	MOVQ 40(CX), R11     \
	MOVQ 48(CX), R12     \
	MOVQ 56(CX), R13     \
	XORL BX, BX          \
	NIBBLES              \
loop: \
	LOADEIGHT4(OP, 0)           \
	COUNT8(LOADEIGHT4(OP, 128)) \
	ADDQ $256, BX        \
	CMPQ BX, $8192       \
	JNE  loop            \
	SUM                  \
	MOVQ AX, ret+16(FP)  \
	VZEROUPPER           \
	RET

// func andAVX2(dst, x, y *words) int
TEXT ·andAVX2(SB), NOSPLIT, $0-32
	COMBINE(AND)

// func orAVX2(dst, x, y *words) int
TEXT ·orAVX2(SB), NOSPLIT, $0-32
	COMBINE(OR)

// func xorAVX2(dst, x, y *words) int
TEXT ·xorAVX2(SB), NOSPLIT, $0-32
	COMBINE(XOR)

// func andNotAVX2(dst, x, y *words) int
TEXT ·andNotAVX2(SB), NOSPLIT, $0-32
	COMBINE(ANDNOT)

// func andEightAVX2(dst *words, xs *[8]*words) int
TEXT ·andEightAVX2(SB), NOSPLIT, $0-24
	EIGHT(AND)

// func orEightAVX2(dst *words, xs *[8]*words) int
TEXT ·orEightAVX2(SB), NOSPLIT, $0-24
	EIGHT(OR)

// func andCountAVX2(x, y *words) int
TEXT ·andCountAVX2(SB), NOSPLIT, $0-24
	MOVQ x+0(FP), SI
	MOVQ y+8(FP), DX
	XORL BX, BX
	NIBBLES

loop:
	LOAD4(AND, 0)
	COUNT8(LOAD4(AND, 128))
	ADDQ $256, BX
	CMPQ BX, $8192
	JNE  loop
	SUM
	MOVQ AX, ret+16(FP)
	VZEROUPPER
	RET

#define NONE(Y, X)

// func popcountAVX2(w *uint64, blocks int) int
TEXT ·popcountAVX2(SB), NOSPLIT, $0-24
	MOVQ w+0(FP), SI
	MOVQ blocks+8(FP), CX
	XORL BX, BX
	NIBBLES

loop:
	LOAD4(NONE, 0)
	COUNT8(LOAD4(NONE, 128))
	ADDQ $256, BX
	DECQ CX
	JNE  loop
	SUM
	MOVQ AX, ret+16(FP)
	VZEROUPPER
	RET

// func increasingAVX2(a *uint16, blocks int) bool
//
// A value is out of order if the greater of it and the next is itself.
TEXT ·increasingAVX2(SB), NOSPLIT, $0-17
	MOVQ  a+0(FP), SI
	MOVQ  blocks+8(FP), CX
	VPXOR Y4, Y4, Y4

loop:
	VMOVDQU  (SI), Y0
	VPMAXUW  2(SI), Y0, Y1
	VPCMPEQW Y0, Y1, Y1
	VPOR     Y1, Y4, Y4
	ADDQ     $32, SI
	DECQ     CX
	JNE      loop
	VPTEST   Y4, Y4
	SETEQ    ret+16(FP)
	VZEROUPPER
	RET

// func checkRunsAVX2(rs *run, blocks int) (card int, ok bool)
//
// A run is two lanes, the first value and how many more. Sums are of 32 bits, so
// that they cannot overflow.
TEXT ·checkRunsAVX2(SB), NOSPLIT, $0-25
	MOVQ         rs+0(FP), SI
	MOVQ         blocks+8(FP), CX
	MOVQ         CX, DX
	SHLQ         $3, DX             // the first value of each run
	VPBROADCASTD ·lowWords(SB), Y15
	VPBROADCASTD ·one(SB), Y14
	VPXOR        Y13, Y13, Y13      // how many more
	VPXOR        Y12, Y12, Y12      // the last values, for a bit past the 16th
	VPCMPEQD     Y11, Y11, Y11      // whether there is a gap

loop:
	VMOVDQU  (SI), Y0
	VPAND    4(SI), Y15, Y3
	VPSRLD   $16, Y0, Y1
	VPAND    Y15, Y0, Y0
	VPADDD   Y1, Y13, Y13
	VPADDD   Y1, Y0, Y0
	VPOR     Y0, Y12, Y12
	VPADDD   Y14, Y0, Y0
	VPCMPGTD Y0, Y3, Y3 // the next first value is after the end
	VPAND    Y3, Y11, Y11
	ADDQ     $32, SI
	DECQ     CX
	JNE      loop

	VEXTRACTI128 $1, Y13, X0
	VPADDD       X0, X13, X13
	VPSHUFD      $0x4e, X13, X0
	VPADDD       X0, X13, X13
	VPSHUFD      $0xb1, X13, X0
	VPADDD       X0, X13, X13
	VMOVD        X13, AX
	ADDQ         DX, AX
	MOVQ         AX, card+16(FP)
	VPSRLD       $16, Y12, Y12
	VPCMPEQD     Y0, Y0, Y0
	VPXOR        Y0, Y11, Y11
	VPOR         Y12, Y11, Y11
	VPTEST       Y11, Y11
	SETEQ        ok+24(FP)
	VZEROUPPER
	RET

// The merges. SI and DI are the places in x and y, R8 and R9 are the last places
// with a whole vector of 16 values left, and DX is the place in dst.
#define ENDS \
	LEAQ -32(SI)(R8*2), R8 \
	LEAQ -32(DI)(R9*2), R9

// MATCH compares the vector of x with that of y, every value with every other. It
// has four values of y at a time in all four parts of a vector, which a load can
// do by itself, and x in Y0 to Y3 with the values of each part moved round by 0
// to 3 places. Y4 to Y7 get the lanes of each that are in y.
#define MATCH \
	VMOVDQU  (SI), Y0            \
	VPSHUFB  Y14, Y0, Y1         \
	VPSHUFD  $0xb1, Y0, Y2       \
	VPSHUFB  Y15, Y0, Y3         \
	VPBROADCASTQ (DI), Y8        \
	VPCMPEQW Y8, Y0, Y4          \
	VPCMPEQW Y8, Y1, Y5          \
	VPCMPEQW Y8, Y2, Y6          \
	VPCMPEQW Y8, Y3, Y7          \
	VPBROADCASTQ 8(DI), Y8       \
	MATCH4                       \
	VPBROADCASTQ 16(DI), Y8      \
	MATCH4                       \
	VPBROADCASTQ 24(DI), Y8      \
	MATCH4

#define MATCH4 \
	VPCMPEQW Y8, Y0, Y9  \
	VPCMPEQW Y8, Y1, Y10 \
	VPCMPEQW Y8, Y2, Y11 \
	VPCMPEQW Y8, Y3, Y12 \
	VPOR     Y9, Y4, Y4  \
	VPOR     Y10, Y5, Y5 \
	VPOR     Y11, Y6, Y6 \
	VPOR     Y12, Y7, Y7

// MATCHED moves the lanes of Y4 to Y7 back and leaves a mask of them in AX.
#define MATCHED \
	VPSHUFB      Y15, Y5, Y5   \
	VPSHUFD      $0xb1, Y6, Y6 \
	VPSHUFB      Y14, Y7, Y7   \
	VPOR         Y5, Y4, Y4    \
	VPOR         Y7, Y6, Y6    \
	VPOR         Y6, Y4, Y4    \
	VEXTRACTI128 $1, Y4, X5    \
	VPACKSSWB    X5, X4, X4    \
	VPMOVMSKB    X4, AX

#define TURNS \
	VBROADCASTI128 ·turnOne(SB), Y14   \
	VBROADCASTI128 ·turnThree(SB), Y15

// COMPACT stores the lanes of V whose bits are set in AX at DX, and leaves the
// place after them in R12. R10 and R11 are the tables. It writes whole vectors.
#define COMPACT(V, XV) \
	MOVBLZX      AX, BX           \
	SHRL         $8, AX           \
	MOVBQZX      (R11)(BX*1), R12 \
	MOVBQZX      (R11)(AX*1), R13 \
	SHLL         $4, BX           \
	SHLL         $4, AX           \
	VEXTRACTI128 $1, V, X9        \
	VPSHUFB      (R10)(BX*1), XV, X8 \
	VPSHUFB      (R10)(AX*1), X9, X9 \
	LEAQ         (DX)(R12*2), R12 \
	VMOVDQU      X8, (DX)         \
	VMOVDQU      X9, (R12)        \
	LEAQ         (R12)(R13*2), R12

#define TABLES \
	LEAQ ·compact(SB), R10    \
	LEAQ ·compactLen(SB), R11

// ADVANCE moves past the vector of x, of y, or of both, whichever has the smaller
// last value. It leaves the flags of comparing that of x with that of y.
#define ADVANCE \
	MOVWLZX 30(SI), AX \
	MOVWLZX 30(DI), BX \
	CMPL    AX, BX     \
	LEAQ    32(SI), AX \
	LEAQ    32(DI), BX \
	CMOVQLS AX, SI     \
	CMOVQCC BX, DI

// AGAIN loops while x and y both have a vector left.
#define AGAIN \
	CMPQ SI, R8 \
	JHI  done   \
	CMPQ DI, R9 \
	JLS  loop

// func mergeAndAVX2(dst, x, y *uint16, nx, ny int) (k, i, j int)
TEXT ·mergeAndAVX2(SB), NOSPLIT, $0-64
	MOVQ dst+0(FP), DX
	MOVQ x+8(FP), SI
	MOVQ y+16(FP), DI
	MOVQ nx+24(FP), R8
	MOVQ ny+32(FP), R9
	ENDS
	TURNS
	TABLES

loop:
	MATCH
	MATCHED
	COMPACT(Y0, X0)
	MOVQ R12, DX
	ADVANCE
	AGAIN

done:
	SUBQ dst+0(FP), DX
	SHRQ $1, DX
	MOVQ DX, k+40(FP)
	SUBQ x+8(FP), SI
	SHRQ $1, SI
	MOVQ SI, i+48(FP)
	SUBQ y+16(FP), DI
	SHRQ $1, DI
	MOVQ DI, j+56(FP)
	VZEROUPPER
	RET

// func mergeAndCountAVX2(x, y *uint16, nx, ny int) (k, i, j int)
//
// Each value of x equals at most one of y, so the matches can be counted where
// they are. An array has too few values for the count of a lane to overflow.
TEXT ·mergeAndCountAVX2(SB), NOSPLIT, $0-56
	MOVQ  x+0(FP), SI
	MOVQ  y+8(FP), DI
	MOVQ  nx+16(FP), R8
	MOVQ  ny+24(FP), R9
	ENDS
	TURNS
	VPXOR Y13, Y13, Y13

loop:
	MATCH
	VPSUBW Y4, Y13, Y13 // a lane that is set is -1
	VPSUBW Y5, Y13, Y13
	VPSUBW Y6, Y13, Y13
	VPSUBW Y7, Y13, Y13
	ADVANCE
	AGAIN

done:
	VPXOR        Y0, Y0, Y0
	VPUNPCKLWD   Y0, Y13, Y1
	VPUNPCKHWD   Y0, Y13, Y2
	VPADDD       Y2, Y1, Y1
	VEXTRACTI128 $1, Y1, X2
	VPADDD       X2, X1, X1
	VPSHUFD      $0x4e, X1, X2
	VPADDD       X2, X1, X1
	VPSHUFD      $0xb1, X1, X2
	VPADDD       X2, X1, X1
	VMOVD        X1, AX
	MOVQ         AX, k+32(FP)
	SUBQ         x+0(FP), SI
	SHRQ         $1, SI
	MOVQ         SI, i+40(FP)
	SUBQ         y+8(FP), DI
	SHRQ         $1, DI
	MOVQ         DI, j+48(FP)
	VZEROUPPER
	RET

// func mergeAndNotAVX2(dst, x, y *uint16, nx, ny int) (k, i, j int)
//
// CX has the lanes of Y0 seen in y so far. What is left of Y0 is written every
// time, but kept only when x moves on.
TEXT ·mergeAndNotAVX2(SB), NOSPLIT, $0-64
	MOVQ dst+0(FP), DX
	MOVQ x+8(FP), SI
	MOVQ y+16(FP), DI
	MOVQ nx+24(FP), R8
	MOVQ ny+32(FP), R9
	ENDS
	TURNS
	TABLES
	XORL CX, CX

loop:
	MATCH
	MATCHED
	ORL     AX, CX
	MOVL    CX, AX
	XORL    $0xffff, AX
	COMPACT(Y0, X0)
	XORL    R13, R13
	ADVANCE
	CMOVQLS R12, DX
	CMOVLLS R13, CX
	AGAIN

done:
	SUBQ dst+0(FP), DX
	SHRQ $1, DX
	MOVQ DX, k+40(FP)
	SUBQ x+8(FP), SI
	SHRQ $1, SI
	MOVQ SI, i+48(FP)
	SUBQ y+16(FP), DI
	SHRQ $1, DI
	MOVQ DI, j+56(FP)
	VZEROUPPER
	RET

// The merges that keep values of both. With y reversed, the smaller of each pair
// of lanes are the 16 smallest values of the two vectors, and need only be
// sorted. How many came from x says how far to move in each.

// HALVES sorts pairs of lanes that are apart, given Y2 with the lanes of each
// pair exchanged in Y3, and a mask of the upper dword of each pair.
#define HALVES(UPPER) \
	VPMINUW  Y3, Y2, Y4        \
	VPMAXUW  Y3, Y2, Y3        \
	VPBLENDD UPPER, Y3, Y4, Y2

// TAKE puts the 16 smallest values of x and y in Y2 in order, and moves past them.
// Y6 gets the value before each, where Y5 has the values before those.
#define TAKE \
	VMOVDQU    (SI), Y0           \
	VMOVDQU    (DI), Y1           \
	VPERM2I128 $0x01, Y1, Y1, Y1  \
	VPSHUFB    Y15, Y1, Y1        \
	VPMINUW    Y1, Y0, Y2         \
	VPCMPEQW   Y0, Y2, Y7         \
	VPMOVMSKB  Y7, AX             \
	POPCNTL    AX, AX             \
	ADDQ       AX, SI             \
	NEGQ       AX                 \
	LEAQ       32(DI)(AX*1), DI   \
	VPERM2I128 $0x01, Y2, Y2, Y3  \
	HALVES($0xf0)                 \
	VPSHUFD    $0x4e, Y2, Y3      \
	HALVES($0xcc)                 \
	VPSHUFD    $0xb1, Y2, Y3      \
	HALVES($0xaa)                 \
	VPSRLD     $16, Y2, Y3        \
	VPSLLD     $16, Y2, Y4        \
	VPOR       Y4, Y3, Y3         \
	VPMINUW    Y3, Y2, Y4         \
	VPMAXUW    Y3, Y2, Y3         \
	VPBLENDW   $0xaa, Y3, Y4, Y2  \
	VPERM2I128 $0x21, Y2, Y5, Y6  \
	VPALIGNR   $14, Y6, Y2, Y6    \
	VMOVDQA    Y2, Y5

// SORTING loads the constant, and a vector for Y5 whose values are not the first
// of either array.
#define SORTING \
	VBROADCASTI128 ·turnRound(SB), Y15 \
	MOVWLZX (SI), AX      \
	MOVWLZX (DI), BX      \
	CMPL    AX, BX        \
	CMOVLHI BX, AX        \
	NOTL    AX            \
	VMOVD   AX, X5        \
	VPBROADCASTW X5, Y5

// EQUAL leaves a mask of the lanes of Y2 that equal those of Y6 in AX.
#define EQUAL \
	VPCMPEQW     Y6, Y2, Y7 \
	VEXTRACTI128 $1, Y7, X8 \
	VPACKSSWB    X8, X7, X7 \
	VPMOVMSKB    X7, AX

// func mergeOrAVX2(dst, x, y *uint16, nx, ny int) (k, i, j int)
TEXT ·mergeOrAVX2(SB), NOSPLIT, $0-64
	MOVQ dst+0(FP), DX
	MOVQ x+8(FP), SI
	MOVQ y+16(FP), DI
	MOVQ nx+24(FP), R8
	MOVQ ny+32(FP), R9
	ENDS
	TABLES
	SORTING

loop:
	TAKE
	EQUAL
	XORL $0xffff, AX
	COMPACT(Y2, X2)
	MOVQ R12, DX
	AGAIN

done:
	SUBQ dst+0(FP), DX
	SHRQ $1, DX
	MOVQ DX, k+40(FP)
	SUBQ x+8(FP), SI
	SHRQ $1, SI
	MOVQ SI, i+48(FP)
	SUBQ y+16(FP), DI
	SHRQ $1, DI
	MOVQ DI, j+56(FP)
	VZEROUPPER
	RET

// func mergeXorAVX2(dst, x, y *uint16, nx, ny int) (k, i, j int)
//
// A value is kept if it equals neither neighbour, so it is written a step late:
// what is written comes from Y6. CX is 1 if the first lane of Y6 equals the
// value before it.
TEXT ·mergeXorAVX2(SB), NOSPLIT, $0-64
	MOVQ dst+0(FP), DX
	MOVQ x+8(FP), SI
	MOVQ y+16(FP), DI
	MOVQ nx+24(FP), R8
	MOVQ ny+32(FP), R9
	ENDS
	TABLES
	SORTING
	MOVL $1, CX // there is no value before the first

loop:
	TAKE
	EQUAL
	LEAL (CX)(AX*2), BX
	MOVL AX, CX
	SHRL $15, CX
	ORL  BX, AX
	NOTL AX
	MOVWLZX AX, AX
	COMPACT(Y6, X6)
	MOVQ R12, DX
	AGAIN

done:
	SUBQ dst+0(FP), DX
	SHRQ $1, DX
	MOVQ DX, k+40(FP)
	SUBQ x+8(FP), SI
	SHRQ $1, SI
	MOVQ SI, i+48(FP)
	SUBQ y+16(FP), DI
	SHRQ $1, DI
	MOVQ DI, j+56(FP)
	VZEROUPPER
	RET
