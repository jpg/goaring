# Leaderboard

`./run.sh` races goaring against CRoaring 5.7.1 (C), roaring-rs 0.12.0 (Rust) and the
legacy Go library (RoaringBitmap/roaring) 2.36.0 on the Linux machine it runs on. It
takes about 20 minutes and writes `work/report.md`, and every row to `work/results.csv`.

- [RULES.md](RULES.md) has the rules, and a log of every change to them.
- [CALLS.md](CALLS.md) lists the calls that are timed, for each library.
- [results](results) has the reports and every row of the runs in
  [BENCHMARKS.md](../../../BENCHMARKS.md), one for each processor.

| File | What it does |
|---|---|
| `run.sh` | Downloads (by hash), builds, and runs the rest |
| `prepare.go` | Makes the input files. They hold everything that is random. |
| `harness.go`, `goaring.go`, `roaring.go` | Time the two Go libraries |
| `c/harness.c` | Times CRoaring |
| `rust/src/main.rs` | Times roaring-rs |
| `run.go` | Compares the answers, then runs the harnesses in turns |
| `report.go` | Makes the report and the CSV file |

## How a time is made

A harness takes one library and one data set. It runs each test to get its answer,
which also warms it up, then to see how long it takes, and then in five passes of about
2 ms. A test that takes more than 4 ms has two passes of one repetition. The time is
that of all passes together, divided by the repetitions, and the result is the median
over the rounds, each a new process.

A median over the passes would hide Go's garbage collector, which is at work in only some
of them. For the same reason a test that makes garbage in Go goes on until there have
been three collections, or for 32 ms. In place, most of the garbage is the copies that
are not to be timed, so there it is collected between the passes.

Before anything is timed, all libraries do every test once, and a digest of every value of
every result, in order, has to be the same. For lookups that is the number of hits, and
for skipping ahead the sum of the values.

## What the rules leave open

- `pairs` is one test: an intersection, a union and a count for each of up to 100 pairs, or 3 times
  as many as there are sets.
- `random-lookup` takes values between 0 and the largest ID in the data set, whether they
  are in the set or not. There are different ones for each set.
- `skip-ahead` takes the values from the next set, as an intersection of the two would, and
  the last set takes them from the first. If there are more than 1,000 they are spread
  evenly over that set.
- The four set operations and writing are the only tests with reused memory. All others count as new
  results.
- The sets are loaded from bytes and not built, and each data set has a process of its
  own, so the memory of every library is as tidy as it gets.
- Building uses up to 100,000 IDs of each data set.
- A Spread data set has the first sets of the real one, up to 100,000 IDs but at least
  four sets. All of them would take hours.
- The index of Go's source has 1,000 of the words that are in at least 100 lines, chosen
  by the hash of the word.

## Settings

`BENCH_CPU` is the processor to use, `BENCH_ROUNDS` the number of rounds (5) and `BENCH_MS`
about how long a test runs in each (8). A new input, after a change to `prepare.go`, needs
a new `INPUTS.sha256`.
