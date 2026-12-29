// SPDX-License-Identifier: Apache-2.0

package goaring

import (
	"bytes"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"
)

// The other tests start each case with new sets. This one keeps a few sets and uses
// them as operands and destinations of one operation after another, in every
// combination, so that each meets the memory the ones before it left behind. After
// each step it looks at all of the sets, because a mistake in sharing memory shows in
// a set that the step did not name.

// span is how many containers the sets of a sequence have room for.
const span = 4

// model is such a set as plain bitsets.
type model [span]words

// onWords has the operations on 64 values at once, in the order of operations.
var onWords = [...]func(x, y uint64) uint64{
	func(x, y uint64) uint64 { return x & y },
	func(x, y uint64) uint64 { return x | y },
	func(x, y uint64) uint64 { return x ^ y },
	func(x, y uint64) uint64 { return x &^ y },
}

func (m *model) combine(a, b *model, f func(x, y uint64) uint64) {
	for i := range m {
		for j := range m[i] {
			m[i][j] = f(a[i][j], b[i][j])
		}
	}
}

func (m *model) count() (n int) {
	for i := range m {
		n += popcount(m[i][:])
	}
	return n
}

func (m *model) has(v int) bool { return m[v>>16][v>>6&(bitsWords-1)]>>(v&63)&1 != 0 }

// setTo changes the values in [lo, hi) by f, which is setRange or clearRange.
func (m *model) setTo(lo, hi int, f func(w *words, start, end int)) {
	for i := range m {
		if start, end := max(lo-i<<16, 0), min(hi-i<<16, containerSpan); start < end {
			f(&m[i], start, end)
		}
	}
}

// shift is Shift, without what goes beyond the containers of the model.
func (m *model) shift(a *model, by int) {
	*m = model{}
	for i := range a {
		for j, w := range a[i] {
			for ; w != 0; w &= w - 1 {
				if v := i<<16 + j<<6 + bits.TrailingZeros64(w) + by; 0 <= v && v < span<<16 {
					m[v>>16][v>>6&(bitsWords-1)] |= 1 << (v & 63)
				}
			}
		}
	}
}

// differs returns an error unless b has the values of m, moved up by first containers.
func (m *model) differs(b *Bitmap, first int) error {
	if err := problem(b); err != nil {
		return err
	}
	var got model
	for i, k := range b.keys() {
		at := int(k) - first
		if at < 0 || at >= span {
			return fmt.Errorf("a container at %d", k)
		}
		c := b.at(i)
		c.addTo(&got[at])
	}
	if got != *m {
		return fmt.Errorf("%d values, want %d", got.count(), m.count())
	}
	return nil
}

func runSequence(t testing.TB, seed uint64, steps int) {
	r := random(seed)
	first := []int{0, 254, containerSpan - span}[r.IntN(3)] // 256 is where a page ends
	low := uint64(first) << 16
	all := FromRange(low, low+span<<16)

	var sets [4]*Bitmap
	var want [4]model
	var opened, copies [][]byte // what sets were opened on must never change
	fill := func(i int) {
		want[i] = model{}
		var values []uint32
		for k := range span {
			if r.IntN(3) > 0 {
				for _, v := range randomPart(r) {
					setRange(&want[i][k], int(v), int(v)+1)
					values = append(values, join(uint16(first+k), v))
				}
			}
		}
		sets[i] = build(t, r, values)
	}
	for i := range sets {
		fill(i)
	}

	var log []string
	for range steps {
		d, a, b := r.IntN(4), r.IntN(4), r.IntN(4)
		dst, x, y := sets[d], sets[a], sets[b]
		fresh := r.IntN(4) == 0
		if fresh {
			dst = nil
		}
		wa, wb := want[a], want[b]
		var name string
		var res *Bitmap
		switch what := r.IntN(16); what {
		case 0, 1, 2, 3:
			o := operations[what]
			name = o.name
			res = o.f(dst, x, y)
			want[d].combine(&wa, &wb, onWords[what])
		case 4, 5:
			name = "OrAll"
			f, g := OrAll, func(x, y uint64) uint64 { return x | y }
			if what == 5 {
				name = "AndAll"
				f, g = AndAll, func(x, y uint64) uint64 { return x & y }
			}
			many, m := []*Bitmap{x}, wa
			for range r.IntN(5) {
				i := r.IntN(4)
				w := want[i]
				many = append(many, sets[i])
				m.combine(&m, &w, g)
			}
			res = f(dst, many...)
			want[d] = m
		case 6:
			name = "Flip"
			lo := r.IntN(span << 16)
			hi := lo + r.IntN(span<<16-lo+1)
			res = Flip(dst, x, low+uint64(lo), low+uint64(hi))
			var in model
			in.setTo(lo, hi, setRange)
			want[d].combine(&wa, &in, func(x, y uint64) uint64 { return x ^ y })
		case 7:
			name = "Shift"
			by := (r.IntN(3) - 1) * r.IntN(1<<(1+r.IntN(17)))
			if r.IntN(3) == 0 {
				by &^= 0xffff
			}
			res = Shift(dst, x, int64(by))
			And(res, res, all)
			want[d].shift(&wa, by)
		case 8:
			name = "Clone"
			res = x.Clone()
			want[d] = wa
		case 9:
			name = "Reopen"
			data, _ := x.MarshalBinary()
			opened, copies = append(opened, data), append(copies, slices.Clone(data))
			if res = dst; fresh {
				res = new(Bitmap)
			}
			if rest, err := res.Reopen(data); err != nil || len(rest) > 0 {
				t.Fatalf("seed %d: Reopen: %d bytes left, %v", seed, len(rest), err)
			}
			want[d] = wa
		case 10:
			name = "Decode"
			var buf bytes.Buffer
			x.WriteTo(&buf)
			var err error
			if res, err = Decode(dst, &buf); err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
			want[d] = wa
		case 11:
			name = "UnmarshalBinary"
			data, _ := x.AppendBinary(nil)
			if res = dst; fresh {
				res = new(Bitmap)
			}
			if err := res.UnmarshalBinary(data); err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
			clear(data) // it copies
			want[d] = wa
		case 12:
			name = "Builder"
			w := NewBuilder(x)
			for range r.IntN(6) {
				lo := r.IntN(span << 16)
				hi := min(span<<16, lo+r.IntN(1<<r.IntN(18)))
				if r.IntN(2) == 0 {
					w.AddRange(low+uint64(lo), low+uint64(hi))
					wa.setTo(lo, hi, setRange)
				} else {
					w.RemoveRange(low+uint64(lo), low+uint64(hi))
					wa.setTo(lo, hi, clearRange)
				}
			}
			res = w.Bitmap(dst)
			want[d] = wa
		case 13:
			name = "fill"
			fill(d)
			res, dst = sets[d], nil
		case 14, 15:
			// The end of the data is missing. That empties the destination of Decode,
			// and changes nothing for the others.
			name = "damage"
			data, _ := x.MarshalBinary()
			data = data[:r.IntN(len(data))]
			res, dst = sets[d], nil
			if _, err := res.Reopen(data); err == nil {
				t.Fatalf("seed %d: Reopen takes part of a set", seed)
			}
			if err := res.UnmarshalBinary(data); err == nil {
				t.Fatalf("seed %d: UnmarshalBinary takes part of a set", seed)
			}
			if what == 15 {
				if _, err := Decode(res, bytes.NewReader(data)); err == nil {
					t.Fatalf("seed %d: Decode takes part of a set", seed)
				}
				want[d] = model{}
			}
		}
		log = append(log, fmt.Sprintf("%s(%d, %d, %d, new=%v)", name, d, a, b, fresh))
		if dst != nil && name != "Clone" && res != dst {
			t.Fatalf("seed %d: %s did not return its destination", seed, name)
		}
		sets[d] = res
		for i := range sets {
			if err := want[i].differs(sets[i], first); err != nil {
				t.Fatalf("seed %d: set %d: %v, after %v", seed, i, err, log)
			}
		}
		ask(t, r, sets[a], sets[b], &want[a], &want[b], first)
	}
	for i := range opened {
		if !bytes.Equal(opened[i], copies[i]) {
			t.Fatalf("seed %d: the data under a set changed, after %v", seed, log)
		}
	}
}

// ask compares the answers of a and b to a few questions with the models.
func ask(t testing.TB, r *rand.Rand, a, b *Bitmap, x, y *model, first int) {
	t.Helper()
	var m model
	for i, o := range operations {
		m.combine(x, y, onWords[i])
		if n := o.count(a, b); n != uint64(m.count()) {
			t.Fatalf("%sCount is %d, want %d", o.name, n, m.count())
		}
		switch o.name {
		case "And":
			if Intersects(a, b) != (m.count() > 0) {
				t.Fatal("Intersects is wrong")
			}
		case "Xor":
			if Equal(a, b) != (m.count() == 0) {
				t.Fatal("Equal is wrong")
			}
		case "AndNot":
			if Subset(a, b) != (m.count() == 0) {
				t.Fatal("Subset is wrong")
			}
		}
	}
	for range 5 {
		at := r.IntN(span << 16)
		v := uint32(first<<16 + at)
		if a.Contains(v) != x.has(at) {
			t.Fatalf("Contains(%d) is not %v", v, x.has(at))
		}
		below := *x
		below.setTo(at, span<<16, clearRange)
		rank := uint64(below.count())
		if n := a.Rank(v); n != rank {
			t.Fatalf("Rank(%d) is %d, want %d", v, n, rank)
		}
		c := a.Cursor()
		c.Seek(v)
		next, ok := c.Next()
		if s, ok2 := a.Select(rank); s != next || ok != ok2 || ok && (next < v || !x.has(int(next)-first<<16)) {
			t.Fatalf("the value from %d on is %d, %v for a Cursor and %d, %v for Select", v, next, ok, s, ok2)
		}
	}
}

func TestSequence(t *testing.T) { eachLevel(t, testSequence) }

func testSequence(t *testing.T) {
	for seed := range uint64(rounds(100)) {
		runSequence(t, seed, 40)
	}
}

func FuzzSequence(f *testing.F) {
	f.Add(uint64(1), uint8(20))
	f.Fuzz(func(t *testing.T, seed uint64, steps uint8) { runSequence(t, seed, int(steps)) })
}
