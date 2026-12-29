# Leaderboard

- Machine: Neoverse-V3, aarch64, 4 processors
- Compilers: go1.27.5; rustc 1.100.1 (20ddd0171 2026-11-25); cc (Ubuntu 13.3.0-6ubuntu2~24.04.2) 13.3.0
- Libraries: goaring 1.0.0, CRoaring 5.7.1, roaring-rs 0.12.0, RoaringBitmap/roaring 2.36.0
- 2026-12-29

Numbers are speeds against CRoaring on this machine: 2.00 is twice as fast. RULES.md says how they are made.

## Overall, on real data

|  | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result | **1.31** | **1.00** | **0.78** | **0.44** |
| Reused memory | **1.22** | **1.00** | **0.65** | **0.34** |

## New result, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 1.03 | 1.00 | 0.82 | 0.56 |
| or | 1.11 | 1.00 | 0.80 | 0.43 |
| xor | 1.04 | 1.00 | 0.55 | 0.13 |
| andnot | 1.13 | 1.00 | 0.82 | 0.26 |
| count | 1.05 | 1.00 | 0.46 | 0.64 |
| pairs | 1.25 | 1.00 | 0.96 | 0.55 |
| union-of-all | 1.16 | 1.00 | 0.14 | 0.38 |
| intersection-of-many | 0.97 | 1.00 | 1.11 | 0.54 |
| iterate | 1.94 | 1.00 | 0.85 | 0.62 |
| skip-ahead | 1.29 | 1.00 | 1.28 | 0.92 |
| lookup | 0.68 | 1.00 | 1.24 | 0.56 |
| random-lookup | 1.18 | 1.00 | 1.21 | 0.73 |
| build-sorted | 6.76 | 1.00 | 0.89 | 0.55 |
| build-shuffled | 5.37 | 1.00 | 2.22 | 0.89 |
| write | 0.47 | 1.00 | 0.60 | 0.16 |
| load | 1.35 | 1.00 | 0.88 | 0.33 |
| open | 1.02 | 1.00 | 0.45 | 0.25 |

## Reused memory, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 1.83 | 1.00 | 1.03 | 1.05 |
| or | 1.42 | 1.00 | 0.63 | 0.62 |
| xor | 1.23 | 1.00 | 0.44 | 0.11 |
| andnot | 0.88 | 1.00 | 0.67 | 0.22 |
| write | 0.96 | 1.00 | 0.62 | 0.28 |

## By group of data

| Class, group | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result, Real | 1.31 | 1.00 | 0.78 | 0.44 |
| New result, Unseen | 1.36 | 1.00 | 0.97 | 0.59 |
| New result, Shuffled | 1.67 | 1.00 | 1.10 | 0.66 |
| New result, Spread | 2.67 | 1.00 | 0.97 | 0.53 |
| New result, Made up | 1.49 | 1.00 | 1.08 | 0.59 |
| Reused memory, Real | 1.22 | 1.00 | 0.65 | 0.34 |
| Reused memory, Unseen | 1.34 | 1.00 | 0.71 | 0.56 |
| Reused memory, Shuffled | 1.64 | 1.00 | 1.02 | 0.83 |
| Reused memory, Spread | 2.58 | 1.00 | 0.69 | 0.96 |
| Reused memory, Made up | 1.19 | 1.00 | 0.69 | 0.52 |

## Races against CRoaring

Won, tied and lost. A race is one data set in one test, and is won by at least 5%.

| Class, group | goaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|
| New result, Real | 114 / 14 / 76 | 77 / 17 / 110 | 17 / 7 / 180 |
| New result, Unseen | 13 / 0 / 4 | 5 / 4 / 8 | 3 / 0 / 14 |
| New result, Shuffled | 158 / 15 / 31 | 107 / 26 / 71 | 52 / 6 / 146 |
| New result, Spread | 167 / 4 / 33 | 129 / 4 / 71 | 9 / 3 / 192 |
| New result, Made up | 46 / 4 / 18 | 36 / 4 / 28 | 13 / 5 / 50 |
| New result, All | 498 / 37 / 162 | 354 / 55 / 288 | 94 / 21 / 582 |
| Reused memory, Real | 37 / 2 / 21 | 18 / 6 / 36 | 3 / 2 / 55 |
| Reused memory, Unseen | 4 / 1 / 0 | 0 / 1 / 4 | 1 / 0 / 4 |
| Reused memory, Shuffled | 51 / 2 / 7 | 30 / 9 / 21 | 15 / 4 / 41 |
| Reused memory, Spread | 47 / 0 / 13 | 28 / 1 / 31 | 19 / 4 / 37 |
| Reused memory, Made up | 15 / 2 / 3 | 10 / 1 / 9 | 1 / 2 / 17 |
| Reused memory, All | 154 / 7 / 44 | 86 / 18 / 101 | 39 / 12 / 154 |

## Spread between rounds

The slowest round less the fastest, as a part of the median, over all races.

|  | Rounds | Half of races below | 9 in 10 below | Worst |
|---|---:|---:|---:|---:|
| goaring | 5 | 2% | 5% | 42% |
| CRoaring | 5 | 1% | 4% | 28% |
| roaring-rs | 5 | 1% | 5% | 75% |
| RoaringBitmap/roaring | 5 | 2% | 8% | 38% |

## Appendix: without Go's garbage collector

Real data, new results. The collector is off during the timed work, which no program could keep up. These are not in any score above.

| Test | goaring | goaring, no GC | RoaringBitmap/roaring | RoaringBitmap/roaring, no GC |
|---|---:|---:|---:|---:|
| and | 1.03 | 1.13 | 0.56 | 0.72 |
| or | 1.11 | 1.25 | 0.43 | 0.60 |
| xor | 1.04 | 1.20 | 0.13 | 0.18 |
| andnot | 1.13 | 1.30 | 0.26 | 0.38 |
| count | 1.05 | 1.06 | 0.64 | 0.65 |
| pairs | 1.25 | 1.49 | 0.55 | 0.76 |
| union-of-all | 1.16 | 1.21 | 0.38 | 0.45 |
| intersection-of-many | 0.97 | 1.18 | 0.54 | 0.67 |
| iterate | 1.94 | 1.95 | 0.62 | 0.64 |
| skip-ahead | 1.29 | 1.28 | 0.92 | 1.10 |
| lookup | 0.68 | 0.68 | 0.56 | 0.56 |
| random-lookup | 1.18 | 1.18 | 0.73 | 0.72 |
| build-sorted | 6.76 | 7.36 | 0.55 | 0.92 |
| build-shuffled | 5.37 | 5.63 | 0.89 | 0.99 |
| write | 0.47 | 0.52 | 0.16 | 0.22 |
| load | 1.35 | 1.62 | 0.33 | 0.44 |
| open | 1.02 | 1.22 | 0.25 | 0.31 |
| **Overall** | 1.31 | 1.43 | 0.44 | 0.55 |
