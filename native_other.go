// SPDX-License-Identifier: Apache-2.0

//go:build !(386 || amd64 || arm64 || ppc64le || wasm) || goaring_portable

package goaring

// native is false, so opening encoded data copies and converts it. The
// goaring_portable build tag selects this on any machine, for testing.
const native = false
