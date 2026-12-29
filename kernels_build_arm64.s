// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

#include "textflag.h"

// These read values of 32 bits that become a container.

// func followersNEON(values *uint32, blocks int) (n int, sorted bool)
//
// V16 has the count in each lane, and V17 has bits set in lanes that were out of order.
TEXT ·followersNEON(SB), NOSPLIT, $0-25
	MOVD values+0(FP), R0
	MOVD blocks+8(FP), R2
	ADD  $4, R0, R1
	VEOR V16.B16, V16.B16, V16.B16
	VEOR V17.B16, V17.B16, V17.B16
	MOVD $1, R3
	VDUP R3, V18.S4

loop:
	VLD1.P 64(R0), [V0.S4, V1.S4, V2.S4, V3.S4]
	VLD1.P 64(R1), [V4.S4, V5.S4, V6.S4, V7.S4]
	VUMIN  V4.S4, V0.S4, V20.S4
	VUMIN  V5.S4, V1.S4, V21.S4
	VUMIN  V6.S4, V2.S4, V22.S4
	VUMIN  V7.S4, V3.S4, V23.S4
	VCMEQ  V4.S4, V20.S4, V20.S4   // not larger
	VCMEQ  V5.S4, V21.S4, V21.S4
	VCMEQ  V6.S4, V22.S4, V22.S4
	VCMEQ  V7.S4, V23.S4, V23.S4
	VORR   V21.B16, V20.B16, V20.B16
	VORR   V23.B16, V22.B16, V22.B16
	VORR   V20.B16, V17.B16, V17.B16
	VORR   V22.B16, V17.B16, V17.B16
	VADD   V18.S4, V0.S4, V0.S4    // 1 more
	VADD   V18.S4, V1.S4, V1.S4
	VADD   V18.S4, V2.S4, V2.S4
	VADD   V18.S4, V3.S4, V3.S4
	VCMEQ  V4.S4, V0.S4, V0.S4
	VCMEQ  V5.S4, V1.S4, V1.S4
	VCMEQ  V6.S4, V2.S4, V2.S4
	VCMEQ  V7.S4, V3.S4, V3.S4
	VADD   V1.S4, V0.S4, V0.S4
	VADD   V3.S4, V2.S4, V2.S4
	VADD   V2.S4, V0.S4, V0.S4
	VSUB   V0.S4, V16.S4, V16.S4
	SUBS   $1, R2, R2
	BNE    loop

	VADDV V16.S4, V16
	VMOV  V16.S[0], R3
	MOVD  R3, n+16(FP)
	VMOV  V17.D[0], R4
	VMOV  V17.D[1], R5
	ORR   R4, R5, R4
	CMP   $0, R4
	CSET  EQ, R4
	MOVB  R4, sorted+24(FP)
	RET

// func narrowNEON(dst *uint16, values *uint32, blocks int)
TEXT ·narrowNEON(SB), NOSPLIT, $0-24
	MOVD dst+0(FP), R0
	MOVD values+8(FP), R1
	MOVD blocks+16(FP), R2

loop:
	VLD1.P 64(R1), [V0.H8, V1.H8, V2.H8, V3.H8]
	VUZP1  V1.H8, V0.H8, V4.H8                  // the lower halves
	VUZP1  V3.H8, V2.H8, V5.H8
	VST1.P [V4.H8, V5.H8], 32(R0)
	SUBS   $1, R2, R2
	BNE    loop
	RET
