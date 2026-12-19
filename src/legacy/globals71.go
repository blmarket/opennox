package legacy

/*
#include <string.h>
#include "defs.h"
extern uint32_t dword_5d4594_2386920;
static char* nox_go_str_moonglow_4E5BF0() { return "Moonglow"; }
*/
import "C"
import (
	"unsafe"
)

// Functions that find the items of shops, find the objects of script ids, set the pending owners,
// and delete the objects of maps (but the ones of players), ported to Go. They keep their C names
// and signatures, for the C code that calls them.

//export nox_xxx_getSomeShopData_5103A0
func nox_xxx_getSomeShopData_5103A0(a1 *C.nox_trade_session_t, a2 C.int) C.int {
	// The index of the item a2 in the shop (of 28 bytes, at 692 of its player, the first at 8 or
	// the second at 12), or -1.
	pl := (*[4]unsafe.Pointer)(unsafe.Pointer(a1))[2]
	if uint8(AsObjectP(pl).ObjClass)&4 != 0 {
		pl = (*[4]unsafe.Pointer)(unsafe.Pointer(a1))[3]
	}
	shop := AsObjectP(pl).InitData
	n := int(*(*uint8)(shop))
	if n == 0 {
		return -1
	}
	for i := 0; ; i++ {
		if sub_5103F0(a2, C.int(uintptr(shop)+uintptr(4+28*i))) != 0 {
			return C.int(i)
		}
		if i+1 >= n {
			return -1
		}
	}
}

//export sub_5103F0
func sub_5103F0(a1, a2 C.int) C.int {
	// Whether the item a1 is of the item a2 of a shop: of its type, modifiers (at 12) and kind
	// (at 8, of a value or name).
	if a1 == 0 || a2 == 0 {
		return 0
	}
	o, e := intPtr(a1), intPtr(a2)
	if uint32(AsObjectP(o).TypeInd) != *(*uint32)(e) {
		return 0
	}
	res := C.int(1)
	cls := uint32(AsObjectP(o).ObjClass)
	if cls&0x13001000 != 0 {
		mods := AsObjectP(o).InitData
		for k := 0; k < 4; k++ {
			if (*[7]uint32)(e)[3+k] != (*[4]uint32)(mods)[k] {
				res = 0
			}
		}
	}
	if cls&0x100 != 0 {
		if sub := uint32(AsObjectP(o).ObjSubClass); sub&1 != 0 || sub&4 != 0 {
			if uint32(*(*uint8)(AsObjectP(o).UseData.Ptr)) != (*[3]uint32)(e)[2] {
				return 0
			}
		} else if C.strcmp((*C.char)(AsObjectP(o).UseData.Ptr), nox_xxx_getUnitNameByThingType_4E3A80(int((*[3]uint32)(e)[2]))) != 0 {
			res = 0
		}
	}
	return res
}

//export sub_4ECF10
func sub_4ECF10(a1 C.int) C.int {
	// The object of the script id a1 (at 44, not of the flag 0x20), of the objects (and their
	// inventories), the new objects and the missiles.
	match := func(p unsafe.Pointer) bool {
		return (*[17]uint8)(p)[16]&0x20 == 0 && (*[12]uint32)(p)[11] == uint32(a1)
	}
	for o := nox_server_getFirstObject_4DA790(); o != nil; o = nox_server_getNextObject_4DA7A0(o) {
		if match(unsafe.Pointer(o)) {
			return C.int(uintptr(unsafe.Pointer(o)))
		}
		for it := unsafe.Pointer(AsObjectP(unsafe.Pointer(o)).InvFirstItem); it != nil; it = unsafe.Pointer(AsObjectP(it).InvNextItem) {
			if match(it) {
				return C.int(uintptr(it))
			}
		}
	}
	for o := nox_server_getFirstObjectUninited_4DA870(); o != nil; o = nox_server_getNextObjectUninited_4DA880(o) {
		if match(unsafe.Pointer(o)) {
			return C.int(uintptr(unsafe.Pointer(o)))
		}
	}
	for o := nox_xxx_getFirstUpdatable2Object_4DA840(); o != nil; o = nox_xxx_getNextUpdatable2Object_4DA850(o) {
		if match(unsafe.Pointer(o)) {
			return C.int(uintptr(unsafe.Pointer(o)))
		}
	}
	return 0
}

//export sub_516FC0
func sub_516FC0() {
	// Sets the pending owners (of the list at 2386920, of the script ids of the objects and their
	// owners), and frees them.
	for p := intPtr(C.int(C.dword_5d4594_2386920)); p != nil; p = (*[3]unsafe.Pointer)(p)[2] {
		obj := sub_4ECF10(C.int(*(*uint32)(p)))
		owner := sub_4ECF10(C.int((*[2]uint32)(p)[1]))
		if obj != 0 && owner != 0 {
			nox_xxx_unitSetOwner_4EC290((*nox_object_t)(intPtr(obj)), (*nox_object_t)(intPtr(owner)))
		}
	}
	sub_516F30()
}

//export sub_4E5BF0
func sub_4E5BF0(a1 C.int) {
	// Deletes the objects (for a1 of 0), or the ones not of players (nor held by players, nor
	// moonglows of players, nor units), and the missiles (but the pixies of players, for a1 of 1).
	id := typeID(1565596, C.nox_go_str_moonglow_4E5BF0())
	for o := nox_server_getFirstObject_4DA790(); o != nil; {
		next := nox_server_getNextObject_4DA7A0(o)
		p := unsafe.Pointer(o)
		if a1 == 0 || uint8(AsObjectP(p).ObjClass)&4 == 0 &&
			(unsafe.Pointer(AsObjectP(p).InvHolder) == nil || (*[9]uint8)(unsafe.Pointer(AsObjectP(p).InvHolder))[8]&4 == 0) &&
			(uint32(AsObjectP(p).TypeInd) != id || unsafe.Pointer(AsObjectP(p).ObjOwner) == nil || (*[9]uint8)(unsafe.Pointer(AsObjectP(p).ObjOwner))[8]&4 == 0) &&
			nox_xxx_isUnit_4E5B50(o) == 0 {
			nox_xxx_delayedDeleteObject_4E5CC0(o)
		}
		o = next
	}
	for o := nox_xxx_getFirstUpdatable2Object_4DA840(); o != nil; {
		next := nox_xxx_getNextUpdatable2Object_4DA850(o)
		if a1 != 1 || sub_4E5B80(o) == 0 {
			nox_xxx_delayedDeleteObject_4E5CC0(o)
		}
		o = next
	}
}
