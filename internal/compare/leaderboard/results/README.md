# Results

The runs behind the tables in [BENCHMARKS.md](../../../../BENCHMARKS.md), of version 1.0.0 on
GitHub's runners on 2026-12-29. Each processor has the report that `run.sh` wrote, and
every row as a compressed CSV file.

| Processor | Report | Rows |
|---|---|---|
| ARM Neoverse V3 | [neoverse-v3.md](neoverse-v3.md) | [neoverse-v3.csv.gz](neoverse-v3.csv.gz) |
| ARM Neoverse N2 | [neoverse-n2.md](neoverse-n2.md) | [neoverse-n2.csv.gz](neoverse-n2.csv.gz) |
| AMD EPYC 9V74 | [epyc-9v74.md](epyc-9v74.md) | [epyc-9v74.csv.gz](epyc-9v74.csv.gz) |
| AMD EPYC 9V45 | [epyc-9v45.md](epyc-9v45.md) | [epyc-9v45.csv.gz](epyc-9v45.csv.gz) |
| Intel Xeon 8573C | [xeon-8573c.md](xeon-8573c.md) | [xeon-8573c.csv.gz](xeon-8573c.csv.gz) |
| Intel Xeon 6975P-C | [xeon-6975p-c.md](xeon-6975p-c.md) | [xeon-6975p-c.csv.gz](xeon-6975p-c.csv.gz) |
| AMD EPYC 7763 | [epyc-7763.md](epyc-7763.md) | [epyc-7763.csv.gz](epyc-7763.csv.gz) |
| Intel Xeon 8370C | [xeon-8370c.md](xeon-8370c.md) | [xeon-8370c.csv.gz](xeon-8370c.csv.gz) |

`ns` is the median time of a test over the rounds, and `speed` is against CRoaring's best time for
it. `counts` says whether the row is the best call of its library, which is the one that scores.
The builds that end in `nogc` ran without Go's garbage collector, for the appendix.

Each is the first run on its processor. The code of those on the Neoverse N2 and the Xeon 8573C was
that of 1.0.0, but its documents were not final yet.
