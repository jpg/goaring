# Leaderboard

- Machine: AMD EPYC 9V45 96-Core Processor, x86_64, 4 processors
- Compilers: go1.27.5; rustc 1.100.1 (20ddd0171 2026-11-25); cc (Ubuntu 13.3.0-6ubuntu2~24.04.1) 13.3.0
- Libraries: goaring 1.0.0, CRoaring 5.7.1, roaring-rs 0.12.0, RoaringBitmap/roaring 2.36.0
- 2026-12-29

Numbers are speeds against CRoaring on this machine: 2.00 is twice as fast. RULES.md says how they are made.

## Overall, on real data

|  | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result | **1.20** | **1.00** | **0.75** | **0.37** |
| Reused memory | **1.14** | **1.00** | **0.62** | **0.29** |

## New result, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 0.81 | 1.00 | 0.77 | 0.37 |
| or | 0.88 | 1.00 | 0.66 | 0.35 |
| xor | 0.92 | 1.00 | 0.50 | 0.14 |
| andnot | 0.91 | 1.00 | 0.74 | 0.23 |
| count | 0.98 | 1.00 | 0.51 | 0.46 |
| pairs | 0.85 | 1.00 | 0.75 | 0.28 |
| union-of-all | 1.51 | 1.00 | 0.16 | 0.42 |
| intersection-of-many | 0.77 | 1.00 | 0.86 | 0.33 |
| iterate | 1.48 | 1.00 | 0.55 | 0.40 |
| skip-ahead | 1.23 | 1.00 | 1.23 | 0.83 |
| lookup | 0.65 | 1.00 | 0.95 | 0.63 |
| random-lookup | 1.19 | 1.00 | 1.83 | 0.69 |
| build-sorted | 7.48 | 1.00 | 1.15 | 0.47 |
| build-shuffled | 6.20 | 1.00 | 2.52 | 0.70 |
| write | 0.45 | 1.00 | 0.63 | 0.15 |
| load | 1.34 | 1.00 | 0.84 | 0.30 |
| open | 1.04 | 1.00 | 0.40 | 0.23 |

## Reused memory, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 1.69 | 1.00 | 1.02 | 0.80 |
| or | 1.28 | 1.00 | 0.51 | 0.48 |
| xor | 1.18 | 1.00 | 0.40 | 0.09 |
| andnot | 0.86 | 1.00 | 0.69 | 0.23 |
| write | 0.87 | 1.00 | 0.63 | 0.24 |

## By group of data

| Class, group | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result, Real | 1.20 | 1.00 | 0.75 | 0.37 |
| New result, Unseen | 1.27 | 1.00 | 0.92 | 0.50 |
| New result, Shuffled | 1.42 | 1.00 | 0.91 | 0.43 |
| New result, Spread | 2.54 | 1.00 | 0.95 | 0.59 |
| New result, Made up | 1.38 | 1.00 | 0.90 | 0.60 |
| Reused memory, Real | 1.14 | 1.00 | 0.62 | 0.29 |
| Reused memory, Unseen | 1.71 | 1.00 | 0.76 | 0.48 |
| Reused memory, Shuffled | 1.77 | 1.00 | 0.94 | 0.55 |
| Reused memory, Spread | 2.74 | 1.00 | 0.74 | 1.06 |
| Reused memory, Made up | 1.10 | 1.00 | 0.55 | 0.69 |

## Races against CRoaring

Won, tied and lost. A race is one data set in one test, and is won by at least 5%.

| Class, group | goaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|
| New result, Real | 93 / 19 / 92 | 73 / 12 / 119 | 9 / 5 / 190 |
| New result, Unseen | 10 / 3 / 4 | 5 / 1 / 11 | 1 / 1 / 15 |
| New result, Shuffled | 137 / 17 / 50 | 78 / 13 / 113 | 17 / 4 / 183 |
| New result, Spread | 170 / 4 / 30 | 115 / 10 / 79 | 11 / 12 / 181 |
| New result, Made up | 39 / 4 / 25 | 22 / 8 / 38 | 15 / 2 / 51 |
| New result, All | 449 / 47 / 201 | 293 / 44 / 360 | 53 / 24 / 620 |
| Reused memory, Real | 32 / 3 / 25 | 14 / 5 / 41 | 3 / 1 / 56 |
| Reused memory, Unseen | 5 / 0 / 0 | 0 / 1 / 4 | 0 / 0 / 5 |
| Reused memory, Shuffled | 52 / 0 / 8 | 21 / 3 / 36 | 4 / 1 / 55 |
| Reused memory, Spread | 48 / 2 / 10 | 28 / 2 / 30 | 20 / 6 / 34 |
| Reused memory, Made up | 12 / 2 / 6 | 3 / 1 / 16 | 4 / 2 / 14 |
| Reused memory, All | 149 / 7 / 49 | 66 / 12 / 127 | 31 / 10 / 164 |

## Spread between rounds

The slowest round less the fastest, as a part of the median, over all races.

|  | Rounds | Half of races below | 9 in 10 below | Worst |
|---|---:|---:|---:|---:|
| goaring | 5 | 8% | 19% | 152% |
| CRoaring | 5 | 7% | 16% | 261% |
| roaring-rs | 5 | 7% | 16% | 203% |
| RoaringBitmap/roaring | 5 | 8% | 18% | 241% |

## Appendix: without Go's garbage collector

Real data, new results. The collector is off during the timed work, which no program could keep up. These are not in any score above.

| Test | goaring | goaring, no GC | RoaringBitmap/roaring | RoaringBitmap/roaring, no GC |
|---|---:|---:|---:|---:|
| and | 0.81 | 0.87 | 0.37 | 0.46 |
| or | 0.88 | 0.91 | 0.35 | 0.45 |
| xor | 0.92 | 0.95 | 0.14 | 0.17 |
| andnot | 0.91 | 0.94 | 0.23 | 0.29 |
| count | 0.98 | 0.95 | 0.46 | 0.45 |
| pairs | 0.85 | 1.02 | 0.28 | 0.37 |
| union-of-all | 1.51 | 1.54 | 0.42 | 0.47 |
| intersection-of-many | 0.77 | 0.92 | 0.33 | 0.37 |
| iterate | 1.48 | 1.45 | 0.40 | 0.40 |
| skip-ahead | 1.23 | 1.22 | 0.83 | 0.91 |
| lookup | 0.65 | 0.64 | 0.63 | 0.57 |
| random-lookup | 1.19 | 1.17 | 0.69 | 0.66 |
| build-sorted | 7.48 | 8.32 | 0.47 | 0.81 |
| build-shuffled | 6.20 | 6.55 | 0.70 | 0.75 |
| write | 0.45 | 0.39 | 0.15 | 0.17 |
| load | 1.34 | 1.33 | 0.30 | 0.38 |
| open | 1.04 | 1.22 | 0.23 | 0.27 |
| **Overall** | 1.20 | 1.25 | 0.37 | 0.42 |
