// SPDX-License-Identifier: Apache-2.0

package goaring

import "math/bits"

// This file holds the loops over container data. They know nothing of
// containers or memory: results go to slices with room for the worst case.
//
// Functions whose names end in Go have a faster version in assembly on some
// machines. kernels_amd64.go, kernels_arm64.go and kernels_other.go choose
// between them.

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Bitsets.

type op uint8

const (
	opAnd op = iota
	opOr
	opXor
	opAndNot
)

// combineGo writes x op y to dst and returns the number of bits set. Counting in
// the same pass saves reading the result again. dst may be x or y.
func combineGo(o op, dst, x, y *words) int {
	n := 0
	switch o {
	case opAnd:
		for i := range dst {
			w := x[i] & y[i]
			dst[i] = w
			n += bits.OnesCount64(w)
		}
	case opOr:
		for i := range dst {
			w := x[i] | y[i]
			dst[i] = w
			n += bits.OnesCount64(w)
		}
	case opXor:
		for i := range dst {
			w := x[i] ^ y[i]
			dst[i] = w
			n += bits.OnesCount64(w)
		}
	default:
		for i := range dst {
			w := x[i] &^ y[i]
			dst[i] = w
			n += bits.OnesCount64(w)
		}
	}
	return n
}

// combineEightGo writes the bits that are in all of the bitsets to dst, or those that are
// in any of them, for opAnd and opOr. It returns the number of bits set. dst may be one
// of the bitsets.
func combineEightGo(o op, dst *words, xs *[8]*words) int {
	a, b, c, d, e, f, g, h := xs[0], xs[1], xs[2], xs[3], xs[4], xs[5], xs[6], xs[7]
	n := 0
	if o == opAnd {
		for i := range dst {
			w := a[i] & b[i] & c[i] & d[i] & e[i] & f[i] & g[i] & h[i]
			dst[i] = w
			n += bits.OnesCount64(w)
		}
		return n
	}
	for i := range dst {
		w := a[i] | b[i] | c[i] | d[i] | e[i] | f[i] | g[i] | h[i]
		dst[i] = w
		n += bits.OnesCount64(w)
	}
	return n
}

func andCountGo(x, y *words) int {
	n := 0
	for i := range x {
		n += bits.OnesCount64(x[i] & y[i])
	}
	return n
}

func popcountGo(w []uint64) int {
	n := 0
	for _, x := range w {
		n += bits.OnesCount64(x)
	}
	return n
}

// onesBelow counts the bits of w below bit i, for i < 64.
func onesBelow(w uint64, i uint16) int { return bits.OnesCount64(w & (1<<i - 1)) }

func firstBit(w *words) int { return nextSet(w, 0) }

func lastBit(w *words) int {
	for i := len(w) - 1; i >= 0; i-- {
		if w[i] != 0 {
			return i<<6 + bits.Len64(w[i]) - 1
		}
	}
	return -1
}

// nextSet returns the first set bit at or after i, or containerSpan.
func nextSet(w *words, i int) int { return nextBit(w, i, 0) }

// nextClear returns the first clear bit at or after i, or containerSpan.
func nextClear(w *words, i int) int { return nextBit(w, i, ^uint64(0)) }

// nextBit finds the first set bit at or after i once every word is xored with
// flip.
func nextBit(w *words, i int, flip uint64) int {
	if i >= containerSpan {
		return containerSpan
	}
	k := i >> 6
	x := (w[k] ^ flip) &^ (1<<(i&63) - 1)
	for x == 0 {
		k++
		if k == len(w) {
			return containerSpan
		}
		x = w[k] ^ flip
	}
	return k<<6 + bits.TrailingZeros64(x)
}

// selectBit returns the position of set bit number i, counting from 0.
func selectBit(w *words, i int) int { return selectInWords(w[:], i) }

func selectInWords(w []uint64, i int) int {
	for k, x := range w {
		if n := bits.OnesCount64(x); i >= n {
			i -= n
			continue
		}
		for ; i > 0; i-- {
			x &= x - 1
		}
		return k<<6 + bits.TrailingZeros64(x)
	}
	panic("goaring: rank out of range")
}

// bitsRunCountGo counts the runs of set bits: the set bits whose lower neighbour
// is clear.
func bitsRunCountGo(w *words) int {
	n, carry := 0, uint64(0)
	for _, x := range w {
		n += bits.OnesCount64(x &^ (x<<1 | carry))
		carry = x >> 63
	}
	return n
}

// ends returns the first and last words that [start, end) touches, and the masks
// of its bits in them. The range must not be empty.
func ends(start, end int) (i, j int, first, last uint64) {
	return start >> 6, (end - 1) >> 6, ^uint64(0) << (start & 63), ^uint64(0) >> (-end & 63)
}

func setRange(w *words, start, end int) {
	i, j, first, last := ends(start, end)
	if i == j {
		w[i] |= first & last
		return
	}
	w[i] |= first
	for k := i + 1; k < j; k++ {
		w[k] = ^uint64(0)
	}
	w[j] |= last
}

func clearRange(w *words, start, end int) {
	i, j, first, last := ends(start, end)
	if i == j {
		w[i] &^= first & last
		return
	}
	w[i] &^= first
	clear(w[i+1 : j])
	w[j] &^= last
}

func flipRange(w *words, start, end int) {
	i, j, first, last := ends(start, end)
	if i == j {
		w[i] ^= first & last
		return
	}
	w[i] ^= first
	for k := i + 1; k < j; k++ {
		w[k] = ^w[k]
	}
	w[j] ^= last
}

func countRange(w *words, start, end int) int {
	i, j, first, last := ends(start, end)
	if i == j {
		return bits.OnesCount64(w[i] & first & last)
	}
	return bits.OnesCount64(w[i]&first) + popcount(w[i+1:j]) + bits.OnesCount64(w[j]&last)
}

// bitsToRunsGo writes the runs of set bits. dst needs room for all of them.
func bitsToRunsGo(dst []run, w *words) int {
	started, ended := 0, 0
	below := uint64(0) // the top bit of the word before
	for i, x := range w {
		above := uint64(0)
		if i+1 < len(w) {
			above = w[i+1] << 63
		}
		for s := x &^ (x<<1 | below); s != 0; s &= s - 1 {
			dst[started].first = uint16(i<<6 + bits.TrailingZeros64(s))
			started++
		}
		for e := x &^ (x>>1 | above); e != 0; e &= e - 1 {
			r := &dst[ended]
			r.more = uint16(i<<6+bits.TrailingZeros64(e)) - r.first
			ended++
		}
		below = x >> 63
	}
	return ended
}

// extractGo writes the positions of the set bits in and after word i to dst and
// returns how many.
func extractGo(dst []uint16, w *words, i int) int {
	k := 0
	for ; i < len(w); i++ {
		for x := w[i]; x != 0; {
			dst[k] = uint16(i<<6 + bits.TrailingZeros64(x))
			k++
			x &= x - 1
		}
	}
	return k
}

// Arrays: sorted slices of distinct values.

// seek returns the first index at or after i whose value is at least v, or
// len(a). It gallops, so it is fast when the answer is near i.
func seek(a []uint16, i int, v uint16) int {
	if i >= len(a) || a[i] >= v {
		return i
	}
	// a[lo] < v throughout.
	lo, step := i, 1
	for lo+step < len(a) && a[lo+step] < v {
		lo += step
		step <<= 1
	}
	hi := min(lo+step, len(a))
	lo++
	for lo < hi {
		m := int(uint(lo+hi) >> 1)
		if a[m] < v {
			lo = m + 1
		} else {
			hi = m
		}
	}
	return lo
}

// search is seek for when the answer can be anywhere, as for a random v. Its
// steps are halves that cannot be guessed, so it has no branch on the values. The
// sign of a difference is the fastest way to get a mask from a comparison.
func search(a []uint16, v uint16) int {
	lo := 0
	for n := len(a); n > 0; { // the answer is from lo to lo+n
		half := (n + 1) >> 1
		lo += half & ((int(a[lo+half-1]) - int(v)) >> (bits.UintSize - 1))
		n -= half
	}
	return lo
}

// hasGo reports whether v is in a, which is sorted. It ends with 16 values at once,
// four to a word, rather than with the last steps of a search.
func hasGo(a []uint16, v uint16) bool {
	vs := uint64(v) * eachLane
	if len(a) < 4 {
		found := false
		for _, u := range a {
			found = found || u == v
		}
		return found
	}
	if len(a) < 16 { // the last word overlaps the one before it
		found := zeroLane(fourValues((*[4]uint16)(a[len(a)-4:])) ^ vs)
		for ; len(a) > 4; a = a[4:] {
			found |= zeroLane(fourValues((*[4]uint16)(a)) ^ vs)
		}
		return found != 0
	}
	lo := 0
	for n := len(a); n > 15; { // as in search
		half := (n + 1) >> 1
		lo += half & ((int(a[lo+half-1]) - int(v)) >> (bits.UintSize - 1))
		n -= half
	}
	w := (*[16]uint16)(a[min(lo, len(a)-16):])
	return zeroLane(fourValues((*[4]uint16)(w[0:]))^vs)|
		zeroLane(fourValues((*[4]uint16)(w[4:]))^vs)|
		zeroLane(fourValues((*[4]uint16)(w[8:]))^vs)|
		zeroLane(fourValues((*[4]uint16)(w[12:]))^vs) != 0
}

// eachLane times a uint16 has it in each quarter of the word.
const eachLane = 1<<48 | 1<<32 | 1<<16 | 1

func fourValues(a *[4]uint16) uint64 {
	return uint64(a[0]) | uint64(a[1])<<16 | uint64(a[2])<<32 | uint64(a[3])<<48
}

// zeroLane returns a word that is 0 if no quarter of w is.
func zeroLane(w uint64) uint64 { return (w - eachLane) &^ w & (eachLane << 15) }

// placeGo returns the index of v in a, which is sorted, or -1. Finding out that v is
// missing is the faster part, and the one that is common.
func placeGo(a []uint16, v uint16) int {
	if !has(a, v) {
		return -1
	}
	return search(a, v)
}

// runEnd returns the end index of the run of consecutive values at a[i].
func runEnd(a []uint16, i int) int {
	j := i + 1
	for j < len(a) && a[j] == a[j-1]+1 {
		j++
	}
	return j
}

func arrayRunCount(a []uint16) int {
	n := b2i(len(a) > 0)
	for i := 1; i < len(a); i++ {
		n += b2i(a[i] != a[i-1]+1)
	}
	return n
}

// When one array is more than skewed times as long as the other, searching it for
// each value of the other beats merging the two. How long that takes depends on the
// merges, so skewed is next to them.

// mergeRoom is how much longer than the longest possible result dst must be for
// the merges, which may write whole vectors to store one value.
const mergeRoom = 32

// intersect writes the values in both x and y. dst needs room for the shorter,
// and mergeRoom more.
func intersect(dst, x, y []uint16) int {
	if len(x) > len(y) {
		x, y = y, x
	}
	if len(x)*skewed < len(y) {
		k, j := 0, 0
		for _, v := range x {
			if j = seek(y, j, v); j == len(y) {
				break
			}
			if y[j] == v {
				dst[k] = v
				k++
			}
		}
		return k
	}
	return mergeAnd(dst, x, y)
}

func intersectCount(x, y []uint16) int {
	if len(x) > len(y) {
		x, y = y, x
	}
	if len(x)*skewed < len(y) {
		k, j := 0, 0
		for _, v := range x {
			if j = seek(y, j, v); j == len(y) {
				break
			}
			k += b2i(y[j] == v)
		}
		return k
	}
	return mergeAndCount(x, y)
}

func intersects(x, y []uint16) bool {
	for i, j := 0, 0; i < len(x) && j < len(y); {
		switch {
		case x[i] == y[j]:
			return true
		case x[i] < y[j]:
			i = seek(x, i, y[j])
		default:
			j = seek(y, j, x[i])
		}
	}
	return false
}

// difference writes the values of x that are not in y. dst needs room for x, and
// mergeRoom more.
func difference(dst, x, y []uint16) int {
	if len(x)*skewed < len(y) {
		k, j := 0, 0
		for _, v := range x {
			j = seek(y, j, v)
			if j == len(y) || y[j] != v {
				dst[k] = v
				k++
			}
		}
		return k
	}
	if len(y)*skewed < len(x) {
		k, i := 0, 0
		for _, v := range y {
			e := seek(x, i, v)
			k += copy(dst[k:], x[i:e])
			i = e
			if i == len(x) {
				return k
			}
			i += b2i(x[i] == v)
		}
		return k + copy(dst[k:], x[i:])
	}
	return mergeAndNot(dst, x, y)
}

// union writes the values in x or y, and symmetricDifference those in exactly one
// of them. dst needs room for both, and mergeRoom more.

func union(dst, x, y []uint16) int {
	if len(x) > len(y) {
		x, y = y, x
	}
	if len(x)*skewed < len(y) {
		return addFew(dst, y, x, true)
	}
	return mergeOr(dst, x, y)
}

func symmetricDifference(dst, x, y []uint16) int {
	if len(x) > len(y) {
		x, y = y, x
	}
	if len(x)*skewed < len(y) {
		return addFew(dst, y, x, false)
	}
	return mergeXor(dst, x, y)
}

// addFew writes the values of x with the few in y put in their places. Those in
// both are written once if keep is set, and otherwise left out.
func addFew(dst, x, y []uint16, keep bool) int {
	k, i := 0, 0
	for _, v := range y {
		e := seek(x, i, v)
		k += copy(dst[k:], x[i:e])
		i = e
		both := i < len(x) && x[i] == v
		i += b2i(both)
		dst[k] = v
		k += b2i(keep || !both)
	}
	return k + copy(dst[k:], x[i:])
}

// The merges have no unpredictable branches: the order of random values cannot be
// guessed, and a wrong guess costs more than the comparisons.

func mergeAndGo(dst, x, y []uint16) int {
	k := 0
	for i, j := 0, 0; i < len(x) && j < len(y); {
		a, b := x[i], y[j]
		dst[k] = a
		k += b2i(a == b)
		i += b2i(a <= b)
		j += b2i(b <= a)
	}
	return k
}

func mergeAndCountGo(x, y []uint16) int {
	k := 0
	for i, j := 0, 0; i < len(x) && j < len(y); {
		a, b := x[i], y[j]
		k += b2i(a == b)
		i += b2i(a <= b)
		j += b2i(b <= a)
	}
	return k
}

func mergeAndNotGo(dst, x, y []uint16) int {
	k, i, j := 0, 0, 0
	for i < len(x) && j < len(y) {
		a, b := x[i], y[j]
		dst[k] = a
		k += b2i(a < b)
		i += b2i(a <= b)
		j += b2i(b <= a)
	}
	return k + copy(dst[k:], x[i:])
}

// mergeOrGo writes the values in x or y. dst needs room for both, and mergeRoom
// more.
func mergeOrGo(dst, x, y []uint16) int {
	k, i, j := 0, 0, 0
	for i < len(x) && j < len(y) {
		a, b := x[i], y[j]
		dst[k] = min(a, b)
		k++
		i += b2i(a <= b)
		j += b2i(b <= a)
	}
	k += copy(dst[k:], x[i:])
	return k + copy(dst[k:], y[j:])
}

// mergeXorGo writes the values in exactly one of x and y. dst needs room for
// both, and mergeRoom more.
func mergeXorGo(dst, x, y []uint16) int {
	k, i, j := 0, 0, 0
	for i < len(x) && j < len(y) {
		a, b := x[i], y[j]
		dst[k] = min(a, b)
		k += b2i(a != b)
		i += b2i(a <= b)
		j += b2i(b <= a)
	}
	k += copy(dst[k:], x[i:])
	return k + copy(dst[k:], y[j:])
}

// Arrays with bitsets.

// setBitsGo, flipAll and clearAll work on four places in a at once. Values next
// to each other are often in the same word, and each change to a word waits for
// the one before.

func setBitsGo(w *words, a []uint16) {
	if len(a) < 32 { // too few to be worth dividing
		for _, v := range a {
			w[v>>6] |= 1 << (v & 63)
		}
		return
	}
	a0, a1, a2, a3, rest := quarters(a)
	for i, v := range a0 {
		w[v>>6] |= 1 << (v & 63)
		v = a1[i]
		w[v>>6] |= 1 << (v & 63)
		v = a2[i]
		w[v>>6] |= 1 << (v & 63)
		v = a3[i]
		w[v>>6] |= 1 << (v & 63)
	}
	for _, v := range rest {
		w[v>>6] |= 1 << (v & 63)
	}
}

func flipAll(w *words, a []uint16) {
	a0, a1, a2, a3, rest := quarters(a)
	for i, v := range a0 {
		w[v>>6] ^= 1 << (v & 63)
		v = a1[i]
		w[v>>6] ^= 1 << (v & 63)
		v = a2[i]
		w[v>>6] ^= 1 << (v & 63)
		v = a3[i]
		w[v>>6] ^= 1 << (v & 63)
	}
	for _, v := range rest {
		w[v>>6] ^= 1 << (v & 63)
	}
}

func clearAll(w *words, a []uint16) {
	a0, a1, a2, a3, rest := quarters(a)
	for i, v := range a0 {
		w[v>>6] &^= 1 << (v & 63)
		v = a1[i]
		w[v>>6] &^= 1 << (v & 63)
		v = a2[i]
		w[v>>6] &^= 1 << (v & 63)
		v = a3[i]
		w[v>>6] &^= 1 << (v & 63)
	}
	for _, v := range rest {
		w[v>>6] &^= 1 << (v & 63)
	}
}

// quarters splits a into four parts of equal length and up to three values more.
func quarters(a []uint16) (a0, a1, a2, a3, rest []uint16) {
	n := len(a) / 4
	return a[:n], a[n:][:n], a[2*n:][:n], a[3*n:][:n], a[4*n:]
}

// addBitsGo, flipBitsGo and removeBitsGo take a bitset with n bits set and return
// how many it then has. From recount values on, it is faster to count them all again.

func addBitsGo(w *words, a []uint16, n int) int {
	if len(a) >= recount {
		setBitsGo(w, a)
		return popcount(w[:])
	}
	for _, v := range a {
		x := w[v>>6]
		w[v>>6] = x | 1<<(v&63)
		n += int(^x >> (v & 63) & 1)
	}
	return n
}

func flipBitsGo(w *words, a []uint16, n int) int {
	if len(a) >= recount {
		flipAll(w, a)
		return popcount(w[:])
	}
	for _, v := range a {
		x := w[v>>6]
		w[v>>6] = x ^ 1<<(v&63)
		n += 1 - 2*int(x>>(v&63)&1)
	}
	return n
}

func removeBitsGo(w *words, a []uint16, n int) int {
	if len(a) >= recount {
		clearAll(w, a)
		return popcount(w[:])
	}
	for _, v := range a {
		x := w[v>>6]
		w[v>>6] = x &^ (1 << (v & 63))
		n -= int(x >> (v & 63) & 1)
	}
	return n
}

// filterBitsGo writes the values of a whose bit in w equals want, which is 0 or 1.
// dst needs room for a.
func filterBitsGo(dst, a []uint16, w *words, want uint64) int {
	k := 0
	for _, v := range a {
		dst[k] = v
		k += int(^(w[v>>6]>>(v&63) ^ want) & 1)
	}
	return k
}

func countBitsGo(a []uint16, w *words) int {
	n := uint64(0)
	for _, v := range a {
		n += w[v>>6] >> (v & 63) & 1
	}
	return int(n)
}

// Runs: sorted, with a gap between each and the next.

// seekRun returns the first index at or after i whose run ends after v, or
// len(rs).
func seekRun(rs []run, i, v int) int {
	if i >= len(rs) || rs[i].end() > v {
		return i
	}
	lo, step := i, 1
	for lo+step < len(rs) && rs[lo+step].end() <= v {
		lo += step
		step <<= 1
	}
	hi := min(lo+step, len(rs))
	lo++
	for lo < hi {
		m := int(uint(lo+hi) >> 1)
		if rs[m].end() <= v {
			lo = m + 1
		} else {
			hi = m
		}
	}
	return lo
}

// inRuns reports whether v is in one of the runs. Like search, it has no branch
// on the values.
func inRuns(rs []run, v uint16) bool {
	k := 0 // the runs that start at or before v
	for n := len(rs); n > 0; {
		half := (n + 1) >> 1
		k += half & ((int(rs[k+half-1].first) - int(v) - 1) >> (bits.UintSize - 1))
		n -= half
	}
	return k > 0 && v-rs[k-1].first <= rs[k-1].more
}

func setRuns(w *words, rs []run) {
	for _, r := range rs {
		if r.more >= 64 {
			setRange(w, r.start(), r.end())
			continue
		}
		// Whether a short run goes on into the next word is hard to guess, so that
		// word is always written. After the last one there is nothing to add.
		ones := ^uint64(0) >> (63 - r.more)
		i, at := r.first>>6, r.first&63
		w[i] |= ones << at
		w[min(i+1, bitsWords-1)] |= ones >> 1 >> (63 - at)
	}
}

// arrayToRuns writes the runs in a. dst needs room for len(a) runs. It has no
// branch on the values, because where the runs of an array end is hard to guess.
func arrayToRuns(dst []run, a []uint16) int {
	if len(a) == 0 {
		return 0
	}
	dst = dst[:len(a)]
	k, first, last := 0, a[0], a[0]
	for _, v := range a[1:] {
		dst[k] = run{first, last - first}
		if v != last+1 {
			first = v
			k++
		}
		last = v
	}
	dst[k] = run{first, last - first}
	return k + 1
}

// runsToArray writes the values in the runs. dst needs room for one more.
func runsToArray(dst []uint16, rs []run) {
	k := 0
	for _, r := range rs {
		// Lists that take less space as an array are mostly runs of one or two.
		dst[k], dst[k+1] = r.first, r.first+1
		for i := 2; i <= int(r.more); i++ {
			dst[k+i] = r.first + uint16(i)
		}
		k += int(r.more) + 1
	}
}

// farLonger reports whether a list of n is so much longer than one of m that it
// is better to search it for what the other has than to step through both.
func farLonger(n, m int) bool { return n > 16*m }

// manyInMany reports whether looking values up in a bitset of the runs is worth
// making it. Stepping through both guesses wrong for most of the runs.
func manyInMany(values, runs int) bool { return values >= 2048 && runs >= 64 }

// arrayInRuns writes the values of a that are inside the runs. dst needs room
// for a.
func arrayInRuns(dst, a []uint16, rs []run) int {
	if manyInMany(len(a), len(rs)) {
		var w words
		setRuns(&w, rs)
		return filterBits(dst, a, &w, 1)
	}
	if !farLonger(len(a), len(rs)) && !farLonger(len(rs), len(a)) {
		k, _ := filterRuns(dst, a, rs, 1)
		return k
	}
	k := 0
	for i, j := 0, 0; i < len(a) && j < len(rs); {
		v, r := a[i], rs[j]
		switch {
		case v < r.first:
			i = seek(a, i+1, r.first)
		case int(v) >= r.end():
			j = seekRun(rs, j+1, int(v))
		default:
			e := seekEnd(a, i+1, r.end())
			k += copy(dst[k:], a[i:e])
			i = e
			j++
		}
	}
	return k
}

// arrayOutsideRuns writes the values of a that are outside the runs. dst needs
// room for a.
func arrayOutsideRuns(dst, a []uint16, rs []run) int {
	if manyInMany(len(a), len(rs)) {
		var w words
		setRuns(&w, rs)
		return filterBits(dst, a, &w, 0)
	}
	if !farLonger(len(a), len(rs)) && !farLonger(len(rs), len(a)) {
		k, i := filterRuns(dst, a, rs, 0)
		return k + copy(dst[k:], a[i:])
	}
	k, i, j := 0, 0, 0
	for i < len(a) && j < len(rs) {
		v, r := a[i], rs[j]
		switch {
		case v < r.first:
			e := seek(a, i+1, r.first)
			k += copy(dst[k:], a[i:e])
			i = e
		case int(v) >= r.end():
			j = seekRun(rs, j+1, int(v))
		default:
			i = seekEnd(a, i+1, r.end())
			j++
		}
	}
	return k + copy(dst[k:], a[i:])
}

// filterRuns writes the values of a that are inside the runs if want is 1, or
// outside them if it is 0, up to the last run. It returns how many it wrote and
// how many values of a it read.
func filterRuns(dst, a []uint16, rs []run, want int) (k, i int) {
	if len(rs) == 0 {
		return 0, 0
	}
	dst = dst[:len(a)]
	j, start, end := 0, rs[0].start(), rs[0].end()
	for i, x := range a {
		v := int(x)
		for v >= end {
			if j++; j >= len(rs) {
				return k, i
			}
			start, end = rs[j].start(), rs[j].end()
		}
		dst[k] = x
		k += b2i(v >= start) ^ want ^ 1
	}
	return k, len(a)
}

func arrayInRunsCount(a []uint16, rs []run) int {
	if manyInMany(len(a), len(rs)) {
		var w words
		setRuns(&w, rs)
		return countBits(a, &w)
	}
	if len(rs) == 0 {
		return 0
	}
	n := 0
	if farLonger(len(a), len(rs)) || farLonger(len(rs), len(a)) {
		for i, j := 0, 0; i < len(a) && j < len(rs); {
			v, r := a[i], rs[j]
			switch {
			case v < r.first:
				i = seek(a, i+1, r.first)
			case int(v) >= r.end():
				j = seekRun(rs, j+1, int(v))
			default:
				e := seekEnd(a, i+1, r.end())
				n += e - i
				i = e
				j++
			}
		}
		return n
	}
	j, start, end := 0, rs[0].start(), rs[0].end()
	for _, x := range a {
		v := int(x)
		for v >= end {
			if j++; j >= len(rs) {
				return n
			}
			start, end = rs[j].start(), rs[j].end()
		}
		n += b2i(v >= start)
	}
	return n
}

// seekEnd is seek for a bound that may be containerSpan.
func seekEnd(a []uint16, i, end int) int {
	if end == containerSpan {
		return len(a)
	}
	return seek(a, i, uint16(end))
}

// The loops that step through two run lists hold what is left of the current run
// of each, from xs to xe and from ys to ye, and every step finishes at least one
// of the two. Their branches are guessed well, unlike those of a merge of arrays,
// because lists that are worth storing as runs have long runs and gaps. They make
// no calls, so that everything they hold stays in registers.

// intersectRuns writes the runs of values in both x and y, and returns the
// number of runs and of values. dst needs room for len(x)+len(y) runs.
func intersectRuns(dst, x, y []run) (n, card int) {
	if len(x) > len(y) {
		x, y = y, x
	}
	if len(x) == 0 {
		return 0, 0
	}
	if farLonger(len(y), len(x)) {
		j := 0
		for _, r := range x {
			for j = seekRun(y, j, r.start()); j < len(y) && y[j].start() < r.end(); j++ {
				s, e := max(r.start(), y[j].start()), min(r.end(), y[j].end())
				dst[n] = newRun(s, e)
				n++
				card += e - s
				if y[j].end() > r.end() {
					break // the next run of x may meet it too
				}
			}
		}
		return n, card
	}
	i, xs, xe := 0, x[0].start(), x[0].end()
	j, ys, ye := 0, y[0].start(), y[0].end()
	for {
		if xe > ys {
			if xs < ye {
				s, e := max(xs, ys), min(xe, ye)
				dst[n] = newRun(s, e)
				n++
				card += e - s
			}
			if xe > ye {
				if j++; j >= len(y) {
					return n, card
				}
				ys, ye = y[j].start(), y[j].end()
				continue
			}
		}
		if i++; i >= len(x) {
			return n, card
		}
		xs, xe = x[i].start(), x[i].end()
	}
}

func intersectRunsCount(x, y []run) int {
	if len(x) > len(y) {
		x, y = y, x
	}
	if len(x) == 0 {
		return 0
	}
	n := 0
	if farLonger(len(y), len(x)) {
		j := 0
		for _, r := range x {
			for j = seekRun(y, j, r.start()); j < len(y) && y[j].start() < r.end(); j++ {
				n += min(r.end(), y[j].end()) - max(r.start(), y[j].start())
				if y[j].end() > r.end() {
					break
				}
			}
		}
		return n
	}
	i, xs, xe := 0, x[0].start(), x[0].end()
	j, ys, ye := 0, y[0].start(), y[0].end()
	for {
		if xe > ys {
			if xs < ye {
				n += min(xe, ye) - max(xs, ys)
			}
			if xe > ye {
				if j++; j >= len(y) {
					return n
				}
				ys, ye = y[j].start(), y[j].end()
				continue
			}
		}
		if i++; i >= len(x) {
			return n
		}
		xs, xe = x[i].start(), x[i].end()
	}
}

func runsIntersect(x, y []run) bool {
	for i, j := 0, 0; i < len(x) && j < len(y); {
		xe, ye := x[i].end(), y[j].end()
		if max(x[i].start(), y[j].start()) < min(xe, ye) {
			return true
		}
		i += b2i(xe <= ye)
		j += b2i(ye <= xe)
	}
	return false
}

// runWriter builds a run list from spans in increasing order, joining spans that
// overlap or touch.
type runWriter struct {
	dst        []run
	n, card    int
	start, end int // the span not yet written; empty at first
}

func (w *runWriter) add(start, end int) {
	if start <= w.end && w.end > 0 {
		w.end = max(w.end, end)
		return
	}
	w.flush()
	w.start, w.end = start, end
}

func (w *runWriter) flush() {
	if w.end > w.start {
		w.dst[w.n] = newRun(w.start, w.end)
		w.n++
		w.card += w.end - w.start
	}
}

// copyRuns returns the number of runs in rs and of values in them.
func copyRuns(dst, rs []run) (n, card int) {
	for _, r := range rs {
		card += int(r.more) + 1
	}
	return copy(dst, rs), card
}

// restOfRuns writes start to end and then rs after the first n runs of dst, and
// adds them to n and card.
func restOfRuns(dst []run, n, card, start, end int, rs []run) (int, int) {
	dst[n] = newRun(start, end)
	m, c := copyRuns(dst[n+1:], rs)
	return n + 1 + m, card + end - start + c
}

// unionRuns is intersectRuns for the values in x or y.
func unionRuns(dst, x, y []run) (n, card int) {
	if len(x) == 0 || len(y) == 0 {
		if len(x) == 0 {
			x = y
		}
		return copyRuns(dst, x)
	}
	i, xs, xe := 0, x[0].start(), x[0].end()
	j, ys, ye := 0, y[0].start(), y[0].end()
	for {
		switch {
		case xe < ys:
			dst[n] = newRun(xs, xe)
			n++
			card += xe - xs
		case ye < xs:
			dst[n] = newRun(ys, ye)
			n++
			card += ye - ys
			goto nextY
		case xe <= ye: // they overlap or touch, so make y's run cover both
			ys = min(xs, ys)
		default:
			xs = min(xs, ys)
			goto nextY
		}
		if i++; i >= len(x) {
			return restOfRuns(dst, n, card, ys, ye, y[j+1:])
		}
		xs, xe = x[i].start(), x[i].end()
		continue
	nextY:
		if j++; j >= len(y) {
			return restOfRuns(dst, n, card, xs, xe, x[i+1:])
		}
		ys, ye = y[j].start(), y[j].end()
	}
}

// xorRuns is intersectRuns for the values in exactly one of x and y.
func xorRuns(dst, x, y []run) (n, card int) {
	if len(x) == 0 || len(y) == 0 {
		return unionRuns(dst, x, y)
	}
	i, xs, xe := 0, x[0].start(), x[0].end()
	j, ys, ye := 0, y[0].start(), y[0].end()
	for {
		switch {
		case xe < ys:
			dst[n] = newRun(xs, xe)
			n++
			card += xe - xs
		case ye < xs:
			dst[n] = newRun(ys, ye)
			n++
			card += ye - ys
			goto nextY
		case xe == ys: // they touch, so join them
			ys = xs
		case ye == xs:
			xs = ys
			goto nextY
		default: // they overlap: write what comes before, and keep what comes after
			if xs != ys {
				s, e := min(xs, ys), max(xs, ys)
				dst[n] = newRun(s, e)
				n++
				card += e - s
			}
			if xe > ye {
				xs = ye
				goto nextY
			}
			if xe < ye {
				ys = xe
				break
			}
			i++
			j++
			if i >= len(x) || j >= len(y) {
				m, c := unionRuns(dst[n:], x[i:], y[j:])
				return n + m, card + c
			}
			xs, xe = x[i].start(), x[i].end()
			ys, ye = y[j].start(), y[j].end()
			continue
		}
		if i++; i >= len(x) {
			return restOfRuns(dst, n, card, ys, ye, y[j+1:])
		}
		xs, xe = x[i].start(), x[i].end()
		continue
	nextY:
		if j++; j >= len(y) {
			return restOfRuns(dst, n, card, xs, xe, x[i+1:])
		}
		ys, ye = y[j].start(), y[j].end()
	}
}

// subtractRuns is intersectRuns for the values in x and not y.
func subtractRuns(dst, x, y []run) (n, card int) {
	if len(x) == 0 || len(y) == 0 {
		return copyRuns(dst, x)
	}
	i, xs, xe := 0, x[0].start(), x[0].end()
	j, ys, ye := 0, y[0].start(), y[0].end()
	for {
		if xs < ye {
			if xs < ys {
				e := min(xe, ys)
				dst[n] = newRun(xs, e)
				n++
				card += e - xs
			}
			if xe <= ye {
				if i++; i >= len(x) {
					return n, card
				}
				xs, xe = x[i].start(), x[i].end()
				continue
			}
			xs = ye
		}
		if j++; j >= len(y) {
			return restOfRuns(dst, n, card, xs, xe, x[i+1:])
		}
		ys, ye = y[j].start(), y[j].end()
	}
}

// Values of 32 bits, for a Cursor. There are two more of these, which only some
// machines have. Both may stop before the end of dst, or do nothing at all:
//
//   - fillRuns writes the values of whole runs, with base added, and returns how many
//     values and runs that was.
//   - fillWords writes the values of the bits in w from word from on, with base added,
//     and returns how many that was and the word it stopped at.
//
// They may write past the values they return, but not past dst.

// widenGo writes the values of a with base, whose lower half is zero, added to each.
// dst has the same length.
func widenGo(dst []uint32, a []uint16, base uint32) {
	dst = dst[:len(a)]
	for i, v := range a {
		dst[i] = base | uint32(v)
	}
}

// countUpGo writes v, v+1 and so on.
func countUpGo(dst []uint32, v uint32) {
	for ; len(dst) >= 4; dst = dst[4:] {
		dst[0], dst[1], dst[2], dst[3] = v, v+1, v+2, v+3
		v += 4
	}
	for i := range dst {
		dst[i] = v + uint32(i)
	}
}

// Values of 32 bits that share a key, on their way into a container.

// sortedRunCountGo returns the number of runs of consecutive values, and whether
// the values are strictly increasing. There is at least one.
func sortedRunCountGo[T uint16 | uint32](values []T) (n int, sorted bool) {
	n, bad := 1, 0
	prev := values[0]
	for _, v := range values[1:] {
		n += b2i(v != prev+1)
		bad |= b2i(v <= prev)
		prev = v
	}
	return n, bad == 0
}

// narrowGo writes the lower halves of the values. dst has the same length.
func narrowGo(dst []uint16, values []uint32) {
	dst = dst[:len(values)]
	for i, v := range values {
		dst[i] = uint16(v)
	}
}

// valuesToRuns writes the runs of the values, which are increasing. dst has just the
// room for them.
func valuesToRuns(dst []run, values []uint32) {
	for i := range dst {
		n := 1
		if i == len(dst)-1 {
			n = len(values)
		} else {
			n = runLength(values)
		}
		dst[i] = run{uint16(values[0]), uint16(n - 1)}
		values = values[n:]
	}
}

// runLength returns how many of the first of the values, which are increasing, are
// consecutive. That is so for as long as positions and values advance together.
func runLength(values []uint32) int {
	first := values[0]
	n, step := 1, 1
	for n+step <= len(values) && int(values[n+step-1]-first) == n+step-1 {
		n += step
		step *= 2
	}
	for ; step > 0; step /= 2 {
		if n+step <= len(values) && int(values[n+step-1]-first) == n+step-1 {
			n += step
		}
	}
	return n
}

// valuesToBits makes w the bitset of the values, which are increasing. Each word is
// kept in a register for as long as values go there.
func valuesToBits(w *words, values []uint32) {
	*w = words{}
	at, x := uint32(0), uint64(0)
	for _, v := range values {
		i := v >> 6 % bitsWords
		x = x&-uint64(b2i(i == at)) | 1<<(v&63) // without a branch to predict
		w[i], at = x, i
	}
}

// Checks on data from outside.

func increasingGo(a []uint16) bool {
	if len(a) == 0 {
		return true
	}
	// Each difference is negative if its values are in order, and so is the and of
	// them all.
	prev, all := int(a[0]), -1
	for a = a[1:]; len(a) >= 4; a = a[4:] {
		v0, v1, v2, v3 := int(a[0]), int(a[1]), int(a[2]), int(a[3])
		all &= (prev - v0) & (v0 - v1) & (v1 - v2) & (v2 - v3)
		prev = v3
	}
	for _, v := range a {
		all &= prev - int(v)
		prev = int(v)
	}
	return all < 0
}

// checkRunsGo returns the number of values, and whether the runs are in order with
// a gap between each and the next and none goes past the end of the container.
func checkRunsGo(rs []run) (card int, ok bool) {
	// Each difference is negative if there is a gap, and so is the and of them all.
	// A run that goes past the end leaves no room for another to start after it, so
	// only the end of the last matters.
	end, all := -1, -1
	for _, r := range rs {
		all &= end - r.start()
		end = r.end()
		card += int(r.more)
	}
	return card + len(rs), all < 0 && end <= containerSpan
}
