// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

package goaring

import "testing"

// A kernel that the processor cannot run crashes the program, and so does xgetbv on
// one that does not have it.
func TestDetect(t *testing.T) {
	const (
		leaf1    = 1<<23 | 1<<27 | 1<<28 // POPCNT, OSXSAVE, AVX
		avx2     = 1<<3 | 1<<5 | 1<<8
		wide     = avx2 | 1<<16 | 1<<17 | 1<<30 | 1<<31
		wideMore = 1<<6 | 1<<14
		saved    = 0xe7
	)
	type processor struct{ most, c1, b7, c7, saved uint32 }
	full := processor{7, leaf1, wide, wideMore, saved}
	detected := func(p processor) level {
		return detect(func(leaf, _ uint32) (a, b, c, d uint32) {
			switch {
			case leaf == 0:
				return p.most, 0, 0, 0
			case leaf > p.most:
				t.Fatalf("%+v: asked for leaf %d", p, leaf)
			case leaf == 1:
				return 0, 0, p.c1, 0
			}
			return 0, p.b7, p.c7, 0
		}, func() uint32 {
			if p.c1&(1<<27) == 0 {
				t.Fatalf("%+v: xgetbv without OSXSAVE", p)
			}
			return p.saved
		})
	}
	if got := detected(full); got != levelAVX512 {
		t.Errorf("with everything: level %d", got)
	}
	if got := detected(processor{most: 6, c1: leaf1, b7: wide, c7: wideMore, saved: saved}); got != levelGo {
		t.Errorf("without leaf 7: level %d", got)
	}
	// Each feature that is missing takes away the levels that need it.
	for bit := range 32 {
		off := uint32(1) << bit
		for name, test := range map[string]struct {
			field *uint32
			base  uint32 // needed for AVX2
			wide  uint32 // needed for AVX-512 too
		}{
			"leaf 1, ECX": {&full.c1, leaf1, 0},
			"leaf 7, EBX": {&full.b7, avx2, wide},
			"leaf 7, ECX": {&full.c7, 0, wideMore},
			"XCR0":        {&full.saved, 0x6, saved &^ 1},
		} {
			before := *test.field
			*test.field &^= off
			want := levelAVX512
			if test.base&off != 0 {
				want = levelGo
			} else if test.wide&off != 0 {
				want = levelAVX2
			}
			if got := detected(full); got != want {
				t.Errorf("%s without bit %d: level %d, want %d", name, bit, got, want)
			}
			*test.field = before
		}
	}
}
