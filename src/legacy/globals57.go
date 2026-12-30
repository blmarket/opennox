package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

// Functions that filter the collisions of objects (by their flags, owners, teams and enemies), and
// count the items of lists of players, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

// sameTeam is nox_xxx_unitsHaveSameTeam_4EC520 of the objects a1 and a2, as ints.
func sameTeam(a1 *nox_object_t, a2 *nox_object_t) bool {
	return nox_xxx_unitsHaveSameTeam_4EC520(a1, a2) != 0
}

func sub_54E730(a1, a2 int32) int32 {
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
		(v2&0x400 != 0 || v3&0x400 != 0) && sameTeam((*nox_object_t)(intPtr(a2)), (*nox_object_t)(intPtr(a1))) {
		return 0
	}
	if v5 := int32(uint32(uintptr(unsafe.Pointer(AsObjectP(p1).ObjOwner)))); v5 != 0 && uint8(AsObjectP(p1).ObjClass)&1 != 0 && uint8(AsObjectP(p1).ObjSubClass)&2 == 0 &&
		uint8(AsObjectP(intPtr(v5)).ObjClass)&2 != 0 && uint8(AsObjectP(p2).ObjClass)&2 != 0 &&
		(nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(intPtr(v5)), (*nox_object_t)(p2)) == 0 || sameTeam((*nox_object_t)(intPtr(a2)), (*nox_object_t)(intPtr(v5)))) {
		return 0
	}
	return 1
}

func sub_54E6F0(a1, a2 int32) int32 {
	if sub_54E730(a2, a1) == 0 {
		return 0
	}
	return bool2Cint(!sameTeam((*nox_object_t)(intPtr(a1)), (*nox_object_t)(intPtr(a2))) || nox_xxx_GetGameplayFlags_417D90()&1 != 0)
}

func sub_417270(a1 int32) int32 {
	// The count of the items (of a ring, by their nexts at 8) of the list (at 4580) of the player
	// a1.
	if a1 < 0 || a1 >= NOX_PLAYERINFO_MAX {
		return 0
	}
	head := AsPlayerP(unsafe.Pointer(nox_common_playerInfoFromNumRaw(int(a1)))).Field4580
	if head == nil {
		return 0
	}
	n := int32(1)
	for it := head.Field8; it != head; it = it.Field8 {
		n++
	}
	return n
}

func sub_519710(a1 *server.PlayerUpdateData) int32 {
	// Whether the player (of the data a1) can act again: of its count of items (of 60 at most in a
	// second), since the frame at 268.
	n := sub_417270(int32(a1.Player.PlayerInd))
	if n == 0 {
		return 0
	}
	return bool2Cint(n > 60 || gameFrame()-a1.Field67 > uint32(60/n))
}
