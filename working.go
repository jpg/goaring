// SPDX-License-Identifier: Apache-2.0
//go:build goaring_native

package goaring

// Native is a set for computing with repeatedly. It owns its containers.
// Like Bitmap it is safe for concurrent readers and must not be copied after
// first use. Its zero value is empty. Convert to a Bitmap for portable output.
type Native struct{ b Bitmap }

// workingLayout only affects the result while it is being computed.
type workingLayout struct{ retain uint16 }

func (m *memory) keepBitset(card int) bool { return m.retain != 0 && card >= int(m.retain) }

// Choose the form of an input separately from how long to keep the form
// that a kernel has just produced. Zero disables each choice.
type plan struct {
	arrays, runs int
	retain       uint16
}

// The experiment trades input space for faster operations starting at
// 2,048 array values or 256 fragmented runs in a dense container. Keep a
// bitset already computed down to 512 values, at most 8x the array size.
func nativePlan() plan { return plan{2048, 256, 512} }

func (p plan) shape(s shape) shape {
	if s.kind == arrayKind && p.arrays != 0 && int(s.card) >= p.arrays ||
		s.kind == runsKind && p.runs != 0 && int(s.len) >= p.runs && s.card > arrayMax {
		return shape{s.card, bitsWords, bitsKind}
	}
	return s
}

// Native makes an independent working copy. It can replace an array or
// fragmented runs with a bitset. The old payload is not kept.
func (b *Bitmap) Native() *Native { return nativePlan().prepare(b) }

func (p plan) prepare(b *Bitmap) *Native {
	dst := new(Native)
	if b.n == 0 {
		return dst
	}
	size := 0
	for _, e := range b.entries() {
		s := p.shape(e.shape)
		size += roundUp(s.size())
	}
	dst.b.allocate(int(b.n), size)
	entries, keys := dst.b.extend(int(b.n))
	copy(keys, b.keys())
	// Put the bitsets first so that they are aligned without gaps.
	for _, dense := range [2]bool{true, false} {
		for i, e := range b.entries() {
			s := p.shape(e.shape)
			if (s.kind == bitsKind) != dense {
				continue
			}
			in := b.at(i)
			out := dst.b.mem.newContainer(s)
			if in.kind != s.kind {
				w := out.bits()
				*w = words{}
				in.addTo(w)
			} else {
				copy(out.bytes(), in.bytes())
			}
			entries[i] = dst.b.mem.entry(&out)
		}
	}
	return dst
}

// NativeFromSorted makes a working set directly from strictly increasing IDs.
func NativeFromSorted(values []uint32) (*Native, error) { return nativePlan().build(values) }

func (p plan) build(values []uint32) (*Native, error) {
	s := begin(nil, false)
	if !s.addSortedAs(values, p) {
		release(s)
		return nil, notSorted(values)
	}
	out := new(Native)
	if s.n > 0 {
		size := s.copySize()
		out.b.allocate(int(s.n), size)
		out.b.fill(s, size)
	}
	release(s)
	return out, nil
}

// Bitmap returns an independent set with portable container sizes.
func (n *Native) Bitmap() *Bitmap {
	s := begin(nil, false)
	s.reserve(int(n.b.n))
	for i, k := range n.b.keys() {
		c := n.b.at(i)
		if c.kind == bitsKind && c.card <= arrayMax {
			a := s.mem.grabArray(int(c.card))
			s.add(k, s.mem.storeArray(a, extract(a, c.bits())))
		} else {
			s.add(k, s.mem.storeCopy(&c))
		}
	}
	return finish(nil, s)
}

// Count returns the number of values.
func (n *Native) Count() uint64 { return n.b.Count() }

// Contains reports whether v is in n.
func (n *Native) Contains(v uint32) bool { return n.b.Contains(v) }

// Cursor reads n in increasing order.
func (n *Native) Cursor() Cursor { return n.b.Cursor() }

// MemSize returns the number of bytes held by n.
func (n *Native) MemSize() int { return n.b.MemSize() }

// AndCount counts the values common to n and other.
func (n *Native) AndCount(other *Native) uint64 { return AndCount(&n.b, &other.b) }

// Intersects reports whether n and other have a value in common.
func (n *Native) Intersects(other *Native) bool { return Intersects(&n.b, &other.b) }

// And sets dst to the intersection of a and b. Like Or, Xor and AndNot it
// can reuse either input as its destination.
func (dst *Native) And(a, b *Native) *Native { return nativePlan().apply(opAnd, dst, a, b) }

// Or sets dst to the union of a and b.
func (dst *Native) Or(a, b *Native) *Native { return nativePlan().apply(opOr, dst, a, b) }

// Xor sets dst to the values that are in exactly one of a and b.
func (dst *Native) Xor(a, b *Native) *Native { return nativePlan().apply(opXor, dst, a, b) }

// AndNot sets dst to the values in a and not in b.
func (dst *Native) AndNot(a, b *Native) *Native { return nativePlan().apply(opAndNot, dst, a, b) }

func (p plan) apply(o op, dst, a, b *Native) *Native {
	s := begin(&dst.b, dst != a && dst != b)
	s.mem.retain = p.retain
	s.apply(o, &a.b.set, &b.b.set)
	// An aliased destination can trade storage with the shared scratch pool.
	// Clear the policy before any storage can go back into ordinary use.
	s.mem.retain = 0
	finish(&dst.b, s)
	return dst
}
