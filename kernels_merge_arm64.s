// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

#include "textflag.h"
#include "neon_arm64.h"

// mergeOrNEON and mergeXorNEON put the 16 smallest values left in x and y in
// order at every step, and then drop the ones that repeat.
//
// With the next 16 values of x in increasing order and those of y in decreasing
// order, the smaller of each pair are the 16 smallest of all 32, and x moves on by
// the number of pairs in which it has the smaller. That is all that one step has
// to wait for from the one before. Sorting the 16 takes four more rounds of
// comparisons, but steps can overlap there.
//
// When x or y has fewer than 16 values left, they move to a buffer on the stack
// that is filled up with 0xffff. Callers take that value out of x and y first, so
// it comes after all others.
//
// R1 and R2 are the places in x and y, R5 and R6 their ends, and R3 and R4 the
// last places from which a step can start. R0 is the place in dst. V24 has the last
// 8 values that were put in order, which start as 0xffff.

DATA reverse<>+0(SB)/8, $0x09080b0a0d0c0f0e
DATA reverse<>+8(SB)/8, $0x0100030205040706
GLOBL reverse<>(SB), RODATA|NOPTR, $16

DATA iota<>+0(SB)/8, $0x0706050403020100
DATA iota<>+8(SB)/8, $0x0f0e0d0c0b0a0908
DATA iota<>+16(SB)/8, $0x1716151413121110
DATA iota<>+24(SB)/8, $0x1f1e1d1c1b1a1918
GLOBL iota<>(SB), RODATA|NOPTR, $32

// loadRest sets V0 and V1 to the R9 bytes at R1, fewer than 32, with ones after
// them. It reads past them only where that cannot reach another page.
TEXT loadRest<>(SB), NOSPLIT|NOFRAME, $0
	MOVD $iota<>(SB), R10
	VLD1 (R10), [V2.B16, V3.B16]
	AND  $4095, R1, R10
	CMP  $(4096-32), R10
	BHI  pageEnd
	VLD1 (R1), [V0.B16, V1.B16]

fill:
	VDUP  R9, V4.B16
	CMHSB(4, 2, 2)
	CMHSB(4, 3, 3)
	VORR  V2.B16, V0.B16, V0.B16
	VORR  V3.B16, V1.B16, V1.B16
	RET

pageEnd: // load the 32 bytes up to the end instead, and move them down
	ADD  R9, R1, R10
	SUB  $32, R10, R10
	VLD1 (R10), [V4.B16, V5.B16]
	MOVD $32, R10
	SUB  R9, R10, R10
	VDUP R10, V6.B16
	VADD V6.B16, V2.B16, V7.B16
	VADD V6.B16, V3.B16, V6.B16
	VTBL V7.B16, [V4.B16, V5.B16], V0.B16
	VTBL V6.B16, [V4.B16, V5.B16], V1.B16
	B    fill

// PLACES sets up what MERGE needs. R5 and R6 are the lengths of x and y at first.
#define PLACES \
	ADD  R5<<1, R1, R5          \
	ADD  R6<<1, R2, R6          \
	SUB  $32, R5, R3            \
	SUB  $32, R6, R4            \
	MOVD $reverse<>(SB), R9     \
	VLD1 (R9), [V29.B16]        \
	VMOVI $255, V24.B16

// SETUP is PLACES for the functions that write to dst.
#define SETUP \
	MOVD dst+0(FP), R0          \
	MOVD x+8(FP), R1            \
	MOVD y+16(FP), R2           \
	MOVD nx+24(FP), R5          \
	MOVD ny+32(FP), R6          \
	MOVD $·compact(SB), R7      \
	MOVD $·compactLen(SB), R8   \
	MOVD $·laneBits(SB), R9     \
	VLD1 (R9), [V31.H8]         \
	VSHL $8, V31.H8, V30.H8     \
	PLACES

// SORT puts A and B in order. Each has values that go down after going up, or the
// other way round, and none of A's is above any of B's. Every round compares values
// half as far apart as the one before: 4, 2 and 1 places.
#define SORT(A, B, S, T) \
	VZIP1 B.D2, A.D2, S.D2  \
	VZIP2 B.D2, A.D2, T.D2  \
	VUMIN S.H8, T.H8, A.H8  \
	VUMAX S.H8, T.H8, B.H8  \
	VTRN1 B.S4, A.S4, S.S4  \
	VTRN2 B.S4, A.S4, T.S4  \
	VUMIN S.H8, T.H8, A.H8  \
	VUMAX S.H8, T.H8, B.H8  \
	VTRN1 B.H8, A.H8, S.H8  \
	VTRN2 B.H8, A.H8, T.H8  \
	VUMIN S.H8, T.H8, A.H8  \
	VUMAX S.H8, T.H8, B.H8  \
	VZIP1 B.H8, A.H8, S.H8  \
	VZIP2 B.H8, A.H8, T.H8

// ADVANCE moves past the values just taken, of which there are SIZE bytes. The
// lanes of V16 add up to minus the number of them that came from x.
#define ADVANCE(SIZE) \
	VADDV V16.H8, V16         \
	FMOVS F16, R9             \
	SUB   R9.SXTH<<1, R1, R1  \
	ADD   R9.SXTH<<1, R2, R2  \
	ADD   $SIZE, R2, R2

// NEXT sets V0 and V1 to the next 16 values, in order, and moves past them.
#define NEXT \
	VLD1  (R1), [V0.B16, V1.B16]     \
	VLD1  (R2), [V2.B16, V3.B16]     \
	VTBL  V29.B16, [V3.B16], V3.B16  \
	VTBL  V29.B16, [V2.B16], V2.B16  \
	CMHSH(0, 3, 16)                  \
	CMHSH(1, 2, 17)                  \
	VADD  V16.H8, V17.H8, V16.H8     \
	ADVANCE(32)                      \
	VUMIN V0.H8, V3.H8, V0.H8        \
	VUMIN V1.H8, V2.H8, V1.H8        \
	VUMIN V0.H8, V1.H8, V2.H8        \
	VUMAX V0.H8, V1.H8, V3.H8        \
	SORT(V2, V3, V0, V1)

// NEXT32 does the same for the next 32 values and V0 to V3. It hardly waits any
// longer for the step before than NEXT does.
#define NEXT32 \
	VLD1  (R1), [V0.B16, V1.B16, V2.B16, V3.B16] \
	VLD1  (R2), [V4.B16, V5.B16, V6.B16, V7.B16] \
	VTBL  V29.B16, [V7.B16], V7.B16  \
	VTBL  V29.B16, [V6.B16], V6.B16  \
	VTBL  V29.B16, [V5.B16], V5.B16  \
	VTBL  V29.B16, [V4.B16], V4.B16  \
	CMHSH(0, 7, 16)                  \
	CMHSH(1, 6, 17)                  \
	CMHSH(2, 5, 18)                  \
	CMHSH(3, 4, 19)                  \
	VADD  V16.H8, V17.H8, V16.H8     \
	VADD  V18.H8, V19.H8, V18.H8     \
	VADD  V16.H8, V18.H8, V16.H8     \
	ADVANCE(64)                      \
	VUMIN V0.H8, V7.H8, V0.H8        \
	VUMIN V1.H8, V6.H8, V1.H8        \
	VUMIN V2.H8, V5.H8, V2.H8        \
	VUMIN V3.H8, V4.H8, V3.H8        \
	VUMIN V0.H8, V2.H8, V4.H8        \
	VUMIN V1.H8, V3.H8, V5.H8        \
	VUMAX V0.H8, V2.H8, V6.H8        \
	VUMAX V1.H8, V3.H8, V7.H8        \
	VUMIN V4.H8, V5.H8, V16.H8       \
	VUMAX V4.H8, V5.H8, V17.H8       \
	VUMIN V6.H8, V7.H8, V18.H8       \
	VUMAX V6.H8, V7.H8, V19.H8       \
	SORT(V16, V17, V0, V1)           \
	SORT(V18, V19, V2, V3)

// WRITE stores the lanes of A and B whose bits are set in V16, those of B in the
// upper bytes.
#define WRITE(A, B) \
	VADDV V16.H8, V16                \
	FMOVS F16, R9                    \
	AND   $0xff, R9, R10             \
	LSR   $8, R9, R9                 \
	ADD   R10<<4, R7, R11            \
	ADD   R9<<4, R7, R12             \
	VLD1  (R11), [V16.B16]           \
	VLD1  (R12), [V17.B16]           \
	VTBL  V16.B16, [A.B16], V16.B16  \
	VTBL  V17.B16, [B.B16], V17.B16  \
	MOVBU (R8)(R10), R10             \
	MOVBU (R8)(R9), R9               \
	VST1  [V16.B16], (R0)            \
	ADD   R10<<1, R0, R0             \
	VST1  [V17.B16], (R0)            \
	ADD   R9<<1, R0, R0

// SAME sets the lanes of S and T whose values in A and B are equal to the ones
// before. LAST is the vector before A.
#define SAME(LAST, A, B, S, T) \
	VEXT  $14, A.B16, LAST.B16, S.B16 \
	VEXT  $14, B.B16, A.B16, T.B16    \
	VCMEQ S.H8, A.H8, S.H8            \
	VCMEQ T.H8, B.H8, T.H8

// EITHER writes the values in A and B but for those equal to the ones before.
#define EITHER(LAST, A, B) \
	SAME(LAST, A, B, V16, V17)     \
	ANDNOT(16, 31, 16)             \
	ANDNOT(17, 30, 17)             \
	VORR V16.B16, V17.B16, V16.B16 \
	WRITE(A, B)

// BOTH writes only the values that are equal to the ones before.
#define BOTH(LAST, A, B) \
	SAME(LAST, A, B, V16, V17)     \
	VAND V16.B16, V31.B16, V16.B16 \
	VAND V17.B16, V30.B16, V17.B16 \
	VORR V16.B16, V17.B16, V16.B16 \
	WRITE(A, B)

// ONE writes the values that are equal neither to the ones before nor to the ones
// after. That takes knowing the one after, so it writes the last value of LAST, and
// all but the last of A and B.
#define ONE(LAST, A, B) \
	SAME(LAST, A, B, V16, V17)           \
	VEXT $14, V16.B16, V28.B16, V20.B16  \
	VEXT $14, V17.B16, V16.B16, V21.B16  \
	VMOV V17.B16, V28.B16                \
	VORR V16.B16, V20.B16, V16.B16       \
	VORR V17.B16, V21.B16, V17.B16       \
	ANDNOT(16, 31, 16)                   \
	ANDNOT(17, 30, 17)                   \
	VORR V16.B16, V17.B16, V16.B16       \
	VEXT $14, A.B16, LAST.B16, V20.B16   \
	VEXT $14, B.B16, A.B16, V21.B16      \
	WRITE(V20, V21)

// COUNT adds the number of values that are equal to the ones before to V25.
#define COUNT(LAST, A, B) \
	SAME(LAST, A, B, V16, V17)     \
	VADD V16.H8, V17.H8, V16.H8    \
	VSUB V16.H8, V25.H8, V25.H8

// REFILL moves what is left of an array to BUFFER, or goes to done if there is
// nothing left.
#define REFILL(PLACE, END, LAST, BUFFER, DONE) \
	SUBS  PLACE, END, R9              \
	BLE   DONE                        \
	MOVD  R1, R13                     \
	MOVD  PLACE, R1                   \
	BL    loadRest<>(SB)              \
	MOVD  R13, R1                     \
	VMOVI $255, V2.B16                \
	VMOVI $255, V3.B16                \
	MOVD  BUFFER, PLACE               \
	VST1  [V0.B16, V1.B16, V2.B16, V3.B16], (PLACE) \
	ADD   R9, PLACE, END              \
	SUB   $1, END, LAST

// MERGE runs STEP on all values of x and y in order, 16 at a time, until x or y
// has none left. Then it goes on at endX or endY.
#define MERGE(STEP) \
wide: \
	SUB  $32, R3, R9     \
	SUB  $32, R4, R10    \
	CMP  R9, R1          \
	BHI  loop            \
	CMP  R10, R2         \
	BHI  loop            \
	NEXT32               \
	STEP(V24, V0, V1)    \
	STEP(V1, V2, V3)     \
	VMOV V3.B16, V24.B16 \
	B    wide            \
loop: \
	CMP  R3, R1          \
	BHI  refillX         \
checkY: \
	CMP  R4, R2          \
	BHI  refillY         \
step: \
	NEXT                 \
	STEP(V24, V0, V1)    \
	VMOV V1.B16, V24.B16 \
	B    loop            \
refillX: \
	REFILL(R1, R5, R3, $xs-128(SP), endX) \
	B    checkY          \
refillY: \
	REFILL(R2, R6, R4, $ys-64(SP), endY) \
	B    step

// COPYREST copies from R1 to R5, where there may be nothing, and returns.
#define COPYREST \
copy: \
	SUB   R1, R5, R9                 \
	CMP   $32, R9                    \
	BLT   last                       \
	VLD1.P 32(R1), [V0.B16, V1.B16]  \
	VST1.P [V0.B16, V1.B16], 32(R0)  \
	B     copy                       \
last: \
	CMP   $0, R9                     \
	BLE   done                       \
	BL    loadRest<>(SB)             \
	VST1  [V0.B16, V1.B16], (R0)     \
	ADD   R9, R0, R0                 \
done: \
	MOVD  dst+0(FP), R1              \
	SUB   R1, R0, R0                 \
	LSR   $1, R0, R0                 \
	MOVD  R0, ret+40(FP)             \
	RET

// func mergeOrNEON(dst, x, y *uint16, nx, ny int) int
TEXT ·mergeOrNEON(SB), NOSPLIT, $136-48
	SETUP
	MERGE(EITHER)

endX:
	MOVD R2, R1
	MOVD R6, R5

	// R1 and R5 are now what is left of the other array.
endY:
	VMOV  V24.H[7], R9
	CMP   R5, R1
	BHS   filled
	MOVHU (R1), R10
	CMP   R9, R10
	BNE   copy
	ADD   $2, R1, R1
	B     copy

filled: // the values that filled up a buffer left one 0xffff in dst
	MOVD $0xffff, R10
	CMP  R9, R10
	BNE  done
	SUB  $2, R0, R0
	B    done
	COPYREST

// func mergeXorNEON(dst, x, y *uint16, nx, ny int) int
TEXT ·mergeXorNEON(SB), NOSPLIT, $136-48
	SETUP
	VMOVI $255, V28.B16 // nothing to write from V24 yet
	MERGE(ONE)

endX:
	MOVD R2, R1
	MOVD R6, R5

	// R1 and R5 are now what is left of the other array. R9 is the value not
	// written yet.
endY:
	VMOV  V24.H[7], R9
	VMOV  V28.H[7], R10
	CBNZ  R10, copy
	CMP   R5, R1
	BHS   filled
	MOVHU (R1), R10
	CMP   R9, R10
	BNE   keep
	ADD   $2, R1, R1
	B     copy

filled: // the value may be one that filled up a buffer
	MOVD $0xffff, R10
	CMP  R9, R10
	BEQ  done

keep:
	MOVH.P R9, 2(R0)
	COPYREST

// LASTPAIR sets R9 to what the count of values in both x and y is short of or, if
// negative, over by. The last value taken from one array can still be the next of the
// other. If not, and values that filled up the buffers were taken, all of them but
// the first were counted.
#define LASTPAIR \
endX: \
	CMP   R6, R2         \
	BHS   filled         \
	MOVHU (R2), R9       \
	B     next           \
endY: \
	CMP   R5, R1         \
	BHS   filled         \
	MOVHU (R1), R9       \
next: \
	VMOV  V24.H[7], R10  \
	CMP   R9, R10        \
	CSET  EQ, R9         \
	B     end            \
filled: \
	SUB   R1, R5, R9     \
	ADD   R6, R9, R9     \
	SUB   R2, R9, R9     \
	ASR   $1, R9, R9     \
	ADDS  $1, R9, R9     \
	CSEL  GT, ZR, R9, R9 \
end:

// func mergeAndNEON(dst, x, y *uint16, nx, ny int) int
TEXT ·mergeAndNEON(SB), NOSPLIT, $136-48
	SETUP
	MERGE(BOTH)

	LASTPAIR
	VMOV V24.H[7], R10
	MOVH R10, (R0)
	MOVD dst+0(FP), R1
	SUB  R1, R0, R0
	LSR  $1, R0, R0
	ADD  R9, R0, R0
	MOVD R0, ret+40(FP)
	RET

// func mergeAndCountNEON(x, y *uint16, nx, ny int) int
TEXT ·mergeAndCountNEON(SB), NOSPLIT, $136-40
	MOVD x+0(FP), R1
	MOVD y+8(FP), R2
	MOVD nx+16(FP), R5
	MOVD ny+24(FP), R6
	PLACES
	VEOR V25.B16, V25.B16, V25.B16
	MERGE(COUNT)

	LASTPAIR
	VUADDLV V25.H8, V25
	FMOVD   F25, R0
	ADD     R9, R0, R0
	MOVD    R0, ret+32(FP)
	RET
