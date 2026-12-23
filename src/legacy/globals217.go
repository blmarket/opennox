package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the checks of the modifiers of the weapons and the armors, of the replenishments of
// the flare wands and the colors of the street clothes, and of the items allowed, ported to Go.
// They keep their C names and signatures, for the C code that calls them.

//export sub_4F27A0
func sub_4F27A0(a1 C.int) C.int {
	// Whether the modifiers of the weapon a1 are allowed for it: the first (at 0 of its data at
	// 692), the second (at 4), and the third and the fourth (at 8 and 12).
	if sub_4F27E0(a1) == 0 {
		return 0
	}
	if sub_4F28C0(a1) == 0 {
		return 0
	}
	return C.int(bool2int(sub_4F2960(a1) != 0))
}

//export sub_4F2B20
func sub_4F2B20(a1 C.int) C.int {
	// Whether the modifiers of the armor a1 are allowed for it: of the same checks as the weapons.
	if sub_4F27E0(a1) == 0 {
		return 0
	}
	if sub_4F28C0(a1) == 0 {
		return 0
	}
	return C.int(bool2int(sub_4F2960(a1) != 0))
}

//export sub_4F2B60
func sub_4F2B60(a1 C.int) C.int {
	// Whether the modifiers (at 0 to 12 of the data at 692) of the flare wand or the street clothes
	// a1 are allowed: for a weapon (of the class 0x1000000) of the equipped flag 0x10000, only the
	// first replenishment (its desc found once, at 1568324) as the third; for an armor (of the
	// class 0x2000000) of the equipped flags 0x405, only the colors of the users (of the names of
	// "UserColo", of no case), or none.
	p := intPtr(a1)
	if memmap.Uint32(0x5D4594, 1568324) == 0 {
		v1 := nox_xxx_modifGetIdByName_413290(internCStr("Replenishment1"))
		*memmap.PtrUint32(0x5D4594, 1568324) = uint32(uintptr(nox_xxx_modifGetDescById_413330(v1)))
	}
	if uint32(AsObjectP(p).ObjClass)&0x1000000 != 0 && nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(p))&0x10000 != 0 {
		v2 := (*server.ModifierInitData)(AsObjectP(p).InitData)
		repl1 := (*server.ModifierEff)(unsafe.Pointer(uintptr(memmap.Uint32(0x5D4594, 1568324))))
		if v2.Modifiers[0] != nil || v2.Modifiers[1] != nil || v2.Modifiers[2] != repl1 || v2.Modifiers[3] != nil {
			return 0
		}
	}
	if uint32(AsObjectP(p).ObjClass)&0x2000000 != 0 {
		v4 := int16(nox_xxx_unitArmorInventoryEquipFlags_415C70((*nox_object_t)(p)))
		v5 := (*server.ModifierInitData)(AsObjectP(p).InitData)
		if v4&0x405 != 0 {
			for _, m := range v5.Modifiers {
				if m != nil && C.nox_strnicmp((*C.char)(unsafe.Pointer(m.NamePtr())), internCStr("UserColo"), 8) != 0 {
					return 0
				}
			}
		}
	}
	return 1
}

//export sub_4F2590
func sub_4F2590(a1 C.int) C.int {
	// Whether the item a1 is allowed (for the items of the saved players): of the ids of the types
	// of the gems, the flare wands and the street clothes found once (at 1568328 to 1568352). Not
	// the keys (of the class 0x40); for the foods (of the class 0x10), of the subclasses 0x1FF78;
	// for the books (of the class 0x100), of the tables (sub_4F2700); for the gems, all; for the
	// flare wands and the street clothes, of their modifiers (sub_4F2B60); else, of a type of the
	// table of the classes (of 20 bytes at 208180, of a name at 0, until none at 0 of the next)
	// only, and for the weapons and the armors (of the classes 0x1000000 and 0x2000000), of their
	// modifiers allowed.
	if memmap.Uint32(0x5D4594, 1568328) == 0 {
		for _, e := range []struct {
			off  uintptr
			name string
		}{
			{1568328, "Diamond"}, {1568332, "Emerald"}, {1568336, "Ruby"}, {1568340, "SulphorousFlareWand"},
			{1568344, "StreetSneakers"}, {1568352, "StreetShirt"}, {1568348, "StreetPants"},
		} {
			*memmap.PtrUint32(0x5D4594, e.off) = uint32(nox_xxx_getNameId_4E3AA0(internCStr(e.name)))
		}
	}
	obj := AsObjectP(intPtr(a1))
	v1 := uint32(obj.ObjClass)
	if v1&0x40 != 0 {
		return 0
	}
	if v1&0x10 != 0 {
		return C.int(bool2int(uint32(obj.ObjSubClass)&0x1FF78 != 0))
	}
	if v1&0x100 != 0 {
		return sub_4F2700(a1)
	}
	v3 := uint32(obj.TypeInd)
	if v3 == memmap.Uint32(0x5D4594, 1568328) || v3 == memmap.Uint32(0x5D4594, 1568332) ||
		v3 == memmap.Uint32(0x5D4594, 1568336) {
		return 1
	}
	type tableEntry217 struct {
		Field0 uint32
		TypeID uint32
		_      [12]byte
	}
	v4 := false
	entries := unsafe.Slice((*tableEntry217)(memmap.PtrOff(0x587000, 208180)), 64)
	for i := range entries {
		if entries[i].Field0 == 0 {
			break
		}
		if entries[i].TypeID == v3 {
			v4 = true
			break
		}
	}
	if v3 == memmap.Uint32(0x5D4594, 1568340) || v3 == memmap.Uint32(0x5D4594, 1568344) ||
		v3 == memmap.Uint32(0x5D4594, 1568352) || v3 == memmap.Uint32(0x5D4594, 1568348) {
		return sub_4F2B60(a1)
	}
	if !v4 {
		return 0
	}
	if v1&0x1000000 != 0 {
		return sub_4F27A0(a1)
	}
	if v1&0x2000000 != 0 {
		return sub_4F2B20(a1)
	}
	return 1
}
