# Results

The runs behind the tables in [BENCHMARKS.md](../../../../BENCHMARKS.md), on GitHub's runners on
2026-12-27, a little before version 1.0. Each processor has the report that `run.sh` wrote, and
every row as a compressed CSV file.

| Processor | Report | Rows |
|---|---|---|
| ARM Neoverse V3 | [neoverse-v3.md](neoverse-v3.md) | [neoverse-v3.csv.gz](neoverse-v3.csv.gz) |
| ARM Neoverse N2 | [neoverse-n2.md](neoverse-n2.md) | [neoverse-n2.csv.gz](neoverse-n2.csv.gz) |
| AMD EPYC 9V45 | [epyc-9v45.md](epyc-9v45.md) | [epyc-9v45.csv.gz](epyc-9v45.csv.gz) |
| AMD EPYC 7763 | [epyc-7763.md](epyc-7763.md) | [epyc-7763.csv.gz](epyc-7763.csv.gz) |

`ns` is the median time of a test over the rounds, and `speed` is against CRoaring's best time for
it. `counts` says whether the row is the best call of its library, which is the one that scores.
The builds that end in `nogc` ran without Go's garbage collector, for the appendix.
