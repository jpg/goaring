// SPDX-License-Identifier: Apache-2.0

package goaring

import (
	"bytes"
	"slices"
	"testing"
)

func checkPage(t testing.TB, a, b *Bitmap, want []uint32, skip uint64, size int) {
	t.Helper()
	off := int(min(uint64(len(want)), skip))
	page := want[off:min(len(want), off+size)]
	for _, exact := range []bool{false, true} {
		buf := make([]uint32, size+2)
		buf[0], buf[size+1] = 41, 42
		dst := buf[1 : size+1]
		// Leave every slot different from the answer, even for the value 0.
		for i, v := range page {
			dst[i] = ^v
		}
		var n int
		if exact {
			var total uint64
			n, total = AndPageWithCount(dst, a, b, skip)
			if total != uint64(len(want)) {
				t.Fatalf("skip %d, size %d: total %d, want %d", skip, size, total, len(want))
			}
		} else {
			n = AndPage(dst, a, b, skip)
		}
		if n != len(page) || !slices.Equal(dst[:n], page) || buf[0] != 41 || buf[size+1] != 42 {
			t.Fatalf("skip %d, size %d, exact %t: wrote %d in %v, want %v", skip, size, exact, n, buf, page)
		}
	}
}

func openedPage(t testing.TB, b *Bitmap) (*Bitmap, []byte) {
	data, err := b.AppendBinary([]byte{1})
	if err != nil {
		t.Fatal(err)
	}
	opened, err := Open(data[1:])
	if err != nil {
		t.Fatal(err)
	}
	return opened, data
}

func TestAndPageRandom(t *testing.T) {
	eachSeed(t, rounds(120), func(t *testing.T, seed uint64) {
		r := random(seed)
		x, y := randomValues(r, 5), randomValues(r, 5)
		a, b := build(t, r, x), build(t, r, y)
		want := combineSorted(x, y, func(p, q bool) bool { return p && q })
		openedA, dataA := openedPage(t, a)
		openedB, dataB := openedPage(t, b)
		if a.Count() != uint64(len(x)) || b.Count() != uint64(len(y)) ||
			openedA.Count() != a.Count() || openedB.Count() != b.Count() {
			t.Fatalf("seed %d: incorrect cardinality", seed)
		}
		originalA, originalB := bytes.Clone(dataA), bytes.Clone(dataB)
		for _, pair := range [][2]*Bitmap{{a, b}, {openedB, openedA}, {openedA, b}} {
			l, h := pair[0], pair[1]
			if AndCount(l, h) != uint64(len(want)) {
				t.Fatalf("seed %d: incorrect intersection count", seed)
			}
			for _, skip := range []uint64{0, 1, 20, 64, 65, uint64(len(want) / 2), uint64(len(want)), ^uint64(0)} {
				checkPage(t, l, h, want, skip, 0)
				checkPage(t, l, h, want, skip, 1+r.IntN(100))
			}
		}
		if !bytes.Equal(originalA, dataA) || !bytes.Equal(originalB, dataB) {
			t.Fatal("changed input")
		}
	})
}

func TestAndPage(t *testing.T) {
	for _, shape := range pageShapes {
		t.Run(shape, func(t *testing.T) {
			a, b := pagePair(shape, 4)
			var want []uint32
			for v := range a.All() {
				if b.Contains(v) {
					want = append(want, v)
				}
			}
			if AndCount(a, b) != uint64(len(want)) || AndCount(a, a) != a.Count() {
				t.Fatal("count mismatch")
			}
			for _, skip := range []uint64{0, 1, 20, 64, 65, 4095, 32768, 65535, uint64(len(want) / 2), uint64(len(want)), 1 << 32, ^uint64(0)} {
				for _, size := range []int{0, 1, 20, 129} {
					checkPage(t, a, b, want, skip, size)
				}
			}
		})
	}
}

func TestAndPageEdges(t *testing.T) {
	a, b := FromRange(0, 1<<32), FromRange(0, 1<<32)
	const last = ^uint32(0)
	var out [3]uint32
	if n := AndPage(out[:], a, b, 1<<32-2); n != 2 || out[0] != last-1 || out[1] != last {
		t.Fatalf("last page: %v %d", out, n)
	}
	clear(out[:])
	if n, total := AndPageWithCount(out[:], a, b, 1<<32-2); total != 1<<32 || n != 2 || out[0] != last-1 || out[1] != last {
		t.Fatalf("last page: %v %d of %d", out, n, total)
	}
	if AndCount(a, a) != 1<<32 || AndCount(a, b) != 1<<32 {
		t.Fatal("full intersection")
	}
	checkPage(t, new(Bitmap), b, nil, 0, 12)
	checkPage(t, Of(0, last), Of(1, last), []uint32{last}, 0, 1)
	checkPage(t, Of(1, 3, 5), Of(2, 3), []uint32{3}, 0, 1)
	checkPage(t, Of(2, 3), Of(0, 1), nil, 0, 10)
	x := Of(0, 2, 65536, last)
	checkPage(t, x, x, []uint32{0, 2, 65536, last}, 2, 2)
	// A skewed suffix remains after the first key fills the page.
	for _, pair := range [][2]*Bitmap{{x, a}, {a, x}} {
		checkPage(t, pair[0], pair[1], []uint32{0, 2, 65536, last}, 0, 1)
		checkPage(t, pair[0], pair[1], []uint32{0, 2, 65536, last}, 1, 1)
	}
}

var pageShapes = []string{"tiny", "dense", "sparse", "runs", "mixed", "late", "empty", "scattered", "apart"}

func pagePair(shape string, blocks int) (*Bitmap, *Bitmap) {
	switch shape {
	case "runs":
		return FromRange(1, uint64(blocks)<<16), FromRange(10, uint64(blocks)<<16-1)
	case "sparse":
		var x, y []uint32
		for i := uint32(0); i < uint32(blocks)<<16; i += 64 {
			x = append(x, i)
			y = append(y, i+((i>>6)&15))
		}
		return Of(x...), Of(y...)
	case "tiny":
		return Of(1, 3, 4, 8, 15), Of(2, 3, 4, 8, 16)
	case "apart":
		var x, y []uint32
		for i := uint32(0); i < 4096; i++ {
			x = append(x, i<<16)
			y = append(y, (8192+i)<<16)
		}
		return Of(x...), Of(y...)
	case "scattered":
		var x, y []uint32
		for i := uint32(0); i < 4096; i++ {
			x = append(x, i<<16|i)
			y = append(y, i<<16|i, i<<16|(i+1))
		}
		return Of(x...), Of(y...)
	}
	r := random(12)
	x, y := make([]uint64, blocks*bitsWords), make([]uint64, blocks*bitsWords)
	for i := range x {
		x[i], y[i] = r.Uint64(), r.Uint64()
		switch shape {
		case "empty":
			y[i] = ^x[i]
		case "late":
			if i < (blocks-1)*bitsWords {
				y[i] = ^x[i]
			}
		case "mixed":
			switch i / bitsWords % 4 {
			case 0:
				x[i] = 1 << (i % 64)
			case 1:
				y[i] = ^uint64(0)
			case 2:
				x[i], y[i] = 0, 0
				if i%16 < 8 {
					x[i] = ^uint64(0)
				}
				if i%16 >= 6 {
					y[i] = ^uint64(0)
				}
			}
		}
	}
	return FromWords(x), FromWords(y)
}

func BenchmarkAndPage(b *testing.B) {
	for _, shape := range pageShapes {
		x, y := pagePair(shape, 64)
		var page [20]uint32
		b.Run(shape, func(b *testing.B) {
			b.Run("Count", func(b *testing.B) {
				for b.Loop() {
					x.Count()
				}
			})
			b.Run("AndCount", func(b *testing.B) {
				for b.Loop() {
					AndCount(x, y)
				}
			})
			b.Run("AndFill", func(b *testing.B) {
				tmp := And(nil, x, y)
				for b.Loop() {
					c := And(tmp, x, y).Cursor()
					c.Fill(page[:])
				}
			})
			b.Run("Filter", func(b *testing.B) {
				for b.Loop() {
					n := 0
					for v := range x.All() {
						if y.Contains(v) {
							page[n] = v
							n++
							if n == len(page) {
								break
							}
						}
					}
				}
			})
			b.Run("Page", func(b *testing.B) {
				for b.Loop() {
					AndPage(page[:], x, y, 0)
				}
			})
			b.Run("AndFillCount", func(b *testing.B) {
				tmp := And(nil, x, y)
				for b.Loop() {
					And(tmp, x, y).Count()
					c := tmp.Cursor()
					c.Fill(page[:])
				}
			})
			b.Run("CountFilter", func(b *testing.B) {
				for b.Loop() {
					total := AndCount(x, y)
					if total == 0 {
						continue
					}
					n := 0
					for v := range x.All() {
						if y.Contains(v) {
							page[n] = v
							n++
							if n == len(page) || uint64(n) == total {
								break
							}
						}
					}
				}
			})
			b.Run("PageWithCount", func(b *testing.B) {
				for b.Loop() {
					AndPageWithCount(page[:], x, y, 0)
				}
			})
			b.Run("Offset", func(b *testing.B) {
				for b.Loop() {
					AndPage(page[:], x, y, 32768)
				}
			})
		})
	}
}
