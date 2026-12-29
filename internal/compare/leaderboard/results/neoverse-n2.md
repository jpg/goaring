# Leaderboard

- Machine: Neoverse-N2, aarch64, 2 processors
- Compilers: go1.27.5; rustc 1.100.1 (20ddd0171 2026-11-25); cc (Ubuntu 13.3.0-6ubuntu2~24.04.2) 13.3.0
- Libraries: goaring of 2026-12-27, before 1.0, CRoaring 5.7.1, roaring-rs 0.12.0, legacy Go (RoaringBitmap/roaring) 2.36.0
- 2026-12-27

Numbers are speeds against CRoaring on this machine: 2.00 is twice as fast. RULES.md says how they are made.

## Overall, on real data

|  | goaring | CRoaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|---:|
| New result | **1.22** | **1.00** | **0.80** | **0.44** |
| Reused memory | **1.14** | **1.00** | **0.66** | **0.34** |

## New result, on real data

| Test | goaring | CRoaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|---:|
| and | 1.03 | 1.00 | 0.91 | 0.59 |
| or | 0.97 | 1.00 | 0.82 | 0.42 |
| xor | 0.97 | 1.00 | 0.58 | 0.13 |
| andnot | 0.98 | 1.00 | 0.84 | 0.26 |
| count | 1.03 | 1.00 | 0.51 | 0.66 |
| pairs | 1.12 | 1.00 | 0.97 | 0.53 |
| union-of-all | 1.26 | 1.00 | 0.16 | 0.40 |
| intersection-of-many | 1.06 | 1.00 | 1.20 | 0.56 |
| iterate | 1.77 | 1.00 | 0.77 | 0.53 |
| skip-ahead | 1.22 | 1.00 | 1.28 | 0.83 |
| lookup | 0.72 | 1.00 | 1.42 | 0.60 |
| random-lookup | 1.00 | 1.00 | 1.15 | 0.66 |
| build-sorted | 5.84 | 1.00 | 0.90 | 0.52 |
| build-shuffled | 4.91 | 1.00 | 2.14 | 0.82 |
| write | 0.47 | 1.00 | 0.63 | 0.18 |
| load | 1.21 | 1.00 | 0.83 | 0.34 |
| open | 0.84 | 1.00 | 0.38 | 0.25 |

## Reused memory, on real data

| Test | goaring | CRoaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|---:|
| and | 1.79 | 1.00 | 1.04 | 1.07 |
| or | 1.29 | 1.00 | 0.63 | 0.60 |
| xor | 1.19 | 1.00 | 0.47 | 0.11 |
| andnot | 0.76 | 1.00 | 0.68 | 0.23 |
| write | 0.91 | 1.00 | 0.62 | 0.28 |

## By group of data

| Class, group | goaring | CRoaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|---:|
| New result, Real | 1.22 | 1.00 | 0.80 | 0.44 |
| New result, Unseen | 1.30 | 1.00 | 0.96 | 0.58 |
| New result, Shuffled | 1.51 | 1.00 | 1.07 | 0.64 |
| New result, Spread | 2.36 | 1.00 | 0.98 | 0.56 |
| New result, Made up | 1.42 | 1.00 | 1.09 | 0.58 |
| Reused memory, Real | 1.14 | 1.00 | 0.66 | 0.34 |
| Reused memory, Unseen | 1.27 | 1.00 | 0.71 | 0.54 |
| Reused memory, Shuffled | 1.57 | 1.00 | 1.03 | 0.82 |
| Reused memory, Spread | 2.61 | 1.00 | 0.71 | 1.06 |
| Reused memory, Made up | 1.07 | 1.00 | 0.65 | 0.49 |

## Races against CRoaring

Won, tied and lost. A race is one data set in one test, and is won by at least 5%.

| Class, group | goaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|
| New result, Real | 102 / 19 / 83 | 81 / 16 / 107 | 13 / 6 / 185 |
| New result, Unseen | 13 / 2 / 2 | 6 / 2 / 9 | 4 / 0 / 13 |
| New result, Shuffled | 158 / 8 / 38 | 113 / 22 / 69 | 42 / 5 / 157 |
| New result, Spread | 164 / 6 / 34 | 130 / 3 / 71 | 10 / 4 / 190 |
| New result, Made up | 45 / 4 / 19 | 36 / 6 / 26 | 14 / 3 / 51 |
| New result, All | 482 / 39 / 176 | 366 / 49 / 282 | 83 / 18 / 596 |
| Reused memory, Real | 34 / 3 / 23 | 15 / 7 / 38 | 3 / 2 / 55 |
| Reused memory, Unseen | 4 / 0 / 1 | 1 / 0 / 4 | 1 / 0 / 4 |
| Reused memory, Shuffled | 51 / 1 / 8 | 33 / 8 / 19 | 13 / 3 / 44 |
| Reused memory, Spread | 46 / 1 / 13 | 29 / 2 / 29 | 20 / 6 / 34 |
| Reused memory, Made up | 13 / 1 / 6 | 9 / 2 / 9 | 2 / 0 / 18 |
| Reused memory, All | 148 / 6 / 51 | 87 / 19 / 99 | 39 / 11 / 155 |

## Spread between rounds

The slowest round less the fastest, as a part of the median, over all races.

|  | Rounds | Half of races below | 9 in 10 below | Worst |
|---|---:|---:|---:|---:|
| goaring | 5 | 2% | 7% | 48% |
| CRoaring | 5 | 1% | 4% | 55% |
| roaring-rs | 5 | 1% | 4% | 123% |
| Legacy Go | 5 | 3% | 10% | 63% |

## Appendix: without Go's garbage collector

Real data, new results. The collector is off during the timed work, which no program could keep up. These are not in any score above.

| Test | goaring | goaring, no GC | Legacy Go | Legacy Go, no GC |
|---|---:|---:|---:|---:|
| and | 1.03 | 1.11 | 0.59 | 0.75 |
| or | 0.97 | 1.12 | 0.42 | 0.58 |
| xor | 0.97 | 1.11 | 0.13 | 0.18 |
| andnot | 0.98 | 1.12 | 0.26 | 0.38 |
| count | 1.03 | 1.03 | 0.66 | 0.65 |
| pairs | 1.12 | 1.32 | 0.53 | 0.72 |
| union-of-all | 1.26 | 1.29 | 0.40 | 0.47 |
| intersection-of-many | 1.06 | 1.24 | 0.56 | 0.68 |
| iterate | 1.77 | 1.76 | 0.53 | 0.54 |
| skip-ahead | 1.22 | 1.21 | 0.83 | 0.99 |
| lookup | 0.72 | 0.71 | 0.60 | 0.59 |
| random-lookup | 1.00 | 1.00 | 0.66 | 0.66 |
| build-sorted | 5.84 | 6.37 | 0.52 | 0.88 |
| build-shuffled | 4.91 | 5.23 | 0.82 | 0.92 |
| write | 0.47 | 0.53 | 0.18 | 0.23 |
| load | 1.21 | 1.45 | 0.34 | 0.45 |
| open | 0.84 | 0.99 | 0.25 | 0.30 |
| **Overall** | 1.22 | 1.33 | 0.44 | 0.54 |
