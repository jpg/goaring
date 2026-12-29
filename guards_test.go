// SPDX-License-Identifier: Apache-2.0

package goaring

import (
	"slices"
	"testing"
)

// The package never asks for what is not there. If a change makes it do so, that
// must stop the program rather than give a wrong answer.
func TestGuards(t *testing.T) {
	t.Parallel()
	b := FromRange(10, 20)
	c := b.at(0)
	bits := new(words)
	setRange(bits, 3, 7)
	if c.kind != runsKind {
		t.Fatalf("%d values in a row have layout %d", c.card, c.kind)
	}
	for name, test := range map[string]struct {
		f    func()
		want string
	}{
		"a container too many":    {func() { b.at(1) }, "goaring: no such container"},
		"a container below 0":     {func() { b.at(-1) }, "goaring: no such container"},
		"a rank past the runs":    {func() { c.selectAt(10) }, "goaring: rank out of range"},
		"a rank past the bitset":  {func() { selectBit(bits, 4) }, "goaring: rank out of range"},
		"an error where is none":  {func() { notSorted([]uint32{1, 2, 3}) }, "goaring: values are sorted"},
		"more than 1<<32 values":  {func() { FromWords(make([]uint64, maxValues/64+1)) }, "goaring: bitset is too large"},
		"none, for the last rank": {func() { c.selectAt(9); selectBit(bits, 3) }, ""},
	} {
		got := func() (got any) {
			defer func() { got = recover() }()
			test.f()
			return nil
		}()
		if got != test.want && (got != nil || test.want != "") {
			t.Errorf("%s: panicked with %v, want %q", name, got, test.want)
		}
	}
}

func TestEmpty(t *testing.T) {
	t.Parallel()
	for name, b := range map[string]*Bitmap{"zero": new(Bitmap), "emptied": And(nil, Of(1), Of(2)), "no words": FromWords(make([]uint64, 5))} {
		if v, ok := b.Min(); v != 0 || ok {
			t.Errorf("%s: Min = %d, %v", name, v, ok)
		}
		if v, ok := b.Max(); v != 0 || ok {
			t.Errorf("%s: Max = %d, %v", name, v, ok)
		}
	}
	if n := lastBit(new(words)); n != -1 {
		t.Errorf("the last bit of none is %d", n)
	}
}

// A search of an array in plain Go, for lengths on both sides of each way it has.
func TestHasGo(t *testing.T) {
	t.Parallel()
	r := random(12)
	for n := range 100 {
		for _, limit := range []int{n + 3, 5000, containerSpan} {
			a := randomArray(r, n, limit)
			for _, v := range append(slices.Clone(a), 0, 1, uint16(r.IntN(limit)), containerSpan/2, containerSpan-1) {
				if got, want := hasGo(a, v), slices.Contains(a, v); got != want {
					t.Fatalf("hasGo(%v, %d) = %v", a, v, got)
				}
			}
		}
	}
}
