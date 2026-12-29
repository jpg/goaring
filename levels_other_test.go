// SPDX-License-Identifier: Apache-2.0

//go:build !amd64 || goaring_portable

package goaring

import "testing"

// eachLevel runs f, along with other tests. Only amd64 has kernels for more than one
// level.
func eachLevel(t *testing.T, f func(t *testing.T)) {
	t.Parallel()
	f(t)
}
