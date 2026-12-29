// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

package goaring

import "testing"

// eachLevel runs f with the kernels for every level that this machine has. The
// level is for the whole process, so a test that uses this must not be parallel.
// Parallel tests wait until it is over.
func eachLevel(t *testing.T, f func(t *testing.T)) {
	best := cpu
	t.Cleanup(func() { cpu, skewed = best, skewedAt(best) })
	for l, name := range []string{"Go", "AVX2", "AVX512"} {
		if cpu = level(l); cpu > best {
			t.Logf("no %s here", name)
			break
		}
		skewed = skewedAt(cpu)
		t.Run(name, f)
	}
}
