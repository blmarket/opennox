package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of the sorts of the pixels, the allowed armors, and the fits of the summons, ported to
// Go. They keep their C names and signatures, for the C code that calls them.

//export sub_48C580
func sub_48C580(a1 *C.pixel8888, num C.int) {
	// Sorts the num pixels a1 (as words), by a selection of the least of the rest for each.
	pix := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), max(int(num), 0))
	for k := 0; k < len(pix); k++ {
		res := pix[k]
		for it := len(pix) - 1; it > k; it-- {
			if res > pix[it] {
				res, pix[it] = pix[it], res
			}
		}
		pix[k] = res
	}
}

//export sub_453710
func sub_453710() C.int {
	// The bits of the 26 armors, but of the types not allowed.
	v0 := int32(-1)
	for v1 := int32(1); v1 != 1<<26; v1 *= 2 {
		if v3 := sub_415CD0(int(v1)); v3 != 0 && nox_xxx_getUnitDefDd10_4E3BA0(v3) == 0 {
			v0 &^= v1
		}
	}
	return C.int(v0)
}

//export sub_4C2F70
func sub_4C2F70() *C.char {
	// Clears the grid of the summons, and fits the summons in it, of the sizes 1, 2 and 4 (at 20).
	// Its result is of none.
	sub_4C2BF0()
	for _, size := range []uint8{1, 2, 4} {
		for j := sub_4C2D60(); j != nil; j = sub_4C2D90(C.int(uintptr(unsafe.Pointer(j)))) {
			if (*summonSlotRec)(unsafe.Pointer(j)).Size == size {
				sub_4C2FD0(C.int(uintptr(unsafe.Pointer(j))))
			}
		}
	}
	return nil
}
