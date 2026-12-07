package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"

extern uint32_t dword_5d4594_1568280;
extern uint32_t dword_5d4594_1568288;

int nox_common_randomInt_415FA0(int a1, int a2);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_rewardMakePotion_4F1C40
func nox_xxx_rewardMakePotion_4F1C40(a1 C.int, a2 C.uint) *C.uint32_t {
	v2 := uint32(nox_server_rewardGen_pickRandomSlots_4F0B60(a2))
	if memmap.Uint32(0x587000, 208180) == 0 {
		return nil
	}
	v3 := int32(0)
	for off := uintptr(208192); ; off += 20 {
		if (memmap.Uint8(0x587000, off-4)&4) != 0 &&
			(v2&memmap.Uint32(0x587000, off)) != 0 &&
			C.nox_xxx_getUnitDefDd10_4E3BA0(C.int(memmap.Uint32(0x587000, off-8))) != 0 {
			v3 += int32(memmap.Uint8(0x587000, off-16))
		}
		if memmap.Uint32(0x587000, off+8) == 0 {
			break
		}
	}
	if v3 == 0 {
		return nil
	}
	v7 := int32(C.nox_common_randomInt_415FA0(0, C.int(v3-1)))
	v8 := int32(0)
	v9 := uintptr(0)
	if memmap.Uint32(0x587000, 208180) == 0 {
		return nil
	}
	for off := uintptr(208192); ; off += 20 {
		if (memmap.Uint8(0x587000, off-4)&4) != 0 &&
			(memmap.Uint32(0x587000, off)&v2) != 0 &&
			C.nox_xxx_getUnitDefDd10_4E3BA0(C.int(memmap.Uint32(0x587000, off-8))) != 0 {
			v8 += int32(memmap.Uint8(0x587000, off-16))
			if v7 < v8 {
				break
			}
		}
		v9++
		if memmap.Uint32(0x587000, off+8) == 0 {
			return nil
		}
	}
	typ := memmap.Uint32(0x587000, 208184+20*v9)
	if typ != 0 {
		return (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(typ))))
	}
	return nil
}

//export nox_xxx_createGem_4F1D30
func nox_xxx_createGem_4F1D30(a1 C.int, a2 C.uint) *C.uint32_t {
	v2 := uint32(nox_server_rewardGen_pickRandomSlots_4F0B60(a2))
	if v2 < 4 || C.nox_common_randomInt_415FA0(1, 100) <= 90 {
		var res *C.nox_object_t
		if C.nox_common_randomInt_415FA0(1, 2) == 1 {
			res = C.nox_xxx_newObjectByTypeID_4E3810(internCStr("QuestGoldChest"))
		} else {
			res = C.nox_xxx_newObjectByTypeID_4E3810(internCStr("QuestGoldPile"))
		}
		if res != nil {
			v6 := ldPtr(unsafe.Pointer(res), 692)
			var lo, hi int32
			switch v2 {
			case 2:
				lo, hi = memmap.Int32(0x587000, 211144), memmap.Int32(0x587000, 211148)
			case 4:
				lo, hi = memmap.Int32(0x587000, 211152), memmap.Int32(0x587000, 211156)
			case 8:
				lo, hi = memmap.Int32(0x587000, 211160), memmap.Int32(0x587000, 211164)
			case 16:
				lo, hi = memmap.Int32(0x587000, 211168), memmap.Int32(0x587000, 211172)
			default:
				lo, hi = memmap.Int32(0x587000, 211136), memmap.Int32(0x587000, 211140)
			}
			*(*int32)(v6) = int32(C.nox_common_randomInt_415FA0(C.int(lo), C.int(hi)))
		}
		return (*C.uint32_t)(unsafe.Pointer(res))
	}
	v3 := C.nox_common_randomInt_415FA0(1, 100)
	if v3 >= 50 {
		if v3 >= 90 {
			return (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(internCStr("DiamondGem"))))
		}
		return (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(internCStr("EmeraldGem"))))
	}
	return (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(internCStr("RubyGem"))))
}

//export nox_xxx_createGem2_4F1F00
func nox_xxx_createGem2_4F1F00(a1 C.int, a2 C.uint) *C.uint32_t {
	return nox_xxx_createGem_4F1D30(a1, a2)
}

//export sub_4F2110
func sub_4F2110() {
	if C.dword_5d4594_1568280 == 0 {
		C.dword_5d4594_1568280 = C.uint32_t(C.nox_xxx_getNameId_4E3AA0(internCStr("RewardMarker")))
		*memmap.PtrUint32(0x5D4594, 1568284) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("RewardMarkerPlus")))
	}
	d0 := uint32(C.dword_5d4594_1568280)
	d1 := memmap.Uint32(0x5D4594, 1568284)
	v0 := int32(0)
	for i := C.nox_server_getFirstObject_4DA790(); i != nil; i = C.nox_server_getNextObject_4DA7A0(i) {
		p := unsafe.Pointer(i)
		v2 := uint32(ldU16(p, 4))
		if (v2 == d0 || v2 == d1) && (ldU8(ldPtr(p, 692), 0)&0x80) != 0 {
			v0++
		}
	}
	v3 := int32(C.nox_common_randomInt_415FA0(0, C.int(v0-1)))
	v4 := int32(0)
	for j := C.nox_server_getFirstObject_4DA790(); j != nil; j = C.nox_server_getNextObject_4DA7A0(j) {
		p := unsafe.Pointer(j)
		v6 := uint32(ldU16(p, 4))
		if (v6 == d0 || v6 == d1) && (ldU8(ldPtr(p, 692), 0)&0x80) != 0 {
			if v4 == v3 {
				v7 := C.nox_xxx_newObjectByTypeID_4E3810(internCStr("Ankh"))
				if v7 != nil {
					C.nox_xxx_createAt_4DAA50(v7, nil, C.float(ldF32(p, 56)), C.float(ldF32(p, 60)))
					C.nox_xxx_delayedDeleteObject_4E5CC0(j)
					return
				}
			} else {
				v4++
			}
		}
	}
}

//export sub_4F2210
func sub_4F2210() C.int {
	v1 := C.nox_game_getQuestStage_4E3CC0()
	v2 := C.nox_xxx_player_4E3CE0()
	if C.dword_5d4594_1568288 == 0 {
		C.dword_5d4594_1568288 = C.uint32_t(C.nox_xxx_getNameId_4E3AA0(internCStr("RewardMarker")))
		*memmap.PtrUint32(0x5D4594, 1568292) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("RewardMarkerPlus")))
		*memmap.PtrUint32(0x5D4594, 1568296) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("RedPotion")))
	}
	var v28 float32
	if v1 == 1 {
		v28 = 0.5
	} else {
		switch v2 {
		case 1, 2:
			v28 = 0.40000001
		case 3, 4:
			v28 = 0.69999999
		case 5, 6:
			v28 = 1.0
		}
	}
	d0 := uint32(C.dword_5d4594_1568288)
	d1 := memmap.Uint32(0x5D4594, 1568292)
	d2 := memmap.Uint32(0x5D4594, 1568296)

	v3 := 0
	v4 := 0
	first := C.nox_server_getFirstObject_4DA790()
	if first == nil {
		return 0
	}
	for cur := first; cur != nil; cur = C.nox_server_getNextObject_4DA7A0(cur) {
		p := unsafe.Pointer(cur)
		v6 := uint32(ldU16(p, 4))
		if v6 == d0 {
			if (ldU8(ldPtr(p, 692), 216) & 1) == 0 {
				v3++
			}
		} else if v6 == d2 {
			v4++
		}
	}
	if v3 == 0 && v4 == 0 {
		return 0
	}

	var markers []*C.nox_object_t
	var potions []*C.nox_object_t
	if v3 > 0 {
		markers = make([]*C.nox_object_t, 0, v3)
	}
	if v4 > 0 {
		potions = make([]*C.nox_object_t, 0, v4)
	}

	for cur := C.nox_server_getFirstObject_4DA790(); cur != nil; cur = C.nox_server_getNextObject_4DA7A0(cur) {
		p := unsafe.Pointer(cur)
		v10 := uint32(ldU16(p, 4))
		if v10 == d0 {
			v11 := ldPtr(p, 692)
			v12 := ldU8(v11, 216)
			if (v12 & 1) != 0 {
				stU8(v11, 216, v12|0x80)
			} else {
				markers = append(markers, cur)
			}
		} else if v10 == d1 {
			v11 := ldPtr(p, 692)
			stU8(v11, 216, ldU8(v11, 216)|0x80)
		} else if v10 == d2 {
			potions = append(potions, cur)
		}
	}

	if len(markers) > 0 {
		v7 := len(markers)
		v14 := int(int64(float64(v7)*float64(v28) + 0.5))
		for idx := v7 - 1; idx > 0; idx-- {
			r := int(C.nox_common_randomInt_415FA0(0, C.int(idx)))
			markers[r], markers[idx] = markers[idx], markers[r]
		}
		for i := 0; i < v14; i++ {
			v11 := ldPtr(unsafe.Pointer(markers[i]), 692)
			stU8(v11, 216, ldU8(v11, 216)|0x80)
		}
	}

	if len(potions) > 0 {
		v21 := len(potions)
		v31 := int(int64(float64(v21)*float64(v28) + 0.5))
		for idx := v21 - 1; idx > 0; idx-- {
			r := int(C.nox_common_randomInt_415FA0(0, C.int(idx)))
			potions[r], potions[idx] = potions[idx], potions[r]
		}
		for i := 0; i < v21; i++ {
			if i >= v31 {
				C.nox_xxx_delayedDeleteObject_4E5CC0(potions[i])
			}
		}
	}
	return 0
}

//export sub_4F2C30
func sub_4F2C30(a1 C.int) C.int {
	if memmap.Uint32(0x5D4594, 1568356) == 0 {
		names := [13]string{
			"RedPotion", "BluePotion", "CurePoisonPotion", "HastePotion",
			"InvisibilityPotion", "ShieldPotion", "VampirismPotion", "FireProtectPotion",
			"ShockProtectPotion", "PoisonProtectPotion", "InvulnerabilityPotion", "InfravisionPotion",
			"InfinitePainWand",
		}
		for i, name := range names {
			*memmap.PtrUint32(0x5D4594, 1568356+uintptr(i*4)) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr(name)))
		}
	}
	if a1 == 0 {
		return 1
	}
	p1 := intPtr(a1)
	if (ldU8(p1, 8) & 4) == 0 {
		return 1
	}
	for i := uintptr(0); i < 12; i++ {
		if C.nox_xxx_inventoryCountObjects_4E7D30(a1, C.int(memmap.Int32(0x5D4594, 1568356+i*4))) > 9 {
			return 0
		}
	}
	v3 := nox_xxx_gamedataGetFloat_419D40(internCStr("ForceOfNatureStaffLimit"))
	v1 := nox_float2int(C.float(v3))
	if C.nox_xxx_inventoryCountObjects_4E7D30(a1, C.int(memmap.Int32(0x5D4594, 1568404))) <= C.int(v1) {
		return 1
	}
	return 0
}

//export nox_xxx_playerTryEquip_4F2F70
func nox_xxx_playerTryEquip_4F2F70(a1 *C.nox_object_t, item *C.nox_object_t) C.int {
	if C.nox_xxx_playerEquipWeapon_53A420((*C.uint32_t)(unsafe.Pointer(a1)), item, 1, 1) != 0 ||
		C.nox_xxx_playerEquipArmor_53E650((*C.uint32_t)(unsafe.Pointer(a1)), item, 1, 1) != 0 {
		return 1
	}
	return 0
}

//export nox_xxx_playerTryDequip_4F2FB0
func nox_xxx_playerTryDequip_4F2FB0(a1 *C.nox_object_t, object *C.nox_object_t) C.int {
	if C.nox_xxx_playerDequipWeapon_53A140((*C.uint32_t)(unsafe.Pointer(a1)), object, 1, 1) != 0 ||
		C.sub_53E430((*C.uint32_t)(unsafe.Pointer(a1)), object, 1, 1) != 0 {
		return 1
	}
	return 0
}

//export sub_4F3400
func sub_4F3400(a1, a2, a3 C.int) C.int {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v3 := ldPtr(p2, 748)
	if (ldU8(p1, 8) & 4) == 0 {
		return 0
	}
	v5 := C.nox_xxx_pickupDefault_4F31E0((*C.nox_object_t)(p1), (*C.nox_object_t)(p2), a3)
	if v5 != 0 {
		stU32(ldPtr(p1, 748), 264, gameFrame())
		C.nox_xxx_unitSetOwner_4EC290((*C.nox_object_t)(p1), (*C.nox_object_t)(p2))
		C.nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(p1), 30, 0, 5)
		C.nox_xxx_aud_501960(313, (*C.nox_object_t)(p1), 0, 0)
		var v6 [10]byte
		*(*uint32)(unsafe.Pointer(&v6[2])) = ldU32(p1, 36)
		if nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Add(p1, 48)))) != 0 {
			*(*uint32)(unsafe.Pointer(&v6[6])) = uint32(ldU8(p1, 52))
		} else {
			*(*uint32)(unsafe.Pointer(&v6[6])) = 0
		}
		C.nox_xxx_netInformTextMsg2_4DA180(10, (*C.uchar)(unsafe.Pointer(&v6[0])))
		C.nox_xxx_netUnmarkMinimapSpec_417470(a2, 1)
	}
	stU32(v3, 4, 0)
	return v5
}

//export nox_xxx_pickupTreasure_4F3580
func nox_xxx_pickupTreasure_4F3580(a1, a2, a3 C.int) C.int {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	if C.nox_xxx_pickupDefault_4F31E0((*C.nox_object_t)(p1), (*C.nox_object_t)(p2), a3) == 0 {
		return 0
	}
	if (ldU8(p1, 8) & 4) == 0 {
		return 1
	}
	v3 := ldPtr(p1, 748)
	if !bool(C.nox_common_gameFlags_check_40A5C0(64)) {
		return 1
	}
	C.nox_xxx_aud_501960(307, (*C.nox_object_t)(p1), 0, 0)
	pl := ldPtr(v3, 276)
	stU32(pl, 2152, ldU32(pl, 2152)+1)
	stU32(pl, 2156, uint32(C.nox_xxx_scavengerTreasureMax_4D1600()))
	C.nox_xxx_scavengerHuntReport_4D8CD0(a1)
	if nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Add(p1, 48)))) == 0 {
		if ldU32(pl, 2152) == uint32(C.nox_xxx_scavengerTreasureMax_4D1600()) {
			C.nox_xxx_setGameFlags_40A4D0(8)
			C.nox_xxx_changeScore_4D8E90(a1, 1)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p1))
			for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
				if unsafe.Pointer(i) != p1 {
					C.nox_xxx_playerIncrementElimDeath_4D8D40(C.int(uintptr(unsafe.Pointer(i))))
					C.nox_xxx_netReportLesson_4D8EF0(i)
				}
			}
		}
		return 1
	}
	v4 := uint32(0)
	v5 := C.nox_xxx_getTeamByID_418AB0(C.int(ldU8(p1, 52)))
	if v5 != nil {
		teamID := ldU8(unsafe.Pointer(v5), 57)
		for j := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); j != nil; j = C.nox_xxx_getNextPlayerUnit_4DA7F0(j) {
			jp := unsafe.Pointer(j)
			if nox_xxx_teamCompare2_419180(unsafe.Add(jp, 48), C.uchar(teamID)) != 0 {
				v4 += ldU32(ldPtr(ldPtr(jp, 748), 276), 2152)
			}
		}
		if v4 == uint32(C.nox_xxx_scavengerTreasureMax_4D1600()) {
			C.nox_xxx_setGameFlags_40A4D0(8)
		}
	}
	return 1
}

//export nox_xxx_pickupAmmo_4F3B00
func nox_xxx_pickupAmmo_4F3B00(a1 C.int, item *C.nox_object_t, a3, a4 C.int) C.int {
	v5 := uint32(C.nox_xxx_weaponInventoryEquipFlags_415820(item))
	p1 := intPtr(a1)
	if (ldU8(p1, 8)&4) == 0 || (v5&0x82) == 0 {
		return C.sub_53A720(a1, item, a3, a4)
	}
	v21 := ldPtr(p1, 748)
	v7 := ldPtr(p1, 504)
	if v7 == nil {
		return C.sub_53A720(a1, item, a3, a4)
	}
	itemPtr := unsafe.Pointer(item)
	v8 := ldPtr(itemPtr, 692)
	v19 := ldPtr(itemPtr, 736)
	itemTyp := ldU16(itemPtr, 4)

	var v9 unsafe.Pointer
	for {
		if ldU16(v7, 4) == itemTyp &&
			(ldU32(v7, 8)&0x1000000) != 0 &&
			(uint32(C.nox_xxx_weaponInventoryEquipFlags_415820((*C.nox_object_t)(v7)))&v5) != 0 {
			v9 = ldPtr(v7, 736)
			v7Init := ldPtr(v7, 692)
			match := true
			for k := uintptr(0); k < 4; k++ {
				if ldU32(v7Init, int(k*4)) != ldU32(v8, int(k*4)) {
					match = false
				}
			}
			if match && ldU8(v9, 2) == 0 && int(ldU8(v19, 0))+int(ldU8(v9, 0)) <= 250 {
				break
			}
		}
		v7 = ldPtr(v7, 496)
		if v7 == nil {
			return C.sub_53A720(a1, item, a3, a4)
		}
	}
	v15 := ldU8(v19, 1) + ldU8(v9, 1)
	v16 := ldU8(v9, 0)
	stU8(v9, 1, v15)
	v17 := ldU8(v19, 0) + v16
	stU8(v9, 0, v17)
	C.nox_xxx_netReportCharges_4D82B0(C.int(ldU8(ldPtr(v21, 276), 2064)), (*C.nox_object_t)(v7), C.char(v15), C.char(v17))
	C.nox_xxx_delayedDeleteObject_4E5CC0(item)
	C.sub_53A6C0(a1, item)
	return 1
}
