package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of GAME4_2.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_521900
func sub_521900(a1, a2 *C.nox_mapgen_room_t, a3 C.int) C.int {
	// Adds a link to a2, in the direction a3 (with no checks of it, as in C).
	cnt := (*uint8)(unsafe.Add(unsafe.Pointer(&a1.links_cnt), int(a3)))
	if *cnt >= 8 {
		return 0
	}
	links := unsafe.Add(unsafe.Pointer(&a1.links), 4*8*int(a3))
	*(**C.nox_mapgen_room_t)(unsafe.Add(links, 4*int(*cnt))) = a2
	*cnt++
	return 1
}

//export sub_521AA0
func sub_521AA0(a1 *C.nox_mapgen_room_t, a2 C.int) C.int {
	var v2 C.int
	switch a1.kind {
	case 1:
		return 0
	case 2:
		v2 = 1
	case 3:
		v2 = 0
	case 4:
		v2 = 3
	case 5:
		v2 = 2
	default:
		v2 = C.int(uintptr(unsafe.Pointer(a1)))
	}
	return C.int(bool2int(a2 == v2))
}

//export sub_522300
func sub_522300(a1 C.int, a2 *C.uint32_t) *C.uint32_t {
	// Adds a2 first in the inventory of a1.
	p, it := intPtr(a1), unsafe.Pointer(a2)
	stU32(it, 500, 0)
	stU32(it, 496, ldU32(p, 504))
	if first := ldPtr(p, 504); first != nil {
		stU32(first, 500, uint32(uintptr(it)))
	}
	stU32(p, 504, uint32(uintptr(it)))
	stU32(it, 492, uint32(a1))
	return a2
}

//export nox_xxx_mapGenCheckRoomType_5238F0
func nox_xxx_mapGenCheckRoomType_5238F0(a1 *C.nox_mapgen_room_t) C.int {
	k := a1.kind
	return C.int(bool2int(k == 2 || k == 3 || k == 4 || k == 5))
}

//export sub_523920
func sub_523920(a1 C.int) C.int {
	switch a1 {
	case 3:
		return 1
	case 4:
		return 2
	case 5:
		return 3
	}
	return 0
}

//export sub_523970
func sub_523970(a1 C.int) C.int {
	switch a1 {
	case 2:
		return 3
	case 3:
		return 2
	case 5:
		return 1
	}
	return 0
}

//export nox_xxx_mapGenDecorChkConstaint_5241C0
func nox_xxx_mapGenDecorChkConstaint_5241C0(a1 *C.nox_mapgen_decor_t, a2 *C.nox_mapgen_room_t) C.int {
	v := uint8(a1.occur_constraint)
	return C.int(bool2int(uint8(a2.field_364)&v != 0 || v == 0))
}

//export nox_xxx_mapGenChkDecorFillsRoom_5241F0
func nox_xxx_mapGenChkDecorFillsRoom_5241F0(a1 *C.nox_mapgen_decor_t, a2 *C.nox_mapgen_room_t) C.int {
	v := max(a2.width, a2.height)
	return C.int(bool2int(v >= a1.room_size_min && v <= a1.room_size_max))
}

//export nox_xxx_checkIsKillable_528190
func nox_xxx_checkIsKillable_528190(a1 *C.nox_object_t) C.int {
	hp := ldPtr(unsafe.Pointer(a1), 556)
	if hp == nil {
		return 0
	}
	return C.int(bool2int(ldU16(hp, 0) != 0 || ldU16(hp, 4) == 0))
}

//export sub_528950
func sub_528950(a1, a2 C.int) C.int {
	ud := ldPtr(intPtr(a1), 748)
	n := int(ldU8(ud, 1129))
	for i := 0; i < n; i++ {
		if ldU32(ud, 1132+4*i) == uint32(a2) {
			return 1
		}
	}
	return 0
}

//export nox_xxx_AssignIfGreater_52A420
func nox_xxx_AssignIfGreater_52A420(a1 *C.int, a2 C.int) C.int {
	res := C.int(uint32(a2) + uint32(*a1))
	*a1 = max(res, 1)
	return res
}

//export sub_52BA70
func sub_52BA70(a1 C.int) C.int {
	// Clears the flag 0x100 of the items of the inventory of a kind (0x1001000 or 0x2000000),
	// after one of the other kind.
	if a1 == 0 {
		return 0
	}
	var v2, v3 bool
	for it := ldPtr(intPtr(a1), 504); it != nil; it = ldPtr(it, 496) {
		v4 := ldU32(it, 16)
		if v4&0x100 == 0 {
			continue
		}
		v5 := ldU32(it, 8)
		if v5&0x1001000 != 0 && ldU32(it, 12)&0x7FFE40C != 0 {
			if v3 {
				stU32(it, 16, v4&^0x100)
			} else {
				v2 = true
			}
		} else if v5&0x2000000 != 0 && ldU8(it, 12)&2 != 0 {
			if v2 {
				stU32(it, 16, v4&^0x100)
			} else {
				v3 = true
			}
		}
	}
	return 0
}

//export nox_xxx_isObjectMovable_52E020
func nox_xxx_isObjectMovable_52E020(a1 C.int) C.uint {
	p := intPtr(a1)
	if ldU32(p, 16)&0x8068 != 0 {
		return 0
	}
	return C.uint((^ldU32(p, 8) >> 22) & 1)
}

//export sub_52F650
func sub_52F650(a1 C.int) C.int {
	v := ldPtr(intPtr(a1), 48)
	if v == nil {
		return 1
	}
	return C.int(bool2int(ldU32(v, 16)&0x8020 != 0))
}
