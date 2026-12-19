package legacy

/*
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
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func g330PushAction(a1 C.int, act int) unsafe.Pointer {
	return nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(unsafe.Pointer(uintptr(uint32(a1)))), act, nil, 0)
}

//export nox_xxx_TODOsomeCallingMeleeAttack_531B40
func nox_xxx_TODOsomeCallingMeleeAttack_531B40(a1, a2 C.int) *C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	v2 := uintptr(uint32(uintptr(AsObjectP(p1).UpdateData)))
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(p1), 29) == 0 {
		if r := nox_xxx_mobCastRelated2_540D90(a1, a2); r != 0 {
			return (*C.int)(unsafe.Pointer(uintptr(uint32(r))))
		}
	}
	if nox_xxx_monsterCanShoot_534280(a1) != 0 {
		v4 := nox_xxx_monsterCanMelee_534220(a1)
		if v4 != 0 && float64(C.nox_xxx_calcDistance_4E6C00((*C.nox_object_t)(p1), (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a2)))))) <
			float64((*[54]float32)(unsafe.Pointer(uintptr(uint32(uintptr(unsafe.Pointer(asMonsterUpdate(unsafe.Pointer(v2)).MonsterDef))))))[53])*0.5 {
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
	v2 := uintptr(uint32(uintptr(AsObjectP(p1).UpdateData)))
	if v3 := g330PushAction(a1, 60); v3 != nil {
		(*[2]uint32)(v3)[1] = uint32(a2)
	}
	if v4 := g330PushAction(a1, 42); v4 != nil {
		(*[2]uint32)(v4)[1] = uint32(a2)
	}
	if nox_xxx_monsterCanShoot_534280(a1) != 0 {
		if v5 := g330PushAction(a1, 50); v5 != nil {
			v6 := float64((*[54]float32)(unsafe.Pointer(uintptr(uint32(uintptr(unsafe.Pointer(asMonsterUpdate(unsafe.Pointer(v2)).MonsterDef))))))[53]) * 0.60000002
			(*[4]uint32)(v5)[3] = uint32(a2)
			(*[2]float32)(v5)[1] = float32(v6)
		}
	}
	if v7 := g330PushAction(a1, 45); v7 != nil {
		(*[2]uint32)(v7)[1] = uint32(a2)
	}
	g330PushAction(a1, 16)
	if v8 := g330PushAction(a1, 26); v8 != nil {
		(*[2]uint32)(v8)[1] = uint32(a2)
	}
	if v9 := g330PushAction(a1, 49); v9 != nil {
		v10 := (*[29]uint32)(unsafe.Pointer(uintptr(uint32(uintptr(unsafe.Pointer(asMonsterUpdate(unsafe.Pointer(v2)).MonsterDef))))))[28]
		(*[4]uint32)(v9)[3] = uint32(a2)
		(*[4]uint32)(v9)[1] = v10
	}
	if uint8(AsObjectP(p1).ObjSubClass)&0x10 != 0 {
		g330PushAction(a1, 65)
		g330PushAction(a1, 40)
	}
	res := g330PushAction(a1, 7)
	if res != nil {
		(*[4]uint32)(res)[1] = math.Float32bits(AsObjectP(p2).PosVec.X)
		(*[4]uint32)(res)[2] = math.Float32bits(AsObjectP(p2).PosVec.Y)
		(*[4]uint32)(res)[3] = uint32(a2)
	}
	return (*C.int)(res)
}

//export nox_xxx_mobActionFightStart_531E20
func nox_xxx_mobActionFightStart_531E20(a1 C.uint32_t) C.int {
	p1 := unsafe.Pointer(uintptr(a1))
	v1 := AsObjectP(p1).UpdateData
	if v2 := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(p1)); v2 != nil {
		nox_xxx_aud_501960(int32((*[6]uint32)(v2)[5]), (*C.nox_object_t)(p1), 0, 0)
	}
	nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&(*server.MonsterUpdateData)(v1).ScriptChangeFocus), unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy), p1, 13)
	asMonsterUpdate(v1).StatusFlags = object.MonsterStatus(uint32(asMonsterUpdate(v1).StatusFlags) | 0x100)
	nox_xxx_frameCounterSetCopy_5281E0()
	C.nox_xxx_unitUpdateSightMB_5281F0((*C.nox_object_t)(p1))
	return sub_534750(C.int(a1))
}

//export nox_xxx_mobActionFight_531EC0
func nox_xxx_mobActionFight_531EC0(a1 C.int) C.char {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	ud := (*server.MonsterUpdateData)(AsObjectP(p1).UpdateData)
	v1 := uintptr(unsafe.Pointer(ud))
	top := int(ud.AIStackInd)
	v2 := unsafe.Pointer(&ud.AIStack[top])
	if s.Frame()-(*[4]uint32)(v2)[3] > 10*s.TickRate() {
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
	}
	if enemy := uint32(uintptr(unsafe.Pointer(asMonsterUpdate(unsafe.Pointer(v1)).CurrentEnemy))); enemy != 0 {
		(*[4]uint32)(v2)[3] = s.Frame()
		if nox_xxx_checkIsKillable_528190((*C.nox_object_t)(unsafe.Pointer(uintptr(enemy)))) != 0 {
			if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(p1), 29) == 0 {
				if r := nox_xxx_monsterBuffSelf_540B90(a1); r != 0 {
					return C.char(r)
				}
				if r := nox_xxx_monsterCastOffensive_540F20(a1, C.int(uint32(uintptr(unsafe.Pointer(asMonsterUpdate(unsafe.Pointer(v1)).CurrentEnemy))))); r != 0 {
					return C.char(r)
				}
			}
			return C.char(uintptr(unsafe.Pointer(nox_xxx_TODOsomeCallingMeleeAttack_531B40(a1, C.int(uint32(uintptr(unsafe.Pointer(asMonsterUpdate(unsafe.Pointer(v1)).CurrentEnemy))))))))
		}
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
	}
	if sub_534710(a1) != 0 {
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
	}
	*memmap.PtrUint32(0x5D4594, 2487944) = 0
	C.g330_units_in_circle_532040((*C.float2)(unsafe.Pointer(&ud.AIStack[top].Args[0])), 30.0, C.int(v1))
	if memmap.Uint32(0x5D4594, 2487944) != 0 {
		nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))
		v3 := asMonsterUpdate(unsafe.Pointer(v1)).Field300
		if asMonsterUpdate(unsafe.Pointer(v1)).Field98 == v3 {
			asMonsterUpdate(unsafe.Pointer(v1)).Field97 = 0
		}
		return C.char(v3)
	}
	v5 := float64((*[3]float32)(v2)[1]) - float64(AsObjectP(p1).PosVec.X)
	v6 := float64((*[3]float32)(v2)[2]) - float64(AsObjectP(p1).PosVec.Y)
	if v6*v6+v5*v5 < 64.0 {
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
	}
	g330PushAction(a1, 56)
	v3 := g330PushAction(a1, 7)
	if v3 != nil {
		(*[4]uint32)(v3)[1] = (*[4]uint32)(v2)[1]
		(*[4]uint32)(v3)[2] = (*[4]uint32)(v2)[2]
		(*[4]uint32)(v3)[3] = 0
	}
	return C.char(uintptr(v3))
}

//export nox_xxx_mobActionMelee1_532130
func nox_xxx_mobActionMelee1_532130(a1 C.int) *C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	v1 := AsObjectP(p1).UpdateData
	if s.Frame() < asMonsterUpdate(v1).Field128 {
		if v2 := g330PushAction(a1, 50); v2 != nil {
			r := float64((*[29]float32)(unsafe.Pointer(asMonsterUpdate(v1).MonsterDef))[28]) * 1.2
			(*[2]float32)(v2)[1] = float32(r)
			(*[4]uint32)(v2)[3] = uint32(uintptr(unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy)))
		}
		res := g330PushAction(a1, 1)
		if res != nil {
			(*[7]uint32)(res)[1] = asMonsterUpdate(v1).Field128
		}
		return (*C.int)(res)
	}
	if uint8(AsObjectP(p1).ObjSubClass)&0x10 != 0 {
		v4 := int32(nox_xxx_weaponGetStaminaByType_4F7E80(C.int(asMonsterUpdate(v1).Field514)))
		cur := int32(asMonsterUpdate(v1).Field282_0)
		if v4 > cur {
			asMonsterUpdate(v1).Field282_0 = uint8(cur - v4)
		} else {
			asMonsterUpdate(v1).Field282_0 = 0
		}
	}
	rad := math.Float32frombits(uint32(C.dword_587000_261388))
	v14, freeV14 := alloc.New(C.float4{})
	defer freeV14()
	v14.field_0 = C.float(AsObjectP(p1).PosVec.X - rad)
	v14.field_4 = C.float(AsObjectP(p1).PosVec.Y - rad)
	v14.field_8 = C.float(rad + AsObjectP(p1).PosVec.X)
	v14.field_C = C.float(rad + AsObjectP(p1).PosVec.Y)
	C.dword_5d4594_2487948 = 0
	*memmap.PtrFloat32(0x5D4594, 2487952) = rad + 1.0
	C.g330_units_in_rect_532390(v14, a1)
	if C.dword_5d4594_2487948 != 0 &&
		C.nox_xxx_unitIsEnemyTo_5330C0((*C.nox_object_t)(p1), (*C.nox_object_t)(unsafe.Pointer(uintptr(C.dword_5d4594_2487948)))) == 0 &&
		uint8(AsObjectP(p1).ObjSubClass)&0x10 != 0 {
		if v6 := uintptr(asMonsterUpdate(v1).Field516); v6 != 0 && ((*[4]uint32)(unsafe.Pointer(v6))[3]>>8)&0x40 != 0 {
			v8 := nox_xxx_getUnitName_4E39D0((*nox_object_t)(p1))
			g330_ai_debug_friend(C.int(s.Frame()), v8, C.int(AsObjectP(p1).NetCode))
			nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))
			if v9 := g330PushAction(a1, 27); v9 != nil {
				(*[2]uint32)(v9)[1] = uint32(int32(int16(uint16(AsObjectP(p1).Direction1))))
			}
			if v10 := g330PushAction(a1, 41); v10 != nil {
				(*[2]uint32)(v10)[1] = s.Frame() + uint32(nox_common_randomInt_415FA0(int(s.TickRate()>>2), int(s.TickRate()>>1)))
			}
			res := g330PushAction(a1, 24)
			if res != nil {
				fp := unsafe.Pointer(uintptr(C.dword_5d4594_2487948))
				(*[7]uint32)(res)[1] = math.Float32bits(AsObjectP(fp).PosVec.X)
				(*[7]uint32)(res)[2] = math.Float32bits(AsObjectP(fp).PosVec.Y)
				(*[7]uint32)(res)[3] = 0
			}
			return (*C.int)(res)
		}
	}
	sub_5341D0(a1)
	AsObjectP(p1).Field34 = s.Frame()
	bin := unsafe.Pointer(asMonsterUpdate(v1).MonsterDef)
	asMonsterUpdate(v1).Field128 = s.Frame() + uint32(nox_common_randomInt_415FA0(int(int32((*[34]uint32)(bin)[32])), int(int32((*[34]uint32)(bin)[33]))))
	res := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(p1))
	if res != nil {
		nox_xxx_aud_501960(int32((*[7]uint32)(res)[6]), (*C.nox_object_t)(p1), 0, 0)
	}
	return (*C.int)(res)
}

//export sub_532390
func sub_532390(a1, a2 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	if uint8(AsObjectP(p1).ObjClass)&6 == 0 {
		return
	}
	if uint32(AsObjectP(p1).ObjFlags)&0x8000 != 0 {
		return
	}
	v4 := float64(AsObjectP(p1).PosVec.X) - float64(AsObjectP(p2).PosVec.X)
	v5 := float64(AsObjectP(p1).PosVec.Y) - float64(AsObjectP(p2).PosVec.Y)
	v8 := float32(v5)
	v9 := float32(math.Sqrt(v5*float64(v8)+v4*v4) + 0.000099999997)
	v7 := v4 / float64(v9)
	if float64(v9) < float64(memmap.Float32(0x5D4594, 2487952)) {
		off := uintptr(194136 + 8*int32(int16(uint16(AsObjectP(p2).Direction1))))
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
	v1 := AsObjectP(p1).UpdateData
	if uint8(AsObjectP(p1).ObjSubClass)&0x10 != 0 {
		if uint32(asMonsterUpdate(v1).StatusFlags)&0x20000 != 0 {
			nox_xxx_mobMorphToPlayer_4FAAF0((*C.uint32_t)(p1))
		}
		v2 := nox_xxx_playerAttack_538960((*C.nox_object_t)(p1))
		v3 := uint32(asMonsterUpdate(v1).StatusFlags)
		var ret C.char = C.char(v3)
		if v3&0x20000 != 0 {
			ret = nox_xxx_mobMorphFromPlayer_4FAAC0((*C.uint32_t)(p1))
		}
		if v2 == 0 {
			ret = C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
		}
		return ret
	}
	v4 := unsafe.Pointer(asMonsterUpdate(v1).MonsterDef)
	v5 := unsafe.Pointer(uintptr((*[60]uint32)(v4)[59]))
	if v5 != nil {
		if uint32(asMonsterUpdate(v1).Field120_1) == (*[28]uint32)(v4)[27] && asMonsterUpdate(v1).Field120_2 == 0 {
			v7 := C.g330_call_melee_cb(v5, a1)
			if v8 := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(p1)); v8 != nil {
				if v7 != 0 {
					nox_xxx_aud_501960(int32((*[10]uint32)(v8)[8]), (*C.nox_object_t)(p1), 0, 0)
				} else {
					nox_xxx_aud_501960(int32((*[10]uint32)(v8)[9]), (*C.nox_object_t)(p1), 0, 0)
				}
			}
		}
		v3 := asMonsterUpdate(v1).Field120_3
		if v3 != 0 {
			return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
		}
		return C.char(v3)
	}
	v6 := nox_xxx_getUnitName_4E39D0((*nox_object_t)(p1))
	g330_ai_debug_cannot(C.int(GetServer().S().Frame()), v6, C.int(AsObjectP(p1).NetCode))
	return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
}

//export sub_532540
func sub_532540(a1 C.int) *C.uint32_t {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	v1 := AsObjectP(p1).UpdateData
	bin := unsafe.Pointer(asMonsterUpdate(v1).MonsterDef)
	if s.Frame() >= asMonsterUpdate(v1).Field128 {
		sub_5341D0(a1)
		AsObjectP(p1).Field34 = s.Frame()
		asMonsterUpdate(v1).Field128 = s.Frame() + uint32(nox_common_randomInt_415FA0(int(int32((*[57]uint32)(bin)[55])), int(int32((*[57]uint32)(bin)[56]))))
		res := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(p1))
		if res != nil {
			nox_xxx_aud_501960(int32((*[11]uint32)(res)[10]), (*C.nox_object_t)(p1), 0, 0)
		}
		return (*C.uint32_t)(res)
	}
	if v2 := g330PushAction(a1, 50); v2 != nil {
		(*[2]float32)(v2)[1] = float32(float64((*[54]float32)(bin)[53]) * 1.2)
		(*[4]uint32)(v2)[3] = uint32(uintptr(unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy)))
	}
	res := g330PushAction(a1, 1)
	if res != nil {
		(*[2]uint32)(res)[1] = asMonsterUpdate(v1).Field128
	}
	return (*C.uint32_t)(res)
}

//export nox_xxx_mobActionMissileAtt_532610
func nox_xxx_mobActionMissileAtt_532610(a1 C.int) C.char {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	if uint8(AsObjectP(p1).ObjSubClass)&0x10 != 0 {
		v3 := nox_xxx_playerAttack_538960((*C.nox_object_t)(p1))
		if v3 == 0 {
			return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
		}
		return C.char(v3)
	}
	ud := (*server.MonsterUpdateData)(AsObjectP(p1).UpdateData)
	top := int(ud.AIStackInd)
	v4 := unsafe.Pointer(&ud.AIStack[top])
	mdef := ud.MonsterDef
	if uint32(ud.Field120_1) == mdef.MissileAttackFrame216 && ud.Field120_2 == 0 {
		v6 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(&mdef.MissileName148[0])))
		if v6 != nil {
			p6 := unsafe.Pointer(v6)
			v22, freeV22 := alloc.New(C.float2{})
			defer freeV22()
			if v7 := (*[4]uint32)(v4)[3]; v7 != 0 {
				nox_xxx_projAddVelocitySmth_533080(a1, C.int(v7), C.float(AsObjectP(p6).SpeedCur), C.int(uintptr(unsafe.Pointer(v22))))
			} else {
				v22.field_0 = C.float((*[3]float32)(v4)[1])
				v22.field_4 = C.float((*[3]float32)(v4)[2])
			}
			v9 := float64(v22.field_0) - float64(AsObjectP(p1).PosVec.X)
			v10 := float64(v22.field_4) - float64(AsObjectP(p1).PosVec.Y)
			v18 := float32(v10)
			v11 := uintptr(8 * int32(int16(uint16(AsObjectP(p1).Direction1))))
			v24, freeV24 := alloc.New(C.float4{})
			defer freeV24()
			v24.field_0 = C.float(AsObjectP(p1).PosVec.X)
			v24.field_4 = C.float(AsObjectP(p1).PosVec.Y)
			v25 := float32(math.Sqrt(v10*float64(v18)+v9*v9) + 0.1)
			v16 := AsObjectP(p1).Shape.Circle.R + 4.0
			spd := float64(AsObjectP(p6).SpeedCur)
			v20 := float32(v9 * spd / float64(v25))
			v21 := float32(float64(v18) * spd / float64(v25))
			v17 := v16*memmap.Float32(0x587000, 194136+v11) + AsObjectP(p1).PosVec.X
			v19 := v16*memmap.Float32(0x587000, 194140+v11) + AsObjectP(p1).PosVec.Y
			v24.field_8 = C.float(v17 + v20)
			v24.field_C = C.float(v19 + v21)
			if C.nox_xxx_mapTraceRay_535250(v24, nil, nil, 5) != 0 {
				nox_xxx_createAt_4DAA50(v6, (*nox_object_t)(p1), C.float(v17), C.float(v19))
				AsObjectP(p6).VelVec.X = v20
				AsObjectP(p6).VelVec.Y = v21
				v13 := uint16(AsObjectP(p1).Direction1)
				AsObjectP(p6).Direction1 = server.Dir16(v13)
				AsObjectP(p6).Direction2 = server.Dir16(v13)
			} else {
				nox_xxx_delayedDeleteObject_4E5CC0(v6)
			}
		}
		if v14 := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(p1)); v14 != nil {
			nox_xxx_aud_501960(int32((*[12]uint32)(v14)[11]), (*C.nox_object_t)(p1), 0, 0)
		}
	}
	v3 := ud.Field120_3
	if v3 != 0 {
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
	}
	return C.char(v3)
}

func g330_ai_debug_friend(frame C.int, name *C.char, id C.int) {
	nox_ai_debug_printf_5341A0("%d: %s(#%d) Tried to MELEE_ATTACK but friend in the way\n", frame, name, id)
}

func g330_ai_debug_cannot(frame C.int, name *C.char, id C.int) {
	nox_ai_debug_printf_5341A0("%d: %s(#%d) Tried to MELEE_ATTACK but cannot\n", frame, name, id)
}
