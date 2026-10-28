package cnxz

/*
#include "nxz.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// The codec is a port of the original C code, on the same C structures (nxz.h) and in the same C
// memory. Broken streams make it read and write out of the bounds of its buffers, as the original
// does, so the memory is accessed as in C: through pointers, with no bounds checks.

const (
	nxzSymbols = 274 // 256 bytes, 16 match lengths, table rebuild (272) and end of block (273)
	nxzWindow  = 0x10000
)

// cptr is the pointer in a 32-bit field of a C structure.
func cptr(field *C.uint32_t) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(field))
}

// setCptr stores a pointer in a 32-bit field of a C structure.
func setCptr(field *C.uint32_t, p unsafe.Pointer) {
	*(*unsafe.Pointer)(unsafe.Pointer(field)) = p
}

// at8 and at16 are the byte and the 16-bit value at index i of a C array p, as p[i] in C.
func at8(p unsafe.Pointer, i int32) *byte {
	return (*byte)(unsafe.Add(p, i))
}

func at16(p unsafe.Pointer, i int32) *uint16 {
	return (*uint16)(unsafe.Add(p, 2*i))
}

// memcpy is memcpy of n bytes from src to dst; n is a size_t in C, so a negative one crashes.
func memcpy(dst, src unsafe.Pointer, n int32) {
	copy(unsafe.Slice((*byte)(dst), uint32(n)), unsafe.Slice((*byte)(src), uint32(n)))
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

// newCounts allocates the symbol counts of a Huffman table (sub57DD90).
func newCounts(counts *C.uint32_t) {
	p, _ := alloc.Calloc(nxzSymbols, 2)
	setCptr(counts, p)
}

// freeCounts frees the symbol counts of a Huffman table (sub57DDC0).
func freeCounts(counts *C.uint32_t) {
	alloc.FreePtr(cptr(counts))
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
func countSymbols(counts unsafe.Pointer, ent *[nxzSymbols]uint32) int32 {
	var sum int32
	for i := int32(0); i < nxzSymbols; i++ {
		c := at16(counts, i)
		ent[i] = uint32(i) | uint32(*c)<<16
		v := int16(*c)
		sum += int32(v)
		*c = uint16(v >> 1)
	}
	sortSymbols(ent[:], nxzSymbols)
	return sum
}
