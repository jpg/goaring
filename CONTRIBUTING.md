# Contributing

Please open an issue before a large change, so that nobody writes code in vain.

A change needs these:

- **Tests.** Results are checked against a simple model, on random sets. A bug fix comes
  with a test that fails without it. Every statement has to be run by some test, on ARM,
  on x86-64 or with the plain Go code.
- **The plain Go version too.** Each assembly routine has one that gives the same answers.
  `go test -tags goaring_portable ./...` runs it.
- **Checks kept.** A speedup must not drop a check on data from outside.
- **Timings, if it is about speed.** Give before and after from the same machine, on ARM
  and x86-64 where both are touched. [BENCHMARKS.md](BENCHMARKS.md) says how to run them.
- **No dependencies.** Tests that need other libraries go in `internal/compare`, which has
  its own module.

Run `gofmt -l .`, `go vet ./...` and `go test ./...` before you send it. By sending a change you
agree to license it under the [Apache License 2.0](LICENSE).

## Layout

| Files | What they hold |
| --- | --- |
| `bitmap.go`, `build.go`, `ops.go`, `count.go`, `page.go`, `cursor.go`, `encoding.go` | The public API |
| `builder.go` | `Builder`, a set that can be changed |
| `container.go` | The three layouts for 65,536 possible values |
| `memory.go`, `store.go` | Where results go, and which layout they take |
| `kernels.go` | The inner loops in Go, which know nothing of the rest |
| `kernels*_arm64.*`, `neon_arm64.h`, `kernels_other.go` | The same in NEON assembly, and the choice between them |
| `kernels_*amd64.*`, `cpu_amd64.*`, `tables_amd64.go` | The same in AVX2 and AVX-512 assembly, and the choice at start-up |
| `goaring64` | The package for `uint64`: 32-bit sets, by the upper half of their values |
| `internal/compare` | Checks and timings against `RoaringBitmap/roaring`, in its own module |

## Testing

```sh
go test ./...                          # against a simple model
go test -race -short ./...
go test -tags goaring_portable ./...   # the code for big-endian machines
(cd internal/compare && go test -bench . ./...)  # also checks against RoaringBitmap/roaring
```

Each of these runs until you stop it:

```sh
go test -fuzz FuzzOpen                 # damaged data
go test -fuzz FuzzSequence             # operations one after another on shared sets
go test -fuzz FuzzSequence ./goaring64 # the same for 64-bit values
```

The `fuzz` workflow runs each of the fuzz tests for half an hour, on ARM and x86-64.
`internal/compare/lambda/run.sh` times the library on AWS Lambda, in your account.

The tests run every Go statement. No one machine can, so the `test` workflow adds up what
ran on ARM and x86-64, and with the plain Go code, and fails if a statement ran in none.
Some of GitHub's x86-64 machines have no AVX-512. On those the check warns that the
statements for AVX-512 did not run. It cannot see into assembly, which the tests compare with
the plain Go code. The workflow also runs the tests on s390x, 32-bit ARM and WebAssembly.

On an Apple silicon Mac that has Rosetta, `GOARCH=amd64 go test ./...` runs the x86 build. Without
it, build the tests with `GOOS=linux GOARCH=amd64 go test -c` and run them in a Linux container.
Either checks results, not speed, and may not have AVX2 or AVX-512.
