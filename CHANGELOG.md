# Changelog

Versions follow [semantic versioning](https://semver.org).

## 1.0.0 (2026-12-29)

The first release.

- `goaring`: sets of `uint32` values that goroutines can share, with set operations that take
  their destination first, counts, `Cursor`, `Builder`, and the portable Roaring format.
- `goaring64`: the same for `uint64` values, in the portable 64-bit format.
- `AppendSorted` in both, which writes sorted values straight to the format. In
  `goaring64` it takes any integer type, as `FromSorted` does there, and needs little
  memory besides the result.
- `Equal` and `String` methods on `Bitmap` in both, so that go-cmp can compare sets and
  fmt prints their values.
- NEON, AVX2 and AVX-512 assembly for the busiest loops, and plain Go for everything.
