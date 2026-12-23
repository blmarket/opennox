package legacy

/*
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_3.h"

extern unsigned int gameex_flags;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type playerShieldSlot333 struct {
	_      [2500]byte
	Shield uint32
}

var _ = [1]struct{}{}[2500-unsafe.Offsetof(playerShieldSlot333{}.Shield)]

//export nox_xxx_equipWeaponNPC_53A030
func nox_xxx_equipWeaponNPC_53A030(a1, a2 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	v2 := AsObjectP(p1).UpdateData
	if uint32(AsObjectP(p2).ObjClass)&0x1001000 == 0 || uint32(AsObjectP(p2).ObjFlags)&0x100 == 0 {
		return 0
	}
	found := false
	for it := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); it != 0; it = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(it)).InvNextItem)) {
		if it == uintptr(uint32(a2)) {
			found = true
			break
		}
	}
	if !found {
		return 0
	}
	asMonsterUpdate(v2).Field517 &^= 0xFF
	AsObjectP(p2).ObjFlags = object.Flags(uint32(AsObjectP(p2).ObjFlags) &^ uint32(0x100))
	if uint8(AsObjectP(p1).ObjSubClass)&0x10 != 0 {
		nox_xxx_npcSetItemEquipFlags_4E4B20(a1, (*nox_object_t)(p2), 0)
	}
	if uint8(AsObjectP(p2).ObjSubClass)&0xC != 0 {
		sub_53A0F0(a1, 1, 1)
	}
	if uint8(AsObjectP(p2).ObjSubClass)&2 == 0 {
		asMonsterUpdate(v2).Field516 = 0
	}
	nox_xxx_itemApplyDisengageEffect_4F3030((*nox_object_t)(p2), a1)
	sub_4FEB60(a1, a2)
	return 1
}

//export sub_53A0F0
func sub_53A0F0(a1, a2, a3 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	for v3 := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); v3 != 0; v3 = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(v3)).InvNextItem)) {
		if uint32(AsObjectP(unsafe.Pointer(v3)).ObjFlags)&0x100 != 0 && nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(unsafe.Pointer(v3))) == 2 {
			nox_xxx_playerDequipWeapon_53A140((*C.uint32_t)(p1), (*C.nox_object_t)(unsafe.Pointer(v3)), a2, a3)
			return
		}
	}
}

//export nox_xxx_playerDequipWeapon_53A140
func nox_xxx_playerDequipWeapon_53A140(a1 *C.uint32_t, item *C.nox_object_t, a3, a4 C.int) C.int {
	p1 := unsafe.Pointer(a1)
	pi := unsafe.Pointer(item)
	eflags := nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(pi))
	if uint32(AsObjectP(p1).ObjClass)&2 != 0 {
		return nox_xxx_equipWeaponNPC_53A030(C.int(uintptr(p1)), C.int(uintptr(pi)))
	}
	if uint32(AsObjectP(p1).ObjClass)&4 == 0 || uint32(AsObjectP(pi).ObjClass)&0x1001000 == 0 {
		return 0
	}
	v10 := AsObjectP(p1).UpdateData
	if asPlayerUpdate(v10).State == 1 {
		C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p1), 13)
	}
	v11 := uintptr(asPlayerUpdate(v10).Field26)
	if v11 == 0 || (v11 != uintptr(pi) && eflags != 2) {
		return 0
	}
	if eflags&0xC != 0 {
		sub_53A0F0(C.int(uintptr(p1)), a3, a4)
	}
	sub_4FEB60(C.int(uintptr(p1)), C.int(uintptr(pi)))
	pl := unsafe.Pointer(asPlayerUpdate(v10).Player)
	if eflags == 2 {
		AsObjectP(pi).ObjFlags = object.Flags(uint32(AsObjectP(pi).ObjFlags) & 0xFFFFFEFF)
		AsPlayerP(pl).WeaponEquip = AsPlayerP(pl).WeaponEquip & 0xFFFFFFFD
		if a3 != 0 {
			nox_xxx_netReportDequip_4D8590(C.int(AsPlayerP(pl).PlayerInd), (*nox_object_t)(pi))
		}
		if a4 != 0 {
			nox_xxx_netReportDequip_4D84C0(255, (*nox_object_t)(pi))
		}
	} else if v13 := uintptr(asPlayerUpdate(v10).Field26); v13 != 0 {
		p13 := unsafe.Pointer(v13)
		AsObjectP(p13).ObjFlags = object.Flags(uint32(AsObjectP(p13).ObjFlags) & 0xFFFFFEFF)
		AsPlayerP(pl).WeaponEquip = AsPlayerP(pl).WeaponEquip &^ uint32(nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(p13)))
		if a3 != 0 {
			nox_xxx_netReportDequip_4D8590(C.int(AsPlayerP(pl).PlayerInd), (*nox_object_t)(p13))
		}
		if a4 != 0 {
			nox_xxx_netReportDequip_4D84C0(255, (*nox_object_t)(pi))
		}
		asPlayerUpdate(v10).Field26 = 0
	}
	nox_xxx_itemApplyDisengageEffect_4F3030((*nox_object_t)(pi), C.int(uintptr(p1)))
	if C.gameex_flags&2 != 0 {
		sub_980523((*nox_object_t)(p1))
		v16 := AsObjectP(p1).UpdateData
		w108 := uintptr(asPlayerUpdate(v16).Field27)
		if w108 == 0 || nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(unsafe.Pointer(w108)))&0x7FFE40C == 0 {
			pl2 := unsafe.Pointer(asPlayerUpdate(v16).Player)
			v17 := uintptr((*playerShieldSlot333)(pl2).Shield)
			if v17 != 0 && uint8(AsObjectP(unsafe.Pointer(v17)).ObjFlags) == 16 {
				C.nox_xxx_playerTryEquip_4F2F70((*C.nox_object_t)(p1), (*C.nox_object_t)(unsafe.Pointer(v17)))
			} else if v18 := sub_9805EB((*C.nox_object_t)(p1)); v18 != nil {
				C.nox_xxx_playerTryEquip_4F2F70((*C.nox_object_t)(p1), v18)
			}
		}
	}
	return 1
}

//export nox_xxx_NPCEquipWeapon_53A2C0
func nox_xxx_NPCEquipWeapon_53A2C0(a1 C.int, item *C.nox_object_t) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	pi := unsafe.Pointer(item)
	v2 := AsObjectP(p1).UpdateData
	if uint32(AsObjectP(pi).ObjClass)&0x1001000 == 0 || uint32(AsObjectP(pi).ObjFlags)&0x100 != 0 {
		return 0
	}
	found := false
	for it := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); it != 0; it = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(it)).InvNextItem)) {
		if it == uintptr(pi) {
			found = true
			break
		}
	}
	if !found {
		return 0
	}
	asMonsterUpdate(v2).Field517 &^= 0xFF
	if uint32(AsObjectP(pi).ObjSubClass)&0xC == 0 {
		sub_53A0F0(a1, 1, 1)
	}
	v5 := uint32(AsObjectP(pi).ObjSubClass)
	if v5&2 == 0 {
		for v6 := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); v6 != 0; v6 = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(v6)).InvNextItem)) {
			p6 := unsafe.Pointer(v6)
			if uint32(AsObjectP(p6).ObjFlags)&0x100 != 0 && uint32(AsObjectP(p6).ObjClass)&0x1001000 != 0 && (v5&0xC == 0 || uint8(AsObjectP(p6).ObjSubClass)&2 == 0) {
				nox_xxx_equipWeaponNPC_53A030(a1, C.int(v6))
				break
			}
		}
	}
	AsObjectP(pi).ObjFlags = object.Flags(uint32(AsObjectP(pi).ObjFlags) | 0x100)
	if uint8(AsObjectP(p1).ObjSubClass)&0x10 != 0 {
		nox_xxx_npcSetItemEquipFlags_4E4B20(a1, (*nox_object_t)(pi), 1)
	}
	if uint32(AsObjectP(pi).ObjSubClass)&2 == 0 {
		asMonsterUpdate(v2).Field516 = uint32(uintptr(pi))
	}
	nox_xxx_itemApplyEngageEffect_4F2FF0((*nox_object_t)(pi), a1)
	if nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(pi))&0x7FFE40C != 0 {
		sub_53A3D0((*C.uint32_t)(p1))
	}
	return 1
}

//export sub_53A3D0
func sub_53A3D0(a1 *C.uint32_t) {
	if a1 == nil {
		return
	}
	p1 := unsafe.Pointer(a1)
	for i := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); i != 0; i = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(i)).InvNextItem)) {
		pi := unsafe.Pointer(i)
		if uint32(AsObjectP(pi).ObjClass)&0x2000000 != 0 && uint32(AsObjectP(pi).ObjFlags)&0x100 != 0 && nox_xxx_unitArmorInventoryEquipFlags_415C70((*nox_object_t)(pi))&0x3000000 != 0 {
			C.sub_53E430(a1, (*C.nox_object_t)(pi), 1, 1)
		}
	}
}

//export nox_xxx_playerEquipWeapon_53A420
func nox_xxx_playerEquipWeapon_53A420(a1 *C.uint32_t, item *C.nox_object_t, a3, a4 C.int) C.int {
	p1 := unsafe.Pointer(a1)
	pi := unsafe.Pointer(item)
	v4 := nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(pi))
	if uint32(AsObjectP(pi).ObjClass)&0x1001000 == 0 || uint32(AsObjectP(pi).ObjFlags)&0x100 != 0 {
		return 0
	}
	v6 := uint32(AsObjectP(p1).ObjClass)
	if v6&2 != 0 {
		return nox_xxx_NPCEquipWeapon_53A2C0(C.int(uintptr(p1)), item)
	}
	if v6&4 == 0 {
		return 0
	}
	v8 := AsObjectP(p1).UpdateData
	if nox_xxx_probablyWarcryCheck_4FC3E0((*nox_object_t)(p1), 2) != 0 || nox_xxx_probablyWarcryCheck_4FC3E0((*nox_object_t)(p1), 1) != 0 {
		return 0
	}
	pl := unsafe.Pointer(asPlayerUpdate(v8).Player)
	if nox_xxx_playerClassCanUseItem_57B3D0((*nox_object_t)(pi), int8(uint8(AsPlayerP(pl).PlayerClass()))) == 0 {
		cs, freeCs := alloc.CString("weapon.c:WeaponEquipClassFail")
		defer freeCs()
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
		if a4 != 0 {
			nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
		}
		return 0
	}
	if !bool(nox_xxx_playerCheckStrength_4F3180((*nox_object_t)(p1), (*nox_object_t)(pi))) {
		cs, freeCs := alloc.CString("weapon.c:WeaponEquipStrengthFail")
		defer freeCs()
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
		if a4 != 0 {
			nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
		}
		return 0
	}
	found := false
	for it := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); it != 0; it = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(it)).InvNextItem)) {
		if it == uintptr(pi) {
			found = true
			break
		}
	}
	if !found {
		return 0
	}
	if asPlayerUpdate(v8).State == 1 {
		C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p1), 13)
	}
	if v4 == 2 {
		if uint8(AsPlayerP(pl).WeaponEquip)&0xC == 0 && sub_53A680(C.int(uintptr(p1))) == 0 {
			cs, freeCs := alloc.CString("weapon.c:BowNotFound")
			defer freeCs()
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
			if a4 != 0 {
				nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
			}
			return 0
		}
		sub_53A0F0(C.int(uintptr(p1)), 1, 1)
	}
	if v10 := uintptr(asPlayerUpdate(v8).Field26); v10 != 0 && v4 != 2 {
		if nox_xxx_playerDequipWeapon_53A140(a1, (*C.nox_object_t)(unsafe.Pointer(v10)), 1, 1) == 0 {
			return 0
		}
	}
	AsObjectP(pi).ObjFlags = object.Flags(uint32(AsObjectP(pi).ObjFlags) | 0x100)
	AsPlayerP(pl).WeaponEquip = AsPlayerP(pl).WeaponEquip | uint32(v4)
	nox_xxx_netReportEquip_4D8540(C.int(AsPlayerP(pl).PlayerInd), (*C.uint32_t)(pi), a3)
	if v4 != 2 {
		asPlayerUpdate(v8).Field26 = uint32(uintptr(pi))
	}
	v12 := uint32(AsObjectP(pi).ObjClass)
	udItem := AsObjectP(pi).UseData.Ptr
	if v12&0x1000 != 0 && uint32(AsObjectP(pi).ObjSubClass)&0x47F0000 != 0 {
		C.nox_xxx_netReportCharges_4D82B0(C.int(AsPlayerP(pl).PlayerInd), item, C.char((*mapWeaponUse)(udItem).Current), C.char((*mapWeaponUse)(udItem).Limit))
	} else if v12&0x1000000 != 0 {
		if v4&0x82 != 0 {
			C.nox_xxx_netReportCharges_4D82B0(C.int(AsPlayerP(pl).PlayerInd), item, C.char((*mapAmmoUse)(udItem).Field1), C.char((*mapAmmoUse)(udItem).Field0))
		} else if v4&0xC != 0 {
			*(*uint8)(udItem) = 0
		}
	}
	nox_xxx_itemApplyEngageEffect_4F2FF0((*nox_object_t)(pi), C.int(uintptr(p1)))
	if v4&0x7FFE40C != 0 {
		sub_53A3D0(a1)
	}
	return 1
}

//export sub_53A680
func sub_53A680(a1 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	for item := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); item != 0; item = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(item)).InvNextItem)) {
		if nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(unsafe.Pointer(item)))&0xC != 0 {
			return nox_xxx_playerEquipWeapon_53A420((*C.uint32_t)(p1), (*C.nox_object_t)(unsafe.Pointer(item)), 1, 1)
		}
	}
	return 0
}

//export sub_53A720
func sub_53A720(a1 C.int, item *C.nox_object_t, a3, a4 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	pi := unsafe.Pointer(item)
	v5 := 0
	if uint8(AsObjectP(p1).ObjClass)&4 != 0 && noxflags.HasGame(noxflags.GameFlag(4096)) && uint32(AsObjectP(pi).ObjSubClass)&0x200000 != 0 {
		v6 := int32(float32(GetServer().S().Balance.Float("ForceOfNatureStaffLimit")))
		if int32(nox_xxx_inventoryCountObjects_4E7D30(a1, C.int(uint32(AsObjectP(pi).ObjFlags)))) >= v6 {
			cs, freeCs := alloc.CString("pickup.c:MaxSameItem")
			defer freeCs()
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
			nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 0, 0)
			return 0
		}
	}
	if !noxflags.HasGame(noxflags.GameFlag(2048)) && !noxflags.HasGame(noxflags.GameFlag(4096)) && sub_409F40(2) != 0 {
		if uint32(AsObjectP(pi).ObjSubClass)&0x82 == 0 && sub_4E7EC0(a1, item) != 0 {
			v5 = 1
		}
		if uint32(AsObjectP(pi).ObjSubClass)&0x40 != 0 {
			for v8 := uintptr(unsafe.Pointer(AsObjectP(p1).Field129)); v8 != 0; v8 = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(v8)).Field128)) {
				if uint32(AsObjectP(unsafe.Pointer(v8)).ObjClass)&0x1000000 != 0 && uint8(AsObjectP(unsafe.Pointer(v8)).ObjSubClass)&0x40 != 0 {
					if uint8(AsObjectP(p1).ObjClass)&4 != 0 {
						cs, freeCs := alloc.CString("weapon.c:CannotPickupDuplicateWeapon")
						defer freeCs()
						nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
						nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
					}
					return 0
				}
			}
		}
		if v5 == 1 {
			if uint8(AsObjectP(p1).ObjClass)&4 != 0 {
				cs, freeCs := alloc.CString("weapon.c:CannotPickupDuplicateWeapon")
				defer freeCs()
				nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
				nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
			}
			return 0
		}
	}
	if !noxflags.HasGame(noxflags.GameFlag(2048)) && !noxflags.HasGame(noxflags.GameFlag(4096)) && uint8(AsObjectP(p1).ObjClass)&4 != 0 {
		pl := unsafe.Pointer(uintptr(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(AsObjectP(p1).UpdateData).Player)))))
		if nox_xxx_playerClassCanUseItem_57B3D0((*nox_object_t)(pi), int8(uint8(AsPlayerP(pl).PlayerClass()))) == 0 {
			cs, freeCs := alloc.CString("weapon.c:WeaponEquipClassFail")
			defer freeCs()
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
			nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
			return 0
		}
	}
	if nox_xxx_pickupDefault_4F31E0((*nox_object_t)(p1), (*nox_object_t)(pi), int(a3)) != 1 {
		return 0
	}
	if uint8(AsObjectP(p1).ObjClass)&4 != 0 {
		v9 := C.int(0)
		v13 := AsObjectP(p1).UpdateData
		if asPlayerUpdate(v13).Field26 == 0 && sub_419E60((*nox_object_t)(p1)) == 0 && nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(pi)) != 2 {
			v9 = nox_xxx_playerEquipWeapon_53A420((*C.uint32_t)(p1), item, a4, 0)
		}
		if sub_419E60((*nox_object_t)(p1)) == 0 && nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(pi)) == 2 {
			v10 := asPlayerUpdate(v13).Player.WeaponEquip
			if v10&0xC != 0 && v10&2 == 0 {
				v9 = nox_xxx_playerEquipWeapon_53A420((*C.uint32_t)(p1), item, a4, 0)
			}
		}
		if v9 == 0 {
			v11 := uint32(AsObjectP(pi).ObjClass)
			pl := unsafe.Pointer(asPlayerUpdate(v13).Player)
			udItem := AsObjectP(pi).UseData.Ptr
			if v11&0x1000 != 0 && uint32(AsObjectP(pi).ObjSubClass)&0x47F0000 != 0 {
				C.nox_xxx_netReportCharges_4D82B0(C.int(AsPlayerP(pl).PlayerInd), item, C.char((*mapWeaponUse)(udItem).Current), C.char((*mapWeaponUse)(udItem).Limit))
			} else if v11&0x1000000 != 0 && uint32(AsObjectP(pi).ObjSubClass)&0x82 != 0 {
				C.nox_xxx_netReportCharges_4D82B0(C.int(AsPlayerP(pl).PlayerInd), item, C.char((*mapAmmoUse)(udItem).Field1), C.char((*mapAmmoUse)(udItem).Field0))
			}
		}
	}
	sub_53A6C0(a1, (*nox_object_t)(pi))
	nox_xxx_decay_5116F0(item)
	return 1
}

//export nox_xxx_sendMsgOblivionPickup_53A9C0
func nox_xxx_sendMsgOblivionPickup_53A9C0(a1 C.int, item *C.nox_object_t, a3, a4 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	pi := unsafe.Pointer(item)
	v4 := sub_53A720(a1, item, a3, a4)
	if v4 == 1 && uint8(AsObjectP(p1).ObjClass)&4 != 0 && sub_419E60((*nox_object_t)(p1)) == 0 {
		v5 := uint32(AsObjectP(pi).ObjSubClass)
		var msg string
		var snd int32
		switch {
		case v5&0x800000 != 0:
			msg, snd = "weapon.c:PickupHalberdOblivion", 914
		case v5&0x1000000 != 0:
			msg, snd = "weapon.c:PickupHeartOblivion", 915
		case v5&0x2000000 != 0:
			msg, snd = "weapon.c:PickupWierdlingOblivion", 916
		case v5&0x4000000 != 0:
			msg, snd = "weapon.c:PickupOrbOblivion", 917
		}
		if msg != "" {
			cs, freeCs := alloc.CString(msg)
			defer freeCs()
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
			nox_xxx_aud_501960(snd, (*C.nox_object_t)(p1), 0, 0)
		}
		sub_57AF30(a1, 1)
		C.nox_xxx_playerTryEquip_4F2F70((*C.nox_object_t)(p1), item)
	}
	return v4
}

//export nox_xxx_dropWeapon_53AB10
func nox_xxx_dropWeapon_53AB10(a1 C.int, a2 *C.uint32_t, a3 *C.int) C.int {
	if C.nox_xxx_dropDefault_4ED290((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a1)))), (*C.nox_object_t)(unsafe.Pointer(a2)), (*C.float2)(unsafe.Pointer(a3))) != 1 {
		return 0
	}
	sub_53AAB0(C.int(uintptr(unsafe.Pointer(a2))))
	if !noxflags.HasGame(noxflags.GameFlag(2048)) && !noxflags.HasGame(noxflags.GameFlag(4096)) && sub_409F40(2) != 0 {
		nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(unsafe.Pointer(a2)), C.int(25*GetServer().S().TickRate()))
	}
	return 1
}
