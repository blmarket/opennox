package legacy

import "C"

// Functions of the pickups of the usables, the traps, and the books of the spells and the
// abilities, ported to Go. They keep their C names and signatures, for the C code that calls them
// (by the functions of the pickups of the object types).

//export nox_xxx_pickupUse_4F34D0
func nox_xxx_pickupUse_4F34D0(a1, a2, a3 C.int) C.int {
	// Uses the item a2 by a1 (by its function of uses), and picks it up by default, unless of the
	// flag 0x20 (at 16) of a2: 1.
	nox_xxx_useByNetCode_53F8E0(a1, a2)
	if uint8(AsObjectP(intPtr(a2)).ObjFlags)&0x20 != 0 {
		return 1
	}
	return C.int(nox_xxx_pickupDefault_4F31E0((*nox_object_t)(intPtr(a1)), (*nox_object_t)(intPtr(a2)), int(a3)))
}

//export nox_xxx_pickupTrap_4F3510
func nox_xxx_pickupTrap_4F3510(a1, a2, a3 C.int) C.int {
	// Picks up the trap a2 owned by a1 (or a1 itself) by default, with the sound 824; of others, the
	// sound 925 of a player a1 (of its code at 36), and 0.
	if nox_xxx_unitHasThatParent_4EC4F0((*nox_object_t)(intPtr(a2)), (*nox_object_t)(intPtr(a1))) == 0 {
		if uint8(AsObjectP(intPtr(a1)).ObjClass)&4 != 0 {
			nox_xxx_aud_501960(925, (*nox_object_t)(intPtr(a1)), 2, int32(AsObjectP(intPtr(a1)).NetCode))
		}
		return 0
	}
	v3 := nox_xxx_pickupDefault_4F31E0((*nox_object_t)(intPtr(a1)), (*nox_object_t)(intPtr(a2)), int(a3))
	if v3 != 0 {
		nox_xxx_aud_501960(824, (*nox_object_t)(intPtr(a1)), 0, 0)
	}
	return C.int(v3)
}

//export nox_xxx_pickupSpellbook_4F3C60
func nox_xxx_pickupSpellbook_4F3C60(a1, a2, a3 C.int) C.int {
	// Uses the spell book a2 by a1 (of the flags 6144 of the game), and picks it up by default
	// (unless of the flag 0x20 at 16 of a2: 1), with the sound 826 (of the flag 1 at 12 of a2) or
	// 828.
	if nox_common_gameFlags_check_40A5C0(6144) {
		nox_xxx_useByNetCode_53F8E0(a1, a2)
	}
	if uint8(AsObjectP(intPtr(a2)).ObjFlags)&0x20 != 0 {
		return 1
	}
	v4 := nox_xxx_pickupDefault_4F31E0((*nox_object_t)(intPtr(a1)), (*nox_object_t)(intPtr(a2)), int(a3))
	if v4 != 0 {
		if uint8(AsObjectP(intPtr(a2)).ObjSubClass)&1 != 0 {
			nox_xxx_aud_501960(826, (*nox_object_t)(intPtr(a1)), 0, 0)
			return C.int(v4)
		}
		nox_xxx_aud_501960(828, (*nox_object_t)(intPtr(a1)), 0, 0)
	}
	return C.int(v4)
}

//export nox_xxx_pickupAbilitybook_4F3CE0
func nox_xxx_pickupAbilitybook_4F3CE0(a1, a2, a3 C.int) C.int {
	// Uses the ability book a2 by a1 (of the flags 6144 of the game), and picks it up by default
	// (unless of the flag 0x20 at 16 of a2: 1), with the sound 826.
	if nox_common_gameFlags_check_40A5C0(6144) {
		nox_xxx_useByNetCode_53F8E0(a1, a2)
	}
	if uint8(AsObjectP(intPtr(a2)).ObjFlags)&0x20 != 0 {
		return 1
	}
	v4 := nox_xxx_pickupDefault_4F31E0((*nox_object_t)(intPtr(a1)), (*nox_object_t)(intPtr(a2)), int(a3))
	if v4 != 0 {
		nox_xxx_aud_501960(826, (*nox_object_t)(intPtr(a1)), 0, 0)
	}
	return C.int(v4)
}
