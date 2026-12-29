// SPDX-License-Identifier: Apache-2.0

package goaring

import (
	"iter"
	"math/bits"
	"slices"
	"unsafe"
)

// All returns an iterator over the values in increasing order. b must not be written to
// during the loop.
func (b *Bitmap) All() iter.Seq[uint32] {
	return func(yield func(uint32) bool) {
		for i, k := range b.keys() {
			c, base := b.at(i), join(k, 0)
			switch c.kind {
			case arrayKind:
				for _, v := range c.array() {
					if !yield(base | uint32(v)) {
						return
					}
				}
			case bitsKind:
				for j, w := range c.bits() {
					for ; w != 0; w &= w - 1 {
						if !yield(base | uint32(j<<6+bits.TrailingZeros64(w))) {
							return
						}
					}
				}
			default:
				for _, r := range c.runs() {
					for v := r.start(); v < r.end(); v++ {
						if !yield(base | uint32(v)) {
							return
						}
					}
				}
			}
		}
	}
}

// Backward returns an iterator over the values in decreasing order. b must not be written
// to during the loop.
func (b *Bitmap) Backward() iter.Seq[uint32] {
	return func(yield func(uint32) bool) {
		// slices.Backward is slower than an index in the loops over values.
		for i, key := range slices.Backward(b.keys()) {
			c, base := b.at(i), join(key, 0)
			switch c.kind {
			case arrayKind:
				a := c.array()
				for j := len(a) - 1; j >= 0; j-- {
					if !yield(base | uint32(a[j])) {
						return
					}
				}
			case bitsKind:
				w := c.bits()
				for j := len(w) - 1; j >= 0; j-- {
					for x := w[j]; x != 0; {
						top := bits.Len64(x) - 1
						if !yield(base | uint32(j<<6+top)) {
							return
						}
						x &^= 1 << top
					}
				}
			default:
				rs := c.runs()
				for j := len(rs) - 1; j >= 0; j-- {
					for v := rs[j].end() - 1; v >= rs[j].start(); v-- {
						if !yield(base | uint32(v)) {
							return
						}
					}
				}
			}
		}
	}
}

// Ranges returns an iterator over the values as ranges, in increasing order. Each
// pair lo, hi stands for the values from lo up to but not including hi. No two
// ranges touch. Both are uint64, as FromRange and AddRange take them, because hi can
// be 1<<32. b must not be written to during the loop.
func (b *Bitmap) Ranges() iter.Seq2[uint64, uint64] {
	return func(yield func(uint64, uint64) bool) {
		// A range can go on from one container to the next, so each is held back
		// until the next one is known not to touch it.
		var lo, hi uint64
		for i, k := range b.keys() {
			base := uint64(k) << 16
			c := b.at(i)
			if !c.eachRun(func(start, end int) bool {
				s, e := base+uint64(start), base+uint64(end)
				if s == hi {
					hi = e
					return true
				}
				ok := lo == hi || yield(lo, hi)
				lo, hi = s, e
				return ok
			}) {
				return
			}
		}
		if lo < hi {
			yield(lo, hi)
		}
	}
}

// Cursor reads the values of a Bitmap in increasing order. Unlike the iterator
// from All it can skip ahead, read in batches, and tell the position of a value.
//
// Copying a Cursor makes a second one at the same place. The Bitmap must not be
// written to while a Cursor is reading it.
type Cursor struct {
	b *Bitmap

	// The current container. c is empty at the end.
	i    int
	c    container
	base uint32

	// The next value is in element j of the container's data. For runs, off
	// values of the run have been read. For bitsets, word is what is left of the
	// word, and may be zero.
	j    int
	off  int
	word uint64

	// Pos counts from the last place it was asked about.
	before    uint64 // values in the containers before container beforeAt
	beforeAt  int
	counted   int // elements of the current container
	countedTo int // values in them
}

// Cursor returns a Cursor that starts at the smallest value.
func (b *Bitmap) Cursor() Cursor {
	c := Cursor{b: b}
	c.open(0)
	return c
}

// open moves to the start of container i.
func (c *Cursor) open(i int) {
	c.i, c.c = i, container{}
	c.j, c.off, c.word, c.counted, c.countedTo = 0, 0, 0, 0, 0
	if i < len(c.b.keys()) {
		c.c = c.b.at(i)
		c.base = join(c.b.keys()[i], 0)
		if c.c.kind == bitsKind {
			c.word = c.c.bits()[0]
		}
	}
}

func (c *Cursor) skipContainer() { c.open(c.i + 1) }

// Next returns the next value and moves past it. It returns false at the end.
func (c *Cursor) Next() (uint32, bool) {
	for c.c.card != 0 {
		switch c.c.kind {
		case arrayKind:
			if a := c.c.array(); c.j < len(a) {
				v := a[c.j]
				c.j++
				return c.base | uint32(v), true
			}
		case bitsKind:
			for w := c.c.bits(); c.word == 0 && c.j < bitsWords-1; {
				c.j++
				c.word = w[c.j]
			}
			if c.word != 0 {
				v := c.j<<6 + bits.TrailingZeros64(c.word)
				c.word &= c.word - 1
				return c.base | uint32(v), true
			}
		default:
			if rs := c.c.runs(); c.j < len(rs) {
				v := rs[c.j].start() + c.off
				if c.off++; v+1 == rs[c.j].end() {
					c.j++
					c.off = 0
				}
				return c.base | uint32(v), true
			}
		}
		c.skipContainer()
	}
	return 0, false
}

// Fill writes the next values to buf, moves past them and returns how many there
// were. It fills buf unless it reaches the end, so with room in buf a result of
// 0 means there are no more. It suits work that is done a batch at a time. What
// is in buf after the values may change too.
func (c *Cursor) Fill(buf []uint32) int {
	n := 0
	for c.c.card != 0 && n < len(buf) {
		base := c.base
		switch c.c.kind {
		case arrayKind:
			if c.j == 0 && c.c.len < smallArray {
				k, i := c.b.fillSmall(buf[n:], c.i)
				if n += k; i > c.i {
					c.open(i)
					continue
				}
			}
			a := c.c.array()[c.j:]
			a = a[:min(len(a), len(buf)-n)]
			if dst := buf[n : n+len(a)]; len(a) < smallArray {
				for i, v := range a {
					dst[i] = base | uint32(v)
				}
			} else {
				widen(dst, a, base)
			}
			c.j += len(a)
			n += len(a)
			if c.j < int(c.c.len) {
				return n
			}
		case bitsKind:
			if n += c.fillBits(buf[n:]); c.word != 0 {
				return n
			}
		default:
			rs := c.c.runs()
			for c.j < len(rs) && n < len(buf) {
				if c.off == 0 {
					k, i := fillRuns(buf[n:], rs[c.j:], base)
					n += k
					if c.j += i; c.j == len(rs) {
						break
					}
				}
				r := rs[c.j]
				first := r.start() + c.off
				k := min(r.end()-first, len(buf)-n)
				countUp(buf[n:n+k], base|uint32(first))
				n += k
				if c.off += k; first+k == r.end() {
					c.j++
					c.off = 0
				}
			}
			if c.j < len(rs) {
				return n
			}
		}
		c.skipContainer()
	}
	return n
}

// smallArray is the length from which an array is worth a call to widen.
const smallArray = 16

// fillSmall is Fill from the start of container i for as long as there are small
// arrays that fit in buf. It returns the number of values and the next container.
// Sets of widely spread values have little else.
func (b *Bitmap) fillSmall(buf []uint32, i int) (int, int) {
	n, keys, entries := 0, b.keys(), b.entries()
	entries = entries[:len(keys)]
	for ; i < len(keys); i++ {
		e := &entries[i]
		if e.kind != arrayKind || e.len >= smallArray || len(buf)-n < smallArray {
			break
		}
		base := join(keys[i], 0)
		dst := buf[n : n+int(e.len)]
		for j, v := range unsafe.Slice((*uint16)(unsafe.Add(b.mem.chunk, e.off)), len(dst)) {
			dst[j] = base | uint32(v)
		}
		n += len(dst)
	}
	return n, i
}

// fillBits is Fill for the rest of a bitset. It leaves c.word zero only if it
// reached the end of the bitset.
func (c *Cursor) fillBits(buf []uint32) int {
	w := c.c.bits()
	n, j, x := 0, c.j, c.word
	for {
		base := c.base | uint32(j<<6)
		for ; x != 0 && n < len(buf); n++ {
			buf[n] = base | uint32(bits.TrailingZeros64(x))
			x &= x - 1
		}
		if x != 0 || j == bitsWords-1 {
			break
		}
		k, to := fillWords(buf[n:], w, j+1, c.base)
		n += k
		if to == bitsWords {
			j, x = bitsWords-1, 0
			break
		}
		j, x = to, w[to]
	}
	c.j, c.word = j, x
	return n
}

// Seek moves forward to the first value that is at least v, so that Next returns
// it. It does nothing if the next value already is.
func (c *Cursor) Seek(v uint32) {
	if v <= c.base || c.c.card == 0 {
		return
	}
	key, low := split(v)
	if c.base>>16 != uint32(key) {
		c.open(seek(c.b.keys(), c.i+1, key))
		if v <= c.base || c.c.card == 0 {
			return
		}
	}
	switch c.c.kind {
	case arrayKind:
		c.j = seek(c.c.array(), c.j, low)
	case bitsKind:
		j := int(low >> 6)
		if j < c.j {
			return
		}
		if j > c.j {
			c.j, c.word = j, c.c.bits()[j]
		}
		c.word &^= 1<<(low&63) - 1
	default:
		rs := c.c.runs()
		j := seekRun(rs, c.j, int(low))
		if j > c.j {
			c.j, c.off = j, 0
		}
		if j < len(rs) {
			c.off = max(c.off, int(low)-rs[j].start())
		}
	}
}

// Pos returns the position in the Bitmap of the value that Next would return,
// counting from 0 for the smallest. At the end it returns the number of values.
//
// It finds the entry for a value in an array kept in the same order, such as the
// frequencies that go with a list of documents.
func (c *Cursor) Pos() uint64 {
	if c.beforeAt < c.i {
		for _, e := range c.b.entries()[c.beforeAt:c.i] {
			c.before += uint64(e.card)
		}
		c.beforeAt = c.i
	}
	if c.c.card == 0 {
		return c.before
	}
	if c.c.kind == arrayKind {
		return c.before + uint64(c.j)
	}
	if c.c.kind == bitsKind {
		w := c.c.bits()
		c.countedTo += popcount(w[c.counted:c.j])
		c.counted = c.j
		return c.before + uint64(c.countedTo+bits.OnesCount64(w[c.j])-bits.OnesCount64(c.word))
	}
	for _, r := range c.c.runs()[c.counted:c.j] {
		c.countedTo += r.end() - r.start()
	}
	c.counted = c.j
	return c.before + uint64(c.countedTo+c.off)
}
