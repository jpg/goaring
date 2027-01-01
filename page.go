// SPDX-License-Identifier: Apache-2.0

package goaring

import "math/bits"

// AndPage writes to dst the values common to a and b, in increasing order,
// starting at position skip. The smallest match is at position 0. It returns
// how many it wrote. It fills dst unless it reaches the end. As with
// [Cursor.Fill], the rest of dst may change too.
//
// AndPage stops once it fills dst. To tell whether another page follows, ask for
// one extra value. For the exact number of matches, use [AndPageWithCount].
func AndPage(dst []uint32, a, b *Bitmap, skip uint64) int {
	if len(dst) == 0 {
		return 0
	}
	n, _ := andPage(dst, a, b, skip, false)
	return n
}

// AndPageWithCount writes the same values as [AndPage]. It returns how many it
// wrote and the number of values in both a and b, including those before and
// after the page. With an empty dst it returns 0 and the result of [AndCount].
func AndPageWithCount(dst []uint32, a, b *Bitmap, skip uint64) (n int, total uint64) {
	if len(dst) == 0 {
		return 0, AndCount(a, b)
	}
	return andPage(dst, a, b, skip, true)
}

// andPage has room for at least one value. Only AndPageWithCount uses total.
func andPage(dst []uint32, a, b *Bitmap, skip uint64, exact bool) (n int, total uint64) {
	xs, ys := a.keys(), b.keys()
	if len(xs) == 0 || len(ys) == 0 || xs[0] > ys[len(ys)-1] || ys[0] > xs[len(xs)-1] {
		return 0, 0
	}
	for i, j := nextShared(xs, ys, 0, 0); i < len(xs); i, j = nextShared(xs, ys, i+1, j+1) {
		x, y := a.at(i), b.at(j)
		if x.kind > y.kind {
			x, y = y, x
		}
		count := pageBlock(dst[n:], join(xs[i], 0), x, y, skip, exact)
		total += uint64(count)
		if skip >= uint64(count) {
			skip -= uint64(count)
			continue
		}
		// Only now does skip fit in an int, even on a 32-bit machine.
		available := count - int(skip)
		if available >= len(dst)-n {
			if exact {
				total += andCountFrom(a, b, uint(i+1), uint(j+1))
			}
			return len(dst), total
		}
		n += available
		skip = 0
	}
	return n, total
}

// pageBlock writes the part of the page in one shared key and returns the
// number of matches there. Unless exact, it need only count through the last
// value written. x.kind <= y.kind.
func pageBlock(dst []uint32, base uint32, x, y container, skip uint64, exact bool) int {
	if skip >= uint64(min(x.card, y.card)) {
		return x.andCount(y)
	}
	if x.kind == bitsKind && y.kind == bitsKind {
		u, v := x.bits(), y.bits()
		// A scalar scan loses on empty intersections. If the first few
		// words don't overlap, count with the bitset kernel first.
		if !exact && skip == 0 && (u[0]&v[0]|u[1]&v[1]|u[2]&v[2]|u[3]&v[3]) != 0 {
			return pageWords(dst, base, u, v, 0)
		}
		count := andCount(u, v)
		if count > int(skip) {
			pageWords(dst, base, u, v, int(skip))
		}
		return count
	}
	if x.kind == arrayKind && y.kind == bitsKind && !exact && skip == 0 {
		k, w := 0, y.bits()
		for _, v := range x.array() {
			dst[k] = base | uint32(v)
			k += int(w[v>>6] >> (v & 63) & 1)
			if k == len(dst) {
				break
			}
		}
		return k
	}
	if x.kind == arrayKind && y.kind == arrayKind && min(x.len, y.len) <= 8 {
		a, b := x.array(), y.array()
		if len(a) > len(b) {
			a, b = b, a
		}
		k, j := 0, 0
		for _, v := range a {
			if j = seek(b, j, v); j == len(b) {
				break
			}
			if b[j] == v {
				if at := k - int(skip); at >= 0 && at < len(dst) {
					dst[at] = base | uint32(v)
				}
				k++
			}
		}
		return k
	}
	// For the other pairs, reuse the intersection kernels. Keep only
	// one result container and take its count before giving it back.
	s := begin(nil, false)
	c := s.mem.apply(opAnd, &x, &y)
	if int(c.card) > int(skip) {
		pageContainer(dst, base, c, int(skip))
	}
	release(s)
	return int(c.card)
}

// pageWords writes up to len(dst) values from the intersection of two bitsets.
func pageWords(dst []uint32, base uint32, x, y *words, skip int) int {
	k := 0
	for j, w := range x {
		w &= y[j]
		if skip != 0 {
			if n := bits.OnesCount64(w); n <= skip {
				skip -= n
				continue
			}
			for ; skip > 0; skip-- {
				w &= w - 1
			}
		}
		for ; w != 0; w &= w - 1 {
			dst[k] = base | uint32(j<<6+bits.TrailingZeros64(w))
			if k++; k == len(dst) {
				return k
			}
		}
	}
	return k
}

// pageContainer copies matches from a result container that has more than skip.
func pageContainer(dst []uint32, base uint32, c container, skip int) {
	switch c.kind {
	case arrayKind:
		a := c.array()[skip:]
		widen(dst, a[:min(len(a), len(dst))], base)
	case bitsKind:
		pageWords(dst, base, c.bits(), c.bits(), skip)
	case runsKind:
		for _, r := range c.runs() {
			n := r.end() - r.start()
			if n <= skip {
				skip -= n
				continue
			}
			take := min(n-skip, len(dst))
			countUp(dst[:take], base|uint32(r.start()+skip))
			dst = dst[take:]
			if len(dst) == 0 {
				break
			}
			skip = 0
		}
	}
}
