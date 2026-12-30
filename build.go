// SPDX-License-Identifier: Apache-2.0

package goaring

import (
	"fmt"
	"iter"
	"slices"
	"unsafe"
)

// Of returns the set of the given values, which can be in any order and can
// repeat.
func Of(values ...uint32) *Bitmap { return fromAny(values, false) }

// Collect returns the set of the values from seq, which can be in any order and
// can repeat.
func Collect(seq iter.Seq[uint32]) *Bitmap { return fromAny(slices.Collect(seq), true) }

// fromAny builds a set from values in any order. owned says that it may reorder
// them.
func fromAny(values []uint32, owned bool) *Bitmap {
	s := begin(nil, false)
	if s.addSorted(values) {
		return finish(nil, s)
	}
	s.reset()
	lowest, highest := values[0], values[0]
	for _, v := range values {
		lowest, highest = min(lowest, v), max(highest, v)
	}
	first := int(lowest >> 16)
	keys := int(highest>>16) - first + 1
	if len(values) < 64 || keys > 16*len(values) {
		if !owned {
			values = slices.Clone(values)
		}
		slices.Sort(values)
		s.addSorted(slices.Compact(values))
		return finish(nil, s)
	}

	// Dealing the values out by key leaves little to sort, or nothing for the many
	// that are enough to go through a bitset.
	ends := make([]int, keys)
	room := uncleared(2 * len(values))
	lows := unsafe.Slice((*uint16)(unsafe.Pointer(unsafe.SliceData(room))), len(values))
	dealOut(lows, ends, values, first)
	from := 0
	for i, end := range ends {
		if from < end {
			s.add(uint16(first+i), s.mem.storeAny(lows[from:end]))
			from = end
		}
	}
	return finish(nil, s)
}

// dealOut writes the lower halves of the values to lows, grouped by key and in the
// order they had. It makes ends[i] where the group for the key first+i ends. ends has
// to be zero, and long enough for the highest key.
func dealOut(lows []uint16, ends []int, values []uint32, first int) {
	for _, v := range values {
		ends[int(v>>16)-first]++
	}
	at := 0
	for i, n := range ends {
		ends[i] = at // where the first goes, and in the end where the last went
		at += n
	}
	for _, v := range values {
		i := int(v>>16) - first
		lows[ends[i]] = uint16(v)
		ends[i]++
	}
}

// storeAny stores values in any order, which can repeat. There is at least one. It
// may reorder them.
func (m *memory) storeAny(values []uint16) container {
	if len(values) >= 128 {
		w := m.grabBits()
		*w = words{}
		setBits(w, values)
		return m.storeBitsSmallest(w, popcount(w[:]))
	}
	slices.Sort(values)
	values = slices.Compact(values)
	n := len(values)
	return m.storeSmallest(&container{unsafe.Pointer(unsafe.SliceData(values)), shape{int32(n), uint16(n), arrayKind}})
}

// FromSorted returns the set of the given values, which must be strictly
// increasing. It is the fastest way to build a large set, and it returns an
// error if the values are out of order or repeat.
func FromSorted(values []uint32) (*Bitmap, error) {
	s := begin(nil, false)
	if !s.addSorted(values) {
		release(s)
		return nil, notSorted(values)
	}
	return finish(nil, s), nil
}

// addSorted adds the values to s, which is empty. It returns false if they are not
// strictly increasing, and then s has only some of them.
func (s *set) addSorted(values []uint32) bool {
	return s.addSortedAs(values, plan{})
}

func (s *set) addSortedAs(values []uint32, p plan) bool {
	for len(values) > 0 {
		end, n, sorted := firstPart(values)
		if !sorted {
			return false
		}
		if end == 1 {
			end = alone(values)
			s.addAlone(values[:end])
		} else {
			key, _ := split(values[0])
			c := s.mem.newContainer(p.shape(shapeOf(end, n)))
			c.setValues(values[:end])
			s.add(key, c)
		}
		values = values[end:]
	}
	return true
}

// alone returns how many values, from the first on, each have a key of their own and are
// in order. The first one has and is.
func alone(values []uint32) int {
	for i, v := range values[1:] {
		if v>>16 <= values[i]>>16 {
			return i // which shares its key with the next, or is not in order
		}
	}
	return len(values)
}

// addAlone adds values that each have a key of their own. They need no more room than
// they take, so there are no gaps between them.
func (s *set) addAlone(values []uint32) {
	if n := int(s.n) + len(values); n > int(s.room) {
		s.growIndex(max(n, 2*int(s.room)))
	}
	lows := s.mem.grabArray(len(values))
	s.mem.keep(2 * len(values))
	entries, keys := s.extend(len(values))
	at := s.mem.entry(&container{data: unsafe.Pointer(unsafe.SliceData(lows)), shape: shape{1, 1, arrayKind}})
	for i, v := range values {
		keys[i], lows[i] = split(v)
		entries[i] = at
		at.off += 2
	}
}

// firstPart returns the end of the values that share the first one's key, and the
// number of runs they form. sorted is false if those are not strictly increasing, or if
// the value after them does not follow.
func firstPart(values []uint32) (end, runs int, sorted bool) {
	limit := values[0] | 0xffff
	if len(values) > fewInPart && values[fewInPart] <= limit {
		end = keyEnd(values, limit)
		runs, sorted = sortedRunCount(values[:end])
		return end, runs, sorted && (end == len(values) || values[end] > values[end-1])
	}
	end, runs = 1, 1
	prev, bad := values[0], 0
	for ; end < len(values) && values[end] <= limit; end++ {
		v := values[end]
		runs += b2i(v != prev+1)
		bad |= b2i(v <= prev)
		prev = v
	}
	return end, runs, bad == 0
}

// fewInPart is up to how many values one look at each beats searching for the end.
const fewInPart = 32

func notSorted(values []uint32) error {
	for i := 1; i < len(values); i++ {
		if values[i] <= values[i-1] {
			return fmt.Errorf("goaring: value %d at index %d does not follow %d", values[i], i, values[i-1])
		}
	}
	panic("goaring: values are sorted")
}

// keyEnd returns the end of the values up to limit, the largest with the key of the
// first, assuming that they are sorted. If they are not, the values up to the end it
// returns either are out of order themselves or are followed by a smaller one.
func keyEnd(values []uint32, limit uint32) int {
	lo, hi := 1, min(len(values), containerSpan)
	if values[hi-1] <= limit {
		return hi // common: the last key
	}
	for lo < hi {
		m := int(uint(lo+hi) >> 1)
		if values[m] > limit {
			hi = m
		} else {
			lo = m + 1
		}
	}
	return lo
}

// shapeOf returns the smallest shape for card values that form the given number of runs.
func shapeOf(card, runs int) shape {
	switch {
	case runsAreSmaller(runs, card):
		return shape{int32(card), uint16(runs), runsKind}
	case card <= arrayMax:
		return shape{int32(card), uint16(card), arrayKind}
	default:
		return shape{int32(card), bitsWords, bitsKind}
	}
}

// setValues writes the data of c. The values are increasing, share a key, and are those
// that c's shape is for.
func (c *container) setValues(values []uint32) {
	switch c.kind {
	case arrayKind:
		narrow(c.array(), values)
	case bitsKind:
		valuesToBits(c.bits(), values)
	default:
		valuesToRuns(c.runs(), values)
	}
}

// maxValues is the number of uint32 values.
const maxValues = 1 << 32

// FromRange returns the set of values from lo up to but not including hi. The
// bounds are uint64 so that hi can be 1<<32, one past the largest value. Larger
// bounds mean the same as 1<<32.
func FromRange(lo, hi uint64) *Bitmap {
	hi = min(hi, maxValues)
	if lo >= hi {
		return new(Bitmap)
	}
	n := int((hi-1)>>16-lo>>16) + 1
	b := newBitmap(n, n*dataAlign)
	b.setRange(lo, hi)
	return b
}

// setRange makes s, which is empty, the values in [lo, hi).
func (s *set) setRange(lo, hi uint64) {
	eachPart(lo, hi, func(key uint16, start, end int) {
		c := s.mem.newContainer(shapeOf(end-start, 1))
		if c.kind == runsKind {
			c.runs()[0] = newRun(start, end)
		} else {
			for i := range c.array() {
				c.array()[i] = uint16(start + i)
			}
		}
		s.add(key, c)
	})
}

// FromWords returns the set stored in a plain bitset, in which value v is
// present if bit v%64 of words[v/64] is set. It panics if words has room for more
// than 1<<32 values.
func FromWords(words []uint64) *Bitmap {
	if len(words) > maxValues/64 {
		panic("goaring: bitset is too large")
	}
	s := begin(nil, false)
	for key := 0; len(words) > 0; key++ {
		n := min(len(words), bitsWords)
		dst := s.mem.grabBits()
		clear(dst[copy(dst[:], words[:n]):])
		s.add(uint16(key), s.mem.storeBitsSmallest(dst, popcount(dst[:])))
		words = words[n:]
	}
	return finish(nil, s)
}

// AppendWords appends the values of b to dst as a plain bitset, in the form that
// FromWords reads, and returns the extended slice. It adds just enough words to
// hold the largest value, up to 512 MiB of them.
func (b *Bitmap) AppendWords(dst []uint64) []uint64 {
	top, ok := b.Max()
	if !ok {
		return dst
	}
	n := int(top>>6) + 1
	dst = slices.Grow(dst, n)
	out := dst[len(dst) : len(dst)+n]
	// Only what no bitset is copied to needs clearing, as much as possible at a time.
	done := 0
	for i, k := range b.keys() {
		if b.at(i).kind == bitsKind {
			at := int(k) * bitsWords
			clear(out[done:at])
			done = min(at+bitsWords, n)
		}
	}
	clear(out[done:])
	for i, k := range b.keys() {
		c, to := b.at(i), out[int(k)*bitsWords:]
		if c.kind == bitsKind {
			copy(to, c.bits()[:])
		} else if len(to) >= bitsWords {
			c.addTo((*words)(to))
		} else { // the last container may not have a whole one's room
			var w words
			c.addTo(&w)
			copy(to, w[:])
		}
	}
	return dst[:len(dst)+n]
}

// addTo sets the bits of c's values in w, which has none yet.
func (c *container) addTo(w *words) {
	switch c.kind {
	case arrayKind:
		setBits(w, c.array())
	case bitsKind:
		*w = *c.bits()
	default:
		setRuns(w, c.runs())
	}
}

// Flip returns the values of a with those in [lo, hi) switched: the ones that
// were present are removed, and the ones that were absent are added. Values
// outside the range are kept. The bounds work as in FromRange.
func Flip(dst, a *Bitmap, lo, hi uint64) *Bitmap {
	r := begin(nil, false)
	r.setRange(lo, hi)
	s := begin(dst, dst != nil && dst != a)
	s.apply(opXor, &a.set, r)
	release(r)
	return finish(dst, s)
}

// Shift returns the values of a with by added to each. Values that would no
// longer be a uint32 are dropped.
func Shift(dst, a *Bitmap, by int64) *Bitmap {
	s := begin(dst, dst != nil && dst != a)
	if -maxValues < by && by < maxValues {
		s.shift(&a.set, int(by>>16), int(by&0xffff))
	}
	return finish(dst, s)
}

// shift makes s, which is empty, the values of a moved up by keys containers and
// then by low values, where 0 <= low < containerSpan. It drops those that leave
// the range of keys.
func (s *set) shift(a *set, keys, low int) {
	s.reserve(min(2*len(a.keys()), containerSpan))
	if low == 0 {
		for i, k := range a.keys() {
			if key := int(k) + keys; 0 <= key && key < containerSpan {
				c := a.at(i)
				s.add(uint16(key), s.mem.storeCopy(&c))
			}
		}
		return
	}
	// The container with a given key gets values from two neighbours: the top of
	// the lower one, then the rest of the higher one.
	for i := 0; i <= len(a.keys()); i++ {
		var lower, higher container
		if i > 0 {
			lower = a.at(i - 1)
			key := int(a.keys()[i-1]) + 1
			if i < len(a.keys()) && int(a.keys()[i]) == key {
				higher = a.at(i)
			}
			if key += keys; 0 <= key && key < containerSpan {
				s.add(uint16(key), s.mem.shifted(&lower, &higher, low))
			}
		}
		if i < len(a.keys()) && higher.card == 0 {
			if key := int(a.keys()[i]) + keys; 0 <= key && key < containerSpan {
				lower, higher = container{}, a.at(i)
				s.add(uint16(key), s.mem.shifted(&lower, &higher, low))
			}
		}
	}
}

// shifted returns the values of lower that are at least containerSpan once by is
// added, less containerSpan, and those of higher that are not. Either may be
// empty.
func (m *memory) shifted(lower, higher *container, by int) container {
	cut := containerSpan - by // values from here on move to the next container
	if lower.kind == arrayKind && higher.kind == arrayKind {
		x, y := lower.array(), higher.array()
		x, y = x[seek(x, 0, uint16(cut)):], y[:seek(y, 0, uint16(cut))]
		if n := len(x) + len(y); n <= arrayMax {
			dst := m.grabArray(n)
			for i, v := range x {
				dst[i] = v + uint16(by) // wraps to the start of the container
			}
			for i, v := range y {
				dst[len(x)+i] = v + uint16(by)
			}
			return m.storeArray(dst, n)
		}
	}
	if lower.kind != runsKind && higher.kind != runsKind {
		dst := m.grabBits()
		*dst = words{}
		if lower.card > 0 {
			lower.addShifted(dst, -cut)
		}
		if higher.card > 0 {
			higher.addShifted(dst, by)
		}
		return m.storeBits(dst, popcount(dst[:]))
	}
	w := runWriter{dst: m.grabRuns(lower.maxRuns() + higher.maxRuns())}
	lower.eachRun(func(start, end int) bool {
		if end > cut {
			w.add(max(start, cut)-cut, end-cut)
		}
		return true
	})
	higher.eachRun(func(start, end int) bool {
		if start < cut {
			w.add(start+by, min(end, cut)+by)
		}
		return start < cut
	})
	w.flush()
	return m.storeRuns(w.dst, w.n, w.card)
}

// maxRuns returns a bound on countRuns that takes no work.
func (c *container) maxRuns() int { return min(int(c.card), containerSpan/2) }

// addShifted sets in dst the bits of c, an array or a bitset, moved up by by
// places, which may be negative. Bits that leave the container are dropped.
func (c *container) addShifted(dst *words, by int) {
	if c.kind == arrayKind {
		for _, v := range c.array() {
			if at := int(v) + by; 0 <= at && at < containerSpan {
				dst[at>>6] |= 1 << (at & 63)
			}
		}
		return
	}
	src := c.bits()
	by, sh := by>>6, by&63 // rounds down, so 0 <= sh
	for i := range dst {
		if j := i - by; 0 <= j && j < bitsWords {
			dst[i] |= src[j] << sh
		}
		if j := i - by - 1; 0 <= j && j < bitsWords {
			dst[i] |= src[j] >> (64 - sh)
		}
	}
}
