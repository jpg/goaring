# Leaderboard

- Machine: Intel(R) Xeon(R) 6975P-C, x86_64, 4 processors
- Compilers: go1.27.5; rustc 1.100.1 (20ddd0171 2026-11-25); cc (Ubuntu 13.3.0-6ubuntu2~24.04.1) 13.3.0
- Libraries: goaring 1.0.0, CRoaring 5.7.1, roaring-rs 0.12.0, RoaringBitmap/roaring 2.36.0
- 2026-12-29

Numbers are speeds against CRoaring on this machine: 2.00 is twice as fast. RULES.md says how they are made.

## Overall, on real data

|  | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result | **1.18** | **1.00** | **0.75** | **0.40** |
| Reused memory | **1.14** | **1.00** | **0.66** | **0.34** |

## New result, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 0.83 | 1.00 | 0.75 | 0.41 |
| or | 0.83 | 1.00 | 0.73 | 0.36 |
| xor | 0.85 | 1.00 | 0.55 | 0.15 |
| andnot | 0.86 | 1.00 | 0.78 | 0.25 |
| count | 1.03 | 1.00 | 0.58 | 0.53 |
| pairs | 0.85 | 1.00 | 0.77 | 0.31 |
| union-of-all | 1.25 | 1.00 | 0.14 | 0.36 |
| intersection-of-many | 0.96 | 1.00 | 1.06 | 0.40 |
| iterate | 1.39 | 1.00 | 0.57 | 0.54 |
| skip-ahead | 1.08 | 1.00 | 1.05 | 0.78 |
| lookup | 0.81 | 1.00 | 0.98 | 0.61 |
| random-lookup | 1.26 | 1.00 | 1.67 | 0.66 |
| build-sorted | 6.75 | 1.00 | 1.16 | 0.53 |
| build-shuffled | 4.56 | 1.00 | 2.19 | 0.73 |
| write | 0.49 | 1.00 | 0.67 | 0.19 |
| load | 1.31 | 1.00 | 0.84 | 0.35 |
| open | 0.97 | 1.00 | 0.37 | 0.25 |

## Reused memory, on real data

| Test | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| and | 1.64 | 1.00 | 0.97 | 0.81 |
| or | 1.17 | 1.00 | 0.56 | 0.50 |
| xor | 1.11 | 1.00 | 0.47 | 0.13 |
| andnot | 0.84 | 1.00 | 0.78 | 0.28 |
| write | 1.05 | 1.00 | 0.65 | 0.31 |

## By group of data

| Class, group | goaring | CRoaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|---:|
| New result, Real | 1.18 | 1.00 | 0.75 | 0.40 |
| New result, Unseen | 1.28 | 1.00 | 0.91 | 0.50 |
| New result, Shuffled | 1.37 | 1.00 | 0.87 | 0.44 |
| New result, Spread | 2.66 | 1.00 | 0.99 | 0.62 |
| New result, Made up | 1.22 | 1.00 | 0.84 | 0.58 |
| Reused memory, Real | 1.14 | 1.00 | 0.66 | 0.34 |
| Reused memory, Unseen | 1.59 | 1.00 | 0.76 | 0.55 |
| Reused memory, Shuffled | 1.73 | 1.00 | 0.91 | 0.56 |
| Reused memory, Spread | 2.89 | 1.00 | 0.68 | 1.08 |
| Reused memory, Made up | 1.01 | 1.00 | 0.51 | 0.67 |

## Races against CRoaring

Won, tied and lost. A race is one data set in one test, and is won by at least 5%.

| Class, group | goaring | roaring-rs | RoaringBitmap/roaring |
|---|---:|---:|---:|
| New result, Real | 92 / 18 / 94 | 68 / 12 / 124 | 8 / 3 / 193 |
| New result, Unseen | 12 / 0 / 5 | 5 / 1 / 11 | 1 / 1 / 15 |
| New result, Shuffled | 139 / 12 / 53 | 72 / 15 / 117 | 12 / 3 / 189 |
| New result, Spread | 174 / 4 / 26 | 114 / 16 / 74 | 12 / 19 / 173 |
| New result, Made up | 42 / 5 / 21 | 26 / 8 / 34 | 13 / 5 / 50 |
| New result, All | 459 / 39 / 199 | 285 / 52 / 360 | 46 / 31 / 620 |
| Reused memory, Real | 31 / 11 / 18 | 14 / 7 / 39 | 4 / 0 / 56 |
| Reused memory, Unseen | 5 / 0 / 0 | 1 / 0 / 4 | 0 / 0 / 5 |
| Reused memory, Shuffled | 52 / 4 / 4 | 17 / 5 / 38 | 3 / 1 / 56 |
| Reused memory, Spread | 48 / 1 / 11 | 28 / 2 / 30 | 20 / 8 / 32 |
| Reused memory, Made up | 10 / 1 / 9 | 2 / 5 / 13 | 2 / 2 / 16 |
| Reused memory, All | 146 / 17 / 42 | 62 / 19 / 124 | 29 / 11 / 165 |

## Spread between rounds

The slowest round less the fastest, as a part of the median, over all races.

|  | Rounds | Half of races below | 9 in 10 below | Worst |
|---|---:|---:|---:|---:|
| goaring | 5 | 3% | 8% | 51% |
| CRoaring | 5 | 2% | 5% | 56% |
| roaring-rs | 5 | 2% | 5% | 45% |
| RoaringBitmap/roaring | 5 | 3% | 9% | 59% |

## Appendix: without Go's garbage collector

Real data, new results. The collector is off during the timed work, which no program could keep up. These are not in any score above.

| Test | goaring | goaring, no GC | RoaringBitmap/roaring | RoaringBitmap/roaring, no GC |
|---|---:|---:|---:|---:|
| and | 0.83 | 0.88 | 0.41 | 0.51 |
| or | 0.83 | 0.95 | 0.36 | 0.47 |
| xor | 0.85 | 0.97 | 0.15 | 0.21 |
| andnot | 0.86 | 0.98 | 0.25 | 0.35 |
| count | 1.03 | 1.02 | 0.53 | 0.53 |
| pairs | 0.85 | 1.01 | 0.31 | 0.41 |
| union-of-all | 1.25 | 1.29 | 0.36 | 0.41 |
| intersection-of-many | 0.96 | 1.10 | 0.40 | 0.48 |
| iterate | 1.39 | 1.39 | 0.54 | 0.54 |
| skip-ahead | 1.08 | 1.07 | 0.78 | 0.94 |
| lookup | 0.81 | 0.80 | 0.61 | 0.61 |
| random-lookup | 1.26 | 1.26 | 0.66 | 0.66 |
| build-sorted | 6.75 | 7.52 | 0.53 | 0.89 |
| build-shuffled | 4.56 | 4.69 | 0.73 | 0.78 |
| write | 0.49 | 0.57 | 0.19 | 0.24 |
| load | 1.31 | 1.59 | 0.35 | 0.47 |
| open | 0.97 | 1.16 | 0.25 | 0.30 |
| **Overall** | 1.18 | 1.28 | 0.40 | 0.48 |
