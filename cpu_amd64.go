// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

package goaring

// level is a set of processor features that the kernels are written for. Each
// includes the ones before it.
type level uint8

const (
	levelGo level = iota
	// levelAVX2 also has BMI1, BMI2 and POPCNT, as every such processor does.
	levelAVX2
	// levelAVX512 has the F, BW, DQ, VL, VBMI2 and VPOPCNTDQ parts: Ice Lake,
	// Zen 4 and later. Older processors with some of AVX-512 use AVX2.
	levelAVX512
)

// cpu is what this machine has. Only tests change it.
var cpu = detect(cpuid, xgetbv)

// detect works the level out from what the processor says of itself. xgetbv crashes
// on one without OSXSAVE, so that is looked at first.
func detect(cpuid func(leaf, sub uint32) (eax, ebx, ecx, edx uint32), xgetbv func() uint32) level {
	const (
		// Leaf 1, ECX.
		popcnt  = 1 << 23
		osxsave = 1 << 27
		avx     = 1 << 28
		// Leaf 7, EBX.
		avx2 = 1<<3 | 1<<5 | 1<<8            // BMI1, AVX2, BMI2
		wide = 1<<16 | 1<<17 | 1<<30 | 1<<31 // F, DQ, BW, VL
		// Leaf 7, ECX.
		wideMore = 1<<6 | 1<<14 // VBMI2, VPOPCNTDQ
		// The registers that the operating system saves.
		ymm = 1<<1 | 1<<2
		zmm = ymm | 1<<5 | 1<<6 | 1<<7
	)
	if most, _, _, _ := cpuid(0, 0); most < 7 {
		return levelGo
	}
	const base = popcnt | osxsave | avx
	if _, _, c, _ := cpuid(1, 0); c&base != base {
		return levelGo
	}
	saved := xgetbv()
	_, b, c, _ := cpuid(7, 0)
	switch {
	case saved&ymm != ymm || b&avx2 != avx2:
		return levelGo
	case saved&zmm != zmm || b&wide != wide || c&wideMore != wideMore:
		return levelAVX2
	default:
		return levelAVX512
	}
}

func cpuid(leaf, sub uint32) (eax, ebx, ecx, edx uint32)

// xgetbv returns the low half of register XCR0. It needs OSXSAVE.
func xgetbv() uint32
