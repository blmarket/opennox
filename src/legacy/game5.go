package legacy

/*
#include <stdint.h>
*/
import "C"

// Functions of GAME5.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_545790
func sub_545790(a1 C.int) C.longlong {
	ud := ldU32(intPtr(a1), 748)
	stU32(intPtr(C.int(ud)), 300, 0)
	stU32(intPtr(C.int(ud)), 364, 0)
	return C.longlong(ud)
}

//export sub_5457C0
func sub_5457C0(a1 C.int) C.int {
	ud := ldPtr(intPtr(a1), 748)
	stU32(ud, 24*int(int8(ldU8(ud, 544)))+556, 0)
	return C.int(uintptr(ud))
}

//export sub_545B00
func sub_545B00(a1, a2 C.int) {
	// Puts a2 in the next of the 16 entries at 300, and clears the others with it.
	p := intPtr(a1)
	v := int32(ldU32(p, 364)) + 1
	stU32(p, 364, uint32(v))
	if v >= 16 {
		stU32(p, 364, 0)
	}
	stU32(p, 300+int(int32(4*ldU32(p, 364))), uint32(a2))
	for i := 0; i < 16; i++ {
		if ldU32(p, 300+4*i) == uint32(a2) && uint32(i) != ldU32(p, 364) {
			stU32(p, 300+4*i, 0)
		}
	}
}

//export sub_5485B0
func sub_5485B0(a1, a2 C.int) C.int {
	ud := ldPtr(intPtr(a1), 748)
	code := ldU32(intPtr(a2), 36)
	n := int(ldU8(ud, 2172))
	for i := 0; i < n; i++ {
		if ldU32(ud, 2140+4*i) == code {
			return 1
		}
	}
	return 0
}

//export nox_xxx_strikeBomber_549BB0
func nox_xxx_strikeBomber_549BB0() C.int { return 1 }

//export nox_xxx_createTrigger_54CA60
func nox_xxx_createTrigger_54CA60(a1 C.int) *C.uint8_t {
	ud := ldPtr(intPtr(a1), 748)
	for i, v := range []uint8{90, 90, 90, 10, 10, 10} {
		stU8(ud, 54+i, v)
	}
	return (*C.uint8_t)(ud)
}

//export nox_xxx_createMonsterGen_54CA90
func nox_xxx_createMonsterGen_54CA90(a1 C.int) *C.uint32_t {
	ud := ldPtr(intPtr(a1), 748)
	stU32(ud, 92, 2)
	stU32(ud, 52, 0xFFFFFFFF)
	stU32(ud, 60, 0xFFFFFFFF)
	stU32(ud, 76, 0xFFFFFFFF)
	stU32(ud, 68, 0xFFFFFFFF)
	return (*C.uint32_t)(ud)
}

//export nox_xxx_createRewardMarker_54CAC0
func nox_xxx_createRewardMarker_54CAC0(a1 C.int) *C.uint32_t {
	init := ldPtr(intPtr(a1), 692)
	stU32(init, 0, 255)
	stU32(init, 212, 0)
	return (*C.uint32_t)(init)
}
