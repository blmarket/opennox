package legacy

/*
#include <stdint.h>
*/
import "C"

// Functions of GAME4_1.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_509FF0
func sub_509FF0(a1 C.int) C.int {
	p := intPtr(a1)
	if ldU8(ldPtr(p, 0), 16)&0x20 != 0 {
		stU32(p, 0, 0)
	}
	return a1
}

//export nox_xxx_monsterActionIsCondition_50A010
func nox_xxx_monsterActionIsCondition_50A010(a1 C.int) C.int {
	return C.int(bool2int(a1 > 39))
}

//export nox_xxx_mobActionGet_50A020
func nox_xxx_mobActionGet_50A020(a1 C.int) C.int {
	return C.int(monsterAction(a1))
}

//export nox_xxx_monsterIsActionScheduled_50A090
func nox_xxx_monsterIsActionScheduled_50A090(a1, a2 C.int) C.int {
	// Whether an action below the current one in the stack is a2.
	ud := ldPtr(intPtr(a1), 748)
	for i := int(int8(ldU8(ud, 544))) - 1; i >= 0; i-- {
		if ldU32(ud, 552+24*i) == uint32(a2) {
			return 1
		}
	}
	return 0
}

//export sub_511CB0
func sub_511CB0(a1 *C.uint32_t, a2 C.int) C.int {
	// The same as sub_4ECDE0.
	return sub_4ECDE0(a1, a2)
}

//export sub_511CE0
func sub_511CE0(a1 *C.uint32_t, a2 C.int) C.int {
	// The same as sub_4ECE10.
	return sub_4ECE10(a1, a2)
}

//export sub_515C80
func sub_515C80(a1 C.int, a2 *C.uint8_t) C.int {
	p := intPtr(a1)
	if p == nil || ldU8(p, 8)&2 == 0 {
		return a1
	}
	ud := ldPtr(p, 748)
	stU8(ud, 1332, uint8(*a2))
	return C.int(uintptr(ud))
}

//export sub_51D300
func sub_51D300(a1, a2 C.int, a3 C.char) C.int {
	// Adds (a2, a3) to the list of up to 31 at 92, unless it is there. The byte of an entry is
	// compared with a3 as in C: unsigned with signed.
	p := intPtr(a1)
	n := int(ldU8(p, 476))
	if n >= 31 || a1 == a2 {
		return 0
	}
	for i := 0; i < n; i++ {
		if ldU32(p, 92+8*i) == uint32(a2) && C.int(ldU8(p, 96+8*i)) == C.int(a3) {
			return 0
		}
	}
	stU32(p, 92+8*n, uint32(a2))
	c := ldU8(p, 476)
	stU8(p, 476, c+1)
	stU8(p, 96+8*int(c), uint8(a3))
	return 1
}
