// SPDX-License-Identifier: Apache-2.0

package goaring

import "unsafe"

// A container holds the values of a Bitmap that share their upper 16 bits. It
// keeps the lower 16 bits in one of three layouts, which are also the layouts of
// the portable format, so a container can point straight into encoded bytes.
type kind uint8

const (
	arrayKind kind = iota // sorted uint16 values
	bitsKind              // one bit for each of the 65,536 possible values
	runsKind              // sorted runs that neither overlap nor touch
)

const (
	containerSpan = 1 << 16 // possible values in a container
	bitsWords     = containerSpan / 64
	bitsBytes     = containerSpan / 8

	// arrayMax is the most values an array holds. The format requires larger
	// containers to be bitsets or runs, and smaller ones to be arrays or runs.
	arrayMax = 4096
)

type words [bitsWords]uint64

// run is the values first, first+1, ..., first+more. Its layout is part of the
// portable format.
type run struct{ first, more uint16 }

func (r run) start() int { return int(r.first) }
func (r run) end() int   { return int(r.first) + int(r.more) + 1 } // one past the last value

func newRun(start, end int) run { return run{uint16(start), uint16(end - start - 1)} }

// shape is all there is to know about a container but its data.
type shape struct {
	card int32  // number of values, up to containerSpan
	len  uint16 // values in an array, runs, or bitsWords
	kind kind
}

// container is a small value, not an interface, and packed into two words, which
// makes it quick to pass around. The zero container is empty.
type container struct {
	data unsafe.Pointer // len elements of the type kind says
	shape
}

// entry is how a Bitmap stores a container, which is never an empty one. Without
// a pointer in it, the garbage collector has no need to look at a Bitmap's
// containers, however many there are.
type entry struct {
	off uint32 // where the data starts in the Bitmap's memory
	shape
}

func (c *container) array() []uint16 { return unsafe.Slice((*uint16)(c.data), c.len) }
func (c *container) bits() *words    { return (*words)(c.data) }
func (c *container) runs() []run     { return unsafe.Slice((*run)(c.data), c.len) }

// size returns the bytes of data.
func (s *shape) size() int {
	switch s.kind {
	case arrayKind:
		return 2 * int(s.len)
	case bitsKind:
		return bitsBytes
	default:
		return 4 * int(s.len)
	}
}

func (c *container) bytes() []byte { return unsafe.Slice((*byte)(c.data), c.size()) }

// plainSize is the bytes that n values need without runs.
func plainSize(n int) int {
	if n <= arrayMax {
		return 2 * n
	}
	return bitsBytes
}

// runsAreSmaller reports whether r runs take fewer encoded bytes than the other
// layout for the same n values.
func runsAreSmaller(r, n int) bool { return 2+4*r < plainSize(n) }

func (c *container) contains(v uint16) bool {
	switch c.kind {
	case arrayKind:
		a := c.array()
		i := search(a, v)
		return i < len(a) && a[i] == v
	case bitsKind:
		return c.bits()[v>>6]>>(v&63)&1 != 0
	default:
		return inRuns(c.runs(), v)
	}
}

func (c *container) min() uint16 {
	switch c.kind {
	case arrayKind:
		return c.array()[0]
	case bitsKind:
		return uint16(firstBit(c.bits()))
	default:
		return c.runs()[0].first
	}
}

func (c *container) max() uint16 {
	switch c.kind {
	case arrayKind:
		return c.array()[c.len-1]
	case bitsKind:
		return uint16(lastBit(c.bits()))
	default:
		return uint16(c.runs()[c.len-1].end() - 1)
	}
}

// rank returns how many values are less than v.
func (c *container) rank(v uint16) int {
	switch c.kind {
	case arrayKind:
		return search(c.array(), v)
	case bitsKind:
		w := c.bits()
		i := int(v >> 6)
		return popcount(w[:i]) + onesBelow(w[i], v&63)
	default:
		n := 0
		for _, r := range c.runs() {
			if v <= r.first {
				break
			}
			n += min(r.end(), int(v)) - r.start()
		}
		return n
	}
}

// selectAt returns the value with rank i, for i < card.
func (c *container) selectAt(i int) uint16 {
	switch c.kind {
	case arrayKind:
		return c.array()[i]
	case bitsKind:
		return uint16(selectBit(c.bits(), i))
	default:
		for _, r := range c.runs() {
			if n := r.end() - r.start(); i >= n {
				i -= n
				continue
			}
			return r.first + uint16(i)
		}
		panic("goaring: rank out of range")
	}
}

// countRuns returns the number of maximal runs of consecutive values.
func (c *container) countRuns() int {
	switch c.kind {
	case arrayKind:
		return arrayRunCount(c.array())
	case bitsKind:
		return bitsRunCount(c.bits())
	default:
		return int(c.len)
	}
}

// eachRun calls f with the bounds of every maximal run in increasing order until
// f returns false. It reports whether every call returned true.
func (c *container) eachRun(f func(start, end int) bool) bool {
	switch c.kind {
	case arrayKind:
		a := c.array()
		for i := 0; i < len(a); {
			j := runEnd(a, i)
			if !f(int(a[i]), int(a[j-1])+1) {
				return false
			}
			i = j
		}
	case bitsKind:
		w := c.bits()
		for at := 0; ; {
			start := nextSet(w, at)
			if start == containerSpan {
				break
			}
			at = nextClear(w, start)
			if !f(start, at) {
				return false
			}
		}
	default:
		for _, r := range c.runs() {
			if !f(r.start(), r.end()) {
				return false
			}
		}
	}
	return true
}
