// SPDX-License-Identifier: Apache-2.0

package goaring

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// runsOf returns the runs of set bits.
func runsOf(w *words) []run {
	rs := make([]run, containerSpan/2)
	return rs[:bitsToRuns(rs, w)]
}

// randomRuns returns up to n runs whose lengths and gaps are mostly below spread,
// so that small spreads make runs that touch and overlap those of another list.
func randomRuns(r *rand.Rand, n, spread int) []run {
	var rs []run
	at := 0
	if r.IntN(3) > 0 {
		at = r.IntN(containerSpan)
	}
	for range n {
		end := at + 1 + r.IntN(spread)
		if r.IntN(50) == 0 {
			end += r.IntN(containerSpan)
		}
		if end = min(end, containerSpan); at >= end {
			break
		}
		rs = append(rs, newRun(at, end))
		at = end + 1 + r.IntN(spread)
	}
	return rs
}

// Every loop over runs must agree with the same operation on bitsets, and stay
// inside the room that it is promised.
func TestRunKernels(t *testing.T) {
	lists := [][]run{
		nil,
		{newRun(0, containerSpan)},
		{newRun(0, 1)},
		{newRun(containerSpan-1, containerSpan)},
		{newRun(0, 1), newRun(containerSpan-1, containerSpan)},
		{newRun(0, 100)},
		{newRun(100, 200)}, // touches the one before
		{newRun(100, containerSpan)},
		{newRun(1, containerSpan-1)},
	}
	var even, odd words // the most runs there can be, which touch everywhere
	for i := range even {
		even[i], odd[i] = 0x5555555555555555, 0xaaaaaaaaaaaaaaaa
	}
	lists = append(lists, runsOf(&even), runsOf(&odd))
	for _, x := range lists {
		for _, y := range lists {
			checkRunKernels(t, x, y)
		}
	}
	eachSeed(t, rounds(20000), func(t *testing.T, seed uint64) {
		r := random(seed)
		spread := 1 + r.IntN(1<<r.IntN(9))
		x := randomRuns(r, r.IntN(1<<r.IntN(9)), spread)
		y := randomRuns(r, r.IntN(1<<r.IntN(9)), spread)
		if r.IntN(4) == 0 { // mostly the same runs
			y = slices.Clone(x)
			for range min(3, len(y)) {
				i := r.IntN(len(y))
				y = slices.Delete(y, i, i+1)
			}
		}
		checkRunKernels(t, x, y)
	})
}

func checkRunKernels(t *testing.T, x, y []run) {
	t.Helper()
	const guard = 0xabcd
	var v, w words
	setRuns(&v, x)
	setRuns(&w, y)
	var plain words
	for _, r := range x {
		setRange(&plain, r.start(), r.end())
	}
	if v != plain {
		t.Fatalf("setRuns of %v sets %v", x, runsOf(&v))
	}

	for _, k := range []struct {
		name string
		o    op
		f    func(dst, x, y []run) (n, card int)
	}{
		{"intersectRuns", opAnd, intersectRuns},
		{"unionRuns", opOr, unionRuns},
		{"xorRuns", opXor, xorRuns},
		{"subtractRuns", opAndNot, subtractRuns},
	} {
		var out words
		wantCard := combineGo(k.o, &out, &v, &w)
		want := runsOf(&out)
		room := len(x) + len(y) + 1
		got := slices.Repeat([]run{{guard, guard}}, room+8)
		n, card := k.f(got[:room:room], x, y)
		if card != wantCard || !slices.Equal(got[:n], want) {
			t.Fatalf("%s of %v and %v: %d values in %v, want %d in %v", k.name, x, y, card, got[:n], wantCard, want)
		}
		if k.o == opAnd {
			if n := intersectRunsCount(x, y); n != wantCard {
				t.Fatalf("intersectRunsCount of %v and %v is %d, want %d", x, y, n, wantCard)
			}
			if got := runsIntersect(x, y); got != (wantCard > 0) {
				t.Fatalf("runsIntersect of %v and %v is %v", x, y, got)
			}
		}
	}

	a := make([]uint16, popcount(v[:]))
	extract(a, &v)
	back := make([]run, len(a))
	if n := arrayToRuns(back, a); !slices.Equal(back[:n], x) {
		t.Fatalf("arrayToRuns of %v gives %v", x, back[:n])
	}
	values := slices.Repeat([]uint16{guard}, len(a)+2)
	runsToArray(values[:len(a)+1], x)
	if !slices.Equal(values[:len(a)], a) || values[len(a)+1] != guard {
		t.Fatalf("runsToArray of %v gives %v", x, values)
	}
	for _, k := range []struct {
		name string
		o    op
		f    func(dst, a []uint16, rs []run) int
	}{
		{"arrayInRuns", opAnd, arrayInRuns},
		{"arrayOutsideRuns", opAndNot, arrayOutsideRuns},
	} {
		var out words
		want := make([]uint16, combineGo(k.o, &out, &v, &w))
		extract(want, &out)
		got := make([]uint16, len(a))
		if n := k.f(got, a, y); !slices.Equal(got[:n], want) {
			t.Fatalf("%s of %v and %v gives %v, want %v", k.name, x, y, got[:n], want)
		}
		if k.o == opAnd {
			if n := arrayInRunsCount(a, y); n != len(want) {
				t.Fatalf("arrayInRunsCount of %v and %v is %d, want %d", x, y, n, len(want))
			}
		}
	}
}
