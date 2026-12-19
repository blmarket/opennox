package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_dropAnkhTradable_4EE370
func nox_xxx_dropAnkhTradable_4EE370(a1, a2 C.int, a3 *C.int) C.int {
	return C.nox_xxx_dropDefault_4ED290((*C.nox_object_t)(intPtr(a1)), (*C.nox_object_t)(intPtr(a2)), (*C.float2)(unsafe.Pointer(a3)))
}

//export nox_xxx_unitAdjustHP_4EE460
func nox_xxx_unitAdjustHP_4EE460(unitp *nox_object_t, dv C.int) {
	if nox_common_gameFlags_check_40A5C0(0x4000000) {
		return
	}
	unit := unsafe.Pointer(unitp)
	v2 := unsafe.Pointer(AsObjectP(unit).HealthData)
	if v2 == nil {
		return
	}
	cur := *(*uint16)(v2)
	max := (*[3]uint16)(v2)[2]
	if cur < max {
		set := int32(cur) + int32(dv)
		val := uint16(set)
		if set > int32(max) {
			val = max
		}
		C.nox_xxx_unitSetHP_4E4560(unitp, C.ushort(val))
		if uint8(AsObjectP(unit).ObjClass)&2 != 0 {
			nox_xxx_mobInformOwnerHP_4EE4C0(unitp)
		}
	}
}

//export nox_xxx_unitHPsetOnMax_4EE6F0
func nox_xxx_unitHPsetOnMax_4EE6F0(unit C.int) {
	if unit != 0 {
		p := intPtr(unit)
		v1 := unsafe.Pointer(AsObjectP(p).HealthData)
		if v1 != nil {
			C.nox_xxx_unitSetHP_4E4560((*nox_object_t)(p), C.ushort((*[3]uint16)(v1)[2]))
			hp := unsafe.Pointer(AsObjectP(p).HealthData)
			(*[2]uint16)(hp)[1] = *(*uint16)(hp)
			if uint8(AsObjectP(p).ObjClass)&2 != 0 {
				nox_xxx_mobInformOwnerHP_4EE4C0((*nox_object_t)(p))
			}
		}
	}
}

//export nox_xxx_spellBuffOff_4FF5B0
func nox_xxx_spellBuffOff_4FF5B0(a1p *nox_object_t, a2 C.int) C.int {
	p1 := unsafe.Pointer(a1p)
	result := uint32(1) << uint(a2)
	v3 := (*[86]uint32)(p1)[85]
	if v3&result != 0 {
		C.nox_xxx_setUnitBuffFlags_4E48F0(C.int(uintptr(p1)), C.int(v3&^result))
		result = 0
		AsObjectP(p1).BuffsDur[a2] = 0
		AsObjectP(p1).BuffsPower[a2] = 0
		if a2 != 16 && a2 != 30 {
			v4 := nox_xxx_getEnchantSpell_424920(int(a2))
			v5 := nox_xxx_spellGetAud44_424800(v4, 2)
			nox_xxx_aud_501960(int32(v5), a1p, 0, 0)
		}
	}
	return C.int(int32(result))
}

//export nox_xxx_updateUnitBuffs_4FF620
func nox_xxx_updateUnitBuffs_4FF620(a1p *nox_object_t) {
	p1 := unsafe.Pointer(a1p)
	if AsObjectP(p1).Buffs != 0 {
		for v1 := 0; v1 < 32; v1++ {
			if (uint32(1)<<uint(v1))&AsObjectP(p1).Buffs != 0 {
				if v1 == 16 && uint32((*[189]uint16)(p1)[188])%gameFPS() == gameFPS()-1 {
					nox_xxx_aud_501960(26, a1p, 0, 0)
				}
				v2 := AsObjectP(p1).BuffsDur[v1]
				if v2 > 0 {
					v3 := v2 - 1
					AsObjectP(p1).BuffsDur[v1] = v3
					if v3 == 0 {
						if v1 == 7 {
							AsObjectP(p1).ObjFlags = object.Flags(uint32(AsObjectP(p1).ObjFlags) &^ 0x40)
						} else if v1 == 16 {
							(*[131]uint32)(p1)[130] = 0
							AsObjectP(p1).Field131 = 13
							C.nox_xxx_unitDamageClear_4EE5E0(a1p, 9999999)
							nox_xxx_aud_501960(779, a1p, 0, 0)
							if uint8(AsObjectP(p1).ObjClass)&4 != 0 {
								C.nox_xxx_playerIncrementElimDeath_4D8D40(C.int(uintptr(p1)))
								nox_xxx_netReportLesson_4D8EF0(a1p)
							}
						}
						nox_xxx_spellBuffOff_4FF5B0(a1p, C.int(v1))
						AsObjectP(p1).BuffsPower[v1] = 0
					}
				}
			}
		}
		if nox_xxx_testUnitBuffs_4FF350(a1p, 9) != 0 {
			AsObjectP(p1).SpeedCur = float32(float64(AsObjectP(p1).SpeedCur) * 1.25)
		}
	}
}

//export sub_5341D0
func sub_5341D0(a1 C.int) C.int {
	p1 := (*nox_object_t)(intPtr(a1))
	nox_xxx_spellBuffOff_4FF5B0(p1, 0)
	return nox_xxx_spellBuffOff_4FF5B0(p1, 23)
}

//export nox_xxx_monsterCanMelee_534220
func nox_xxx_monsterCanMelee_534220(a1 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	if nox_xxx_monsterCanCast_534300((*nox_object_t)(p1)) != 0 {
		return 0
	}
	if byte(obj1.ObjSubClass)&0x10 != 0 {
		return bool2Cint(nox_xxx_monsterCanShoot_534280(a1) == 0)
	}
	if asMonsterUpdate(v1).MonsterDef.MeleeAttackRange112 <= 0.0 {
		return 0
	}
	return 1
}

//export nox_xxx_monsterMimicCheckMorph_534950
func nox_xxx_monsterMimicCheckMorph_534950(a1p *nox_object_t) {
	p1 := unsafe.Pointer(a1p)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	mud := (*server.MonsterUpdateData)(v1)
	v3 := unsafe.Pointer(&mud.AIStack[mud.AIStackInd])
	v2 := *(*uint32)(v3)
	if v2 != 0 && (v2 != 4 || func() bool {
		v4 := float64((*[3]float32)(v3)[1]) - float64(obj1.PosVec.X)
		v5 := float64((*[3]float32)(v3)[2]) - float64(obj1.PosVec.Y)
		return v5*v5+v4*v4 > 64.0
	}()) {
		if v2 != 34 && uint32(asMonsterUpdate(v1).StatusFlags)&0x40000 != 0 {
			pushAction(p1, 61, "nox_xxx_monsterMimicCheckMorph_534950")
			pushAction(p1, 34, "nox_xxx_monsterMimicCheckMorph_534950")
			nox_xxx_aud_501960(460, a1p, 0, 0)
		}
	} else if uint32(asMonsterUpdate(v1).StatusFlags)&0x40000 == 0 && uint32(gameFrame()-asMonsterUpdate(v1).Field137) > uint32(gameFPS()) {
		pushAction(p1, 61, "nox_xxx_monsterMimicCheckMorph_534950")
		pushAction(p1, 33, "nox_xxx_monsterMimicCheckMorph_534950")
		nox_xxx_aud_501960(460, a1p, 0, 0)
	}
}

//export nox_xxx_mobRaiseZombie_534AB0
func nox_xxx_mobRaiseZombie_534AB0(a1 C.int) C.uint {
	result := uint32(nox_xxx_unitIsZombie_534A40(a1))
	if result != 0 {
		result = uint32(nox_xxx_mobActionGet_50A020(a1))
		if result == 31 {
			p1 := intPtr(a1)
			nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))
			pushAction(p1, 61, "nox_xxx_mobRaiseZombie_534AB0")
			pushAction(p1, 35, "nox_xxx_mobRaiseZombie_534AB0")
			nox_xxx_aud_501960(469, (*nox_object_t)(p1), 0, 0)
			nox_xxx_unitHPsetOnMax_4EE6F0(a1)
			result = uint32(AsObjectP(p1).ObjFlags) & 0xFFFF7FA7
			AsObjectP(p1).ObjFlags = object.Flags(result)
		}
	}
	return C.uint(result)
}

//export sub_5361B0
func sub_5361B0(a1 *C.char, a2 C.int) *C.char {
	p2 := intPtr(a2)
	*(*uint32)(p2) = 1
	result := C.strtok(a1, space)
	if result != nil {
		v3 := uint8(C.atoi(result))
		(*mapWeaponUse)(p2).Limit = v3
		(*mapWeaponUse)(p2).Current = v3
		(*mapWeaponUse)(p2).Value = int32(100)
		result = C.strtok(nil, space)
		if result != nil {
			v4 := float64(gameFPS())
			(*[26]uint32)(p2)[25] = uint32(int64(v4 / float64(C.atof(result))))
			result = C.strtok(nil, space)
			if result != nil {
				(*[26]uint32)(p2)[23] = uint32(nox_xxx_spellNameToN_4243F0(result))
				result = (*C.char)(unsafe.Pointer(uintptr(1)))
			}
		}
	}
	return result
}

//export sub_536260
func sub_536260(a1 *C.char, a2 C.int) *C.char {
	p2 := intPtr(a2)
	*(*uint32)(p2) = 0
	result := C.strtok(a1, space)
	if result != nil {
		v3 := uint8(C.atoi(result))
		(*mapWeaponUse)(p2).Limit = v3
		(*mapWeaponUse)(p2).Current = v3
		(*mapWeaponUse)(p2).Value = int32(100)
		result = C.strtok(nil, space)
		if result != nil {
			type staffData267 struct {
				Field0 uint32
				Name   [80]C.char
			}
			C.strcpy(&(*staffData267)(p2).Name[0], result)
			(*[26]uint32)(p2)[21] = 0
			result = C.strtok(nil, space)
			if result != nil {
				v7 := float64(gameFPS())
				v8 := float64(C.atof(result))
				if v8 == 0.0 {
					(*[26]uint32)(p2)[25] = 0
				} else {
					(*[26]uint32)(p2)[25] = uint32(int64(v7 / v8))
				}
				v4 := C.strtok(nil, space)
				if v4 != nil && GoString(v4) == "MULTI_SHOT" {
					(*[26]uint32)(p2)[24] = (*[26]uint32)(p2)[24] | 1
				}
				v6 := C.strtok(nil, space)
				if v6 != nil {
					(*[26]uint32)(p2)[22] = uint32(nox_xxx_utilFindSound_40AF50(v6))
				}
				result = (*C.char)(unsafe.Pointer(uintptr(1)))
			}
		}
	}
	return result
}

//export nox_xxx_traceRay_5374B0
func nox_xxx_traceRay_5374B0(a1 *C.float4) C.int {
	return C.int(nox_xxx_mapTraceRay_535250(a1, nil, nil, 9))
}

//export nox_xxx_updatePush_53B030
func nox_xxx_updatePush_53B030(a1 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	ud := obj1.UpdateData
	C.nox_xxx_mapPushUnitsAround_52E040(unsafe.Pointer(&obj1.PosVec), C.float(*(*float32)(ud)), 0, C.float((*[3]float32)(ud)[2]), nil, 0, 0)
}

//export nox_xxx_updateElevatorShaft_53B380
func nox_xxx_updateElevatorShaft_53B380(a1 C.int) C.char {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	v2 := (*[2]unsafe.Pointer)(v1)[1]
	if v2 != nil {
		nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p1))
		v3 := AsObjectP((*[2]unsafe.Pointer)(v1)[1]).UpdateData
		st := (*[13]uint8)(v3)[12]
		if st == 1 {
			if (*[5]uint32)(v3)[4] <= 32 {
				nox_xxx_unitsGetInCircle_517F90((*C.float2)(unsafe.Pointer(&obj1.PosVec)), 64.0, unsafe.Pointer(C.nox_xxx_fnElevatorShaft_53B410), p1)
			}
			if (*[13]uint8)(v1)[12] != (*[13]uint8)(v3)[12] {
				nox_xxx_elevatorAud_53B490(a1, 0)
			}
		} else if st == 3 && (*[13]uint8)(v1)[12] != st {
			nox_xxx_elevatorAud_53B490(a1, 1)
			b := (*[13]uint8)(v3)[12]
			(*[13]uint8)(v1)[12] = b
			return C.char(b)
		}
		b := (*[13]uint8)(v3)[12]
		(*[13]uint8)(v1)[12] = b
		return C.char(b)
	}
	return 0
}

//export nox_xxx_fnElevatorShaft_53B410
func nox_xxx_fnElevatorShaft_53B410(a1, a2 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if nox_xxx_map_57B850((*C.float2)(unsafe.Pointer(&obj2.PosVec)), (*C.float)(unsafe.Pointer(&obj2.Shape)), (*C.float2)(unsafe.Pointer(&obj1.PosVec))) != 0 {
		v2 := obj2.UpdateData
		v3 := AsObjectP((*[2]unsafe.Pointer)(v2)[1]).UpdateData
		v4 := float32(float64(obj1.ZVal) + 64.0 - float64(int32((*[5]uint32)(v3)[4])))
		if float64(sub_419A10(C.float(v4))) < 10.0 {
			nox_xxx_unitMove_4E7010((*nox_object_t)(p1), (*C.float2)(unsafe.Pointer(&AsObjectP((*[2]unsafe.Pointer)(v2)[1]).PosVec)))
			v5 := float32(int32((*[5]uint32)(v3)[4]))
			nox_xxx_unitRaise_4E46F0((*nox_object_t)(p1), C.float(v5))
		}
	}
}

//export nox_xxx_updateElevator_53B5D0
func nox_xxx_updateElevator_53B5D0(a1 *C.uint32_t) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	switch (*server.ElevatorUpdateData)(v1).Field_3 {
	case 0:
		if uint32(obj1.ObjFlags)&0x1000000 != 0 && uint32(gameFrame()-AsObjectP(p1).Field34) > uint32(gameFPS()) {
			(*server.ElevatorUpdateData)(v1).Field_3 = 3
			nox_xxx_elevatorAud_53B490(C.int(uintptr(p1)), 1)
		}
	case 1:
		v2 := int32((*server.ElevatorUpdateData)(v1).Field_4)
		if v2 > 0 {
			(*server.ElevatorUpdateData)(v1).Field_4 = uint32(v2 - 2)
		} else {
			(*server.ElevatorUpdateData)(v1).Field_3 = 0
			AsObjectP(p1).Field34 = gameFrame()
		}
		nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(p1))
		if link := unsafe.Pointer((*server.ElevatorUpdateData)(v1).Target); link != nil {
			nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(link))
		}
		if float64(int32((*server.ElevatorUpdateData)(v1).Field_4)) <= 20.0 {
			AsObjectP(p1).ObjFlags = object.Flags(uint32(obj1.ObjFlags) | 0x10)
		}
	case 2:
		if uint32(obj1.ObjFlags)&0x1000000 != 0 && uint32(gameFrame()-AsObjectP(p1).Field34) > uint32(gameFPS()) {
			(*server.ElevatorUpdateData)(v1).Field_3 = 1
			nox_xxx_elevatorAud_53B490(C.int(uintptr(p1)), 0)
		}
	case 3:
		(*server.ElevatorUpdateData)(v1).Field_4 = (*server.ElevatorUpdateData)(v1).Field_4 + 2
		nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(p1))
		if link := unsafe.Pointer((*server.ElevatorUpdateData)(v1).Target); link != nil {
			nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(link))
		}
		if float64(int32((*server.ElevatorUpdateData)(v1).Field_4)) >= 20.0 {
			AsObjectP(p1).ObjFlags = object.Flags(uint32(obj1.ObjFlags) &^ 0x10)
		}
		if float64(int32((*server.ElevatorUpdateData)(v1).Field_4)) >= 32.0 {
			nox_xxx_unitsGetInCircle_517F90((*C.float2)(unsafe.Pointer(&obj1.PosVec)), 64.0, unsafe.Pointer(C.nox_xxx_elevatorFn_53B750), p1)
		}
		if (*server.ElevatorUpdateData)(v1).Field_4 >= 64 {
			(*server.ElevatorUpdateData)(v1).Field_4 = 64
			(*server.ElevatorUpdateData)(v1).Field_3 = 2
			AsObjectP(p1).Field34 = gameFrame()
		}
	}
}

//export nox_xxx_elevatorFn_53B750
func nox_xxx_elevatorFn_53B750(a1, a2 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if nox_xxx_map_57B850((*C.float2)(unsafe.Pointer(&obj2.PosVec)), (*C.float)(unsafe.Pointer(&obj2.Shape)), (*C.float2)(unsafe.Pointer(&obj1.PosVec))) != 0 {
		v2 := obj2.UpdateData
		v3 := (*[2]unsafe.Pointer)(v2)[1]
		if v3 != nil {
			v6 := float32(float64(obj1.ZVal) - float64(int32((*[5]uint32)(v2)[4])))
			if float64(sub_419A10(C.float(v6))) < 10.0 {
				v4 := uint32(AsObjectP(p1).Shape.Kind)
				if v4 == 3 {
					if float64((*[48]float32)(v3)[46]) < float64(AsObjectP(p1).Shape.Box.W) || float64((*[48]float32)(v3)[47]) < float64(AsObjectP(p1).Shape.Box.H) {
						AsObjectP(p1).ObjFlags = object.Flags(uint32(obj1.ObjFlags) & 0xFFEFFFFF)
						nox_xxx_unitRaise_4E46F0((*nox_object_t)(p1), 0.0)
						return
					}
				} else if v4 == 2 {
					v5 := float64(obj1.Shape.Circle.R) + float64(obj1.Shape.Circle.R)
					if v5 > float64((*[48]float32)(v3)[46]) || v5 > float64((*[48]float32)(v3)[47]) {
						AsObjectP(p1).ObjFlags = object.Flags(uint32(obj1.ObjFlags) & 0xFFEFFFFF)
						nox_xxx_unitRaise_4E46F0((*nox_object_t)(p1), 0.0)
						return
					}
				}
				nox_xxx_unitMove_4E7010((*nox_object_t)(p1), (*C.float2)(unsafe.Pointer(&AsObjectP((*[2]unsafe.Pointer)(v2)[1]).PosVec)))
				v7 := float32(int32((*[5]uint32)(v2)[4] - 64))
				nox_xxx_unitRaise_4E46F0((*nox_object_t)(p1), C.float(v7))
			}
		}
	}
}

//export nox_xxx_updatePhantomPlayer_53B860
func nox_xxx_updatePhantomPlayer_53B860(a1 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	owner := *(*unsafe.Pointer)(v1)
	v2 := float64(AsObjectP(owner).PosVec.X) - float64((*[3]float32)(v1)[1])
	v3 := float64(AsObjectP(owner).PosVec.Y) - float64((*[3]float32)(v1)[2])
	v7 := float32(v3)
	if v3*float64(v7)+v2*v2 <= 160000.0 {
		obj1.NewPos.X = float32(float64(AsObjectP(owner).PosVec.X) - v2)
		obj1.NewPos.Y = float32(float64(AsObjectP(owner).PosVec.Y) - float64(v7))
		v5 := uint16(AsObjectP(owner).Direction1) + 128
		AsObjectP(p1).Direction2 = server.Dir16(v5)
		for uint16(obj1.Direction2) >= 256 {
			AsObjectP(p1).Direction2 = server.Dir16(uint16(obj1.Direction2) - 256)
		}
	} else {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export sub_53BD10
func sub_53BD10(a1, a2 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if byte(obj1.ObjFlags)&0x20 == 0 && (byte(obj1.ObjClass)&1 == 0 || byte(obj1.ObjSubClass)&2 != 0) && a2 != a1 &&
		(unsafe.Pointer(obj2.ObjOwner) == nil || nox_xxx_unitHasThatParent_4EC4F0((*nox_object_t)(p1), (*nox_object_t)(unsafe.Pointer(obj2.ObjOwner))) == 0) {
		if nox_xxx_unitCanInteractWith_5370E0((*nox_object_t)(p2), (*nox_object_t)(p1), 0) != 0 {
			v2 := float64(obj2.PosVec.X) - float64(obj1.PosVec.X)
			v3 := float64(obj2.PosVec.Y) - float64(obj1.PosVec.Y)
			v4 := v3*v3 + v2*v2
			if v4 < float64(*memmap.PtrFloat32(0x5D4594, 2488672)) {
				*memmap.PtrFloat32(0x5D4594, 2488672) = float32(v4)
				*memmap.PtrUint32(0x5D4594, 2488668) = uint32(a1)
			}
		}
	}
}

//export nox_xxx_updateMagicMissile_53BDA0
func nox_xxx_updateMagicMissile_53BDA0(a1 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	v2 := *(*unsafe.Pointer)(v1)
	if uint8(AsObjectP(v2).ObjFlags)&0x20 != 0 || gameFrame()-AsObjectP(p1).Field32 > 3*gameFPS() {
		return C.int(ccall.CallIntInt3(AsObjectP(p1).Collide, int(a1), 0, 0))
	}
	if v3 := (*[2]unsafe.Pointer)(v1)[1]; v3 != nil {
		v4 := (*[5]uint32)(v3)[4]
		if v4&0x20 != 0 || v4&0x8000 != 0 {
			(*[2]uint32)(v1)[1] = 0
		}
	}
	if (*[2]unsafe.Pointer)(v1)[1] == nil && uint8(gameFrame())&7 == 0 {
		v5 := nox_xxx_spellFlySearchTarget_540610(nil, (*nox_object_t)(p1), 32, 600.0, 0, (*nox_object_t)(v2))
		(*[2]uint32)(v1)[1] = uint32(uintptr(unsafe.Pointer(v5)))
		if unsafe.Pointer(v5) == unsafe.Pointer(obj1.ObjOwner) {
			(*[2]uint32)(v1)[1] = 0
		}
	}
	if v6 := (*[2]unsafe.Pointer)(v1)[1]; v6 != nil {
		v7 := int16(uint16(obj1.Direction2))
		off7 := uintptr(int(v7) * 8)
		cross := (float64(AsObjectP(v6).PosVec.Y)-float64(obj1.PosVec.Y))*float64(*memmap.PtrFloat32(0x587000, 194136+off7)) -
			(float64(AsObjectP(v6).PosVec.X)-float64(obj1.PosVec.X))*float64(*memmap.PtrFloat32(0x587000, 194140+off7))
		if cross >= 0.0 {
			AsObjectP(p1).Direction2 = server.Dir16(uint16(v7 + 42))
			if v7+42 >= 256 {
				for uint16(obj1.Direction2) >= 256 {
					AsObjectP(p1).Direction2 = server.Dir16(uint16(obj1.Direction2) - 256)
				}
			}
		} else {
			v8 := v7 - 42
			AsObjectP(p1).Direction2 = server.Dir16(uint16(v8))
			if v8 < 0 {
				for v8 < 0 {
					v8 += 256
				}
				AsObjectP(p1).Direction2 = server.Dir16(uint16(v8))
			}
		}
	}
	result := 8 * int32(obj1.Direction2)
	off := uintptr(result)
	obj1.ForceVec.X = float32(float64(*memmap.PtrFloat32(0x587000, 194136+off)) * float64(obj1.SpeedCur))
	v10 := float64(*memmap.PtrFloat32(0x587000, 194140+off)) * float64(obj1.SpeedCur)
	AsObjectP(p1).Float28 = math.Float32frombits(1061997773)
	obj1.ForceVec.Y = float32(v10)
	return C.int(result)
}

//export nox_xxx_updateTeleportPentagram_53BEF0
func nox_xxx_updateTeleportPentagram_53BEF0(a1 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	if (*pentagramState)(v1).State != 0 {
		if (*pentagramState)(v1).State <= 2 {
			v2 := (*pentagramState)(v1).Ticks
			if v2 == (*pentagramState)(v1).Delay {
				(*pentagramState)(v1).Frame = (*pentagramState)(v1).Frame + 1
				nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(p1))
				if (*pentagramState)(v1).Frame == 9 {
					v3 := (*pentagramState)(v1).Delay
					(*pentagramState)(v1).Frame = 1
					(*pentagramState)(v1).Delay = v3 + 1
				}
				(*pentagramState)(v1).Ticks = 0
			} else {
				(*pentagramState)(v1).Ticks = v2 + 1
			}
		}
	} else {
		if (*pentagramState)(v1).Frame != 0 {
			nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(p1))
		}
		(*pentagramState)(v1).Frame = 0
	}
	result := int32((*pentagramState)(v1).State)
	if result != 0 {
		v5 := result - 1
		if v5 != 0 {
			result = v5 - 1
			if result == 0 && (*pentagramState)(v1).Delay >= 4 {
				(*pentagramState)(v1).Frame = 0
				(*pentagramState)(v1).State = 0
				(*pentagramState)(v1).Target = 0
				return C.int(result)
			}
		} else {
			result = int32((*pentagramState)(v1).Delay)
			if uint8(result) != 0 {
				if uint8(result) == 4 {
					(*pentagramState)(v1).State = 0
					(*pentagramState)(v1).Target = 0
					return C.int(result)
				}
			} else if (*pentagramState)(v1).Frame == 8 {
				result = int32((*pentagramState)(v1).Field12)
				if result != 0 {
					var a1a C.float4
					a1a.field_0 = C.float(float32(float64(obj1.PosVec.X) - float64(obj1.Shape.Circle.R)))
					a1a.field_4 = C.float(float32(float64(obj1.PosVec.Y) - float64(obj1.Shape.Circle.R)))
					a1a.field_8 = C.float(float32(float64(obj1.PosVec.X) + float64(obj1.Shape.Circle.R)))
					a1a.field_C = C.float(float32(float64(obj1.PosVec.Y) + float64(obj1.Shape.Circle.R)))
					nox_xxx_getUnitsInRect_517C10(&a1a, unsafe.Pointer(C.nox_xxx_fnPentagramTeleport_53C060), unsafe.Pointer(&AsObjectP(unsafe.Pointer(uintptr((*pentagramState)(v1).Field12))).PosVec))
					(*pentagramState)(v1).Target = 0
					return C.int(result)
				}
			}
		}
	} else if (*pentagramState)(v1).Target != 0 {
		result = int32((*pentagramState)(v1).Field12)
		if result != 0 {
			if uint32(obj1.ObjFlags)&0x1000000 != 0 {
				dest := unsafe.Pointer(uintptr((*pentagramState)(v1).Field12))
				v6 := AsObjectP(dest).UpdateData
				(*pentagramState)(v1).State = 1
				(*pentagramState)(v1).Delay = 0
				(*pentagramState)(v1).Ticks = 0
				AsObjectP(p1).Field34 = gameFrame()
				*(*uint8)(v6) = 2
				(*[10]uint8)(v6)[8] = 0
				(*[10]uint8)(v6)[9] = 0
				result = int32(gameFrame())
				AsObjectP(dest).Field34 = gameFrame()
			}
		}
	}
	(*pentagramState)(v1).Target = 0
	return C.int(result)
}

//export nox_xxx_fnPentagramTeleport_53C060
func nox_xxx_fnPentagramTeleport_53C060(a1 *C.float, a2 C.int) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	if uint32((*[3]float32)(p1)[2])&0x420000 == 0 {
		C.nox_xxx_netSendPointFx_522FF0(C.char(137-256), (*C.float2)(unsafe.Pointer(&obj1.PosVec)))
		nox_xxx_aud_501960(147, (*nox_object_t)(p1), 0, 0)
		nox_xxx_teleportToMB_4E7190((*C.uint8_t)(p1), (*C.float)(intPtr(a2)))
		C.nox_xxx_netSendPointFx_522FF0(C.char(137-256), (*C.float2)(unsafe.Pointer(&obj1.PosVec)))
		nox_xxx_aud_501960(147, (*nox_object_t)(p1), 0, 0)
	}
}

//export nox_xxx_updateInvisiblePentagram_53C0C0
func nox_xxx_updateInvisiblePentagram_53C0C0(a1 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v2 := obj1.UpdateData
	if (*[2]uint32)(v2)[1] != 0 {
		if v3 := (*[4]unsafe.Pointer)(v2)[3]; v3 != nil {
			if uint32(obj1.ObjFlags)&0x1000000 != 0 {
				var a1a C.float4
				a1a.field_0 = C.float(float32(float64(obj1.PosVec.X) - float64(obj1.Shape.Circle.R)))
				a1a.field_4 = C.float(float32(float64(obj1.PosVec.Y) - float64(obj1.Shape.Circle.R)))
				a1a.field_8 = C.float(float32(float64(obj1.Shape.Circle.R) + float64(obj1.PosVec.X)))
				a1a.field_C = C.float(float32(float64(obj1.PosVec.Y) + float64(obj1.Shape.Circle.R)))
				nox_xxx_getUnitsInRect_517C10(&a1a, unsafe.Pointer(C.sub_53C140), unsafe.Pointer(&AsObjectP(v3).PosVec))
			}
		}
	}
	(*[2]uint32)(v2)[1] = 0
	return a1
}

//export sub_53C140
func sub_53C140(a1 *C.float, a2 C.int) {
	p1 := unsafe.Pointer(a1)
	if uint32((*[3]float32)(p1)[2])&0x420000 == 0 {
		nox_xxx_teleportToMB_4E7190((*C.uint8_t)(p1), (*C.float)(intPtr(a2)))
	}
}

//export nox_xxx_updateBlow_53C160
func nox_xxx_updateBlow_53C160(a3 C.int) {
	p3 := intPtr(a3)
	if uint32(AsObjectP(p3).ObjFlags)&0x1000000 != 0 {
		var a2 C.int2
		nox_xxx_xferIndexedDirection_509E20(C.int(AsObjectP(p3).Direction1), &a2)
		var a1 C.float4
		x := AsObjectP(p3).PosVec.X
		y := AsObjectP(p3).PosVec.Y
		if a2.field_0 >= 0 {
			if a2.field_4 < 0 {
				a1.field_0 = C.float(x)
				a1.field_4 = C.float(float32(float64(y) - 400.0))
				a1.field_8 = C.float(float32(float64(x) + 400.0))
				a1.field_C = C.float(y)
				nox_xxx_getUnitsInRectAdv_517ED0(&a1, unsafe.Pointer(C.sub_53C240), p3)
				return
			}
			a1.field_0 = C.float(x)
			a1.field_4 = C.float(y)
			a1.field_8 = C.float(float32(float64(x) + 400.0))
		} else {
			a1.field_0 = C.float(float32(float64(x) - 400.0))
			if a2.field_4 < 0 {
				a1.field_4 = C.float(float32(float64(y) - 400.0))
				a1.field_8 = C.float(x)
				a1.field_C = C.float(y)
				nox_xxx_getUnitsInRectAdv_517ED0(&a1, unsafe.Pointer(C.sub_53C240), p3)
				return
			}
			a1.field_4 = C.float(y)
			a1.field_8 = C.float(x)
		}
		a1.field_C = C.float(float32(float64(y) + 400.0))
		nox_xxx_getUnitsInRectAdv_517ED0(&a1, unsafe.Pointer(C.sub_53C240), p3)
	}
}
