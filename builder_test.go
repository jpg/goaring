// SPDX-License-Identifier: Apache-2.0

package goaring

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// A model of a Builder over a few containers, as one plain bitset.
type plainSet struct {
	keys []uint16
	in   []words
}

func (m *plainSet) values() []uint32 {
	var out []uint32
	for i := range m.in {
		a := make([]uint16, popcount(m.in[i][:]))
		extract(a, &m.in[i])
		for _, v := range a {
			out = append(out, join(m.keys[i], v))
		}
	}
	return out
}

func (m *plainSet) has(i int, v uint16) bool { return m.in[i][v>>6]>>(v&63)&1 != 0 }

// change makes one random change to d and m.
func (m *plainSet) change(t *testing.T, r *rand.Rand, d *Builder) {
	t.Helper()
	i := r.IntN(len(m.keys))
	near := func() int { // values close together at times, and at the edges
		switch r.IntN(4) {
		case 0:
			return r.IntN(300)
		case 1:
			return containerSpan - 1 - r.IntN(300)
		}
		return r.IntN(containerSpan)
	}
	switch what := r.IntN(8); what {
	case 0, 1: // one value at a time
		up, v := r.IntN(2) == 0, near()
		for range 1 + r.IntN(200) {
			if v = v + 1 + r.IntN(3); !up {
				v = near()
			}
			if v >= containerSpan {
				break
			}
			had := m.has(i, uint16(v))
			full := join(m.keys[i], uint16(v))
			if d.Contains(full) != had {
				t.Fatalf("Contains(%d) is not %v", full, had)
			}
			if what == 0 {
				setRange(&m.in[i], v, v+1)
				if d.Add(full) == had {
					t.Fatalf("Add(%d) returned %v", full, had)
				}
			} else {
				clearRange(&m.in[i], v, v+1)
				if d.Remove(full) != had {
					t.Fatalf("Remove(%d) returned %v", full, !had)
				}
			}
		}
	case 2, 3:
		n := 1 + r.IntN(1<<r.IntN(14))
		many := make([]uint32, n)
		for j := range many {
			k, v := i, uint16(near())
			if r.IntN(100) == 0 {
				k = r.IntN(len(m.keys))
			}
			many[j] = join(m.keys[k], v)
			setRange(&m.in[k], int(v), int(v)+1)
		}
		if r.IntN(2) == 0 {
			slices.Sort(many)
			if r.IntN(2) == 0 {
				many = slices.Compact(many)
			}
		}
		d.AddMany(many)
	default: // ranges, also over several containers
		j := min(len(m.keys)-1, i+r.IntN(3))
		start, end := near(), 1+near()
		if r.IntN(2) == 0 {
			end = min(containerSpan, start+1+r.IntN(1<<r.IntN(12)))
		}
		if i == j && start > end {
			start, end = end, start
		}
		f, g := d.AddRange, setRange
		if what >= 6 {
			f, g = d.RemoveRange, clearRange
		}
		f(uint64(join(m.keys[i], 0))+uint64(start), uint64(join(m.keys[j], 0))+uint64(end))
		for k := i; k <= j; k++ {
			from, to := 0, containerSpan
			if k == i {
				from = start
			}
			if k == j {
				to = end
			}
			if from < to {
				g(&m.in[k], from, to)
			}
		}
	}
}

func TestBuilder(t *testing.T) {
	t.Parallel()
	var reused Builder
	var dst Bitmap
	for seed := range uint64(rounds(400)) {
		r := random(seed)
		first := []int{0, 254, containerSpan - 4}[r.IntN(3)] // 256 is where a page ends
		m := &plainSet{in: make([]words, 4)}
		for i := range 4 {
			m.keys = append(m.keys, uint16(first+i))
		}
		d := &reused
		if r.IntN(3) == 0 {
			for i := range m.in {
				if r.IntN(3) > 0 {
					for _, v := range randomPart(r) {
						setRange(&m.in[i], int(v), int(v)+1)
					}
				}
			}
			from := build(t, r, m.values())
			d = NewBuilder(from)
			from.set.reset() // d does not depend on it
			Flip(from, from, 0, 1<<20)
		}
		for range r.IntN(60) {
			m.change(t, r, d)
			if r.IntN(10) == 0 {
				want := m.values()
				if d.Count() != uint64(len(want)) {
					t.Fatalf("seed %d: Count is %d, want %d", seed, d.Count(), len(want))
				}
				check(t, "Bitmap", d.Bitmap(nil), want)
				check(t, "Bitmap reused", d.Bitmap(&dst), want)
			}
		}
		got := d.Bitmap(nil)
		check(t, "Bitmap at the end", got, m.values())
		if smallest := got.Clone(); smallest.EncodedSize() != got.EncodedSize() {
			t.Fatalf("seed %d: the Bitmap has %d bytes, but its Clone %d", seed, got.EncodedSize(), smallest.EncodedSize())
		}
		reused.Reset()
		if reused.Count() != 0 || reused.Contains(join(m.keys[0], 0)) || !reused.Bitmap(nil).IsEmpty() {
			t.Fatal("Reset left something")
		}
	}
}

// question compares what d says about b with what a Bitmap of its values says.
func question(t *testing.T, d *Builder, b *Bitmap) {
	t.Helper()
	set, count := d.Bitmap(nil), d.Count()
	if got, want := d.AndCount(b), AndCount(set, b); got != want {
		t.Fatalf("AndCount is %d, want %d", got, want)
	}
	if got, want := d.Intersects(b), Intersects(set, b); got != want {
		t.Fatalf("Intersects is %v", got)
	}
	if d.Count() != count || !Equal(d.Bitmap(nil), set) {
		t.Fatal("a question changed the Builder")
	}
}

// A Builder answers questions about a Bitmap whatever its parts look like: empty, a
// bitset with one value, or runs that a Bitmap would not have.
func TestBuilderQuestions(t *testing.T) {
	t.Parallel()
	var reused Builder
	for seed := range uint64(rounds(150)) {
		r := random(seed)
		first := r.IntN(containerSpan - 600)
		m := &plainSet{in: make([]words, 1+r.IntN(3*fewParts))}
		for i := range m.in {
			m.keys = append(m.keys, uint16(first+i*(1+r.IntN(2)*r.IntN(50))))
			if i > 0 {
				m.keys[i] = max(m.keys[i], m.keys[i-1]+1)
			}
		}
		d := &reused
		if d.Reset(); r.IntN(3) == 0 {
			d = NewBuilder(build(t, r, m.values()))
		}
		for range 1 + r.IntN(12) {
			m.change(t, r, d)
			values := randomValues(r, 4) // mostly with other keys
			for range r.IntN(4) {
				key := m.keys[r.IntN(len(m.keys))]
				for _, v := range randomPart(r) {
					values = append(values, join(key, v))
				}
			}
			slices.Sort(values)
			question(t, d, build(t, r, slices.Compact(values)))
		}
		question(t, d, new(Bitmap))
		question(t, d, d.Bitmap(nil))
		if r.IntN(10) == 0 {
			question(t, d, FromRange(0, 1<<32))
			question(t, d, Flip(nil, d.Bitmap(nil), 0, 1<<32)) // which shares no value
		}
	}
}

// With many keys on one side and few on the other.
func TestBuilderQuestionsFarApart(t *testing.T) {
	r := random(1)
	var few, many Builder
	for range 20 {
		few.Add(r.Uint32())
	}
	for range 5000 {
		many.Add(r.Uint32())
	}
	for v := range few.Bitmap(nil).All() {
		if r.IntN(2) == 0 {
			many.Add(v)
		}
		many.Add(v ^ 1<<20)
	}
	question(t, &few, many.Bitmap(nil))
	question(t, &many, few.Bitmap(nil))
	many.RemoveRange(0, 1<<32)
	question(t, &many, few.Bitmap(nil)) // all of its parts are empty
}

func TestBuilderSpread(t *testing.T) {
	r := random(1)
	var d Builder
	seen := map[uint32]bool{}
	for range 20000 {
		v := r.Uint32()
		if d.Add(v) == seen[v] {
			t.Fatalf("Add(%d) is wrong", v)
		}
		seen[v] = true
	}
	want := make([]uint32, 0, len(seen))
	for v := range seen {
		want = append(want, v)
	}
	slices.Sort(want)
	check(t, "spread", d.Bitmap(nil), want)
}

// Everything is as small as one container, whatever is cut out of it.
func TestBuilderEverything(t *testing.T) {
	var d Builder
	d.RemoveRange(0, 1<<40)
	d.AddRange(0, 1<<40)
	if d.Count() != 1<<32 {
		t.Fatalf("Count is %d", d.Count())
	}
	d.Remove(7)
	d.RemoveRange(1<<20, 1<<31)
	if got, want := d.Bitmap(nil), Flip(nil, Of(7), 0, 1<<20); d.Count() != 1<<31+1<<20-1 || !Equal(And(nil, got, FromRange(0, 1<<31)), want) {
		t.Fatal("wrong values")
	}
	d.AddRange(5, 5)
	d.AddRange(6, 5)
	d.RemoveRange(0, 1<<32)
	if d.Count() != 0 || d.Remove(3) {
		t.Fatal("something is left")
	}
	d.AddRange(1<<32, 1<<32+1)
	if d.Count() != 0 || !d.Bitmap(nil).IsEmpty() {
		t.Fatal("a range past the largest value added something")
	}
}

// A Builder with few parts has no places for their keys. It gets them with more.
func TestBuilderFewParts(t *testing.T) {
	for _, first := range []uint32{0, 7, 1 << 20, math.MaxUint32} {
		for _, start := range []*Bitmap{Of(), Of(first)} {
			d := NewBuilder(start)
			if d.Contains(first^1<<16) || d.Remove(first^1<<16) {
				t.Fatal("a value that is not there")
			}
			d.Add(first)
			if !d.Contains(first) || d.Contains(first^1<<16) {
				t.Fatalf("not only %d", first)
			}
			check(t, "one value", d.Bitmap(nil), []uint32{first})
			d.Remove(first)
			check(t, "none", d.Bitmap(nil), nil)
			d.Reset()
			d.Add(first ^ 1<<17)
			check(t, "another", d.Bitmap(nil), []uint32{first ^ 1<<17})
			want := []uint32{first ^ 1<<17}
			for i := range uint32(3 * fewParts) {
				v := first ^ i*i<<18
				if d.Contains(v) || !d.Add(v) || !d.Contains(v) {
					t.Fatalf("wrong about value %d", i+2)
				}
				want = append(want, v)
				slices.Sort(want)
				check(t, "more", d.Bitmap(nil), want)
				if n := d.Count(); n != uint64(len(want)) {
					t.Fatalf("Count is %d, want %d", n, len(want))
				}
			}
			d.Reset()
			d.Add(first)
			check(t, "one again", d.Bitmap(nil), []uint32{first})
		}
	}
	if n := testing.AllocsPerRun(10, func() {
		var d Builder
		d.Add(3)
		d.Add(6)
	}); n > 2 {
		t.Errorf("a small Builder takes %v allocations", n)
	}
}

func TestBuilderReuseAllocatesNothing(t *testing.T) {
	r := random(2)
	values := randomValues(r, 3)
	var d Builder
	var dst Bitmap
	f := func() {
		d.Reset()
		for _, v := range values {
			d.Add(v)
		}
		d.AddRange(100, 200000)
		d.Bitmap(&dst)
	}
	for range 5 {
		f()
	}
	if n := testing.AllocsPerRun(20, f); n >= 1 {
		t.Errorf("%v allocations", n)
	}
}
