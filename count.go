// SPDX-License-Identifier: Apache-2.0

package goaring

import (
	"bytes"
	"slices"
)

// AndCount returns the number of values in both a and b.
func AndCount(a, b *Bitmap) uint64 {
	if a == b {
		return a.Count()
	}
	if a.n == 1 && b.n == 1 {
		if a.keys()[0] != b.keys()[0] {
			return 0
		}
		return uint64(a.at(0).andCount(b.at(0)))
	}
	return andCountFrom(a, b, 0, 0)
}

// andCountFrom counts the common values in the remaining containers.
func andCountFrom(a, b *Bitmap, i, j uint) uint64 {
	xn, yn := uint(a.n), uint(b.n)
	if i >= xn || j >= yn {
		return 0
	}
	x, y := (*[containerSpan]uint16)(a.index)[:xn:xn], (*[containerSpan]uint16)(b.index)[:yn:yn]
	if x[i] > y[yn-1] || y[j] > x[xn-1] {
		return 0
	}
	if farLonger(int(xn-i), int(yn-j)) || farLonger(int(yn-j), int(xn-i)) {
		return searchAndCount(a, b, int(i), int(j))
	}
	n := uint64(0) // two full sets share more values than an int of 32 bits can count
	// Many pairs of Bitmaps share few keys, so passing over the others has to be
	// quick. Unsigned indexes need no other bounds check.
	for i < xn && j < yn {
		p, q := x[i], y[j]
		if p == q {
			n += uint64(a.at(int(i)).andCount(b.at(int(j))))
			i++
			j++
			continue
		}
		for p < q {
			if i++; i >= xn {
				return n
			}
			p = x[i]
		}
		for q < p {
			if j++; j >= yn {
				return n
			}
			q = y[j]
		}
	}
	return n
}

// searchAndCount is AndCount for when one of a and b has far more keys.
func searchAndCount(a, b *Bitmap, i, j int) uint64 {
	n := uint64(0)
	commonFrom(a, b, i, j, func(x, y container) bool {
		n += uint64(x.andCount(y))
		return true
	})
	return n
}

// OrCount returns the number of values in a or b.
func OrCount(a, b *Bitmap) uint64 { return a.Count() + b.Count() - AndCount(a, b) }

// XorCount returns the number of values in exactly one of a and b.
func XorCount(a, b *Bitmap) uint64 { return a.Count() + b.Count() - 2*AndCount(a, b) }

// AndNotCount returns the number of values in a and not in b.
func AndNotCount(a, b *Bitmap) uint64 { return a.Count() - AndCount(a, b) }

// Intersects reports whether a and b share a value. It stops at the first.
func Intersects(a, b *Bitmap) bool {
	return !common(a, b, func(x, y container) bool { return !x.intersects(y) })
}

// Subset reports whether every value of a is in b.
func Subset(a, b *Bitmap) bool {
	matched := 0
	return len(a.keys()) <= len(b.keys()) &&
		common(a, b, func(x, y container) bool {
			matched++
			return x.card <= y.card && x.andCount(y) == int(x.card)
		}) && matched == len(a.keys())
}

// Equal reports whether a and b have the same values.
func Equal(a, b *Bitmap) bool {
	if !slices.Equal(a.keys(), b.keys()) {
		return false
	}
	for i := range a.keys() {
		if x, y := a.at(i), b.at(i); !x.equal(&y) {
			return false
		}
	}
	return true
}

// Equal reports whether b and other have the same values. Unlike the function Equal it
// allows nil, which equals only nil. Packages that compare values by this method, such
// as go-cmp, call it with nil too.
func (b *Bitmap) Equal(other *Bitmap) bool {
	if b == nil || other == nil {
		return b == other
	}
	return Equal(b, other)
}

// common calls f with the containers of each key that a and b share until f
// returns false. It reports whether every call returned true.
func common(a, b *Bitmap, f func(x, y container) bool) bool {
	return commonFrom(a, b, 0, 0, f)
}

func commonFrom(a, b *Bitmap, i, j int, f func(x, y container) bool) bool {
	for i < len(a.keys()) && j < len(b.keys()) {
		p, q := a.keys()[i], b.keys()[j]
		switch {
		case p < q:
			i = seek(a.keys(), i, q)
		case p > q:
			j = seek(b.keys(), j, p)
		default:
			if !f(a.at(i), b.at(j)) {
				return false
			}
			i++
			j++
		}
	}
	return true
}

func (x *container) equal(y *container) bool {
	switch {
	case x.card != y.card:
		return false
	case x.kind == y.kind && x.kind != runsKind: // only runs have more than one form
		return bytes.Equal(x.bytes(), y.bytes())
	}
	return x.andCount(*y) == int(x.card)
}

func (x container) andCount(y container) int {
	if x.card == containerSpan {
		return int(y.card)
	}
	if y.card == containerSpan {
		return int(x.card)
	}
	if x.kind > y.kind {
		x, y = y, x
	}
	switch (pair{x.kind, y.kind}) {
	case pair{arrayKind, arrayKind}:
		return intersectCount(x.array(), y.array())
	case pair{arrayKind, bitsKind}:
		return countBits(x.array(), y.bits())
	case pair{arrayKind, runsKind}:
		return arrayInRunsCount(x.array(), y.runs())
	case pair{bitsKind, bitsKind}:
		return andCount(x.bits(), y.bits())
	case pair{bitsKind, runsKind}:
		w, n := x.bits(), 0
		for _, r := range y.runs() {
			n += countRange(w, r.start(), r.end())
		}
		return n
	default:
		return intersectRunsCount(x.runs(), y.runs())
	}
}

func (x container) intersects(y container) bool {
	if x.kind > y.kind {
		x, y = y, x
	}
	switch (pair{x.kind, y.kind}) {
	case pair{arrayKind, arrayKind}:
		return intersects(x.array(), y.array())
	case pair{arrayKind, bitsKind}:
		w := y.bits()
		for _, v := range x.array() {
			if w[v>>6]>>(v&63)&1 != 0 {
				return true
			}
		}
		return false
	case pair{arrayKind, runsKind}:
		a, i := x.array(), 0
		for _, r := range y.runs() {
			if i = seek(a, i, r.first); i == len(a) {
				return false
			}
			if int(a[i]) < r.end() {
				return true
			}
		}
		return false
	case pair{bitsKind, bitsKind}:
		v, w := x.bits(), y.bits()
		for i := range v {
			if v[i]&w[i] != 0 {
				return true
			}
		}
		return false
	case pair{bitsKind, runsKind}:
		w, next := x.bits(), -1
		for _, r := range y.runs() {
			if next < r.start() { // or the last search went past this run
				next = nextSet(w, r.start())
			}
			if next < r.end() {
				return true
			}
		}
		return false
	default:
		return runsIntersect(x.runs(), y.runs())
	}
}
