package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of GAME4.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export nox_xxx_equipedItemByCode_4F7920
func nox_xxx_equipedItemByCode_4F7920(a1, a2 C.int) C.int {
	for it := ldPtr(intPtr(a1), 504); it != nil; it = ldPtr(it, 496) {
		if ldU32(it, 36) == uint32(a2) {
			return C.int(uintptr(it))
		}
	}
	return 0
}

//export nox_xxx_weaponGetStaminaByType_4F7E80
func nox_xxx_weaponGetStaminaByType_4F7E80(a1 C.int) C.int {
	switch {
	case a1&0x200 != 0:
		return 70
	case a1&0x4000 != 0:
		return 100
	case a1&0x800 != 0:
		return 50
	case a1&0x100 != 0:
		return 45
	case a1&0x1000 != 0:
		return 75
	case a1&0x2000 != 0:
		return 100
	case a1&0x7FF8000 != 0:
		return 45
	case a1&0x400 != 0:
		return 75
	}
	return 10
}

//export sub_4F9A80
func sub_4F9A80(a1 *C.nox_object_t) C.int {
	ud := ldPtr(unsafe.Pointer(a1), 748)
	return C.int(bool2int(ldU32(ud, 4*int(ldU8(ud, 181))+168) != 0))
}

// playerOf is the player info of the unit.
func playerOf(unit unsafe.Pointer) unsafe.Pointer {
	return ldPtr(ldPtr(unit, 748), 276)
}

//export nox_xxx_unitGetStrength_4F9FD0
func nox_xxx_unitGetStrength_4F9FD0(a1 C.int) C.int {
	p := intPtr(a1)
	if p == nil {
		return 0
	}
	flags := ldU32(p, 8)
	if flags&4 != 0 {
		return C.int(ldU32(playerOf(p), 2239))
	}
	if flags&2 == 0 {
		return 0
	}
	if ldU8(p, 12)&0x10 != 0 {
		return C.int(ldU8(ldPtr(p, 748), 1324))
	}
	return 30
}

//export nox_xxx_playerGetGold_4FA6B0
func nox_xxx_playerGetGold_4FA6B0(a1 C.int) C.int {
	return C.int(ldU32(playerOf(intPtr(a1)), 2164))
}

//export nox_object_getGold_4FA6D0
func nox_object_getGold_4FA6D0(a1 *C.nox_object_t) C.int {
	p := unsafe.Pointer(a1)
	if p == nil || ldU8(p, 8)&4 == 0 {
		return 0
	}
	return C.int(ldU32(playerOf(p), 2164))
}

// mobMorph turns the unit from the class flag from to the class flag to (keeping the high bits):
// its update data becomes the one at off of it, and its subclass sub.
func mobMorph(a1 *C.uint32_t, from, to uint32, off int, sub uint32) C.char {
	p := unsafe.Pointer(a1)
	v1 := ldU32(p, 8)
	if v1&from != 0 {
		v1 = v1&^0xFF | uint32(uint8(v1)&^uint8(from)|uint8(to))
		v2 := ldU32(ldPtr(p, 748), off)
		stU32(p, 8, v1)
		stU32(p, 748, v2)
		stU32(p, 12, sub)
	}
	return C.char(int8(v1))
}

//export nox_xxx_mobMorphFromPlayer_4FAAC0
func nox_xxx_mobMorphFromPlayer_4FAAC0(a1 *C.uint32_t) C.char {
	return mobMorph(a1, 4, 2, 292, 16)
}

//export nox_xxx_mobMorphToPlayer_4FAAF0
func nox_xxx_mobMorphToPlayer_4FAAF0(a1 *C.uint32_t) C.char {
	return mobMorph(a1, 2, 4, 2180, 0)
}

//export nox_xxx_monsterActionToPlrState_4FABC0
func nox_xxx_monsterActionToPlrState_4FABC0(a1 C.int) C.char {
	ud := ldPtr(ldPtr(intPtr(a1), 748), 292)
	c := int8(ldU8(ud, 544))
	if c == -1 {
		return 13
	}
	switch ldU32(ud, 24*(int(c)+23)) {
	case 7, 8, 0xA, 0xD, 0x1D:
		if ldU32(ud, 1440)&0x4000 != 0 {
			return 5
		}
		return 0
	case 9:
		return 0
	case 0x10, 0x11:
		return 1
	case 0x12, 0x13, 0x14:
		return 2
	case 0x15, 0x17:
		return 16
	case 0x16:
		return 17
	case 0x18:
		return 5
	case 0x1E:
		return 3
	case 0x1F:
		return 4
	}
	return 13
}

//export nox_xxx_testUnitBuffs_4FF350
func nox_xxx_testUnitBuffs_4FF350(unit *C.nox_object_t, buff C.char) C.int {
	if unit == nil || buff < 0 || buff >= 32 {
		return 0
	}
	return C.int(bool2int((uint32(1)<<buff)&uint32(unit.buffs) != 0))
}

//export nox_xxx_unitGetBuffTimer_4FF550
func nox_xxx_unitGetBuffTimer_4FF550(unit *C.nox_object_t, buff C.int) C.int {
	if unit == nil || buff < 0 || buff >= 32 {
		return 0
	}
	return C.int(unit.buffs_dur[buff])
}

//export nox_xxx_buffGetPower_4FF570
func nox_xxx_buffGetPower_4FF570(unit *C.nox_object_t, buff C.int) C.char {
	if unit == nil || buff < 0 || buff >= 32 {
		return 0
	}
	return C.char(int8(unit.buffs_power[buff]))
}

//export sub_5049C0
func sub_5049C0(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int(ldU32(intPtr(a1), 444))
}

//export sub_5049E0
func sub_5049E0(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int(ldU32(intPtr(a1), 4))
}
