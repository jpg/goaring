#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
#
# Ranks goaring, CRoaring, roaring-rs and the legacy Go library on this machine, by the
# rules in RULES.md. Needs Linux, Go, Rust, a C compiler, curl and 1 GB of disk.
# Everything goes to work/: the report is work/report.md, every row is in
# work/results.csv, and the times of every pass are in work/results.txt.
#
# Settings, from the environment:
#   BENCH_CPU     the processor to use; the last one by default
#   BENCH_ROUNDS  5 by default, and no fewer for results to publish
#   BENCH_MS      about how long to time each test in each round; 8 by default
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p work/bin work/sources

# Downloads. A file is only used if its hash is in SOURCES.sha256.
datasets=https://raw.githubusercontent.com/RoaringBitmap/real-roaring-datasets/929d8088817840f43ffaa8592b49373b5a2d43b2
croaring=https://github.com/RoaringBitmap/CRoaring/releases/download/v5.7.1
# The Go release, as the go command itself downloads it. The version for this
# processor is used on all, because the input has to be the same.
go=https://proxy.golang.org/golang.org/toolchain/@v/v0.0.1-go1.25.0.linux-amd64.zip
while read -r _ name; do
  case $name in
    roaring.*) url=$croaring/$name ;;
    go1.25.0.zip) url=$go ;;
    *) url=$datasets/$name ;;
  esac
  [ -f "work/sources/$name" ] || curl -fsSL --retry 3 -o "work/sources/$name" "$url"
done <SOURCES.sha256
(cd work/sources && sha256sum -c --quiet ../../SOURCES.sha256)

# Everything is fully optimized. On x86-64 it is for processors with AVX2, and the
# libraries find out by themselves whether there is AVX-512. CRoaring is also built
# without that, and gets its faster build in every race. On ARM, C and Rust are
# optimized for this very processor, which Go cannot do.
cflags=(-std=gnu11 -O3 -DNDEBUG -Iwork/sources)
if [ "$(uname -m)" = x86_64 ]; then
  cflags+=(-march=x86-64-v3)
  rustflags=-Ctarget-cpu=x86-64-v3
  export GOAMD64=v3
else
  cflags+=(-mcpu=native)
  rustflags=-Ctarget-cpu=native
fi
build_c() { # OUTPUT FLAGS...
  local out=$1
  shift
  # The warnings of roaring.c are not ours.
  "${CC:-cc}" "${cflags[@]}" "$@" -w -c -o "$out.o" work/sources/roaring.c
  "${CC:-cc}" "${cflags[@]}" "$@" -Wall -Wextra -o "$out" c/harness.c "$out.o"
  rm "$out.o"
}
rm -f work/bin/*
build_c work/bin/croaring
if [ "$(uname -m)" = x86_64 ]; then
  build_c work/bin/croaring-avx2 -DCROARING_COMPILER_SUPPORTS_AVX512=0
fi
RUSTFLAGS=$rustflags cargo build -q --release --locked \
  --manifest-path rust/Cargo.toml --target-dir work/rust
cp work/rust/release/roaring-rs-harness work/bin/roaring-rs
go build -o work/bin/leaderboard .

rm -rf work/inputs
work/bin/leaderboard prepare work/sources work/inputs
(cd work/inputs && sha256sum -c --quiet ../../INPUTS.sha256)

work/bin/leaderboard run work/inputs work/bin work/results.txt
{
  echo "# Leaderboard"
  echo
  echo "- Machine: $(lscpu | sed -n 's/^ *Model name: *//p' | paste -sd, -), $(uname -m), $(nproc) processors"
  echo "- Compilers: $(go version | cut -d' ' -f3); $(rustc --version); $("${CC:-cc}" --version | head -n 1)"
  echo "- Libraries: goaring $(git describe --always --dirty 2>/dev/null || echo unknown), CRoaring 5.7.1, roaring-rs 0.12.0, legacy Go (RoaringBitmap/roaring) 2.36.0"
  echo "- $(date -u +%F)"
  work/bin/leaderboard report work/results.txt work/results.csv
} | tee work/report.md
