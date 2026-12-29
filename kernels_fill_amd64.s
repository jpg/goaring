// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

#include "textflag.h"

// These write values of 32 bits for a Cursor.

// func widenAVX2(dst *uint32, a *uint16, blocks int, base uint32)
TEXT ·widenAVX2(SB), NOSPLIT, $0-28
	MOVQ         dst+0(FP), DI
	MOVQ         a+8(FP), SI
	MOVQ         blocks+16(FP), CX
	MOVL         base+24(FP), AX
	VMOVD        AX, X2
	VPBROADCASTD X2, Y2

loop:
	VPMOVZXWD (SI), Y0
	VPMOVZXWD 16(SI), Y1
	VPOR      Y2, Y0, Y0
	VPOR      Y2, Y1, Y1
	VMOVDQU   Y0, (DI)
	VMOVDQU   Y1, 32(DI)
	ADDQ      $32, SI
	ADDQ      $64, DI
	DECQ      CX
	JNE       loop
	VZEROUPPER
	RET

// func countUpAVX2(dst *uint32, blocks int, v uint32)
TEXT ·countUpAVX2(SB), NOSPLIT, $0-20
	MOVQ         dst+0(FP), DI
	MOVQ         blocks+8(FP), CX
	MOVL         v+16(FP), AX
	VMOVD        AX, X0
	VPBROADCASTD X0, Y0
	VPADDD       ·upTo8(SB), Y0, Y0
	VPBROADCASTD ·eight(SB), Y2
	VPADDD       Y2, Y0, Y1
	VPADDD       Y2, Y2, Y2

loop:
	VMOVDQU Y0, (DI)
	VMOVDQU Y1, 32(DI)
	VPADDD  Y2, Y0, Y0
	VPADDD  Y2, Y1, Y1
	ADDQ    $64, DI
	DECQ    CX
	JNE     loop
	VZEROUPPER
	RET

// func fillRunsAVX2(dst *uint32, room int, rs *run, n int, base uint32) (k, i int)
//
// Whole vectors are written, and the next run goes over what was too much. It
// stops when there might not be room for that.
TEXT ·fillRunsAVX2(SB), NOSPLIT, $0-56
	MOVQ         dst+0(FP), DI
	MOVQ         room+8(FP), R8
	MOVQ         rs+16(FP), SI
	MOVQ         n+24(FP), CX
	MOVL         base+32(FP), AX
	VMOVD        AX, X3
	VPBROADCASTD X3, Y3
	VPOR         ·upTo8(SB), Y3, Y3
	VPBROADCASTD ·eight(SB), Y2
	SUBQ         $8, R8               // the room for whole runs
	XORL         AX, AX
	XORL         BX, BX

loop:
	CMPQ         BX, CX
	JGE          done
	MOVWLZX      2(SI)(BX*4), DX
	LEAQ         1(AX)(DX*1), R9      // the end of this run in dst
	CMPQ         R9, R8
	JGT          done
	MOVWLZX      (SI)(BX*4), R10
	VMOVD        R10, X0
	VPBROADCASTD X0, Y0
	VPADDD       Y3, Y0, Y0

run:
	VMOVDQU Y0, (DI)(AX*4)
	VPADDD  Y2, Y0, Y0
	ADDQ    $8, AX
	CMPQ    AX, R9
	JLT     run
	MOVQ    R9, AX
	INCQ    BX
	JMP     loop

done:
	MOVQ AX, k+40(FP)
	MOVQ BX, i+48(FP)
	VZEROUPPER
	RET

// func fillWordsAVX512(dst *uint32, room int, w *words, from int, base uint32) (k, to int)
//
// It is extractAVX512 for values of 32 bits, and it goes on for as long as there is
// room for the vectors that a word needs. AX moves only when all of them are written.
TEXT ·fillWordsAVX512(SB), NOSPLIT, $0-56
	MOVQ         dst+0(FP), DI
	MOVQ         room+8(FP), R8
	MOVQ         w+16(FP), SI
	MOVQ         from+24(FP), BX
	MOVL         base+32(FP), CX
	XORL         AX, AX
	VMOVDQU64    ·byteIota(SB), Z4
	MOVQ         BX, DX
	SHLQ         $6, DX
	ORL          DX, CX
	VPBROADCASTD CX, Z5               // the value of the word's first bit
	MOVL         $64, CX
	VPBROADCASTD CX, Z6

loop:
	CMPQ          BX, $1024
	JGE           done
	LEAQ          16(AX), R9
	CMPQ          R9, R8
	JGT           done
	MOVQ          (SI)(BX*8), DX
	KMOVQ         DX, K1
	VPCOMPRESSB.Z Z4, K1, Z0
	VPMOVZXBD     X0, Z1
	VPADDD        Z5, Z1, Z1
	VMOVDQU64     Z1, (DI)(AX*4)
	POPCNTQ       DX, DX
	CMPQ          DX, $16
	JLS           next
	LEAQ          32(AX), R9
	CMPQ          R9, R8
	JGT           done
	VEXTRACTI32X4 $1, Z0, X1
	VPMOVZXBD     X1, Z1
	VPADDD        Z5, Z1, Z1
	VMOVDQU64     Z1, 64(DI)(AX*4)
	CMPQ          DX, $32
	JLS           next
	LEAQ          64(AX), R9
	CMPQ          R9, R8
	JGT           done
	VEXTRACTI32X4 $2, Z0, X1
	VPMOVZXBD     X1, Z1
	VPADDD        Z5, Z1, Z1
	VMOVDQU64     Z1, 128(DI)(AX*4)
	VEXTRACTI32X4 $3, Z0, X1
	VPMOVZXBD     X1, Z1
	VPADDD        Z5, Z1, Z1
	VMOVDQU64     Z1, 192(DI)(AX*4)

next:
	ADDQ   DX, AX
	VPADDD Z6, Z5, Z5
	INCQ   BX
	JMP    loop

done:
	MOVQ AX, k+40(FP)
	MOVQ BX, to+48(FP)
	VZEROUPPER
	RET
