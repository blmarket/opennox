package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the pops of the actions of the monsters, the hostile mimics of the players, and the
// checks of the modifiers of the items, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

//export nox_ai_action_pop_532100
func nox_ai_action_pop_532100(a1 C.int) C.char {
	return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(intPtr(a1))))
}

//export sub_4E8110
func sub_4E8110(a1 C.int) *C.char {
	// Clears the bits of the player a1 (at 140 and 144) of the objects, and sets them of the
	// monsters and players (of the class 6) hostile mimics to its unit (at 2056). (The bit at 144
	// is cleared before its tests: the C code then never clears it.) Its result is of none.
	v1 := uint32(1) << uint32(a1)
	pl := unsafe.Pointer(nox_common_playerInfoFromNum_417090(int(a1)))
	if pl == nil {
		return nil
	}
	for o := nox_server_getFirstObject_4DA790(); o != nil; o = nox_server_getNextObject_4DA7A0(o) {
		obj := AsObjectP(unsafe.Pointer(o))
		obj.Field36 &^= v1
		obj.Field35 &^= v1
		if uint8(obj.ObjClass)&6 == 0 {
			continue
		}
		unit := unsafe.Pointer(AsPlayerP(pl).PlayerUnit)
		if unit == nil {
			continue
		}
		if nox_xxx_unitIsHostileMimic_4E7F90((*nox_object_t)(unit), o) == 1 {
			obj.Field36 |= v1
			obj.Field35 |= v1
		}
	}
	return nil
}

type modAllowEntry151 struct {
	_               [16]byte
	DisallowArmor   uint32
	DisallowWeapons uint32
}

var (
	_ = [1]struct{}{}[16-unsafe.Offsetof(modAllowEntry151{}.DisallowArmor)]
	_ = [1]struct{}{}[20-unsafe.Offsetof(modAllowEntry151{}.DisallowWeapons)]
)

//export sub_4F28C0
func sub_4F28C0(a1 C.int) C.int {
	// Whether the modifier (at 4 of the data at 692) of the item a1 is allowed for it: of its entry
	// (of 24 bytes at 210992, of the pointers at 4, until none at 8 of the next), of the equipped
	// flags of the item in the flags of the modifier (at 28 for weapons, of the class 0x1000000,
	// else at 32), and not in the flags of the entry (at 20 for weapons, else at 16).
	p := intPtr(a1)
	v1 := (*server.ModifierInitData)(AsObjectP(p).InitData).Modifiers[1]
	if v1 == nil {
		return 1
	}
	weapon := uint32(AsObjectP(p).ObjClass)&0x1000000 != 0
	var v2 uint32
	if weapon {
		v2 = uint32(nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(p)))
	} else {
		v2 = uint32(nox_xxx_unitArmorInventoryEquipFlags_415C70((*nox_object_t)(p)))
	}
	if memmap.Uint32(0x587000, 211000) == 0 {
		return 0
	}
	v3 := uintptr(0)
	for memmap.Uint32(0x587000, 210996+24*v3) != uint32(uintptr(unsafe.Pointer(v1))) {
		v3++
		if memmap.Uint32(0x587000, 211000+24*v3) == 0 {
			return 0
		}
	}
	e := (*modAllowEntry151)(memmap.PtrOff(0x587000, 210992+24*v3))
	if weapon {
		if v2&v1.AllowWeapons28 == 0 || v2&e.DisallowWeapons != 0 {
			return 0
		}
	} else if v2&v1.AllowArmor32 == 0 || v2&e.DisallowArmor != 0 {
		return 0
	}
	return 1
}
