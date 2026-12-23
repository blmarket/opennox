package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the checks of the effectiveness modifiers of the items, the equips of the clients
// (of the players and the NPCs), and the animations of the actions of the monsters and the states
// of the actions of the players, ported to Go. They keep their C names and signatures, for the C
// code that calls them.

type modifRuleEntry189 struct {
	_            [16]byte
	DisallowArm  uint32 // 4, 16
	DisallowWeap uint32 // 5, 20
}

type weaponUse189 struct {
	_       [96]byte
	Field96 uint8 // 96
}

var (
	_ = [1]struct{}{}[16-unsafe.Offsetof(modifRuleEntry189{}.DisallowArm)]
	_ = [1]struct{}{}[20-unsafe.Offsetof(modifRuleEntry189{}.DisallowWeap)]
	_ = [1]struct{}{}[96-unsafe.Offsetof(weaponUse189{}.Field96)]
)

//export sub_4F27E0
func sub_4F27E0(a1 C.int) C.int {
	// Whether the modifier (at 0 of the data at 692) of the item a1 is allowed for it: of its entry
	// (of 24 bytes at 210704 for weapons, of the class 0x1000000, else at 210848, of the pointers
	// at 4, until none at 8 of the next), of the equipped flags of the item in the flags of the
	// modifier (at 28 for weapons, else at 32), and not in the flags of the entry (at 20 for
	// weapons, else at 16).
	p := intPtr(a1)
	v1 := *(*unsafe.Pointer)(AsObjectP(p).InitData)
	if v1 == nil {
		return 1
	}
	var v2 uint32
	if uint32(AsObjectP(p).ObjClass)&0x1000000 != 0 {
		v2 = uint32(nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(p)))
	} else {
		v2 = uint32(nox_xxx_unitArmorInventoryEquipFlags_415C70((*nox_object_t)(p)))
	}
	weapon := uint32(AsObjectP(p).ObjClass)&0x1000000 != 0
	base := uintptr(210848)
	if weapon {
		base = 210704
	}
	if memmap.Uint32(0x587000, base+8) == 0 {
		return 0
	}
	v4 := uintptr(0)
	for memmap.Uint32(0x587000, base+4+24*v4) != uint32(uintptr(v1)) {
		v4++
		if memmap.Uint32(0x587000, base+8+24*v4) == 0 {
			return 0
		}
	}
	eff := (*server.ModifierEff)(v1)
	ent := (*modifRuleEntry189)(memmap.PtrOff(0x587000, base+24*v4))
	if weapon {
		if v2&eff.AllowWeapons28 == 0 || v2&ent.DisallowWeap != 0 {
			return 0
		}
	} else if v2&eff.AllowArmor32 == 0 || v2&ent.DisallowArm != 0 {
		return 0
	}
	return 1
}

// equipModifiers sets the 4 modifiers (at 4) of the entry e of the equips, of the ids of the bytes
// at a4, and returns the last one.
func equipModifiers(e unsafe.Pointer, a4 C.int) *C.char {
	var res unsafe.Pointer
	entry := (*server.EquipmentData)(e)
	ids := unsafe.Slice((*byte)(intPtr(a4)), 4)
	for i, id := range ids {
		res = nox_xxx_modifGetDescById_413330(int32(id))
		entry.Field4[i] = res
	}
	return (*C.char)(res)
}

//export nox_xxx_clientEquipWeaponArmor_417AA0
func nox_xxx_clientEquipWeaponArmor_417AA0(a1 C.char, a2, a3, a4 C.int) *C.char {
	// Equips the weapon (of a1 80 or 81) or the armor (else) of the flag a3 to the player of the
	// id a2: adds the flag to its flags (at 4 for weapons, else at 0), then sets its first free
	// entry (of no flag at 0: of 27 at 2324 for weapons, else 26 at 2972) to the flag and the
	// modifiers. Its result is the last modifier, the player of no free entry, or none of no
	// player.
	pl := unsafe.Pointer(nox_common_playerInfoGetByID_417040(int(a2)))
	if pl == nil {
		return nil
	}
	owner := AsPlayerP(pl)
	flags, items := &owner.ArmorEquip, owner.Armor[:]
	if a1 == 81 || a1 == 80 {
		flags, items = &owner.WeaponEquip, owner.Weapon[:]
	}
	*flags |= uint32(a3)
	for i := range items {
		if items[i].Field0 == 0 {
			items[i].Field0 = uint32(a3)

			return equipModifiers(unsafe.Pointer(&items[i]), a4)
		}
	}
	return (*C.char)(pl)
}

//export nox_xxx_clientEquip_49A3D0
func nox_xxx_clientEquip_49A3D0(a1 C.char, a2, a3, a4 C.int) *C.char {
	// Equips the weapon (of a1 80 or 81) or the armor (else) of the flag a3 to the NPC of the id
	// a2: sets its first free entry (of no flag at 0: of 27 at 32 for weapons, else 26 at 680) to
	// the flag and the modifiers, after the flag added to its flags (at 1304 for weapons, else at
	// 1308). Its result is the last modifier, the NPC of no free entry, or none of no NPC.
	npc := nox_npc_by_id(int(a2))
	if npc == nil {
		return nil
	}
	owner := (*server.NPC)(npc)
	flags, items := &owner.ArmorEquip, owner.Armor[:]
	if a1 == 81 || a1 == 80 {
		flags, items = &owner.WeaponEquip, owner.Weapon[:]
	}

	for i := range items {
		if items[i].Field0 == 0 {
			items[i].Field0 = uint32(a3)
			*flags |= uint32(a3)
			return equipModifiers(unsafe.Pointer(&items[i]), a4)
		}
	}
	return (*C.char)(npc)
}

//export nox_xxx_mobActionToAnimation_533790
func nox_xxx_mobActionToAnimation_533790(a1 C.int) C.int {
	// The animation of the action of the top (the signed byte at 544, of the stack of 24 bytes at
	// 552) of the monster a1 (8 of none): of the flag 0x4000 (at 1440) of the attacks; of the
	// animation 8, 0 for the mimics of the flag 0x40000 and 14 for the plants of no word at 1196;
	// of the animation 9, 15 for the zombies of the flag 0x80000.
	v1 := AsObjectP(intPtr(a1)).UpdateData
	v3 := uint32(8)
	if v2 := asMonsterUpdate(v1).AIStackInd; v2 != -1 {
		switch currentMonsterAction(v1).Action {
		case 7, 8, 0xA, 0xD, 0x1D, 0x24, 0x25:
			v3 = (uint32(asMonsterUpdate(v1).StatusFlags)&0x4000 | 0x30000) >> 14
		case 9:
			v3 = 12
		case 0x10:
			v3 = 1
		case 0x11:
			v3 = 3
		case 0x12, 0x13, 0x14:
			v3 = 7
		case 0x15, 0x17:
			v3 = 5
		case 0x16:
			v3 = 6
		case 0x18:
			v3 = 13
		case 0x1E:
			v3 = 9
		case 0x1F:
			v3 = 10
		case 0x21, 0x23:
			v3 = 14
		case 0x22:
			v3 = 15
		}
	}
	if nox_xxx_unitIsMimic_534840(a1) != 0 && v3 == 8 {
		if uint32(asMonsterUpdate(v1).StatusFlags)&0x40000 != 0 {
			return 0
		}
		return C.int(v3)
	}
	if nox_xxx_unitIsPlant_534A10(a1) != 0 && v3 == 8 {
		if uint32(uintptr(unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy))) == 0 {
			return 14
		}
		return C.int(v3)
	}
	if nox_xxx_unitIsZombie_534A40(a1) == 0 || v3 != 9 || uint32(asMonsterUpdate(v1).StatusFlags)&0x80000 == 0 {
		return C.int(v3)
	}
	return 15
}

//export nox_common_mapPlrActionToStateId_4FA2B0
func nox_common_mapPlrActionToStateId_4FA2B0(a1 *nox_object_t) C.int {
	// The state of the action (at 88 of the data at 748) of the player unit a1. Of the actions 1,
	// 14 and 22: 46 of the ability 2 active (of its value), 45 of the ability 1, else of the flags
	// of the weapons (at 4 of the player at 276): 29 or 31 (of the bit 2 of the byte at 96 of the
	// data at 736 of the weapon at 104) of the flags 0x47F0000, the byte at 8 of the player of the
	// flags 0 or 1, else of the state of the weapon (sub_4FA280).
	v1 := AsObjectP(unsafe.Pointer(a1)).UpdateData
	switch asPlayerUpdate(v1).State {
	case 0:
		return 4
	case 1, 0xE, 0x16:
		if nox_common_playerIsAbilityActive_4FC250(a1, 2) != 0 && nox_xxx_probablyWarcryCheck_4FC3E0(a1, 2) != 0 {
			return 46
		}
		if nox_common_playerIsAbilityActive_4FC250(a1, 1) != 0 {
			return 45
		}
		pl := asPlayerUpdate(v1).Player
		v3 := pl.WeaponEquip
		if v3&0x47F0000 != 0 {
			useData := AsObjectP(intPtr(C.int(asPlayerUpdate(v1).Field26))).UseData.Ptr
			return C.int(^(*weaponUse189)(useData).Field96&2 | 0x1D)
		}
		if v3 == 0 || v3 == 1 {
			if b := uint8(pl.Field8); b != 0 {
				return C.int(b)
			}
		}
		return sub_4FA280(C.int(v3))
	case 2, 0xA:
		return 21
	case 3:
		return 1
	case 4:
		return 2
	case 5:
		return 6
	case 0xC:
		return 3
	case 0xD:
		if asPlayerUpdate(v1).Player.WeaponEquip&0x400 != 0 {
			return 0x26
		}
		return 0
	case 0xF, 0x10, 0x11:
		return 40
	case 0x12:
		return 48
	case 0x13:
		return 49
	case 0x14:
		return 47
	case 0x15:
		return 30
	case 0x17:
		return 50
	case 0x18:
		return 19
	case 0x19:
		return 20
	case 0x1A:
		return 15
	case 0x1B, 0x1C, 0x1D:
		return 16
	case 0x1E:
		return 52
	case 0x20:
		return 54
	}
	return 0
}
