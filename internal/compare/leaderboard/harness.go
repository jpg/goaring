// SPDX-License-Identifier: Apache-2.0

//go:build linux

package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

// c/harness.c and rust/src/main.rs do the same as this file, goaring.go and
// roaring.go. Keep them alike.

// batch is how many values the iteration tests ask for at once.
const batch = 1024

// input is an input file; encodeInput describes it. Its lists point into a
// mapping of the file, so they are not on Go's heap. There they would make
// collections rarer, and the Go libraries faster than they are.
type input struct {
	encoded  [][]byte
	pairs    []uint32
	quarters []uint32
	probes   [][]uint32
	sorted   [][]uint32
	shuffled [][]uint32
	targets  [][]uint32
}

func readInput(path string) (*input, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	data, err := syscall.Mmap(int(f.Fd()), 0, int(info.Size()), syscall.PROT_READ, syscall.MAP_PRIVATE|syscall.MAP_POPULATE)
	if err != nil {
		return nil, err
	}
	words := unsafe.Slice((*uint32)(unsafe.Pointer(&data[0])), len(data)/4)
	take := func(n uint32) []uint32 {
		part := words[:n:n]
		words = words[n:]
		return part
	}
	list := func() [][]uint32 {
		items := make([][]uint32, take(1)[0])
		for i := range items {
			items[i] = take(take(1)[0])
		}
		return items
	}
	in := &input{encoded: make([][]byte, take(1)[0])}
	for i := range in.encoded {
		n := take(1)[0]
		part := take((n + 3) / 4)
		in.encoded[i] = unsafe.Slice((*byte)(unsafe.Pointer(&part[0])), n)
	}
	in.pairs = list()[0]
	in.quarters = list()[0]
	in.probes = list()
	in.sorted = list()
	in.shuffled = list()
	in.targets = list()
	return in, nil
}

// A test is one way to do one test of RULES.md with one library.
type test struct {
	class string // "new" or "reuse".
	name  string
	call  string        // The calls that it times, as in CALLS.md.
	body  func() uint64 // Does the test once and returns the answer.
}

// While the clock runs, a body makes and drops its results and nothing else.
// For an answer it is called once more, and counts or adds up the results too.
type answers int

const (
	noAnswer    answers = iota
	countAnswer         // The number of values in each result.
	fullAnswer          // Every value of each result.
)

var answer answers

// measured is the time that the tests of the reuse class have taken. They keep
// it themselves, because they get their operands ready in between.
var measured time.Duration

func mix(sum, next uint64) uint64 { return sum*31 + next }

// digest adds the next value of a result to the digest of those before it, which starts
// with their number. A sum would be the same for the values 1 and 4 as for 2 and 3.
func digest(before uint64, v uint32) uint64 {
	h := (before + uint64(v) + 1) * 0x9e3779b97f4a7c15
	return h ^ h>>32
}

// digestBatch adds a batch of an iteration. Its answer does not depend on how the
// values are divided into batches.
func digestBatch(sum uint64, values []uint32) uint64 {
	if answer != fullAnswer {
		return sum + uint64(len(values))
	}
	for _, v := range values {
		sum = digest(sum, v)
	}
	return sum
}

func digestBytes(data []byte) uint64 {
	if answer != fullAnswer {
		return uint64(len(data)) * uint64(answer)
	}
	h := uint64(len(data))
	for _, c := range data {
		h = h*31 + uint64(c)
	}
	return h
}

// rewritten is the body of a test that writes n sets, each over the bytes of the one
// before. write appends set i to data, which is empty. Nothing else happens in the timed
// runs, so the clock is only read once for all of the sets.
func rewritten(write func(data []byte, i int) []byte, n int) func() uint64 {
	var data []byte
	return func() (sum uint64) {
		start := time.Now()
		for i := range n {
			data = write(data[:0], i)
			sum = mix(sum, digestBytes(data))
		}
		measured += time.Since(start)
		return sum
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func harness(tests func(*input) []test, mode, path string) error {
	in, err := readInput(path)
	if err != nil {
		return err
	}
	collect := os.Getenv("BENCH_GC") != "off"
	if !collect {
		debug.SetGCPercent(-1)
	}
	ms, err := strconv.Atoi(os.Getenv("BENCH_MS"))
	if err != nil || ms <= 0 {
		ms = 8
	}
	target := time.Duration(ms) * time.Millisecond

	for _, t := range tests(in) {
		answer = countAnswer
		if mode == "check" {
			answer = fullAnswer
		}
		fmt.Printf("%s %s %s %d", t.class, t.name, t.call, t.body())
		answer = noAnswer
		if mode == "time" {
			repetitions, passes := t.time(target, collect)
			fmt.Printf(" %d", repetitions)
			for _, took := range passes {
				fmt.Printf(" %d", took.Nanoseconds())
			}
		}
		fmt.Println()
	}
	return nil
}

// time runs the test once to see how long it takes and then in five passes that
// together take about as long as target. A test that takes long by itself has two
// passes of one repetition, and the first run is one of them.
//
// Go's collector runs as it does for any program. A test that makes garbage goes
// on until there have been three collections, or for four times the target, so
// that its time has its share of them. The tests of the reuse class are the
// exception: most of their garbage is the copies, which are not to be timed, so
// it is collected between the passes.
func (t test) time(target time.Duration, collect bool) (repetitions int, passes []time.Duration) {
	const collections = 3
	if collect && t.class == "reuse" {
		defer debug.SetGCPercent(debug.SetGCPercent(-1))
		collect = false
	}
	pass := func(repetitions int) (took, wall time.Duration) {
		if !collect {
			runtime.GC()
		}
		measured = 0
		start := time.Now()
		for range repetitions {
			t.body()
		}
		wall = time.Since(start)
		if t.class == "reuse" {
			return measured, wall
		}
		return wall, wall
	}

	runtime.GC() // Do not charge a test for the garbage of the one before.
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	took, once := pass(1)
	runtime.ReadMemStats(&after)
	garbage := after.Mallocs - before.Mallocs
	least := 5
	if once > target/2 {
		repetitions, least = 1, 2
		passes = append(passes, took)
	} else {
		repetitions = max(int(target/5/max(once, 1)), 1)
		runtime.GC()
		runtime.ReadMemStats(&before)
	}
	for total := time.Duration(0); ; {
		if len(passes) >= least {
			runtime.ReadMemStats(&after)
			if !collect || garbage < 10 || after.NumGC-before.NumGC >= collections || total > 4*target {
				return repetitions, passes
			}
		}
		took, wall := pass(repetitions)
		passes = append(passes, took)
		total += wall
	}
}
