package legacy

/*
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"

extern uint32_t nox_xxx_lightningOwner_5d4594_2487900;
extern uint32_t nox_xxx_lightningTargetArrayIndex_5d4594_2487904;
extern uint32_t nox_xxx_lightningTarget_5d4594_2487908;
extern uint32_t nox_xxx_lightningClosestTargetDistance_5d4594_2487912;

static inline void g327_units_in_circle_trap(float2* pos, float r, int owner) {
	nox_xxx_unitsGetInCircle_517F90(pos, r, (void*)nox_xxx_lightningSpellTrapEffect_530020, (void*)(uintptr_t)owner);
}

static inline void g327_units_in_circle_can(float2* pos, float r, int src) {
	nox_xxx_unitsGetInCircle_517F90(pos, r, (void*)nox_xxx_lightningCanAttackCheck_52FF10, (void*)(uintptr_t)src);
}

static inline void g327_call_damage(uint32_t target, uint32_t src, uint32_t a3, int dmg, int dtype) {
	nox_object_t* obj = (nox_object_t*)(uintptr_t)target;
	obj->func_damage(obj, (nox_object_t*)(uintptr_t)src, (int)a3, dmg, dtype);
}
*/
import "C"
import (
	"math"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_onFrameLightning_52F8A0
func nox_xxx_onFrameLightning_52F8A0(a1 C.float) C.int {
	source := uintptr(math.Float32bits(float32(a1)))
	pSrc := unsafe.Pointer(source)
	s := GetServer().S()

	v2 := uintptr(ldU32(pSrc, 16))
	if v2 != 0 {
		if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(v2)), 8) != 0 {
			return 1
		}
	} else if ldU32(pSrc, 20) == 0 {
		return 1
	}

	lightningRange := float32(s.Balance.Float("LightningRange"))
	if ldU32(pSrc, 20) != 0 {
		*memmap.PtrUint32(0x5D4594, 2487820) = ldU32(pSrc, 28)
		*memmap.PtrUint32(0x5D4594, 2487824) = ldU32(pSrc, 32)
		C.g327_units_in_circle_trap((*C.float2)(unsafe.Pointer(&(*server.DurSpell)(pSrc).Pos)), C.float(lightningRange), C.int(ldU32(pSrc, 16)))
		return 1
	}
	if ldU8(unsafe.Pointer(uintptr(ldU32(pSrc, 16))), 8)&4 != 0 &&
		C.nox_xxx_unitGetOldMana_4EEC80(C.int(ldU32(pSrc, 16))) == 0 {
		return 1
	}
	if s.Frame()-ldU32(pSrc, 60) > 2 &&
		C.sub_4E6BD0(C.int(ldU32(pSrc, 16))) != 0 {
		return 1
	}
	v4 := uintptr(ldU32(pSrc, 16))
	if ldU8(unsafe.Pointer(v4), 8)&2 != 0 &&
		C.sub_4FEA70(C.int(v4), (*C.float2)(unsafe.Pointer(&(*server.DurSpell)(pSrc).Pos))) != 0 {
		return 1
	}
	for v5 := uintptr(ldU32(pSrc, 104)); v5 != 0; {
		v6 := uintptr(ldU32(unsafe.Pointer(v5), 116))
		C.sub_4FE980(unsafe.Pointer(v5))
		v5 = v6
	}

	v7 := ldU32(pSrc, 8)
	stU32(pSrc, 104, ldU32(pSrc, 108))
	stU32(pSrc, 108, 0)
	C.nox_xxx_lightningTarget_5d4594_2487908 = 0
	C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904 = 0
	owner := ldU32(pSrc, 16)
	*memmap.PtrUint32(0x5D4594, 2487844) = 0
	spellLevel := int32(memmap.Uint32(0x587000, uintptr(260380+4*v7)))
	*memmap.PtrUint32(0x5D4594, 2487848) = 0
	C.nox_xxx_lightningOwner_5d4594_2487900 = C.uint32_t(owner)
	*memmap.PtrUint32(0x5D4594, 2487852) = 0
	*memmap.PtrUint32(0x5D4594, 2487856) = 0
	*memmap.PtrUint32(0x5D4594, 2487860) = 0

	var target uint32
	v10 := uintptr(ldU32(pSrc, 16))
	needSearch := true
	if ldU8(unsafe.Pointer(v10), 8)&4 != 0 {
		v11 := uintptr(ldU32(unsafe.Pointer(v10), 748))
		v12 := ldU32(unsafe.Pointer(v11), 288)
		if v12 != 0 {
			if C.nox_xxx_unitIsEnemyTo_5330C0((*C.nox_object_t)(unsafe.Pointer(v10)), (*C.nox_object_t)(unsafe.Pointer(uintptr(v12)))) != 0 &&
				float32(C.nox_xxx_calcDistance_4E6C00((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(pSrc, 16)))), (*C.nox_object_t)(unsafe.Pointer(uintptr(v12))))) <= lightningRange {
				target = v12
				C.nox_xxx_lightningTarget_5d4594_2487908 = C.uint32_t(v12)
			} else {
				target = uint32(C.nox_xxx_lightningTarget_5d4594_2487908)
			}
			if target != 0 {
				needSearch = false
			}
		}
	}
	if needSearch {
		C.nox_xxx_lightningClosestTargetDistance_5d4594_2487912 = C.uint32_t(math.Float32bits(lightningRange * lightningRange))
		C.g327_units_in_circle_can((*C.float2)(unsafe.Pointer(&(*server.DurSpell)(pSrc).Pos)), C.float(lightningRange), C.int(ldU32(pSrc, 16)))
		target = uint32(C.nox_xxx_lightningTarget_5d4594_2487908)
		if target == 0 {
			for i := uintptr(ldU32(pSrc, 104)); i != 0; i = uintptr(ldU32(unsafe.Pointer(i), 116)) {
				if t48 := ldU32(unsafe.Pointer(i), 48); t48 != 0 {
					C.nox_xxx_netStopRaySpell_4FEF90(unsafe.Pointer(i), (*C.nox_object_t)(unsafe.Pointer(uintptr(t48))))
				}
			}
			for v33 := uintptr(ldU32(pSrc, 104)); v33 != 0; {
				v34 := uintptr(ldU32(unsafe.Pointer(v33), 116))
				C.sub_4FE980(unsafe.Pointer(v33))
				v33 = v34
			}
			stU32(pSrc, 104, 0)
			return 0
		}
	}

	idx := uint32(C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904)
	*memmap.PtrUint32(0x5D4594, uintptr(2487844+4*idx)) = target
	C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904 = C.uint32_t(idx + 1)

	if spellLevel > 1 {
		C.nox_xxx_lightningTarget_5d4594_2487908 = 0
		C.nox_xxx_lightningClosestTargetDistance_5d4594_2487912 = C.uint32_t(math.Float32bits(lightningRange * lightningRange))
		range1 := float32(float64(lightningRange) * 0.94999999)
		t0 := memmap.Uint32(0x5D4594, 2487844)
		C.g327_units_in_circle_can((*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(uintptr(t0))).PosVec)), C.float(range1), C.int(t0))
		if C.nox_xxx_lightningTarget_5d4594_2487908 != 0 {
			v15 := uint32(C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904)
			*memmap.PtrUint32(0x5D4594, uintptr(2487844+4*v15)) = uint32(C.nox_xxx_lightningTarget_5d4594_2487908)
			C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904 = C.uint32_t(v15 + 1)
		}
	}

	if spellLevel > 2 {
		C.nox_xxx_lightningTarget_5d4594_2487908 = 0
		C.nox_xxx_lightningClosestTargetDistance_5d4594_2487912 = C.uint32_t(math.Float32bits(lightningRange * lightningRange))
		range2 := float32(float64(lightningRange) * 0.89999998)
		t0 := memmap.Uint32(0x5D4594, 2487844)
		C.g327_units_in_circle_can((*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(uintptr(t0))).PosVec)), C.float(range2), C.int(t0))
		if C.nox_xxx_lightningTarget_5d4594_2487908 != 0 {
			v16 := uint32(C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904)
			*memmap.PtrUint32(0x5D4594, uintptr(2487844+4*v16)) = uint32(C.nox_xxx_lightningTarget_5d4594_2487908)
			C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904 = C.uint32_t(v16 + 1)
		}
	}

	if t1 := memmap.Uint32(0x5D4594, 2487848); t1 != 0 && spellLevel > 3 {
		C.nox_xxx_lightningTarget_5d4594_2487908 = 0
		C.nox_xxx_lightningClosestTargetDistance_5d4594_2487912 = C.uint32_t(math.Float32bits(lightningRange * lightningRange))
		range3 := float32(float64(lightningRange) * 0.85000002)
		C.g327_units_in_circle_can((*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(uintptr(t1))).PosVec)), C.float(range3), C.int(t1))
		if C.nox_xxx_lightningTarget_5d4594_2487908 != 0 {
			v17 := uint32(C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904)
			*memmap.PtrUint32(0x5D4594, uintptr(2487844+4*v17)) = uint32(C.nox_xxx_lightningTarget_5d4594_2487908)
			C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904 = C.uint32_t(v17 + 1)
		}
	}

	if t2 := memmap.Uint32(0x5D4594, 2487852); t2 != 0 && spellLevel > 4 {
		C.nox_xxx_lightningTarget_5d4594_2487908 = 0
		C.nox_xxx_lightningClosestTargetDistance_5d4594_2487912 = C.uint32_t(math.Float32bits(lightningRange * lightningRange))
		range4 := float32(float64(lightningRange) * 0.80000001)
		C.g327_units_in_circle_can((*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(uintptr(t2))).PosVec)), C.float(range4), C.int(t2))
		if C.nox_xxx_lightningTarget_5d4594_2487908 != 0 {
			v18 := uint32(C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904)
			*memmap.PtrUint32(0x5D4594, uintptr(2487844+4*v18)) = uint32(C.nox_xxx_lightningTarget_5d4594_2487908)
			C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904 = C.uint32_t(v18 + 1)
		}
	}

	nox_xxx_lightningSpellDuration_52FFD0(pSrc, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(pSrc, 16)))), (*C.nox_object_t)(unsafe.Pointer(uintptr(memmap.Uint32(0x5D4594, 2487844)))))

	if spellLevel > 1 {
		if t1 := memmap.Uint32(0x5D4594, 2487848); t1 != 0 {
			nox_xxx_lightningSpellDuration_52FFD0(pSrc, (*C.nox_object_t)(unsafe.Pointer(uintptr(memmap.Uint32(0x5D4594, 2487844)))), (*C.nox_object_t)(unsafe.Pointer(uintptr(t1))))
		}
	}

	secondBounceTarget := memmap.Uint32(0x5D4594, 2487852)
	if spellLevel > 2 && secondBounceTarget != 0 {
		nox_xxx_lightningSpellDuration_52FFD0(pSrc, (*C.nox_object_t)(unsafe.Pointer(uintptr(memmap.Uint32(0x5D4594, 2487844)))), (*C.nox_object_t)(unsafe.Pointer(uintptr(secondBounceTarget))))
		secondBounceTarget = memmap.Uint32(0x5D4594, 2487852)
	}

	if spellLevel > 3 {
		if t3 := memmap.Uint32(0x5D4594, 2487856); t3 != 0 {
			if t1 := memmap.Uint32(0x5D4594, 2487848); t1 != 0 {
				nox_xxx_lightningSpellDuration_52FFD0(pSrc, (*C.nox_object_t)(unsafe.Pointer(uintptr(t1))), (*C.nox_object_t)(unsafe.Pointer(uintptr(t3))))
				secondBounceTarget = memmap.Uint32(0x5D4594, 2487852)
			} else if secondBounceTarget != 0 {
				nox_xxx_lightningSpellDuration_52FFD0(pSrc, (*C.nox_object_t)(unsafe.Pointer(uintptr(secondBounceTarget))), (*C.nox_object_t)(unsafe.Pointer(uintptr(t3))))
				secondBounceTarget = memmap.Uint32(0x5D4594, 2487852)
			}
		}
	}

	if spellLevel > 4 {
		if t4 := memmap.Uint32(0x5D4594, 2487860); t4 != 0 {
			if secondBounceTarget == 0 {
				secondBounceTarget = memmap.Uint32(0x5D4594, 2487848)
			}
			if secondBounceTarget != 0 {
				nox_xxx_lightningSpellDuration_52FFD0(pSrc, (*C.nox_object_t)(unsafe.Pointer(uintptr(secondBounceTarget))), (*C.nox_object_t)(unsafe.Pointer(uintptr(t4))))
			}
		}
	}

	if memmap.Uint32(0x5D4594, 2487844) == 0 {
		return 0
	}

	damage := float32(s.Balance.Float("LightningDamage")) + ldF32(pSrc, 76)
	v20 := int32(damage)
	stF32(pSrc, 76, float32(float64(damage)-float64(v20)))

	v21 := uintptr(ldU32(pSrc, 108))
	j := uintptr(ldU32(pSrc, 104))
	for ; v21 != 0; v21 = uintptr(ldU32(unsafe.Pointer(v21), 29*4)) {
		if j != 0 {
			v23 := ldU32(unsafe.Pointer(j), 12*4)
			if ldU32(unsafe.Pointer(v21), 12*4) != v23 || ldU32(unsafe.Pointer(v21), 4*4) != ldU32(unsafe.Pointer(j), 4*4) {
				if v23 != 0 {
					C.nox_xxx_netStopRaySpell_4FEF90(unsafe.Pointer(j), (*C.nox_object_t)(unsafe.Pointer(uintptr(v23))))
				}
				C.nox_xxx_netStartDurationRaySpell_4FF130(C.int(v21))
			}
			j = uintptr(ldU32(unsafe.Pointer(j), 29*4))
		} else {
			C.nox_xxx_netStartDurationRaySpell_4FF130(C.int(v21))
		}
		if v20 > 0 {
			C.g327_call_damage(C.uint32_t(ldU32(unsafe.Pointer(v21), 12*4)), C.uint32_t(ldU32(pSrc, 16)), 0, C.int(v20), 17)
		}
		v24 := uintptr(ldU32(unsafe.Pointer(v21), 12*4))
		if ldU32(unsafe.Pointer(v24), 16)&0x8020 != 0 {
			C.nox_xxx_netSendPointFx_522FF0(C.char(-127), (*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(v24)).PosVec)))
		}
	}
	for ; j != 0; j = uintptr(ldU32(unsafe.Pointer(j), 29*4)) {
		if j12 := ldU32(unsafe.Pointer(j), 12*4); j12 != 0 {
			C.nox_xxx_netStopRaySpell_4FEF90(unsafe.Pointer(j), (*C.nox_object_t)(unsafe.Pointer(uintptr(j12))))
		}
	}

	v25 := uintptr(ldU32(pSrc, 16))
	if ldU8(unsafe.Pointer(v25), 8)&4 != 0 {
		v26 := uintptr(ldU32(pSrc, 72))
		if v26 != 0 {
			v27 := uintptr(ldU32(unsafe.Pointer(v26), 736))
			v28 := ldU8(unsafe.Pointer(v27), 108)
			if v28 == 0 {
				return 1
			}
			v29 := v28 - 1
			stU8(unsafe.Pointer(v27), 108, v29)
			stU32(unsafe.Pointer(v27), 112, uint32(100*int32(v29)/int32(ldU8(unsafe.Pointer(v27), 109))))
			v30 := uintptr(ldU32(pSrc, 16))
			if v30 != 0 && ldU8(unsafe.Pointer(v30), 8)&4 != 0 {
				v31 := uintptr(ldU32(unsafe.Pointer(v30), 748))
				C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(unsafe.Pointer(v30)), 22)
				plIdx := ldU8(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v31), 276))), 2064)
				C.nox_xxx_netReportCharges_4D82B0(C.int(plIdx), (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(pSrc, 72)))), C.char(ldU8(unsafe.Pointer(v27), 108)), C.char(ldU8(unsafe.Pointer(v27), 109)))
			}
			if ldU8(unsafe.Pointer(v27), 108) == 0 {
				return 1
			}
		} else {
			C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(unsafe.Pointer(v25)), 10)
			C.nox_xxx_playerManaSub_4EEBF0(C.int(ldU32(pSrc, 16)), 1)
			if C.nox_xxx_unitGetOldMana_4EEC80(C.int(ldU32(pSrc, 16))) == 0 {
				return 1
			}
		}
	}

	if s.Frame()%(s.TickRate()/3) == 0 {
		nox_xxx_aud_501960(78, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(pSrc, 16)))), 0, 0)
		nox_xxx_aud_501960(78, (*C.nox_object_t)(unsafe.Pointer(uintptr(memmap.Uint32(0x5D4594, 2487844)))), 0, 0)
	}

	lightningSearchTime := float32(s.Balance.Float("LightningSearchTime"))
	stU32(pSrc, 68, s.Frame()+uint32(int32(lightningSearchTime)))
	return 0
}

//export nox_xxx_lightningCanAttackCheck_52FF10
func nox_xxx_lightningCanAttackCheck_52FF10(target, source C.int) {
	t := uintptr(uint32(target))
	src := uintptr(uint32(source))
	pt := unsafe.Pointer(t)
	ps := unsafe.Pointer(src)

	if ldU32(pt, 8)&0x20006 == 0 {
		return
	}
	owner := uint32(C.nox_xxx_lightningOwner_5d4594_2487900)
	if owner != 0 {
		if C.nox_xxx_unitIsEnemyTo_5330C0((*C.nox_object_t)(unsafe.Pointer(uintptr(owner))), (*C.nox_object_t)(pt)) == 0 {
			return
		}
		owner = uint32(C.nox_xxx_lightningOwner_5d4594_2487900)
	}
	if ldU8(pt, 8)&2 != 0 && ldU32(pt, 12)&0x8000 != 0 {
		return
	}
	if ldU32(pt, 16)&0x8020 != 0 || uint32(t) == uint32(src) || uint32(t) == owner {
		return
	}
	cnt := int32(C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904)
	for i := int32(0); i < cnt; i++ {
		if memmap.Uint32(0x5D4594, uintptr(2487844+4*i)) == uint32(t) {
			return
		}
	}
	if C.nox_xxx_unitCanInteractWith_5370E0((*C.nox_object_t)(ps), (*C.nox_object_t)(pt), 0) != 0 {
		dx := float64(ldF32(pt, 56)) - float64(ldF32(ps, 56))
		dy := float64(ldF32(pt, 60)) - float64(ldF32(ps, 60))
		dist := dy*dy + dx*dx
		closest := math.Float32frombits(uint32(C.nox_xxx_lightningClosestTargetDistance_5d4594_2487912))
		if dist < float64(closest) {
			C.nox_xxx_lightningClosestTargetDistance_5d4594_2487912 = C.uint32_t(math.Float32bits(float32(dist)))
			C.nox_xxx_lightningTarget_5d4594_2487908 = C.uint32_t(t)
		}
	}
}

//export nox_xxx_lightningSpellTrapEffect_530020
func nox_xxx_lightningSpellTrapEffect_530020(a1, a2 C.int) {
	if a1 == a2 {
		return
	}
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	v2 := ldU32(p1, 8)
	if v2&6 == 0 {
		return
	}
	if ldU32(p1, 16)&0x8020 != 0 {
		return
	}
	if v2&2 != 0 && ldU32(p1, 12)&0x8000 != 0 {
		return
	}
	if a2 != 0 && C.nox_xxx_unitIsEnemyTo_5330C0((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a2)))), (*C.nox_object_t)(p1)) == 0 {
		return
	}
	var v9 C.float4
	v9.field_0 = C.float(memmap.Float32(0x5D4594, 2487820))
	v9.field_4 = C.float(memmap.Float32(0x5D4594, 2487824))
	v9.field_8 = C.float(ldF32(p1, 56))
	v9.field_C = C.float(ldF32(p1, 60))
	if C.nox_xxx_mapTraceRay_535250(&v9, nil, nil, 9) != 0 {
		dmg := int32(float32(GetServer().S().Balance.Float("LightningGlyphDamage")))
		C.g327_call_damage(C.uint32_t(a1), 0, 0, C.int(dmg), 17)
		C.nox_xxx_netSendPointFx_522FF0(C.char(-127), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
		aud := nox_xxx_spellGetAud44_424800(43, 0)
		nox_xxx_aud_501960(int32(aud), (*C.nox_object_t)(p1), 0, 0)
	}
}

//export nox_xxx_spellTagCreature_530160
func nox_xxx_spellTagCreature_530160(a1 *C.uint32_t) C.int {
	p := unsafe.Pointer(a1)
	v1 := uintptr(ldU32(p, 16))
	if v1 == 0 {
		return 1
	}
	p1 := unsafe.Pointer(v1)
	v2 := uintptr(ldU32(p1, 748))
	if ldU32(p1, 16)&0x8020 != 0 {
		return 1
	}
	if ldU8(p1, 8)&4 == 0 {
		return 1
	}
	v3 := uintptr(ldU32(p, 48))
	if v3 == 0 || ldU32(unsafe.Pointer(v3), 16)&0x8020 != 0 {
		return 1
	}
	s := GetServer().S()
	v9 := float32(s.Balance.Float("TagDurationPerLevel"))
	stU32(p, 68, s.Frame()+ldU32(p, 8)*uint32(int32(v9)))
	plIdx := int32(ldU8(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v2), 276))), 2064))
	nox_xxx_netMarkMinimapObject_417190(int(plIdx), (*nox_object_t)(unsafe.Pointer(v3)), 1)

	var v10 [7]byte
	v10[0] = byte(0xD2) // -46
	v5 := uint16(nox_xxx_netGetUnitCodeServ_578AC0((*nox_object_t)(unsafe.Pointer(v3))))
	v10[1] = byte(v5)
	v10[2] = byte(v5 >> 8)
	v7 := ldU16(unsafe.Pointer(v3), 4)
	v10[3] = byte(v7)
	v10[4] = byte(v7 >> 8)
	v10[5] = 1
	v10[6] = 1
	C.nox_xxx_netSendPacket0_4E5420(C.int(plIdx), unsafe.Pointer(&v10[0]), 7, 0, 1)
	return 0
}

//export nox_xxx_spellBlink2_530310
func nox_xxx_spellBlink2_530310(a1 *C.uint32_t) C.int {
	p := unsafe.Pointer(a1)
	if noxflags.HasGame(noxflags.GameFlag(4096)) && ldU32(p, 20) == 1 {
		return 1
	}
	s := GetServer().S()
	if noxflags.HasGame(noxflags.GameFlag(2048)) {
		v2 := float32(s.Balance.FloatInd("TeleportDelay", int(ldU32(p, 8))-1))
		stU32(p, 68, s.Frame()+uint32(int32(v2)))
	} else {
		stU32(p, 68, s.Frame()+1)
	}
	return 0
}
