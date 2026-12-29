# Leaderboard

- Machine: Neoverse-V3, aarch64, 2 processors
- Compilers: go1.27.5; rustc 1.100.1 (20ddd0171 2026-11-25); cc (Ubuntu 13.3.0-6ubuntu2~24.04.2) 13.3.0
- Libraries: goaring of 2026-12-27, before 1.0, CRoaring 5.7.1, roaring-rs 0.12.0, legacy Go (RoaringBitmap/roaring) 2.36.0
- 2026-12-27

Numbers are speeds against CRoaring on this machine: 2.00 is twice as fast. RULES.md says how they are made.

## Overall, on real data

|  | goaring | CRoaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|---:|
| New result | **1.30** | **1.00** | **0.78** | **0.43** |
| Reused memory | **1.22** | **1.00** | **0.65** | **0.31** |

## New result, on real data

| Test | goaring | CRoaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|---:|
| and | 1.02 | 1.00 | 0.82 | 0.55 |
| or | 1.09 | 1.00 | 0.80 | 0.42 |
| xor | 1.06 | 1.00 | 0.55 | 0.13 |
| andnot | 1.12 | 1.00 | 0.82 | 0.25 |
| count | 1.09 | 1.00 | 0.48 | 0.65 |
| pairs | 1.21 | 1.00 | 0.98 | 0.53 |
| union-of-all | 1.19 | 1.00 | 0.14 | 0.37 |
| intersection-of-many | 0.97 | 1.00 | 1.10 | 0.53 |
| iterate | 1.96 | 1.00 | 0.84 | 0.61 |
| skip-ahead | 1.27 | 1.00 | 1.28 | 0.93 |
| lookup | 0.68 | 1.00 | 1.23 | 0.53 |
| random-lookup | 1.17 | 1.00 | 1.19 | 0.73 |
| build-sorted | 6.54 | 1.00 | 0.90 | 0.54 |
| build-shuffled | 5.32 | 1.00 | 2.22 | 0.89 |
| write | 0.47 | 1.00 | 0.60 | 0.16 |
| load | 1.37 | 1.00 | 0.88 | 0.32 |
| open | 1.01 | 1.00 | 0.44 | 0.25 |

## Reused memory, on real data

| Test | goaring | CRoaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|---:|
| and | 1.82 | 1.00 | 1.03 | 1.06 |
| or | 1.43 | 1.00 | 0.63 | 0.60 |
| xor | 1.26 | 1.00 | 0.45 | 0.08 |
| andnot | 0.88 | 1.00 | 0.67 | 0.19 |
| write | 0.94 | 1.00 | 0.61 | 0.28 |

## By group of data

| Class, group | goaring | CRoaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|---:|
| New result, Real | 1.30 | 1.00 | 0.78 | 0.43 |
| New result, Unseen | 1.35 | 1.00 | 0.98 | 0.58 |
| New result, Shuffled | 1.64 | 1.00 | 1.10 | 0.65 |
| New result, Spread | 2.49 | 1.00 | 0.97 | 0.52 |
| New result, Made up | 1.51 | 1.00 | 1.09 | 0.59 |
| Reused memory, Real | 1.22 | 1.00 | 0.65 | 0.31 |
| Reused memory, Unseen | 1.34 | 1.00 | 0.71 | 0.51 |
| Reused memory, Shuffled | 1.65 | 1.00 | 1.02 | 0.80 |
| Reused memory, Spread | 2.71 | 1.00 | 0.69 | 0.96 |
| Reused memory, Made up | 1.20 | 1.00 | 0.69 | 0.51 |

## Races against CRoaring

Won, tied and lost. A race is one data set in one test, and is won by at least 5%.

| Class, group | goaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|
| New result, Real | 112 / 20 / 72 | 78 / 16 / 110 | 18 / 5 / 181 |
| New result, Unseen | 13 / 0 / 4 | 5 / 5 / 7 | 3 / 0 / 14 |
| New result, Shuffled | 157 / 14 / 33 | 107 / 26 / 71 | 45 / 12 / 147 |
| New result, Spread | 167 / 3 / 34 | 129 / 3 / 72 | 9 / 2 / 193 |
| New result, Made up | 47 / 3 / 18 | 36 / 6 / 26 | 12 / 5 / 51 |
| New result, All | 496 / 40 / 161 | 355 / 56 / 286 | 87 / 24 / 586 |
| Reused memory, Real | 37 / 2 / 21 | 18 / 6 / 36 | 3 / 3 / 54 |
| Reused memory, Unseen | 4 / 1 / 0 | 0 / 1 / 4 | 1 / 0 / 4 |
| Reused memory, Shuffled | 51 / 2 / 7 | 30 / 9 / 21 | 14 / 4 / 42 |
| Reused memory, Spread | 47 / 0 / 13 | 28 / 1 / 31 | 19 / 2 / 39 |
| Reused memory, Made up | 15 / 2 / 3 | 9 / 2 / 9 | 1 / 1 / 18 |
| Reused memory, All | 154 / 7 / 44 | 85 / 19 / 101 | 38 / 10 / 157 |

## Spread between rounds

The slowest round less the fastest, as a part of the median, over all races.

|  | Rounds | Half of races below | 9 in 10 below | Worst |
|---|---:|---:|---:|---:|
| goaring | 5 | 2% | 6% | 171% |
| CRoaring | 5 | 1% | 4% | 29% |
| roaring-rs | 5 | 1% | 5% | 45% |
| Legacy Go | 5 | 4% | 15% | 253% |

## Appendix: without Go's garbage collector

Real data, new results. The collector is off during the timed work, which no program could keep up. These are not in any score above.

| Test | goaring | goaring, no GC | Legacy Go | Legacy Go, no GC |
|---|---:|---:|---:|---:|
| and | 1.02 | 1.12 | 0.55 | 0.70 |
| or | 1.09 | 1.24 | 0.42 | 0.59 |
| xor | 1.06 | 1.22 | 0.13 | 0.15 |
| andnot | 1.12 | 1.29 | 0.25 | 0.34 |
| count | 1.09 | 1.09 | 0.65 | 0.67 |
| pairs | 1.21 | 1.46 | 0.53 | 0.75 |
| union-of-all | 1.19 | 1.24 | 0.37 | 0.44 |
| intersection-of-many | 0.97 | 1.18 | 0.53 | 0.63 |
| iterate | 1.96 | 1.97 | 0.61 | 0.63 |
| skip-ahead | 1.27 | 1.27 | 0.93 | 1.12 |
| lookup | 0.68 | 0.68 | 0.53 | 0.53 |
| random-lookup | 1.17 | 1.17 | 0.73 | 0.72 |
| build-sorted | 6.54 | 7.18 | 0.54 | 0.91 |
| build-shuffled | 5.32 | 5.59 | 0.89 | 0.98 |
| write | 0.47 | 0.51 | 0.16 | 0.22 |
| load | 1.37 | 1.65 | 0.32 | 0.44 |
| open | 1.01 | 1.21 | 0.25 | 0.31 |
| **Overall** | 1.30 | 1.43 | 0.43 | 0.53 |
