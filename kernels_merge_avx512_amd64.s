// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

#include "textflag.h"

// The merges. SI and DI are the places in x and y, R8 and R9 are their ends, and
// DX is the place in dst.
//
// Each has a loop over whole vectors of 32 values, and a loop that masks its
// loads, for when either array has fewer left. The second is a little slower.

// ENDS turns the lengths in R8 and R9 into ends, and leaves in R10 and R11 the
// last places with a whole vector left.
#define ENDS \
	LEAQ (SI)(R8*2), R8 \
	LEAQ (DI)(R9*2), R9 \
	LEAQ -64(R8), R10   \
	LEAQ -64(R9), R11

// LOADX loads what is left of x, up to a vector. It leaves the bytes in R12 and
// a mask of the lanes in K2. The other lanes keep the values they have.
#define LOADX(Z) \
	MOVQ      R8, R12      \
	SUBQ      SI, R12      \
	MOVL      $64, AX      \
	CMPQ      R12, AX      \
	CMOVQGT   AX, R12      \
	MOVL      R12, AX      \
	SHRL      $1, AX       \
	MOVL      $-1, BX      \
	BZHIL     AX, BX, AX   \
	KMOVD     AX, K2       \
	VMOVDQU16 (SI), K2, Z

// LOADY is LOADX for y, with R13 and K3.
#define LOADY(Z) \
	MOVQ      R9, R13      \
	SUBQ      DI, R13      \
	MOVL      $64, AX      \
	CMPQ      R13, AX      \
	CMOVQGT   AX, R13      \
	MOVL      R13, AX      \
	SHRL      $1, AX       \
	MOVL      $-1, BX      \
	BZHIL     AX, BX, AX   \
	KMOVD     AX, K3       \
	VMOVDQU16 (DI), K3, Z

// SEARCH sets K1 for the values of Z0, from x, that are in Z1, from y. All 32
// values do a binary search at once, which takes far fewer steps than comparing
// each with each. Z2 is the lane of Z1 that each looks at.
#define SEARCH \
	VPERMW   Z1, Z16, Z3       \
	VPCMPUW  $1, Z0, Z3, K1    \
	VPSUBW   Z20, Z16, Z2      \
	VPADDW   Z21, Z2, K1, Z2   \
	VPERMW   Z1, Z2, Z3        \
	VPCMPUW  $1, Z0, Z3, K1    \
	VPSUBW   Z19, Z2, Z2       \
	VPADDW   Z20, Z2, K1, Z2   \
	VPERMW   Z1, Z2, Z3        \
	VPCMPUW  $1, Z0, Z3, K1    \
	VPSUBW   Z18, Z2, Z2       \
	VPADDW   Z19, Z2, K1, Z2   \
	VPERMW   Z1, Z2, Z3        \
	VPCMPUW  $1, Z0, Z3, K1    \
	VPSUBW   Z17, Z2, Z2       \
	VPADDW   Z18, Z2, K1, Z2   \
	VPERMW   Z1, Z2, Z3        \
	VPCMPUW  $1, Z0, Z3, K1    \
	VPADDW   Z17, Z2, K1, Z2   \
	VPERMW   Z1, Z2, Z3        \
	VPCMPEQW Z0, Z3, K1

// STEPS loads the constants of SEARCH.
#define STEPS \
	VPBROADCASTD ·lanes15(SB), Z16 \
	VPBROADCASTD ·lanes1(SB), Z17  \
	VPADDW       Z17, Z17, Z18     \
	VPADDW       Z18, Z18, Z19     \
	VPADDW       Z19, Z19, Z20     \
	VPADDW       Z20, Z20, Z21

// ADVANCE moves past the vector of x, of y, or of both, whichever has the smaller
// last value. The new places are in AX and BX. It leaves the flags of comparing
// the last value of x, from LASTX, with that of y.
#define ADVANCE(LASTX, LASTY, NEXTX, NEXTY) \
	MOVWLZX LASTX, AX \
	MOVWLZX LASTY, BX \
	CMPL    AX, BX    \
	LEAQ    NEXTX, AX \
	LEAQ    NEXTY, BX \
	CMOVQLS AX, SI    \
	CMOVQCC BX, DI

#define ADVANCE32 ADVANCE(62(SI), 62(DI), 64(SI), 64(DI))
#define ADVANCEPART ADVANCE(-2(SI)(R12*1), -2(DI)(R13*1), (SI)(R12*1), (DI)(R13*1))

// AGAIN32 loops while x and y both have a whole vector left.
#define AGAIN32 \
	CMPQ SI, R10 \
	JHI  part    \
	CMPQ DI, R11 \
	JLS  loop

// PART goes to done if x or y is finished. If not it loads vectors for SEARCH.
// The lanes past the end of y repeat its last value, which keeps them in order
// and adds nothing. The result needs K2, for the lanes past the end of x.
#define PART \
	CMPQ         SI, R8  \
	JEQ          done    \
	CMPQ         DI, R9  \
	JEQ          done    \
	LOADX(Z0)            \
	VPBROADCASTW -2(R9), Z1 \
	LOADY(Z1)

// func mergeAndCountAVX512(x, y *uint16, nx, ny int) int
TEXT ·mergeAndCountAVX512(SB), NOSPLIT, $0-40
	MOVQ x+0(FP), SI
	MOVQ y+8(FP), DI
	MOVQ nx+16(FP), R8
	MOVQ ny+24(FP), R9
	ENDS
	STEPS
	XORL CX, CX
	CMPQ SI, R10
	JHI  part
	CMPQ DI, R11
	JHI  part

loop:
	VMOVDQU16 (SI), Z0
	VMOVDQU16 (DI), Z1
	SEARCH
	KMOVD     K1, AX
	POPCNTL   AX, AX
	ADDQ      AX, CX
	ADVANCE32
	AGAIN32

part:
	PART
	SEARCH
	KANDD   K1, K2, K1
	KMOVD   K1, AX
	POPCNTL AX, AX
	ADDQ    AX, CX
	ADVANCEPART
	JMP     part

done:
	MOVQ CX, ret+32(FP)
	VZEROUPPER
	RET

// func mergeAndAVX512(dst, x, y *uint16, nx, ny int) int
TEXT ·mergeAndAVX512(SB), NOSPLIT, $0-48
	MOVQ dst+0(FP), DX
	MOVQ x+8(FP), SI
	MOVQ y+16(FP), DI
	MOVQ nx+24(FP), R8
	MOVQ ny+32(FP), R9
	ENDS
	STEPS
	CMPQ SI, R10
	JHI  part
	CMPQ DI, R11
	JHI  part

loop:
	VMOVDQU16     (SI), Z0
	VMOVDQU16     (DI), Z1
	SEARCH
	VPCOMPRESSW.Z Z0, K1, Z3
	VMOVDQU16     Z3, (DX)
	KMOVD         K1, AX
	POPCNTL       AX, AX
	LEAQ          (DX)(AX*2), DX
	ADVANCE32
	AGAIN32

part:
	PART
	SEARCH
	KANDD         K1, K2, K1
	VPCOMPRESSW.Z Z0, K1, Z3
	VMOVDQU16     Z3, (DX)
	KMOVD         K1, AX
	POPCNTL       AX, AX
	LEAQ          (DX)(AX*2), DX
	ADVANCEPART
	JMP           part

done:
	SUBQ dst+0(FP), DX
	SHRQ $1, DX
	MOVQ DX, ret+40(FP)
	VZEROUPPER
	RET

// func mergeAndNotAVX512(dst, x, y *uint16, nx, ny int) (k, i int)
//
// CX has the lanes of Z0 seen in y so far. What is left of Z0 is written every
// time, but kept only when x moves on.
TEXT ·mergeAndNotAVX512(SB), NOSPLIT, $0-56
	MOVQ dst+0(FP), DX
	MOVQ x+8(FP), SI
	MOVQ y+16(FP), DI
	MOVQ nx+24(FP), R8
	MOVQ ny+32(FP), R9
	ENDS
	STEPS
	XORL CX, CX
	CMPQ SI, R10
	JHI  part
	CMPQ DI, R11
	JHI  part

loop:
	VMOVDQU16     (SI), Z0
	VMOVDQU16     (DI), Z1
	SEARCH
	KMOVD         K1, AX
	ORL           AX, CX
	MOVL          CX, R12
	NOTL          R12
	KMOVD         R12, K1
	VPCOMPRESSW.Z Z0, K1, Z3
	VMOVDQU16     Z3, (DX)
	POPCNTL       R12, R12
	LEAQ          (DX)(R12*2), R12
	XORL          R13, R13
	ADVANCE32
	CMOVQLS       R12, DX
	CMOVLLS       R13, CX
	AGAIN32

part:
	PART
	SEARCH
	KMOVD         K1, AX
	ORL           AX, CX
	MOVL          CX, R10
	NOTL          R10
	KMOVD         R10, K1
	KANDD         K1, K2, K1
	VPCOMPRESSW.Z Z0, K1, Z3
	VMOVDQU16     Z3, (DX)
	KMOVD         K1, R10
	POPCNTL       R10, R10
	LEAQ          (DX)(R10*2), R10
	XORL          R11, R11
	ADVANCEPART
	CMOVQLS       R10, DX
	CMOVLLS       R11, CX
	JMP           part

done:
	// If y finished first, some of the vector of x may have been seen.
	TESTL         CX, CX
	JEQ           out
	LOADX(Z0)
	NOTL          CX
	KMOVD         CX, K1
	KANDD         K1, K2, K1
	VPCOMPRESSW.Z Z0, K1, Z3
	VMOVDQU16     Z3, (DX)
	KMOVD         K1, AX
	POPCNTL       AX, AX
	LEAQ          (DX)(AX*2), DX
	ADDQ          R12, SI

out:
	SUBQ dst+0(FP), DX
	SHRQ $1, DX
	MOVQ DX, k+40(FP)
	SUBQ x+8(FP), SI
	SHRQ $1, SI
	MOVQ SI, i+48(FP)
	VZEROUPPER
	RET

// The merges that keep values of both. With y reversed, the smaller of each pair
// of lanes are the 32 smallest values of the two vectors, and need only be
// sorted. How many came from x says how far to move in each.

// HALVES sorts pairs of lanes that are apart, given Z2 with the lanes of each
// pair exchanged in Z3, and a mask of the upper lane of each pair.
#define HALVES(UPPER) \
	VPMINUW Z3, Z2, Z4        \
	VPMAXUW Z3, Z2, UPPER, Z4 \
	VMOVDQA64 Z4, Z2

// SMALLEST puts the 32 smallest values of Z0 and Z1, which is reversed, in Z2 in
// order. K1 has the lanes of Z0 they came from.
#define SMALLEST \
	VPCMPUW    $2, Z1, Z0, K1       \
	VPMINUW    Z1, Z0, Z2           \
	VSHUFI64X2 $0x4e, Z2, Z2, Z3    \
	HALVES(K4)                      \
	VSHUFI64X2 $0xb1, Z2, Z2, Z3    \
	HALVES(K5)                      \
	VPSHUFD    $0x4e, Z2, Z3        \
	HALVES(K6)                      \
	VPSHUFD    $0xb1, Z2, Z3        \
	HALVES(K7)                      \
	VPROLD     $16, Z2, Z3          \
	VPMINUW    Z3, Z2, Z4           \
	VPMAXUW    Z3, Z2, Z3           \
	VPBLENDW16(Z3, Z4, Z2)

// VPBLENDW16 takes the upper word of each pair from HI and the lower from LO.
#define VPBLENDW16(HI, LO, OUT) \
	VMOVDQA64  LO, OUT              \
	VPTERNLOGD $0xe2, HI, Z17, OUT

// BEFORE sets Z6 to the value before each of Z2, where Z5 has the values before
// those.
#define BEFORE \
	VALIGND  $12, Z5, Z2, Z6    \
	VPALIGNR $14, Z6, Z2, Z6

// SORTING loads the constants, and a vector for Z5 whose values are not the
// first of either array.
#define SORTING \
	MOVL         $0xffff0000, AX  \
	KMOVD        AX, K4           \
	MOVL         $0xff00ff00, AX  \
	KMOVD        AX, K5           \
	MOVL         $0xf0f0f0f0, AX  \
	KMOVD        AX, K6           \
	MOVL         $0xcccccccc, AX  \
	KMOVD        AX, K7           \
	VMOVDQU64    ·reversed(SB), Z16 \
	VPBROADCASTD ·lowWords(SB), Z17 \
	MOVWLZX      (SI), AX         \
	MOVWLZX      (DI), BX         \
	CMPL         AX, BX           \
	CMOVLHI      BX, AX           \
	NOTL         AX               \
	VPBROADCASTW AX, Z5

// TAKE32 loads whole vectors, sorts the smallest values and moves past them.
#define TAKE32 \
	VMOVDQU16 (SI), Z0        \
	VPERMW    (DI), Z16, Z1   \
	SMALLEST                  \
	KMOVD     K1, AX          \
	POPCNTL   AX, AX          \
	LEAQ      (SI)(AX*2), SI  \
	NEGQ      AX              \
	LEAQ      64(DI)(AX*2), DI

// TAKEPART is TAKE32 for when x or y may have less than a vector left. The lanes
// past the end have the greatest value there is, so they come last. R13 is how
// many of the lanes of Z2 count, and K2 is a mask of them.
#define TAKEPART \
	VPTERNLOGD $0xff, Z0, Z0, Z0  \
	VMOVDQA64  Z0, Z1             \
	LOADX(Z0)                     \
	LOADY(Z1)                     \
	VPERMW     Z1, Z16, Z1        \
	SMALLEST                      \
	SHRL       $1, R12            \
	SHRL       $1, R13            \
	ADDL       R12, R13           \
	MOVL       $32, AX            \
	CMPL       R13, AX            \
	CMOVLGT    AX, R13            \
	KMOVD      K1, AX             \
	POPCNTL    AX, AX             \
	CMPL       AX, R12            \
	CMOVLGT    R12, AX            \
	LEAQ       (SI)(AX*2), SI     \
	NEGQ       AX                 \
	ADDQ       R13, AX            \
	LEAQ       (DI)(AX*2), DI     \
	MOVL       $-1, BX            \
	BZHIL      R13, BX, AX        \
	KMOVD      AX, K2

// func mergeOrAVX512(dst, x, y *uint16, nx, ny int) (k, i, j int)
TEXT ·mergeOrAVX512(SB), NOSPLIT, $0-64
	MOVQ dst+0(FP), DX
	MOVQ x+8(FP), SI
	MOVQ y+16(FP), DI
	MOVQ nx+24(FP), R8
	MOVQ ny+32(FP), R9
	ENDS
	SORTING
	CMPQ SI, R10
	JHI  part
	CMPQ DI, R11
	JHI  part

loop:
	TAKE32
	BEFORE
	VPCMPUW       $4, Z6, Z2, K1
	VPCOMPRESSW.Z Z2, K1, Z3
	VMOVDQU16     Z3, (DX)
	KMOVD         K1, AX
	POPCNTL       AX, AX
	LEAQ          (DX)(AX*2), DX
	VMOVDQA64     Z2, Z5
	AGAIN32

part:
	CMPQ          SI, R8
	JEQ           done
	CMPQ          DI, R9
	JEQ           done
	TAKEPART
	BEFORE
	VPCMPUW       $4, Z6, Z2, K2, K1
	VPCOMPRESSW.Z Z2, K1, Z3
	VMOVDQU16     Z3, (DX)
	KMOVD         K1, AX
	POPCNTL       AX, AX
	LEAQ          (DX)(AX*2), DX
	VMOVDQA64     Z2, Z5
	JMP           part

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

// func mergeXorAVX512(dst, x, y *uint16, nx, ny int) (k, i, j int)
//
// A value is kept if it equals neither neighbour, so it is written a step late:
// what is written comes from Z6. CX is 1 if the first lane of Z6 equals the
// value before it.
TEXT ·mergeXorAVX512(SB), NOSPLIT, $0-64
	MOVQ dst+0(FP), DX
	MOVQ x+8(FP), SI
	MOVQ y+16(FP), DI
	MOVQ nx+24(FP), R8
	MOVQ ny+32(FP), R9
	ENDS
	SORTING
	MOVL $1, CX // there is no value before the first
	CMPQ SI, R10
	JHI  part
	CMPQ DI, R11
	JHI  part

loop:
	TAKE32
	BEFORE
	VPCMPEQW      Z6, Z2, K1
	KMOVD         K1, AX
	LEAQ          (CX)(AX*2), BX
	MOVL          AX, CX
	SHRL          $31, CX
	ORL           BX, AX
	NOTL          AX
	KMOVD         AX, K1
	VPCOMPRESSW.Z Z6, K1, Z3
	VMOVDQU16     Z3, (DX)
	POPCNTL       AX, AX
	LEAQ          (DX)(AX*2), DX
	VMOVDQA64     Z2, Z5
	AGAIN32

part:
	CMPQ          SI, R8
	JEQ           done
	CMPQ          DI, R9
	JEQ           done
	TAKEPART
	BEFORE
	VPCMPEQW      Z6, Z2, K2, K1
	KMOVD         K1, AX
	LEAQ          (CX)(AX*2), BX
	MOVL          AX, CX
	SHRL          $31, CX
	ORL           BX, AX
	NOTL          AX
	BZHIL         R13, AX, AX
	KMOVD         AX, K1
	VPCOMPRESSW.Z Z6, K1, Z3
	VMOVDQU16     Z3, (DX)
	POPCNTL       AX, AX
	LEAQ          (DX)(AX*2), DX
	VMOVDQA64     Z2, Z5
	JMP           part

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
