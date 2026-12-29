# The calls that are timed

For each test, what each library runs, in the version that [RULES.md](RULES.md) names.
If you know a faster way that a library's documentation offers, please open an issue.

Where there are several, all are timed, and the library gets its fastest for each data
set. That only helps the other libraries, because goaring has one call for every test.
The names in the results (column `call`) are the ones used here.

| Test | goaring | CRoaring (`roaring_bitmap_…`) | roaring-rs | RoaringBitmap/roaring |
|---|---|---|---|---|
| and, new | `And(nil, a, b)` | `and` | `&a & &b` | `And(a, b)` |
| or, new | `Or(nil, a, b)` | `or` | `&a \| &b` | `Or(a, b)` |
| xor, new | `Xor(nil, a, b)` | `xor` | `&a ^ &b` | `Xor(a, b)` |
| andnot, new | `AndNot(nil, a, b)` | `andnot` | `&a - &b` | `AndNot(a, b)` |
| and, reuse | `And(dst, a, b)` | `and_inplace` | `a &= &b` | `a.And(b)` |
| or, reuse | `Or(dst, a, b)` | `or_inplace` | `a \|= &b` | `a.Or(b)` |
| xor, reuse | `Xor(dst, a, b)` | `xor_inplace` | `a ^= &b` | `a.Xor(b)` |
| andnot, reuse | `AndNot(dst, a, b)` | `andnot_inplace` | `a -= &b` | `a.AndNot(b)` |
| count | `AndCount` | `and_cardinality` | `intersection_len` | `AndCardinality` |
| pairs | `And`, `Or`, `AndCount` | `and`, `or`, `and_cardinality` | `&`, `\|`, `intersection_len` | `And`, `Or`, `AndCardinality` |
| union-of-all | `OrAll(nil, …)` | `or_many`; `or_many_heap` | `MultiOps::union` on references | `FastOr`; `HeapOr` ¹ |
| intersection-of-many | `AndAll(nil, …)` | No call. `and`, then `and_inplace` until empty: in the given order; or smallest set first | `MultiOps::intersection` on references; or `&`, then `&=` until empty, smallest first | `FastAnd`: in the given order; or with the smallest first, as its documentation advises |
| iterate ² | `Cursor.Fill` | `roaring_uint32_iterator_read`; `to_uint32_array` | `Iter::next_many` ⁶; `Iter::next`; `Iter::next_range` | `ManyIterator().NextMany`; `ToExistingArray` |
| skip-ahead ⁷ | `Cursor.Seek`, `Cursor.Next` | `roaring_uint32_iterator_move_equalorlarger` | `Iter::advance_to`, `Iter::next` | `Iterator().AdvanceIfNeeded`, `HasNext`, `PeekNext` |
| lookup | `Contains` | `contains` | `contains` | `Contains` |
| random-lookup | `Contains` | `contains`; `contains_bulk` | `contains` | `Contains` |
| build-sorted ³ | `FromSorted` | `of_ptr` | `from_sorted_iter` | `BitmapOf`, which is `AddMany` |
| build-shuffled ³ | `Of` | `of_ptr`; or `qsort` on a copy, then `of_ptr` | `collect`; or `sort_unstable` on a copy, then `from_sorted_iter` | `BitmapOf`; or `slices.Sort` on a copy, then `BitmapOf` |
| write, new | `MarshalBinary` | `portable_size_in_bytes`, `malloc`, `portable_serialize` | `serialized_size`, `Vec::with_capacity`, `serialize_into` | `ToBytes`; or `WriteTo` to a `bytes.Buffer` with the right capacity |
| write, reuse | `AppendBinary(data[:0])` | `portable_size_in_bytes`, `portable_serialize` | `serialized_size`, `Vec::reserve`, `serialize_into` | `WriteTo` to a `bytes.Buffer` on the same bytes |
| load ⁴ | `UnmarshalBinary` | `portable_deserialize_safe`, `internal_validate` | `deserialize_from` | `ReadFrom`, `Validate`; or `FromBuffer`, `Validate`, `CloneCopyOnWriteContainers` |
| open ⁴ | `Open` | `portable_deserialize_frozen`, `internal_validate` ⁵ | No call. `deserialize_from`, as for load | `FromBuffer`, `Validate`; or `FromUnsafeBytes`, `Validate` |

1. `ParOr` and `ParHeapOr` start goroutines, and the race is for one thread.
2. In batches of 1,024 values, or a whole set at once into memory that is there already.
   The values are not used for anything while the clock runs.
3. The result is not run-optimized for the libraries where that is a separate call.
   goaring always does it.
4. Each library runs every check that it has. They do not all check the same: RoaringBitmap/roaring
   ignores where the data says that each container starts, and goaring gives an
   error if that is wrong. goaring and roaring-rs check in the same call.
5. This call trusts the size in the data. A C program that does not would first call
   `portable_deserialize_size`, which is left out in CRoaring's favour. CRoaring's own
   frozen format may be faster to open, but the same bytes go to every library, and
   these are in the portable format.
6. In version 0.12.0 `next_many` leaves out the values of a run container that is full,
   because their number, 65,536, overflows a `u16`. Where it gives a wrong answer it is
   not timed, and one of the other two calls counts.
7. One iterator reads through each set. It is not moved for a value that is no larger than
   where it already is.

The sets themselves are not built by the libraries. Each loads the same bytes, in which
every container has its smallest form, run containers included. RoaringBitmap/roaring wrote
them, after `RunOptimize`.
