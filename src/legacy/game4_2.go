package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

// Functions of GAME4_2.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func nox_xxx_checkIsKillable_528190(a1 *nox_object_t) int32 {
	hp := unsafe.Pointer(AsObjectP(unsafe.Pointer(a1)).HealthData)
	if hp == nil {
		return 0
	}
	return bool2Cint(*(*uint16)(hp) != 0 || (*server.HealthData)(hp).Max == 0)
}

func sub_528950(a1, a2 int32) int32 {
	ud := AsObjectP(intPtr(a1)).UpdateData
	// Native membership checks use the count byte even when it extends
	// past the 16 normal slots into the following words of the update block.
	data := asMonsterUpdate(ud)
	refs := unsafe.Slice(&data.ObjectRefs[0], data.Field282_1)
	for _, ref := range refs {
		if ref == uint32(a2) {
			return 1
		}
	}
	return 0
}

func nox_xxx_AssignIfGreater_52A420(a1 *int32, a2 int32) int32 {
	res := int32(uint32(a2) + uint32(*a1))
	*a1 = max(res, 1)
	return res
}

func sub_52BA70(a1 int32) int32 {
	// Clears the flag 0x100 of the items of the inventory of a kind (0x1001000 or 0x2000000),
	// after one of the other kind.
	if a1 == 0 {
		return 0
	}
	var v2, v3 bool
	for it := unsafe.Pointer(AsObjectP(intPtr(a1)).InvFirstItem); it != nil; it = unsafe.Pointer(AsObjectP(it).InvNextItem) {
		v4 := uint32(AsObjectP(it).ObjFlags)
		if v4&0x100 == 0 {
			continue
		}
		v5 := uint32(AsObjectP(it).ObjClass)
		if v5&0x1001000 != 0 && uint32(AsObjectP(it).ObjSubClass)&0x7FFE40C != 0 {
			if v3 {
				AsObjectP(it).ObjFlags = object.Flags(v4 &^ 0x100)
			} else {
				v2 = true
			}
		} else if v5&0x2000000 != 0 && uint8(AsObjectP(it).ObjSubClass)&2 != 0 {
			if v2 {
				AsObjectP(it).ObjFlags = object.Flags(v4 &^ 0x100)
			} else {
				v3 = true
			}
		}
	}
	return 0
}

func nox_xxx_isObjectMovable_52E020(a1 int32) uint32 {
	p := intPtr(a1)
	if uint32(AsObjectP(p).ObjFlags)&0x8068 != 0 {
		return 0
	}
	return uint32((^uint32(AsObjectP(p).ObjClass) >> 22) & 1)
}

func sub_52F650(a1 int32) int32 {
	v := asDurSpell(intPtr(a1)).Target48
	if v == nil {
		return 1
	}
	return bool2Cint(v.ObjFlags&0x8020 != 0)
}
