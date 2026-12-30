// SPDX-License-Identifier: Apache-2.0
//go:build !goaring_native

package goaring

// Ordinary bitmaps always use the portable cutover.
type workingLayout struct{}

func (*memory) keepBitset(int) bool { return false }

type plan struct{}

func (plan) shape(s shape) shape { return s }
