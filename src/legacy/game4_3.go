package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of GAME4_3.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_530250
func sub_530250(a1 C.int) C.uint {
	v := ldPtr(intPtr(a1), 48)
	if v == nil {
		return 1
	}
	return C.uint(((ldU32(v, 16) & 0xFF) >> 5) & 1)
}

//export nox_xxx_spellTurnUndeadUpdate_531410
func nox_xxx_spellTurnUndeadUpdate_531410() C.int { return 0 }

//export sub_5319E0
func sub_5319E0(a1 C.int) C.int {
	obj := ldPtr(intPtr(a1), 72)
	if obj == nil {
		return 0
	}
	ud := ldPtr(obj, 736)
	stU32(ud, 96, ldU32(ud, 96)&0xFFFFFFFB)
	return C.int(uintptr(ud))
}

//export sub_534020
func sub_534020(a1 C.int) C.int {
	return C.int((ldU32(intPtr(a1), 12) >> 10) & 1)
}

//export nox_xxx_monsterCanShoot_534280
func nox_xxx_monsterCanShoot_534280(a1 C.int) C.int {
	p := intPtr(a1)
	ud := ldPtr(p, 748)
	if ldU8(p, 12)&0x10 != 0 {
		return C.int(bool2int(ldU32(ud, 2056)&0x47F00FE != 0))
	}
	return C.int(bool2int(ldU8(ldPtr(ud, 484), 148) != 0))
}

//export nox_xxx_monsterHasShield_5342C0
func nox_xxx_monsterHasShield_5342C0(a1 C.int) C.int {
	p := intPtr(a1)
	ud := ldPtr(p, 748)
	if ldU8(p, 12)&0x10 != 0 {
		return C.int(bool2int(ldU32(ud, 2060)&0x3000000 != 0))
	}
	return C.int((ldU32(ud, 1440) >> 2) & 1)
}

//export nox_xxx_monsterCanCast_534300
func nox_xxx_monsterCanCast_534300(a1 *C.nox_object_t) C.int {
	return C.int((ldU32(ldPtr(unsafe.Pointer(a1), 748), 1440) >> 5) & 1)
}

// monsterAction is the current action of the monster: of its stack of 24-byte entries at 552, by
// the (signed) index at 544.
func monsterAction(a1 C.int) int32 {
	ud := ldPtr(intPtr(a1), 748)
	return int32(ldU32(ud, 24*(int(int8(ldU8(ud, 544)))+23)))
}

//export sub_534340
func sub_534340(a1 C.int) C.int {
	switch monsterAction(a1) {
	case 0, 1, 4, 25, 26, 27, 23:
		return 1
	}
	return 0
}

//export sub_534710
func sub_534710(a1 C.int) C.int {
	if ldU8(ldPtr(intPtr(a1), 748), 1440)&0x40 != 0 {
		return 1
	}
	return C.int(bool2int(monsterAction(a1) == 4))
}

//export sub_534750
func sub_534750(a1 C.int) C.int {
	ud := ldPtr(intPtr(a1), 748)
	res := ldU32(ud, 1440)
	if res&0x10000 == 0 {
		res |= 0x4000
		stU32(ud, 1440, res)
	}
	return C.int(res)
}

//export sub_534780
func sub_534780(a1 C.int) C.int {
	ud := ldPtr(intPtr(a1), 748)
	res := ldU32(ud, 1440)
	if res&0x8000 == 0 {
		res &^= 0x4000
		stU32(ud, 1440, res)
	}
	return C.int(res)
}

//export sub_5347A0
func sub_5347A0(a1 *C.nox_object_t) C.int {
	return C.int((ldU32(ldPtr(unsafe.Pointer(a1), 748), 1440) >> 9) & 1)
}

//export sub_5347C0
func sub_5347C0(a1 C.int) C.int {
	// Whether the health is below the max.
	h := ldPtr(intPtr(a1), 556)
	if h == nil {
		return 0
	}
	mx := ldU16(h, 4)
	return C.int(bool2int(ldU16(h, 0) < mx && mx != 0))
}

//export nox_xxx_isNotPoisoned_5347F0
func nox_xxx_isNotPoisoned_5347F0(a1 C.int) C.int {
	return C.int(bool2int(ldU8(intPtr(a1), 540) != 0))
}

//export sub_537580
func sub_537580(a1 C.int) C.int {
	return C.int(ldU8(intPtr(a1), 464) & 1)
}

//export sub_537750
func sub_537750(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int(ldU32(intPtr(a1), 460))
}

//export sub_53B300
func sub_53B300(a1 C.int) C.char {
	p := intPtr(a1)
	v := ldU32(p, 16)
	if v&0x1000000 != 0 {
		v &^= 0x40
	} else {
		v |= 0x40
	}
	stU32(p, 16, v)
	return C.char(int8(v))
}

//export nox_xxx_rechargeItem_53C520
func nox_xxx_rechargeItem_53C520(a1, a2 C.int) C.int {
	ud := ldPtr(intPtr(a1), 736)
	if ud == nil {
		return 0
	}
	v3 := int32(ldU32(ud, 112))
	if v3 >= 100 {
		return 0
	}
	stU32(ud, 112, uint32(min(int32(a2)+v3, 100)))
	// Unsigned, as in C (uint32_t * unsigned char).
	v5 := int32(ldU32(ud, 112) * uint32(ldU8(ud, 109)) / 100)
	if v5 == int32(ldU8(ud, 108)) {
		return 0
	}
	*(*uint8)(unsafe.Add(ud, 108)) = uint8(v5)
	return 1
}

//export nox_xxx_armorHaveSameSubclass_53E7B0
func nox_xxx_armorHaveSameSubclass_53E7B0(a1, a2 C.int) *C.uint32_t {
	for it := ldPtr(intPtr(a1), 504); it != nil; it = ldPtr(it, 496) {
		if ldU32(it, 16)&0x100 != 0 && ldU32(it, 8)&0x2000000 != 0 && ldU32(it, 12) == ldU32(intPtr(a2), 12) {
			return (*C.uint32_t)(it)
		}
	}
	return nil
}

//export sub_5408A0
func sub_5408A0(a1 C.int) C.int {
	v := monsterAction(a1)
	return C.int(bool2int(v >= 18 && v <= 20))
}

//export sub_540D20
func sub_540D20(a1 C.int) C.int {
	return C.int(bool2int(a1 >= 75 && a1 <= 114))
}

//export sub_544F70
func sub_544F70(a1 C.int) C.int {
	ud := ldPtr(intPtr(a1), 748)
	n := int32(ldU32(ud, 296))
	*(*uint8)(unsafe.Add(ud, 2094)) = 0
	if n > 0 {
		for i := int32(0); i < int32(ldU32(ud, 296)); i++ {
			stU32(ud, 300+4*int(i), 0)
		}
	}
	stU32(ud, 296, 0)
	stU32(ud, 364, 0)
	for i := 0; i < int(ldU8(ud, 1129)); i++ {
		stU32(ud, 1132+4*i, 0)
	}
	*(*uint8)(unsafe.Add(ud, 1129)) = 0
	stU32(ud, 1196, 0)
	return C.int(uintptr(ud))
}
