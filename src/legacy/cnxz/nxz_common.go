package cnxz

import "unsafe"

const (
	nxzSymbols = 274 // 256 bytes, 16 match lengths, table rebuild (272) and end of block (273)
	nxzWindow  = 0x10000
)

// at8 indexes the input and output buffers, including up to 4 trailing hash bytes past chunk end.
func at8(p unsafe.Pointer, i int32) *byte {
	return (*byte)(unsafe.Add(p, i)) //pointeraudit:ignore Original codec hashes up to 4 trailing bytes past chunk end in native buffer.
}

// shl and shr are shifts by n as x86 does them, with the count taken modulo 32. The C code shifts by
// counts out of 0..31 on broken streams (undefined in C), and gets this.
func shl(v uint32, n int32) uint32 {
	return v << (uint32(n) & 31)
}

func shr(v uint32, n int32) uint32 {
	return v >> (uint32(n) & 31)
}

// rol is __ROL4__.
func rol(v uint32, n int) uint32 {
	return v<<n | v>>(32-n)
}

// sortSymbols sorts n entries of symbols (the low 16 bits) and their counts (the high 16 bits) by
// count, then by symbol, the highest first (sub_57DDE0). Both compare as signed. It is a Shell sort,
// so the order of equal entries is the one it gives.
func sortSymbols(ent []uint32, n int32) {
	for gap := int32(40); gap > 0; gap /= 3 {
		// Entries are numbered from 1.
		for k := gap + 1; k <= n; k++ {
			key := ent[k-1]
			j := k
			for {
				prev := ent[j-gap-1]
				d := int32(int16(prev>>16)) - int32(int16(key>>16))
				if d == 0 {
					d = int32(int16(prev)) - int32(int16(key))
				}
				if d >= 0 {
					break
				}
				ent[j-1] = prev
				j -= gap
				if j <= gap {
					break
				}
			}
			ent[j-1] = key
		}
	}
}

// countSymbols fills ent with the sorted symbols and their counts, halves the counts and returns
// their sum before that (sub_57DEA0).
func countSymbols(counts *nxzCounts, ent *[nxzSymbols]uint32) int32 {
	var sum int32
	for i := int32(0); i < nxzSymbols; i++ {
		c := &counts[i]
		ent[i] = uint32(i) | uint32(*c)<<16
		v := int16(*c)
		sum += int32(v)
		*c = uint16(v >> 1)
	}
	sortSymbols(ent[:], nxzSymbols)
	return sum
}
