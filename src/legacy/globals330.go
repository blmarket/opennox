package legacy

/*
#include "defs.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"

extern uint32_t dword_587000_261388;
extern uint32_t dword_5d4594_2487948;

static inline void g330_units_in_circle_532040(float2* pos, float r, int ud) {
	nox_xxx_unitsGetInCircle_517F90(pos, r, (void*)sub_532040, (void*)(uintptr_t)ud);
}

static inline void g330_units_in_rect_532390(float4* rect, int unit) {
	nox_xxx_getUnitsInRect_517C10(rect, (void*)sub_532390, (void*)(uintptr_t)unit);
}

static inline int g330_call_melee_cb(void* fn, int a1) {
	return ((int (*)(int))fn)(a1);
}

static inline void g330_ai_debug_friend(int frame, const char* name, int id) {
	nox_ai_debug_printf_5341A0("%d: %s(#%d) Tried to MELEE_ATTACK but friend in the way\n", frame, name, id);
}

static inline void g330_ai_debug_cannot(int frame, const char* name, int id) {
	nox_ai_debug_printf_5341A0("%d: %s(#%d) Tried to MELEE_ATTACK but cannot\n", frame, name, id);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func g330PushAction(a1 C.int, act int) unsafe.Pointer {
	return nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(unsafe.Pointer(uintptr(uint32(a1)))), act, nil, 0)
}

//export nox_xxx_TODOsomeCallingMeleeAttack_531B40
func nox_xxx_TODOsomeCallingMeleeAttack_531B40(a1, a2 C.int) *C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	v2 := uintptr(ldU32(p1, 748))
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(p1), 29) == 0 {
		if r := nox_xxx_mobCastRelated2_540D90(a1, a2); r != 0 {
			return (*C.int)(unsafe.Pointer(uintptr(uint32(r))))
		}
	}
	if nox_xxx_monsterCanShoot_534280(a1) != 0 {
		v4 := nox_xxx_monsterCanMelee_534220(a1)
		if v4 != 0 && float64(C.nox_xxx_calcDistance_4E6C00((*C.nox_object_t)(p1), (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a2)))))) <
			float64(ldF32(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v2), 484))), 212))*0.5 {
			return nox_xxx_monsterAction_531C60(a1, a2)
		}
		return sub_531D50(a1, a2)
	}
	if nox_xxx_monsterCanMelee_534220(a1) != 0 {
		return nox_xxx_monsterAction_531C60(a1, a2)
	}
	if r := nox_xxx_monsterCanCast_534300((*C.nox_object_t)(p1)); r != 0 {
		return (*C.int)(unsafe.Pointer(uintptr(uint32(r))))
	}
	return sub_531C10(a1, a2)
}

//export nox_xxx_monsterAction_531C60
func nox_xxx_monsterAction_531C60(a1, a2 C.int) *C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	v2 := uintptr(ldU32(p1, 748))
	if v3 := g330PushAction(a1, 60); v3 != nil {
		stU32(v3, 4, uint32(a2))
	}
	if v4 := g330PushAction(a1, 42); v4 != nil {
		stU32(v4, 4, uint32(a2))
	}
	if nox_xxx_monsterCanShoot_534280(a1) != 0 {
		if v5 := g330PushAction(a1, 50); v5 != nil {
			v6 := float64(ldF32(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v2), 484))), 212)) * 0.60000002
			stU32(v5, 12, uint32(a2))
			stF32(v5, 4, float32(v6))
		}
	}
	if v7 := g330PushAction(a1, 45); v7 != nil {
		stU32(v7, 4, uint32(a2))
	}
	g330PushAction(a1, 16)
	if v8 := g330PushAction(a1, 26); v8 != nil {
		stU32(v8, 4, uint32(a2))
	}
	if v9 := g330PushAction(a1, 49); v9 != nil {
		v10 := ldU32(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v2), 484))), 112)
		stU32(v9, 12, uint32(a2))
		stU32(v9, 4, v10)
	}
	if ldU8(p1, 12)&0x10 != 0 {
		g330PushAction(a1, 65)
		g330PushAction(a1, 40)
	}
	res := g330PushAction(a1, 7)
	if res != nil {
		stU32(res, 4, ldU32(p2, 56))
		stU32(res, 8, ldU32(p2, 60))
		stU32(res, 12, uint32(a2))
	}
	return (*C.int)(res)
}

//export nox_xxx_mobActionFightStart_531E20
func nox_xxx_mobActionFightStart_531E20(a1 C.uint32_t) C.int {
	p1 := unsafe.Pointer(uintptr(a1))
	v1 := unsafe.Pointer(uintptr(ldU32(p1, 748)))
	if v2 := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(p1)); v2 != nil {
		nox_xxx_aud_501960(int32(ldU32(v2, 20)), (*C.nox_object_t)(p1), 0, 0)
	}
	nox_xxx_scriptCallByEventBlock_502490(unsafe.Add(v1, 310*4), unsafe.Pointer(uintptr(ldU32(v1, 299*4))), p1, 13)
	stU32(v1, 360*4, ldU32(v1, 360*4)|0x100)
	nox_xxx_frameCounterSetCopy_5281E0()
	C.nox_xxx_unitUpdateSightMB_5281F0((*C.nox_object_t)(p1))
	return sub_534750(C.int(a1))
}

//export nox_xxx_mobActionFight_531EC0
func nox_xxx_mobActionFight_531EC0(a1 C.int) C.char {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	v1 := uintptr(ldU32(p1, 748))
	top := int(int8(ldU8(unsafe.Pointer(v1), 544)))
	v2 := unsafe.Pointer(v1 + uintptr(24*(top+23)))
	if s.Frame()-ldU32(v2, 12) > 10*s.TickRate() {
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
	}
	if enemy := ldU32(unsafe.Pointer(v1), 1196); enemy != 0 {
		stU32(v2, 12, s.Frame())
		if nox_xxx_checkIsKillable_528190((*C.nox_object_t)(unsafe.Pointer(uintptr(enemy)))) != 0 {
			if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(p1), 29) == 0 {
				if r := nox_xxx_monsterBuffSelf_540B90(a1); r != 0 {
					return C.char(r)
				}
				if r := nox_xxx_monsterCastOffensive_540F20(a1, C.int(ldU32(unsafe.Pointer(v1), 1196))); r != 0 {
					return C.char(r)
				}
			}
			return C.char(uintptr(unsafe.Pointer(nox_xxx_TODOsomeCallingMeleeAttack_531B40(a1, C.int(ldU32(unsafe.Pointer(v1), 1196))))))
		}
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
	}
	if sub_534710(a1) != 0 {
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
	}
	*memmap.PtrUint32(0x5D4594, 2487944) = 0
	C.g330_units_in_circle_532040((*C.float2)(unsafe.Add(v2, 4)), 30.0, C.int(v1))
	if memmap.Uint32(0x5D4594, 2487944) != 0 {
		nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))
		v3 := ldU32(unsafe.Pointer(v1), 1200)
		if ldU32(unsafe.Pointer(v1), 392) == v3 {
			stU32(unsafe.Pointer(v1), 388, 0)
		}
		return C.char(v3)
	}
	v5 := float64(ldF32(v2, 4)) - float64(ldF32(p1, 56))
	v6 := float64(ldF32(v2, 8)) - float64(ldF32(p1, 60))
	if v6*v6+v5*v5 < 64.0 {
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
	}
	g330PushAction(a1, 56)
	v3 := g330PushAction(a1, 7)
	if v3 != nil {
		stU32(v3, 4, ldU32(v2, 4))
		stU32(v3, 8, ldU32(v2, 8))
		stU32(v3, 12, 0)
	}
	return C.char(uintptr(v3))
}

//export nox_xxx_mobActionMelee1_532130
func nox_xxx_mobActionMelee1_532130(a1 C.int) *C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	v1 := unsafe.Pointer(uintptr(ldU32(p1, 748)))
	if int32(s.Frame()) < int32(ldU32(v1, 512)) {
		if v2 := g330PushAction(a1, 50); v2 != nil {
			r := float64(ldF32(unsafe.Pointer(uintptr(ldU32(v1, 484))), 112)) * 1.2
			stF32(v2, 4, float32(r))
			stU32(v2, 12, ldU32(v1, 1196))
		}
		res := g330PushAction(a1, 1)
		if res != nil {
			stU32(res, 4, ldU32(v1, 512))
		}
		return (*C.int)(res)
	}
	if ldU8(p1, 12)&0x10 != 0 {
		v4 := int32(nox_xxx_weaponGetStaminaByType_4F7E80(C.int(ldU32(v1, 2056))))
		cur := int32(ldU8(v1, 1128))
		if v4 > cur {
			stU8(v1, 1128, uint8(cur-v4))
		} else {
			stU8(v1, 1128, 0)
		}
	}
	rad := math.Float32frombits(uint32(C.dword_587000_261388))
	v14, freeV14 := alloc.New(C.float4{})
	defer freeV14()
	v14.field_0 = C.float(ldF32(p1, 56) - rad)
	v14.field_4 = C.float(ldF32(p1, 60) - rad)
	v14.field_8 = C.float(rad + ldF32(p1, 56))
	v14.field_C = C.float(rad + ldF32(p1, 60))
	C.dword_5d4594_2487948 = 0
	*memmap.PtrFloat32(0x5D4594, 2487952) = rad + 1.0
	C.g330_units_in_rect_532390(v14, a1)
	if C.dword_5d4594_2487948 != 0 &&
		C.nox_xxx_unitIsEnemyTo_5330C0((*C.nox_object_t)(p1), (*C.nox_object_t)(unsafe.Pointer(uintptr(C.dword_5d4594_2487948)))) == 0 &&
		ldU8(p1, 12)&0x10 != 0 {
		if v6 := uintptr(ldU32(v1, 2064)); v6 != 0 && (ldU32(unsafe.Pointer(v6), 12)>>8)&0x40 != 0 {
			v8 := nox_xxx_getUnitName_4E39D0((*nox_object_t)(p1))
			C.g330_ai_debug_friend(C.int(s.Frame()), v8, C.int(ldU32(p1, 36)))
			nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))
			if v9 := g330PushAction(a1, 27); v9 != nil {
				stU32(v9, 4, uint32(int32(int16(ldU16(p1, 124)))))
			}
			if v10 := g330PushAction(a1, 41); v10 != nil {
				stU32(v10, 4, s.Frame()+uint32(nox_common_randomInt_415FA0(int(s.TickRate()>>2), int(s.TickRate()>>1))))
			}
			res := g330PushAction(a1, 24)
			if res != nil {
				fp := unsafe.Pointer(uintptr(C.dword_5d4594_2487948))
				stU32(res, 4, ldU32(fp, 56))
				stU32(res, 8, ldU32(fp, 60))
				stU32(res, 12, 0)
			}
			return (*C.int)(res)
		}
	}
	sub_5341D0(a1)
	stU32(p1, 136, s.Frame())
	bin := unsafe.Pointer(uintptr(ldU32(v1, 484)))
	stU32(v1, 512, s.Frame()+uint32(nox_common_randomInt_415FA0(int(int32(ldU32(bin, 128))), int(int32(ldU32(bin, 132))))))
	res := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(p1))
	if res != nil {
		nox_xxx_aud_501960(int32(ldU32(res, 24)), (*C.nox_object_t)(p1), 0, 0)
	}
	return (*C.int)(res)
}

//export sub_532390
func sub_532390(a1, a2 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	if ldU8(p1, 8)&6 == 0 {
		return
	}
	if ldU32(p1, 16)&0x8000 != 0 {
		return
	}
	v4 := float64(ldF32(p1, 56)) - float64(ldF32(p2, 56))
	v5 := float64(ldF32(p1, 60)) - float64(ldF32(p2, 60))
	v8 := float32(v5)
	v9 := float32(math.Sqrt(v5*float64(v8)+v4*v4) + 0.000099999997)
	v7 := v4 / float64(v9)
	if float64(v9) < float64(memmap.Float32(0x5D4594, 2487952)) {
		off := uintptr(194136 + 8*int32(int16(ldU16(p2, 124))))
		vx := float64(memmap.Float32(0x587000, off))
		vy := float64(memmap.Float32(0x587000, off+4))
		if float64(v8)/float64(v9)*vy+v7*vx > 0.5 {
			C.dword_5d4594_2487948 = C.uint32_t(a1)
			*memmap.PtrFloat32(0x5D4594, 2487952) = v9
		}
	}
}

//export nox_xxx_mobActionMeleeAtt_532440
func nox_xxx_mobActionMeleeAtt_532440(a1 C.int) C.char {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	v1 := unsafe.Pointer(uintptr(ldU32(p1, 748)))
	if ldU8(p1, 12)&0x10 != 0 {
		if ldU32(v1, 1440)&0x20000 != 0 {
			nox_xxx_mobMorphToPlayer_4FAAF0((*C.uint32_t)(p1))
		}
		v2 := nox_xxx_playerAttack_538960((*C.nox_object_t)(p1))
		v3 := ldU32(v1, 1440)
		var ret C.char = C.char(v3)
		if v3&0x20000 != 0 {
			ret = nox_xxx_mobMorphFromPlayer_4FAAC0((*C.uint32_t)(p1))
		}
		if v2 == 0 {
			ret = C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
		}
		return ret
	}
	v4 := unsafe.Pointer(uintptr(ldU32(v1, 484)))
	v5 := unsafe.Pointer(uintptr(ldU32(v4, 236)))
	if v5 != nil {
		if uint32(ldU8(v1, 481)) == ldU32(v4, 108) && ldU8(v1, 482) == 0 {
			v7 := C.g330_call_melee_cb(v5, a1)
			if v8 := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(p1)); v8 != nil {
				if v7 != 0 {
					nox_xxx_aud_501960(int32(ldU32(v8, 32)), (*C.nox_object_t)(p1), 0, 0)
				} else {
					nox_xxx_aud_501960(int32(ldU32(v8, 36)), (*C.nox_object_t)(p1), 0, 0)
				}
			}
		}
		v3 := ldU8(v1, 483)
		if v3 != 0 {
			return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
		}
		return C.char(v3)
	}
	v6 := nox_xxx_getUnitName_4E39D0((*nox_object_t)(p1))
	C.g330_ai_debug_cannot(C.int(GetServer().S().Frame()), v6, C.int(ldU32(p1, 36)))
	return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
}

//export sub_532540
func sub_532540(a1 C.int) *C.uint32_t {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	v1 := unsafe.Pointer(uintptr(ldU32(p1, 748)))
	bin := unsafe.Pointer(uintptr(ldU32(v1, 121*4)))
	if s.Frame() >= ldU32(v1, 128*4) {
		sub_5341D0(a1)
		stU32(p1, 136, s.Frame())
		stU32(v1, 128*4, s.Frame()+uint32(nox_common_randomInt_415FA0(int(int32(ldU32(bin, 220))), int(int32(ldU32(bin, 224))))))
		res := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(p1))
		if res != nil {
			nox_xxx_aud_501960(int32(ldU32(res, 40)), (*C.nox_object_t)(p1), 0, 0)
		}
		return (*C.uint32_t)(res)
	}
	if v2 := g330PushAction(a1, 50); v2 != nil {
		stF32(v2, 4, float32(float64(ldF32(bin, 212))*1.2))
		stU32(v2, 12, ldU32(v1, 299*4))
	}
	res := g330PushAction(a1, 1)
	if res != nil {
		stU32(res, 4, ldU32(v1, 128*4))
	}
	return (*C.uint32_t)(res)
}

//export nox_xxx_mobActionMissileAtt_532610
func nox_xxx_mobActionMissileAtt_532610(a1 C.int) C.char {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	v2 := uintptr(ldU32(p1, 748))
	if ldU8(p1, 12)&0x10 != 0 {
		v3 := nox_xxx_playerAttack_538960((*C.nox_object_t)(p1))
		if v3 == 0 {
			return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
		}
		return C.char(v3)
	}
	top := int(int8(ldU8(unsafe.Pointer(v2), 544)))
	v4 := unsafe.Pointer(v2 + uintptr(24*(top+23)))
	v5 := uintptr(ldU32(unsafe.Pointer(v2), 484))
	if uint32(ldU8(unsafe.Pointer(v2), 481)) == ldU32(unsafe.Pointer(v5), 216) && ldU8(unsafe.Pointer(v2), 482) == 0 {
		v6 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(v5 + 148)))
		if v6 != nil {
			p6 := unsafe.Pointer(v6)
			v22, freeV22 := alloc.New(C.float2{})
			defer freeV22()
			if v7 := ldU32(v4, 12); v7 != 0 {
				nox_xxx_projAddVelocitySmth_533080(a1, C.int(v7), C.float(ldF32(p6, 136*4)), C.int(uintptr(unsafe.Pointer(v22))))
			} else {
				v22.field_0 = C.float(ldF32(v4, 4))
				v22.field_4 = C.float(ldF32(v4, 8))
			}
			v9 := float64(v22.field_0) - float64(ldF32(p1, 56))
			v10 := float64(v22.field_4) - float64(ldF32(p1, 60))
			v18 := float32(v10)
			v11 := uintptr(8 * int32(int16(ldU16(p1, 124))))
			v24, freeV24 := alloc.New(C.float4{})
			defer freeV24()
			v24.field_0 = C.float(ldF32(p1, 56))
			v24.field_4 = C.float(ldF32(p1, 60))
			v25 := float32(math.Sqrt(v10*float64(v18)+v9*v9) + 0.1)
			v16 := ldF32(p1, 176) + 4.0
			spd := float64(ldF32(p6, 136*4))
			v20 := float32(v9 * spd / float64(v25))
			v21 := float32(float64(v18) * spd / float64(v25))
			v17 := v16*memmap.Float32(0x587000, 194136+v11) + ldF32(p1, 56)
			v19 := v16*memmap.Float32(0x587000, 194140+v11) + ldF32(p1, 60)
			v24.field_8 = C.float(v17 + v20)
			v24.field_C = C.float(v19 + v21)
			if C.nox_xxx_mapTraceRay_535250(v24, nil, nil, 5) != 0 {
				nox_xxx_createAt_4DAA50(v6, (*nox_object_t)(p1), C.float(v17), C.float(v19))
				stF32(p6, 20*4, v20)
				stF32(p6, 21*4, v21)
				v13 := ldU16(p1, 124)
				stU16(p6, 62*2, v13)
				stU16(p6, 63*2, v13)
			} else {
				nox_xxx_delayedDeleteObject_4E5CC0(v6)
			}
		}
		if v14 := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(p1)); v14 != nil {
			nox_xxx_aud_501960(int32(ldU32(v14, 44)), (*C.nox_object_t)(p1), 0, 0)
		}
	}
	v3 := ldU8(unsafe.Pointer(v2), 483)
	if v3 != 0 {
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
	}
	return C.char(v3)
}
