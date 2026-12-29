# Leaderboard

- Machine: INTEL(R) XEON(R) PLATINUM 8573C, x86_64, 2 processors
- Compilers: go1.27.5; rustc 1.100.1 (20ddd0171 2026-11-25); cc (Ubuntu 13.3.0-6ubuntu2~24.04.1) 13.3.0
- Libraries: goaring 1.0.0, CRoaring 5.7.1, roaring-rs 0.12.0, RoaringBitmap/roaring 2.36.0
- 2026-12-29

Numbers are speeds against CRoaring on this machine: 2.00 is twice as fast. RULES.md says how they are made.

## Overall, on real data

|  | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result | **1.20** | **1.00** | **0.78** | **0.39** |
| Reused memory | **1.18** | **1.00** | **0.68** | **0.33** |

## New result, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 0.90 | 1.00 | 0.82 | 0.43 |
| or | 0.88 | 1.00 | 0.75 | 0.37 |
| xor | 0.89 | 1.00 | 0.57 | 0.14 |
| andnot | 0.89 | 1.00 | 0.79 | 0.25 |
| count | 1.07 | 1.00 | 0.60 | 0.53 |
| pairs | 0.86 | 1.00 | 0.79 | 0.31 |
| union-of-all | 1.25 | 1.00 | 0.15 | 0.35 |
| intersection-of-many | 0.98 | 1.00 | 1.04 | 0.40 |
| iterate | 1.44 | 1.00 | 0.59 | 0.49 |
| skip-ahead | 1.14 | 1.00 | 1.08 | 0.82 |
| lookup | 0.81 | 1.00 | 0.97 | 0.60 |
| random-lookup | 1.28 | 1.00 | 1.75 | 0.66 |
| build-sorted | 6.91 | 1.00 | 1.30 | 0.56 |
| build-shuffled | 4.26 | 1.00 | 2.33 | 0.76 |
| write | 0.48 | 1.00 | 0.65 | 0.19 |
| load | 1.33 | 1.00 | 0.88 | 0.33 |
| open | 1.02 | 1.00 | 0.39 | 0.24 |

## Reused memory, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 1.70 | 1.00 | 1.01 | 0.83 |
| or | 1.27 | 1.00 | 0.59 | 0.51 |
| xor | 1.17 | 1.00 | 0.47 | 0.12 |
| andnot | 0.87 | 1.00 | 0.80 | 0.26 |
| write | 1.04 | 1.00 | 0.64 | 0.30 |

## By group of data

| Class, group | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result, Real | 1.20 | 1.00 | 0.78 | 0.39 |
| New result, Unseen | 1.28 | 1.00 | 0.94 | 0.48 |
| New result, Shuffled | 1.39 | 1.00 | 0.89 | 0.44 |
| New result, Spread | 2.70 | 1.00 | 1.02 | 0.62 |
| New result, Made up | 1.23 | 1.00 | 0.85 | 0.58 |
| Reused memory, Real | 1.18 | 1.00 | 0.68 | 0.33 |
| Reused memory, Unseen | 1.68 | 1.00 | 0.77 | 0.54 |
| Reused memory, Shuffled | 1.80 | 1.00 | 0.93 | 0.56 |
| Reused memory, Spread | 2.90 | 1.00 | 0.67 | 1.09 |
| Reused memory, Made up | 1.03 | 1.00 | 0.50 | 0.66 |

## Races against CRoaring

Won, tied and lost. A race is one data set in one test, and is won by at least 5%.

| Class, group | goaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|
| New result, Real | 96 / 17 / 91 | 75 / 10 / 119 | 9 / 4 / 191 |
| New result, Unseen | 12 / 1 / 4 | 5 / 1 / 11 | 1 / 1 / 15 |
| New result, Shuffled | 141 / 12 / 51 | 75 / 15 / 114 | 13 / 6 / 185 |
| New result, Spread | 175 / 2 / 27 | 114 / 15 / 75 | 14 / 16 / 174 |
| New result, Made up | 42 / 5 / 21 | 29 / 7 / 32 | 13 / 5 / 50 |
| New result, All | 466 / 37 / 194 | 298 / 48 / 351 | 50 / 32 / 615 |
| Reused memory, Real | 35 / 10 / 15 | 16 / 5 / 39 | 4 / 0 / 56 |
| Reused memory, Unseen | 5 / 0 / 0 | 1 / 0 / 4 | 0 / 0 / 5 |
| Reused memory, Shuffled | 53 / 4 / 3 | 19 / 5 / 36 | 4 / 0 / 56 |
| Reused memory, Spread | 48 / 1 / 11 | 28 / 1 / 31 | 21 / 6 / 33 |
| Reused memory, Made up | 9 / 1 / 10 | 3 / 4 / 13 | 2 / 1 / 17 |
| Reused memory, All | 150 / 16 / 39 | 67 / 15 / 123 | 31 / 7 / 167 |

## Spread between rounds

The slowest round less the fastest, as a part of the median, over all races.

|  | Rounds | Half of races below | 9 in 10 below | Worst |
|---|---:|---:|---:|---:|
| goaring | 5 | 3% | 11% | 89% |
| CRoaring | 5 | 2% | 7% | 97% |
| roaring-rs | 5 | 2% | 8% | 65% |
| RoaringBitmap/roaring | 5 | 4% | 11% | 114% |

## Appendix: without Go's garbage collector

Real data, new results. The collector is off during the timed work, which no program could keep up. These are not in any score above.

| Test | goaring | goaring, no GC | RoaringBitmap/roaring | RoaringBitmap/roaring, no GC |
|---|---:|---:|---:|---:|
| and | 0.90 | 0.88 | 0.43 | 0.54 |
| or | 0.88 | 0.99 | 0.37 | 0.49 |
| xor | 0.89 | 1.01 | 0.14 | 0.19 |
| andnot | 0.89 | 1.01 | 0.25 | 0.35 |
| count | 1.07 | 1.02 | 0.53 | 0.52 |
| pairs | 0.86 | 1.04 | 0.31 | 0.40 |
| union-of-all | 1.25 | 1.25 | 0.35 | 0.40 |
| intersection-of-many | 0.98 | 1.09 | 0.40 | 0.47 |
| iterate | 1.44 | 1.41 | 0.49 | 0.52 |
| skip-ahead | 1.14 | 1.13 | 0.82 | 0.96 |
| lookup | 0.81 | 0.80 | 0.60 | 0.60 |
| random-lookup | 1.28 | 1.27 | 0.66 | 0.66 |
| build-sorted | 6.91 | 7.67 | 0.56 | 0.94 |
| build-shuffled | 4.26 | 4.39 | 0.76 | 0.80 |
| write | 0.48 | 0.56 | 0.19 | 0.24 |
| load | 1.33 | 1.62 | 0.33 | 0.44 |
| open | 1.02 | 1.21 | 0.24 | 0.29 |
| **Overall** | 1.20 | 1.29 | 0.39 | 0.47 |
