// SPDX-License-Identifier: Apache-2.0

// Instructions that Go's assembler knows by name only from Go 1.27 on, for the versions
// before that. The arguments are the numbers of the registers, in the same order as the
// assembler has them.

// ANDNOT is VBIC M.B16, N.B16, D.B16: D is N without the bits of M.
#define ANDNOT(M, N, D) WORD $(0x4e601c00 | M<<16 | N<<5 | D)

// CMHSB is VCMHS M.B16, N.B16, D.B16: D has the lanes set where N is at least M.
#define CMHSB(M, N, D) WORD $(0x6e203c00 | M<<16 | N<<5 | D)

// CMHSH is VCMHS M.H8, N.H8, D.H8, the same for 16-bit lanes.
#define CMHSH(M, N, D) WORD $(0x6e603c00 | M<<16 | N<<5 | D)

// UMAXVH is VUMAXV N.H8, D: D is the largest lane of N.
#define UMAXVH(N, D) WORD $(0x6e70a800 | N<<5 | D)
