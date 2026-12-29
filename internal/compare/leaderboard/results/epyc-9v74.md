# Leaderboard

- Machine: AMD EPYC 9V74 80-Core Processor, x86_64, 4 processors
- Compilers: go1.27.5; rustc 1.100.1 (20ddd0171 2026-11-25); cc (Ubuntu 13.3.0-6ubuntu2~24.04.1) 13.3.0
- Libraries: goaring 1.0.0, CRoaring 5.7.1, roaring-rs 0.12.0, RoaringBitmap/roaring 2.36.0
- 2026-12-29

Numbers are speeds against CRoaring on this machine: 2.00 is twice as fast. RULES.md says how they are made.

## Overall, on real data

|  | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result | **1.22** | **1.00** | **0.76** | **0.38** |
| Reused memory | **1.19** | **1.00** | **0.63** | **0.30** |

## New result, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 0.85 | 1.00 | 0.80 | 0.40 |
| or | 0.94 | 1.00 | 0.71 | 0.36 |
| xor | 0.90 | 1.00 | 0.51 | 0.15 |
| andnot | 0.91 | 1.00 | 0.75 | 0.24 |
| count | 1.06 | 1.00 | 0.57 | 0.50 |
| pairs | 0.87 | 1.00 | 0.82 | 0.30 |
| union-of-all | 1.39 | 1.00 | 0.15 | 0.40 |
| intersection-of-many | 0.85 | 1.00 | 0.91 | 0.36 |
| iterate | 1.24 | 1.00 | 0.49 | 0.36 |
| skip-ahead | 1.15 | 1.00 | 1.16 | 0.82 |
| lookup | 0.72 | 1.00 | 1.09 | 0.61 |
| random-lookup | 1.13 | 1.00 | 1.82 | 0.69 |
| build-sorted | 8.28 | 1.00 | 1.13 | 0.53 |
| build-shuffled | 5.94 | 1.00 | 2.33 | 0.78 |
| write | 0.52 | 1.00 | 0.63 | 0.17 |
| load | 1.37 | 1.00 | 0.86 | 0.32 |
| open | 1.05 | 1.00 | 0.39 | 0.24 |

## Reused memory, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 1.76 | 1.00 | 1.01 | 0.81 |
| or | 1.36 | 1.00 | 0.55 | 0.51 |
| xor | 1.17 | 1.00 | 0.42 | 0.09 |
| andnot | 0.85 | 1.00 | 0.70 | 0.23 |
| write | 1.00 | 1.00 | 0.62 | 0.27 |

## By group of data

| Class, group | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result, Real | 1.22 | 1.00 | 0.76 | 0.38 |
| New result, Unseen | 1.26 | 1.00 | 0.93 | 0.48 |
| New result, Shuffled | 1.40 | 1.00 | 0.91 | 0.44 |
| New result, Spread | 2.65 | 1.00 | 0.96 | 0.62 |
| New result, Made up | 1.39 | 1.00 | 0.94 | 0.60 |
| Reused memory, Real | 1.19 | 1.00 | 0.63 | 0.30 |
| Reused memory, Unseen | 1.66 | 1.00 | 0.77 | 0.46 |
| Reused memory, Shuffled | 1.82 | 1.00 | 0.99 | 0.58 |
| Reused memory, Spread | 3.07 | 1.00 | 0.76 | 1.16 |
| Reused memory, Made up | 1.09 | 1.00 | 0.57 | 0.66 |

## Races against CRoaring

Won, tied and lost. A race is one data set in one test, and is won by at least 5%.

| Class, group | goaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|
| New result, Real | 92 / 14 / 98 | 68 / 20 / 116 | 9 / 7 / 188 |
| New result, Unseen | 11 / 1 / 5 | 6 / 0 / 11 | 1 / 1 / 15 |
| New result, Shuffled | 134 / 14 / 56 | 79 / 17 / 108 | 18 / 5 / 181 |
| New result, Spread | 169 / 5 / 30 | 117 / 7 / 80 | 23 / 14 / 167 |
| New result, Made up | 39 / 5 / 24 | 27 / 3 / 38 | 15 / 2 / 51 |
| New result, All | 445 / 39 / 213 | 297 / 47 / 353 | 66 / 29 / 602 |
| Reused memory, Real | 36 / 3 / 21 | 13 / 9 / 38 | 3 / 1 / 56 |
| Reused memory, Unseen | 5 / 0 / 0 | 0 / 1 / 4 | 0 / 0 / 5 |
| Reused memory, Shuffled | 52 / 4 / 4 | 25 / 4 / 31 | 7 / 1 / 52 |
| Reused memory, Spread | 47 / 3 / 10 | 29 / 1 / 30 | 21 / 6 / 33 |
| Reused memory, Made up | 11 / 1 / 8 | 6 / 1 / 13 | 3 / 4 / 13 |
| Reused memory, All | 151 / 11 / 43 | 73 / 16 / 116 | 34 / 12 / 159 |

## Spread between rounds

The slowest round less the fastest, as a part of the median, over all races.

|  | Rounds | Half of races below | 9 in 10 below | Worst |
|---|---:|---:|---:|---:|
| goaring | 5 | 4% | 15% | 88% |
| CRoaring | 5 | 3% | 11% | 699% |
| roaring-rs | 5 | 2% | 11% | 107% |
| RoaringBitmap/roaring | 5 | 5% | 14% | 163% |

## Appendix: without Go's garbage collector

Real data, new results. The collector is off during the timed work, which no program could keep up. These are not in any score above.

| Test | goaring | goaring, no GC | RoaringBitmap/roaring | RoaringBitmap/roaring, no GC |
|---|---:|---:|---:|---:|
| and | 0.85 | 0.92 | 0.40 | 0.50 |
| or | 0.94 | 1.03 | 0.36 | 0.48 |
| xor | 0.90 | 0.98 | 0.15 | 0.18 |
| andnot | 0.91 | 1.00 | 0.24 | 0.31 |
| count | 1.06 | 1.05 | 0.50 | 0.49 |
| pairs | 0.87 | 1.09 | 0.30 | 0.40 |
| union-of-all | 1.39 | 1.46 | 0.40 | 0.47 |
| intersection-of-many | 0.85 | 1.03 | 0.36 | 0.42 |
| iterate | 1.24 | 1.22 | 0.36 | 0.37 |
| skip-ahead | 1.15 | 1.14 | 0.82 | 0.97 |
| lookup | 0.72 | 0.72 | 0.61 | 0.60 |
| random-lookup | 1.13 | 1.13 | 0.69 | 0.68 |
| build-sorted | 8.28 | 9.44 | 0.53 | 0.91 |
| build-shuffled | 5.94 | 6.46 | 0.78 | 0.86 |
| write | 0.52 | 0.47 | 0.17 | 0.21 |
| load | 1.37 | 1.48 | 0.32 | 0.42 |
| open | 1.05 | 1.26 | 0.24 | 0.28 |
| **Overall** | 1.22 | 1.31 | 0.38 | 0.45 |
