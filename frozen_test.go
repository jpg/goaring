// SPDX-License-Identifier: Apache-2.0

package goaring

import (
	"bytes"
	"errors"
	"slices"
	"sync"
	"testing"
)

func TestFrozen(t *testing.T) {
	eachSeed(t, rounds(180), func(t *testing.T, seed uint64) {
		r := random(seed)
		a, b := randomValues(r, r.IntN(8)), randomValues(r, r.IntN(8))
		src := build(t, r, a)
		f := src.Freeze()
		OrAll(src) // clear the source after taking the snapshot
		buf, err := AppendSorted([]byte{7}, b)
		if err != nil {
			t.Fatal(err)
		}
		original := slices.Clone(buf)
		g, err := OpenFrozen(buf[1:])
		if err != nil {
			t.Fatal(err)
		}
		checkFrozen(t, f, a)
		checkFrozen(t, g, b)
		checkFrozenPair(t, f, g, a, b)
		if !bytes.Equal(buf, original) {
			t.Fatal("wrote to opened bytes")
		}
	})
}

func checkFrozen(t *testing.T, f Frozen, a []uint32) {
	t.Helper()
	if f.Count() != uint64(len(a)) || !slices.Equal(slices.Collect(f.All()), a) {
		t.Fatal("wrong values")
	}
	c := f.Cursor()
	buf := make([]uint32, len(a)+1)
	if n := c.Fill(buf); n != len(a) || !slices.Equal(buf[:n], a) {
		t.Fatal("wrong cursor")
	}
	if v, ok := f.Select(uint64(len(a))); v != 0 || ok {
		t.Fatal("selected past the end")
	}
	probe := func(v uint32) {
		t.Helper()
		i, ok := slices.BinarySearch(a, v)
		if f.Contains(v) != ok || f.Rank(v) != uint64(i) {
			t.Fatalf("probe %d: got %t, %d, want %t, %d", v, f.Contains(v), f.Rank(v), ok, i)
		}
	}
	for _, v := range []uint32{0, 1, 511, 512, 65535, 65536, 1 << 31, 1<<32 - 1} {
		probe(v)
	}
	for i := 0; i < len(a); i += 1 + len(a)/257 {
		v := a[i]
		probe(v)
		probe(v - 1)
		probe(v + 1)
		if got, ok := f.Select(uint64(i)); !ok || got != v {
			t.Fatalf("Select(%d) = %d,%t, want %d", i, got, ok, v)
		}
	}
}

func checkFrozenPair(t *testing.T, f, g Frozen, a, b []uint32) {
	t.Helper()
	both := combineSorted(a, b, func(x, y bool) bool { return x && y })
	either := combineSorted(a, b, func(x, y bool) bool { return x || y })
	if f.AndCount(g) != uint64(len(both)) || g.AndCount(f) != uint64(len(both)) ||
		f.Intersects(g) != (len(both) != 0) || g.Intersects(f) != (len(both) != 0) {
		t.Fatal("wrong intersection")
	}
	var dst Bitmap
	check(t, "And", f.And(&dst, g), both)
	check(t, "Or", f.Or(nil, g), either)
	check(t, "Or reused", g.Or(&dst, f), either)
	check(t, "And new", g.And(nil, f), both)
	data, err := dst.AppendBinary(nil)
	if err != nil {
		t.Fatal(err)
	}
	round, err := Open(data)
	if err != nil {
		t.Fatal(err)
	}
	check(t, "portable union", round, either)
}

func TestFrozenEdges(t *testing.T) {
	var zero Frozen
	checkFrozen(t, zero, nil)
	if zero.MemSize() == 0 || Of(7).Freeze().MemSize() <= zero.MemSize() {
		t.Fatal("missing size")
	}
	var one []uint32
	for i := range 1024 {
		one = append(one, uint32(17*i))
	}
	f := Of(one...).Freeze()
	checkFrozenPair(t, f, zero, one, nil)
	checkFrozenPair(t, zero, zero, nil, nil)
	checkFrozenPair(t, f, Of(17).Freeze(), one, []uint32{17})
	if f.index == nil || len(f.index.masks) != 1 || f.MemSize() < bitsBytes {
		t.Fatal("missing bitset")
	}
	// Empty groups before, between and after the values repeat the same rank.
	var ids []uint32
	for i := range 6000 {
		ids = append(ids, uint32(2048+2*i+12000*(i/3000)))
	}
	ids = append(ids, 1<<32-1)
	ix := Of(ids...).Freeze()
	for i, v := range ids {
		if got, ok := ix.Select(uint64(i)); !ok || got != v || ix.Rank(v) != uint64(i) {
			t.Fatalf("position %d of %d", i, v)
		}
	}
	checkFrozen(t, ix, ids)
	// A portable bitset can include every value. The last rank + 1 needs 17 bits.
	full := make([]uint64, bitsWords)
	for i := range full {
		full[i] = ^uint64(0)
	}
	dense := FromWords(full)
	data := make([]byte, 16+bitsBytes)
	le.PutUint32(data, cookiePlain)
	le.PutUint32(data[4:], 1)
	le.PutUint16(data[10:], 65535)
	le.PutUint32(data[12:], 16)
	for i := 16; i < len(data); i++ {
		data[i] = 255
	}
	all, err := OpenFrozen(data)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := all.Select(65535); !ok || v != 65535 || all.Count() != dense.Count() {
		t.Fatal("full bitset")
	}
	everything := FromRange(0, 1<<32).Freeze()
	if v, ok := everything.Select(1<<32 - 1); !ok || v != 1<<32-1 || everything.Count() != 1<<32 ||
		everything.Rank(v) != 1<<32-1 || everything.AndCount(everything) != 1<<32 {
		t.Fatal("full universe")
	}
}

func TestFrozenSnapshot(t *testing.T) {
	data, err := Of(2, 4, 8).AppendBinary(nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Open(data)
	if err != nil {
		t.Fatal(err)
	}
	f := b.Freeze()
	clear(data)
	checkFrozen(t, f, []uint32{2, 4, 8})
	if bad, err := OpenFrozen(data); !errors.Is(err, ErrFormat) || bad.Count() != 0 {
		t.Fatal("invalid data accepted")
	}
}

func TestFrozenShared(t *testing.T) {
	var d Builder
	for i := range 512 {
		d.AddRange(uint64(100*i), uint64(100*i+10))
	}
	a := d.Bitmap(nil)
	f := a.Freeze()
	if f.index == nil || len(f.index.masks) != 1 || len(f.index.ranks) != 1 {
		t.Fatal("expected mask for runs")
	}
	checkFrozen(t, f, slices.Collect(a.All()))
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			var dst Bitmap
			for i := range 32 {
				if !f.Contains(uint32(i*100)) || f.AndCount(f) != 5120 || !f.Intersects(f) || !f.And(&dst, f).Equal(a) {
					t.Error("changed view")
				}
			}
		})
	}
	group.Wait()
}

func TestFrozenBitmap(t *testing.T) {
	var dst Bitmap
	for _, b := range []*Bitmap{Of(1, 2, 3, 4, 5), FromRange(5, 1<<20), new(Bitmap)} {
		data, err := b.AppendBinary(nil)
		if err != nil {
			t.Fatal(err)
		}
		original := slices.Clone(data)
		opened, err := OpenFrozen(data)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range []Frozen{opened, b.Freeze()} {
			saved := f.Bitmap(nil)
			if f.Bitmap(&dst) != &dst || !dst.Equal(b) || !saved.Equal(b) {
				t.Fatal("view differs")
			}
			if dst.mem.chunk != f.base.mem.chunk || !dst.mem.opened {
				t.Fatal("payload not borrowed")
			}
			Or(&dst, b, Of(65535))
			if err := dst.UnmarshalBinary(data); err != nil {
				t.Fatal(err)
			}
			And(&dst, &dst, Of(2))
			if !saved.Equal(b) || !f.Bitmap(nil).Equal(b) || !bytes.Equal(data, original) {
				t.Fatal("changed frozen data")
			}
		}
	}
}

// The ends of the span, rather than its location in the block, decide whether
// to add a mask. Neither a short nor a scattered array should get one.
func TestFrozenMasks(t *testing.T) {
	for _, test := range []struct {
		count, step int
		want        bool
	}{{1023, 16, false}, {1024, 32, true}, {1024, 33, false}, {2048, 32, true}} {
		values := make([]uint32, test.count)
		for i := range values {
			values[i] = 1<<32 - 1 - uint32(i*test.step)
		}
		b := Of(values...)
		f := b.Freeze()
		if f.hasMasks() != test.want {
			t.Fatalf("count %d, step %d: mask %t", test.count, test.step, f.hasMasks())
		}
		if !f.Contains(1<<32-1) || f.Contains(1<<32-2) || f.Contains(0) {
			t.Fatal("contains at an edge")
		}
		// Force the original to overwrite its index and its data.
		Or(b, Of(1), Of(42))
		slices.Reverse(values)
		checkFrozen(t, f, values)
	}
}

// Include preparing the indexes separately from the queries that use them.
func BenchmarkFrozen(b *testing.B) {
	for _, test := range []struct {
		name        string
		count, step int
	}{
		{"small", 32, 101},
		{"array", 2048, 10},
		{"bitset", 8192, 4},
		{"many_keys", 1024, 1 << 16},
	} {
		b.Run(test.name, func(b *testing.B) {
			var x, y []uint32
			for i := range test.count {
				x = append(x, uint32(i*test.step))
				y = append(y, uint32(i*test.step+1))
			}
			y[len(y)-1] = x[len(x)-1] // a single match at the end
			open := func(values []uint32) ([]byte, *Bitmap, Frozen) {
				data, err := AppendSorted(nil, values)
				if err != nil {
					b.Fatal(err)
				}
				a, err := Open(data)
				if err != nil {
					b.Fatal(err)
				}
				f, err := OpenFrozen(data)
				if err != nil {
					b.Fatal(err)
				}
				return data, a, f
			}
			data, a, f := open(x)
			_, other, g := open(y)
			r := random(1)
			var probe [1024]uint32
			for i := range probe {
				probe[i] = uint32(r.IntN(test.step * test.count))
			}
			for _, op := range []struct {
				name             string
				ordinary, frozen func(int)
			}{
				{"Open", func(int) {
					if _, err := Open(data); err != nil {
						b.Fatal(err)
					}
				}, func(int) {
					if _, err := OpenFrozen(data); err != nil {
						b.Fatal(err)
					}
				}},
				{"Contains", func(i int) { a.Contains(probe[i]) }, func(i int) { f.Contains(probe[i]) }},
				{"AndCount", func(int) { AndCount(a, other) }, func(int) { f.AndCount(g) }},
				{"Intersects", func(int) { Intersects(a, other) }, func(int) { f.Intersects(g) }},
				{"Rank", func(i int) { a.Rank(probe[i]) }, func(i int) { f.Rank(probe[i]) }},
				{"Select", func(i int) { a.Select(uint64(probe[i]) % uint64(test.count)) }, func(i int) { f.Select(uint64(probe[i]) % uint64(test.count)) }},
			} {
				run := func(name string, fn func(int)) {
					b.Run(op.name+"/"+name, func(b *testing.B) {
						i := 0
						for b.Loop() {
							fn(i)
							i = (i + 1) % len(probe)
						}
					})
				}
				run("Bitmap", op.ordinary)
				run("Frozen", op.frozen)
			}
		})
	}
}
