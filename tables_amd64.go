// SPDX-License-Identifier: Apache-2.0

//go:build !goaring_portable

package goaring

//lint:file-ignore U1000 Only the assembly uses these.

// Constants for the assembly. Those of 32 bits are pairs of lanes.
var (
	lanes1     uint32 = 1<<16 | 1
	one        uint32 = 1
	lanes15    uint32 = 15<<16 | 15
	lowWords   uint32 = 1<<16 - 1
	lowNibbles uint32 = 0x0f0f0f0f
	eight      uint32 = 8

	upTo8 = [8]uint32{0, 1, 2, 3, 4, 5, 6, 7}

	// byteIota has i in byte i, and reversed has 31-i in lane i.
	byteIota, reversed = func() (up [64]uint8, down [32]uint16) {
		for i := range up {
			up[i] = uint8(i)
		}
		for i := range down {
			down[i] = uint16(31 - i)
		}
		return up, down
	}()

	// nibbleCounts[i] is the number of bits set in i.
	nibbleCounts = [16]uint8{0, 1, 1, 2, 1, 2, 2, 3, 1, 2, 2, 3, 2, 3, 3, 4}

	// Byte shuffles. The first two move the values in each half of a vector of 8
	// round by one place and by three, and the last reverses all 8.
	turnOne   = [16]uint8{2, 3, 4, 5, 6, 7, 0, 1, 10, 11, 12, 13, 14, 15, 8, 9}
	turnThree = [16]uint8{6, 7, 0, 1, 2, 3, 4, 5, 14, 15, 8, 9, 10, 11, 12, 13}
	turnRound = [16]uint8{14, 15, 12, 13, 10, 11, 8, 9, 6, 7, 4, 5, 2, 3, 0, 1}
)

// compact[m] is the byte shuffle that moves the lanes whose bits are set in m to
// the front, and compactLen[m] is how many there are.
var compact, compactLen = func() (shuffle [256][16]uint8, n [256]uint8) {
	for m := range shuffle {
		for lane := range uint8(8) {
			if m>>lane&1 != 0 {
				shuffle[m][2*n[m]] = 2 * lane
				shuffle[m][2*n[m]+1] = 2*lane + 1
				n[m]++
			}
		}
	}
	return shuffle, n
}()
