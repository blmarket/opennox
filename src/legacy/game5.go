package legacy

/*
#include <stdint.h>
*/
import "C"
import "unsafe"

// Functions of GAME5.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_545790
func sub_545790(a1 C.int) C.longlong {
	ud := uint32(uintptr(AsObjectP(intPtr(a1)).UpdateData))
	(*[76]uint32)(intPtr(C.int(ud)))[75] = 0
	(*[92]uint32)(intPtr(C.int(ud)))[91] = 0
	return C.longlong(ud)
}

//export sub_5457C0
func sub_5457C0(a1 C.int) C.int {
	ud := AsObjectP(intPtr(a1)).UpdateData
	currentMonsterAction(ud).Args[0] = uintptr(0)
	return C.int(uintptr(ud))
}

//export sub_545B00
func sub_545B00(a1, a2 C.int) {
	// Puts a2 in the next of the 16 entries at 300, and clears the others with it.
	p := intPtr(a1)
	v := int32((*[92]uint32)(p)[91]) + 1
	(*[92]uint32)(p)[91] = uint32(v)
	if v >= 16 {
		(*[92]uint32)(p)[91] = 0
	}
	monsterWaypoints(p)[asMonsterUpdate(p).Field91] = uint32(a2)
	for i := 0; i < 16; i++ {
		if monsterWaypoints(p)[i] == uint32(a2) && uint32(i) != (*[92]uint32)(p)[91] {
			monsterWaypoints(p)[i] = 0
		}
	}
}

//export sub_5485B0
func sub_5485B0(a1, a2 C.int) C.int {
	ud := AsObjectP(intPtr(a1)).UpdateData
	code := (*[10]uint32)(intPtr(a2))[9]
	n := int(asMonsterUpdate(ud).Field543_0)
	// Native callers can supply an extended list beyond the eight inline slots.
	codes := unsafe.Slice(&asMonsterUpdate(ud).Field535[0], n)
	for i := 0; i < n; i++ {
		if codes[i] == code {
			return 1
		}
	}
	return 0
}

//export nox_xxx_strikeBomber_549BB0
func nox_xxx_strikeBomber_549BB0() C.int { return 1 }

//export nox_xxx_createTrigger_54CA60
func nox_xxx_createTrigger_54CA60(a1 C.int) *C.uint8_t {
	ud := AsObjectP(intPtr(a1)).UpdateData
	for i, v := range []uint8{90, 90, 90, 10, 10, 10} {
		(*[60]uint8)(ud)[54+i] = v
	}
	return (*C.uint8_t)(ud)
}

//export nox_xxx_createMonsterGen_54CA90
func nox_xxx_createMonsterGen_54CA90(a1 C.int) *C.uint32_t {
	ud := AsObjectP(intPtr(a1)).UpdateData
	(*[24]uint32)(ud)[23] = 2
	(*[14]uint32)(ud)[13] = 0xFFFFFFFF
	(*[16]uint32)(ud)[15] = 0xFFFFFFFF
	(*[24]uint32)(ud)[19] = 0xFFFFFFFF
	(*[24]uint32)(ud)[17] = 0xFFFFFFFF
	return (*C.uint32_t)(ud)
}

//export nox_xxx_createRewardMarker_54CAC0
func nox_xxx_createRewardMarker_54CAC0(a1 C.int) *C.uint32_t {
	init := AsObjectP(intPtr(a1)).InitData
	*(*uint32)(init) = 255
	(*[54]uint32)(init)[53] = 0
	return (*C.uint32_t)(init)
}
