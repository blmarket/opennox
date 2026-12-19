package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

// Functions of GAME4_2.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_521900
func sub_521900(a1, a2 *C.nox_mapgen_room_t, a3 C.int) C.int {
	// Adds a link to a2, in the direction a3 (with no checks of it, as in C).
	cnt := &a1.links_cnt[a3]
	if *cnt >= 8 {
		return 0
	}
	a1.links[a3][*cnt] = a2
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
	(*[126]uint32)(it)[125] = 0
	(*[126]uint32)(it)[124] = uint32(uintptr(unsafe.Pointer(AsObjectP(p).InvFirstItem)))
	if first := unsafe.Pointer(AsObjectP(p).InvFirstItem); first != nil {
		(*[126]uint32)(first)[125] = uint32(uintptr(it))
	}
	(*[127]uint32)(p)[126] = uint32(uintptr(it))
	(*[126]uint32)(it)[123] = uint32(a1)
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
	hp := unsafe.Pointer(AsObjectP(unsafe.Pointer(a1)).HealthData)
	if hp == nil {
		return 0
	}
	return C.int(bool2int(*(*uint16)(hp) != 0 || (*server.HealthData)(hp).Max == 0))
}

//export sub_528950
func sub_528950(a1, a2 C.int) C.int {
	ud := AsObjectP(intPtr(a1)).UpdateData
	// Native membership checks use the count byte even when it extends
	// past the 16 normal slots into the following words of the update block.
	data := asMonsterUpdate(ud)
	refs := unsafe.Slice(&data.ObjectRefs[0], data.Field282_1)
	for _, ref := range refs {
		if ref == uint32(a2) {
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
	for it := unsafe.Pointer(AsObjectP(intPtr(a1)).InvFirstItem); it != nil; it = unsafe.Pointer(AsObjectP(it).InvNextItem) {
		v4 := uint32(AsObjectP(it).ObjFlags)
		if v4&0x100 == 0 {
			continue
		}
		v5 := uint32(AsObjectP(it).ObjClass)
		if v5&0x1001000 != 0 && uint32(AsObjectP(it).ObjSubClass)&0x7FFE40C != 0 {
			if v3 {
				AsObjectP(it).ObjFlags = object.Flags(v4 &^ 0x100)
			} else {
				v2 = true
			}
		} else if v5&0x2000000 != 0 && uint8(AsObjectP(it).ObjSubClass)&2 != 0 {
			if v2 {
				AsObjectP(it).ObjFlags = object.Flags(v4 &^ 0x100)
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
	if uint32(AsObjectP(p).ObjFlags)&0x8068 != 0 {
		return 0
	}
	return C.uint((^uint32(AsObjectP(p).ObjClass) >> 22) & 1)
}

//export sub_52F650
func sub_52F650(a1 C.int) C.int {
	v := (*[13]unsafe.Pointer)(intPtr(a1))[12]
	if v == nil {
		return 1
	}
	return C.int(bool2int((*[5]uint32)(v)[4]&0x8020 != 0))
}
