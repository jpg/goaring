// SPDX-License-Identifier: Apache-2.0

//go:build (386 || amd64 || arm64 || ppc64le || wasm) && !goaring_portable

package goaring

// native says that this machine can use encoded container data where it lies: it
// is little-endian, as the format is, and can load words from any address.
const native = true
