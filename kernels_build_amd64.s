// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

#include "textflag.h"

// These read values of 32 bits that become a container.

// func followersAVX2(values *uint32, blocks int) (n int, sorted bool)
//
// Y4 has the count in each lane, and Y5 has bits set in lanes that were out of order.
TEXT ·followersAVX2(SB), NOSPLIT, $0-25
	MOVQ     values+0(FP), SI
	MOVQ     blocks+8(FP), CX
	VPXOR    Y4, Y4, Y4
	VPXOR    Y5, Y5, Y5
	VPCMPEQD Y6, Y6, Y6

loop:
	VMOVDQU  (SI), Y0
	VMOVDQU  32(SI), Y1
	VMOVDQU  4(SI), Y2
	VMOVDQU  36(SI), Y3
	VPMINUD  Y0, Y2, Y7
	VPMINUD  Y1, Y3, Y8
	VPCMPEQD Y2, Y7, Y7   // not larger
	VPCMPEQD Y3, Y8, Y8
	VPOR     Y7, Y5, Y5
	VPOR     Y8, Y5, Y5
	VPSUBD   Y6, Y0, Y0   // 1 more
	VPSUBD   Y6, Y1, Y1
	VPCMPEQD Y0, Y2, Y0
	VPCMPEQD Y1, Y3, Y1
	VPSUBD   Y0, Y4, Y4
	VPSUBD   Y1, Y4, Y4
	ADDQ     $64, SI
	DECQ     CX
	JNE      loop

	VEXTRACTI128 $1, Y4, X0
	VPADDD       X0, X4, X0
	VPSHUFD      $0x4e, X0, X1
	VPADDD       X1, X0, X0
	VPSHUFD      $0xb1, X0, X1
	VPADDD       X1, X0, X0
	VMOVD        X0, AX
	MOVQ         AX, n+16(FP)
	VPTEST       Y5, Y5
	SETEQ        sorted+24(FP)
	VZEROUPPER
	RET

// func narrowAVX2(dst *uint16, values *uint32, blocks int)
TEXT ·narrowAVX2(SB), NOSPLIT, $0-24
	MOVQ  dst+0(FP), DI
	MOVQ  values+8(FP), SI
	MOVQ  blocks+16(FP), CX
	VPXOR Y2, Y2, Y2

loop:
	VPBLENDW  $0x55, (SI), Y2, Y0   // without the upper halves
	VPBLENDW  $0x55, 32(SI), Y2, Y1
	VPACKUSDW Y1, Y0, Y0
	VPERMQ    $0xd8, Y0, Y0
	VMOVDQU   Y0, (DI)
	ADDQ      $64, SI
	ADDQ      $32, DI
	DECQ      CX
	JNE       loop
	VZEROUPPER
	RET
