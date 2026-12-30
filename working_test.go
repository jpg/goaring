// SPDX-License-Identifier: Apache-2.0
//go:build goaring_native

package goaring

import (
	"fmt"
	"slices"
	"testing"
)

func checkNative(t testing.TB, n *Native, want []uint32) {
	t.Helper()
	if n.Count() != uint64(len(want)) || n.MemSize() == 0 {
		t.Fatalf("native has %d values in %d bytes, want %d values", n.Count(), n.MemSize(), len(want))
	}
	c := n.Cursor()
	got := make([]uint32, len(want)+1)
	if m := c.Fill(got); !slices.Equal(got[:m], want) {
		t.Fatalf("native cursor returned %d values, want %d", m, len(want))
	}
	for _, v := range []uint32{0, 1, 65535, 65536, ^uint32(0)} {
		if _, ok := slices.BinarySearch(want, v); n.Contains(v) != ok {
			t.Fatalf("Contains(%d) = %v, want %v", v, !ok, ok)
		}
	}
	b := n.Bitmap()
	check(t, "portable", b, want)
	buf, err := b.AppendBinary(nil)
	if err != nil {
		t.Fatal(err)
	}
	opened, err := Open(buf)
	if err != nil {
		t.Fatal(err)
	}
	if !Equal(b, opened) {
		t.Fatal("round trip changed values")
	}
}

func TestNative(t *testing.T) {
	eachSeed(t, rounds(180), func(t *testing.T, seed uint64) {
		r := random(seed)
		a, b := randomValues(r, r.IntN(8)), randomValues(r, r.IntN(8))
		x, err := NativeFromSorted(a)
		if err != nil {
			t.Fatal(err)
		}
		y := build(t, r, b).Native()
		and := func(x, y bool) bool { return x && y }
		common := len(combineSorted(a, b, and))
		if x.AndCount(y) != uint64(common) || x.Intersects(y) != (common > 0) {
			t.Fatalf("seed %d: wrong intersection, want %d", seed, common)
		}
		var dst Native
		for _, op := range []struct {
			apply func(*Native, *Native, *Native) *Native
			keep  func(bool, bool) bool
		}{
			{(*Native).And, and},
			{(*Native).Or, func(x, y bool) bool { return x || y }},
			{(*Native).Xor, func(x, y bool) bool { return x != y }},
			{(*Native).AndNot, func(x, y bool) bool { return x && !y }},
		} {
			want := combineSorted(a, b, op.keep)
			checkNative(t, op.apply(&dst, x, y), want)
			// Chain operations with the result as either input.
			checkNative(t, dst.AndNot(&dst, y), combineSorted(want, b, func(x, y bool) bool { return x && !y }))
			checkNative(t, dst.Or(y, &dst), combineSorted(want, b, func(x, y bool) bool { return x || y }))
		}
		checkNative(t, x, a)
		checkNative(t, y, b)
		checkNative(t, x.Xor(x, x), nil)
	})
}

// Both inputs are bitsets. Their intersection has exactly n values.
func nativePair(n int) (*Bitmap, *Bitmap) {
	var a, b words
	for i := range a {
		a[i] = 0x5555555555555555
		b[i] = 0x2222222222222222
	}
	for i := range n {
		at := 2 * (i * (containerSpan / 2) / n)
		b[at/64] |= 1 << (at % 64)
	}
	return FromWords(a[:]), FromWords(b[:])
}

func TestNativeCutoffs(t *testing.T) {
	var dst Native
	for _, n := range []int{0, 1, 511, 512, 2047, 2048, 4095, 4096, 4097, 8192} {
		a, b := nativePair(n)
		dst.And(a.Native(), b.Native())
		if dst.Count() != uint64(n) || n > 0 && (dst.b.at(0).kind == bitsKind) != (n >= 512) {
			t.Fatalf("unexpected result for %d", n)
		}
		want := And(nil, a, b)
		if err := problem(want); err != nil {
			t.Fatal(err)
		}
		if !Equal(want, dst.Bitmap()) {
			t.Fatalf("intersection changed for %d", n)
		}
		if n > 0 && (want.Native().b.at(0).kind == bitsKind) != (n >= 2048) {
			t.Fatalf("unexpected input layout for %d", n)
		}
	}
	for _, ids := range [][]uint32{{1, 1}, {2, 1}, {1, 2, 1 << 16, 1 << 16}, {1, 1 << 16, 0}} {
		if b, err := NativeFromSorted(ids); b != nil || err == nil {
			t.Fatalf("accepted %v", ids)
		}
	}
	checkNative(t, new(Bitmap).Native(), nil)
	full := FromRange(0, 1<<32).Native()
	if full.Count() != 1<<32 || !full.Contains(^uint32(0)) {
		t.Fatal("full universe")
	}
}

func TestNativeRuns(t *testing.T) {
	for _, tc := range []struct {
		runs, length int
		want         kind
	}{
		{255, 17, runsKind},
		{256, 16, runsKind},
		{256, 17, bitsKind},
	} {
		var ids []uint32
		for i := range tc.runs {
			for j := range tc.length {
				ids = append(ids, uint32(32*i+j))
			}
		}
		n, err := NativeFromSorted(ids)
		if err != nil {
			t.Fatal(err)
		}
		prepared := Of(ids...).Native()
		for _, x := range []*Native{n, prepared} {
			if x.b.at(0).kind != tc.want {
				t.Fatalf("%d runs of %d values: got kind %d, want %d", tc.runs, tc.length, x.b.at(0).kind, tc.want)
			}
			checkNative(t, x, ids)
		}
	}
}

func TestNativeOwnership(t *testing.T) {
	a, b := nativePair(2048)
	buf, err := And(nil, a, b).AppendBinary(nil)
	if err != nil {
		t.Fatal(err)
	}
	src, err := Open(buf)
	if err != nil {
		t.Fatal(err)
	}
	n := src.Native()
	clear(buf)
	out := n.Bitmap()
	n.AndNot(n, n)
	if !Equal(out, And(nil, a, b)) {
		t.Fatal("conversion shared storage")
	}
}

func BenchmarkNativeIntersection(b *testing.B) {
	for _, n := range []int{128, 511, 512, 1024, 2048, 4096, 4097, 8192} {
		a, c := nativePair(n)
		x, y := a.Native(), c.Native()
		b.Run(fmt.Sprintf("%d/Bitmap", n), func(b *testing.B) {
			var dst Bitmap
			And(&dst, a, c)
			for b.Loop() {
				And(&dst, a, c)
			}
			if dst.Count() != uint64(n) {
				b.Fatal(dst.Count())
			}
		})
		b.Run(fmt.Sprintf("%d/Native", n), func(b *testing.B) {
			var dst Native
			dst.And(x, y)
			for b.Loop() {
				dst.And(x, y)
			}
			if dst.Count() != uint64(n) {
				b.Fatal(dst.Count())
			}
		})
	}
}
