// SPDX-License-Identifier: Apache-2.0

//go:build linux

package main

import (
	"bytes"
	"slices"
	"time"

	"github.com/RoaringBitmap/roaring/v2"
)

func roaringDigest(b *roaring.Bitmap) uint64 {
	switch answer {
	case noAnswer:
		return 0
	case countAnswer:
		return b.GetCardinality()
	}
	sum := b.GetCardinality()
	b.Iterate(func(v uint32) bool {
		sum = digest(sum, v)
		return true
	})
	return sum
}

func roaringTests(in *input) []test {
	type bitmap = roaring.Bitmap
	sets := make([]*bitmap, len(in.encoded))
	for i, data := range in.encoded {
		sets[i] = roaring.New()
		must(sets[i].UnmarshalBinary(data))
	}

	made := func(op func(a, b *bitmap) *bitmap) func() uint64 {
		return func() (sum uint64) {
			for i := range len(sets) - 1 {
				sum = mix(sum, roaringDigest(op(sets[i], sets[i+1])))
			}
			return sum
		}
	}
	// In place, on a copy that is not timed.
	reused := func(op func(a, b *bitmap)) func() uint64 {
		return func() (sum uint64) {
			for i := range len(sets) - 1 {
				a := sets[i].Clone()
				start := time.Now()
				op(a, sets[i+1])
				measured += time.Since(start)
				sum = mix(sum, roaringDigest(a))
			}
			return sum
		}
	}
	union := func(op func(...*bitmap) *bitmap) func() uint64 {
		return func() uint64 { return roaringDigest(op(sets...)) }
	}
	build := func(ids [][]uint32, from func([]uint32) *bitmap) func() uint64 {
		return func() (sum uint64) {
			for _, values := range ids {
				sum = mix(sum, roaringDigest(from(values)))
			}
			return sum
		}
	}
	ofValues := func(values []uint32) *bitmap { return roaring.BitmapOf(values...) }
	sortFirst := func(values []uint32) *bitmap {
		values = slices.Clone(values)
		slices.Sort(values)
		return roaring.BitmapOf(values...)
	}
	// Reads every encoded set, and checks it with everything there is.
	read := func(from func(*bitmap, []byte) error) func() uint64 {
		return func() (sum uint64) {
			for _, data := range in.encoded {
				b := roaring.New()
				must(from(b, data))
				sum = mix(sum, roaringDigest(b))
			}
			return sum
		}
	}
	longest := uint64(0)
	for _, b := range sets {
		longest = max(longest, b.GetCardinality())
	}
	all := make([]uint32, longest)

	return []test{
		{"new", "and", "And", made(roaring.And)},
		{"new", "or", "Or", made(roaring.Or)},
		{"new", "xor", "Xor", made(roaring.Xor)},
		{"new", "andnot", "AndNot", made(roaring.AndNot)},
		{"reuse", "and", "a.And", reused((*bitmap).And)},
		{"reuse", "or", "a.Or", reused((*bitmap).Or)},
		{"reuse", "xor", "a.Xor", reused((*bitmap).Xor)},
		{"reuse", "andnot", "a.AndNot", reused((*bitmap).AndNot)},
		{"reuse", "write", "WriteTo", rewritten(func(data []byte, i int) []byte {
			w := bytes.NewBuffer(data)
			_, err := sets[i].WriteTo(w)
			must(err)
			return w.Bytes()
		}, len(sets))},
		{"new", "count", "AndCardinality", func() (sum uint64) {
			for i := range len(sets) - 1 {
				sum = mix(sum, sets[i].AndCardinality(sets[i+1]))
			}
			return sum
		}},
		{"new", "pairs", "And+Or+AndCardinality", func() (sum uint64) {
			for i := 0; i < len(in.pairs); i += 2 {
				a, b := sets[in.pairs[i]], sets[in.pairs[i+1]]
				sum = mix(sum, roaringDigest(roaring.And(a, b)))
				sum = mix(sum, roaringDigest(roaring.Or(a, b)))
				sum = mix(sum, a.AndCardinality(b))
			}
			return sum
		}},
		{"new", "union-of-all", "FastOr", union(roaring.FastOr)},
		{"new", "union-of-all", "HeapOr", union(roaring.HeapOr)},
		{"new", "intersection-of-many", "FastAnd", func() (sum uint64) {
			for i := 0; i+groupSize <= len(sets); i += groupSize {
				sum = mix(sum, roaringDigest(roaring.FastAnd(sets[i:i+groupSize]...)))
			}
			return sum
		}},
		// FastAnd's documentation advises to put a tiny bitmap first.
		{"new", "intersection-of-many", "FastAnd,smallest-first", func() (sum uint64) {
			for i := 0; i+groupSize <= len(sets); i += groupSize {
				group := [groupSize]*bitmap(sets[i : i+groupSize])
				first, least := 0, group[0].GetCardinality()
				for j, b := range group[1:] {
					if n := b.GetCardinality(); n < least {
						first, least = j+1, n
					}
				}
				group[0], group[first] = group[first], group[0]
				sum = mix(sum, roaringDigest(roaring.FastAnd(group[:]...)))
			}
			return sum
		}},
		{"new", "iterate", "ManyIterator.NextMany", func() (sum uint64) {
			var buf [batch]uint32
			for _, b := range sets {
				it := b.ManyIterator()
				for n := it.NextMany(buf[:]); n > 0; n = it.NextMany(buf[:]) {
					sum = digestBatch(sum, buf[:n])
				}
			}
			return sum
		}},
		{"new", "iterate", "ToExistingArray", func() (sum uint64) {
			for _, b := range sets {
				values := all[:b.GetCardinality()]
				b.ToExistingArray(&values)
				sum = digestBatch(sum, values)
			}
			return sum
		}},
		{"new", "skip-ahead", "AdvanceIfNeeded+PeekNext", func() (sum uint64) {
			for i, b := range sets {
				it := b.Iterator()
				if !it.HasNext() {
					continue
				}
				at := it.PeekNext()
				for _, v := range in.targets[i] {
					if at < v {
						it.AdvanceIfNeeded(v)
						if !it.HasNext() {
							break
						}
						at = it.PeekNext()
					}
					sum += uint64(at)
				}
			}
			return sum
		}},
		{"new", "lookup", "Contains", func() (hits uint64) {
			for _, b := range sets {
				for _, v := range in.quarters {
					if b.Contains(v) {
						hits++
					}
				}
			}
			return hits
		}},
		{"new", "random-lookup", "Contains", func() (hits uint64) {
			for i, b := range sets {
				for _, v := range in.probes[i] {
					if b.Contains(v) {
						hits++
					}
				}
			}
			return hits
		}},
		{"new", "build-sorted", "BitmapOf", build(in.sorted, ofValues)},
		{"new", "build-shuffled", "BitmapOf", build(in.shuffled, ofValues)},
		{"new", "build-shuffled", "slices.Sort+BitmapOf", build(in.shuffled, sortFirst)},
		{"new", "write", "ToBytes", func() (sum uint64) {
			for _, b := range sets {
				data, err := b.ToBytes()
				must(err)
				sum = mix(sum, digestBytes(data))
			}
			return sum
		}},
		{"new", "write", "WriteTo", func() (sum uint64) {
			for _, b := range sets {
				w := bytes.NewBuffer(make([]byte, 0, b.GetSerializedSizeInBytes()))
				_, err := b.WriteTo(w)
				must(err)
				sum = mix(sum, digestBytes(w.Bytes()))
			}
			return sum
		}},
		{"new", "load", "ReadFrom+Validate", read(func(b *bitmap, data []byte) error {
			_, err := b.ReadFrom(bytes.NewReader(data))
			must(err)
			return b.Validate()
		})},
		{"new", "load", "FromBuffer+Validate+CloneCopyOnWriteContainers", read(func(b *bitmap, data []byte) error {
			_, err := b.FromBuffer(data)
			must(err)
			err = b.Validate()
			b.CloneCopyOnWriteContainers()
			return err
		})},
		{"new", "open", "FromBuffer+Validate", read(func(b *bitmap, data []byte) error {
			_, err := b.FromBuffer(data)
			must(err)
			return b.Validate()
		})},
		{"new", "open", "FromUnsafeBytes+Validate", read(func(b *bitmap, data []byte) error {
			_, err := b.FromUnsafeBytes(data)
			must(err)
			return b.Validate()
		})},
	}
}
