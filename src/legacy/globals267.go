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
	"unsafe"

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
	v2 := ldPtr(unit, 556)
	if v2 == nil {
		return
	}
	cur := ldU16(v2, 0)
	max := ldU16(v2, 4)
	if cur < max {
		set := int32(cur) + int32(dv)
		val := uint16(set)
		if set > int32(max) {
			val = max
		}
		C.nox_xxx_unitSetHP_4E4560(unitp, C.ushort(val))
		if ldU8(unit, 8)&2 != 0 {
			nox_xxx_mobInformOwnerHP_4EE4C0(unitp)
		}
	}
}

//export nox_xxx_unitHPsetOnMax_4EE6F0
func nox_xxx_unitHPsetOnMax_4EE6F0(unit C.int) {
	if unit != 0 {
		p := intPtr(unit)
		v1 := ldPtr(p, 556)
		if v1 != nil {
			C.nox_xxx_unitSetHP_4E4560((*nox_object_t)(p), C.ushort(ldU16(v1, 4)))
			hp := ldPtr(p, 556)
			stU16(hp, 2, ldU16(hp, 0))
			if ldU8(p, 8)&2 != 0 {
				nox_xxx_mobInformOwnerHP_4EE4C0((*nox_object_t)(p))
			}
		}
	}
}

//export nox_xxx_spellBuffOff_4FF5B0
func nox_xxx_spellBuffOff_4FF5B0(a1p *nox_object_t, a2 C.int) C.int {
	p1 := unsafe.Pointer(a1p)
	result := uint32(1) << uint(a2)
	v3 := ldU32(p1, 340)
	if v3&result != 0 {
		C.nox_xxx_setUnitBuffFlags_4E48F0(C.int(uintptr(p1)), C.int(v3&^result))
		result = 0
		stU16(p1, 344+2*int(a2), 0)
		stU8(p1, 408+int(a2), 0)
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
	if ldU32(p1, 340) != 0 {
		for v1 := 0; v1 < 32; v1++ {
			if (uint32(1)<<uint(v1))&ldU32(p1, 340) != 0 {
				if v1 == 16 && uint32(ldU16(p1, 376))%gameFPS() == gameFPS()-1 {
					nox_xxx_aud_501960(26, a1p, 0, 0)
				}
				v2 := ldU16(p1, 344+2*v1)
				if v2 > 0 {
					v3 := v2 - 1
					stU16(p1, 344+2*v1, v3)
					if v3 == 0 {
						if v1 == 7 {
							stU32(p1, 16, ldU32(p1, 16)&^0x40)
						} else if v1 == 16 {
							stU32(p1, 520, 0)
							stU32(p1, 524, 13)
							C.nox_xxx_unitDamageClear_4EE5E0(a1p, 9999999)
							nox_xxx_aud_501960(779, a1p, 0, 0)
							if ldU8(p1, 8)&4 != 0 {
								C.nox_xxx_playerIncrementElimDeath_4D8D40(C.int(uintptr(p1)))
								nox_xxx_netReportLesson_4D8EF0(a1p)
							}
						}
						nox_xxx_spellBuffOff_4FF5B0(a1p, C.int(v1))
						stU8(p1, 408+v1, 0)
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
	if ldF32(ldPtr(v1, 484), 112) <= 0.0 {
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
	v2 := ldU32(v3, 0)
	if v2 != 0 && (v2 != 4 || func() bool {
		v4 := float64(ldF32(v3, 4)) - float64(obj1.PosVec.X)
		v5 := float64(ldF32(v3, 8)) - float64(obj1.PosVec.Y)
		return v5*v5+v4*v4 > 64.0
	}()) {
		if v2 != 34 && ldU32(v1, 1440)&0x40000 != 0 {
			pushAction(p1, 61, "nox_xxx_monsterMimicCheckMorph_534950")
			pushAction(p1, 34, "nox_xxx_monsterMimicCheckMorph_534950")
			nox_xxx_aud_501960(460, a1p, 0, 0)
		}
	} else if ldU32(v1, 1440)&0x40000 == 0 && uint32(gameFrame()-ldU32(v1, 548)) > uint32(gameFPS()) {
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
			result = ldU32(p1, 16) & 0xFFFF7FA7
			stU32(p1, 16, result)
		}
	}
	return C.uint(result)
}

//export sub_5361B0
func sub_5361B0(a1 *C.char, a2 C.int) *C.char {
	p2 := intPtr(a2)
	stU32(p2, 0, 1)
	result := C.strtok(a1, space)
	if result != nil {
		v3 := uint8(C.atoi(result))
		stU8(p2, 109, v3)
		stU8(p2, 108, v3)
		stU32(p2, 112, 100)
		result = C.strtok(nil, space)
		if result != nil {
			v4 := float64(gameFPS())
			stU32(p2, 100, uint32(int64(v4/float64(C.atof(result)))))
			result = C.strtok(nil, space)
			if result != nil {
				stU32(p2, 92, uint32(nox_xxx_spellNameToN_4243F0(result)))
				result = (*C.char)(unsafe.Pointer(uintptr(1)))
			}
		}
	}
	return result
}

//export sub_536260
func sub_536260(a1 *C.char, a2 C.int) *C.char {
	p2 := intPtr(a2)
	stU32(p2, 0, 0)
	result := C.strtok(a1, space)
	if result != nil {
		v3 := uint8(C.atoi(result))
		stU8(p2, 109, v3)
		stU8(p2, 108, v3)
		stU32(p2, 112, 100)
		result = C.strtok(nil, space)
		if result != nil {
			type staffData267 struct {
				Field0 uint32
				Name   [80]C.char
			}
			C.strcpy(&(*staffData267)(p2).Name[0], result)
			stU32(p2, 84, 0)
			result = C.strtok(nil, space)
			if result != nil {
				v7 := float64(gameFPS())
				v8 := float64(C.atof(result))
				if v8 == 0.0 {
					stU32(p2, 100, 0)
				} else {
					stU32(p2, 100, uint32(int64(v7/v8)))
				}
				v4 := C.strtok(nil, space)
				if v4 != nil && GoString(v4) == "MULTI_SHOT" {
					stU32(p2, 96, ldU32(p2, 96)|1)
				}
				v6 := C.strtok(nil, space)
				if v6 != nil {
					stU32(p2, 88, uint32(nox_xxx_utilFindSound_40AF50(v6)))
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
	C.nox_xxx_mapPushUnitsAround_52E040(unsafe.Pointer(&obj1.PosVec), C.float(ldF32(ud, 0)), 0, C.float(ldF32(ud, 8)), nil, 0, 0)
}

//export nox_xxx_updateElevatorShaft_53B380
func nox_xxx_updateElevatorShaft_53B380(a1 C.int) C.char {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	v2 := ldPtr(v1, 4)
	if v2 != nil {
		nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p1))
		v3 := ldPtr(ldPtr(v1, 4), 748)
		st := ldU8(v3, 12)
		if st == 1 {
			if ldU32(v3, 16) <= 32 {
				nox_xxx_unitsGetInCircle_517F90((*C.float2)(unsafe.Pointer(&obj1.PosVec)), 64.0, unsafe.Pointer(C.nox_xxx_fnElevatorShaft_53B410), p1)
			}
			if ldU8(v1, 12) != ldU8(v3, 12) {
				nox_xxx_elevatorAud_53B490(a1, 0)
			}
		} else if st == 3 && ldU8(v1, 12) != st {
			nox_xxx_elevatorAud_53B490(a1, 1)
			b := ldU8(v3, 12)
			stU8(v1, 12, b)
			return C.char(b)
		}
		b := ldU8(v3, 12)
		stU8(v1, 12, b)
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
		v3 := ldPtr(ldPtr(v2, 4), 748)
		v4 := float32(float64(obj1.ZVal) + 64.0 - float64(int32(ldU32(v3, 16))))
		if float64(sub_419A10(C.float(v4))) < 10.0 {
			nox_xxx_unitMove_4E7010((*nox_object_t)(p1), (*C.float2)(unsafe.Pointer(&AsObjectP(ldPtr(v2, 4)).PosVec)))
			v5 := float32(int32(ldU32(v3, 16)))
			nox_xxx_unitRaise_4E46F0((*nox_object_t)(p1), C.float(v5))
		}
	}
}

//export nox_xxx_updateElevator_53B5D0
func nox_xxx_updateElevator_53B5D0(a1 *C.uint32_t) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	switch ldU8(v1, 12) {
	case 0:
		if uint32(obj1.ObjFlags)&0x1000000 != 0 && uint32(gameFrame()-ldU32(p1, 136)) > uint32(gameFPS()) {
			stU8(v1, 12, 3)
			nox_xxx_elevatorAud_53B490(C.int(uintptr(p1)), 1)
		}
	case 1:
		v2 := int32(ldU32(v1, 16))
		if v2 > 0 {
			stU32(v1, 16, uint32(v2-2))
		} else {
			stU8(v1, 12, 0)
			stU32(p1, 136, gameFrame())
		}
		nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(p1))
		if link := ldPtr(v1, 4); link != nil {
			nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(link))
		}
		if float64(int32(ldU32(v1, 16))) <= 20.0 {
			stU32(p1, 16, uint32(obj1.ObjFlags)|0x10)
		}
	case 2:
		if uint32(obj1.ObjFlags)&0x1000000 != 0 && uint32(gameFrame()-ldU32(p1, 136)) > uint32(gameFPS()) {
			stU8(v1, 12, 1)
			nox_xxx_elevatorAud_53B490(C.int(uintptr(p1)), 0)
		}
	case 3:
		stU32(v1, 16, ldU32(v1, 16)+2)
		nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(p1))
		if link := ldPtr(v1, 4); link != nil {
			nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(link))
		}
		if float64(int32(ldU32(v1, 16))) >= 20.0 {
			stU32(p1, 16, uint32(obj1.ObjFlags)&^0x10)
		}
		if float64(int32(ldU32(v1, 16))) >= 32.0 {
			nox_xxx_unitsGetInCircle_517F90((*C.float2)(unsafe.Pointer(&obj1.PosVec)), 64.0, unsafe.Pointer(C.nox_xxx_elevatorFn_53B750), p1)
		}
		if ldU32(v1, 16) >= 64 {
			stU32(v1, 16, 64)
			stU8(v1, 12, 2)
			stU32(p1, 136, gameFrame())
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
		v3 := ldPtr(v2, 4)
		if v3 != nil {
			v6 := float32(float64(obj1.ZVal) - float64(int32(ldU32(v2, 16))))
			if float64(sub_419A10(C.float(v6))) < 10.0 {
				v4 := ldU32(p1, 172)
				if v4 == 3 {
					if float64(ldF32(v3, 184)) < float64(ldF32(p1, 184)) || float64(ldF32(v3, 188)) < float64(ldF32(p1, 188)) {
						stU32(p1, 16, uint32(obj1.ObjFlags)&0xFFEFFFFF)
						nox_xxx_unitRaise_4E46F0((*nox_object_t)(p1), 0.0)
						return
					}
				} else if v4 == 2 {
					v5 := float64(obj1.Shape.Circle.R) + float64(obj1.Shape.Circle.R)
					if v5 > float64(ldF32(v3, 184)) || v5 > float64(ldF32(v3, 188)) {
						stU32(p1, 16, uint32(obj1.ObjFlags)&0xFFEFFFFF)
						nox_xxx_unitRaise_4E46F0((*nox_object_t)(p1), 0.0)
						return
					}
				}
				nox_xxx_unitMove_4E7010((*nox_object_t)(p1), (*C.float2)(unsafe.Pointer(&AsObjectP(ldPtr(v2, 4)).PosVec)))
				v7 := float32(int32(ldU32(v2, 16) - 64))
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
	owner := ldPtr(v1, 0)
	v2 := float64(ldF32(owner, 56)) - float64(ldF32(v1, 4))
	v3 := float64(ldF32(owner, 60)) - float64(ldF32(v1, 8))
	v7 := float32(v3)
	if v3*float64(v7)+v2*v2 <= 160000.0 {
		obj1.NewPos.X = float32(float64(ldF32(owner, 56)) - v2)
		obj1.NewPos.Y = float32(float64(ldF32(owner, 60)) - float64(v7))
		v5 := ldU16(owner, 124) + 128
		stU16(p1, 126, v5)
		for uint16(obj1.Direction2) >= 256 {
			stU16(p1, 126, uint16(obj1.Direction2)-256)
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
	v2 := ldPtr(v1, 0)
	if ldU8(v2, 16)&0x20 != 0 || gameFrame()-ldU32(p1, 128) > 3*gameFPS() {
		return C.int(ccall.CallIntInt3(ldPtr(p1, 696), int(a1), 0, 0))
	}
	if v3 := ldPtr(v1, 4); v3 != nil {
		v4 := ldU32(v3, 16)
		if v4&0x20 != 0 || v4&0x8000 != 0 {
			stU32(v1, 4, 0)
		}
	}
	if ldPtr(v1, 4) == nil && uint8(gameFrame())&7 == 0 {
		v5 := nox_xxx_spellFlySearchTarget_540610(nil, (*nox_object_t)(p1), 32, 600.0, 0, (*nox_object_t)(v2))
		stU32(v1, 4, uint32(uintptr(unsafe.Pointer(v5))))
		if unsafe.Pointer(v5) == unsafe.Pointer(obj1.ObjOwner) {
			stU32(v1, 4, 0)
		}
	}
	if v6 := ldPtr(v1, 4); v6 != nil {
		v7 := int16(uint16(obj1.Direction2))
		off7 := uintptr(int(v7) * 8)
		cross := (float64(ldF32(v6, 60))-float64(obj1.PosVec.Y))*float64(*memmap.PtrFloat32(0x587000, 194136+off7)) -
			(float64(ldF32(v6, 56))-float64(obj1.PosVec.X))*float64(*memmap.PtrFloat32(0x587000, 194140+off7))
		if cross >= 0.0 {
			stU16(p1, 126, uint16(v7+42))
			if v7+42 >= 256 {
				for uint16(obj1.Direction2) >= 256 {
					stU16(p1, 126, uint16(obj1.Direction2)-256)
				}
			}
		} else {
			v8 := v7 - 42
			stU16(p1, 126, uint16(v8))
			if v8 < 0 {
				for v8 < 0 {
					v8 += 256
				}
				stU16(p1, 126, uint16(v8))
			}
		}
	}
	result := 8 * int32(obj1.Direction2)
	off := uintptr(result)
	obj1.ForceVec.X = float32(float64(*memmap.PtrFloat32(0x587000, 194136+off)) * float64(obj1.SpeedCur))
	v10 := float64(*memmap.PtrFloat32(0x587000, 194140+off)) * float64(obj1.SpeedCur)
	stU32(p1, 112, 1061997773)
	obj1.ForceVec.Y = float32(v10)
	return C.int(result)
}

//export nox_xxx_updateTeleportPentagram_53BEF0
func nox_xxx_updateTeleportPentagram_53BEF0(a1 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	if ldU8(v1, 0) != 0 {
		if ldU8(v1, 0) <= 2 {
			v2 := ldU8(v1, 9)
			if v2 == ldU8(v1, 8) {
				stU8(v1, 20, ldU8(v1, 20)+1)
				nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(p1))
				if ldU8(v1, 20) == 9 {
					v3 := ldU8(v1, 8)
					stU8(v1, 20, 1)
					stU8(v1, 8, v3+1)
				}
				stU8(v1, 9, 0)
			} else {
				stU8(v1, 9, v2+1)
			}
		}
	} else {
		if ldU8(v1, 20) != 0 {
			nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(p1))
		}
		stU8(v1, 20, 0)
	}
	result := int32(ldU8(v1, 0))
	if result != 0 {
		v5 := result - 1
		if v5 != 0 {
			result = v5 - 1
			if result == 0 && ldU8(v1, 8) >= 4 {
				stU8(v1, 20, 0)
				stU8(v1, 0, 0)
				stU32(v1, 4, 0)
				return C.int(result)
			}
		} else {
			result = int32(ldU8(v1, 8))
			if uint8(result) != 0 {
				if uint8(result) == 4 {
					stU8(v1, 0, 0)
					stU32(v1, 4, 0)
					return C.int(result)
				}
			} else if ldU8(v1, 20) == 8 {
				result = int32(ldU32(v1, 12))
				if result != 0 {
					var a1a C.float4
					a1a.field_0 = C.float(float32(float64(obj1.PosVec.X) - float64(obj1.Shape.Circle.R)))
					a1a.field_4 = C.float(float32(float64(obj1.PosVec.Y) - float64(obj1.Shape.Circle.R)))
					a1a.field_8 = C.float(float32(float64(obj1.PosVec.X) + float64(obj1.Shape.Circle.R)))
					a1a.field_C = C.float(float32(float64(obj1.PosVec.Y) + float64(obj1.Shape.Circle.R)))
					nox_xxx_getUnitsInRect_517C10(&a1a, unsafe.Pointer(C.nox_xxx_fnPentagramTeleport_53C060), unsafe.Pointer(&AsObjectP(ldPtr(v1, 12)).PosVec))
					stU32(v1, 4, 0)
					return C.int(result)
				}
			}
		}
	} else if ldU32(v1, 4) != 0 {
		result = int32(ldU32(v1, 12))
		if result != 0 {
			if uint32(obj1.ObjFlags)&0x1000000 != 0 {
				dest := ldPtr(v1, 12)
				v6 := ldPtr(dest, 748)
				stU8(v1, 0, 1)
				stU8(v1, 8, 0)
				stU8(v1, 9, 0)
				stU32(p1, 136, gameFrame())
				stU8(v6, 0, 2)
				stU8(v6, 8, 0)
				stU8(v6, 9, 0)
				result = int32(gameFrame())
				stU32(dest, 136, gameFrame())
			}
		}
	}
	stU32(v1, 4, 0)
	return C.int(result)
}

//export nox_xxx_fnPentagramTeleport_53C060
func nox_xxx_fnPentagramTeleport_53C060(a1 *C.float, a2 C.int) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	if uint32(ldF32(p1, 8))&0x420000 == 0 {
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
	if ldU32(v2, 4) != 0 {
		if v3 := ldPtr(v2, 12); v3 != nil {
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
	stU32(v2, 4, 0)
	return a1
}

//export sub_53C140
func sub_53C140(a1 *C.float, a2 C.int) {
	p1 := unsafe.Pointer(a1)
	if uint32(ldF32(p1, 8))&0x420000 == 0 {
		nox_xxx_teleportToMB_4E7190((*C.uint8_t)(p1), (*C.float)(intPtr(a2)))
	}
}

//export nox_xxx_updateBlow_53C160
func nox_xxx_updateBlow_53C160(a3 C.int) {
	p3 := intPtr(a3)
	if ldU32(p3, 16)&0x1000000 != 0 {
		var a2 C.int2
		nox_xxx_xferIndexedDirection_509E20(C.int(AsObjectP(p3).Direction1), &a2)
		var a1 C.float4
		x := ldF32(p3, 56)
		y := ldF32(p3, 60)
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
