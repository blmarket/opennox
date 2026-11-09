package legacy

/*
#include "defs.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_2.h"
#include "GAME5_2.h"
int nox_objectCollideDefault(int a1, int a2, float* a3);
void sub_57C790(float4* a1, float2* a2, float2* a3, float a4);
extern uint64_t qword_581450_10256;

static int callObjDamage263(void* fn, int a1, int a2, int a3, int a4, int a5) {
	return ((int (*)(int, int, int, int, int))fn)(a1, a2, a3, a4, a5);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of fire, electricity, and poison protection, unit freeze, default object collision,
// projectile, spark, sulphur shot, death ball fragment, wall-reflect spark, trapdoor, and teleport
// wake collisions, gold initialization, field guide damage bonus, spell phoneme audio broadcast,
// distance threshold check, and point-on-line projection, ported to Go.

func checkModifProtect263(p1, targetFn unsafe.Pointer, cap1 float64, cap1Inclusive bool, buff C.char, tableKey string, cap2 float64) C.double {
	if p1 == nil {
		return 0.0
	}
	v1 := 0.0
	v12 := float32(0.0)
	if v3 := ldPtr(p1, 504); v3 != nil {
		for ; v3 != nil; v3 = ldPtr(v3, 496) {
			if ldU32(v3, 16)&0x100 != 0 && ldU32(v3, 8)&0x13001000 != 0 {
				v5 := ldPtr(v3, 692)
				for v6 := 0; v6 < 4; v6++ {
					v7 := ldPtr(v5, 4*v6)
					if v7 != nil && ldPtr(v7, 112) == targetFn {
						v1 += float64(*(*float32)(unsafe.Add(v7, 120)))
					}
				}
			}
		}
		v12 = float32(v1)
	}
	if ldU32(p1, 8)&0x13001000 != 0 {
		v8 := ldPtr(p1, 692)
		for v9 := 0; v9 < 4; v9++ {
			v10 := ldPtr(v8, 4*v9)
			if v10 != nil && ldPtr(v10, 112) == targetFn {
				v1 += float64(*(*float32)(unsafe.Add(v10, 120)))
			}
		}
		v12 = float32(v1)
	}
	if (cap1Inclusive && v1 >= cap1) || (!cap1Inclusive && v1 > cap1) {
		v12 = float32(cap1)
	}
	var result float64
	if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p1), buff) != 0 {
		v11 := uint8(nox_xxx_buffGetPower_4FF570((*nox_object_t)(p1), C.int(buff)))
		result = float64(nox_xxx_gamedataGetFloatTable_419D70(internCStr(tableKey), int(uint32(v11)-1))) + float64(v12)
	} else {
		result = float64(v12)
	}
	if result > cap2 {
		result = cap2
	}
	return C.double(result)
}

//export nox_xxx_checkFireProtect_4DFE40
func nox_xxx_checkFireProtect_4DFE40(a1 *C.uint32_t) C.double {
	return checkModifProtect263(unsafe.Pointer(a1), unsafe.Pointer(C.sub_4DFD10), 0.5, false, 17, "FireSpellProtection", 0.60000002)
}

//export nox_xxx_checkElectrProtect_4DFF40
func nox_xxx_checkElectrProtect_4DFF40(a1 *C.uint32_t) C.double {
	return checkModifProtect263(unsafe.Pointer(a1), unsafe.Pointer(C.nox_xxx_buff_4DFD80), 0.5, true, 20, "ElectricitySpellProtection", 0.60000002)
}

//export nox_xxx_getPoisonDmg_4E0040
func nox_xxx_getPoisonDmg_4E0040(a1 *C.uint32_t) C.double {
	return checkModifProtect263(unsafe.Pointer(a1), unsafe.Pointer(C.nox_xxx_checkPoisonProtectEnch_4DFDE0), 0.69999999, false, 18, "PoisonSpellProtection", 0.89999998)
}

//export nox_xxx_unitFreeze_4E79C0
func nox_xxx_unitFreeze_4E79C0(obj *nox_object_t, a2 C.int) C.char {
	p1 := unsafe.Pointer(obj)
	v2 := ldU32(p1, 16)
	if v2&2 == 0 {
		v2 = (v2 &^ 0xFF) | uint32(uint8(v2)|2)
		stU32(p1, 16, v2)
		if ldU8(p1, 8)&4 != 0 {
			if memmap.Uint32(0x5D4594, 1567712) == 0 {
				*memmap.PtrUint32(0x5D4594, 1567712) = uint32(a2)
			}
			nox_xxx_netReportPlrStatus_4D8270(C.int(uintptr(p1)))
			nox_xxx_playerSetState_4FA020(obj, 13)
			nox_xxx_unitRaise_4E46F0(obj, 0.0)
			sub_50B510()
			for i := ldPtr(p1, 516); i != nil; i = ldPtr(i, 512) {
				if ldU8(i, 8)&2 != 0 && ldU8(ldPtr(i, 748), 1440)&0x80 != 0 {
					nox_xxx_unitFreeze_4E79C0((*nox_object_t)(i), a2)
				}
			}
		}
		v2 = (v2 &^ 0xFF) | uint32(ldU8(p1, 8))
		if uint8(v2)&2 != 0 {
			v2 = ldU32(p1, 16)
			if v2&0x8000 == 0 {
				res := nox_xxx_monsterPushAction_50A260_impl(obj, 0, internCStr("GAME3_3.c"), 1256)
				v2 = (v2 &^ 0xFF) | uint32(uint8(uintptr(res)))
			}
		}
	}
	return C.char(int8(uint8(v2)))
}

//export nox_objectCollideDefault
func nox_objectCollideDefault(a1, a2 C.int, a3 *C.float) C.int {
	return 0
}

//export nox_xxx_collideProjectileGeneric_4E87B0
func nox_xxx_collideProjectileGeneric_4E87B0(a1, a2 C.int) {
	p1 := intPtr(a1)
	v2 := ldPtr(p1, 700)
	if memmap.Uint32(0x5D4594, 1567948) == 0 {
		*memmap.PtrUint32(0x5D4594, 1567948) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("ThrowingStone")))
		*memmap.PtrUint32(0x5D4594, 1567952) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("ImpShot")))
	}
	v3 := uint32(ldU16(p1, 4))
	var v5 int32
	if v3 == memmap.Uint32(0x5D4594, 1567948) {
		v8 := C.float(nox_xxx_gamedataGetFloat_419D40(internCStr("UrchinStoneDamage")))
		v5 = int32(nox_float2int(v8))
	} else if v3 == memmap.Uint32(0x5D4594, 1567952) {
		v8 := C.float(nox_xxx_gamedataGetFloat_419D40(internCStr("ImpShotDamage")))
		v5 = int32(nox_float2int(v8))
	} else {
		v5 = int32(ldU32(v2, 0))
	}
	if a2 != 0 {
		p2 := intPtr(a2)
		v6 := C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))))
		if uint8(C.callObjDamage263(ldPtr(p2, 716), a2, v6, a1, C.int(v5), 11)) == 0 {
			return
		}
	} else {
		v7 := intPtr(C.int(sub_537760()))
		if v7 != nil {
			nox_xxx_damageToMap_534BC0(int(int32(ldU32(v7, 0))), int(int32(ldU32(v7, 4))), int(v5), 11, (*nox_object_t)(p1))
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
			return
		}
	}
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

//export nox_xxx_collideProjectileSpark_4E8880
func nox_xxx_collideProjectileSpark_4E8880(a1, a2 C.int) {
	p1 := intPtr(a1)
	v2 := ldPtr(p1, 700)
	if a2 != 0 {
		p2 := intPtr(a2)
		v9 := C.int(int32(ldU32(v2, 0)))
		v3 := C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))))
		if uint8(C.callObjDamage263(ldPtr(p2, 716), a2, v3, a1, v9, 11)) != 0 {
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		}
	} else {
		v8 := int(int32(ldU32(v2, 0)))
		v6 := C.float(float64(*(*float32)(unsafe.Add(p1, 68))) * 0.043478262)
		v7 := int(nox_float2int(v6))
		v5 := C.float(float64(*(*float32)(unsafe.Add(p1, 64))) * 0.043478262)
		v4 := int(nox_float2int(v5))
		nox_xxx_damageToMap_534BC0(v4, v7, v8, 11, (*nox_object_t)(p1))
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export nox_xxx_collideSulphurShot2_4E9D80
func nox_xxx_collideSulphurShot2_4E9D80(a1, a2 C.int, a3 *C.float) {
	p1 := intPtr(a1)
	v3 := ldPtr(p1, 700)
	if a2 != 0 {
		p2 := intPtr(a2)
		if nox_xxx_unitsHaveSameTeam_4EC520((*nox_object_t)(p1), (*nox_object_t)(p2)) == 0 {
			v5 := int32(ldU32(v3, 0))
			if nox_common_gameFlags_check_40A5C0(4096) && ldPtr(p1, 696) == unsafe.Pointer(C.nox_xxx_collideSulphurShot_4E9E50) {
				v5 = 3 * v5
			}
			v6 := C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))))
			if C.callObjDamage263(ldPtr(p2, 716), a2, v6, a1, C.int(v5), 11) != 0 {
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
			}
		}
	} else if a3 != nil {
		nox_xxx_collideReflect_57B810(a3, a1+80)
		v10 := int(int32(ldU32(v3, 0)))
		v8 := C.float(float64(*(*float32)(unsafe.Add(p1, 68))) * 0.043478262)
		v9 := int(nox_float2int(v8))
		v7 := C.float(float64(*(*float32)(unsafe.Add(p1, 64))) * 0.043478262)
		v4 := int(nox_float2int(v7))
		nox_xxx_damageToMap_534BC0(v4, v9, v10, 11, (*nox_object_t)(p1))
	}
}

//export nox_xxx_collideDeathBallFragment_4E9FE0
func nox_xxx_collideDeathBallFragment_4E9FE0(a1, a2 C.int, a3 *C.float) {
	p1 := intPtr(a1)
	if a2 != 0 {
		p2 := intPtr(a2)
		v4 := C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))))
		C.callObjDamage263(ldPtr(p2, 716), a2, v4, a1, 20, 2)
	} else if a3 != nil {
		nox_xxx_collideReflect_57B810(a3, a1+80)
		nox_xxx_aud_501960(37, (*nox_object_t)(p1), 0, 0)
		v6 := C.float(float64(*(*float32)(unsafe.Add(p1, 68))) * 0.043478262)
		v7 := int(nox_float2int(v6))
		v5 := C.float(float64(*(*float32)(unsafe.Add(p1, 64))) * 0.043478262)
		v3 := int(nox_float2int(v5))
		nox_xxx_damageToMap_534BC0(v3, v7, 20, 2, (*nox_object_t)(p1))
		return
	}
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

//export nox_xxx_collideWallReflectSpark_4EA200
func nox_xxx_collideWallReflectSpark_4EA200(a1, a2 C.int, a3 *C.float2) {
	p1 := intPtr(a1)
	v3 := ldPtr(p1, 700)
	if a2 != 0 {
		p2 := intPtr(a2)
		v14 := C.int(int32(ldU32(v3, 0)))
		v9 := C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))))
		if C.callObjDamage263(ldPtr(p2, 716), a2, v9, a1, v14, 11) != 0 {
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		}
	} else if a3 != nil {
		p3 := unsafe.Pointer(a3)
		v5 := float64(*(*float32)(unsafe.Add(p1, 80)))
		f0 := float64(*(*float32)(p3))
		f4 := float64(*(*float32)(unsafe.Add(p3, 4)))
		v84 := *(*float32)(unsafe.Add(p1, 84))
		if f0*f4 <= 0.0 {
			*(*float32)(unsafe.Add(p1, 80)) = v84
		} else {
			*(*float32)(unsafe.Add(p1, 80)) = -v84
			v5 = -v5
		}
		*(*float32)(unsafe.Add(p1, 84)) = float32(v5)
		v13 := int(int32(ldU32(v3, 0)))
		v11 := C.float(float64(*(*float32)(unsafe.Add(p1, 68))) * 0.043478262)
		v12 := int(nox_float2int(v11))
		v10 := C.float(float64(*(*float32)(unsafe.Add(p1, 64))) * 0.043478262)
		v8 := int(nox_float2int(v10))
		nox_xxx_damageToMap_534BC0(v8, v12, v13, 11, (*nox_object_t)(p1))
	}
}

//export nox_xxx_collideSpark_4EA300
func nox_xxx_collideSpark_4EA300(a1, a2 C.int, a3 *C.float) {
	p1 := intPtr(a1)
	ud1 := ldPtr(p1, 748)
	if ldU32(ud1, 12) != 4 {
		if ldU32(ud1, 12) == 5 {
			if a2 != 0 {
				p2 := intPtr(a2)
				nox_xxx_aud_501960(351, (*nox_object_t)(p1), 0, 0)
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
				v3 := ldU8(p2, 8)
				stU8(p2, 541, ldU8(p2, 541)+1)
				stU16(p2, 542, 1000)
				if v3&4 != 0 {
					nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), internCStr("objcoll.c:WebbingSlow"), 0)
				}
			}
		} else {
			nox_xxx_collideSulphurShot2_4E9D80(a1, a2, a3)
		}
	}
}

func trapDoorApply263(p1, p2, v2 unsafe.Pointer) {
	if nox_xxx_map_57B850((*C.float2)(unsafe.Add(p1, 56)), (*C.float)(unsafe.Add(p1, 172)), (*C.float2)(unsafe.Add(p2, 56))) != 0 {
		stU32(p2, 16, ldU32(p2, 16)|0x60000)
		*(*float32)(unsafe.Add(p2, 164)) = float32(int32(ldU32(v2, 8)))
		*(*float32)(unsafe.Add(p2, 168)) = float32(int32(ldU32(v2, 12)))
		stU32(p2, 156, ldU32(p1, 56))
		stU32(p2, 160, ldU32(p1, 60))
	}
}

//export nox_xxx_collideTrapDoor_4EAB60
func nox_xxx_collideTrapDoor_4EAB60(a1, a2 C.int) {
	p1 := intPtr(a1)
	v2 := ldPtr(p1, 700)
	if a2 == 0 {
		return
	}
	p2 := intPtr(a2)
	v3 := ldU32(p2, 8)
	if v3&0x80 != 0 {
		return
	}
	if ldU32(p1, 16)&0x1000000 != 0 {
		v4 := ldU32(p2, 172)
		if v4 == 3 {
			if *(*float32)(unsafe.Add(p1, 184)) < *(*float32)(unsafe.Add(p2, 184)) ||
				*(*float32)(unsafe.Add(p1, 188)) < *(*float32)(unsafe.Add(p2, 188)) {
				return
			}
			trapDoorApply263(p1, p2, v2)
			return
		}
		if v4 != 2 {
			trapDoorApply263(p1, p2, v2)
			return
		}
		r2 := *(*float32)(unsafe.Add(p2, 176))
		v5 := float64(r2) + float64(r2)
		if v5 <= float64(*(*float32)(unsafe.Add(p1, 184))) && v5 <= float64(*(*float32)(unsafe.Add(p1, 188))) {
			trapDoorApply263(p1, p2, v2)
		}
	} else if ldU32(v2, 24) == 0 && (v3&4 == 0 || nox_common_playerIsAbilityActive_4FC250((*nox_object_t)(p2), 4) == 0) {
		if d := ldU16(v2, 20); d != 0 {
			stU32(v2, 16, uint32(gameFrame())+uint32(d))
		}
		nox_xxx_scriptCallByEventBlock_502490(v2, p2, p1, 20)
		stU32(v2, 24, 1)
	}
}

//export sub_4EACA0
func sub_4EACA0(a1, a2 C.int) {
	p1 := intPtr(a1)
	v3 := ldPtr(p1, 700)
	if a2 != 0 {
		p2 := intPtr(a2)
		if int8(ldU8(p2, 8)) >= 0 {
			C.nox_xxx_netSendPointFx_522FF0(C.char(138-256), (*C.float2)(unsafe.Add(p2, 56)))
			nox_xxx_aud_501960(147, (*nox_object_t)(p2), 0, 0)
			*(*float32)(unsafe.Add(p2, 164)) = float32(int32(ldU32(v3, 0)))
			*(*float32)(unsafe.Add(p2, 168)) = float32(int32(ldU32(v3, 4)))
			nox_xxx_teleportToMB_4E7190((*C.uint8_t)(p2), (*C.float)(unsafe.Add(p2, 164)))
			C.nox_xxx_netSendPointFx_522FF0(C.char(137-256), (*C.float2)(unsafe.Add(p2, 56)))
			nox_xxx_aud_501960(147, (*nox_object_t)(p2), 0, 0)
		}
	}
}

//export nox_xxx_collideTeleportWake_4EAE30
func nox_xxx_collideTeleportWake_4EAE30(a1, a2 C.int) {
	p1 := intPtr(a1)
	v2 := (*C.float)(ldPtr(p1, 700))
	if a2 != 0 {
		p2 := intPtr(a2)
		if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 14) == 0 {
			v3 := ldPtr(p1, 508)
			if !nox_common_gameFlags_check_40A5C0(4096) || v3 == nil || ldU8(v3, 8)&4 != 0 {
				if ldU32(p2, 8)&0x3001016 != 0 {
					if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 0) == 0 {
						C.nox_xxx_netSendPointFx_522FF0(C.char(138-256), (*C.float2)(unsafe.Add(p2, 56)))
					}
					nox_xxx_aud_501960(147, (*nox_object_t)(p2), 0, 0)
					nox_xxx_teleportToMB_4E7190((*C.uint8_t)(p2), v2)
					if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 0) == 0 {
						C.nox_xxx_netSendPointFx_522FF0(C.char(137-256), (*C.float2)(unsafe.Add(p2, 56)))
					}
					nox_xxx_aud_501960(147, (*nox_object_t)(p2), 0, 0)
				}
			}
		}
	}
}

//export nox_xxx_unitInitGold_4F04B0
func nox_xxx_unitInitGold_4F04B0(a1 C.int) C.int {
	result := a1
	p1 := intPtr(a1)
	v2 := ldPtr(p1, 692)
	if ldU32(v2, 0) == 0 {
		v4 := int32(0)
		v8 := float32(0.0)
		for v3 := nox_common_playerInfoGetFirst_416EA0(); v3 != nil; v3 = nox_common_playerInfoGetNext_416EE0(v3) {
			if v5 := ldPtr(unsafe.Pointer(v3), 2056); v5 != nil {
				v8 = float32(float64(v8) + float64(*(*float32)(unsafe.Add(v5, 28))))
			}
			v4++
		}
		v9 := float64(float32(float64(v8) / float64(v4)))
		d256 := math.Float64frombits(uint64(C.qword_581450_10256))
		d264 := *memmap.PtrFloat64(0x581450, 10264)
		d248 := *memmap.PtrFloat64(0x581450, 10248)
		v6 := int32(nox_common_randomInt_415FA0(int(int32(int64(v9*d256))), int(int32(int64(v9*d264))))) - int32(int64(v9*d248))
		result = C.int(nox_common_randomInt_415FA0(15, 30))
		stU32(v2, 0, uint32(int32(result)+v6))
	}
	return result
}

//export sub_4FB050
func sub_4FB050(a1, a2 C.int, a3 *C.int) C.int {
	result := sub_4FB000(a1, a2)
	if result != 0 {
		v4 := C.float(float64(nox_xxx_gamedataGetFloat_419D40(internCStr("FieldGuideDamageBonus")))*float64(*a3) + 0.5)
		result = C.int(nox_float2int(v4))
		*a3 = result
	}
	return result
}

//export sub_4FC960
func sub_4FC960(a1 C.int, a2 C.char) C.int {
	p1 := intPtr(a1)
	res := nox_xxx_getFirstPlayerUnit_4DA7C0()
	for i := res; res != nil; i = res {
		pi := unsafe.Pointer(i)
		if pi != p1 {
			v5 := int32(ldU32(pi, 36))
			v4 := int32(nox_xxx_spellGetPhoneme_4FE1C0(C.int(int32(ldU32(p1, 36))), a2))
			nox_xxx_aud_501960(v4, (*nox_object_t)(p1), 2, v5)
		}
		res = nox_xxx_getNextPlayerUnit_4DA7F0(i)
	}
	return C.int(uintptr(unsafe.Pointer(res)))
}

//export sub_4FEA70
func sub_4FEA70(a1 C.int, a2 *C.float2) C.int {
	p1 := intPtr(a1)
	p2 := unsafe.Pointer(a2)
	v2 := float64(*(*float32)(p2)) - float64(*(*float32)(unsafe.Add(p1, 56)))
	if v2 < 0.0 {
		v2 = -v2
	}
	v5 := float32(v2)
	v3 := float64(*(*float32)(unsafe.Add(p2, 4))) - float64(*(*float32)(unsafe.Add(p1, 60)))
	if v3 < 0.0 {
		v3 = -v3
	}
	return C.int(bool2int(v5 >= 5.0 || v3 >= 5.0))
}

//export sub_57C790
func sub_57C790(a1 *C.float4, a2, a3 *C.float2, a4 C.float) {
	p1 := unsafe.Pointer(a1)
	p2 := unsafe.Pointer(a2)
	p3 := unsafe.Pointer(a3)
	f0 := *(*float32)(p1)
	f4 := *(*float32)(unsafe.Add(p1, 4))
	f8 := *(*float32)(unsafe.Add(p1, 8))
	fC := *(*float32)(unsafe.Add(p1, 12))
	p20 := *(*float32)(p2)
	p24 := *(*float32)(unsafe.Add(p2, 4))

	v8 := float32(float64(f8) - float64(f0))
	v4 := float64(fC) - float64(f4)
	v9 := float32(v4)
	v5 := v4*(float64(p24)-float64(f4)) + float64(v8)*(float64(p20)-float64(f0))
	v6 := float64(a4) * float64(a4)
	v10 := float32(v5 * float64(v8) / v6)
	out0 := float32(float64(v10) + float64(f0))
	out4 := float32(v5*float64(v9)/v6 + float64(f4))

	var v12, v13 float32
	if f0 >= f8 {
		v12 = f0
		v13 = f8
	} else {
		v13 = f0
		v12 = f8
	}
	var v7 float64
	var v11 float32
	if f4 >= fC {
		v7 = float64(fC)
		v11 = f4
	} else {
		v7 = float64(f4)
		v11 = fC
	}
	if out0 >= v13 {
		if out0 > v12 {
			out0 = v12
		}
	} else {
		out0 = v13
	}
	if v7 <= float64(out4) {
		if out4 > v11 {
			out4 = v11
		}
	} else {
		out4 = float32(v7)
	}
	*(*float32)(p3) = out0
	*(*float32)(unsafe.Add(p3, 4)) = out4
}

//export nox_xxx_mathPointOnTheLine_57C8A0
func nox_xxx_mathPointOnTheLine_57C8A0(a1 *C.float4, a2, a3 *C.float2) C.int {
	p1 := unsafe.Pointer(a1)
	p2 := unsafe.Pointer(a2)
	p3 := unsafe.Pointer(a3)
	f0 := *(*float32)(p1)
	f4 := *(*float32)(unsafe.Add(p1, 4))
	f8 := *(*float32)(unsafe.Add(p1, 8))
	fC := *(*float32)(unsafe.Add(p1, 12))
	p20 := *(*float32)(p2)
	p24 := *(*float32)(unsafe.Add(p2, 4))

	v5 := float64(f8) - float64(f0)
	v6 := float64(fC) - float64(f4)
	v12 := float32(v6)
	v10 := float32(v6*float64(v12) + v5*v5)
	v7 := (float64(p24)-float64(f4))*float64(v12) + (float64(p20)-float64(f0))*v5
	v14 := float32(v7)
	v13 := float32(float64(v14) * float64(v12) / float64(v10))
	out0 := float32(v5*v7/float64(v10) + float64(f0))
	v15 := float32(float64(v13) + float64(f4))
	*(*float32)(p3) = out0
	*(*float32)(unsafe.Add(p3, 4)) = v15

	var v8 float64
	var v16 float32
	if f0 >= f8 {
		v8 = float64(f8)
		v16 = f0
	} else {
		v8 = float64(f0)
		v16 = f8
	}
	var v11, v17 float32
	if f4 >= fC {
		v11 = f4
		v17 = fC
	} else {
		v17 = f4
		v11 = fC
	}
	return C.int(bool2int(v8 <= float64(out0) && out0 <= v16 && v15 >= v17 && v15 <= v11))
}
