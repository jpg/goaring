// SPDX-License-Identifier: Apache-2.0

//go:build linux

package main

import (
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

// The libraries in the order of the tables, by the names in the results.
var libraries = []struct{ name, title string }{
	{"goaring", "goaring"},
	{"croaring", "CRoaring"},
	{"roaring-rs", "roaring-rs"},
	{"roaring-go", "RoaringBitmap/roaring"},
}

var withoutGC = []struct{ name, title string }{
	{"goaring-nogc", "goaring"}, {"roaring-go-nogc", "RoaringBitmap/roaring"},
}

var classes = []struct{ name, title string }{
	{"new", "New result"}, {"reuse", "Reused memory"},
}

// margin is how much faster one library must be to win a race.
const margin = 1.05

// A race is one data set in one test of one class.
type race struct{ group, set, class, test string }

// An entry is how one build of a library did in a race with one of its calls.
type entry struct {
	build, call string
	times       []float64 // Nanoseconds for the test, by round.
}

func (e *entry) time() float64 { return median(e.times) }

// spread is the difference between the slowest and the fastest round.
func (e *entry) spread() float64 { return (slices.Max(e.times) - slices.Min(e.times)) / e.time() }

type results struct {
	entries map[race]map[string][]*entry // By race and library.
	tests   map[string][]string          // By class, in the order of the harnesses.
}

func median(v []float64) float64 {
	v = slices.Sorted(slices.Values(v))
	return (v[(len(v)-1)/2] + v[len(v)/2]) / 2
}

func geomean(v []float64) float64 {
	sum := 0.0
	for _, x := range v {
		sum += math.Log(x)
	}
	return math.Exp(sum / float64(len(v)))
}

// readResults reads the lines that runAll writes. The time of a process is that
// of all of its passes over the number of repetitions. That is not the median
// pass, because the median would leave out the collections of garbage, which
// fall in some of the passes.
func readResults(path string) (*results, error) {
	lines, err := readLines(path)
	if err != nil {
		return nil, err
	}
	r := &results{map[race]map[string][]*entry{}, map[string][]string{}}
	answers := map[race]string{}
	seen := map[string]bool{}
	for _, line := range lines {
		f := strings.Fields(line)
		if len(f) < 11 || f[0] != "RESULT" {
			return nil, fmt.Errorf("bad line %q", line)
		}
		at := race{strings.ReplaceAll(f[3], "_", " "), f[4], f[5], f[6]}
		if want, ok := answers[at]; ok && want != f[8] {
			return nil, fmt.Errorf("the libraries disagree about %v: %s and %s", at, want, f[8])
		}
		answers[at] = f[8]
		what := strings.Join(f[1:8], " ")
		if seen[what] {
			return nil, fmt.Errorf("two times for %s", what)
		}
		seen[what] = true
		repetitions, err := strconv.Atoi(f[9])
		if err != nil || repetitions < 1 {
			return nil, fmt.Errorf("bad number of repetitions in %q", line)
		}
		total := 0.0 // Nanoseconds in all passes.
		for _, field := range f[10:] {
			ns, err := strconv.ParseFloat(field, 64)
			if err != nil {
				return nil, err
			}
			total += ns
		}
		time := max(total, 1) / float64((len(f)-10)*repetitions)

		library, build := f[2], f[2]
		if build == "croaring-avx2" {
			library = "croaring"
		}
		if r.entries[at] == nil {
			r.entries[at] = map[string][]*entry{}
			if !slices.Contains(r.tests[at.class], at.test) {
				r.tests[at.class] = append(r.tests[at.class], at.test)
			}
		}
		of := r.entries[at][library]
		i := slices.IndexFunc(of, func(e *entry) bool { return e.build == build && e.call == f[7] })
		if i < 0 {
			i = len(of)
			of = append(of, &entry{build: build, call: f[7]})
			r.entries[at][library] = of
		}
		of[i].times = append(of[i].times, time)
	}
	rounds := 0
	for at, by := range r.entries {
		for _, l := range libraries {
			if len(by[l.name]) == 0 {
				return nil, fmt.Errorf("%s has no time for %v", l.title, at)
			}
			for _, e := range by[l.name] {
				if rounds == 0 {
					rounds = len(e.times)
				}
				if len(e.times) != rounds {
					return nil, fmt.Errorf("%s has %d rounds of %v, and others have %d", e.build, len(e.times), at, rounds)
				}
			}
		}
	}
	return r, nil
}

// best returns the fastest of a library's builds and calls.
func (r *results) best(at race, library string) *entry {
	of := r.entries[at][library]
	if len(of) == 0 {
		return nil
	}
	return slices.MinFunc(of, func(a, b *entry) int { return cmp.Compare(a.time(), b.time()) })
}

// speeds returns a library's speeds against CRoaring in all races that match.
func (r *results) speeds(library string, match func(race) bool) []float64 {
	var out []float64
	for at := range r.entries {
		if e := r.best(at, library); e != nil && match(at) {
			out = append(out, r.best(at, "croaring").time()/e.time())
		}
	}
	slices.Sort(out) // So that the rounding of sums does not depend on the order.
	return out
}

// score returns the score of one test.
func (r *results) score(library, group, class, test string) float64 {
	return geomean(r.speeds(library, func(at race) bool {
		return at.group == group && at.class == class && at.test == test
	}))
}

// overall returns the mean of the scores of the tests.
func (r *results) overall(library, group, class string) float64 {
	var scores []float64
	for _, test := range r.tests[class] {
		scores = append(scores, r.score(library, group, class, test))
	}
	return geomean(scores)
}

// table writes a row of cells, after a header if there is one.
type table struct {
	w     io.Writer
	begun bool
}

func (t *table) row(cells ...string) {
	fmt.Fprintf(t.w, "| %s |\n", strings.Join(cells, " | "))
	if !t.begun {
		t.begun = true
		fmt.Fprintf(t.w, "|---|%s\n", strings.Repeat("---:|", len(cells)-1))
	}
}

func number(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }

func report(w io.Writer, path, csvPath string) error {
	r, err := readResults(path)
	if err != nil {
		return err
	}
	if err := r.writeCSV(csvPath); err != nil {
		return err
	}
	header := func(first string) []string {
		cells := []string{first}
		for _, l := range libraries {
			cells = append(cells, l.title)
		}
		return cells
	}

	fmt.Fprint(w, "\nNumbers are speeds against CRoaring on this machine: 2.00 is twice as fast. ",
		"RULES.md says how they are made.\n\n## Overall, on real data\n\n")
	t := table{w: w}
	t.row(header("")...)
	for _, c := range classes {
		cells := []string{c.title}
		for _, l := range libraries {
			cells = append(cells, "**"+number(r.overall(l.name, "Real", c.name))+"**")
		}
		t.row(cells...)
	}

	for _, c := range classes {
		fmt.Fprintf(w, "\n## %s, on real data\n\n", c.title)
		t := table{w: w}
		t.row(header("Test")...)
		for _, test := range r.tests[c.name] {
			cells := []string{test}
			for _, l := range libraries {
				cells = append(cells, number(r.score(l.name, "Real", c.name, test)))
			}
			t.row(cells...)
		}
	}

	fmt.Fprint(w, "\n## By group of data\n\n")
	t = table{w: w}
	t.row(header("Class, group")...)
	for _, c := range classes {
		for _, group := range groups {
			cells := []string{c.title + ", " + group}
			for _, l := range libraries {
				cells = append(cells, number(r.overall(l.name, group, c.name)))
			}
			t.row(cells...)
		}
	}

	fmt.Fprint(w, "\n## Races against CRoaring\n\n",
		"Won, tied and lost. A race is one data set in one test, and is won by at least 5%.\n\n")
	t = table{w: w}
	t.row("Class, group", "goaring", "roaring-rs", "RoaringBitmap/roaring")
	for _, c := range classes {
		for _, group := range append(slices.Clone(groups), "All") {
			cells := []string{c.title + ", " + group}
			for _, l := range libraries {
				if l.name == "croaring" {
					continue
				}
				won, tied, lost := 0, 0, 0
				for _, speed := range r.speeds(l.name, func(at race) bool {
					return at.class == c.name && (group == "All" || at.group == group)
				}) {
					switch {
					case speed >= margin:
						won++
					case speed <= 1/margin:
						lost++
					default:
						tied++
					}
				}
				cells = append(cells, fmt.Sprintf("%d / %d / %d", won, tied, lost))
			}
			t.row(cells...)
		}
	}

	fmt.Fprint(w, "\n## Spread between rounds\n\n",
		"The slowest round less the fastest, as a part of the median, over all races.\n\n")
	t = table{w: w}
	t.row("", "Rounds", "Half of races below", "9 in 10 below", "Worst")
	for _, l := range libraries {
		var spreads []float64
		rounds := 0
		for at := range r.entries {
			e := r.best(at, l.name)
			spreads = append(spreads, e.spread())
			rounds = len(e.times)
		}
		slices.Sort(spreads)
		percent := func(part float64) string {
			return fmt.Sprintf("%.0f%%", 100*spreads[int(part*float64(len(spreads)-1))])
		}
		t.row(l.title, strconv.Itoa(rounds), percent(0.5), percent(0.9), percent(1))
	}

	fmt.Fprint(w, "\n## Appendix: without Go's garbage collector\n\n",
		"Real data, new results. The collector is off during the timed work, which no program could keep up. ",
		"These are not in any score above.\n\n")
	t = table{w: w}
	t.row("Test", "goaring", "goaring, no GC", "RoaringBitmap/roaring", "RoaringBitmap/roaring, no GC")
	appendix := func(name string, score func(library string) float64) {
		t.row(name, number(score("goaring")), number(score("goaring-nogc")),
			number(score("roaring-go")), number(score("roaring-go-nogc")))
	}
	for _, test := range r.tests["new"] {
		appendix(test, func(l string) float64 { return r.score(l, "Real", "new", test) })
	}
	appendix("**Overall**", func(l string) float64 { return r.overall(l, "Real", "new") })
	return nil
}

// writeCSV writes every build and call of every library in every race.
func (r *results) writeCSV(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	out := csv.NewWriter(f)
	out.Write([]string{"class", "group", "set", "test", "library", "build", "call", "ns", "fastest_ns", "slowest_ns",
		"rounds", "speed", "counts", "race"})
	races := slices.SortedFunc(maps.Keys(r.entries), func(a, b race) int {
		return cmp.Or(cmp.Compare(a.class, b.class),
			cmp.Compare(slices.Index(groups, a.group), slices.Index(groups, b.group)), cmp.Compare(a.set, b.set),
			cmp.Compare(slices.Index(r.tests[a.class], a.test), slices.Index(r.tests[b.class], b.test)))
	})
	for _, at := range races {
		reference := r.best(at, "croaring").time()
		for _, l := range append(slices.Clone(libraries), withoutGC...) {
			best := r.best(at, l.name)
			for _, e := range r.entries[at][l.name] {
				speed := reference / e.time()
				counts, outcome := "no", ""
				if e == best {
					counts, outcome = "yes", "tied"
					if speed >= margin {
						outcome = "won"
					} else if speed <= 1/margin {
						outcome = "lost"
					}
				}
				ns := func(v float64) string { return strconv.FormatFloat(v, 'f', 0, 64) }
				out.Write([]string{at.class, at.group, at.set, at.test, l.title, e.build, e.call, ns(e.time()),
					ns(slices.Min(e.times)), ns(slices.Max(e.times)), strconv.Itoa(len(e.times)),
					strconv.FormatFloat(speed, 'f', 3, 64), counts, outcome})
			}
		}
	}
	out.Flush()
	if err := out.Error(); err != nil {
		return err
	}
	return f.Close()
}
