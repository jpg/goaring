// SPDX-License-Identifier: Apache-2.0

//go:build linux

package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// A contestant is a library as built and run in one way.
type contestant struct {
	name    string // As in the results.
	program string
	first   []string // Arguments before the mode.
	env     string
	rounds  int // How many of the rounds it is in, on real data only; 0 is all, on all data.
}

// contestants returns those whose programs are in bin.
func contestants(bin string) []contestant {
	self := filepath.Join(bin, "leaderboard")
	all := []contestant{
		{name: "goaring", program: self, first: []string{"goaring"}},
		{name: "roaring-go", program: self, first: []string{"roaring-go"}},
		{name: "croaring", program: filepath.Join(bin, "croaring")},
		{name: "croaring-avx2", program: filepath.Join(bin, "croaring-avx2")},
		{name: "roaring-rs", program: filepath.Join(bin, "roaring-rs")},
		// For the appendix, which is only about real data and needs less precision.
		{name: "goaring-nogc", program: self, first: []string{"goaring"}, env: "BENCH_GC=off", rounds: 2},
		{name: "roaring-go-nogc", program: self, first: []string{"roaring-go"}, env: "BENCH_GC=off", rounds: 2},
	}
	return slices.DeleteFunc(all, func(c contestant) bool {
		_, err := os.Stat(c.program)
		return err != nil
	})
}

// runAll lets every library do every test: once to compare the answers, and then
// in rounds to time them. It writes the lines of the harnesses to a file, each
// after "RESULT", the round, the library, the group and the data set. Spaces in
// the name of a group become underscores.
func runAll(inputs, bin, results string) error {
	cpu := setting("BENCH_CPU", runtime.NumCPU()-1)
	rounds := setting("BENCH_ROUNDS", 5)
	paths, err := filepath.Glob(filepath.Join(inputs, "*", "*.in"))
	if err != nil || len(paths) == 0 {
		return fmt.Errorf("no inputs in %s: %v", inputs, err)
	}
	all := contestants(bin)
	begin := time.Now()

	run := func(c contestant, mode, path string, cpu int) ([]string, error) {
		args := append([]string{"-c", strconv.Itoa(cpu), c.program}, c.first...)
		cmd := exec.Command("taskset", append(args, mode, path)...)
		cmd.Stderr = os.Stderr
		if c.env != "" {
			cmd.Env = append(os.Environ(), c.env)
		}
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("%s on %s: %w", c.name, path, err)
		}
		return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
	}

	check := func(path string, cpu int) error {
		answers := map[string]string{}
		for _, c := range all {
			if c.env != "" {
				continue // The same program as without it.
			}
			lines, err := run(c, "check", path, cpu)
			if err != nil {
				return err
			}
			if err := compareAnswers(answers, c.name+" on "+path, lines); err != nil {
				return err
			}
		}
		return nil
	}
	// Nothing is timed yet, so this uses all processors.
	todo, failed := make(chan string), make(chan error)
	for cpu := range runtime.NumCPU() {
		go func() {
			var errs error
			for path := range todo {
				errs = errors.Join(errs, check(path, cpu))
			}
			failed <- errs
		}()
	}
	for _, path := range paths {
		todo <- path
	}
	close(todo)
	err = nil
	for range runtime.NumCPU() {
		err = errors.Join(err, <-failed)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Every answer agrees (%s).\n", time.Since(begin).Round(time.Second))

	f, err := os.Create(results)
	if err != nil {
		return err
	}
	defer f.Close()
	out := bufio.NewWriter(f)
	order := seed("order of the race")
	for round := 1; round <= rounds; round++ {
		shuffle(paths, &order)
		for _, path := range paths {
			shuffle(all, &order)
			for _, c := range all {
				if c.rounds > 0 && (round > c.rounds || filepath.Base(filepath.Dir(path)) != "Real") {
					continue
				}
				lines, err := run(c, "time", path, cpu)
				if err != nil {
					return err
				}
				group := strings.ReplaceAll(filepath.Base(filepath.Dir(path)), " ", "_")
				set := strings.TrimSuffix(filepath.Base(path), ".in")
				for _, line := range lines {
					fmt.Fprintf(out, "RESULT %d %s %s %s %s\n", round, c.name, group, set, line)
				}
			}
		}
		if err := out.Flush(); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "Round %d of %d is done (%s).\n", round, rounds, time.Since(begin).Round(time.Second))
	}
	return f.Close()
}

// compareAnswers adds the answers in lines to those that other libraries gave,
// and fails if one is different or if there are not as many.
func compareAnswers(answers map[string]string, who string, lines []string) error {
	seen := map[string]bool{}
	first := len(answers) == 0
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			return fmt.Errorf("%s: bad line %q", who, line)
		}
		test, answer := fields[0]+" "+fields[1], fields[3]
		seen[test] = true
		want, ok := answers[test]
		if !ok && first {
			answers[test] = answer
		} else if want != answer {
			return fmt.Errorf("%s: %s (%s) gives %s, but others gave %q", who, test, fields[2], answer, want)
		}
	}
	if len(seen) != len(answers) {
		return fmt.Errorf("%s: %d tests, but others did %d", who, len(seen), len(answers))
	}
	return nil
}

// setting reads a number from the environment.
func setting(name string, otherwise int) int {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil {
		return n
	}
	return otherwise
}

// readLines returns the lines of a file.
func readLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(bytes.TrimSpace(data)), "\n"), nil
}
