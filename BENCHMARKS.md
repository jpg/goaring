# Benchmarks

Speeds of Goaring, [CRoaring](https://github.com/RoaringBitmap/CRoaring) 5.7.1 (C),
[roaring-rs](https://github.com/RoaringBitmap/roaring-rs) 0.12.0 (Rust) and
[RoaringBitmap/roaring](https://github.com/RoaringBitmap/roaring) 2.36.0, on one core.

CRoaring is 1.00 everywhere, and 2.00 is twice as fast. Each figure is a geometric mean
over the data sets. For new results the Go libraries run with the garbage collector on. For
reused memory it only runs between the passes that are timed, because most of the garbage is the
copies that RoaringBitmap/roaring needs first, which are not timed.

These are from version 1.0.0 on GitHub's runners, on 2026-12-29. GitHub picks the processor, and
nine runs on each of ARM and x86 met eight of them. The averages over the 12 real data sets:

| Processor | Goaring, new results | Goaring, reused memory | RoaringBitmap/roaring, new results | RoaringBitmap/roaring, reused memory |
|---|--:|--:|--:|--:|
| ARM Neoverse V3 | 1.31 | 1.22 | 0.44 | 0.34 |
| ARM Neoverse N2 | 1.20 | 1.13 | 0.42 | 0.32 |
| AMD EPYC 9V74 | 1.22 | 1.19 | 0.38 | 0.30 |
| AMD EPYC 9V45 | 1.20 | 1.14 | 0.37 | 0.29 |
| Intel Xeon 8573C | 1.20 | 1.18 | 0.39 | 0.33 |
| Intel Xeon 6975P-C | 1.18 | 1.14 | 0.40 | 0.34 |
| AMD EPYC 7763 | 1.15 | 1.13 | 0.39 | 0.31 |
| Intel Xeon 8370C | 1.07 | 1.01 | 0.37 | 0.29 |

Each row is the first run on that processor, and later ones were within 0.03. The EPYC 7763 has no
AVX-512. The tables below are from the Neoverse N2 (ARM) and the EPYC 9V45 (x86).
[Every row](internal/compare/leaderboard/results) of these eight runs is in the repository.

Compare figures within a processor, not between them. Half of Goaring's races vary by 2% or less
from round to round on ARM and 7% on this x86, and one in ten by more than 8% and 18%.

The [rules](internal/compare/leaderboard/RULES.md) end with a log of every change to them, and
[the calls](internal/compare/leaderboard/CALLS.md) are listed for each library. To repeat it,
run `internal/compare/leaderboard/run.sh` on Linux. It needs Go, Rust, a C compiler and 1 GB of
disk, and takes about 20 minutes.

## New results, 12 real data sets

| Test | ARM: Goaring | roaring-rs | RoaringBitmap/roaring | x86: Goaring | roaring-rs | RoaringBitmap/roaring |
|---|--:|--:|--:|--:|--:|--:|
| and | 0.99 | 0.91 | 0.55 | 0.81 | 0.77 | 0.37 |
| or | 0.91 | 0.82 | 0.40 | 0.88 | 0.66 | 0.35 |
| xor | 0.93 | 0.58 | 0.13 | 0.92 | 0.50 | 0.14 |
| andnot | 0.94 | 0.84 | 0.25 | 0.91 | 0.74 | 0.23 |
| count | 1.01 | 0.51 | 0.65 | 0.98 | 0.51 | 0.46 |
| pairs | 1.05 | 0.96 | 0.50 | 0.85 | 0.75 | 0.28 |
| union-of-all | 1.25 | 0.16 | 0.38 | 1.51 | 0.16 | 0.42 |
| intersection-of-many | 1.06 | 1.22 | 0.54 | 0.77 | 0.86 | 0.33 |
| iterate | 1.78 | 0.77 | 0.53 | 1.48 | 0.55 | 0.40 |
| skip-ahead | 1.22 | 1.26 | 0.81 | 1.23 | 1.23 | 0.83 |
| lookup | 0.74 | 1.45 | 0.60 | 0.65 | 0.95 | 0.63 |
| random-lookup | 1.00 | 1.16 | 0.66 | 1.19 | 1.83 | 0.69 |
| build-sorted | 5.80 | 0.89 | 0.49 | 7.48 | 1.15 | 0.47 |
| build-shuffled | 4.81 | 2.14 | 0.80 | 6.20 | 2.52 | 0.70 |
| write | 0.44 | 0.63 | 0.17 | 0.45 | 0.63 | 0.15 |
| load | 1.15 | 0.83 | 0.32 | 1.34 | 0.84 | 0.30 |
| open | 0.82 | 0.38 | 0.25 | 1.04 | 0.40 | 0.23 |

Goaring is behind CRoaring at `write`, which here includes allocating the bytes, and at `lookup`.
It is also behind at most set operations when the result is new: by 8 to 23% on this x86, and by 1
to 9% on this ARM, where it is behind at `open` too. It is well ahead at building sets.

## Reused memory, 12 real data sets

| Test | ARM: Goaring | roaring-rs | RoaringBitmap/roaring | x86: Goaring | roaring-rs | RoaringBitmap/roaring |
|---|--:|--:|--:|--:|--:|--:|
| and | 1.79 | 1.05 | 1.07 | 1.69 | 1.02 | 0.80 |
| or | 1.28 | 0.63 | 0.58 | 1.28 | 0.51 | 0.48 |
| xor | 1.18 | 0.47 | 0.09 | 1.18 | 0.40 | 0.09 |
| andnot | 0.75 | 0.68 | 0.23 | 0.86 | 0.69 | 0.23 |
| write | 0.91 | 0.62 | 0.27 | 0.87 | 0.63 | 0.24 |

Goaring is behind CRoaring at `andnot` and `write` here.

## Kinds of data

"Unseen" is an index of the words in Go's source code, which was never used for tuning.
"Shuffled" and "Spread" are the real sets with their IDs mixed up, or spread over all of
the 32-bit range.

| Data | ARM: Goaring | roaring-rs | RoaringBitmap/roaring | x86: Goaring | roaring-rs | RoaringBitmap/roaring |
|---|--:|--:|--:|--:|--:|--:|
| New result, Real | 1.20 | 0.80 | 0.42 | 1.20 | 0.75 | 0.37 |
| New result, Unseen | 1.26 | 0.97 | 0.56 | 1.27 | 0.92 | 0.50 |
| New result, Shuffled | 1.48 | 1.07 | 0.62 | 1.42 | 0.91 | 0.43 |
| New result, Spread | 2.50 | 0.99 | 0.55 | 2.54 | 0.95 | 0.59 |
| New result, Made up | 1.37 | 1.09 | 0.56 | 1.38 | 0.90 | 0.60 |
| Reused memory, Real | 1.13 | 0.67 | 0.32 | 1.14 | 0.62 | 0.29 |
| Reused memory, Unseen | 1.26 | 0.71 | 0.51 | 1.71 | 0.76 | 0.48 |
| Reused memory, Shuffled | 1.58 | 1.04 | 0.80 | 1.77 | 0.94 | 0.55 |
| Reused memory, Spread | 2.62 | 0.72 | 1.06 | 2.74 | 0.74 | 1.06 |
| Reused memory, Made up | 1.08 | 0.66 | 0.49 | 1.10 | 0.55 | 0.69 |

## As programs use it

`BenchmarkInPrograms` times what came up when Goaring took the place of RoaringBitmap/roaring in
other programs: lists of IDs that are made, sent and read, rows that are looked up, sets that
change. The race above has other rules and does not count these. In one run on GitHub's ARM
runner (Neoverse N2), on 2026-12-28, Goaring was ahead at most of them, such as making a list (3.6 to
19 times as fast). It was behind at these, where 0.50 takes twice as long as RoaringBitmap/roaring:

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

Goaring against RoaringBitmap/roaring 2.34.0 (1.00) on the 12 real data sets: arm64, 1,769 MB,
go1.27.4, in December 2026, before version 1.0. Lambda picks the processor. RoaringBitmap/roaring makes
a new result in both of the first two columns, so the second shows what reusing memory saves as well.

| Run | Processor | Set operations, new result | Goaring reusing memory | Intersection counts |
|---|---|--:|--:|--:|
| 1 | Graviton2 | 3.51 | 7.73 | 1.70 |
| 2 | Graviton2 | 3.85 | 8.14 | 1.71 |
| 3 | Graviton2 | 3.99 | 8.62 | 1.69 |
| 4 | Graviton3 | 3.53 | 9.63 | 1.41 |

RoaringBitmap/roaring is faster in a few cases with very small sets: by 3% at most on Graviton2.
In the one run on Graviton3 Goaring took up to 1.6 times as long there.
