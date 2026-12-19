package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions that filter the collisions of objects (by their flags, owners, teams and enemies), and
// count the items of lists of players, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

// sameTeam is nox_xxx_unitsHaveSameTeam_4EC520 of the objects a1 and a2, as ints.
func sameTeam(a1, a2 C.int) bool {
	return nox_xxx_unitsHaveSameTeam_4EC520((*C.nox_object_t)(intPtr(a1)), (*C.nox_object_t)(intPtr(a2))) != 0
}

//export sub_54E730
func sub_54E730(a1, a2 C.int) C.int {
	// Whether a1 collides with a2: of their flags (at 16), functions of collisions (at 696),
	// teams, and the enemies of the owner (of a monster) of a1.
	p1, p2 := intPtr(a1), intPtr(a2)
	if uint8(AsObjectP(p2).ObjClass)&1 != 0 {
		return 0
	}
	v2 := uint32(AsObjectP(p1).ObjFlags)
	if v2&0x20 != 0 {
		return 0
	}
	v3 := uint32(AsObjectP(p2).ObjFlags)
	if v3&0x20 != 0 || uint32(uintptr(AsObjectP(p1).Collide)) == 0 || uint32(uintptr(AsObjectP(p2).Collide)) == 0 || v3&0x40 != 0 {
		return 0
	}
	if v3&0x80 != 0 {
		return 1
	}
	if v2&0x11 != 0 && v3&0x4000 != 0 || v3&0x11 != 0 && v2&0x4000 != 0 ||
		(v2&0x400 != 0 || v3&0x400 != 0) && sameTeam(a2, a1) {
		return 0
	}
	if v5 := C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(p1).ObjOwner)))); v5 != 0 && uint8(AsObjectP(p1).ObjClass)&1 != 0 && uint8(AsObjectP(p1).ObjSubClass)&2 == 0 &&
		uint8(AsObjectP(intPtr(v5)).ObjClass)&2 != 0 && uint8(AsObjectP(p2).ObjClass)&2 != 0 &&
		(nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(intPtr(v5)), (*nox_object_t)(p2)) == 0 || sameTeam(a2, v5)) {
		return 0
	}
	return 1
}

//export sub_54E6F0
func sub_54E6F0(a1, a2 C.int) C.int {
	if sub_54E730(a2, a1) == 0 {
		return 0
	}
	return C.int(bool2int(!sameTeam(a1, a2) || nox_xxx_GetGameplayFlags_417D90()&1 != 0))
}

//export sub_417270
func sub_417270(a1 C.int) C.int {
	// The count of the items (of a ring, by their nexts at 8) of the list (at 4580) of the player
	// a1.
	if a1 < 0 || a1 >= C.NOX_PLAYERINFO_MAX {
		return 0
	}
	head := (*[1146]unsafe.Pointer)(unsafe.Pointer(nox_common_playerInfoFromNumRaw(int(a1))))[1145]
	if head == nil {
		return 0
	}
	n := C.int(1)
	for it := (*[3]unsafe.Pointer)(head)[2]; it != head; it = (*[3]unsafe.Pointer)(it)[2] {
		n++
	}
	return n
}

//export sub_519710
func sub_519710(a1 unsafe.Pointer) C.int {
	// Whether the player (of the data a1) can act again: of its count of items (of 60 at most in a
	// second), since the frame at 268.
	n := sub_417270(C.int(asPlayerUpdate(a1).Player.PlayerInd))
	if n == 0 {
		return 0
	}
	return C.int(bool2int(n > 60 || gameFrame()-asPlayerUpdate(a1).Field67 > uint32(60/n)))
}
