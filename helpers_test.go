// SPDX-License-Identifier: Apache-2.0

package goaring

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
	"unsafe"
)

// The tests compare every operation with the same one on a sorted slice, over
// random sets that mix all three layouts and favour the edges of containers.

// randomPart returns sorted values of one container in one of several styles.
func randomPart(r *rand.Rand) []uint16 {
	var w words
	switch r.IntN(9) {
	case 0: // a few values
		for range 1 + r.IntN(8) {
			v := r.IntN(containerSpan)
			setRange(&w, v, v+1)
		}
	case 1: // an array
		for range 1 + r.IntN(arrayMax) {
			v := r.IntN(containerSpan)
			setRange(&w, v, v+1)
		}
	case 2: // near the largest array
		for i := range arrayMax - 2 + r.IntN(5) {
			setRange(&w, i*15, i*15+1)
		}
	case 3: // a bitset
		for i := range w {
			w[i] = r.Uint64()
		}
	case 4: // a dense bitset
		for i := range w {
			w[i] = r.Uint64() | r.Uint64() | r.Uint64()
		}
	case 5: // a few runs
		for range 1 + r.IntN(5) {
			s := r.IntN(containerSpan)
			setRange(&w, s, min(containerSpan, s+1+r.IntN(20000)))
		}
	case 6: // many short runs
		for range 1 + r.IntN(1500) {
			s := r.IntN(containerSpan)
			setRange(&w, s, min(containerSpan, s+1+r.IntN(30)))
		}
	case 7: // everything, or all but one value
		setRange(&w, 0, containerSpan)
		if r.IntN(2) == 0 {
			v := r.IntN(containerSpan)
			clearRange(&w, v, v+1)
		}
	case 8: // the edges
		setRange(&w, 0, 1+r.IntN(3))
		setRange(&w, containerSpan-1-r.IntN(3), containerSpan)
	}
	out := make([]uint16, popcount(w[:]))
	extract(out, &w)
	return out
}

// randomKeys returns up to n increasing keys. They are usually close together,
// and often include the first or last key.
func randomKeys(r *rand.Rand, n int) []uint16 {
	first := 0
	switch r.IntN(4) {
	case 0:
		first = containerSpan - n
	case 1:
		first = r.IntN(containerSpan - 2*n)
	}
	var keys []uint16
	for k := first; k < min(first+2*n, containerSpan) && len(keys) < n; k++ {
		if r.IntN(3) > 0 {
			keys = append(keys, uint16(k))
		}
	}
	return keys
}

// randomValues returns the sorted values of a random set.
func randomValues(r *rand.Rand, containers int) []uint32 {
	var out []uint32
	for _, k := range randomKeys(r, containers) {
		for _, v := range randomPart(r) {
			out = append(out, join(k, v))
		}
	}
	return out
}

// build returns values as a Bitmap whose containers have random layouts from
// among those the format allows, including runs where they are wasteful.
func build(t testing.TB, r *rand.Rand, values []uint32) *Bitmap {
	t.Helper()
	b, err := FromSorted(values)
	if err != nil {
		t.Fatal(err)
	}
	out := new(Bitmap)
	add := func(k uint16, c container) {
		if skip := dataAlign * (1 + r.IntN(4)); r.IntN(4) == 0 {
			out.mem.grab(skip, dataAlign)
			out.mem.keep(skip)
			out.mem.gaps += uint32(skip)
		}
		out.add(k, out.mem.storeCopy(&c))
	}
	for i, k := range b.keys() {
		c := b.at(i)
		w := new(words)
		c.addTo(w)
		switch {
		case r.IntN(2) == 0:
			rs := make([]run, 0, c.countRuns())
			c.eachRun(func(s, e int) bool { rs = append(rs, newRun(s, e)); return true })
			add(k, container{unsafe.Pointer(&rs[0]), shape{c.card, uint16(len(rs)), runsKind}})
		case c.card > arrayMax:
			add(k, container{unsafe.Pointer(w), shape{c.card, bitsWords, bitsKind}})
		default:
			a := make([]uint16, c.card)
			extract(a, w)
			add(k, container{unsafe.Pointer(&a[0]), shape{c.card, uint16(c.card), arrayKind}})
		}
	}
	return out
}

// check fails the test unless b is well formed and has exactly the values want.
func check(t testing.TB, what string, b *Bitmap, want []uint32) {
	t.Helper()
	if err := problem(b); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	got := make([]uint32, 0, len(want))
	for v := range b.All() {
		got = append(got, v)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s: got %d values, want %d; first difference at %d", what, len(got), len(want), firstDifference(got, want))
	}
}

func firstDifference(a, b []uint32) int {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return i
		}
	}
	return min(len(a), len(b))
}

// problem returns an error if b breaks a rule that the rest of the package
// relies on.
func problem(b *Bitmap) error {
	if len(b.keys()) != len(b.entries()) {
		return fmt.Errorf("%d keys but %d containers", len(b.keys()), len(b.entries()))
	}
	for i := range b.keys() {
		c := b.at(i)
		switch {
		case i > 0 && b.keys()[i] <= b.keys()[i-1]:
			return fmt.Errorf("key %d out of order", i)
		case c.card <= 0 || c.card > containerSpan || c.len <= 0:
			return fmt.Errorf("container %d has %d values, length %d", i, c.card, c.len)
		case c.kind == arrayKind && (int32(c.len) != c.card || c.card > arrayMax):
			return fmt.Errorf("container %d is an array of %d", i, c.card)
		case c.kind == bitsKind && (c.len != bitsWords || c.card <= arrayMax):
			return fmt.Errorf("container %d is a bitset of %d", i, c.card)
		}
		if err := c.check(); err != nil {
			return fmt.Errorf("container %d: %w", i, err)
		}
	}
	return nil
}

// combineSorted is the model of the set operations: it merges sorted slices and
// keeps the values for which keep returns true.
func combineSorted(a, b []uint32, keep func(inA, inB bool) bool) []uint32 {
	out := []uint32{}
	for i, j := 0, 0; i < len(a) || j < len(b); {
		var v uint32
		inA := i < len(a) && (j == len(b) || a[i] <= b[j])
		inB := j < len(b) && (i == len(a) || b[j] <= a[i])
		if inA {
			v = a[i]
			i++
		}
		if inB {
			v = b[j]
			j++
		}
		if keep(inA, inB) {
			out = append(out, v)
		}
	}
	return out
}

func random(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, 1)) }

// rounds is how many random cases a test tries.
func rounds(n int) int {
	if testing.Short() {
		return max(1, n/10)
	}
	return n
}

// eachSeed runs f with every seed below n, shared out among the processors.
func eachSeed(t *testing.T, n int, f func(t *testing.T, seed uint64)) {
	workers := runtime.GOMAXPROCS(0)
	for w := range min(workers, n) {
		t.Run(fmt.Sprint("part ", w), func(t *testing.T) {
			t.Parallel()
			for seed := w; seed < n; seed += workers {
				f(t, uint64(seed))
			}
		})
	}
}
