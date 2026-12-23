package legacy

/*
#include "GAME3_3.h"
#include "GAME4.h"

extern uint32_t dword_5d4594_2488720;
extern uint32_t dword_5d4594_2488724;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export sub_53E3A0
func sub_53E3A0(a1 C.int, obj *C.nox_object_t) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	po := unsafe.Pointer(obj)
	if uint32(AsObjectP(po).ObjClass)&0x2000000 == 0 || uint32(AsObjectP(po).ObjFlags)&0x100 == 0 {
		return 0
	}
	found := false
	for it := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); it != 0; it = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(it)).InvNextItem)) {
		if it == uintptr(po) {
			found = true
			break
		}
	}
	if !found {
		return 0
	}
	AsObjectP(po).ObjFlags = object.Flags(uint32(AsObjectP(po).ObjFlags) &^ uint32(0x100))
	if uint8(AsObjectP(p1).ObjSubClass)&0x10 != 0 {
		nox_xxx_npcSetItemEquipFlags_4E4B20(a1, (*nox_object_t)(po), 0)
	}
	AsObjectP(po).ObjFlags = object.Flags(uint32(AsObjectP(po).ObjFlags) & 0xEFFFFFFF)
	nox_xxx_recalculateArmorVal_53E300((*C.uint32_t)(p1))
	nox_xxx_itemApplyDisengageEffect_4F3030((*nox_object_t)(po), a1)
	return 1
}

//export sub_53E430
func sub_53E430(a1 *C.uint32_t, obj *C.nox_object_t, a3, a4 C.int) C.int {
	p1 := unsafe.Pointer(a1)
	po := unsafe.Pointer(obj)
	if uint32(AsObjectP(po).ObjClass)&0x2000000 == 0 {
		return 0
	}
	v4 := uint32(AsObjectP(po).ObjFlags)
	if v4&0x100 == 0 {
		return 0
	}
	v5 := uint32(AsObjectP(p1).ObjClass)
	if v5&2 != 0 {
		return sub_53E3A0(C.int(uintptr(p1)), obj)
	}
	if v5&4 == 0 {
		return 0
	}
	v8 := AsObjectP(p1).UpdateData
	found := false
	for it := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); it != 0; it = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(it)).InvNextItem)) {
		if it == uintptr(po) {
			found = true
			break
		}
	}
	if !found {
		return 0
	}
	AsObjectP(po).ObjFlags = object.Flags(v4 & 0xEFFFFEFF)
	v9 := unsafe.Pointer(asPlayerUpdate(v8).Player)
	AsPlayerP(v9).ArmorEquip = AsPlayerP(v9).ArmorEquip &^ uint32(nox_xxx_unitArmorInventoryEquipFlags_415C70((*nox_object_t)(po)))
	if a3 != 0 {
		nox_xxx_netReportDequip_4D8590(C.int(AsPlayerP(v9).PlayerInd), (*nox_object_t)(po))
	}
	if a4 != 0 {
		nox_xxx_netReportDequip_4D84C0(255, (*nox_object_t)(po))
	}
	nox_xxx_recalculateArmorVal_53E300(a1)
	nox_xxx_itemApplyDisengageEffect_4F3030((*nox_object_t)(po), C.int(uintptr(p1)))
	if uint8(AsObjectP(po).ObjSubClass)&2 != 0 {
		v10 := uint8(asPlayerUpdate(v8).State)
		if v10 == 15 || v10 == 16 || v10 == 17 {
			C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p1), 13)
		}
	}
	return 1
}

//export nox_xxx_NPCEquipArmor_53E520
func nox_xxx_NPCEquipArmor_53E520(a1 C.int, a2 *C.uint32_t) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(a2)
	if uint32(AsObjectP(p2).ObjClass)&0x2000000 == 0 || uint32(AsObjectP(p2).ObjFlags)&0x100 != 0 {
		return 0
	}
	found := false
	for v4 := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); v4 != 0; v4 = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(v4)).InvNextItem)) {
		if v4 == uintptr(p2) {
			found = true
			break
		}
	}
	if !found {
		return 0
	}
	sub2 := uint32(AsObjectP(p2).ObjSubClass)
	for v3 := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); v3 != 0; v3 = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(v3)).InvNextItem)) {
		p3 := unsafe.Pointer(v3)
		if uint32(AsObjectP(p3).ObjClass)&0x2000000 != 0 && uint32(AsObjectP(p3).ObjFlags)&0x100 != 0 && uint32(AsObjectP(p3).ObjSubClass) == sub2 {
			sub_53E3A0(a1, (*C.nox_object_t)(p3))
			break
		}
	}
	AsObjectP(p2).ObjFlags = object.Flags(uint32(AsObjectP(p2).ObjFlags) | 0x100)
	if uint8(AsObjectP(p1).ObjSubClass)&0x10 != 0 {
		nox_xxx_npcSetItemEquipFlags_4E4B20(a1, (*nox_object_t)(p2), 1)
	}
	if sub_53E2D0(C.int(uintptr(p2))) == 0 {
		AsObjectP(p2).ObjFlags = object.Flags(uint32(AsObjectP(p2).ObjFlags) | 0x10000000)
	}
	nox_xxx_recalculateArmorVal_53E300((*C.uint32_t)(p1))
	nox_xxx_itemApplyEngageEffect_4F2FF0((*nox_object_t)(p2), a1)
	if uint32(AsObjectP(p2).ObjSubClass)&2 != 0 {
		sub_53E600((*C.uint32_t)(p1))
	}
	return 1
}

//export sub_53E600
func sub_53E600(a1 *C.uint32_t) {
	if a1 == nil {
		return
	}
	p1 := unsafe.Pointer(a1)
	for i := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); i != 0; i = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(i)).InvNextItem)) {
		pi := unsafe.Pointer(i)
		if uint32(AsObjectP(pi).ObjFlags)&0x100 != 0 && uint32(AsObjectP(pi).ObjClass)&0x1001000 != 0 && nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(pi))&0x7FFE40C != 0 {
			nox_xxx_playerDequipWeapon_53A140(a1, (*C.nox_object_t)(pi), 1, 1)
		}
	}
}

//export nox_xxx_playerEquipArmor_53E650
func nox_xxx_playerEquipArmor_53E650(a1 *C.uint32_t, item *C.nox_object_t, a3, a4 C.int) C.int {
	p1 := unsafe.Pointer(a1)
	pi := unsafe.Pointer(item)
	if uint32(AsObjectP(pi).ObjClass)&0x2000000 == 0 || uint32(AsObjectP(pi).ObjFlags)&0x100 != 0 {
		return 0
	}
	v5 := uint32(AsObjectP(p1).ObjClass)
	if v5&2 != 0 {
		return nox_xxx_NPCEquipArmor_53E520(C.int(uintptr(p1)), (*C.uint32_t)(pi))
	}
	if v5&4 == 0 {
		return 0
	}
	v7 := AsObjectP(p1).UpdateData
	v8 := nox_xxx_armorHaveSameSubclass_53E7B0(C.int(uintptr(p1)), C.int(uintptr(pi)))
	pl := unsafe.Pointer(asPlayerUpdate(v7).Player)
	if nox_xxx_playerClassCanUseItem_57B3D0((*nox_object_t)(pi), int8(uint8(AsPlayerP(pl).PlayerClass()))) == 0 {
		cs, freeCs := alloc.CString("armor.c:ArmorEquipClassFail")
		defer freeCs()
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
		if a4 != 0 {
			nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
		}
		return 0
	}
	if !bool(nox_xxx_playerCheckStrength_4F3180((*nox_object_t)(p1), (*nox_object_t)(pi))) {
		cs, freeCs := alloc.CString("armor.c:ArmorEquipStrengthFail")
		defer freeCs()
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
		if a4 != 0 {
			nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
		}
		return 0
	}
	if v8 != nil {
		sub_53E430(a1, (*C.nox_object_t)(unsafe.Pointer(v8)), 1, 1)
	}
	AsObjectP(pi).ObjFlags = object.Flags(uint32(AsObjectP(pi).ObjFlags) | 0x100)
	AsPlayerP(pl).ArmorEquip = AsPlayerP(pl).ArmorEquip | uint32(nox_xxx_unitArmorInventoryEquipFlags_415C70((*nox_object_t)(pi)))
	nox_xxx_netReportEquip_4D8540(C.int(AsPlayerP(pl).PlayerInd), (*C.uint32_t)(pi), a3)
	if sub_53E2D0(C.int(uintptr(pi))) == 0 {
		AsObjectP(pi).ObjFlags = object.Flags(uint32(AsObjectP(pi).ObjFlags) | 0x10000000)
	}
	nox_xxx_recalculateArmorVal_53E300(a1)
	nox_xxx_itemApplyEngageEffect_4F2FF0((*nox_object_t)(pi), C.int(uintptr(p1)))
	if uint32(AsObjectP(pi).ObjSubClass)&2 != 0 {
		sub_53E600(a1)
	}
	return 1
}

func g336HasAnyMod(mods unsafe.Pointer) bool {
	if mods == nil {
		return false
	}
	for _, m := range (*server.ModifierInitData)(mods).Modifiers {
		if m != nil {
			return true
		}
	}
	return false
}

//export nox_xxx_pickupArmor_53E7F0
func nox_xxx_pickupArmor_53E7F0(a1, a2, a3, a4 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	s := GetServer().S()
	if memmap.Uint32(0x5D4594, 2488712) == 0 {
		*memmap.PtrUint32(0x5D4594, 2488712) = uint32(s.Types.IndByID("StreetSneakers"))
		*memmap.PtrUint32(0x5D4594, 2488716) = uint32(s.Types.IndByID("WizardRobe"))
		C.dword_5d4594_2488720 = C.uint32_t(s.Types.IndByID("WoodenShield"))
		C.dword_5d4594_2488724 = C.uint32_t(s.Types.IndByID("SteelShield"))
	}
	if !noxflags.HasGame(noxflags.GameFlag(2048)) && !noxflags.HasGame(noxflags.GameFlag(4096)) && sub_409F40(2) != 0 && sub_4E7EC0(a1, (*C.nox_object_t)(p2)) != 0 {
		cs, freeCs := alloc.CString("armor.c:CannotPickupDuplicateArmor")
		defer freeCs()
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
		nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
		return 0
	}
	if !noxflags.HasGame(noxflags.GameFlag(2048)) && !noxflags.HasGame(noxflags.GameFlag(4096)) && uint8(AsObjectP(p1).ObjClass)&4 != 0 {
		pl := unsafe.Pointer(uintptr(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(AsObjectP(p1).UpdateData).Player)))))
		if nox_xxx_playerClassCanUseItem_57B3D0((*nox_object_t)(p2), int8(uint8(AsPlayerP(pl).PlayerClass()))) == 0 {
			cs, freeCs := alloc.CString("armor.c:ArmorEquipClassFail")
			defer freeCs()
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
			nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
			return 0
		}
	}
	if nox_xxx_pickupDefault_4F31E0((*nox_object_t)(p1), (*nox_object_t)(p2), int(a3)) != 1 {
		return 0
	}
	if uint8(AsObjectP(p1).ObjClass)&4 != 0 && sub_419E60((*nox_object_t)(p1)) == 0 {
		v7 := nox_xxx_armorHaveSameSubclass_53E7B0(a1, a2)
		v6 := AsObjectP(p1).UpdateData
		sneakID := memmap.Uint32(0x5D4594, 2488712)
		robeID := memmap.Uint32(0x5D4594, 2488716)
		woodID := uint32(C.dword_5d4594_2488720)
		steelID := uint32(C.dword_5d4594_2488724)
		done := false
		if v7 != nil {
			v8 := uint32(AsObjectP(unsafe.Pointer(v7)).TypeInd)
			if v8 != woodID && v8 != steelID && v8 != sneakID && v8 != robeID {
				done = true
			} else if v8 == robeID {
				if !g336HasAnyMod(AsObjectP(unsafe.Pointer(v7)).InitData) {
					nox_xxx_playerEquipArmor_53E650((*C.uint32_t)(p1), (*C.nox_object_t)(p2), a4, 0)
				}
				done = true
			}
		}
		if !done {
			if uint8(AsObjectP(p2).ObjSubClass)&2 == 0 {
				nox_xxx_playerEquipArmor_53E650((*C.uint32_t)(p1), (*C.nox_object_t)(p2), a4, 0)
			} else if v7 == nil {
				wep := (*server.Object)(unsafe.Pointer(uintptr(asPlayerUpdate(v6).Field26)))
				if wep == nil || uint32(wep.ObjSubClass)&0x7FFE40C == 0 {
					nox_xxx_playerEquipArmor_53E650((*C.uint32_t)(p1), (*C.nox_object_t)(p2), a4, 0)
				}
			} else {
				v12 := AsObjectP(unsafe.Pointer(v7)).InitData
				v13 := uint32(AsObjectP(unsafe.Pointer(v7)).TypeInd)
				if v13 == woodID {
					if !g336HasAnyMod(v12) {
						nox_xxx_playerEquipArmor_53E650((*C.uint32_t)(p1), (*C.nox_object_t)(p2), a4, 0)
					}
				} else if v13 == steelID {
					v16 := uint32(AsObjectP(p2).TypeInd)
					if v16 == woodID {
						if !g336HasAnyMod(v12) && g336HasAnyMod(AsObjectP(p2).InitData) {
							nox_xxx_playerEquipArmor_53E650((*C.uint32_t)(p1), (*C.nox_object_t)(p2), a4, 0)
						}
					} else if v16 == steelID {
						if !g336HasAnyMod(v12) {
							nox_xxx_playerEquipArmor_53E650((*C.uint32_t)(p1), (*C.nox_object_t)(p2), a4, 0)
						}
					}
				}
			}
		}
	}
	v15 := AsObjectP(p2).Material
	switch {
	case v15&0x10 != 0:
		nox_xxx_aud_501960(804, (*C.nox_object_t)(p1), 0, 0)
	case v15&8 != 0:
		nox_xxx_aud_501960(810, (*C.nox_object_t)(p1), 0, 0)
	case v15&4 != 0:
		nox_xxx_aud_501960(807, (*C.nox_object_t)(p1), 0, 0)
	case v15&2 != 0:
		if uint8(AsObjectP(p2).ObjSubClass)&0x20 != 0 {
			nox_xxx_aud_501960(816, (*C.nox_object_t)(p1), 0, 0)
		} else {
			nox_xxx_aud_501960(813, (*C.nox_object_t)(p1), 0, 0)
		}
	}
	nox_xxx_decay_5116F0((*C.nox_object_t)(p2))
	return 1
}

//export nox_xxx_dropArmor_53EB70
func nox_xxx_dropArmor_53EB70(a1 C.int, a2 *C.uint32_t, a3 *C.int) C.int {
	if C.nox_xxx_dropDefault_4ED290((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a1)))), (*C.nox_object_t)(unsafe.Pointer(a2)), (*C.float2)(unsafe.Pointer(a3))) != 1 {
		return 0
	}
	sub_53EAE0(C.int(uintptr(unsafe.Pointer(a2))))
	if !noxflags.HasGame(noxflags.GameFlag(2048)) && !noxflags.HasGame(noxflags.GameFlag(4096)) && sub_409F40(2) != 0 {
		nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(unsafe.Pointer(a2)), C.int(25*GetServer().S().TickRate()))
	}
	return 1
}
