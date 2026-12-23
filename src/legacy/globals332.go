package legacy

/*
#include "GAME3_2.h"
#include "GAME4.h"
#include "GAME4_2.h"
#include "GAME4_3.h"

extern uint32_t dword_5d4594_2488652;
extern uint32_t dword_5d4594_2488656;
extern uint32_t dword_5d4594_2488660;

static inline void* g332_fn_538510(void) { return (void*)sub_538510; }
static inline void* g332_fn_5386A0(void) { return (void*)sub_5386A0; }

static inline void g332_call_damage(int target, uint32_t src, uint32_t weap, uint32_t dmg, uint32_t dtype) {
	nox_object_t* obj = (nox_object_t*)(uintptr_t)target;
	obj->func_damage(obj, (nox_object_t*)(uintptr_t)src, (int)weap, (int)dmg, (int)dtype);
}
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

type arrowCollideData332 struct {
	Field0 uint32
	Owner  uint32
}

var _ = [1]struct{}{}[4-unsafe.Offsetof(arrowCollideData332{}.Owner)]

//export nox_xxx_playerTraceAttack_538330
func nox_xxx_playerTraceAttack_538330(a1, a2 C.int) C.int {
	if a1 == 0 || a2 == 0 {
		return 0
	}
	attack := (*attackData)(intPtr(a2))
	v21 := int32(0)
	C.dword_5d4594_2488656 = 0
	C.dword_5d4594_2488660 = 0
	v3 := uintptr(attack.Item)
	if v3 != 0 && (uint32(AsObjectP(unsafe.Pointer(v3)).ObjSubClass)>>8)&0x40 != 0 {
		sub_518040(C.int(uintptr(unsafe.Pointer(&attack.Position))), C.float(attack.Reach), C.int(uintptr(C.g332_fn_538510())), a2)
		v21 = 25
	} else {
		C.dword_5d4594_2488660 = 0
		C.dword_5d4594_2488652 = C.uint32_t(math.Float32bits(attack.Reach))
		sub_518040(a1+56, C.float(attack.Reach), C.int(uintptr(C.g332_fn_5386A0())), a1)
		if C.dword_5d4594_2488660 != 0 {
			sub_538510(C.int(C.dword_5d4594_2488660), a2)
		}
	}
	v23 := float32(v21)
	reach := attack.Reach
	px := attack.Position.X
	py := attack.Position.Y
	a1a, freeA1a := alloc.New(C.int4{})
	defer freeA1a()
	a1a.field_0 = C.int(int32(px-reach-v23) / 23)
	a1a.field_4 = C.int(int32(py-reach-v23) / 23)
	a1a.field_8 = C.int(int32(reach+px+v23) / 23)
	a1a.field_C = C.int(int32(py+reach+v23) / 23)
	v12 := uintptr(attack.Item)
	if v12 == 0 {
		v12 = uintptr(uint32(a1))
	}
	a3 := v23 + reach
	dmg := int(int64(float64(attack.Damage) + 0.5))
	nox_xxx_mapDamageToWalls_534FC0(a1a, unsafe.Pointer(&attack.Position), C.float(a3), dmg, int(attack.DamageType), unsafe.Pointer(v12))
	if attack.Item != 0 && C.dword_5d4594_2488656 != 0 {
		v20 := int32(attack.DamageType)
		v19 := float32(GetServer().S().Balance.Float("ItemDamagePercentage")) * attack.Damage
		nox_xxx_playerDamageWeapon_4E1560(C.int(attack.Item), C.int(attack.Attacker), C.int(C.dword_5d4594_2488660), C.int(C.dword_5d4594_2488660), C.float(v19), C.int(v20))
	}
	return C.int(C.dword_5d4594_2488656)
}

//export sub_538510
func sub_538510(a1, a2 C.int) {
	if a1 == 0 || a2 == 0 {
		return
	}
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	attack := (*attackData)(intPtr(a2))
	v2 := uintptr(attack.Attacker)
	if v2 == 0 || uintptr(uint32(a1)) == v2 {
		return
	}
	dir := int16(uint16(AsObjectP(unsafe.Pointer(v2)).Direction1))
	if uint8(nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(v2)).PosVec)), C.int(dir), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec))))&attack.DirectionMask == 0 {
		return
	}
	v3 := uint32(AsObjectP(p1).ObjFlags)
	if v3&0x8040 != 0 || (attack.Flags == 0 && v3&8 != 0) {
		return
	}
	if AsObjectP(p1).Material != 0x4000 {
		C.dword_5d4594_2488656 = 1
	}
	v4 := uintptr(attack.Attacker)
	v12, freeV12 := alloc.New(C.float4{})
	defer freeV12()
	v12.field_0 = C.float(AsObjectP(unsafe.Pointer(v4)).PosVec.X)
	v12.field_4 = C.float(AsObjectP(unsafe.Pointer(v4)).PosVec.Y)
	v12.field_8 = C.float(AsObjectP(p1).PosVec.X)
	v12.field_C = C.float(AsObjectP(p1).PosVec.Y)
	if C.nox_xxx_mapTraceRay_535250(v12, nil, nil, 5) == 0 {
		return
	}
	nox_xxx_playerPreAttackEffects_538290(a1, C.int(attack.Attacker), C.int(attack.Item), a2)
	dmg := uint32(int64(float64(attack.Damage) + 0.5))
	C.g332_call_damage(a1, C.uint32_t(attack.Attacker), C.uint32_t(attack.Item), C.uint32_t(dmg), C.uint32_t(attack.DamageType))
	if noxflags.HasGame(noxflags.GameFlag(2048)) &&
		uint8(AsObjectP(unsafe.Pointer(uintptr(attack.Attacker))).ObjClass)&4 != 0 &&
		uint8(AsObjectP(p1).ObjClass)&2 == 0 {
		if hd := AsObjectP(p1).HealthData; hd != nil && hd.Max != 0 {
			v9 := uint32(AsObjectP(p1).ObjFlags)
			if v9&0x8000 == 0 && v9&0x20 == 0 {
				C.nox_xxx_netSendPointFx_522FF0(C.char(-117), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
			}
		}
	}
	if attack.Item == 0 {
		v10 := uintptr(attack.Attacker)
		var v11 uint8
		if uint8(AsObjectP(unsafe.Pointer(v10)).ObjClass)&4 != 0 {
			v11 = uint8(asPlayerUpdate(AsObjectP(unsafe.Pointer(v10)).UpdateData).Player.Field8)
		} else {
			v11 = uint8(asMonsterUpdate(AsObjectP(unsafe.Pointer(v10)).UpdateData).Field517)
		}
		if v11 == 25 {
			nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(v10)).PosVec)), (*nox_object_t)(p1), 20.0)
		}
	}
}

//export sub_5386A0
func sub_5386A0(a3, a2 C.int) {
	if a2 == a3 || a2 == 0 || a3 == 0 {
		return
	}
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	p3 := unsafe.Pointer(uintptr(uint32(a3)))
	v2 := uint32(AsObjectP(p3).ObjFlags)
	if v2&0x8049 != 0 {
		return
	}
	if !(uint8(AsObjectP(p3).ObjClass)&6 != 0 || v2&0x10 == 0 || v2&0x80 != 0) {
		return
	}
	if C.nox_xxx_unitIsEnemyTo_5330C0((*C.nox_object_t)(p2), (*C.nox_object_t)(p3)) == 0 && uint8(AsObjectP(p3).ObjClass)&6 != 0 {
		return
	}
	if uint32(AsObjectP(p3).ObjFlags)&0x8000 != 0 {
		return
	}
	if C.nox_xxx_unitCanInteractWith_5370E0((*C.nox_object_t)(p2), (*C.nox_object_t)(p3), 1) == 0 {
		return
	}
	curDist := math.Float32frombits(uint32(C.dword_5d4594_2488652))
	if curDist <= 0.0 {
		return
	}
	a4, freeA4 := alloc.New(C.float2{})
	defer freeA4()
	a4.field_0 = C.float(AsObjectP(p3).PosVec.X - AsObjectP(p2).PosVec.X)
	v4 := float64(AsObjectP(p3).PosVec.Y) - float64(AsObjectP(p2).PosVec.Y)
	a4.field_4 = C.float(v4)
	v5 := math.Sqrt(v4*float64(a4.field_4) + float64(a4.field_0)*float64(a4.field_0))
	if v5 == 0.0 {
		return
	}
	off := uintptr(194136 + 8*int32(int16(uint16(AsObjectP(p2).Direction1))))
	vx := float64(memmap.Float32(0x587000, off))
	vy := float64(memmap.Float32(0x587000, off+4))
	if float64(a4.field_4)/v5*vy+float64(a4.field_0)/v5*vx <= 0.5 {
		return
	}
	shape := uint32(AsObjectP(p3).Shape.Kind)
	if shape == 2 {
		v5 -= float64(AsObjectP(p3).Shape.Circle.R)
	} else if shape == 3 {
		v7 := float64(sub_54A990((*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), C.float(curDist), a3, a4))
		if v7 < 0.0 {
			return
		}
		v5 = float64(curDist) - v7
	}
	if v5 < 0.0 {
		v5 = 0.0
	}
	best := uintptr(C.dword_5d4594_2488660)
	curDist = math.Float32frombits(uint32(C.dword_5d4594_2488652))
	if (v5 < float64(curDist) || (best != 0 && uint8(AsObjectP(unsafe.Pointer(best)).ObjClass)&2 == 0 && uint8(AsObjectP(p3).ObjClass)&2 == 2)) &&
		(best == 0 || uint8(AsObjectP(unsafe.Pointer(best)).ObjClass)&2 == 0) {
		C.dword_5d4594_2488652 = C.uint32_t(math.Float32bits(float32(v5)))
		C.dword_5d4594_2488660 = C.uint32_t(a3)
	}
}

//export nox_xxx_warcryStunMonsters_539B90
func nox_xxx_warcryStunMonsters_539B90(a1, a2 C.int) C.short {
	if a2 == 0 {
		return C.short(a2)
	}
	if a1 != 0 {
		p1 := unsafe.Pointer(uintptr(uint32(a1)))
		if uint8(AsObjectP(p1).ObjClass)&2 != 0 && uint32(AsObjectP(p1).ObjSubClass)&0x20000 != 0 && uint32(AsObjectP(p1).ObjFlags)&0x8020 == 0 {
			nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(p1), 5, 90, 3)
		}
	}
	return C.short(a1)
}

//export nox_xxx_shootBowCrossbow1_539BD0
func nox_xxx_shootBowCrossbow1_539BD0(a1, a2 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	v4 := uintptr(nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(p2)))
	v3 := AsObjectP(p2).UseData.Ptr
	if *(*uint8)(v3) != 0 {
		cs, freeCs := alloc.CString("pattack.c:ReloadingQuiver")
		defer freeCs()
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
		if v4 == 4 {
			if !noxflags.HasGame(noxflags.GameFlag(4096)) {
				nox_xxx_aud_501960(887, (*C.nox_object_t)(p1), 0, 0)
				*(*uint8)(v3) = *(*uint8)(v3) - 1
				return 0
			}
		} else if v4 == 8 {
			nox_xxx_aud_501960(888, (*C.nox_object_t)(p1), 0, 0)
		}
		*(*uint8)(v3) = *(*uint8)(v3) - 1
		return 0
	}

	for v6 := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); v6 != 0; v6 = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(v6)).InvNextItem)) {
		if uint32(AsObjectP(unsafe.Pointer(v6)).ObjFlags)&0x100 != 0 && nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(unsafe.Pointer(v6))) == 2 {
			v8 := (*mapAmmoUse)(AsObjectP(unsafe.Pointer(v6)).UseData.Ptr)
			if v8.Field1 != 0 || v8.Field2 == 1 {
				nox_xxx_shootBowCrossbow2_539D80(a1, C.int(v6), a2, (*C.char)(unsafe.Pointer(v4)))
				return 1
			}
		}
	}

	if noxflags.HasGame(noxflags.GameFlag(4096)) && v4 == 4 {
		nox_xxx_shootBowCrossbow2_539D80(a1, 0, a2, (*C.char)(unsafe.Pointer(uintptr(4))))
	}
	if uint8(AsObjectP(p1).ObjClass)&4 == 0 {
		return 0
	}
	skipNoQuiverSound := false
	if nox_xxx_playerTryReloadQuiver_539FF0((*C.uint32_t)(p1)) == 1 {
		cs, freeCs := alloc.CString("pattack.c:ReloadQuiver")
		defer freeCs()
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
		*(*uint8)(v3) = 0
	} else {
		if noxflags.HasGame(noxflags.GameFlag(4096)) && v4 == 4 {
			skipNoQuiverSound = true
		} else {
			cs, freeCs := alloc.CString("pattack.c:NoQuiver")
			defer freeCs()
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
		}
	}
	if skipNoQuiverSound || v4 == 4 {
		if !noxflags.HasGame(noxflags.GameFlag(4096)) {
			nox_xxx_aud_501960(887, (*C.nox_object_t)(p1), 0, 0)
		}
	} else if v4 == 8 {
		nox_xxx_aud_501960(888, (*C.nox_object_t)(p1), 0, 0)
	}
	C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p1), 13)
	return 0
}

//export nox_xxx_shootBowCrossbow2_539D80
func nox_xxx_shootBowCrossbow2_539D80(a1, a2, a3 C.int, a4 *C.char) *C.uint32_t {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	v4 := float64(AsObjectP(p1).Shape.Circle.R) + 4.0
	var v5 unsafe.Pointer
	if a2 != 0 {
		v5 = unsafe.Pointer(uintptr(uint32(uintptr(AsObjectP(unsafe.Pointer(uintptr(uint32(a2)))).UseData.Ptr))))
	} else {
		v5 = unsafe.Pointer(a4)
	}
	v6 := uintptr(8 * int32(int16(uint16(AsObjectP(p1).Direction1))))
	v17 := float32(v4*float64(memmap.Float32(0x587000, 194136+v6)) + float64(AsObjectP(p1).PosVec.X))
	v18 := float32(v4*float64(memmap.Float32(0x587000, 194140+v6)) + float64(AsObjectP(p1).PosVec.Y))
	v19, freeV19 := alloc.New(C.float4{})
	defer freeV19()
	v19.field_0 = C.float(AsObjectP(p1).PosVec.X)
	v19.field_4 = C.float(AsObjectP(p1).PosVec.Y)
	v19.field_8 = C.float(v17)
	v19.field_C = C.float(v18)
	res := C.nox_xxx_mapTraceRay_535250(v19, nil, nil, 5)
	if res != 0 {
		var name string
		if a2 != 0 {
			if uintptr(unsafe.Pointer(a4)) == 4 {
				name = "ArcherArrow"
			} else {
				name = "ArcherBolt"
			}
		} else {
			name = "WeakArcherArrow"
		}
		cs, freeCs := alloc.CString(name)
		defer freeCs()
		v11 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cs)))
		if v11 != nil {
			p11 := unsafe.Pointer(v11)
			(*arrowCollideData332)(AsObjectP(p11).CollideData).Owner = uint32(a1)
			nox_xxx_createAt_4DAA50(v11, (*nox_object_t)(p1), C.float(v17), C.float(v18))
			if a2 != 0 {
				nox_xxx_modifSetItemAttrs_4E4990(v11, (*C.int)(unsafe.Pointer(uintptr(uint32(uintptr(AsObjectP(unsafe.Pointer(uintptr(uint32(a2)))).InitData))))))
			}
			nox_xxx_shootApplyEffects_539F40(a1, a3, C.int(uintptr(p11)))
			off := uintptr(8 * int32(int16(uint16(AsObjectP(p1).Direction1))))
			AsObjectP(p11).VelVec.X = memmap.Float32(0x587000, 194136+off) * AsObjectP(p11).SpeedCur
			AsObjectP(p11).VelVec.Y = memmap.Float32(0x587000, 194140+off) * AsObjectP(p11).SpeedCur
			v13 := uint16(AsObjectP(p1).Direction1)
			AsObjectP(p11).Direction1 = server.Dir16(v13)
			AsObjectP(p11).Direction2 = server.Dir16(v13)
		}
		if a2 != 0 && (*mapAmmoUse)(v5).Field2 == 0 && uint8(AsObjectP(p1).ObjClass)&4 != 0 {
			ammo := (*mapAmmoUse)(v5)
			v14 := AsObjectP(p1).UpdateData
			v15 := ammo.Field1 - 1
			v16 := ammo.Field0
			ammo.Field1 = v15
			plIdx := asPlayerUpdate(v14).Player.PlayerInd
			C.nox_xxx_netReportCharges_4D82B0(C.int(plIdx), (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a2)))), C.char(v15), C.char(v16))
			if ammo.Field1 == 0 {
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(unsafe.Pointer(uintptr(uint32(a2)))))
			}
		}
		if uintptr(unsafe.Pointer(a4)) == 4 {
			nox_xxx_aud_501960(885, (*C.nox_object_t)(p1), 0, 0)
		} else {
			nox_xxx_aud_501960(886, (*C.nox_object_t)(p1), 0, 0)
		}
	}
	return (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(res))))
}

//export sub_539FB0
func sub_539FB0(a1 *C.uint32_t) C.int {
	p1 := unsafe.Pointer(a1)
	for item := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); item != 0; item = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(item)).InvNextItem)) {
		if nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(unsafe.Pointer(item))) == 128 {
			return C.nox_xxx_playerEquipWeapon_53A420(a1, (*C.nox_object_t)(unsafe.Pointer(item)), 1, 1)
		}
	}
	return 0
}

//export nox_xxx_playerTryReloadQuiver_539FF0
func nox_xxx_playerTryReloadQuiver_539FF0(a1 *C.uint32_t) C.int {
	p1 := unsafe.Pointer(a1)
	for item := uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); item != 0; item = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(item)).InvNextItem)) {
		if nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(unsafe.Pointer(item))) == 2 {
			return C.nox_xxx_playerEquipWeapon_53A420(a1, (*C.nox_object_t)(unsafe.Pointer(item)), 1, 1)
		}
	}
	return 0
}
