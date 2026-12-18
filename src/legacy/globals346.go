package legacy

/*
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_3.h"
#include "GAME5_2.h"

int nox_common_randomInt_415FA0(int a1, int a2);
*/
import "C"
import (
	"math"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_playerMakeDefItems_4EF7D0
func nox_xxx_playerMakeDefItems_4EF7D0(a1, a2, a3 C.int) C.char {
	p3 := intPtr(a1)
	obj := AsObjectP(p3)
	obj3 := (*C.nox_object_t)(p3)
	ud := (*server.PlayerUpdateData)(obj.UpdateData)
	v19 := ud.Player.Info()
	if a2 != 0 {
		C.nox_xxx_removePoison_4EE9D0(obj3)
		C.nox_xxx_unitHPsetOnMax_4EE6F0(a1)
		nox_xxx_playerManaRefresh_4EECF0(a1)
	}
	nox_xxx_playerCancelAbils_4FC180(obj3)
	C.sub_4D7E50(obj3)
	ud.Field78 = 0
	ud.Field79 = 0
	obj.Field541 = 0
	ud.Field21 = 0
	ud.Field19_1 = 0
	ud.Field19_0 = 0
	hpVal := obj.HealthData.Cur
	hp32 := uint32(hpVal) | uint32(hpVal)<<16
	ud.Field3 = hp32
	ud.Field4 = hp32
	ud.Field5 = hp32
	ud.Field6 = hp32
	ud.Field7 = hp32
	ud.Field8 = hp32
	ud.Field9 = hp32
	ud.Field10 = hp32
	ud.Field11 = hp32
	ud.Field12 = hp32
	ud.Field13 = hp32
	ud.Field14 = hp32
	ud.Field15 = hp32
	ud.Field16 = hp32
	ud.Field17 = hp32
	ud.Field18 = hp32
	obj.ObjFlags &= 0xFFEB3FE7
	nox_xxx_playerSetState_4FA020(obj3, 13)
	C.nox_xxx_unitClearBuffs_4FF580(obj3)
	ud.Field47_0 = 0
	ud.SpellCastStart = 0
	ud.TrapSpells = [5]uint32{}
	ud.TrapSpellsCnt &^= 0xFF
	ud.HarpoonBolt = nil
	ud.HarpoonTarg = nil
	ud.Field67 = 0
	C.sub_4F7950(obj3)
	obj.Obj130 = nil
	if noxflags.HasGame(0x2000) {
		C.sub_4DE4D0(C.char(ud.Player.PlayerInd))
	}
	pl := ud.Player
	ret := uint8(uintptr(unsafe.Pointer(pl)))
	if pl != nil && pl.Field4700 == 0 {
		C.nox_xxx_netReportTotalHealth_4D85C0(C.int(pl.PlayerInd), (*C.uint32_t)(p3))
		C.nox_xxx_netReportTotalMana_4D88C0(C.int(ud.Player.PlayerInd), a1)
		if a3 != 0 {
			ret = uint8(C.nox_xxx_netSendPlayerRespawn_4EFC30(a1, 0))
		} else {
			for item := obj.InvFirstItem; item != nil; {
				next := item.InvNextItem
				itemP := item.CObj()
				if C.sub_53E2D0(C.int(uintptr(itemP))) != 0 || (item.ObjFlags&0x100) == 0 ||
					((item.ObjClass&0x2000000) != 0 && (C.nox_xxx_unitArmorInventoryEquipFlags_415C70((*C.nox_object_t)(itemP))&0x808) != 0) {
					C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(itemP))
				}
				item = next
			}
			C.nox_xxx_netSendPlayerRespawn_4EFC30(a1, 1)
			csUC1, freeUC1 := alloc.CString("UserColor1")
			v10 := C.nox_xxx_modifGetIdByName_413290((*C.char)(unsafe.Pointer(csUC1)))
			freeUC1()
			v11 := (*server.ModifierEff)(C.nox_xxx_modifGetDescById_413330(v10))
			v18, freeV18 := alloc.New(server.ModifierInitData{})
			defer freeV18()

			pl = ud.Player
			if noxflags.HasGame(2560) || pl.PlayerClass() != 0 {
				if (pl.ArmorEquip & 0x400) == 0 {
					v18.Modifiers[0] = nil
					v18.Modifiers[1] = (*server.ModifierEff)(C.nox_xxx_modifGetDescById_413330(C.int(uint32(v11.Index()) + uint32(v19.Colors.Shirt1))))
					v18.Modifiers[2] = (*server.ModifierEff)(C.nox_xxx_modifGetDescById_413330(C.int(uint32(v11.Index()) + uint32(v19.Colors.Shirt2))))
					v18.Modifiers[3] = nil
					cs, freeCs := alloc.CString("StreetShirt")
					C.nox_xxx_playerRespawnItem_4EF750(obj3, (*C.char)(unsafe.Pointer(cs)), (*C.int)(unsafe.Pointer(v18)), 1, 0)
					freeCs()
				}
			}
			if (ud.Player.ArmorEquip & 4) == 0 {
				v18.Modifiers[0] = nil
				v18.Modifiers[1] = (*server.ModifierEff)(C.nox_xxx_modifGetDescById_413330(C.int(uint32(v11.Index()) + uint32(v19.Colors.Pants))))
				v18.Modifiers[2] = nil
				v18.Modifiers[3] = nil
				cs, freeCs := alloc.CString("StreetPants")
				C.nox_xxx_playerRespawnItem_4EF750(obj3, (*C.char)(unsafe.Pointer(cs)), (*C.int)(unsafe.Pointer(v18)), 1, 0)
				freeCs()
			}
			if (ud.Player.ArmorEquip & 1) == 0 {
				v18.Modifiers[0] = (*server.ModifierEff)(C.nox_xxx_modifGetDescById_413330(C.int(uint32(v11.Index()) + uint32(v19.Colors.Shoes2))))
				v18.Modifiers[1] = (*server.ModifierEff)(C.nox_xxx_modifGetDescById_413330(C.int(uint32(v11.Index()) + uint32(v19.Colors.Shoes1))))
				v18.Modifiers[2] = nil
				v18.Modifiers[3] = nil
				cs, freeCs := alloc.CString("StreetSneakers")
				C.nox_xxx_playerRespawnItem_4EF750(obj3, (*C.char)(unsafe.Pointer(cs)), (*C.int)(unsafe.Pointer(v18)), 1, 0)
				freeCs()
			}
			if noxflags.HasGame(2048) {
				csAQ, freeAQ := alloc.CString("ArmorQuality1")
				v13 := C.nox_xxx_modifGetIdByName_413290((*C.char)(unsafe.Pointer(csAQ)))
				freeAQ()
				v18.Modifiers[0] = (*server.ModifierEff)(C.nox_xxx_modifGetDescById_413330(v13))
				v18.Modifiers[2] = nil
				v18.Modifiers[3] = nil
				if ud.Player.PlayerClass() != 0 {
					v18.Modifiers[1] = nil
				} else {
					csM1, freeM1 := alloc.CString("Material1")
					v14 := C.nox_xxx_modifGetIdByName_413290((*C.char)(unsafe.Pointer(csM1)))
					freeM1()
					v18.Modifiers[1] = (*server.ModifierEff)(C.nox_xxx_modifGetDescById_413330(v14))
				}
				namePtr := (*C.char)(*memmap.PtrPtr(0x587000, uintptr(206376+4*uint32(ud.Player.PlayerClass()))))
				r := C.nox_xxx_playerRespawnItem_4EF750(obj3, namePtr, (*C.int)(unsafe.Pointer(v18)), 1, 0)
				ret = uint8(uintptr(unsafe.Pointer(r)))
			} else if noxflags.HasGame(4096) && C.sub_4CFE00() >= 0 {
				v18.Modifiers[0] = nil
				v18.Modifiers[1] = nil
				v18.Modifiers[2] = nil
				v18.Modifiers[3] = nil
				if ud.Player.PlayerClass() == 1 {
					csR1, freeR1 := alloc.CString("Replenishment1")
					v15 := C.nox_xxx_modifGetIdByName_413290((*C.char)(unsafe.Pointer(csR1)))
					freeR1()
					v18.Modifiers[2] = (*server.ModifierEff)(C.nox_xxx_modifGetDescById_413330(v15))
				}
				namePtr := (*C.char)(*memmap.PtrPtr(0x587000, uintptr(206388+4*uint32(ud.Player.PlayerClass()))))
				r := C.nox_xxx_playerRespawnItem_4EF750(obj3, namePtr, (*C.int)(unsafe.Pointer(v18)), 1, 0)
				ret = uint8(uintptr(unsafe.Pointer(r)))
			} else {
				cls := uint8(ud.Player.PlayerClass())
				ret = cls
				if cls != 0 {
					if cls == 1 {
						cs, freeCs := alloc.CString("WizardRobe")
						r := C.nox_xxx_playerRespawnItem_4EF750(obj3, (*C.char)(unsafe.Pointer(cs)), nil, 1, 0)
						freeCs()
						ret = uint8(uintptr(unsafe.Pointer(r)))
					}
				} else {
					cs1, freeCs1 := alloc.CString("Longsword")
					C.nox_xxx_playerRespawnItem_4EF750(obj3, (*C.char)(unsafe.Pointer(cs1)), nil, 1, 0)
					freeCs1()
					cs2, freeCs2 := alloc.CString("WoodenShield")
					r := C.nox_xxx_playerRespawnItem_4EF750(obj3, (*C.char)(unsafe.Pointer(cs2)), nil, 1, 0)
					freeCs2()
					ret = uint8(uintptr(unsafe.Pointer(r)))
				}
			}
		}
		if ud.Player != nil {
			ud.Player.Field4700 = 1
		}
	}
	return C.char(ret)
}

//export nox_xxx_unitInitPlayer_4EFE80
func nox_xxx_unitInitPlayer_4EFE80(a1p *C.nox_object_t) C.char {
	p1 := unsafe.Pointer(a1p)
	obj := AsObjectP(p1)
	a1 := C.int(uintptr(p1))
	ud := (*server.PlayerUpdateData)(obj.UpdateData)
	v2 := C.nox_object_getGold_4FA6D0(a1p)
	C.nox_xxx_playerSubGold_4FA5D0(a1, C.uint(v2))
	sub_4EF140(a1)
	pl := (*C.nox_playerInfo)(ud.Player.C())
	nox_xxx_spellAwardAll1_4EFD80(pl)
	nox_xxx_spellAwardAll2_4EFC80(pl)
	nox_xxx_plrReadVals_4EEDC0(a1p, 0)
	nox_xxx_spellAwardAll3_4EFE10((*C.nox_playerInfo)(ud.Player.C()))
	if noxflags.HasGame(4096) {
		cs, freeCs := alloc.CString("QuestGameStartingExtraLives")
		v4 := float32(C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(cs))))
		freeCs()
		ud.Field80 = uint32(nox_float2int(C.float(v4)))
	}
	return nox_xxx_playerMakeDefItems_4EF7D0(a1, 1, 0)
}

//export sub_4EFF10
func sub_4EFF10(a1 C.int) C.int {
	p1 := intPtr(a1)
	obj := AsObjectP(p1)
	obj1 := (*C.nox_object_t)(p1)
	ud := (*server.PlayerUpdateData)(obj.UpdateData)
	nox_xxx_spellAwardAll1_4EFD80((*C.nox_playerInfo)(ud.Player.C()))
	nox_xxx_spellAwardAll2_4EFC80((*C.nox_playerInfo)(ud.Player.C()))
	ud.Player.Level = 1
	nox_xxx_playerCancelAbils_4FC180(obj1)
	nox_xxx_plrReadVals_4EEDC0(obj1, 0)
	nox_xxx_spellAwardAll3_4EFE10((*C.nox_playerInfo)(ud.Player.C()))
	v2 := ud.ManaMax
	ud.ManaCur = v2
	ud.ManaPrev = v2
	C.nox_xxx_protectPlayerHPMana_56F870(C.int(ud.Player.ProtUnitManaCur), C.ushort(v2))
	ud.TrapSpells = [5]uint32{}
	ud.TrapSpellsCnt &^= 0xFF
	C.nox_xxx_unitHPsetOnMax_4EE6F0(a1)
	obj.Field541 = 0
	obj.ObjFlags &= 0xFFEB3FE7
	nox_xxx_playerSetState_4FA020(obj1, 13)
	C.nox_xxx_unitClearBuffs_4FF580(obj1)
	nox_xxx_playerCancelSpells_4FEAE0(obj1)
	C.nox_xxx_removePoison_4EE9D0(obj1)
	C.sub_4F7950(obj1)
	C.nox_xxx_netReportTotalHealth_4D85C0(C.int(ud.Player.PlayerInd), (*C.uint32_t)(p1))
	C.nox_xxx_netReportTotalMana_4D88C0(C.int(ud.Player.PlayerInd), a1)
	obj.Obj130 = nil
	const magic = uint32(0xDEADFACE) // -559023410
	ud.Player.Field3664 = magic
	ud.Player.Field3660 = magic
	return C.int(-559023410)
}

//export nox_server_rewardgen_activateMarker_4F0720
func nox_server_rewardgen_activateMarker_4F0720(a1 C.int, a2 C.uint) *C.uint32_t {
	obj := AsObjectP(intPtr(a1))
	r := (*rewardMarkerInit)(obj.InitData)
	v2 := memmap.Uint32(0x5D4594, 1568276)
	if v2 == 0 {
		cs, freeCs := alloc.CString("RewardMarkerPlus")
		v2 = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
		freeCs()
		*memmap.PtrUint32(0x5D4594, 1568276) = v2
	}
	if uint32(obj.TypeInd) == v2 {
		a2 += 2
	}
	switch int32(r.Field212) {
	case 1:
		if C.nox_common_randomInt_415FA0(0, 100) > 75 {
			return nil
		}
	case 2:
		if C.nox_common_randomInt_415FA0(0, 100) > 50 {
			return nil
		}
	case 3:
		if C.nox_common_randomInt_415FA0(0, 100) > 25 {
			return nil
		}
	case 4:
		if C.nox_common_randomInt_415FA0(0, 100) > 5 {
			return nil
		}
	}
	mask := r.Field0
	v6 := int32(0)
	for i := uint(0); i < 8; i++ {
		if (mask & (1 << i)) != 0 {
			v6 += int32(memmap.Uint8(0x587000, uintptr(207044+8*i)))
		}
	}
	if v6 == 0 {
		return nil
	}
	v9 := uint32(C.nox_common_randomInt_415FA0(1, C.int(v6)))
	v11 := uint32(0)
	v14 := uint32(a2)
	for i := uint(0); i < 8; i++ {
		bit := uint32(1) << i
		if (mask & bit) != 0 {
			v11 += uint32(memmap.Uint8(0x587000, uintptr(207044+8*i)))
			if v11 >= v9 {
				v14 = bit
				break
			}
		}
	}
	switch v14 {
	case 1:
		return nox_xxx_rewardSpellBook_4F09F0(a1, a2)
	case 2:
		return C.nox_xxx_rewardAbilityBook_4F0C70(a1)
	case 4:
		return nox_xxx_rewardFieldGuide_4F0D20(a1, a2)
	case 8:
		return (*C.uint32_t)(intPtr(C.nox_xxx_rewardMakeWeapon_4F14E0(a1, a2)))
	case 0x10:
		return C.nox_xxx_rewardMakeArmor_4F0E80(a1, a2)
	case 0x20:
		return C.nox_xxx_createGem_4F1D30(a1, a2)
	case 0x40:
		return C.nox_xxx_rewardMakePotion_4F1C40(a1, a2)
	case 0x80:
		return C.nox_xxx_createGem2_4F1F00(a1, a2)
	default:
		return C.nox_xxx_createGem_4F1D30(a1, a2)
	}
}

//export nox_xxx_rewardSpellBook_4F09F0
func nox_xxx_rewardSpellBook_4F09F0(a1 C.int, a2 C.uint) *C.uint32_t {
	r := (*rewardMarkerInit)(AsObjectP(intPtr(a1)).InitData)
	var v9 int32
	if (r.Field4 & 1) != 0 {
		v3 := int32(0)
		for i := range r.Spells {
			if r.Spells[i] == 1 {
				v3++
			}
		}
		if v3 == 0 {
			return nil
		}
		v5 := int32(C.nox_common_randomInt_415FA0(0, C.int(v3-1)))
		v6 := int32(0)
		found := false
		for v7 := int32(0); v7 < int32(len(r.Spells)); v7++ {
			if r.Spells[v7] == 1 {
				if v6 == v5 {
					v9 = v7
					found = true
					break
				}
				v6++
			}
		}
		if !found {
			return nil
		}
	} else {
		v10 := uint32(nox_server_rewardGen_pickRandomSlots_4F0B60(a2))
		v11 := int32(0)
		if memmap.Uint32(0x587000, 207108) == 0 {
			return nil
		}
		for off := uintptr(207104); ; off += 12 {
			if (v10 & memmap.Uint32(0x587000, off+8)) != 0 {
				v11 += int32(memmap.Uint8(0x587000, off))
			}
			if memmap.Uint32(0x587000, off+16) == 0 {
				break
			}
		}
		if v11 == 0 {
			return nil
		}
		v14 := int32(C.nox_common_randomInt_415FA0(0, C.int(v11-1)))
		v15 := int32(0)
		v16 := uintptr(0)
		if memmap.Uint32(0x587000, 207108) == 0 {
			return nil
		}
		for off := uintptr(207104); ; off += 12 {
			if (v10 & memmap.Uint32(0x587000, off+8)) != 0 {
				v15 += int32(memmap.Uint8(0x587000, off))
				if v14 < v15 {
					break
				}
			}
			v18 := memmap.Uint32(0x587000, off+16)
			v16++
			if v18 == 0 {
				return nil
			}
		}
		v9 = int32(memmap.Uint32(0x587000, 207108+12*v16))
	}
	if v9 == 0 {
		return nil
	}
	var bookName string
	if C.nox_xxx_playerCheckSpellClass_57AEA0(1, C.int(v9)) != 0 || C.nox_xxx_playerCheckSpellClass_57AEA0(2, C.int(v9)) != 0 {
		if C.nox_xxx_playerCheckSpellClass_57AEA0(1, C.int(v9)) != 0 {
			if C.nox_xxx_playerCheckSpellClass_57AEA0(2, C.int(v9)) != 0 {
				return nil
			}
			bookName = "ConjurerSpellBook"
		} else {
			bookName = "WizardSpellBook"
		}
	} else {
		bookName = "CommonSpellBook"
	}
	cs, freeCs := alloc.CString(bookName)
	result := C.nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cs)))
	freeCs()
	if result == nil {
		return nil
	}
	*(*uint8)(AsObjectP(unsafe.Pointer(result)).UseData.Ptr) = uint8(v9)
	return (*C.uint32_t)(unsafe.Pointer(result))
}

//export nox_server_rewardGen_pickRandomSlots_4F0B60
func nox_server_rewardGen_pickRandomSlots_4F0B60(a1 C.uint) C.int {
	var v9 [5]float32
	if uint32(a1) > 0xA {
		return 16
	}
	switch uint32(a1) {
	case 0:
		return 1
	case 1:
		v9[0] = 87.5
		v9[1] = 12.5
	case 9:
		v9[3] = 12.5
		v9[4] = 87.5
	case 0xA:
		return 16
	default:
		if (uint32(a1) & 1) != 0 {
			v2 := uint32(a1) >> 1
			v9[v2] = 75.0
			v9[v2] = math.Float32frombits(1095237632) // 12.5
			v9[v2+1] = 12.5
		} else {
			v3 := uint32(a1) >> 1
			v9[v3-1] = 50.0
			v9[v3] = 50.0
		}
	}
	v4 := int32(C.nox_common_randomInt_415FA0(0, 200))
	v7 := float64(0.0)
	for v5 := 0; v5 < 5; v5++ {
		v7 += float64(v9[v5])
		v10 := float32(float64(v4) * 0.5)
		if float64(v10) <= v7 {
			return C.int(1 << uint(v5))
		}
	}
	return 1
}

//export nox_xxx_rewardFieldGuide_4F0D20
func nox_xxx_rewardFieldGuide_4F0D20(a1 C.int, a2 C.uint) *C.uint32_t {
	r := (*rewardMarkerInit)(AsObjectP(intPtr(a1)).InitData)
	var v9 int32
	if (r.Field4 & 4) != 0 {
		v3 := int32(0)
		for i := range r.Guides {
			if r.Guides[i] == 1 {
				v3++
			}
		}
		if v3 == 0 {
			return nil
		}
		v6 := int32(C.nox_common_randomInt_415FA0(0, C.int(v3-1)))
		v7 := int32(0)
		found := false
		for v8 := int32(0); v8 < int32(len(r.Guides)); v8++ {
			if r.Guides[v8] == 1 {
				if v7 == v6 {
					v9 = v8
					found = true
					break
				}
				v7++
			}
		}
		if !found {
			return nil
		}
	} else {
		v10 := uint32(nox_server_rewardGen_pickRandomSlots_4F0B60(a2))
		v11 := int32(0)
		if memmap.Uint32(0x587000, 207796) == 0 {
			return nil
		}
		for off := uintptr(207792); ; off += 12 {
			if (v10 & memmap.Uint32(0x587000, off+8)) != 0 {
				v11 += int32(memmap.Uint8(0x587000, off))
			}
			if memmap.Uint32(0x587000, off+16) == 0 {
				break
			}
		}
		if v11 == 0 {
			return nil
		}
		v14 := int32(C.nox_common_randomInt_415FA0(0, C.int(v11-1)))
		v15 := int32(0)
		v16 := uintptr(0)
		if memmap.Uint32(0x587000, 207796) == 0 {
			return nil
		}
		for off := uintptr(207792); ; off += 12 {
			if (v10 & memmap.Uint32(0x587000, off+8)) != 0 {
				v15 += int32(memmap.Uint8(0x587000, off))
				if v14 < v15 {
					break
				}
			}
			v18 := memmap.Uint32(0x587000, off+16)
			v16++
			if v18 == 0 {
				return nil
			}
		}
		v9 = int32(memmap.Uint32(0x587000, 207796+12*v16))
	}
	if v9 == 0 {
		return nil
	}
	cs, freeCs := alloc.CString("FieldGuide")
	result := C.nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cs)))
	freeCs()
	if result != nil {
		v20 := (*C.char)(AsObjectP(unsafe.Pointer(result)).UseData.Ptr)
		v21 := C.nox_xxx_guideNameByN_427230(C.int(v9))
		C.strcpy(v20, v21)
	}
	return (*C.uint32_t)(unsafe.Pointer(result))
}
