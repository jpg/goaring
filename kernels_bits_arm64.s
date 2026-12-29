// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

#include "textflag.h"
#include "neon_arm64.h"

// Changing the bits of an array's values in a bitset.
//
// Values next to each other are often in the same word. Its next change then has
// to wait until the one before is stored, which takes longer than all the rest. So
// these take values from four places in the array in turn, a quarter of it apart.
//
// R0 is the bitset, R1 to R4 are the four places, R5 is how far each has got, and
// R6 where they stop, in bytes. R8 counts and R9 is 1.

// CHANGE applies OP to the bit of the value at AT(R5). NOTE sees the word before in
// R12 and after in R13.
#define CHANGE(AT, OP, NOTE) \
	MOVHU (AT)(R5), R10     \
	LSR   $6, R10, R11      \
	MOVD  (R0)(R11<<3), R12 \
	LSL   R10, R9, R10      \
	OP    R10, R12, R13     \
	MOVD  R13, (R0)(R11<<3) \
	NOTE

#define CHANGEALL(OP, NOTE) \
	MOVD w+0(FP), R0        \
	MOVD a+8(FP), R1        \
	MOVD n+16(FP), R7       \
	LSR  $2, R7, R6         \
	LSL  $1, R6, R6         \
	ADD  R6, R1, R2         \
	ADD  R6, R2, R3         \
	ADD  R6, R3, R4         \
	AND  $3, R7, R7         \
	MOVD ZR, R5             \
	MOVD ZR, R8             \
	MOVD $1, R9             \
	CBZ  R6, rest           \
loop: \
	CHANGE(R1, OP, NOTE)    \
	CHANGE(R2, OP, NOTE)    \
	CHANGE(R3, OP, NOTE)    \
	CHANGE(R4, OP, NOTE)    \
	ADD  $2, R5, R5         \
	CMP  R6, R5             \
	BNE  loop               \
rest: \
	CBZ  R7, done           \
	CHANGE(R4, OP, NOTE)    \
	ADD  $2, R5, R5         \
	SUB  $1, R7, R7         \
	B    rest               \
done:

#define NOTHING

// CHANGED counts the bits that OP changed.
#define CHANGED \
	CMP  R12, R13   \
	CINC NE, R8, R8

// ADDED counts the bits that OP set.
#define ADDED \
	CMP  R12, R13   \
	CINC HI, R8, R8

// func setBitsFast(w *words, a *uint16, n int)
TEXT ·setBitsFast(SB), NOSPLIT, $0-24
	CHANGEALL(ORR, NOTHING)
	RET

// func addBitsFast(w *words, a *uint16, n int) int
TEXT ·addBitsFast(SB), NOSPLIT, $0-32
	CHANGEALL(ORR, CHANGED)
	MOVD R8, ret+24(FP)
	RET

// func flipBitsFast(w *words, a *uint16, n int) int
TEXT ·flipBitsFast(SB), NOSPLIT, $0-32
	CHANGEALL(EOR, ADDED)
	MOVD R8, ret+24(FP)
	RET

// func removeBitsFast(w *words, a *uint16, n int) int
TEXT ·removeBitsFast(SB), NOSPLIT, $0-32
	CHANGEALL(BIC, CHANGED)
	MOVD R8, ret+24(FP)
	RET

// Looking up an array's values in a bitset. R0 is the bitset and R1 the place in
// the array. Four values are loaded at a time.

// LOOKUP4 sets bit 0 of R10 to R13 to the bits of the next four values.
#define LOOKUP4 \
	MOVD.P 8(R1), R4        \
	UBFX   $6, R4, $10, R10 \
	UBFX   $22, R4, $10, R11 \
	UBFX   $38, R4, $10, R12 \
	LSR    $54, R4, R13     \
	MOVD   (R0)(R10<<3), R10 \
	MOVD   (R0)(R11<<3), R11 \
	MOVD   (R0)(R12<<3), R12 \
	MOVD   (R0)(R13<<3), R13 \
	LSR    R4, R10, R10     \
	LSR    $16, R4, R5      \
	LSR    R5, R11, R11     \
	LSR    $32, R4, R5      \
	LSR    R5, R12, R12     \
	LSR    $48, R4, R5      \
	LSR    R5, R13, R13

// func countBitsFast(a *uint16, w *words, n int) int
TEXT ·countBitsFast(SB), NOSPLIT, $0-32
	MOVD a+0(FP), R1
	MOVD w+8(FP), R0
	MOVD n+16(FP), R2
	MOVD ZR, R8

loop:
	LOOKUP4
	AND  $1, R10, R10
	AND  $1, R11, R11
	AND  $1, R12, R12
	AND  $1, R13, R13
	ADD  R10, R11, R10
	ADD  R12, R13, R12
	ADD  R10, R12, R10
	ADD  R10, R8, R8
	SUBS $4, R2, R2
	BNE  loop
	MOVD R8, ret+24(FP)
	RET

// func filterBitsFast(dst, a *uint16, w *words, n int, not uint64) int
//
// The bits of eight values make an index into compact.
TEXT ·filterBitsFast(SB), NOSPLIT, $0-48
	MOVD dst+0(FP), R3
	MOVD a+8(FP), R1
	MOVD w+16(FP), R0
	MOVD n+24(FP), R2
	MOVD not+32(FP), R9
	MOVD $·compact(SB), R6
	MOVD $·compactLen(SB), R7
	AND  $0xff, R9, R9

loop:
	VLD1 (R1), [V0.B16]
	LOOKUP4
	AND  $1, R10, R8
	BFI  $1, R11, $1, R8
	BFI  $2, R12, $1, R8
	BFI  $3, R13, $1, R8
	LOOKUP4
	BFI  $4, R10, $1, R8
	BFI  $5, R11, $1, R8
	BFI  $6, R12, $1, R8
	BFI  $7, R13, $1, R8
	EOR  R9, R8, R8
	ADD  R8<<4, R6, R10
	VLD1 (R10), [V1.B16]
	VTBL V1.B16, [V0.B16], V0.B16
	MOVBU (R7)(R8), R10
	VST1 [V0.B16], (R3)
	ADD  R10<<1, R3, R3
	SUBS $8, R2, R2
	BNE  loop

	MOVD dst+0(FP), R1
	SUB  R1, R3, R3
	LSR  $1, R3, R3
	MOVD R3, ret+40(FP)
	RET

// bitsRunCountNEON counts the bits that are set in a word and not in the word
// shifted up by one, with the top bit of the word before coming in.
//
// STARTS counts them in the bytes of IN, which is register number N, given the vector 8
// bytes before it.

#define STARTS(BEFORE, IN, N) \
	VSHL $1, IN.D2, V20.D2       \
	VSRI $63, BEFORE.D2, V20.D2  \
	ANDNOT(20, N, N)             \
	VCNT IN.B16, IN.B16

#define LOADSTARTS \
	VLD1.P 64(R0), [V0.B16, V1.B16, V2.B16, V3.B16] \
	VLD1.P 64(R1), [V4.B16, V5.B16, V6.B16, V7.B16]

#define STARTS64 \
	STARTS(V4, V0, 0)             \
	STARTS(V5, V1, 1)             \
	STARTS(V6, V2, 2)             \
	STARTS(V7, V3, 3)             \
	VADD V0.B16, V1.B16, V0.B16   \
	VADD V2.B16, V3.B16, V2.B16   \
	VADD V0.B16, V2.B16, V0.B16   \
	VADD V0.B16, V24.B16, V24.B16

// func bitsRunCountNEON(w *words) int
TEXT ·bitsRunCountNEON(SB), NOSPLIT, $0-16
	MOVD w+0(FP), R0
	ADD  $56, R0, R1
	MOVD $32, R3
	MOVD ZR, R4
	VEOR V24.B16, V24.B16, V24.B16

	// There is nothing to load before the first word.
	VLD1.P 64(R0), [V0.B16, V1.B16, V2.B16, V3.B16]
	VEXT $8, V0.B16, V24.B16, V4.B16
	VEXT $8, V1.B16, V0.B16, V5.B16
	VEXT $8, V2.B16, V1.B16, V6.B16
	VEXT $8, V3.B16, V2.B16, V7.B16
	B    first

loop:
	LOADSTARTS

	// A byte has at most 4 of these bits, so one of V24 gets at most 64.
first:
	STARTS64
	LOADSTARTS
	STARTS64
	LOADSTARTS
	STARTS64
	LOADSTARTS
	STARTS64
	VUADDLV V24.B16, V25
	FMOVD F25, R5
	ADD  R5, R4, R4
	VEOR V24.B16, V24.B16, V24.B16
	SUBS $1, R3, R3
	BNE  loop
	MOVD R4, ret+8(FP)
	RET

// Listing the set bits of a bitset.
//
// The number of bits in a word cannot be predicted, and a wrong guess costs more
// than writing a few values for nothing. So eight are written for every word that
// has any bits, and eight more only if it has more than that, and so on. The next
// word writes over the ones that were too many.
//
// R0 is the place in dst, R1 the last place from which 64 values can be written, R2
// the word to read next, R3 their end, and R4 one less than the position of that
// word's first bit.

// PUT writes the position of the first bit in R6, whose bits are in reverse, and
// shifts that bit out. R7 is one less than the position of what is then the first.
#define PUT(OFFSET) \
	CLZ  R6, R8         \
	ADD  $1, R8, R8     \
	LSL  R8, R6, R6     \
	ADD  R8, R7, R7     \
	MOVH R7, OFFSET(R5)

// LIST lists the bits of the words that READ puts in R6. It stops after the last
// one, or when dst may be too short for the next.
#define LIST(READ) \
	ADD  R1<<1, R0, R1 \
	SUB  $128, R1, R1  \
	ADD  $8192, R2, R3 \
	MOVD $-1, R4       \
next: \
	CMP  R3, R2        \
	BEQ  done          \
	CMP  R1, R0        \
	BHI  done          \
	READ               \
	MOVD R4, R7        \
	ADD  $64, R4, R4   \
	CBZ  R6, next      \
	FMOVD R6, F0       \
	VCNT V0.B8, V0.B8  \
	VUADDLV V0.B8, V0  \
	FMOVD F0, R9       \
	RBIT R6, R6        \
	MOVD R0, R5        \
	ADD  R9<<1, R0, R0 \
more: \
	PUT(0)             \
	PUT(2)             \
	PUT(4)             \
	PUT(6)             \
	PUT(8)             \
	PUT(10)            \
	PUT(12)            \
	PUT(14)            \
	ADD  $16, R5, R5   \
	CMP  R0, R5        \
	BLO  more          \
	B    next          \
done:

#define WORD MOVD.P 8(R2), R6

// EDGES reads the bits that differ from the one before, which starts as 0. R11 is
// the word before.
#define EDGES \
	MOVD.P 8(R2), R10       \
	EXTR   $63, R11, R10, R6 \
	EOR    R10, R6, R6      \
	MOVD   R10, R11

// func extractFast(dst *uint16, room int, w *words) (k, i int)
TEXT ·extractFast(SB), NOSPLIT, $0-40
	MOVD dst+0(FP), R0
	MOVD room+8(FP), R1
	MOVD w+16(FP), R2
	LIST(WORD)
	MOVD dst+0(FP), R1
	SUB  R1, R0, R0
	LSR  $1, R0, R0
	MOVD R0, k+24(FP)
	MOVD w+16(FP), R1
	SUB  R1, R2, R2
	LSR  $3, R2, R2
	MOVD R2, i+32(FP)
	RET

// func extractEdgesFast(dst *uint16, room int, w *words) (k, i int)
TEXT ·extractEdgesFast(SB), NOSPLIT, $0-40
	MOVD dst+0(FP), R0
	MOVD room+8(FP), R1
	MOVD w+16(FP), R2
	MOVD ZR, R11
	LIST(EDGES)
	MOVD dst+0(FP), R1
	SUB  R1, R0, R0
	LSR  $1, R0, R0
	MOVD R0, k+24(FP)
	MOVD w+16(FP), R1
	SUB  R1, R2, R2
	LSR  $3, R2, R2
	MOVD R2, i+32(FP)
	RET
