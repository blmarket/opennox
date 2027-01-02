package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/fpu"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func bool2Cint(v bool) int32 {
	if v {
		return 1
	}
	return 0
}

func sub_534440(a1 *server.Object) int32 {
	v1 := a1.UpdateData
	return bool2Cint(asMonsterUpdate(v1).Aggression < float32(0.079999998))
}

func sub_534470(a1 *server.Object) float64 {
	v1 := a1.UpdateData
	def := unsafe.Pointer(asMonsterUpdate(v1).MonsterDef)
	return float64(asMonsterDef(def).MeleeAttackRange112)
}

func nox_xxx_mobActionRandomWalk_545020(a1 int32) int8 {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	v2 := int16(sub_545090((*server.Object)(intPtr(a1))))
	obj1.Direction1 = server.Dir16(v2)
	obj1.Direction2 = server.Dir16(v2)
	v3 := uint32(asMonsterUpdate(v1).StatusFlags)
	var v4 float64
	if v3&0x4000 != 0 {
		def := unsafe.Pointer(asMonsterUpdate(v1).MonsterDef)
		v4 = float64(asMonsterDef(def).RunMultiplier96) * float64(obj1.SpeedCur)
	} else {
		v4 = float64(obj1.SpeedCur)
	}
	v5 := uintptr(int(v2) * 8)
	obj1.ForceVec.X = float32(v4 * float64(*memmap.PtrFloat32(0x587000, 194136+v5)))
	obj1.ForceVec.Y = float32(v4 * float64(*memmap.PtrFloat32(0x587000, 194140+v5)))
	return nox_xxx_monsterMoveAudio_534030(a1)
}

func sub_545090(a1 *server.Object) int32 {
	obj1 := a1
	v1 := int32(obj1.Direction1) + int32(nox_common_randomInt_415FA0(-20, 20))
	if v1 < 0 {
		v1 += int32((uint32(255-v1) >> 8) << 8)
	}
	if v1 >= 256 {
		v1 += -256 * int32(uint32(v1)>>8)
	}
	v2 := uint32(obj1.ObjSubClass)
	if v2&0x400 == 0 {
		var v4 float2
		off := uintptr(int(v1) * 8)
		v4.field_0 = float32(float32(float64(*memmap.PtrFloat32(0x587000, 194136+off))*30.0 + float64(obj1.PosVec.X)))
		v4.field_4 = float32(float32(float64(*memmap.PtrFloat32(0x587000, 194140+off))*30.0 + float64(obj1.PosVec.Y)))
		if nox_xxx_tileNFromPoint_411160(&v4) == 6 {
			v1 += 64
		}
		if v1 >= 256 {
			v1 += -256 * int32(uint32(v1)>>8)
		}
	}
	return int32(v1)
}

func nox_xxx_monsterCanResumeAttack_545520(a1 *server.Object) int32 {
	obj1 := a1
	v1 := obj1.HealthData
	var v2 float64
	if maxHP := v1.Max; maxHP != 0 {
		v2 = float64(v1.Cur) / float64(maxHP)
	} else {
		v2 = 1.0
	}
	ud := obj1.UpdateData
	return bool2Cint(v2 >= float64(asMonsterUpdate(ud).ResumeLevel))
}

func nox_xxx_strikeOgre_549220(p1 unsafe.Pointer) int32 {
	obj1 := AsObjectP(p1)
	v1 := (*float2)(unsafe.Pointer(&obj1.PosVec))
	ud := obj1.UpdateData
	def := unsafe.Pointer(asMonsterUpdate(ud).MonsterDef)
	v2 := float64(asMonsterDef(def).MeleeAttackRange112) + float64(obj1.Shape.Circle.R)
	*memmap.PtrUint32(0x5D4594, 2491556) = 0
	v5 := float32(v2 + float64(*memmap.PtrFloat32(0x587000, 287328)))
	nox_xxx_unitsGetInCircle_517F90(v1, float32(v5), func(obj, data unsafe.Pointer) {
		sub_549270(int32(uintptr(obj)), int32(uintptr(data)))
	}, p1)
	return int32(int32(*memmap.PtrUint32(0x5D4594, 2491556)))
}

func nox_xxx_monsterPickMeleeTarget_549440(a3, a2 int32) int32 {
	p3 := intPtr(a3)
	v2 := AsObjectP(p3).UpdateData
	def := unsafe.Pointer(asMonsterUpdate(v2).MonsterDef)
	v3 := float64(asMonsterDef(def).MeleeAttackRange112) + float64(AsObjectP(p3).Shape.Circle.R) + float64(*memmap.PtrFloat32(0x587000, 287328))
	var a1 float4
	a1.field_0 = float32(float32(float64(AsObjectP(p3).PosVec.X) - v3))
	a1.field_4 = float32(float32(float64(AsObjectP(p3).PosVec.Y) - v3))
	a1.field_8 = float32(float32(v3 + float64(AsObjectP(p3).PosVec.X)))
	v4 := v3 + float64(AsObjectP(p3).PosVec.Y)
	*memmap.PtrUint32(0x5D4594, 2491568) = uint32(a2)
	a1.field_C = float32(float32(v4))
	v5 := math.Float32bits(asMonsterDef(def).MeleeAttackRange112)
	*memmap.PtrUint32(0x5D4594, 2491564) = 0
	*memmap.PtrUint32(0x5D4594, 2491572) = v5
	nox_xxx_getUnitsInRect_517C10(&a1, func(obj, data unsafe.Pointer) {
		sub_5494C0((*float32)(obj), int32(uintptr(data)))
	}, p3)
	return int32(int32(*memmap.PtrUint32(0x5D4594, 2491564)))
}

func nox_xxx_strikeStoneGolem_5497E0(p1 unsafe.Pointer) int32 {
	*memmap.PtrUint32(0x5D4594, 2491560) = 0
	return nox_xxx_sendEquakeAfterGolem_549800(p1)
}

func nox_xxx_sendEquakeAfterGolem_549800(p1 unsafe.Pointer) int32 {
	obj1 := AsObjectP(p1)
	v1 := (*float2)(unsafe.Pointer(&obj1.PosVec))
	ud := obj1.UpdateData
	def := unsafe.Pointer(asMonsterUpdate(ud).MonsterDef)
	v2 := float64(asMonsterDef(def).MeleeAttackRange112) + float64(obj1.Shape.Circle.R)
	*memmap.PtrUint32(0x5D4594, 2491576) = 0
	v5 := float32(v2 + float64(*memmap.PtrFloat32(0x587000, 287328)))
	nox_xxx_unitsGetInCircle_517F90(v1, float32(v5), func(obj, data unsafe.Pointer) {
		nox_xxx_monsterAttackAreaDamage_549860(int32(uintptr(obj)), data)
	}, p1)
	nox_xxx_earthquakeSend_4D9110(&v1.field_0, 30)
	return int32(int32(*memmap.PtrUint32(0x5D4594, 2491576)))
}

func nox_xxx_strikeMechGolem_549960(p1 unsafe.Pointer) int32 {
	*memmap.PtrUint32(0x5D4594, 2491560) = 1
	return nox_xxx_sendEquakeAfterGolem_549800(p1)
}

func sub_549E00(a1 int32) int32 {
	p1 := intPtr(a1)
	pos := unsafe.Pointer(&AsObjectP(p1).PosVec)
	nox_xxx_mapPushUnitsAround_52E040((*types.Pointf)(pos), 150.0, 10.0, 150.0, (*nox_object_t)(p1), nil, 0)
	nox_xxx_mapDamageUnitsAround_4E25B0((*float32)(pos), 150.0, 10.0, 148, 7, (*nox_object_t)(p1), nil)
	nox_xxx_netSparkExplosionFx_5231B0((*float32)(pos), int8(255-256))
	nox_xxx_aud_501960(42, (*nox_object_t)(p1), 0, 0)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	return 1
}

func sub_549E70(a1 *server.Object) int32 {
	nox_xxx_netSendPointFx_522FF0(int8(129-256), (*float2)(unsafe.Pointer(&a1.PosVec)))
	return 1
}

func sub_54A250(a1 *server.Object) int32 {
	nox_xxx_netSendPointFx_522FF0(int8(129-256), (*float2)(unsafe.Pointer(&a1.PosVec)))
	return 1
}

func nox_xxx_findObjectAtCursor_54AF40(a1p *nox_object_t) *nox_object_t {
	p1 := unsafe.Pointer(a1p)
	ud := AsObjectP(p1).UpdateData
	v1 := unsafe.Pointer(asPlayerUpdate(ud).Player)
	var a1a float2
	a1a.field_0 = float32(float32(float64(int32(uint32(AsPlayerP(v1).CursorVec.X)))))
	v2 := float64(int32(uint32(AsPlayerP(v1).CursorVec.Y)))
	dword_5d4594_2491592 = uint32(uintptr(p1))
	a1a.field_4 = float32(float32(v2))
	*memmap.PtrUint32(0x5D4594, 2491596) = 0
	*memmap.PtrUint32(0x5D4594, 2491600) = 0
	nox_xxx_unitsGetInCircle_517F90(&a1a, 100.0, func(obj, data unsafe.Pointer) {
		nox_xxx_playerCursorScanFn_54AFB0(int32(uintptr(obj)), (*float32)(data))
	}, unsafe.Pointer(&a1a))
	return (*nox_object_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 2491596))))
}

func nox_xxx_dieGameBall_54E620(a1 int32) int32 {
	return sub_417F50(a1)
}

func sub_54E810(a1 int32, a2 *float2, a3 int32) int32 {
	var a3a [4]int32
	a3a[0] = a1
	a3a[1] = 0
	a3a[2] = a3
	a3a[3] = int32(uintptr(unsafe.Pointer(a2)))
	sub_517B70(a2, func(obj, data unsafe.Pointer) {
		sub_54E850(int32(uintptr(obj)), int32(uintptr(data)))
	}, unsafe.Pointer(&a3a[0]))
	return a3a[1]
}

func sub_54EF00(a3 *float32) int32 {
	p3 := unsafe.Pointer(a3)
	pt := (*float2)(p3)
	x := float32(pt.field_0)
	y := float32(pt.field_4)
	*memmap.PtrUint32(0x5D4594, 2491708) = 0
	var a1 float4
	a1.field_0 = float32(float32(float64(x) - 15.0))
	a1.field_4 = float32(float32(float64(y) - 15.0))
	a1.field_8 = float32(float32(float64(x) + 15.0))
	a1.field_C = float32(float32(float64(y) + 15.0))
	nox_xxx_getUnitsInRect_517C10(&a1, func(obj, data unsafe.Pointer) {
		sub_54EF60((*float32)(obj), (*float2)(data))
	}, p3)
	return int32(int32(*memmap.PtrUint32(0x5D4594, 2491708)))
}

func sub_54FBF0(a3 int32) int32 {
	p3 := intPtr(a3)
	x := AsObjectP(p3).PosVec.X
	y := AsObjectP(p3).PosVec.Y
	var a1 float4
	a1.field_0 = float32(float32(float64(x) - 350.0))
	a1.field_4 = float32(float32(float64(y) - 350.0))
	a1.field_8 = float32(float32(float64(x) + 350.0))
	v1 := float64(y) + 350.0
	*memmap.PtrUint32(0x5D4594, 2491764) = 0
	a1.field_C = float32(float32(v1))
	nox_xxx_getUnitsInRect_517C10(&a1, func(obj, data unsafe.Pointer) {
		nox_xxx_unitIsAttackReachable_54FC50(int32(uintptr(obj)), int32(uintptr(data)))
	}, p3)
	return int32(int32(*memmap.PtrUint32(0x5D4594, 2491764)))
}

func sub_550280(a1 *float2, a2, a3 float32, a4 int32, a5 int32, a6 *float2, a7 *float2) int32 {
	// Match Game.exe 0x550280 under x87 control word 0x0e7f (_PC_53 | _RC_CHOP).
	c707 := float64(math.Float32frombits(0x3f350481)) // 0x583a18
	dx := fpu.Sub(float64(a6.field_0), float64(a1.field_0))
	dy := fpu.Sub(float64(a6.field_4), float64(a1.field_4))
	v7 := fpu.Mul(fpu.Mul(fpu.Add(dx, dy), c707), c707)
	if v7 < float64(a2) {
		if a4 == 0 {
			return 0
		}
		v7 = float64(a2)
	}
	if v7 > float64(a3) {
		if a5 == 0 {
			return 0
		}
		v7 = float64(a3)
	}
	a7.field_0 = fpu.F32(fpu.Add(v7, float64(a1.field_0)))
	a7.field_4 = fpu.F32(fpu.Add(v7, float64(a1.field_4)))
	return 1
}

func sub_5502F0(a1 *float2, a2, a3 float32, a4, a5 int32, a6, a7 *float2) int32 {
	// Match Game.exe 0x5502F0 under x87 control word 0x0e7f (_PC_53 | _RC_CHOP).
	c707 := float64(math.Float32frombits(0x3f350481)) // 0x583a18
	c23 := float64(float32(23.0))                     // 0x583a04
	t0 := fpu.Sub(float64(a6.field_0), fpu.Add(float64(a1.field_0), c23))
	t1 := fpu.Mul(fpu.Sub(float64(a6.field_4), float64(a1.field_4)), c707)
	t2 := fpu.Mul(t0, c707)
	v7 := fpu.Sub(c23, fpu.Mul(fpu.Sub(t1, t2), c707))
	if v7 < float64(a2) {
		if a4 == 0 {
			return 0
		}
		v7 = float64(a2)
	}
	if v7 > float64(a3) {
		if a5 == 0 {
			return 0
		}
		v7 = float64(a3)
	}
	a7.field_0 = fpu.F32(fpu.Add(v7, float64(a1.field_0)))
	a7.field_4 = fpu.F32(fpu.Add(fpu.Sub(c23, v7), float64(a1.field_4)))
	return 1
}

func sub_551780(a1 *float4, a2, a3, a4 float32, a5 *float2, a6 int32) int32 {
	v7 := float64(a1.field_4) - float64(a1.field_C)
	if v7 == 0.0 {
		return 0
	}
	v10 := float32((float64(a4) - float64(a1.field_C)) / v7)
	if v10 < 0.0 && a6 == 0 {
		return 0
	}
	if v10 > 1.0 {
		return 0
	}
	v8 := float64(a2) - float64(a3)
	if v8 == 0.0 {
		return 0
	}
	v11 := float32(((1.0-float64(v10))*float64(a1.field_8) + float64(v10)*float64(a1.field_0) - float64(a3)) / v8)
	if v11 < 0.0 || v11 > 1.0 {
		return 0
	}
	a5.field_4 = a4
	a5.field_0 = float32(float32((1.0-float64(v11))*float64(a3) + float64(v11)*float64(a2)))
	return 1
}

func sub_551870(a1 *float4, a2, a3, a4 float32, a5 *float2, a6 int32) int32 {
	v7 := float64(a1.field_0) - float64(a1.field_8)
	if v7 == 0.0 {
		return 0
	}
	v10 := float32((float64(a2) - float64(a1.field_8)) / v7)
	if v10 < 0.0 && a6 == 0 {
		return 0
	}
	if v10 > 1.0 {
		return 0
	}
	v8 := float64(a3) - float64(a4)
	if v8 == 0.0 {
		return 0
	}
	v11 := float32(((1.0-float64(v10))*float64(a1.field_C) + float64(v10)*float64(a1.field_4) - float64(a4)) / v8)
	if v11 < 0.0 || v11 > 1.0 {
		return 0
	}
	a5.field_0 = a2
	a5.field_4 = float32(float32((1.0-float64(v11))*float64(a4) + float64(v11)*float64(a3)))
	return 1
}

func sub_551A90(a1 *float2, a2 *float4) int32 {
	return bool2Cint(float64(a1.field_0) >= float64(a2.field_0) &&
		float64(a1.field_0) <= float64(a2.field_8) &&
		float64(a1.field_4) >= float64(a2.field_4) &&
		float64(a1.field_4) <= float64(a2.field_C))
}

func nox_xxx_protect_56F240() int32 {
	return sub_56FF80(1, -1)
}

func nox_xxx_j_inventoryNameSignInit_467460() int32 {
	return nox_xxx_inventoryNameSignInit_4671E0()
}
