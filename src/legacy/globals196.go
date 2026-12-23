package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1568308;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the checks of the replenishment modifiers of the items, the poisons of the units,
// the puts of the items into the inventories, the rewards of the ability books, and the respawns
// of the items of the players, ported to Go. They keep their C names and signatures, for the C
// code that calls them.

//export sub_4F2960
func sub_4F2960(a1 C.int) C.int {
	// Whether the modifiers 2 and 3 (at 8 and 12 of the data at 692) of the item a1 are allowed for
	// it, of the flags of their slots (at 36: 1 for the first, 2 for the second): the replenishments
	// (of the descs found once, at 1568308 and 1568312 to 1568320) for a type of the table of the
	// classes (of 20 bytes at 208180, of a name of '#', until none at 0 of the next), else the
	// modifiers of the table (of 24 bytes at 209336, of the descs at 4, until none at 8 of the
	// next) of the equipped flags of the item in their flags (at 28 for weapons, of the class
	// 0x1000000, else at 32) and not in the flags of the entry (at 20 for weapons, else at 16).
	p := intPtr(a1)
	v16 := (*server.ModifierInitData)(AsObjectP(p).InitData)
	if C.dword_5d4594_1568308 == 0 {
		desc := func(name string) uint32 {
			return uint32(uintptr(nox_xxx_modifGetDescById_413330(nox_xxx_modifGetIdByName_413290(internCStr(name)))))
		}
		C.dword_5d4594_1568308 = C.uint32_t(desc("Replenishment1"))
		*memmap.PtrUint32(0x5D4594, 1568312) = desc("Replenishment2")
		*memmap.PtrUint32(0x5D4594, 1568316) = desc("Replenishment3")
		*memmap.PtrUint32(0x5D4594, 1568320) = desc("Replenishment4")
	}
	weapon := uint32(AsObjectP(p).ObjClass)&0x1000000 != 0
	var v5 uint32
	if weapon {
		v5 = uint32(nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(p)))
	} else {
		v5 = uint32(nox_xxx_unitArmorInventoryEquipFlags_415C70((*nox_object_t)(p)))
	}
	type modTableEntry196 struct {
		Field0     uint32
		Desc       *server.ModifierEff
		Field8     uint32
		Field12    uint32
		ExclArmor  uint32
		ExclWeapon uint32
	}
	for v6 := 2; v6 < 4; v6++ {
		v7 := v16.Modifiers[v6]
		if v7 == nil {
			continue
		}
		v8 := uint8(v7.AllowPos36)
		if v6 == 2 {
			if v8&1 == 0 {
				return 0
			}
		} else if v8&2 == 0 {
			return 0
		}
		var v9 *modTableEntry196
		if memmap.Uint32(0x587000, 209344) != 0 {
			for v10 := uintptr(0); ; {
				e := (*modTableEntry196)(memmap.PtrOff(0x587000, 209336+24*v10))
				if e.Desc == v7 {
					v9 = e
					break
				}
				v10++
				if memmap.Uint32(0x587000, 209344+24*v10) == 0 {
					break
				}
			}
		}
		w := uint32(uintptr(unsafe.Pointer(v7)))
		repl := w == uint32(C.dword_5d4594_1568308) || w == memmap.Uint32(0x5D4594, 1568312) ||
			w == memmap.Uint32(0x5D4594, 1568316) || w == memmap.Uint32(0x5D4594, 1568320)
		if !repl {
			if v9 == nil {
				return 0
			}
			if weapon {
				if v5&v7.AllowWeapons28 == 0 || v5&v9.ExclWeapon != 0 {
					return 0
				}
			} else if v5&v7.AllowArmor32 == 0 || v5&v9.ExclArmor != 0 {
				return 0
			}
			continue
		}
		type itemRec196 struct {
			Name    *byte
			TypeInd uint32
			_       [12]byte
		}
		found := false
		for off := uintptr(208180); ; off += 20 {
			rec := (*itemRec196)(memmap.PtrOff(0x587000, off))
			if rec.Name == nil {
				break
			}
			if *rec.Name == '#' && rec.TypeInd == uint32(AsObjectP(p).TypeInd) {
				found = true
			}
		}
		if !found {
			return 0
		}
	}
	return 1
}

//export nox_xxx_setSomePoisonData_4EEA90
func nox_xxx_setSomePoisonData_4EEA90(a1, a2 C.int) {
	// Sets the poison (at 540) of the unit a1 to a2 (of its byte), and its time (at 542) to 1000,
	// or 0 of none: of a new one (of a2 above 0 and none before), sets the frame at 16 of its
	// health data (at 556); for a player, sets (or unsets) its status 1024; for a monster, reports
	// it to the unit of the player 31 (of the flag 2048 of the game and its subclass 0x10) or to
	// its owner (at 508, of the subclass 0x80).
	if a1 == 0 {
		return
	}
	p := intPtr(a1)
	if AsObjectP(p).Poison540 == 0 && a2 > 0 {
		if h := AsObjectP(p).HealthData; h != nil {
			h.Field16 = gameFrame()
		}
	}
	v3 := uint32(AsObjectP(p).ObjClass)
	AsObjectP(p).Poison540 = uint8(a2)
	if v3&4 != 0 {
		pl := (*nox_playerInfo)(unsafe.Pointer(asPlayerUpdate(AsObjectP(p).UpdateData).Player))
		if a2 != 0 {
			nox_xxx_netNeedTimestampStatus_4174F0(pl, 1024)
		} else {
			nox_xxx_playerUnsetStatus_417530(pl, 1024)
		}
	} else if v3&2 != 0 {
		var v6 unsafe.Pointer
		if nox_common_gameFlags_check_40A5C0(2048) && uint8(AsObjectP(p).ObjSubClass)&0x10 != 0 {
			if pi := nox_common_playerInfoFromNum_417090(31); pi != nil {
				v6 = unsafe.Pointer(AsPlayerP(unsafe.Pointer(pi)).PlayerUnit)
			}
		} else if int8(uint8(AsObjectP(p).ObjSubClass)) < 0 {
			v6 = unsafe.Pointer(AsObjectP(p).ObjOwner)
		}
		if v6 != nil {
			nox_xxx_netReportObjectPoison_4D7F40(C.int(uintptr(v6)), (*C.uint32_t)(p), C.char(bool2int(a2 != 0)))
		}
	}
	if a2 != 0 {
		AsObjectP(p).Field542 = 1000
	} else {
		AsObjectP(p).Field542 = 0
	}
}

//export nox_xxx_inventoryPutImpl_4F3070
func nox_xxx_inventoryPutImpl_4F3070(a1p, item *nox_object_t, a3 C.int) {
	// Puts the item first into the inventory (at 504, of the links at 496 and 500) of the holder
	// a1p (at 492 of the item), owned by it: unless either is none or destroyed (of the flag 0x20
	// at 16). For a player, reports the pickup (of a3) to it, sets the protection (at 4632 of its
	// player) of the item, and sets its overweight (at 3656) of the weights of its items (at 488)
	// above its capacity (at 490). For a key (of the class 0x40), plays the sound 820.
	a1 := unsafe.Pointer(a1p)
	it := unsafe.Pointer(item)
	if a1 == nil || it == nil || uint8(AsObjectP(a1).ObjFlags)&0x20 != 0 || uint8(AsObjectP(it).ObjFlags)&0x20 != 0 {
		return
	}
	AsObjectP(it).Field125 = nil
	AsObjectP(it).InvNextItem = AsObjectP(u32Ptr(uint32(uintptr(unsafe.Pointer(AsObjectP(a1).InvFirstItem)))))
	if v4 := unsafe.Pointer(AsObjectP(a1).InvFirstItem); v4 != nil {
		AsObjectP(v4).Field125 = AsObjectP(u32Ptr(uint32(uintptr(it))))
	}
	AsObjectP(a1).InvFirstItem = AsObjectP(u32Ptr(uint32(uintptr(it))))
	AsObjectP(it).InvHolder = AsObjectP(u32Ptr(uint32(uintptr(a1))))
	nox_xxx_unitSetOwner_4EC290(a1p, item)
	if uint8(AsObjectP(a1).ObjClass)&4 != 0 {
		v5 := unsafe.Pointer(asPlayerUpdate(AsObjectP(a1).UpdateData).Player)
		if a3 != 0 {
			nox_xxx_netReportPickup_4D8A60(C.int(AsPlayerP(v5).PlayerInd), item)
		}
		nox_xxx_protect_56FBF0(C.int(AsPlayerP(v5).Prot4632), item)
		v3 := int32(0)
		for i := unsafe.Pointer(AsObjectP(a1).InvFirstItem); i != nil; i = unsafe.Pointer(AsObjectP(i).InvNextItem) {
			v3 += int32(AsObjectP(i).Weight)
		}
		AsPlayerP(v5).Field3656 = uint32(bool2int(v3 > int32(AsObjectP(a1).CarryCapacity)))
	}
	if uint8(AsObjectP(it).ObjClass)&0x40 != 0 {
		nox_xxx_aud_501960(820, a1p, 0, 0)
	}
}

//export nox_xxx_rewardAbilityBook_4F0C70
func nox_xxx_rewardAbilityBook_4F0C70(a1 C.int) *C.uint32_t {
	// A new ability book (of the ability at 0 of its data at 736) of the marker a1: of a random
	// ability (1 to 5), or of the flag 2 at 4 of its data at 692, of a random one of the allowed
	// abilities (of the bytes of 1 at 145 to 150, of their indexes). It is none of the ability 0,
	// of none allowed, or of no book made.
	v1 := (*rewardMarkerInit)(AsObjectP(intPtr(a1)).InitData)
	var v8 int
	if v1.Field4&2 == 0 {
		v8 = nox_common_randomInt_415FA0(1, 5)
	} else {
		v2 := 0
		for i := 0; i < 6; i++ {
			if v1.Abilities[i] == 1 {
				v2++
			}
		}
		if v2 == 0 {
			return nil
		}
		v5 := nox_common_randomInt_415FA0(0, v2-1)
		v6, v7 := 0, 0
		for {
			if v1.Abilities[v7] == 1 {
				if v6 == v5 {
					break
				}
				v6++
			}
			if v7++; v7 >= 6 {
				return nil
			}
		}
		v8 = v7
	}
	if v8 == 0 {
		return nil
	}
	res := nox_xxx_newObjectByTypeID_4E3810(internCStr("AbilityBook"))
	if res != nil {
		*(*uint8)(AsObjectP(unsafe.Pointer(res)).UseData.Ptr) = uint8(v8)
	}
	return (*C.uint32_t)(unsafe.Pointer(res))
}

//export nox_xxx_playerRespawnItem_4EF750
func nox_xxx_playerRespawnItem_4EF750(a1p *nox_object_t, a2 *C.char, a3 *C.int, a4, a5 C.int) *nox_object_t {
	// A new item of the type a2 for the player a1p: inited (of its init at 688, with 0), of the
	// modifiers a3 (if any), placed into the inventory of a1p (with a4 and a5), of no flag 0x80000
	// (at 16), and for the weapons, the armors and the wands (of the classes 0x3001000), of the
	// flag 1 at 4 of its update data (at 748). It is none of no item made.
	v6 := nox_xxx_newObjectByTypeID_4E3810(a2)
	if v6 == nil {
		return nil
	}
	p := unsafe.Pointer(v6)
	if fn := AsObjectP(p).Init; fn != nil {
		ccall.CallVoidUPtr2(fn, uintptr(p), 0)
	}
	if a3 != nil {
		nox_xxx_modifSetItemAttrs_4E4990(v6, a3)
	}
	nox_xxx_inventoryServPlace_4F36F0(a1p, v6, int(a4), int(a5))
	v8 := uint32(AsObjectP(p).ObjClass)
	AsObjectP(p).ObjFlags = object.Flags(uint32(AsObjectP(p).ObjFlags) & 0xFFF7FFFF)
	if v8&0x3001000 != 0 {
		(*mapItemUpdate)(AsObjectP(p).UpdateData).Field4 |= 1
	}
	return v6
}
