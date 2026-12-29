// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

#include "textflag.h"

// Both functions here look for the word in X0 among the n sorted ones at DI. NARROW
// cuts them down to 80, five vectors, at R8. Each step looks at the ends of three
// quarters at once and has no branch on what it finds. It keeps R8 at or before the
// first value that is not less than v, which is at most CX further on. n must be at
// least 80.
#define NARROW \
	LEAQ    -160(DI)(CX*2), R9     \
	CMPQ    CX, $80                \
	JLT     narrowed               \
narrow: \
	MOVQ    CX, DX                 \
	SHRQ    $2, DX                 \
	LEAQ    (DX)(DX*2), SI         \
	LEAQ    (R8)(DX*2), R10        \
	LEAQ    (R8)(DX*4), R11        \
	LEAQ    (R8)(SI*2), R12        \
	CMPW    -2(R10), AX            \
	CMOVQCS R10, R8                \
	CMPW    -2(R11), AX            \
	CMOVQCS R11, R8                \
	CMPW    -2(R12), AX            \
	CMOVQCS R12, R8                \
	SUBQ    SI, CX                 \
	CMPQ    CX, $80                \
	JGE     narrow                 \
narrowed: \
	CMPQ    R8, R9                 \
	CMOVQHI R9, R8

#define COMPARE \
	VPCMPEQW (R8), Y0, Y1    \
	VPCMPEQW 32(R8), Y0, Y2  \
	VPCMPEQW 64(R8), Y0, Y3  \
	VPCMPEQW 96(R8), Y0, Y4  \
	VPCMPEQW 128(R8), Y0, Y5

// func hasAVX2(a *uint16, n int, v uint16) bool
TEXT ·hasAVX2(SB), NOSPLIT, $0-25
	MOVQ    a+0(FP), DI
	MOVQ    n+8(FP), CX
	MOVWLZX v+16(FP), AX
	MOVQ    DI, R8
	VMOVD   AX, X0
	VPBROADCASTW X0, Y0
	CMPQ    CX, $80
	JLT     few
	NARROW
	COMPARE
	VPOR    Y1, Y2, Y1
	VPOR    Y3, Y4, Y3
	VPOR    Y1, Y5, Y1
	VPOR    Y1, Y3, Y1
	VPTEST  Y1, Y1
	SETNE   ret+24(FP)
	VZEROUPPER
	RET

few: // the last vector overlaps the one before it
	LEAQ     -32(DI)(CX*2), R9
	VPCMPEQW (R9), Y0, Y1

next:
	CMPQ     DI, R9
	JCC      last
	VPCMPEQW (DI), Y0, Y2
	VPOR     Y1, Y2, Y1
	ADDQ     $32, DI
	JMP      next

last:
	VPTEST Y1, Y1
	SETNE  ret+24(FP)
	VZEROUPPER
	RET

// func placeAVX2(a *uint16, n int, v uint16) int
TEXT ·placeAVX2(SB), NOSPLIT, $0-32
	MOVQ    a+0(FP), DI
	MOVQ    n+8(FP), CX
	MOVWLZX v+16(FP), AX
	MOVQ    DI, R8
	VMOVD   AX, X0
	VPBROADCASTW X0, Y0
	NARROW
	COMPARE
	VPOR    Y1, Y2, Y6
	VPOR    Y3, Y4, Y7
	VPOR    Y6, Y5, Y6
	VPOR    Y6, Y7, Y6
	VPTEST  Y6, Y6
	JEQ     none

	// Only one lane matches. Packed to bytes, the first four vectors make 64 bits, in
	// which the halves of the vectors are out of order.
	VPACKSSWB Y2, Y1, Y1
	VPACKSSWB Y4, Y3, Y3
	VPERMQ    $0xd8, Y1, Y1
	VPERMQ    $0xd8, Y3, Y3
	VPMOVMSKB Y1, DX
	VPMOVMSKB Y3, BX
	SHLQ      $32, BX
	ORQ       BX, DX
	VPMOVMSKB Y5, BX
	BSFQ      BX, BX
	SHRQ      $1, BX
	ADDQ      $64, BX
	BSFQ      DX, DX
	CMOVQEQ   BX, DX
	SUBQ      DI, R8
	SHRQ      $1, R8
	ADDQ      R8, DX
	MOVQ      DX, ret+24(FP)
	VZEROUPPER
	RET

none:
	MOVQ $-1, ret+24(FP)
	VZEROUPPER
	RET

// func placeKeyAVX2(keys *uint16, n int, key uint16) int
TEXT ·placeKeyAVX2(SB), NOSPLIT, $0-32
	MOVQ         keys+0(FP), DI
	MOVQ         n+8(FP), CX
	VPBROADCASTW key+16(FP), Y0
	VPCMPEQW     (DI), Y0, Y1
	VPMOVMSKB    Y1, AX
	VZEROUPPER
	MOVQ         $-1, DX
	BSFL         AX, AX
	CMOVQEQ      DX, AX
	SHRQ         $1, AX
	CMPQ         AX, CX
	CMOVQCC      DX, AX
	MOVQ         AX, ret+24(FP)
	RET
