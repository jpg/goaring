// SPDX-License-Identifier: Apache-2.0

package goaring

import (
	"iter"
	"unsafe"
)

// Frozen is a read-only set prepared for repeated queries. Its zero value is
// empty. Copies share the same data and can be read concurrently.
//
// This is an experimental in-memory representation. It adds an index for
// positions and, for some containers, a bitset for membership and intersection
// tests. Iteration and operations that produce a Bitmap use the original
// containers. For a single pass, use a Bitmap directly.
type Frozen struct {
	base  *Bitmap
	index *frozenIndex
	count uint64
}

// Freeze takes a snapshot that shares no memory with b or any bytes it was
// opened on. Subsequent changes to b leave the snapshot alone.
func (b *Bitmap) Freeze() Frozen { return prepareFrozen(newCopy(&b.set)) }

// OpenFrozen checks the same portable data as Open and prepares it for repeated
// queries. The data must remain valid and unchanged for the lifetime of the set
// and its iterators, including when backed by a memory-mapped file.
func OpenFrozen(data []byte) (Frozen, error) {
	b, err := Open(data)
	if err != nil {
		return Frozen{}, err
	}
	return prepareFrozen(b), nil
}

// Keep the large tables out of small views. Offsets rather than pointers keep
// the garbage collector out of these slices. Zero means there is no extra
// bitset or table for this container.
type frozenIndex struct {
	blocks []frozenBlock
	masks  []words
	ranks  []bitRanks
}

type frozenBlock struct {
	before     uint32 // values before this nonempty block, so at most 2^32-1
	mask, rank uint32 // one-based
}

const (
	frozenArray = 1024
	frozenRuns  = 512
	frozenKeys  = 64
	rankWords   = 8
)

// The count before each group fits in 16 bits, even for a full container.
type bitRanks [bitsWords / rankWords]uint16

// A whole bitset is expensive for a sparse array. Require at least one value
// per 32 positions in the span, as well as a minimum number of values.
// Arrays already have constant-time Select and a fast search for Rank.
func (c *container) frozenTables() (mask, ranks bool) {
	if c.kind == arrayKind && c.card >= frozenArray {
		a := c.array()
		return int(a[len(a)-1]-a[0]) < 32*int(c.card), false
	}
	mask = c.kind == runsKind && c.len >= frozenRuns && c.card > arrayMax
	return mask, mask || c.kind == bitsKind
}

func prepareFrozen(b *Bitmap) Frozen {
	f := Frozen{base: b}
	masks, ranks := 0, 0
	for i := range b.keys() {
		c := b.at(i)
		f.count += uint64(c.card)
		mask, rank := c.frozenTables()
		masks += b2i(mask)
		ranks += b2i(rank)
	}
	if masks+ranks == 0 && b.n < frozenKeys {
		return f
	}
	x := &frozenIndex{
		blocks: make([]frozenBlock, b.n),
		masks:  make([]words, masks),
		ranks:  make([]bitRanks, ranks),
	}
	var before uint64
	for i := range x.blocks {
		block, c := &x.blocks[i], b.at(i)
		block.before = uint32(before)
		before += uint64(c.card)
		mask, rank := c.frozenTables()
		if mask {
			block.mask = uint32(masks)
			masks--
			c.addTo(&x.masks[masks])
		}
		if rank {
			block.rank = uint32(ranks)
			ranks--
			filter := x.filter(i, c)
			w := filter.bits()
			sum := 0
			for j := range x.ranks[ranks] {
				x.ranks[ranks][j] = uint16(sum)
				sum += popcount(w[j*rankWords : (j+1)*rankWords])
			}
		}
	}
	f.index = x
	return f
}

// A mask may have too few values for a portable bitset. Never put it into
// a Bitmap, including by copying an unmatched container to a result.
func (x *frozenIndex) filter(i int, c container) container {
	if x != nil {
		if m := x.blocks[i].mask; m != 0 {
			return container{unsafe.Pointer(&x.masks[m-1]), shape{c.card, bitsWords, bitsKind}}
		}
	}
	return c
}

var emptyFrozenBase Bitmap

func (f Frozen) bitmap() *Bitmap {
	if f.base == nil {
		return &emptyFrozenBase
	}
	return f.base
}

// Count returns the number of values in constant time.
func (f Frozen) Count() uint64 { return f.count }

// Contains reports whether v is in f.
func (f Frozen) Contains(v uint32) bool {
	if f.count == 0 {
		return false
	}
	key, low := split(v)
	keys := f.base.keys()
	i := int(key - keys[0])
	if i >= len(keys) || keys[i] != key {
		if i > int(keys[len(keys)-1]-keys[0]) {
			return false
		}
		if i = search(keys, key); keys[i] != key {
			return false
		}
	}
	if f.index != nil {
		if m := f.index.blocks[i].mask; m != 0 {
			return f.index.masks[m-1][low>>6]>>(low&63)&1 != 0
		}
	}
	c := f.base.at(i)
	switch c.kind {
	case arrayKind:
		return has(c.array(), low)
	case bitsKind:
		return c.bits()[low>>6]>>(low&63)&1 != 0
	default:
		return inRuns(c.runs(), low)
	}
}

func (f Frozen) hasMasks() bool { return f.index != nil && len(f.index.masks) > 0 }

// AndCount counts the values common to f and g without making a result set.
func (f Frozen) AndCount(g Frozen) uint64 {
	a, b := f.bitmap(), g.bitmap()
	if a.n == 1 && b.n == 1 {
		if a.keys()[0] != b.keys()[0] {
			return 0
		}
		return uint64(f.index.filter(0, a.at(0)).andCount(g.index.filter(0, b.at(0))))
	}
	if !f.hasMasks() && !g.hasMasks() {
		return AndCount(a, b)
	}
	xs, ys := a.keys(), b.keys()
	var n uint64
	for i, j := nextShared(xs, ys, 0, 0); i < len(xs); i, j = nextShared(xs, ys, i+1, j+1) {
		x, y := f.index.filter(i, a.at(i)), g.index.filter(j, b.at(j))
		n += uint64(x.andCount(y))
	}
	return n
}

// Intersects reports whether f and g share a value. It stops at the first.
func (f Frozen) Intersects(g Frozen) bool {
	a, b := f.bitmap(), g.bitmap()
	if a.n == 1 && b.n == 1 {
		return a.keys()[0] == b.keys()[0] && f.index.filter(0, a.at(0)).intersects(g.index.filter(0, b.at(0)))
	}
	if !f.hasMasks() && !g.hasMasks() {
		return Intersects(a, b)
	}
	xs, ys := a.keys(), b.keys()
	for i, j := nextShared(xs, ys, 0, 0); i < len(xs); i, j = nextShared(xs, ys, i+1, j+1) {
		x, y := f.index.filter(i, a.at(i)), g.index.filter(j, b.at(j))
		if x.intersects(y) {
			return true
		}
	}
	return false
}

// And writes the intersection to dst, or to a new Bitmap if dst is nil.
func (f Frozen) And(dst *Bitmap, g Frozen) *Bitmap { return And(dst, f.bitmap(), g.bitmap()) }

// Or writes the union to dst, or to a new Bitmap if dst is nil.
func (f Frozen) Or(dst *Bitmap, g Frozen) *Bitmap { return Or(dst, f.bitmap(), g.bitmap()) }

// Rank counts values strictly less than v.
func (f Frozen) Rank(v uint32) uint64 {
	if f.index == nil {
		return f.bitmap().Rank(v)
	}
	key, low := split(v)
	keys := f.base.keys()
	i := search(keys, key)
	if i == len(keys) {
		return f.count
	}
	block := f.index.blocks[i]
	n := uint64(block.before)
	if keys[i] != key {
		return n
	}
	c := f.base.at(i)
	if block.rank == 0 {
		return n + uint64(c.rank(low))
	}
	c = f.index.filter(i, c)
	j := int(low >> 6)
	k := j / rankWords
	w := c.bits()
	n += uint64(f.index.ranks[block.rank-1][k])
	return n + uint64(popcount(w[k*rankWords:j])+onesBelow(w[j], low&63))
}

// Select returns the value at position pos, starting at 0, or false at the end.
func (f Frozen) Select(pos uint64) (uint32, bool) {
	if pos >= f.count {
		return 0, false
	}
	if f.index == nil {
		return f.base.Select(pos)
	}
	blocks := f.index.blocks
	// Find the last block starting at or before pos.
	i, end := 0, len(blocks)
	for i+1 < end {
		mid := (i + end) / 2
		if uint64(blocks[mid].before) <= pos {
			i = mid
		} else {
			end = mid
		}
	}
	block := blocks[i]
	key, c := f.base.keys()[i], f.base.at(i)
	n := int(pos - uint64(block.before))
	if block.rank == 0 {
		return join(key, c.selectAt(n)), true
	}
	c = f.index.filter(i, c)
	sums := &f.index.ranks[block.rank-1]
	// Empty groups repeat a count. Choose the last such group.
	k := len(sums) - 1
	if n < int(sums[k]) { // n+1 fits even when the whole block is full
		k = search(sums[:], uint16(n+1)) - 1
	}
	word := k * rankWords
	low := word*64 + selectInWords(c.bits()[word:word+rankWords], n-int(sums[k]))
	return join(key, uint16(low)), true
}

// Cursor returns a cursor at the first value.
func (f Frozen) Cursor() Cursor { return f.bitmap().Cursor() }

// All yields the values in increasing order.
func (f Frozen) All() iter.Seq[uint32] { return f.bitmap().All() }

// MemSize returns the bytes held by f, including its view and index, excluding
// the bytes borrowed by OpenFrozen. Copies of a view share this memory.
func (f Frozen) MemSize() int {
	n := int(unsafe.Sizeof(f))
	if f.base != nil {
		n += f.base.MemSize()
	}
	if x := f.index; x != nil {
		n += int(unsafe.Sizeof(*x)) + len(x.blocks)*int(unsafe.Sizeof(frozenBlock{}))
		n += len(x.masks)*bitsBytes + len(x.ranks)*int(unsafe.Sizeof(bitRanks{}))
	}
	return n
}

// Bitmap puts a view of f into dst, or into a new Bitmap if dst is nil.
// This lets an existing operation use a frozen set alongside ordinary Bitmaps.
// It copies just the container index. Writing to dst later leaves f unchanged.
// As with Open, any bytes borrowed by OpenFrozen must stay valid and unchanged
// while the view is in use. Use Clone to keep the values independently.
func (f Frozen) Bitmap(dst *Bitmap) *Bitmap {
	b := f.bitmap()
	if dst == nil {
		dst = newBitmap(int(b.n), 0)
	} else {
		dst.set.reset()
		dst.reserve(int(b.n))
	}
	// An operation may overwrite the index of a destination. Only the payload
	// can be shared, and opened makes memory.reset drop it before any write.
	entries, keys := dst.extend(int(b.n))
	copy(keys, b.keys())
	copy(entries, b.entries())
	dst.mem = memory{chunk: b.mem.chunk, opened: true}
	return dst
}
