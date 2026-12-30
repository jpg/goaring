<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/goaring-logo-dark.svg">
    <img src="brand/goaring-logo-light.svg" alt="Goaring" height="96">
  </picture>
</h1>

[![Go Reference](https://pkg.go.dev/badge/github.com/jpg/goaring.svg)](https://pkg.go.dev/github.com/jpg/goaring)
[![Tests](https://github.com/jpg/goaring/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/jpg/goaring/actions/workflows/test.yml)

**Roaring bitmaps in Go, about 3 times as fast as [RoaringBitmap/roaring](https://github.com/RoaringBitmap/roaring).** Goaring is also ahead of
CRoaring, the C library, on average on every processor it was raced on, mostly because it builds
sets so quickly. [See the speeds](#speed).

A Roaring bitmap is a compressed set of whole numbers. Number your documents, users or rows,
keep a set for each thing you filter by, and a filter over millions of them is one call:

```go
red := goaring.Of(1, 2, 5, 8)
large := goaring.Of(2, 3, 5, 9)

both := goaring.And(nil, red, large)
fmt.Println(both.Count()) // 2
for v := range both.All() {
	fmt.Println(v) // 2, then 5
}

fmt.Println(goaring.OrCount(red, large)) // 6, and no set is built
```

```sh
go get github.com/jpg/goaring
```

It needs Go 1.25 or later, and nothing else.
[Tutorial](https://goaring.com/goaring/tutorial/) ·
[How-to guides](https://goaring.com/goaring/how-to/) ·
[Reference](https://pkg.go.dev/github.com/jpg/goaring) ·
[What is a Roaring bitmap?](https://goaring.com/what-is-a-roaring-bitmap/)

## Why Goaring

- **It is fast on ARM and x86-64.** The busiest loops are in NEON, AVX2 and AVX-512 assembly,
  picked for your processor when the program starts. Everything also has a plain Go version, so it
  runs wherever Go does.
- **You decide where results go.** The destination comes first, much as with `append`, so one
  function covers a new set, reused memory and a change in place.
- **Sets are safe to share.** An operation only writes to its destination. Any number of goroutines
  can read a set without locks, as long as none uses it as one.
- **Files open in place.** `Open` checks the format, then reads the values where they lie. A set in
  a memory-mapped file only needs memory for an index, of about 14 bytes for each block of 65,536
  values that has any. Data that is not a valid set gives an error, never a crash.
- **It shares its files with other languages.** Goaring reads and writes the
  [portable Roaring format](https://github.com/RoaringBitmap/RoaringFormatSpec) of the C, Java, Rust
  and other Go libraries.
- **32 or 64 bits.** `goaring` holds values from 0 to 4,294,967,295. For larger ones
  [`goaring64`](https://pkg.go.dev/github.com/jpg/goaring/goaring64) has the same design. If your IDs
  are of type `int`, check that they fit before you convert them.

It runs in production, inside the search of [Cerulean](https://ceruleanjobs.com), the job board for
luxury professionals. [Goardex](https://goaring.com/goardex/), the search library built on it, does
the searching there.

## Speed

Averages over 12 real data sets of 32-bit values, on one core, with version 1.0.0.
CRoaring, the C library, is 1.00, and higher is faster. [RoaringBitmap/roaring](https://github.com/RoaringBitmap/roaring) is the Go library that most programs use.

| New results on | Goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
| --- | --: | --: | --: | --: |
| ARM Neoverse V3 | **1.31** | 1.00 | 0.78 | 0.44 |
| ARM Neoverse N2 | **1.20** | 1.00 | 0.80 | 0.42 |
| AMD EPYC 9V74 | **1.22** | 1.00 | 0.76 | 0.38 |
| AMD EPYC 9V45 | **1.20** | 1.00 | 0.75 | 0.37 |
| Intel Xeon 8573C | **1.20** | 1.00 | 0.78 | 0.39 |
| Intel Xeon 6975P-C | **1.18** | 1.00 | 0.75 | 0.40 |
| AMD EPYC 7763 | **1.15** | 1.00 | 0.78 | 0.39 |
| Intel Xeon 8370C | **1.07** | 1.00 | 0.78 | 0.37 |

- **It beats RoaringBitmap/roaring in every one of the 22 tests**, on all eight processors.
- **It builds a set from sorted values 5.8 to 8.9 times as fast as CRoaring.** That is most of its
  lead. Without the two building tests it is between 2% behind and 7% ahead on ARM, and 2 to 14%
  behind on x86-64.
- **Reusing memory pays.** Intersections then run 1.6 to 1.8 times as fast as CRoaring's. The average
  with reused memory is 1.01 to 1.22, against 0.29 to 0.34 for RoaringBitmap/roaring.

CRoaring is ahead at writing, at looking up the same few values in every set, and on x86-64 at most
set operations that make a new set. On one of the two ARM processors it is a little ahead there too.

[BENCHMARKS.md](BENCHMARKS.md) has the tests, with the versions, the processors and how to repeat
them. The [rules](internal/compare/leaderboard/RULES.md) end with a log of every change to them, and
[every row](internal/compare/leaderboard/results) of these runs is in the repository.

## Use memory again

```go
hits := goaring.And(nil, red, large) // a new Bitmap

var tmp goaring.Bitmap
goaring.Or(&tmp, red, large)     // no allocation once tmp is large enough
goaring.AndNot(&tmp, &tmp, hits) // in place; hits is not changed
```

`Or`, `Xor`, `AndNot`, `AndAll`, `OrAll`, `Flip` and `Shift` take their destination in the same way.
If a number or a yes is all you need, `AndCount`, `Intersects` and their relatives build no set at
all.

Do not change a set while you loop over it, not even in the same goroutine. Finish the loop first, or
loop over a `Clone`.

## Change a set

A `Bitmap` changes only as a destination. To add and remove values, use a `Builder`:

```go
var d goaring.Builder
d.Add(7)
d.AddRange(100, 200) // 100 to 199
d.Remove(150)
set := d.Bitmap(nil) // later changes to d leave set alone
```

`NewBuilder(set)` starts from the values of a set. A `Builder` answers `Contains` and `Count` at any
time, and `Intersects` and `AndCount` with a `Bitmap`. If you have all the values, `Of` and
`FromSorted` are faster.

## Save and open

```go
data, _ := set.AppendBinary(nil) // the error is always nil
again, err := goaring.Open(data) // reads from data, which must not change
if err != nil {
	return err
}
fmt.Println(again.Equal(set)) // true
```

`OpenPrefix` reads one set and gives the bytes after it, for a file of many. `Decode` and `WriteTo`
work with streams. The format has no checksum. If you have to know that a file has changed, keep one
beside it.

## Query a set many times

The experimental `goaring.OpenFrozen(data)` checks the same portable bytes as `Open`. Keep them
unchanged while you use the set. For an independent snapshot of a `Bitmap`, use `set.Freeze()`.
Readers can share either kind of `Frozen` set.

`Frozen` caches the count and builds extra indexes for some sets. That can speed up `AndCount`,
`Intersects`, `Rank` and `Select` at the cost of memory and time up front. For a single pass, use
`Open`. Run `go test -run '^$' -bench BenchmarkFrozen -benchmem` to compare the two on your machine.

## Moving from RoaringBitmap/roaring

The portable files are the same, so there is nothing to convert. If you used RoaringBitmap/roaring's
`Freeze` to write a file, read it with that library and write it again with `WriteTo`. Goaring's
`Freeze` works entirely in memory. The calls map like this:

| RoaringBitmap/roaring | Goaring |
| --- | --- |
| `roaring.And(a, b)` | `goaring.And(nil, a, b)` |
| `a.And(b)` | `goaring.And(a, a, b)` |
| `a.AndCardinality(b)` | `goaring.AndCount(a, b)` |
| `roaring.FastOr(sets...)` | `goaring.OrAll(nil, sets...)` |
| `a.GetCardinality()` | `a.Count()` |
| `a.Add(v)`, `a.Remove(v)` | the same on a `Builder` |
| `a.Equals(b)` | `a.Equal(b)` |
| `a.ToArray()` | `slices.Collect(a.All())`, which is nil for an empty set |
| `a.Iterator()` | `a.All()`, or `a.Cursor()` to skip ahead |
| `a.FromBuffer(data)` | `goaring.Open(data)`, or `OpenPrefix` if anything follows the set |
| `a.OrFromBuffer(data)` | `tmp.Reopen(data)`, then `goaring.Or(a, a, &tmp)` |
| `a.Rank(v)`, which counts `v` too | `a.Rank(v)`, which counts only the values before `v` |
| `roaring64`: `a.AddRange(lo, hi)` | `AddSpan(lo, hi-1)` on a `goaring64.Builder`, if `lo < hi` |

`OrFromBuffer` becomes two calls, and the same two work for `And`, `Xor` and the rest:

```go
rest, err := tmp.Reopen(data) // rest is what follows the set
if err != nil {
	return err // tmp still has the set of the last time
}
goaring.Or(a, a, &tmp)
```

`tmp` is a `goaring.Bitmap` that you can use again for the next set, and `a` does not need the data
afterwards.

[The guide to moving over](https://goaring.com/goaring/how-to/from-roaring/) goes through it step by step.

## In other programs

We put Goaring into four programs that use RoaringBitmap/roaring. These are our own unofficial forks,
which the projects have not reviewed, so each is a change to read or try:

- [Milvus](https://github.com/jpg/milvus/tree/goaring), for the filters of its Go client
- [SeaweedFS](https://github.com/jpg/seaweedfs/tree/goaring), to read which rows of a table are deleted
- [iceberg-go](https://github.com/jpg/iceberg-go/tree/goaring), to keep the deleted rows
- [Zoekt](https://github.com/jpg/zoekt/tree/goaring), for its sets of repositories

[What got faster, and what got slower](https://goaring.com/forks/#goaring)

## When not to use it

- **One value changes, then you combine sets or loop over them, again and again.** A `Builder` changes
  fast and answers a few questions, but the rest needs a new `Bitmap` each time. RoaringBitmap/roaring
  changes its sets directly, and may suit you better.
- **All the values are below 65,536.** A plain bitset takes 8 KB at most, and is simpler.
- **The values are few and far apart.** One with no other within its block of 65,536 takes 10 bytes
  in a file, against 4 in a sorted slice.

## Versions

Goaring follows [semantic versioning](https://semver.org), and [CHANGELOG.md](CHANGELOG.md) says
what changed. The file format is the standard one, and every version reads the files of every other.
Two equal sets can have different bytes, even from the same version, so compare sets with `Equal`.

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md) says what a change needs, how the code is laid out and how to
test it. Please report a security problem in private, as [SECURITY.md](SECURITY.md) says.

## Thanks

Roaring bitmaps are the work of Daniel Lemire, Owen Kaser, Samy Chambi, Robert Godin and many
others. Their [papers and libraries](https://roaringbitmap.org) made this one possible.

Apache 2.0. See [LICENSE](LICENSE).
