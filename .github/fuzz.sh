#!/bin/sh
# Runs one fuzz test for a while:
#
#	.github/fuzz.sh DIRECTORY NAME TIME
#
# go test does not mind if there is no fuzz test by that name, and this does. A failure
# prints its input's file. Keep that under testdata/fuzz with the fix.
set -eu
cd "$1"
if ! go test -list "^$2\$" . | grep -qx "$2"; then
	echo "::error::there is no $2 in $1"
	exit 1
fi
go test -run '^$' -fuzz "^$2\$" -fuzztime "$3" . || { tail -n +1 testdata/fuzz/*/*; exit 1; }
