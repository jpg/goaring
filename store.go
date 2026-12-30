// SPDX-License-Identifier: Apache-2.0

package goaring

import "unsafe"

// The store functions turn a kernel's result, still in the memory it was
// grabbed for, into a container, and keep that memory. A result with no values
// becomes the empty container and keeps nothing.

// storeArray stores the first n values of the array just grabbed.
func (m *memory) storeArray(a []uint16, n int) container {
	if n == 0 {
		return container{}
	}
	m.keep(2 * n)
	return container{unsafe.Pointer(unsafe.SliceData(a)), shape{int32(n), uint16(n), arrayKind}}
}

// storeBits stores the bitset just grabbed, which has card bits set, as an array
// if it has few enough.
func (m *memory) storeBits(w *words, card int) container {
	if card == 0 {
		return container{}
	}
	if card > arrayMax || m.keepBitset(card) {
		m.keep(bitsBytes)
		return container{unsafe.Pointer(w), shape{int32(card), bitsWords, bitsKind}}
	}
	return m.storeArray(bitsToArray(w, card), card)
}

// storeBitsSmallest is storeBits, but it uses runs if they are smaller.
func (m *memory) storeBitsSmallest(w *words, card int) container {
	n := bitsRunCount(w)
	if !runsAreSmaller(n, card) {
		return m.storeBits(w, card)
	}
	var rs [bitsBytes / 4]run // the runs would overtake the words they are read from
	bitsToRuns(rs[:], w)
	room := unsafe.Slice((*run)(unsafe.Pointer(w)), n)
	copy(room, rs[:n])
	return m.storeRuns(room, n, card)
}

// bitsToArray replaces a bitset by an array in the same memory.
func bitsToArray(w *words, card int) []uint16 {
	from := *w // the array would overtake the words it is read from
	// With all of the room to write to, extract need not take care near the end.
	a := unsafe.Slice((*uint16)(unsafe.Pointer(w)), bitsBytes/2)
	extract(a, &from)
	return a[:card]
}

// storeRuns stores the first n runs of the list just grabbed, which hold card
// values, in the smallest layout.
func (m *memory) storeRuns(rs []run, n, card int) container {
	if card == 0 {
		return container{}
	}
	p := unsafe.Pointer(unsafe.SliceData(rs))
	if runsAreSmaller(n, card) {
		m.keep(4 * n)
		return container{p, shape{int32(card), uint16(n), runsKind}}
	}
	// The other layouts would overtake the runs they are made from.
	from := spareRuns(rs)[:n]
	copy(from, rs)
	if card <= arrayMax {
		a := unsafe.Slice((*uint16)(p), card+1)
		runsToArray(a, from)
		return m.storeArray(a, card)
	}
	w := (*words)(p)
	*w = words{}
	setRuns(w, from)
	return m.storeBits(w, card)
}

// newContainer returns a container of shape s, whose data is still to be written.
func (m *memory) newContainer(s shape) container {
	size, align := s.size(), dataAlign
	if s.kind == bitsKind {
		align = bitsAlign
	}
	data := m.grab(size, align)
	m.keep(size)
	return container{data, s}
}

// storeCopy stores a copy of c.
func (m *memory) storeCopy(c *container) container {
	out := m.newContainer(c.shape)
	copy(out.bytes(), c.bytes())
	return out
}

// storeSmallest stores a copy of c in the smallest layout.
func (m *memory) storeSmallest(c *container) container {
	n := c.countRuns()
	if runs := runsAreSmaller(n, int(c.card)); runs == (c.kind == runsKind) && (!runs || n == int(c.len)) {
		return m.storeCopy(c) // it is that already
	}
	w := runWriter{dst: m.grabRuns(n)}
	c.eachRun(func(start, end int) bool {
		w.add(start, end)
		return true
	})
	w.flush()
	return m.storeRuns(w.dst, w.n, w.card)
}
