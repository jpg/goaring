// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

#include "textflag.h"

// Bitsets. COUNT4 adds the bits of Z0 to Z3 to the sums in Z4 to Z7.
#define COUNT4 \
	VPOPCNTQ Z0, Z0    \
	VPOPCNTQ Z1, Z1    \
	VPOPCNTQ Z2, Z2    \
	VPOPCNTQ Z3, Z3    \
	VPADDQ Z0, Z4, Z4  \
	VPADDQ Z1, Z5, Z5  \
	VPADDQ Z2, Z6, Z6  \
	VPADDQ Z3, Z7, Z7

#define ZERO4 \
	VPXOR Y4, Y4, Y4 \
	VPXOR Y5, Y5, Y5 \
	VPXOR Y6, Y6, Y6 \
	VPXOR Y7, Y7, Y7

// SUM4 adds the sums up in AX.
#define SUM4 \
	VPADDQ Z5, Z4, Z4        \
	VPADDQ Z7, Z6, Z6        \
	VPADDQ Z6, Z4, Z4        \
	VEXTRACTI64X4 $1, Z4, Y5 \
	VPADDQ Y5, Y4, Y4        \
	VEXTRACTI128 $1, Y4, X5  \
	VPADDQ X5, X4, X4        \
	VPSRLDQ $8, X4, X5       \
	VPADDQ X5, X4, X4        \
	VMOVQ X4, AX

#define AND(Y, X) VPANDQ Y, X, X
#define OR(Y, X) VPORQ Y, X, X
#define XOR(Y, X) VPXORQ Y, X, X

// VPANDN takes the complement of the operand that cannot be in memory.
#define ANDNOT(Y, X) \
	VMOVDQU64 Y, Z8   \
	VPANDNQ   X, Z8, X

// LOAD4 reads the 256 bytes at BX of the bitset at SI.
#define LOAD4 \
	VMOVDQU64 (SI)(BX*1), Z0       \
	VMOVDQU64 64(SI)(BX*1), Z1     \
	VMOVDQU64 128(SI)(BX*1), Z2    \
	VMOVDQU64 192(SI)(BX*1), Z3

// WITH4 combines them with those of the bitset at R.
#define WITH4(OP, R) \
	OP((R)(BX*1), Z0)              \
	OP(64(R)(BX*1), Z1)            \
	OP(128(R)(BX*1), Z2)           \
	OP(192(R)(BX*1), Z3)

#define STORE4 \
	VMOVDQU64 Z0, (DI)(BX*1)       \
	VMOVDQU64 Z1, 64(DI)(BX*1)     \
	VMOVDQU64 Z2, 128(DI)(BX*1)    \
	VMOVDQU64 Z3, 192(DI)(BX*1)

#define COMBINE(OP) \
	MOVQ dst+0(FP), DI             \
	MOVQ x+8(FP), SI               \
	MOVQ y+16(FP), DX              \
	XORL BX, BX                    \
	ZERO4                          \
loop: \
	LOAD4                          \
	WITH4(OP, DX)                  \
	STORE4                         \
	COUNT4                         \
	ADDQ $256, BX                  \
	CMPQ BX, $8192                 \
	JNE  loop                      \
	SUM4                           \
	MOVQ AX, ret+24(FP)            \
	VZEROUPPER                     \
	RET

// EIGHT is the body of a function that combines eight bitsets with OP.
#define EIGHT(OP) \
	MOVQ dst+0(FP), DI             \
	MOVQ xs+8(FP), CX              \
	MOVQ 0(CX), SI                 \
	MOVQ 8(CX), DX                 \
	MOVQ 16(CX), R8                \
	MOVQ 24(CX), R9                \
	MOVQ 32(CX), R10               \
	MOVQ 40(CX), R11               \
	MOVQ 48(CX), R12               \
	MOVQ 56(CX), R13               \
	XORL BX, BX                    \
	ZERO4                          \
loop: \
	LOAD4                          \
	WITH4(OP, DX)                  \
	WITH4(OP, R8)                  \
	WITH4(OP, R9)                  \
	WITH4(OP, R10)                 \
	WITH4(OP, R11)                 \
	WITH4(OP, R12)                 \
	WITH4(OP, R13)                 \
	STORE4                         \
	COUNT4                         \
	ADDQ $256, BX                  \
	CMPQ BX, $8192                 \
	JNE  loop                      \
	SUM4                           \
	MOVQ AX, ret+16(FP)            \
	VZEROUPPER                     \
	RET

// func andAVX512(dst, x, y *words) int
TEXT ·andAVX512(SB), NOSPLIT, $0-32
	COMBINE(AND)

// func orAVX512(dst, x, y *words) int
TEXT ·orAVX512(SB), NOSPLIT, $0-32
	COMBINE(OR)

// func xorAVX512(dst, x, y *words) int
TEXT ·xorAVX512(SB), NOSPLIT, $0-32
	COMBINE(XOR)

// func andNotAVX512(dst, x, y *words) int
TEXT ·andNotAVX512(SB), NOSPLIT, $0-32
	COMBINE(ANDNOT)

// func andEightAVX512(dst *words, xs *[8]*words) int
TEXT ·andEightAVX512(SB), NOSPLIT, $0-24
	EIGHT(AND)

// func orEightAVX512(dst *words, xs *[8]*words) int
TEXT ·orEightAVX512(SB), NOSPLIT, $0-24
	EIGHT(OR)

// func andCountAVX512(x, y *words) int
TEXT ·andCountAVX512(SB), NOSPLIT, $0-24
	MOVQ x+0(FP), SI
	MOVQ y+8(FP), DX
	XORL BX, BX
	ZERO4

loop:
	LOAD4
	WITH4(AND, DX)
	COUNT4
	ADDQ $256, BX
	CMPQ BX, $8192
	JNE  loop
	SUM4
	MOVQ AX, ret+16(FP)
	VZEROUPPER
	RET

// func popcountAVX512(w *uint64, blocks int) int
TEXT ·popcountAVX512(SB), NOSPLIT, $0-24
	MOVQ w+0(FP), SI
	MOVQ blocks+8(FP), CX
	ZERO4

loop:
	VMOVDQU64 (SI), Z0
	VMOVDQU64 64(SI), Z1
	VMOVDQU64 128(SI), Z2
	VMOVDQU64 192(SI), Z3
	COUNT4
	ADDQ $256, SI
	DECQ CX
	JNE  loop
	SUM4
	MOVQ AX, ret+16(FP)
	VZEROUPPER
	RET

// func bitsRunCountAVX512(w *words) int
TEXT ·bitsRunCountAVX512(SB), NOSPLIT, $0-16
	MOVQ  w+0(FP), SI
	MOVL  $128, CX
	VPXOR Y3, Y3, Y3 // the vector before
	VPXOR Y4, Y4, Y4

loop:
	VMOVDQU64 (SI), Z0
	VALIGNQ   $7, Z3, Z0, Z1 // the word before each word
	VPSHLDQ   $1, Z1, Z0, Z1 // the lower neighbour of each bit
	VPANDNQ   Z0, Z1, Z1
	VPOPCNTQ  Z1, Z1
	VPADDQ    Z1, Z4, Z4
	VMOVDQA64 Z0, Z3
	ADDQ      $64, SI
	DECQ      CX
	JNE       loop
	VPXOR     Y5, Y5, Y5
	VPXOR     Y6, Y6, Y6
	VPXOR     Y7, Y7, Y7
	SUM4
	MOVQ AX, ret+8(FP)
	VZEROUPPER
	RET

// func extractAVX512(dst *uint16, w *words, n int) (k, i int)
//
// It turns each word into its positions as bytes, and those into values. Words of
// zero are passed over eight at a time.
TEXT ·extractAVX512(SB), NOSPLIT, $0-40
	MOVQ      dst+0(FP), DI
	MOVQ      w+8(FP), SI
	MOVQ      n+16(FP), R8
	SUBQ      $64, R8          // the last place with room for a whole word's values
	XORL      AX, AX
	XORL      BX, BX
	VMOVDQU64 ·byteIota(SB), Z4

eight:
	VMOVDQU64 (SI)(BX*8), Z2
	VPTESTMQ  Z2, Z2, K2
	KMOVB     K2, R9           // the words that are not zero
	TESTL     R9, R9
	JEQ       next

word:
	TZCNTL        R9, R10
	ADDQ          BX, R10
	CMPQ          AX, R8
	JGT           full
	MOVQ          (SI)(R10*8), DX
	KMOVQ         DX, K1
	VPCOMPRESSB.Z Z4, K1, Z0
	SHLL          $6, R10
	VPBROADCASTW  R10, Z5      // the value of the word's first bit
	VPMOVZXBW     Y0, Z1
	VPADDW        Z5, Z1, Z1
	VMOVDQU64     Z1, (DI)(AX*2)
	POPCNTQ       DX, DX
	CMPQ          DX, $32
	JLS           counted
	VEXTRACTI64X4 $1, Z0, Y0
	VPMOVZXBW     Y0, Z1
	VPADDW        Z5, Z1, Z1
	VMOVDQU64     Z1, 64(DI)(AX*2)

counted:
	ADDQ  DX, AX
	BLSRL R9, R9
	JNE   word

next:
	ADDQ $8, BX
	CMPQ BX, $1024
	JNE  eight
	JMP  done

full:
	MOVQ R10, BX

done:
	MOVQ AX, k+24(FP)
	MOVQ BX, i+32(FP)
	VZEROUPPER
	RET
