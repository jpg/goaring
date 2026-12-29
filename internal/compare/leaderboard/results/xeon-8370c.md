# Leaderboard

- Machine: Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz, x86_64, 4 processors
- Compilers: go1.27.5; rustc 1.100.1 (20ddd0171 2026-11-25); cc (Ubuntu 13.3.0-6ubuntu2~24.04.1) 13.3.0
- Libraries: goaring 1.0.0, CRoaring 5.7.1, roaring-rs 0.12.0, RoaringBitmap/roaring 2.36.0
- 2026-12-29

Numbers are speeds against CRoaring on this machine: 2.00 is twice as fast. RULES.md says how they are made.

## Overall, on real data

|  | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result | **1.07** | **1.00** | **0.78** | **0.37** |
| Reused memory | **1.01** | **1.00** | **0.69** | **0.29** |

## New result, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 0.78 | 1.00 | 0.80 | 0.40 |
| or | 0.74 | 1.00 | 0.79 | 0.33 |
| xor | 0.78 | 1.00 | 0.60 | 0.14 |
| andnot | 0.77 | 1.00 | 0.79 | 0.23 |
| count | 0.95 | 1.00 | 0.58 | 0.50 |
| pairs | 0.76 | 1.00 | 0.81 | 0.29 |
| union-of-all | 1.20 | 1.00 | 0.16 | 0.32 |
| intersection-of-many | 0.85 | 1.00 | 1.08 | 0.36 |
| iterate | 1.34 | 1.00 | 0.56 | 0.47 |
| skip-ahead | 1.09 | 1.00 | 1.16 | 0.76 |
| lookup | 0.69 | 1.00 | 1.03 | 0.62 |
| random-lookup | 1.06 | 1.00 | 1.65 | 0.65 |
| build-sorted | 6.94 | 1.00 | 1.13 | 0.50 |
| build-shuffled | 4.25 | 1.00 | 2.21 | 0.75 |
| write | 0.41 | 1.00 | 0.64 | 0.16 |
| load | 1.14 | 1.00 | 0.90 | 0.30 |
| open | 0.82 | 1.00 | 0.38 | 0.22 |

## Reused memory, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 1.64 | 1.00 | 1.03 | 0.81 |
| or | 1.07 | 1.00 | 0.61 | 0.45 |
| xor | 1.00 | 1.00 | 0.49 | 0.10 |
| andnot | 0.70 | 1.00 | 0.78 | 0.22 |
| write | 0.87 | 1.00 | 0.63 | 0.25 |

## By group of data

| Class, group | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result, Real | 1.07 | 1.00 | 0.78 | 0.37 |
| New result, Unseen | 1.14 | 1.00 | 0.96 | 0.44 |
| New result, Shuffled | 1.23 | 1.00 | 0.90 | 0.42 |
| New result, Spread | 2.37 | 1.00 | 1.02 | 0.57 |
| New result, Made up | 1.16 | 1.00 | 0.88 | 0.57 |
| Reused memory, Real | 1.01 | 1.00 | 0.69 | 0.29 |
| Reused memory, Unseen | 1.44 | 1.00 | 0.78 | 0.45 |
| Reused memory, Shuffled | 1.58 | 1.00 | 0.95 | 0.52 |
| Reused memory, Spread | 2.57 | 1.00 | 0.67 | 1.04 |
| Reused memory, Made up | 1.00 | 1.00 | 0.56 | 0.67 |

## Races against CRoaring

Won, tied and lost. A race is one data set in one test, and is won by at least 5%.

| Class, group | goaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|
| New result, Real | 82 / 8 / 114 | 69 / 21 / 114 | 6 / 5 / 193 |
| New result, Unseen | 10 / 2 / 5 | 5 / 2 / 10 | 1 / 0 / 16 |
| New result, Shuffled | 121 / 22 / 61 | 72 / 24 / 108 | 12 / 6 / 186 |
| New result, Spread | 166 / 6 / 32 | 117 / 9 / 78 | 10 / 10 / 184 |
| New result, Made up | 38 / 7 / 23 | 28 / 9 / 31 | 13 / 3 / 52 |
| New result, All | 417 / 45 / 235 | 291 / 65 / 341 | 42 / 24 / 631 |
| Reused memory, Real | 22 / 9 / 29 | 14 / 7 / 39 | 3 / 1 / 56 |
| Reused memory, Unseen | 5 / 0 / 0 | 0 / 1 / 4 | 0 / 0 / 5 |
| Reused memory, Shuffled | 47 / 9 / 4 | 18 / 6 / 36 | 4 / 0 / 56 |
| Reused memory, Spread | 45 / 2 / 13 | 26 / 3 / 31 | 18 / 3 / 39 |
| Reused memory, Made up | 9 / 3 / 8 | 5 / 2 / 13 | 3 / 1 / 16 |
| Reused memory, All | 128 / 23 / 54 | 63 / 19 / 123 | 28 / 5 / 172 |

## Spread between rounds

The slowest round less the fastest, as a part of the median, over all races.

|  | Rounds | Half of races below | 9 in 10 below | Worst |
|---|---:|---:|---:|---:|
| goaring | 5 | 4% | 17% | 75% |
| CRoaring | 5 | 2% | 8% | 97% |
| roaring-rs | 5 | 2% | 8% | 206% |
| RoaringBitmap/roaring | 5 | 4% | 12% | 71% |

## Appendix: without Go's garbage collector

Real data, new results. The collector is off during the timed work, which no program could keep up. These are not in any score above.

| Test | goaring | goaring, no GC | RoaringBitmap/roaring | RoaringBitmap/roaring, no GC |
|---|---:|---:|---:|---:|
| and | 0.78 | 0.84 | 0.40 | 0.50 |
| or | 0.74 | 0.85 | 0.33 | 0.45 |
| xor | 0.78 | 0.86 | 0.14 | 0.16 |
| andnot | 0.77 | 0.89 | 0.23 | 0.31 |
| count | 0.95 | 0.93 | 0.50 | 0.49 |
| pairs | 0.76 | 0.94 | 0.29 | 0.38 |
| union-of-all | 1.20 | 1.23 | 0.32 | 0.38 |
| intersection-of-many | 0.85 | 0.99 | 0.36 | 0.43 |
| iterate | 1.34 | 1.25 | 0.47 | 0.47 |
| skip-ahead | 1.09 | 1.07 | 0.76 | 0.89 |
| lookup | 0.69 | 0.66 | 0.62 | 0.61 |
| random-lookup | 1.06 | 1.02 | 0.65 | 0.65 |
| build-sorted | 6.94 | 7.39 | 0.50 | 0.86 |
| build-shuffled | 4.25 | 4.44 | 0.75 | 0.80 |
| write | 0.41 | 0.48 | 0.16 | 0.20 |
| load | 1.14 | 1.31 | 0.30 | 0.42 |
| open | 0.82 | 0.98 | 0.22 | 0.27 |
| **Overall** | 1.07 | 1.15 | 0.37 | 0.44 |
