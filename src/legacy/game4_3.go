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

// Functions of GAME4_3.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_530250
func sub_530250(a1 C.int) C.uint {
	v := asDurSpell(intPtr(a1)).Target48
	if v == nil {
		return 1
	}
	return C.uint(((uint32(v.ObjFlags) & 0xFF) >> 5) & 1)
}

//export nox_xxx_spellTurnUndeadUpdate_531410
func nox_xxx_spellTurnUndeadUpdate_531410() C.int { return 0 }

//export sub_5319E0
func sub_5319E0(a1 C.int) C.int {
	type staffFlagsUseGame43 struct {
		_     [96]byte
		Flags uint32
	}
	obj := intPtr(C.int(asDurSpell(intPtr(a1)).Field72))
	if obj == nil {
		return 0
	}
	ud := AsObjectP(obj).UseData.Ptr
	(*staffFlagsUseGame43)(ud).Flags &^= 4
	return C.int(uintptr(ud))
}

//export sub_534020
func sub_534020(a1 C.int) C.int {
	return C.int((uint32(AsObjectP(intPtr(a1)).ObjSubClass) >> 10) & 1)
}

//export nox_xxx_monsterCanShoot_534280
func nox_xxx_monsterCanShoot_534280(a1 C.int) C.int {
	p := intPtr(a1)
	ud := AsObjectP(p).UpdateData
	if uint8(AsObjectP(p).ObjSubClass)&0x10 != 0 {
		return C.int(bool2int(asMonsterUpdate(ud).Field514&0x47F00FE != 0))
	}
	return C.int(bool2int(asMonsterUpdate(ud).MonsterDef.MissileName148[0] != 0))
}

//export nox_xxx_monsterHasShield_5342C0
func nox_xxx_monsterHasShield_5342C0(a1 C.int) C.int {
	p := intPtr(a1)
	ud := AsObjectP(p).UpdateData
	if uint8(AsObjectP(p).ObjSubClass)&0x10 != 0 {
		return C.int(bool2int(asMonsterUpdate(ud).Field515&0x3000000 != 0))
	}
	return C.int((uint32(asMonsterUpdate(ud).StatusFlags) >> 2) & 1)
}

//export nox_xxx_monsterCanCast_534300
func nox_xxx_monsterCanCast_534300(a1 *C.nox_object_t) C.int {
	return C.int((uint32(asMonsterUpdate(AsObjectP(unsafe.Pointer(a1)).UpdateData).StatusFlags) >> 5) & 1)
}

// monsterAction is the current action of the monster: of its stack of 24-byte entries at 552, by
// the (signed) index at 544.
func monsterAction(a1 C.int) int32 {
	ud := AsObjectP(intPtr(a1)).UpdateData
	return int32(currentMonsterAction(ud).Action)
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
	if uint8(asMonsterUpdate(AsObjectP(intPtr(a1)).UpdateData).StatusFlags)&0x40 != 0 {
		return 1
	}
	return C.int(bool2int(monsterAction(a1) == 4))
}

//export sub_534750
func sub_534750(a1 C.int) C.int {
	ud := AsObjectP(intPtr(a1)).UpdateData
	res := uint32(asMonsterUpdate(ud).StatusFlags)
	if res&0x10000 == 0 {
		res |= 0x4000
		asMonsterUpdate(ud).StatusFlags = object.MonsterStatus(res)
	}
	return C.int(res)
}

//export sub_534780
func sub_534780(a1 C.int) C.int {
	ud := AsObjectP(intPtr(a1)).UpdateData
	res := uint32(asMonsterUpdate(ud).StatusFlags)
	if res&0x8000 == 0 {
		res &^= 0x4000
		asMonsterUpdate(ud).StatusFlags = object.MonsterStatus(res)
	}
	return C.int(res)
}

//export sub_5347A0
func sub_5347A0(a1 *C.nox_object_t) C.int {
	return C.int((uint32(asMonsterUpdate(AsObjectP(unsafe.Pointer(a1)).UpdateData).StatusFlags) >> 9) & 1)
}

//export sub_5347C0
func sub_5347C0(a1 C.int) C.int {
	// Whether the health is below the max.
	h := unsafe.Pointer(AsObjectP(intPtr(a1)).HealthData)
	if h == nil {
		return 0
	}
	mx := (*server.HealthData)(h).Max
	return C.int(bool2int(*(*uint16)(h) < mx && mx != 0))
}

//export nox_xxx_isNotPoisoned_5347F0
func nox_xxx_isNotPoisoned_5347F0(a1 C.int) C.int {
	return C.int(bool2int(AsObjectP(intPtr(a1)).Poison540 != 0))
}

//export sub_537580
func sub_537580(a1 C.int) C.int {
	return C.int(AsObjectP(intPtr(a1)).Field116 & 1)
}

//export sub_537750
func sub_537750(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int(AsObjectP(intPtr(a1)).Field115)
}

//export sub_53B300
func sub_53B300(a1 C.int) C.char {
	p := intPtr(a1)
	v := uint32(AsObjectP(p).ObjFlags)
	if v&0x1000000 != 0 {
		v &^= 0x40
	} else {
		v |= 0x40
	}
	AsObjectP(p).ObjFlags = object.Flags(v)
	return C.char(int8(v))
}

//export nox_xxx_rechargeItem_53C520
func nox_xxx_rechargeItem_53C520(a1, a2 C.int) C.int {
	ud := AsObjectP(intPtr(a1)).UseData.Ptr
	if ud == nil {
		return 0
	}
	v3 := int32(uint32((*mapWeaponUse)(ud).Value))
	if v3 >= 100 {
		return 0
	}
	(*mapWeaponUse)(ud).Value = int32(uint32(min(int32(a2)+v3, 100)))
	// Unsigned, as in C (uint32_t * unsigned char).
	v5 := int32(uint32((*mapWeaponUse)(ud).Value) * uint32((*mapWeaponUse)(ud).Limit) / 100)
	if v5 == int32((*mapWeaponUse)(ud).Current) {
		return 0
	}
	(*mapWeaponUse)(ud).Current = uint8(v5)
	return 1
}

//export nox_xxx_armorHaveSameSubclass_53E7B0
func nox_xxx_armorHaveSameSubclass_53E7B0(a1, a2 C.int) *C.uint32_t {
	for it := AsObjectP(intPtr(a1)).InvFirstItem; it != nil; it = it.InvNextItem {
		if it.ObjFlags&0x100 != 0 && it.ObjClass&0x2000000 != 0 && it.ObjSubClass == AsObjectP(intPtr(a2)).ObjSubClass {
			return (*C.uint32_t)(unsafe.Pointer(it))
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
	ud := AsObjectP(intPtr(a1)).UpdateData
	n := int32(asMonsterUpdate(ud).Field74)
	asMonsterUpdate(ud).Field523_2 = 0
	// Both lists can extend past their inline capacity in native buffers.
	m := asMonsterUpdate(ud)
	if n > 0 {
		clear(unsafe.Slice(&m.Field75, n))
	}
	m.Field74 = 0
	m.Field91 = 0
	clear(unsafe.Slice(&m.ObjectRefs[0], m.Field282_1))
	asMonsterUpdate(ud).Field282_1 = 0
	*(*uint32)(unsafe.Pointer(&m.CurrentEnemy)) = 0
	return C.int(uintptr(ud))
}
