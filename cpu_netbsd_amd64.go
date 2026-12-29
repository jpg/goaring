// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

package goaring

// NetBSD can lose what is in the AVX registers when a signal arrives, so Go itself does
// without them there too: https://go.dev/issue/80285.
func init() { cpu, skewed = levelGo, skewedAt(levelGo) }
