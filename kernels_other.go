// SPDX-License-Identifier: Apache-2.0

//go:build !(amd64 || arm64) || goaring_portable

package goaring

func combine(o op, dst, x, y *words) int               { return combineGo(o, dst, x, y) }
func combineEight(o op, dst *words, xs *[8]*words) int { return combineEightGo(o, dst, xs) }
func andCount(x, y *words) int                         { return andCountGo(x, y) }
func popcount(w []uint64) int                          { return popcountGo(w) }

// recount: popcount is not fast enough here to count a bitset again.
const recount = containerSpan + 1

func bitsRunCount(w *words) int          { return bitsRunCountGo(w) }
func extract(dst []uint16, w *words) int { return extractGo(dst, w, 0) }

// skewed is how many times longer one array must be before searching it for each
// value of the other beats merging the two.
const skewed = 32

func mergeAnd(dst, x, y []uint16) int    { return mergeAndGo(dst, x, y) }
func mergeAndCount(x, y []uint16) int    { return mergeAndCountGo(x, y) }
func mergeAndNot(dst, x, y []uint16) int { return mergeAndNotGo(dst, x, y) }
func mergeOr(dst, x, y []uint16) int     { return mergeOrGo(dst, x, y) }
func mergeXor(dst, x, y []uint16) int    { return mergeXorGo(dst, x, y) }

func bitsToRuns(dst []run, w *words) int { return bitsToRunsGo(dst, w) }

func setBits(w *words, a []uint16)                          { setBitsGo(w, a) }
func addBits(w *words, a []uint16, n int) int               { return addBitsGo(w, a, n) }
func flipBits(w *words, a []uint16, n int) int              { return flipBitsGo(w, a, n) }
func removeBits(w *words, a []uint16, n int) int            { return removeBitsGo(w, a, n) }
func filterBits(dst, a []uint16, w *words, want uint64) int { return filterBitsGo(dst, a, w, want) }
func countBits(a []uint16, w *words) int                    { return countBitsGo(a, w) }

func has(a []uint16, v uint16) bool { return hasGo(a, v) }

func placeKey(keys []uint16, key uint16) int { return placeGo(keys, key) }

func increasing(a []uint16) bool                          { return increasingGo(a) }
func sortedRunCount(values []uint32) (n int, sorted bool) { return sortedRunCountGo(values) }
func narrow(dst []uint16, values []uint32)                { narrowGo(dst, values) }

func checkRuns(rs []run) (card int, ok bool) { return checkRunsGo(rs) }

func widen(dst []uint32, a []uint16, base uint32)                    { widenGo(dst, a, base) }
func countUp(dst []uint32, v uint32)                                 { countUpGo(dst, v) }
func fillRuns([]uint32, []run, uint32) (k, i int)                    { return 0, 0 }
func fillWords(_ []uint32, _ *words, from int, _ uint32) (k, to int) { return 0, from }
