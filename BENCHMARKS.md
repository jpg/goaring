# Benchmarks

Speeds of Goaring, [CRoaring](https://github.com/RoaringBitmap/CRoaring) 5.7.1 (C),
[roaring-rs](https://github.com/RoaringBitmap/roaring-rs) 0.12.0 (Rust) and
[the legacy Go library](https://github.com/RoaringBitmap/roaring) 2.36.0, on one core.

CRoaring is 1.00 everywhere, and 2.00 is twice as fast. Each figure is a geometric mean
over the data sets. For new results the Go libraries run with the garbage collector on. For
reused memory it only runs between the passes that are timed, because most of the garbage is the
copies that the legacy library needs first, which are not timed.

These are from GitHub's runners, on 2026-12-27, a little before version 1.0. GitHub picks the
processor, and five runs met four of them. The averages over the 12 real data sets:

| Processor | Goaring, new results | Goaring, reused memory | Legacy Go, new results | Legacy Go, reused memory |
|---|--:|--:|--:|--:|
| ARM Neoverse V3 | 1.30 | 1.22 | 0.43 | 0.31 |
| ARM Neoverse N2 | 1.22 | 1.14 | 0.44 | 0.34 |
| AMD EPYC 9V45 | 1.18 | 1.14 | 0.36 | 0.29 |
| AMD EPYC 7763 | 1.13 | 1.11 | 0.38 | 0.30 |

Each row is the first run on that processor, and later ones were within 0.02. The EPYC 7763 has no
AVX-512. The tables below are from the Neoverse N2 (ARM) and the EPYC 9V45 (x86).
[Every row](internal/compare/leaderboard/results) of these four runs is in the repository.

Compare figures within a processor, not between them. Half of Goaring's races vary by 2% or less
from round to round on ARM and 7% on this x86, and one in ten by more than 7% and 20%.

The [rules](internal/compare/leaderboard/RULES.md) end with a log of every change to them, and
[the calls](internal/compare/leaderboard/CALLS.md) are listed for each library. To repeat it,
run `internal/compare/leaderboard/run.sh` on Linux. It needs Go, Rust, a C compiler and 1 GB of
disk, and takes about 20 minutes.

## New results, 12 real data sets

| Test | ARM: Goaring | roaring-rs | Legacy Go | x86: Goaring | roaring-rs | Legacy Go |
|---|--:|--:|--:|--:|--:|--:|
| and | 1.03 | 0.91 | 0.59 | 0.85 | 0.79 | 0.38 |
| or | 0.97 | 0.82 | 0.42 | 0.87 | 0.65 | 0.34 |
| xor | 0.97 | 0.58 | 0.13 | 0.90 | 0.50 | 0.15 |
| andnot | 0.98 | 0.84 | 0.26 | 0.89 | 0.74 | 0.23 |
| count | 1.03 | 0.51 | 0.66 | 0.95 | 0.55 | 0.44 |
| pairs | 1.12 | 0.97 | 0.53 | 0.85 | 0.76 | 0.28 |
| union-of-all | 1.26 | 0.16 | 0.40 | 1.51 | 0.15 | 0.40 |
| intersection-of-many | 1.06 | 1.20 | 0.56 | 0.76 | 0.85 | 0.32 |
| iterate | 1.77 | 0.77 | 0.53 | 1.48 | 0.57 | 0.40 |
| skip-ahead | 1.22 | 1.28 | 0.83 | 1.09 | 1.01 | 0.72 |
| lookup | 0.72 | 1.42 | 0.60 | 0.64 | 0.94 | 0.60 |
| random-lookup | 1.00 | 1.15 | 0.66 | 1.18 | 1.81 | 0.69 |
| build-sorted | 5.84 | 0.90 | 0.52 | 7.51 | 1.21 | 0.49 |
| build-shuffled | 4.91 | 2.14 | 0.82 | 6.13 | 2.51 | 0.71 |
| write | 0.47 | 0.63 | 0.18 | 0.43 | 0.64 | 0.15 |
| load | 1.21 | 0.83 | 0.34 | 1.33 | 0.84 | 0.30 |
| open | 0.84 | 0.38 | 0.25 | 1.00 | 0.39 | 0.23 |

Goaring is behind CRoaring at `write`, which here includes allocating the bytes, at
`lookup`, and on this x86 by 10 to 24% at most set operations when the result is new. On ARM
those are level or better. It is well ahead at building sets.

## Reused memory, 12 real data sets

| Test | ARM: Goaring | roaring-rs | Legacy Go | x86: Goaring | roaring-rs | Legacy Go |
|---|--:|--:|--:|--:|--:|--:|
| and | 1.79 | 1.04 | 1.07 | 1.68 | 1.01 | 0.79 |
| or | 1.29 | 0.63 | 0.60 | 1.26 | 0.50 | 0.49 |
| xor | 1.19 | 0.47 | 0.11 | 1.17 | 0.41 | 0.10 |
| andnot | 0.76 | 0.68 | 0.23 | 0.86 | 0.69 | 0.24 |
| write | 0.91 | 0.62 | 0.28 | 0.88 | 0.64 | 0.23 |

Goaring is behind CRoaring at `andnot` and `write` here.

## Kinds of data

"Unseen" is an index of the words in Go's source code, which was never used for tuning.
"Shuffled" and "Spread" are the real sets with their IDs mixed up, or spread over all of
the 32-bit range.

| Data | ARM: Goaring | roaring-rs | Legacy Go | x86: Goaring | roaring-rs | Legacy Go |
|---|--:|--:|--:|--:|--:|--:|
| New result, Real | 1.22 | 0.80 | 0.44 | 1.18 | 0.74 | 0.36 |
| New result, Unseen | 1.30 | 0.96 | 0.58 | 1.27 | 0.94 | 0.49 |
| New result, Shuffled | 1.51 | 1.07 | 0.64 | 1.40 | 0.90 | 0.43 |
| New result, Spread | 2.36 | 0.98 | 0.56 | 2.38 | 0.95 | 0.59 |
| New result, Made up | 1.42 | 1.09 | 0.58 | 1.42 | 0.90 | 0.59 |
| Reused memory, Real | 1.14 | 0.66 | 0.34 | 1.14 | 0.62 | 0.29 |
| Reused memory, Unseen | 1.27 | 0.71 | 0.54 | 1.66 | 0.75 | 0.47 |
| Reused memory, Shuffled | 1.57 | 1.03 | 0.82 | 1.76 | 0.94 | 0.53 |
| Reused memory, Spread | 2.61 | 0.71 | 1.06 | 2.79 | 0.74 | 1.05 |
| Reused memory, Made up | 1.07 | 0.65 | 0.49 | 1.12 | 0.56 | 0.70 |

## As programs use it

`BenchmarkInPrograms` times what came up when Goaring took the place of the legacy Go library in
other programs: lists of IDs that are made, sent and read, rows that are looked up, sets that
change. The race above has other rules and does not count these. In one run on GitHub's ARM
runner (Neoverse N2), on 2026-12-28, Goaring was ahead at most of them, such as making a list (3.6 to
19 times as fast). It was behind at these, where 0.50 takes twice as long as the legacy library:

| Case | Goaring | Instead |
|---|--:|---|
| Count the containers of widely spread values with `goaring64.Of` | 0.27 of sorting | Sort them, and count |
| `OpenPrefix` and `Clone`, to keep a set | 0.43 to 1.60 | `Decode`: 0.88 to 1.59 |
| Add 2 or 10 values one by one | 0.70 and 0.55 | `Of`, if the values are at hand |
| Change one value of a `Builder`, then ask it `Intersects` | 0.65 to 10.4 | |
| Add 1,000 values to a set, and write it | 0.69 to 0.93 | |
| Look up every row, when all are in the set | 0.83 | `Cursor` or `Ranges` |

A `Builder` answers `Contains`, `Count`, `Intersects` and `AndCount`. Anything else needs a `Bitmap`,
and to make one after every single change is slow: 0.01 to 0.47. Make many changes first if you can.

To repeat it, run `go test -bench InPrograms .` in `internal/compare`.

## AWS Lambda

Goaring against the legacy Go library 2.34.0 (1.00) on the 12 real data sets: arm64, 1,769 MB,
go1.27.4, in December 2026, before version 1.0. Lambda picks the processor. The legacy library makes
a new result in both of the first two columns, so the second shows what reusing memory saves as well.

| Run | Processor | Set operations, new result | Goaring reusing memory | Intersection counts |
|---|---|--:|--:|--:|
| 1 | Graviton2 | 3.51 | 7.73 | 1.70 |
| 2 | Graviton2 | 3.85 | 8.14 | 1.71 |
| 3 | Graviton2 | 3.99 | 8.62 | 1.69 |
| 4 | Graviton3 | 3.53 | 9.63 | 1.41 |

The legacy library is faster in a few cases with very small sets: by 3% at most on Graviton2.
In the one run on Graviton3 Goaring took up to 1.6 times as long there.
