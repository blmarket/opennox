package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the collides of the damages, the undead killers and the monster arrows, the sets on
// of the objects, and the adds of the objects of no class 1 to the list of the collides or updates,
// ported to Go. They keep their C names and signatures, for the C code that calls them (and the
// functions of the collides of the object types).

// damageObj calls the function of the damages (at 716) of the target a2, by the source a1 (of the
// player of the chain of its owners), of the damage dmg and its type typ.
func damageObj(a2, a1 C.int, dmg, typ int) {
	v := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(intPtr(a1)))
	ccall.CallVoidInt5(AsObjectP(intPtr(a2)).Damage, int(a2), int(uintptr(unsafe.Pointer(v))), int(a1), dmg, typ)
}

type collideDamageData180 struct {
	Damage uint8 // 0, 0
	_      [3]byte
	Type   uint32 // 1, 4
}

type collideArrowData180 struct {
	QuestDamage  uint32 // 0, 0
	NormalDamage uint32 // 1, 4
}

var (
	_ = [1]struct{}{}[4-unsafe.Offsetof(collideDamageData180{}.Type)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(collideArrowData180{}.NormalDamage)]
)

//export nox_xxx_collideDamage_4E9430
func nox_xxx_collideDamage_4E9430(a1, a2 C.int) {
	// Damages the target a2 (of a health data at 556) by the collider a1, of the damage of its data
	// at 700 (the byte at 0 halved, but 1 of 1 on the odd frames) and its type (at 4).
	v2 := (*collideDamageData180)(AsObjectP(intPtr(a1)).CollideData)
	if a2 == 0 || uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(a2)).HealthData))) == 0 {
		return
	}
	var v3 int
	if v2.Damage == 1 && uint8(gameFrame())&1 != 0 {
		v3 = 1
	} else {
		v3 = int(v2.Damage >> 1)
	}
	damageObj(a2, a1, v3, int(v2.Type))
}

//export nox_xxx_collideUndeadKiller_4EBD40
func nox_xxx_collideUndeadKiller_4EBD40(a1, a2, a3 C.int) {
	// Damages the undead a2 (of the class 2 at 8 and the subclass 0x40 at 12) by the killer a1 (of
	// the type 6), of the HP (at 72) of the holder at 0 of its data at 700, up to the HP of a2 (of
	// the signed compare), and takes it from the holder. The killer is deleted of the HP of the
	// holder up to the HP of a2 (of the HP at 72 read again after the damage), or of no a2 and a3.
	if a2 == 0 {
		if a3 == 0 {
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a1)))
		}
		return
	}
	p2 := intPtr(a2)
	if uint8(AsObjectP(p2).ObjClass)&2 == 0 || uint8(AsObjectP(p2).ObjSubClass)&0x40 == 0 {
		return
	}
	v4 := AsObjectP(intPtr(a1)).CollideData
	v7 := int32(uint16(nox_xxx_unitGetHP_4EE780((*C.nox_object_t)(p2))))
	v11 := asDurSpell(*(*unsafe.Pointer)(v4))
	v8 := v11.Field72
	if v8 > v7 {
		damageObj(a2, a1, int(v7), 6)
		v11.Field72 = v8 - v7
		return
	}
	if v8 != 0 {
		damageObj(a2, a1, int(v8), 6)
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a1)))
		v11.Field72 -= v8
		return
	}
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a1)))
}

//export nox_xxx_collideMonsterArrow_4EB800
func nox_xxx_collideMonsterArrow_4EB800(a1, a2 C.int) {
	// Damages the target a2 (not of the flag 0x8000 at 16) by the arrow a1 (of the type 3), of the
	// damage of its data at 700 (at 0 of the flag 2048 of the game, else at 4), and deletes the
	// arrow; of no target, damages the walls of the map at the position of the collide (at 2488612,
	// of the type 11), if any, and deletes the arrow.
	v2 := (*collideArrowData180)(AsObjectP(intPtr(a1)).CollideData)
	var v3 int
	if nox_common_gameFlags_check_40A5C0(2048) {
		v3 = int(v2.QuestDamage)
	} else {
		v3 = int(v2.NormalDamage)
	}
	if a2 != 0 {
		if uint32(AsObjectP(intPtr(a2)).ObjFlags)&0x8000 == 0 {
			damageObj(a2, a1, v3, 3)
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a1)))
		}
		return
	}
	if v6 := (*C.int2)(intPtr(C.int(sub_537760()))); v6 != nil {
		nox_xxx_damageToMap_534BC0(int(v6.field_0), int(v6.field_4), v3, 11, (*nox_object_t)(intPtr(a1)))
	}
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a1)))
}

//export nox_xxx_objectSetOn_4E75B0
func nox_xxx_objectSetOn_4E75B0(obj *nox_object_t) C.char {
	// Sets the object on (of its sound 235 for the class 0x4000, if off), and unmarks it (of 0x40 at
	// 16) for the classes 0x10042000, and adds it to the list of the collides or updates, of no
	// class 1. Its result is the low byte of its class, or the one of the add.
	p := unsafe.Pointer(obj)
	if uint32(AsObjectP(p).ObjFlags)&0x1000000 == 0 && uint32(AsObjectP(p).ObjClass)&0x4000 != 0 {
		nox_xxx_aud_501960(235, obj, 0, 0)
	}
	nox_xxx_unitSetOnOff_4E4670(C.int(uintptr(p)), 1)
	v2 := uint32(AsObjectP(p).ObjClass)
	if v2&0x10042000 != 0 {
		AsObjectP(p).ObjFlags = object.Flags(uint32(AsObjectP(p).ObjFlags) & 0xFFFFFFBF)
	}
	if v2&1 == 0 {
		return nox_xxx_unitHasCollideOrUpdateFn_537610(obj)
	}
	return C.char(uint8(v2))
}

//export sub_5117F0
func sub_5117F0(a1 *nox_object_t) C.char {
	// Adds the object a1 to the list of the collides or updates, of no class 1. Its result is the
	// one of the add, or the low byte of the address of a1.
	if uint8(AsObjectP(unsafe.Pointer(a1)).ObjClass)&1 == 0 {
		return nox_xxx_unitHasCollideOrUpdateFn_537610(a1)
	}
	return C.char(uint8(uintptr(unsafe.Pointer(a1))))
}
