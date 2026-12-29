// SPDX-License-Identifier: Apache-2.0

//go:build linux

package main

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/RoaringBitmap/roaring/v2"
)

// The sizes of the inputs. The limits keep a complete run at about 20 minutes.
const (
	pairCount   = 100     // Half near in size, half far apart. At most 3 for each set.
	probeCount  = 1000    // Random lookups in each set.
	targetCount = 1000    // Values of the next set to skip to, at most.
	groupSize   = 4       // Sets in an intersection of many.
	buildLimit  = 100_000 // IDs that the build tests use from one data set.
	spreadLimit = 100_000 // IDs in one Spread data set.
	spreadLeast = 4       // Sets in one, whatever their size.
	unseenWords = 1000
	unseenLines = 100 // A word is indexed if it is in this many lines.
)

var realSets = []string{
	"census-income", "census-income_srt", "census1881", "census1881_srt",
	"dimension_003", "dimension_008", "dimension_033", "uscensus2000",
	"weather_sept_85", "weather_sept_85_srt", "wikileaks-noquotes", "wikileaks-noquotes_srt",
}

// The groups of data sets. Each is a directory of input files.
var groups = []string{"Real", "Unseen", "Shuffled", "Spread", "Made up"}

// prepare makes every input file in dir from the downloads in src.
func prepare(src, dir string) error {
	write := func(group, name string, sets [][]uint32) error {
		for _, set := range sets {
			if !slices.IsSorted(set) || len(slices.Compact(slices.Clone(set))) != len(set) {
				return fmt.Errorf("%s/%s: a set is not strictly increasing", group, name)
			}
		}
		path := filepath.Join(dir, group, name+".in")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		data, err := encodeInput(sets, seed(group+"/"+name))
		if err != nil {
			return err
		}
		return os.WriteFile(path, data, 0o644)
	}
	for _, name := range realSets {
		sets, err := readReal(filepath.Join(src, name+".zip"))
		if err != nil {
			return err
		}
		if err := write("Real", name, sets); err != nil {
			return err
		}
		if err := write("Shuffled", name, shuffledRows(sets, seed("shuffled "+name))); err != nil {
			return err
		}
		if err := write("Spread", name, spreadRows(sets, seed("spread "+name))); err != nil {
			return err
		}
	}
	words, err := indexSource(filepath.Join(src, "go1.25.0.zip"))
	if err != nil {
		return err
	}
	if err := write("Unseen", "go-source", words); err != nil {
		return err
	}
	for name, sets := range madeUp() {
		if err := write("Made up", name, sets); err != nil {
			return err
		}
	}
	return nil
}

// encodeInput lays out everything that the harnesses need, so that they neither
// choose nor compute any input themselves. A file is seven lists in a row. A list
// is a count and then its items, and an item is a length and then its content,
// all in little-endian 32-bit words. The lists are:
//
//  1. the sets, in the portable Roaring format with run containers where they
//     are smallest, written by RoaringBitmap/roaring. These lengths are in bytes, and
//     the content is padded to whole words.
//  2. the random pairs, as one item: the indexes of two sets, and so on
//  3. the values at a quarter, half and three quarters of the range, as one item
//  4. for each set, random values between 0 and the largest value of any set
//  5. sorted IDs to build sets from
//  6. the same IDs, each item in a random order
//  7. for each set, values from the next one, in order
func encodeInput(sets [][]uint32, r random) ([]byte, error) {
	var out []byte
	word := func(v int) { out = binary.LittleEndian.AppendUint32(out, uint32(v)) }
	list := func(items [][]uint32) {
		word(len(items))
		for _, item := range items {
			word(len(item))
			for _, v := range item {
				word(int(v))
			}
		}
	}

	word(len(sets))
	largest := uint32(0)
	for _, set := range sets {
		if len(set) > 0 {
			largest = max(largest, set[len(set)-1])
		}
		b := roaring.BitmapOf(set...)
		b.RunOptimize()
		data, err := b.ToBytes()
		if err != nil {
			return nil, err
		}
		word(len(data))
		out = append(out, data...)
		out = append(out, make([]byte, -len(data)&3)...)
	}

	list([][]uint32{choosePairs(sets, &r)})
	list([][]uint32{{largest / 4, largest / 2, uint32(3 * uint64(largest) / 4)}})

	probes := make([][]uint32, len(sets))
	for i := range probes {
		probes[i] = make([]uint32, probeCount)
		for j := range probes[i] {
			probes[i][j] = uint32(r.below(uint64(largest) + 1))
		}
	}
	list(probes)

	// Whole sets in a random order until the limit, or a part of the first.
	order := make([]int, len(sets))
	for i := range order {
		order[i] = i
	}
	shuffle(order, &r)
	var ids [][]uint32
	total := 0
	for _, i := range order {
		set := sets[i]
		if len(ids) == 0 {
			set = set[:min(len(set), buildLimit)]
		}
		if total += len(set); total > buildLimit {
			break
		}
		ids = append(ids, set)
	}
	list(ids)
	mixed := make([][]uint32, len(ids))
	for i := range ids {
		mixed[i] = slices.Clone(ids[i])
		shuffle(mixed[i], &r)
	}
	list(mixed)

	targets := make([][]uint32, len(sets))
	for i := range targets {
		next := sets[(i+1)%len(sets)]
		n := min(len(next), targetCount)
		targets[i] = make([]uint32, n)
		for j := range targets[i] {
			targets[i][j] = next[j*len(next)/n]
		}
	}
	list(targets)
	return out, nil
}

// choosePairs returns pairs of indexes: by turns two sets that are neighbours
// when ordered by size, and one set each from the smallest and the largest
// quarter.
func choosePairs(sets [][]uint32, r *random) []uint32 {
	bySize := make([]int, len(sets))
	for i := range bySize {
		bySize[i] = i
	}
	slices.SortStableFunc(bySize, func(a, b int) int { return cmp.Compare(len(sets[a]), len(sets[b])) })
	n, quarter := uint64(len(sets)), uint64(max(1, len(sets)/4))
	var out []uint32
	for i := range min(pairCount, 3*len(sets)) {
		var a, b uint64
		if i%2 == 0 {
			a = r.below(n - 1)
			b = a + 1
		} else {
			a = r.below(quarter)
			b = n - 1 - r.below(quarter)
		}
		if r.below(2) == 0 {
			a, b = b, a
		}
		out = append(out, uint32(bySize[a]), uint32(bySize[b]))
	}
	return out
}

// readReal reads a zip of text files with comma-separated row numbers, a file
// being a set. They are taken in the order of the last number in their names.
func readReal(path string) ([][]uint32, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	numbers := regexp.MustCompile(`\d+`)
	order := func(f *zip.File) int {
		all := numbers.FindAllString(f.Name, -1)
		if len(all) == 0 {
			return -1
		}
		n, _ := strconv.Atoi(all[len(all)-1])
		return n
	}
	files := slices.DeleteFunc(slices.Clone(z.File), func(f *zip.File) bool { return f.FileInfo().IsDir() })
	slices.SortFunc(files, func(a, b *zip.File) int {
		return cmp.Or(cmp.Compare(order(a), order(b)), cmp.Compare(a.Name, b.Name))
	})
	var sets [][]uint32
	for _, f := range files {
		text, err := readMember(f)
		if err != nil {
			return nil, err
		}
		var set []uint32
		for _, field := range strings.FieldsFunc(string(text), func(c rune) bool { return c == ',' || c <= ' ' }) {
			v, err := strconv.ParseUint(field, 10, 32)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", path, f.Name, err)
			}
			set = append(set, uint32(v))
		}
		slices.Sort(set)
		sets = append(sets, slices.Compact(set))
	}
	return sets, nil
}

func readMember(f *zip.File) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

// shuffledRows gives the rows of a data set new numbers from the same range, in
// a random order. A row gets the same number in every set.
func shuffledRows(sets [][]uint32, r random) [][]uint32 {
	largest := uint32(0)
	for _, set := range sets {
		if len(set) > 0 {
			largest = max(largest, set[len(set)-1])
		}
	}
	rows := make([]uint32, uint64(largest)+1)
	for i := range rows {
		rows[i] = uint32(i)
	}
	shuffle(rows, &r)
	return renumber(sets, func(row uint32) uint32 { return rows[row] })
}

// spreadRows gives each row a random 32-bit number of its own. A set of that
// kind takes a container for nearly every ID, so only the first sets are used,
// up to spreadLimit IDs.
func spreadRows(sets [][]uint32, r random) [][]uint32 {
	n, total := 0, 0
	for n < len(sets) && (n < spreadLeast || total+len(sets[n]) <= spreadLimit) {
		total += len(sets[n])
		n++
	}
	var keys [6]uint64
	for i := range keys {
		keys[i] = r.next()
	}
	return renumber(sets[:n], func(row uint32) uint32 {
		// A Feistel network never gives two rows the same number.
		left, right := row>>16, row&0xffff
		for _, key := range keys {
			mix := random(key ^ uint64(right))
			left, right = right, left^uint32(mix.next()>>48)
		}
		return left<<16 | right
	})
}

func renumber(sets [][]uint32, number func(uint32) uint32) [][]uint32 {
	out := make([][]uint32, len(sets))
	for i, set := range sets {
		out[i] = make([]uint32, len(set))
		for j, row := range set {
			out[i][j] = number(row)
		}
		slices.Sort(out[i])
	}
	return out
}

// indexSource indexes the words in the .go files of a Go release. A document is
// a line, and lines are numbered through all files, in the order of their paths.
// Of the words that are in at least unseenLines lines, it returns the
// unseenWords with the smallest hashes, which has nothing to do with their
// meaning or their frequency.
func indexSource(path string) ([][]uint32, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	files := slices.DeleteFunc(slices.Clone(z.File), func(f *zip.File) bool {
		return !strings.HasSuffix(f.Name, ".go")
	})
	slices.SortFunc(files, func(a, b *zip.File) int { return cmp.Compare(a.Name, b.Name) })
	index := map[string][]uint32{}
	word := regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
	line := uint32(0)
	for _, f := range files {
		text, err := readMember(f)
		if err != nil {
			return nil, err
		}
		for l := range bytes.Lines(text) {
			for _, w := range word.FindAll(l, -1) {
				if at := index[string(w)]; len(at) == 0 || at[len(at)-1] != line {
					index[string(w)] = append(at, line)
				}
			}
			line++
		}
	}
	type entry struct {
		hash uint64
		word string
	}
	var words []entry
	for w, lines := range index {
		if len(lines) >= unseenLines {
			h := fnv.New64a()
			h.Write([]byte(w))
			words = append(words, entry{h.Sum64(), w})
		}
	}
	slices.SortFunc(words, func(a, b entry) int {
		return cmp.Or(cmp.Compare(a.hash, b.hash), cmp.Compare(a.word, b.word))
	})
	var sets [][]uint32
	for _, w := range words[:min(len(words), unseenWords)] {
		sets = append(sets, index[w.word])
	}
	return sets, nil
}

// madeUp returns the sets that show one kind of container each.
func madeUp() map[string][][]uint32 {
	out := map[string][][]uint32{}
	for range 8 {
		// Half of all values, up to 64 Ki (8 KiB of memory for each set) and up to
		// 8 Mi (1 MiB for each, 8 MiB together).
		for name, limit := range map[string]uint32{"dense-in-cache": 1 << 16, "dense-in-memory": 1 << 23} {
			r := seed(fmt.Sprint(name, len(out[name])))
			var set []uint32
			for base := uint32(0); base < limit; base += 64 {
				for w := r.next(); w != 0; w &= w - 1 {
					set = append(set, base+uint32(bits.TrailingZeros64(w)))
				}
			}
			out[name] = append(out[name], set)
		}

		// By turns a gap and a run, each of 1 to 1,000 values, up to 4 Mi.
		r := seed(fmt.Sprint("runs", len(out["runs"])))
		var runs []uint32
		for v := r.below(1000) + 1; v < 1<<22; v += r.below(1000) + 1 {
			for end := v + r.below(1000) + 1; v < end; v++ {
				runs = append(runs, uint32(v))
			}
		}
		out["runs"] = append(out["runs"], runs)

		// 200,000 values from the whole range: about 3 in a container.
		r = seed(fmt.Sprint("sparse", len(out["sparse"])))
		sparse := make([]uint32, 200_000)
		for i := range sparse {
			sparse[i] = uint32(r.next() >> 32)
		}
		slices.Sort(sparse)
		out["sparse"] = append(out["sparse"], slices.Compact(sparse))
	}
	return out
}

// random is the splitmix64 generator. It is written out here because the ones
// in Go's library may change.
type random uint64

// seed returns the generator that belongs to a name.
func seed(name string) random {
	h := fnv.New64a()
	h.Write([]byte(name))
	return random(h.Sum64())
}

func (r *random) next() uint64 {
	*r += 0x9e3779b97f4a7c15
	z := uint64(*r)
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

// below returns a number below n.
func (r *random) below(n uint64) uint64 {
	hi, _ := bits.Mul64(r.next(), n)
	return hi
}

func shuffle[T any](s []T, r *random) {
	for i := len(s) - 1; i > 0; i-- {
		j := r.below(uint64(i) + 1)
		s[i], s[j] = s[j], s[i]
	}
}
