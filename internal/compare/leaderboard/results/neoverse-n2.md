# Leaderboard

- Machine: Neoverse-N2, aarch64, 2 processors
- Compilers: go1.27.5; rustc 1.100.1 (20ddd0171 2026-11-25); cc (Ubuntu 13.3.0-6ubuntu2~24.04.2) 13.3.0
- Libraries: goaring 1.0.0, CRoaring 5.7.1, roaring-rs 0.12.0, RoaringBitmap/roaring 2.36.0
- 2026-12-29

Numbers are speeds against CRoaring on this machine: 2.00 is twice as fast. RULES.md says how they are made.

## Overall, on real data

|  | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result | **1.20** | **1.00** | **0.80** | **0.42** |
| Reused memory | **1.13** | **1.00** | **0.67** | **0.32** |

## New result, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 0.99 | 1.00 | 0.91 | 0.55 |
| or | 0.91 | 1.00 | 0.82 | 0.40 |
| xor | 0.93 | 1.00 | 0.58 | 0.13 |
| andnot | 0.94 | 1.00 | 0.84 | 0.25 |
| count | 1.01 | 1.00 | 0.51 | 0.65 |
| pairs | 1.05 | 1.00 | 0.96 | 0.50 |
| union-of-all | 1.25 | 1.00 | 0.16 | 0.38 |
| intersection-of-many | 1.06 | 1.00 | 1.22 | 0.54 |
| iterate | 1.78 | 1.00 | 0.77 | 0.53 |
| skip-ahead | 1.22 | 1.00 | 1.26 | 0.81 |
| lookup | 0.74 | 1.00 | 1.45 | 0.60 |
| random-lookup | 1.00 | 1.00 | 1.16 | 0.66 |
| build-sorted | 5.80 | 1.00 | 0.89 | 0.49 |
| build-shuffled | 4.81 | 1.00 | 2.14 | 0.80 |
| write | 0.44 | 1.00 | 0.63 | 0.17 |
| load | 1.15 | 1.00 | 0.83 | 0.32 |
| open | 0.82 | 1.00 | 0.38 | 0.25 |

## Reused memory, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 1.79 | 1.00 | 1.05 | 1.07 |
| or | 1.28 | 1.00 | 0.63 | 0.58 |
| xor | 1.18 | 1.00 | 0.47 | 0.09 |
| andnot | 0.75 | 1.00 | 0.68 | 0.23 |
| write | 0.91 | 1.00 | 0.62 | 0.27 |

## By group of data

| Class, group | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result, Real | 1.20 | 1.00 | 0.80 | 0.42 |
| New result, Unseen | 1.26 | 1.00 | 0.97 | 0.56 |
| New result, Shuffled | 1.48 | 1.00 | 1.07 | 0.62 |
| New result, Spread | 2.50 | 1.00 | 0.99 | 0.55 |
| New result, Made up | 1.37 | 1.00 | 1.09 | 0.56 |
| Reused memory, Real | 1.13 | 1.00 | 0.67 | 0.32 |
| Reused memory, Unseen | 1.26 | 1.00 | 0.71 | 0.51 |
| Reused memory, Shuffled | 1.58 | 1.00 | 1.04 | 0.80 |
| Reused memory, Spread | 2.62 | 1.00 | 0.72 | 1.06 |
| Reused memory, Made up | 1.08 | 1.00 | 0.66 | 0.49 |

## Races against CRoaring

Won, tied and lost. A race is one data set in one test, and is won by at least 5%.

| Class, group | goaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|
| New result, Real | 95 / 22 / 87 | 80 / 18 / 106 | 13 / 3 / 188 |
| New result, Unseen | 12 / 2 / 3 | 6 / 2 / 9 | 4 / 0 / 13 |
| New result, Shuffled | 157 / 9 / 38 | 113 / 21 / 70 | 41 / 4 / 159 |
| New result, Spread | 164 / 5 / 35 | 130 / 3 / 71 | 10 / 3 / 191 |
| New result, Made up | 44 / 6 / 18 | 35 / 8 / 25 | 14 / 3 / 51 |
| New result, All | 472 / 44 / 181 | 364 / 52 / 281 | 82 / 13 / 602 |
| Reused memory, Real | 33 / 5 / 22 | 15 / 8 / 37 | 3 / 2 / 55 |
| Reused memory, Unseen | 4 / 0 / 1 | 1 / 0 / 4 | 1 / 0 / 4 |
| Reused memory, Shuffled | 51 / 3 / 6 | 34 / 7 / 19 | 12 / 5 / 43 |
| Reused memory, Spread | 46 / 1 / 13 | 29 / 2 / 29 | 20 / 5 / 35 |
| Reused memory, Made up | 13 / 1 / 6 | 10 / 2 / 8 | 2 / 0 / 18 |
| Reused memory, All | 147 / 10 / 48 | 89 / 19 / 97 | 38 / 12 / 155 |

## Spread between rounds

The slowest round less the fastest, as a part of the median, over all races.

|  | Rounds | Half of races below | 9 in 10 below | Worst |
|---|---:|---:|---:|---:|
| goaring | 5 | 2% | 9% | 74% |
| CRoaring | 5 | 2% | 6% | 81% |
| roaring-rs | 5 | 2% | 5% | 60% |
| RoaringBitmap/roaring | 5 | 4% | 12% | 65% |

## Appendix: without Go's garbage collector

Real data, new results. The collector is off during the timed work, which no program could keep up. These are not in any score above.

| Test | goaring | goaring, no GC | RoaringBitmap/roaring | RoaringBitmap/roaring, no GC |
|---|---:|---:|---:|---:|
| and | 0.99 | 1.09 | 0.55 | 0.70 |
| or | 0.91 | 1.07 | 0.40 | 0.56 |
| xor | 0.93 | 1.07 | 0.13 | 0.16 |
| andnot | 0.94 | 1.09 | 0.25 | 0.36 |
| count | 1.01 | 1.00 | 0.65 | 0.64 |
| pairs | 1.05 | 1.28 | 0.50 | 0.69 |
| union-of-all | 1.25 | 1.27 | 0.38 | 0.45 |
| intersection-of-many | 1.06 | 1.25 | 0.54 | 0.64 |
| iterate | 1.78 | 1.77 | 0.53 | 0.54 |
| skip-ahead | 1.22 | 1.21 | 0.81 | 0.97 |
| lookup | 0.74 | 0.72 | 0.60 | 0.59 |
| random-lookup | 1.00 | 1.00 | 0.66 | 0.66 |
| build-sorted | 5.80 | 6.42 | 0.49 | 0.85 |
| build-shuffled | 4.81 | 5.18 | 0.80 | 0.91 |
| write | 0.44 | 0.52 | 0.17 | 0.22 |
| load | 1.15 | 1.36 | 0.32 | 0.44 |
| open | 0.82 | 0.98 | 0.25 | 0.30 |
| **Overall** | 1.20 | 1.31 | 0.42 | 0.52 |
