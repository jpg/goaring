# Leaderboard

- Machine: AMD EPYC 9V45 96-Core Processor, x86_64, 2 processors
- Compilers: go1.27.5; rustc 1.100.1 (20ddd0171 2026-11-25); cc (Ubuntu 13.3.0-6ubuntu2~24.04.1) 13.3.0
- Libraries: goaring of 2026-12-27, before 1.0, CRoaring 5.7.1, roaring-rs 0.12.0, legacy Go (RoaringBitmap/roaring) 2.36.0
- 2026-12-27

Numbers are speeds against CRoaring on this machine: 2.00 is twice as fast. RULES.md says how they are made.

## Overall, on real data

|  | goaring | CRoaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|---:|
| New result | **1.18** | **1.00** | **0.74** | **0.36** |
| Reused memory | **1.14** | **1.00** | **0.62** | **0.29** |

## New result, on real data

| Test | goaring | CRoaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|---:|
| and | 0.85 | 1.00 | 0.79 | 0.38 |
| or | 0.87 | 1.00 | 0.65 | 0.34 |
| xor | 0.90 | 1.00 | 0.50 | 0.15 |
| andnot | 0.89 | 1.00 | 0.74 | 0.23 |
| count | 0.95 | 1.00 | 0.55 | 0.44 |
| pairs | 0.85 | 1.00 | 0.76 | 0.28 |
| union-of-all | 1.51 | 1.00 | 0.15 | 0.40 |
| intersection-of-many | 0.76 | 1.00 | 0.85 | 0.32 |
| iterate | 1.48 | 1.00 | 0.57 | 0.40 |
| skip-ahead | 1.09 | 1.00 | 1.01 | 0.72 |
| lookup | 0.64 | 1.00 | 0.94 | 0.60 |
| random-lookup | 1.18 | 1.00 | 1.81 | 0.69 |
| build-sorted | 7.51 | 1.00 | 1.21 | 0.49 |
| build-shuffled | 6.13 | 1.00 | 2.51 | 0.71 |
| write | 0.43 | 1.00 | 0.64 | 0.15 |
| load | 1.33 | 1.00 | 0.84 | 0.30 |
| open | 1.00 | 1.00 | 0.39 | 0.23 |

## Reused memory, on real data

| Test | goaring | CRoaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|---:|
| and | 1.68 | 1.00 | 1.01 | 0.79 |
| or | 1.26 | 1.00 | 0.50 | 0.49 |
| xor | 1.17 | 1.00 | 0.41 | 0.10 |
| andnot | 0.86 | 1.00 | 0.69 | 0.24 |
| write | 0.88 | 1.00 | 0.64 | 0.23 |

## By group of data

| Class, group | goaring | CRoaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|---:|
| New result, Real | 1.18 | 1.00 | 0.74 | 0.36 |
| New result, Unseen | 1.27 | 1.00 | 0.94 | 0.49 |
| New result, Shuffled | 1.40 | 1.00 | 0.90 | 0.43 |
| New result, Spread | 2.38 | 1.00 | 0.95 | 0.59 |
| New result, Made up | 1.42 | 1.00 | 0.90 | 0.59 |
| Reused memory, Real | 1.14 | 1.00 | 0.62 | 0.29 |
| Reused memory, Unseen | 1.66 | 1.00 | 0.75 | 0.47 |
| Reused memory, Shuffled | 1.76 | 1.00 | 0.94 | 0.53 |
| Reused memory, Spread | 2.79 | 1.00 | 0.74 | 1.05 |
| Reused memory, Made up | 1.12 | 1.00 | 0.56 | 0.70 |

## Races against CRoaring

Won, tied and lost. A race is one data set in one test, and is won by at least 5%.

| Class, group | goaring | roaring-rs | Legacy Go |
|---|---:|---:|---:|
| New result, Real | 91 / 16 / 97 | 69 / 13 / 122 | 8 / 5 / 191 |
| New result, Unseen | 9 / 5 / 3 | 5 / 1 / 11 | 1 / 0 / 16 |
| New result, Shuffled | 138 / 17 / 49 | 74 / 14 / 116 | 15 / 4 / 185 |
| New result, Spread | 168 / 6 / 30 | 114 / 17 / 73 | 18 / 4 / 182 |
| New result, Made up | 39 / 5 / 24 | 22 / 8 / 38 | 14 / 2 / 52 |
| New result, All | 445 / 49 / 203 | 284 / 53 / 360 | 56 / 15 / 626 |
| Reused memory, Real | 32 / 5 / 23 | 13 / 6 / 41 | 3 / 1 / 56 |
| Reused memory, Unseen | 5 / 0 / 0 | 0 / 1 / 4 | 0 / 0 / 5 |
| Reused memory, Shuffled | 51 / 1 / 8 | 20 / 6 / 34 | 4 / 1 / 55 |
| Reused memory, Spread | 48 / 2 / 10 | 28 / 2 / 30 | 19 / 6 / 35 |
| Reused memory, Made up | 12 / 3 / 5 | 2 / 2 / 16 | 4 / 3 / 13 |
| Reused memory, All | 148 / 11 / 46 | 63 / 17 / 125 | 30 / 11 / 164 |

## Spread between rounds

The slowest round less the fastest, as a part of the median, over all races.

|  | Rounds | Half of races below | 9 in 10 below | Worst |
|---|---:|---:|---:|---:|
| goaring | 5 | 7% | 20% | 86% |
| CRoaring | 5 | 6% | 14% | 111% |
| roaring-rs | 5 | 6% | 16% | 250% |
| Legacy Go | 5 | 8% | 20% | 90% |

## Appendix: without Go's garbage collector

Real data, new results. The collector is off during the timed work, which no program could keep up. These are not in any score above.

| Test | goaring | goaring, no GC | Legacy Go | Legacy Go, no GC |
|---|---:|---:|---:|---:|
| and | 0.85 | 0.90 | 0.38 | 0.49 |
| or | 0.87 | 0.92 | 0.34 | 0.45 |
| xor | 0.90 | 0.97 | 0.15 | 0.20 |
| andnot | 0.89 | 0.97 | 0.23 | 0.31 |
| count | 0.95 | 0.95 | 0.44 | 0.44 |
| pairs | 0.85 | 1.05 | 0.28 | 0.37 |
| union-of-all | 1.51 | 1.55 | 0.40 | 0.48 |
| intersection-of-many | 0.76 | 0.92 | 0.32 | 0.38 |
| iterate | 1.48 | 1.47 | 0.40 | 0.40 |
| skip-ahead | 1.09 | 1.10 | 0.72 | 0.87 |
| lookup | 0.64 | 0.64 | 0.60 | 0.60 |
| random-lookup | 1.18 | 1.21 | 0.69 | 0.70 |
| build-sorted | 7.51 | 8.70 | 0.49 | 0.89 |
| build-shuffled | 6.13 | 6.57 | 0.71 | 0.77 |
| write | 0.43 | 0.42 | 0.15 | 0.18 |
| load | 1.33 | 1.40 | 0.30 | 0.41 |
| open | 1.00 | 1.18 | 0.23 | 0.28 |
| **Overall** | 1.18 | 1.27 | 0.36 | 0.44 |
