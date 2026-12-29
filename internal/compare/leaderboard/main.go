// SPDX-License-Identifier: Apache-2.0

//go:build linux

// Leaderboard compares four Roaring bitmap libraries by the rules in RULES.md.
// run.sh calls it, and the harnesses for C and Rust, as follows:
//
//	leaderboard prepare SOURCES INPUTS        make the input files
//	leaderboard run INPUTS BIN RESULTS        check the answers, then time
//	leaderboard report RESULTS CSV            rank the libraries as Markdown
//	leaderboard goaring MODE INPUT            run one library on one input
//	leaderboard roaring-go MODE INPUT
//
// The harnesses in c/ and rust/ take the last two arguments as well. MODE is
// "check", to print a digest of every value of every result, or "time". Each
// prints lines of this form, where the times are those of the passes in
// nanoseconds and there are as many repetitions of the test in each pass:
//
//	CLASS TEST CALL ANSWER REPETITIONS TIME...
package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "leaderboard:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 3 && args[0] == "prepare" {
		return prepare(args[1], args[2])
	}
	if len(args) == 4 && args[0] == "run" {
		return runAll(args[1], args[2], args[3])
	}
	if len(args) == 3 && args[0] == "report" {
		return report(os.Stdout, args[1], args[2])
	}
	if len(args) == 3 && (args[1] == "check" || args[1] == "time") {
		switch args[0] {
		case "goaring":
			return harness(goaringTests, args[1], args[2])
		case "roaring-go":
			return harness(roaringTests, args[1], args[2])
		}
	}
	return fmt.Errorf("unknown arguments %q; see main.go", args)
}
