# Rules of the race

A change to these rules goes in the log at the end, with its reason.

## Libraries

goaring, CRoaring 5.7.1 (C), roaring-rs 0.12.0 (Rust) and the legacy Go library
(RoaringBitmap/roaring) 2.36.0, each pinned by hash. Each is built with full
optimization for the processor it runs on. CRoaring is built with and without AVX-512,
and gets the faster of the two for each test. For every test each library uses the
fastest call that its documentation offers for the job, and the calls are listed next to
each other in one table, so that their authors can check them.

## Classes

Libraries differ in what they do with memory, so there are two races and never one
number for both.

- **New result.** Both operands are kept and the result is a new bitmap.
- **Reused memory.** No new memory is needed. goaring writes over an old result and keeps
  both operands. The others have in-place calls, which change the first operand. The copy
  that they need first is not timed, which favours them. When writing to bytes, every
  library writes over those of the set before.

## Data

IDs that count up from zero are what search indexes and column stores have, and they
suit Roaring well. Other IDs are timed as well, and scored separately.

| Group | Sets |
|---|---|
| **Real** | The 12 data sets of the Roaring papers and CRoaring's benchmark. Their IDs are row numbers. |
| **Unseen** | An index of the words in the source code of Go, a line being a document. It is not used while tuning. |
| **Shuffled** | The 12 sets with the row numbers of each shuffled. Sets overlap as before, but values no longer lie together. |
| **Spread** | The 12 sets with each row number replaced by a random 32-bit ID. Roaring is a poor choice for such data, whichever library it is. |
| **Made up** | Half-full bitsets that fit in the cache and ones that do not, long runs, and sparse values. |

Seeds are fixed, and the same bytes go to every library.

## Tests

Those marked * are in CRoaring's own benchmark of real data.

| Test | What is timed |
|---|---|
| and*, or*, xor*, andnot* | each set with the next |
| count* | the size of each intersection, without making it |
| pairs | and, or and count of random pairs of sets, near and far apart in size |
| union of all* | one union of all the sets |
| intersection of many | groups of 4 sets |
| iterate* | every value of every set, in batches where the library has them |
| skip ahead | in every set, the first value that is no smaller than each of up to 1,000 values of the next set, in order |
| lookup* | values at a quarter, half and three quarters of the range, in every set |
| random lookup | 1,000 random values in every set |
| build, sorted | IDs in order, to a bitmap |
| build, shuffled | the same IDs in random order, to a bitmap |
| write | a bitmap to bytes: new ones, or in the second race the same ones for every set |
| load | bytes to a bitmap with memory of its own, with every check that the library has |
| open | the same, but the bitmap may point into the bytes |

A library that has no call for a test is given the best substitute that a user would
write, and the table of calls says so.

## Timing

- One thread, pinned to one core. The libraries take turns, for at least five rounds
  in a new order each time, so that a slow spell does not fall on one of them.
- A result is the median over rounds. The table also gives the spread.
- **Go's garbage collector runs as it does for any program**, during the timed work, for
  both Go libraries. Results with it off are in the appendix.
- C and Rust free their results inside the timed work.
- With reused memory neither is so. Only the operation is timed there, not the copy that
  is made for it nor the end of that copy, so Go collects its garbage between the passes.
- Every library must give the same answer to every test, or there are no results.

## Scores

- One score for each test, class and group of data: the geometric mean, over the data
  sets, of the speed against CRoaring.
- A race is one data set in one test. It is won by at least 5%. Anything closer is a tie.
- The overall score is the geometric mean of the scores of the tests, on real data only.
  Every test counts the same, however many data sets it has.
- All rows are published, lost ones too, with the machine they come from. Nothing is
  compared between machines.

## Log

- 2026-12-22: first version. It replaces roarproof's rules, which hid the cost of
  collecting garbage, built only from sorted IDs, and had no lookups or iteration.
- 2026-12-22: added skip ahead, before it was timed for any library. Search engines read
  posting lists in this way, and no other test did.
- 2026-12-22: added write to the race with reused memory. Writing many sets into one buffer
  is how an index is made. goaring had been timed at this before, and seemed to do well.
- 2026-12-27: the legacy Go library went from 2.34.0 to 2.36.0, released on 2026-12-23. It
  has new NEON code for operations on arrays. Its in-place xor no longer changes its
  argument, so it gets no copy of that any more.
- 2026-12-29: the rules now say that Go's collector does not run during the timed work with
  reused memory, and that C and Rust do not free there. The timing has always been so, and
  only the README said it. The answers of the libraries are now compared by every value in
  order, where it was the number of values and their sum.
