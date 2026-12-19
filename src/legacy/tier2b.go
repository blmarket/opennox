package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"
)

// Functions that call functions ported before them (of GAME4_3.c, GAME5.c, GAME5_2.c and
// client__gui__window.c), ported to Go. They keep their C names and signatures, for the C code
// that calls them.

//export sub_531E90
func sub_531E90(a1 C.int) C.int {
	ud := AsObjectP(intPtr(a1)).UpdateData
	asMonsterUpdate(ud).StatusFlags = object.MonsterStatus(uint32(asMonsterUpdate(ud).StatusFlags) &^ 0x100)
	return sub_534780(a1)
}

//export sub_544740
func sub_544740(a1 C.int) C.int { return sub_534750(a1) }

//export sub_544750
func sub_544750(a1 C.int) C.int { return sub_534780(a1) }

//export nox_xxx_mobActionReturnToHome_544920
func nox_xxx_mobActionReturnToHome_544920(a1 C.int) C.int { return sub_534750(a1) }

//export sub_544930
func sub_544930(a1 C.int) C.int { return sub_534780(a1) }

//export sub_544940
func sub_544940(a1 C.int) C.int { return sub_534780(a1) }

//export nox_xxx_monsterCanCast2_5455B0
func nox_xxx_monsterCanCast2_5455B0(a1 C.int) C.int {
	return C.int(bool2int(uint8(asMonsterUpdate(AsObjectP(intPtr(a1)).UpdateData).StatusFlags)&0x20 != 0 &&
		nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(intPtr(a1)), 29) != 0))
}

//export sub_5456B0
func sub_5456B0(a1 C.int) C.int { return sub_534750(a1) }

//export sub_5456C0
func sub_5456C0(a1 C.int) C.int { return sub_534780(a1) }

//export sub_545B60
func sub_545B60(a1 C.int, a2 C.uchar) C.int {
	// The last of the 16 waypoints of the ring at 300 (before the one at 364) with the flag
	// a2, or 0.
	p := intPtr(a1)
	for i := int32(1); i < 16; i++ {
		k := int32((*[92]uint32)(p)[91]) - i
		if k < 0 {
			k += 16
		}
		if wp := C.int(monsterWaypoints(p)[k]); wp != 0 && sub_547EE0(wp, a2) != 0 {
			return C.int(monsterWaypoints(p)[k])
		}
	}
	return 0
}

//export sub_546410
func sub_546410(a1 C.int) C.int { return sub_534780(a1) }

//export sub_546420
func sub_546420(a1 C.int) C.int { return sub_534780(a1) }

//export sub_547EE0
func sub_547EE0(a1 C.int, a2 C.uchar) C.int {
	return C.int(bool2int(a1 != 0 && (*[481]uint8)(intPtr(a1))[480]&1 != 0 &&
		sub_579EE0((*C.nox_waypoint_t)(intPtr(a1)), a2) != 0))
}

//export nox_xxx_createFnObelisk_54CA10
func nox_xxx_createFnObelisk_54CA10(a1 C.int) C.int {
	*(*uint32)(AsObjectP(intPtr(a1)).UpdateData) = 50
	nullsub_35(C.uint32_t(a1), 1117782016)
	nox_xxx_unitNeedSync_4E44F0((*C.nox_object_t)(intPtr(a1)))
	return 0
}

//export nox_xxx_protectionStringCRCLen_56FAE0
func nox_xxx_protectionStringCRCLen_56FAE0(a1 *C.int, a2 C.uint) C.int {
	if a1 == nil {
		return 0
	}
	return nox_xxx_protectionStringCRC_56FAC0(a1, a2)
}

//export nox_xxx_wnd_46ABB0
func nox_xxx_wnd_46ABB0(win *C.nox_window, a2 C.int) C.int {
	// Sets or clears the flag 8 of the window and of its children.
	p := unsafe.Pointer(win)
	if p == nil {
		return -2
	}
	if a2 != 0 {
		(*[2]uint32)(p)[1] = (*[2]uint32)(p)[1] | 8
	} else {
		(*[2]uint32)(p)[1] = (*[2]uint32)(p)[1] & 0xFFFFFFF7
	}
	for c := (*[101]unsafe.Pointer)(p)[100]; c != nil; c = (*[98]unsafe.Pointer)(c)[97] {
		nox_xxx_wnd_46ABB0((*C.nox_window)(c), a2)
	}
	return 0
}
