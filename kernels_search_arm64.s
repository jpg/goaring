// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

#include "textflag.h"

// The functions here look for the value R2, which all lanes of V0 hold, among the R1
// sorted ones at R0. NARROW cuts them down to 80, ten vectors, at R3. Each step looks
// at the ends of three quarters at once and has no branch on what it finds. It keeps
// R3 at or before the first value that is not less than R2, which is at most R1
// further on. R1 must be at least 80.
#define NARROW \
	MOVD R0, R3             \
	ADD  R1<<1, R0, R9      \
	SUB  $160, R9           \
	CMP  $80, R1            \
	BLT  narrowed           \
narrow: \
	LSR  $2, R1, R4         \
	ADD  R4<<1, R3, R5      \
	ADD  R4<<2, R3, R6      \
	ADD  R4<<1, R6, R7      \
	MOVHU -2(R5), R10       \
	MOVHU -2(R6), R11       \
	MOVHU -2(R7), R12       \
	CMP  R2, R10            \
	CSEL LO, R5, R3, R3     \
	CMP  R2, R11            \
	CSEL LO, R6, R3, R3     \
	CMP  R2, R12            \
	CSEL LO, R7, R3, R3     \
	SUB  R4, R1             \
	SUB  R4<<1, R1          \
	CMP  $80, R1            \
	BGE  narrow             \
narrowed: \
	CMP  R9, R3             \
	CSEL HI, R9, R3, R3

#define COMPARE \
	VLD1.P 64(R3), [V16.H8, V17.H8, V18.H8, V19.H8] \
	VLD1.P 64(R3), [V20.H8, V21.H8, V22.H8, V23.H8] \
	VLD1   (R3), [V24.H8, V25.H8] \
	VCMEQ  V0.H8, V16.H8, V16.H8  \
	VCMEQ  V0.H8, V17.H8, V17.H8  \
	VCMEQ  V0.H8, V18.H8, V18.H8  \
	VCMEQ  V0.H8, V19.H8, V19.H8  \
	VCMEQ  V0.H8, V20.H8, V20.H8  \
	VCMEQ  V0.H8, V21.H8, V21.H8  \
	VCMEQ  V0.H8, V22.H8, V22.H8  \
	VCMEQ  V0.H8, V23.H8, V23.H8  \
	VCMEQ  V0.H8, V24.H8, V24.H8  \
	VCMEQ  V0.H8, V25.H8, V25.H8

// JOIN makes R4 not 0 if a lane of V16 to V25 is not 0. If there is one such lane at
// most, R4 is that lane.
#define JOIN \
	VORR    V16.B16, V17.B16, V16.B16 \
	VORR    V18.B16, V19.B16, V18.B16 \
	VORR    V20.B16, V21.B16, V20.B16 \
	VORR    V22.B16, V23.B16, V22.B16 \
	VORR    V24.B16, V25.B16, V24.B16 \
	VORR    V16.B16, V18.B16, V16.B16 \
	VORR    V20.B16, V22.B16, V20.B16 \
	VORR    V16.B16, V24.B16, V16.B16 \
	VORR    V16.B16, V20.B16, V16.B16 \
	VUADDLV V16.H8, V16               \
	FMOVS   F16, R4

// func hasNEON(a *uint16, n int, v uint16) bool
TEXT ·hasNEON(SB), NOSPLIT, $0-25
	MOVD  a+0(FP), R0
	MOVD  n+8(FP), R1
	MOVHU v+16(FP), R2
	VDUP  R2, V0.H8
	CMP   $80, R1
	BLT   few
	NARROW
	COMPARE
	JOIN
	CMPW  $0, R4
	CSET  NE, R4
	MOVB  R4, ret+24(FP)
	RET

few: // the last vector overlaps the one before it
	ADD   R1<<1, R0, R9
	CMP   $8, R1
	BLT   fewer
	SUB   $16, R9
	VLD1  (R9), [V1.H8]
	VCMEQ V0.H8, V1.H8, V1.H8

next:
	CMP    R9, R0
	BHS    last
	VLD1.P 16(R0), [V2.H8]
	VCMEQ  V0.H8, V2.H8, V2.H8
	VORR   V1.B16, V2.B16, V1.B16
	B      next

last:
	VUADDLV V1.H8, V1
	FMOVS   F1, R4
	CMPW    $0, R4
	CSET    NE, R4
	MOVB    R4, ret+24(FP)
	RET

fewer:
	CMP   $4, R1
	BLT   fewest
	FMOVD (R0), F1
	FMOVD -8(R9), F2
	VCMEQ V0.H4, V1.H4, V1.H4
	VCMEQ V0.H4, V2.H4, V2.H4
	VORR  V1.B8, V2.B8, V1.B8
	FMOVD F1, R4
	CMP   $0, R4
	CSET  NE, R4
	MOVB  R4, ret+24(FP)
	RET

fewest: // up to 3
	MOVD ZR, R4

one:
	CMP     R9, R0
	BHS     done
	MOVHU.P 2(R0), R5
	CMP     R2, R5
	CSINC   NE, R4, ZR, R4
	B       one

done:
	MOVB R4, ret+24(FP)
	RET

// LANE makes R4 the first lane of the 16 at (FROM) that is the value in V0, or 16.
// The WORD is SHRN $4, V1.H8, V1.B8, which leaves four bits for each lane.
#define LANE(FROM) \
	VLD1  (FROM), [V1.H8, V2.H8]   \
	VCMEQ V0.H8, V1.H8, V1.H8      \
	VCMEQ V0.H8, V2.H8, V2.H8      \
	VUZP1 V2.B16, V1.B16, V1.B16   \
	WORD  $0x0f0c8421              \
	FMOVD F1, R4                   \
	RBIT  R4, R4                   \
	CLZ   R4, R4                   \
	LSR   $2, R4

// func placeKeyNEON(keys *uint16, n int, key uint16) int
TEXT ·placeKeyNEON(SB), NOSPLIT, $0-32
	MOVD  keys+0(FP), R0
	MOVD  n+8(FP), R1
	MOVHU key+16(FP), R2
	VDUP  R2, V0.H8
	CMP   $16, R1
	BGT   more
	LANE(R0)
	CMP   R1, R4 // what is after the keys can look like one
	CSINV LO, R4, ZR, R4
	MOVD  R4, ret+24(FP)
	RET

more:
	CMP  $80, R1
	BGE  many
	MOVD R0, R3
	ADD  R1<<1, R0, R9
	SUB  $32, R9

next:
	LANE(R3)
	CMP  $16, R4
	BNE  found
	CMP  R9, R3
	BHS  none
	ADD  $32, R3
	CMP  R9, R3
	CSEL HI, R9, R3, R3 // the last ones overlap those before
	B    next

found:
	SUB  R0, R3
	ADD  R3>>1, R4, R4
	MOVD R4, ret+24(FP)
	RET

none:
	MOVD $-1, R4
	MOVD R4, ret+24(FP)
	RET

many:
	NARROW
	MOVD  R3, R9
	COMPARE

	// Give each lane that matches its place in the window, from 1 on.
	MOVD   $places<>(SB), R5
	VLD1.P 64(R5), [V1.H8, V2.H8, V3.H8, V4.H8]
	VLD1.P 64(R5), [V5.H8, V6.H8, V7.H8, V8.H8]
	VLD1   (R5), [V26.H8, V27.H8]
	VAND   V1.B16, V16.B16, V16.B16
	VAND   V2.B16, V17.B16, V17.B16
	VAND   V3.B16, V18.B16, V18.B16
	VAND   V4.B16, V19.B16, V19.B16
	VAND   V5.B16, V20.B16, V20.B16
	VAND   V6.B16, V21.B16, V21.B16
	VAND   V7.B16, V22.B16, V22.B16
	VAND   V8.B16, V23.B16, V23.B16
	VAND   V26.B16, V24.B16, V24.B16
	VAND   V27.B16, V25.B16, V25.B16
	JOIN
	SUB    R0, R9
	ADD    R9>>1, R4, R5
	SUB    $1, R5
	CMPW   $0, R4
	CSINV  NE, R5, ZR, R5 // -1 if there was none
	MOVD   R5, ret+24(FP)
	RET

// The lanes of ten vectors, from 1 on.
DATA places<>+0(SB)/8, $0x0004000300020001
DATA places<>+8(SB)/8, $0x0008000700060005
DATA places<>+16(SB)/8, $0x000c000b000a0009
DATA places<>+24(SB)/8, $0x0010000f000e000d
DATA places<>+32(SB)/8, $0x0014001300120011
DATA places<>+40(SB)/8, $0x0018001700160015
DATA places<>+48(SB)/8, $0x001c001b001a0019
DATA places<>+56(SB)/8, $0x0020001f001e001d
DATA places<>+64(SB)/8, $0x0024002300220021
DATA places<>+72(SB)/8, $0x0028002700260025
DATA places<>+80(SB)/8, $0x002c002b002a0029
DATA places<>+88(SB)/8, $0x0030002f002e002d
DATA places<>+96(SB)/8, $0x0034003300320031
DATA places<>+104(SB)/8, $0x0038003700360035
DATA places<>+112(SB)/8, $0x003c003b003a0039
DATA places<>+120(SB)/8, $0x0040003f003e003d
DATA places<>+128(SB)/8, $0x0044004300420041
DATA places<>+136(SB)/8, $0x0048004700460045
DATA places<>+144(SB)/8, $0x004c004b004a0049
DATA places<>+152(SB)/8, $0x0050004f004e004d
GLOBL places<>(SB), RODATA|NOPTR, $160
