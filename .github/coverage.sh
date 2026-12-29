#!/bin/sh
# Merges coverage profiles and fails if any statement ran in none of them:
#
#	.github/coverage.sh arm64/*.cov x86-64/*.cov
#
# One machine cannot run everything, because each processor has code of its own. If the
# x86 machine that made the profiles had no AVX-512, set NO_AVX512=1. Then statements that
# only run at levelAVX512 give a warning: the first after a test for that level, and those
# that call a function with AVX512 at the end of its name or are in one. Go does not
# measure assembly. The tests compare every kernel with one in plain Go instead.
set -eu
awk -v no_avx512="${NO_AVX512:-}" -v root="$(dirname "$0")/.." '
	# avx512 reports whether the statements from one place to another only run at levelAVX512.
	function avx512(path, from, to,    a, b, n, line, name, before, text) {
		split(from, a, "."); split(to, b, ".")
		while ((getline line < (root "/" path)) > 0 && ++n <= b[1]) {
			if (n <= a[1] && line ~ /^func /) name = line
			if (n < a[1]) { before = line; continue }
			if (n == b[1]) line = substr(line, 1, b[2] - 1)
			if (n == a[1]) { before = before substr(line, 1, a[2] - 1); line = substr(line, a[2]) }
			text = text line "\n"
		}
		close(root "/" path)
		if (!n) { print "::error::cannot read " path; exit 1 }
		return before ~ /(case|==) levelAVX512/ || name text ~ /AVX512\(/
	}
	/^mode:/ { next }
	{ statements[$1] = $2; runs[$1] += $3 }
	END {
		for (block in statements) {
			total += statements[block]
			if (runs[block] || !statements[block]) continue
			path = block; sub(/:.*/, "", path); sub(/^github.com\/[^\/]*\/[^\/]*\//, "", path)
			place = block; sub(/.*:/, "", place); split(place, ends, ",")
			if (no_avx512 && path ~ /amd64/ && avx512(path, ends[1], ends[2])) { excused += statements[block]; continue }
			missed += statements[block]
			printf "::error file=%s,line=%d::no test runs this\n", path, ends[1]
		}
		if (!total) { print "::error::the profiles are empty"; exit 1 }
		if (excused) printf "::warning::this x86 machine has no AVX-512, so %d statements for it did not run\n", excused
		printf "%.2f%% of %d statements ran\n", 100 * (total - missed - excused) / total, total
		exit missed > 0
	}' "$@"
