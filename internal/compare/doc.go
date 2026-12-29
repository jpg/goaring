// SPDX-License-Identifier: Apache-2.0

// Package compare checks goaring against github.com/RoaringBitmap/roaring, and
// times the two side by side.
//
// Set GOARING_DATA to a directory of real data sets to use those as well. Each
// .bin file there holds sets as little-endian uint32 numbers: the number of
// sets, then for each its size and its sorted values.
package compare
