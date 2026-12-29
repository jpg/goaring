// SPDX-License-Identifier: Apache-2.0

package goaring

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"unsafe"
)

// Kernels with a version in assembly must agree with the one in Go. The inputs
// include every byte full, where a count that does not fit its lane would show.
func TestBitsetKernels(t *testing.T) { eachLevel(t, testBitsetKernels) }

func testBitsetKernels(t *testing.T) {
	r := random(1)
	inputs := []*words{new(words), new(words)}
	setRange(inputs[1], 0, containerSpan)
	for range 40 {
		w := new(words)
		for _, v := range randomPart(r) {
			setRange(w, int(v), int(v)+1)
		}
		inputs = append(inputs, w)
	}
	for i := range inputs {
		var eight [8]*words
		for j := range eight {
			eight[j] = inputs[(i+j*j)%len(inputs)]
		}
		for _, o := range []op{opAnd, opOr} {
			var got, want words
			n, m := combineEight(o, &got, &eight), combineEightGo(o, &want, &eight)
			if n != m || got != want {
				t.Fatalf("combineEight %d from input %d: count %d, want %d", o, i, n, m)
			}
			pairs := *eight[0]
			for _, x := range eight[1:] {
				m = combineGo(o, &pairs, &pairs, x)
			}
			if n != m || got != pairs {
				t.Fatalf("combineEight %d from input %d is not what pairs of them give", o, i)
			}
			for j := range eight {
				inPlace, others := *eight[j], eight
				others[j] = &inPlace
				if combineEight(o, &inPlace, &others) != n || inPlace != got {
					t.Fatalf("combineEight %d from input %d in place of number %d", o, i, j)
				}
			}
		}
	}
	for i, x := range inputs {
		for j, y := range inputs {
			for _, o := range []op{opAnd, opOr, opXor, opAndNot} {
				var got, want words
				n, m := combine(o, &got, x, y), combineGo(o, &want, x, y)
				if n != m || got != want {
					t.Fatalf("combine %d of inputs %d and %d: count %d, want %d", o, i, j, n, m)
				}
				inPlace := *x
				if combine(o, &inPlace, &inPlace, y) != m || inPlace != want {
					t.Fatalf("combine %d in place of inputs %d and %d", o, i, j)
				}
			}
			if n, m := andCount(x, y), andCountGo(x, y); n != m {
				t.Fatalf("andCount of inputs %d and %d is %d, want %d", i, j, n, m)
			}
		}
		if n, m := bitsRunCount(x), bitsRunCountGo(x); n != m {
			t.Fatalf("bitsRunCount of input %d is %d, want %d", i, n, m)
		}
		// extract gets exactly the room it needs.
		want := make([]uint16, popcountGo(x[:]))
		extractGo(want, x, 0)
		got := make([]uint16, len(want)+64)
		if n := extract(got[:len(want):len(want)], x); n != len(want) || !slices.Equal(got[:n], want) {
			t.Fatalf("extract of input %d gives %d values, want %d", i, n, len(want))
		}
		if slices.Max(got[len(want):]) != 0 {
			t.Fatalf("extract of input %d wrote past the end", i)
		}
		for range 50 {
			from := r.IntN(bitsWords)
			w := x[from : from+r.IntN(bitsWords-from+1)]
			if n, m := popcount(w), popcountGo(w); n != m {
				t.Fatalf("popcount of %d words from %d is %d, want %d", len(w), from, n, m)
			}
		}
	}
}

// randomArray returns n sorted values below limit.
func randomArray(r *rand.Rand, n, limit int) []uint16 {
	var w words
	for range n {
		v := r.IntN(limit)
		setRange(&w, v, v+1)
	}
	out := make([]uint16, popcount(w[:]))
	extract(out, &w)
	return out
}

// mergeKernels are the merges, and what chooses between them and searching, that write a result, with the room they need for it.
var mergeKernels = []struct {
	name        string
	room        func(nx, ny int) int
	fast, plain func(dst, x, y []uint16) int
}{
	{"mergeAnd", func(nx, ny int) int { return min(nx, ny) + mergeRoom }, mergeAnd, mergeAndGo},
	{"mergeAndNot", func(nx, _ int) int { return nx + mergeRoom }, mergeAndNot, mergeAndNotGo},
	{"mergeOr", func(nx, ny int) int { return nx + ny + mergeRoom }, mergeOr, mergeOrGo},
	{"mergeXor", func(nx, ny int) int { return nx + ny + mergeRoom }, mergeXor, mergeXorGo},
	{"intersect", func(nx, ny int) int { return min(nx, ny) + mergeRoom }, intersect, mergeAndGo},
	{"difference", func(nx, _ int) int { return nx + mergeRoom }, difference, mergeAndNotGo},
	{"union", func(nx, ny int) int { return nx + ny + mergeRoom }, union, mergeOrGo},
	{"symmetricDifference", func(nx, ny int) int { return nx + ny + mergeRoom }, symmetricDifference, mergeXorGo},
}

func TestArrayKernels(t *testing.T) { eachLevel(t, testArrayKernels) }

func testArrayKernels(t *testing.T) {
	const guard = 0xabcd
	for seed := range uint64(rounds(20000)) {
		r := random(seed)
		limit := 1 << (4 + r.IntN(13))
		if r.IntN(3) == 0 {
			limit = containerSpan
		}
		x := randomArray(r, r.IntN(1+r.IntN(300)), limit)
		y := randomArray(r, r.IntN(1+r.IntN(300)), limit)
		if r.IntN(4) == 0 { // many equal values, but not at the same places
			y = append(slices.Clone(x[len(x)/2:]), y...)
			slices.Sort(y)
			y = slices.Compact(y)
		}
		if r.IntN(8) == 0 { // one much longer than the other
			x = randomArray(r, r.IntN(4), limit)
			y = randomArray(r, 1000, containerSpan)
			if r.IntN(2) == 0 {
				x, y = y, x
			}
		}
		if r.IntN(8) == 0 && len(x) > 0 {
			x[len(x)-1] = containerSpan - 1
		}
		want := make([]uint16, len(x)+len(y))
		for _, k := range mergeKernels {
			room := k.room(len(x), len(y))
			m := k.plain(want, x, y)
			got := slices.Repeat([]uint16{guard}, room+32)
			n := k.fast(got[:room], x, y)
			if n != m || !slices.Equal(got[:n], want[:m]) {
				t.Fatalf("seed %d: %s of %d and %d values gives %d, want %d", seed, k.name, len(x), len(y), n, m)
			}
			for _, v := range got[room:] {
				if v != guard {
					t.Fatalf("seed %d: %s wrote past the end", seed, k.name)
				}
			}
		}
		if n, m := mergeAndCount(x, y), mergeAndCountGo(x, y); n != m {
			t.Fatalf("seed %d: mergeAndCount of %d and %d values is %d, want %d", seed, len(x), len(y), n, m)
		}
	}
}

// The loops between arrays and bitsets must agree with the ones in Go.
func TestArrayBitsetKernels(t *testing.T) { eachLevel(t, testArrayBitsetKernels) }

func testArrayBitsetKernels(t *testing.T) {
	const guard = 0xabcd
	for seed := range uint64(rounds(4000)) {
		r := random(seed)
		w := new(words)
		// Few or many bits, spread out or in long runs, and sometimes all or none.
		for range r.IntN(1 << r.IntN(14)) {
			v := r.IntN(containerSpan)
			setRange(w, v, min(v+1+r.IntN(1+r.IntN(1<<(seed%8))), containerSpan))
		}
		switch r.IntN(20) {
		case 0:
			setRange(w, 0, containerSpan)
		case 1:
			setRange(w, containerSpan-1, containerSpan)
		}
		a := randomArray(r, r.IntN(1+r.IntN(arrayMax)), 1<<(4+r.IntN(13)))
		if r.IntN(8) == 0 {
			a = append(a[:max(0, len(a)-1)], containerSpan-1)
		}
		if n := len(a); n > 0 && r.IntN(4) == 0 { // at the end of the bitset
			up := containerSpan - 1 - a[n-1]
			for i := range a {
				a[i] += up
			}
		}
		card := popcount(w[:])

		for _, k := range []struct {
			name        string
			fast, plain func(w *words, a []uint16, n int) int
		}{
			{"addBits", addBits, addBitsGo},
			{"flipBits", flipBits, flipBitsGo},
			{"removeBits", removeBits, removeBitsGo},
			{"setBits", func(w *words, a []uint16, _ int) int { setBits(w, a); return 0 },
				func(w *words, a []uint16, _ int) int { setBitsGo(w, a); return 0 }},
		} {
			got, want := *w, *w
			if n, m := k.fast(&got, a, card), k.plain(&want, a, card); n != m || got != want {
				t.Fatalf("seed %d: %s of %d values gives %d, want %d", seed, k.name, len(a), n, m)
			}
		}
		if n, m := countBits(a, w), countBitsGo(a, w); n != m {
			t.Fatalf("seed %d: countBits is %d, want %d", seed, n, m)
		}
		if n, m := bitsRunCount(w), bitsRunCountGo(w); n != m {
			t.Fatalf("seed %d: bitsRunCount is %d, want %d", seed, n, m)
		}

		// These write lists, into just the room they need.
		check := func(name string, room int, fast, plain func(dst []uint16) int) {
			want, got := make([]uint16, room), slices.Repeat([]uint16{guard}, room+64)
			n, m := fast(got[:room:room]), plain(want)
			if n != m || !slices.Equal(got[:n], want[:m]) {
				t.Fatalf("seed %d: %s writes %d values, want %d", seed, name, n, m)
			}
			for _, v := range got[room:] {
				if v != guard {
					t.Fatalf("seed %d: %s wrote past the end", seed, name)
				}
			}
		}
		for want := range uint64(2) {
			check("filterBits", len(a),
				func(dst []uint16) int { return filterBits(dst, a, w, want) },
				func(dst []uint16) int { return filterBitsGo(dst, a, w, want) })
		}
		for _, extra := range []int{0, r.IntN(200)} {
			check("extract", card+extra,
				func(dst []uint16) int { return extract(dst, w) },
				func(dst []uint16) int { return extractGo(dst, w, 0) })
			check("bitsToRuns", 2*(bitsRunCountGo(w)+extra),
				func(dst []uint16) int { return 2 * bitsToRuns(asRuns(dst), w) },
				func(dst []uint16) int { return 2 * bitsToRunsGo(asRuns(dst), w) })
		}
	}
}

// Every place where the order can break has to be noticed, for every length.
func TestIncreasing(t *testing.T) { eachLevel(t, testIncreasing) }

func testIncreasing(t *testing.T) {
	r := random(4)
	for n := range 150 {
		a := randomArray(r, n, containerSpan)
		if r.IntN(2) == 0 {
			for i := range a { // the closest that values can be
				a[i] = uint16(containerSpan - len(a) + i)
			}
		}
		if !increasing(a) {
			t.Fatalf("%d values are said to be out of order", len(a))
		}
		for i := 1; i < len(a); i++ {
			v := a[i]
			for _, bad := range []uint16{a[i-1], a[i-1] - 1, 0} {
				a[i] = bad
				if got, want := increasing(a), increasingGo(a); got != want {
					t.Fatalf("%d values, with %d after %d at %d: got %v", len(a), bad, a[i-1], i, got)
				}
			}
			a[i] = v
		}
	}
}

func TestCheckRuns(t *testing.T) { eachLevel(t, testCheckRuns) }

func testCheckRuns(t *testing.T) {
	for seed := range uint64(rounds(20000)) {
		r := random(seed)
		w := new(words)
		for _, v := range randomArray(r, r.IntN(200), 1<<(6+r.IntN(11))) {
			w[v>>6] |= r.Uint64()
		}
		rs := make([]run, containerSpan/2)
		rs = rs[:bitsToRuns(rs, w)]
		if len(rs) > 0 && r.IntN(3) > 0 { // break one, by a little or by a lot
			b := &rs[r.IntN(len(rs))]
			switch r.IntN(5) {
			case 0:
				b.more++
			case 1:
				b.more += uint16(r.IntN(containerSpan))
			case 2:
				b.first -= uint16(r.IntN(4))
			case 3:
				b.first = uint16(r.IntN(containerSpan))
			default:
				b.first, b.more = containerSpan-1, uint16(r.IntN(2))
			}
		}
		n, ok := checkRuns(rs)
		m, want := checkRunsGo(rs)
		if ok != want || ok && n != m {
			t.Fatalf("seed %d: checkRuns of %d runs gives %d and %v, want %d and %v", seed, len(rs), n, ok, m, want)
		}
	}
}

// The kernels for a Cursor write what the bitset, the array or the runs hold, and
// nothing past the room they are given.
func TestFillKernels(t *testing.T) { eachLevel(t, testFillKernels) }

func testFillKernels(t *testing.T) {
	const guard = 0xabcdabcd
	for seed := range uint64(rounds(3000)) {
		r := random(seed)
		a := randomPart(r)
		w := new(words)
		setBitsGo(w, a)
		base := uint32(r.IntN(containerSpan)) << 16
		want := make([]uint32, len(a))
		widenGo(want, a, base)
		rs := make([]run, len(a))
		rs = rs[:arrayToRuns(rs, a)]

		// check runs f in a room of the given size. f returns how much it wrote.
		check := func(name string, size int, want []uint32, f func(dst []uint32) int) {
			got := slices.Repeat([]uint32{guard}, size+32)
			if n := f(got[:size:size]); n > size || n > len(want) || !slices.Equal(got[:n], want[:n]) {
				t.Fatalf("seed %d: %s into room for %d writes %d wrong values", seed, name, size, n)
			}
			for _, v := range got[size:] {
				if v != guard {
					t.Fatalf("seed %d: %s wrote past the end", seed, name)
				}
			}
		}
		check("widen", len(a), want, func(dst []uint32) int { widen(dst, a, base); return len(dst) })
		n := r.IntN(300)
		up := make([]uint32, n)
		for i := range up {
			up[i] = base + uint32(i)
		}
		check("countUp", n, up, func(dst []uint32) int { countUp(dst, base); return n })

		from := r.IntN(len(rs))
		before := 0
		for _, r := range rs[:from] {
			before += int(r.more) + 1
		}
		word := r.IntN(bitsWords + 1)
		below := popcountGo(w[:word])
		for _, size := range []int{r.IntN(100), r.IntN(3000), len(a), len(a) + 64} {
			check("fillRuns", size, want[before:], func(dst []uint32) int {
				k, i := fillRuns(dst, rs[from:], base)
				n := 0
				for _, r := range rs[from:][:i] {
					n += int(r.more) + 1
				}
				if k != n {
					t.Fatalf("seed %d: fillRuns returns %d values for %d runs of %d", seed, k, i, n)
				}
				return k
			})
			check("fillWords", size, want[below:], func(dst []uint32) int {
				k, to := fillWords(dst, w, word, base)
				if to < word || k != popcountGo(w[word:to]) {
					t.Fatalf("seed %d: fillWords returns %d values for words %d to %d", seed, k, word, to)
				}
				return k
			})
		}
	}
}

// Short lengths, at every place within a vector.
func TestShortFills(t *testing.T) { eachLevel(t, testShortFills) }

func testShortFills(t *testing.T) {
	const guard = 0xabcdabcd
	const base = 0xfffe0000
	r := random(6)
	for n := range 71 {
		for start := range 8 {
			a := append(make([]uint16, start), randomArray(r, 3*n+20, containerSpan)[:n]...)[start:]
			for name, f := range map[string][2]func(dst []uint32){
				"widen": {
					func(dst []uint32) { widen(dst, a, base) },
					func(dst []uint32) { widenGo(dst, a, base) },
				},
				"countUp": {
					func(dst []uint32) { countUp(dst, base-3) },
					func(dst []uint32) { countUpGo(dst, base-3) },
				},
			} {
				got := slices.Repeat([]uint32{guard}, start+n+32)
				want := slices.Clone(got)
				f[0](got[start:][:n:n])
				f[1](want[start:][:n:n])
				if !slices.Equal(got, want) {
					t.Fatalf("%s of %d values from %d gives %x, want %x", name, n, start, got, want)
				}
			}
		}
	}
}

// Values that become a container: long and short runs, with one of them out of order at
// times, up to the largest value there is.
func TestSortedKernels(t *testing.T) { eachLevel(t, testSortedKernels) }

func testSortedKernels(t *testing.T) {
	const guard = 0xabcd
	r := random(8)
	for range rounds(100000) {
		n := 1 + r.IntN(100)
		values := make([]uint32, n)
		v, gaps := r.Uint32(), 1+r.IntN(8)
		if r.IntN(4) == 0 {
			v = -uint32(1 + r.IntN(2*n)) // it may go past the largest, back to 0
		}
		for i := range values {
			values[i] = v
			v += 1 + uint32(b2i(r.IntN(gaps) == 0)*r.IntN(1<<r.IntN(20)))
		}
		if r.IntN(3) == 0 {
			values[r.IntN(n)] = values[r.IntN(n)] + uint32(r.IntN(3)) - 1
		}
		runs, sorted := sortedRunCount(values)
		if m, want := sortedRunCountGo(values); runs != m || sorted != want {
			t.Fatalf("sortedRunCount of %x is %d and %v, want %d and %v", values, runs, sorted, m, want)
		}
		got := slices.Repeat([]uint16{guard}, n+32)
		want := slices.Clone(got)
		narrow(got[:n:n], values)
		narrowGo(want[:n:n], values)
		if !slices.Equal(got, want) {
			t.Fatalf("narrow of %x gives %x, want %x", values, got, want)
		}
	}
}

func asRuns(a []uint16) []run {
	return unsafe.Slice((*run)(unsafe.Pointer(unsafe.SliceData(a))), len(a)/2)
}

func BenchmarkArrayKernels(b *testing.B) {
	r := random(2)
	const pairs = 64 // enough that no branch predictor learns them
	var x, y [pairs][]uint16
	for i := range pairs {
		x[i], y[i] = randomArray(r, 1000, containerSpan), randomArray(r, 1500, containerSpan)
	}
	dst := make([]uint16, 2500+mergeRoom)
	for _, c := range []struct {
		name string
		f    func(x, y []uint16) int
	}{
		{"and/fast", func(x, y []uint16) int { return mergeAnd(dst, x, y) }},
		{"and/Go", func(x, y []uint16) int { return mergeAndGo(dst, x, y) }},
		{"andCount/fast", mergeAndCount},
		{"andCount/Go", mergeAndCountGo},
		{"andNot/fast", func(x, y []uint16) int { return mergeAndNot(dst, x, y) }},
		{"andNot/Go", func(x, y []uint16) int { return mergeAndNotGo(dst, x, y) }},
		{"or/fast", func(x, y []uint16) int { return mergeOr(dst, x, y) }},
		{"or/Go", func(x, y []uint16) int { return mergeOrGo(dst, x, y) }},
		{"xor/fast", func(x, y []uint16) int { return mergeXor(dst, x, y) }},
		{"xor/Go", func(x, y []uint16) int { return mergeXorGo(dst, x, y) }},
		{"increasing/fast", func(x, _ []uint16) int { return b2i(increasing(x)) }},
		{"increasing/Go", func(x, _ []uint16) int { return b2i(increasingGo(x)) }},
	} {
		b.Run(c.name, func(b *testing.B) {
			i := 0
			for b.Loop() {
				c.f(x[i%pairs], y[i%pairs])
				i++
			}
		})
	}
}

func BenchmarkBitsetKernels(b *testing.B) {
	r := random(2)
	x, y, dst := new(words), new(words), new(words)
	for i := range x {
		x[i], y[i] = r.Uint64(), r.Uint64()
	}
	eight := [8]*words{x, y}
	for i := 2; i < len(eight); i++ {
		eight[i] = new(words)
		for j := range eight[i] {
			eight[i][j] = r.Uint64()
		}
	}
	for _, c := range []struct {
		name string
		f    func() int
	}{
		{"combine/fast", func() int { return combine(opAnd, dst, x, y) }},
		{"combine/Go", func() int { return combineGo(opAnd, dst, x, y) }},
		{"combineEight/fast", func() int { return combineEight(opAnd, dst, &eight) }},
		{"combineEight/Go", func() int { return combineEightGo(opAnd, dst, &eight) }},
		{"andCount/fast", func() int { return andCount(x, y) }},
		{"andCount/Go", func() int { return andCountGo(x, y) }},
		{"popcount/fast", func() int { return popcount(x[:]) }},
		{"popcount/Go", func() int { return popcountGo(x[:]) }},
	} {
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				c.f()
			}
		})
	}
}

func BenchmarkArrayBitsetKernels(b *testing.B) {
	r := random(2)
	dst := make([]uint16, containerSpan)
	rs := make([]run, containerSpan/2)
	for _, n := range []int{100, 1000, 4000} {
		const inputs = 8 // these fit in the first cache
		var as [inputs][]uint16
		var ws [inputs]words
		for i := range inputs {
			as[i] = randomArray(r, n, containerSpan)
			setBitsGo(&ws[i], randomArray(r, n, containerSpan))
		}
		var w words
		for _, c := range []struct {
			name        string
			fast, plain func(a []uint16, w *words)
		}{
			{"setBits", func(a []uint16, _ *words) { setBits(&w, a) }, func(a []uint16, _ *words) { setBitsGo(&w, a) }},
			{"addBits", func(a []uint16, _ *words) { addBits(&w, a, 0) }, func(a []uint16, _ *words) { addBitsGo(&w, a, 0) }},
			{"flipBits", func(a []uint16, _ *words) { flipBits(&w, a, 0) }, func(a []uint16, _ *words) { flipBitsGo(&w, a, 0) }},
			{"filterBits", func(a []uint16, w *words) { filterBits(dst, a, w, 1) }, func(a []uint16, w *words) { filterBitsGo(dst, a, w, 1) }},
			{"countBits", func(a []uint16, w *words) { countBits(a, w) }, func(a []uint16, w *words) { countBitsGo(a, w) }},
			{"extract", func(_ []uint16, w *words) { extract(dst, w) }, func(_ []uint16, w *words) { extractGo(dst, w, 0) }},
			{"bitsRunCount", func(_ []uint16, w *words) { bitsRunCount(w) }, func(_ []uint16, w *words) { bitsRunCountGo(w) }},
			{"bitsToRuns", func(_ []uint16, w *words) { bitsToRuns(rs, w) }, func(_ []uint16, w *words) { bitsToRunsGo(rs, w) }},
		} {
			for name, f := range map[string]func(a []uint16, w *words){"fast": c.fast, "Go": c.plain} {
				b.Run(fmt.Sprintf("%s/%d/%s", c.name, n, name), func(b *testing.B) {
					i := 0
					for b.Loop() {
						f(as[i%inputs], &ws[i%inputs])
						i++
					}
				})
			}
		}
	}
}

// The searches that can end anywhere must agree with the ones that gallop.
func TestSearch(t *testing.T) { eachLevel(t, testSearch) }

func testSearch(t *testing.T) {
	for seed := range uint64(rounds(2000)) {
		r := random(seed)
		a := randomArray(r, r.IntN(1+r.IntN(1<<r.IntN(13))), 1<<(4+r.IntN(13)))
		rs := make([]run, len(a))
		rs = rs[:arrayToRuns(rs, a)]
		some := []uint16{0, 1, containerSpan - 1, uint16(r.Uint32())}
		for i := 0; i < len(a); i += 1 + r.IntN(1+len(a)/100) {
			some = append(some, a[i])
		}
		for _, v := range some {
			for _, v := range []uint16{v - 1, v, v + 1} {
				i := seek(a, 0, v)
				if got := search(a, v); got != i {
					t.Fatalf("seed %d: search for %d of %d values gives %d, want %d", seed, v, len(a), got, i)
				}
				want := i < len(a) && a[i] == v
				if inRuns(rs, v) != want || has(a, v) != want {
					t.Fatalf("seed %d: %d is in %d values and %d runs: %v and %v, want %v",
						seed, v, len(a), len(rs), has(a, v), inRuns(rs, v), want)
				}
				if !want {
					i = -1
				}
				if len(a) < 16 { // placeKey reads 32 bytes
					continue
				}
				if got := placeKey(a, v); got != i {
					t.Fatalf("seed %d: placeKey of %d of %d values gives %d, want %d", seed, v, len(a), got, i)
				}
			}
		}
	}
}

func TestPlaceKey(t *testing.T) { eachLevel(t, testPlaceKey) }

func testPlaceKey(t *testing.T) {
	r := random(5)
	for range rounds(20000) {
		// What is after the keys can look like more of them.
		room := make([]uint16, 64)
		for i := range room {
			room[i] = uint16(r.IntN(64))
		}
		keys := room[:copy(room, randomArray(r, 3+r.IntN(40), 64))]
		if len(keys) < 3 {
			continue
		}
		for v := range uint16(65) {
			if got, want := placeKey(keys, v), slices.Index(keys, v); got != want {
				t.Fatalf("placeKey of %d in %v is %d, want %d", v, keys, got, want)
			}
		}
	}
}

// These go through a Cursor, because the kernels do not always fill the buffer.
func BenchmarkFill(b *testing.B) {
	r := random(2)
	var buf [1024]uint32
	bench := func(name string, w *words, k kind) {
		var values []uint32
		for v := nextSet(w, 0); v < containerSpan; v = nextSet(w, v+1) {
			values = append(values, uint32(v)|1<<16)
		}
		x := Of(values...)
		if x.entries()[0].kind != k {
			b.Fatalf("%s has another layout", name)
		}
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				for c := x.Cursor(); c.Fill(buf[:]) > 0; {
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*len(values)), "ns/value")
		})
	}
	for _, n := range []int{20, 100, 4000} {
		w := new(words)
		setBitsGo(w, randomArray(r, n, containerSpan))
		bench(fmt.Sprintf("array/%d", n), w, arrayKind)
	}
	for _, n := range []int{6000, 12000, 30000, 100000, 200000} { // drawn, so with repeats
		w := new(words)
		setBitsGo(w, randomArray(r, n, containerSpan))
		bench(fmt.Sprintf("bits/%d", n), w, bitsKind)
	}
	for _, n := range []int{16, 40, 300, 5000} {
		w := new(words)
		for at := r.IntN(n); at < containerSpan; at += 2 + r.IntN(2*n) {
			end := min(at+4+r.IntN(2*n), containerSpan)
			setRange(w, at, end)
			at = end
		}
		bench(fmt.Sprintf("runs/%d", n), w, runsKind)
	}
}
