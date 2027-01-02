package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/fpu"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// Functions of sudden death initialization, tile lookups and teleport checks, sine and cosine
// tables, cloth defense modifiers, item durability and shield damage, direction octant tests,
// unit teleports, door auto-close, fist collisions, homing targets, generator initialization, and
// protection PRNG state, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func sub_40A970() {
	*memmap.PtrUint32(0x5D4594, 3520) = gameFrame()
	*memmap.PtrUint32(0x5D4594, 3536) = 0
	v3 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("SuddenDeathPlayerThreshold")))
	*memmap.PtrUint32(0x5D4594, 3476) = uint32(nox_float2int(float32(v3)))
	v4 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("SuddenDeathLifeTime")))
	*memmap.PtrUint32(0x5D4594, 1392) = uint32(nox_float2int(float32(v4)))
	for i := nox_common_playerInfoGetFirst_416EA0(); i != nil; i = nox_common_playerInfoGetNext_416EE0(i) {
		if AsPlayerP(unsafe.Pointer(i)).Field3680&0x100 != 0 {
			nox_xxx_playerUnsetStatus_417530(i, 256)
		}
	}
	nox_common_gameFlags_unset_40A540(0x4000000)
}

func nox_xxx_tileNFromPoint_411160(a1 *float2) int32 {
	p1 := (*types.Pointf)(unsafe.Pointer(a1))
	x := p1.X
	y := p1.Y
	v12 := float32((float64(x) + 11.5) * 0.021739131)
	v13 := float32((float64(y) + 11.5) * 0.021739131)
	i := int(nox_float2int(float32(v12)))
	j := int(nox_float2int(float32(v13)))
	v14 := float32(float64(x) + 11.5)
	v15 := float32(float64(y) + 11.5)
	v4 := int32(nox_float2int(float32(v14))) % 46
	v5 := int32(nox_float2int(float32(v15))) % 46
	if i-1 <= 0 || i >= 127 || j-1 <= 0 || j >= 127 {
		return -1
	}
	rows := unsafe.Slice(ptr_5D4594_2650668, 128)
	var result int32
	var v16 [2]int32
	if v4 <= v5 {
		if 46-v4 <= v5 {
			cell := &unsafe.Slice(rows[i], 128)[j]
			result = cell.field_6
			if f10 := (*int32)(cell.field_10); f10 != nil {
				v16[0] = int32(v4)
				v16[1] = int32(v5 - 23)
				result = sub_411350(f10, &v16[0], result)
			}
		} else {
			cell := &unsafe.Slice(rows[i-1], 128)[j]
			result = cell.field_1
			if f5 := (*int32)(cell.field_5); f5 != nil {
				v16[1] = int32(v5)
				v16[0] = int32(v4 + 23)
				result = sub_411350(f5, &v16[0], result)
			}
		}
	} else if 46-v4 <= v5 {
		cell := &unsafe.Slice(rows[i], 128)[j]
		result = cell.field_1
		if f5 := (*int32)(cell.field_5); f5 != nil {
			v16[1] = int32(v5)
			v16[0] = int32(v4 - 23)
			result = sub_411350(f5, &v16[0], result)
		}
	} else {
		cell := &unsafe.Slice(rows[i], 128)[j-1]
		result = cell.field_6
		if f10 := (*int32)(cell.field_10); f10 != nil {
			v16[0] = int32(v4)
			v16[1] = int32(v5 + 23)
			result = sub_411350(f10, &v16[0], result)
		}
	}
	return result
}

func nox_xxx_mapTileAllowTeleport_411A90(a1 *float2) int32 {
	if memmap.Int32(0x587000, 26520) == -1 {
		for i := uint32(0); i < 176; i++ {
			name := GoString((*int8)(unsafe.Pointer(&nox_tile_defs_arr[i].name[0])))
			switch name {
			case "WaterNoTeleport":
				*memmap.PtrUint32(0x587000, 26516) = i
			case "WaterDeepNoTeleport":
				*memmap.PtrUint32(0x587000, 26520) = i
			case "WaterShallowNoTeleport":
				*memmap.PtrUint32(0x587000, 26524) = i
			case "WaterSwampDeepNoTeleport":
				*memmap.PtrUint32(0x587000, 26528) = i
			case "WaterSwampShallowNoTeleport":
				*memmap.PtrUint32(0x587000, 26532) = i
			}
		}
	}
	v3 := uint32(nox_xxx_tileNFromPoint_411160(a1))
	return bool2Cint(v3 == memmap.Uint32(0x587000, 26516) ||
		v3 == memmap.Uint32(0x587000, 26520) ||
		v3 == memmap.Uint32(0x587000, 26524) ||
		v3 == memmap.Uint32(0x587000, 26528) ||
		v3 == memmap.Uint32(0x587000, 26532))
}

func nox_xxx_initSinCosTables_414C90() int8 {
	v0 := int64(memmap.Uint8(0x5D4594, 371240))
	if v0 == 0 {
		*memmap.PtrUint8(0x5D4594, 371240) = 1
		scaleSin := *memmap.PtrFloat64(0x581450, 7200)
		for i := 0; i < 4096; i++ {
			val := int64(math.Sin(float64(i)*0.0015339808) * scaleSin)
			*memmap.PtrUint32(0x85B3FC, 12260+4*uintptr(i)) = uint32(val)
		}
		scaleAcos := *memmap.PtrFloat64(0x581450, 7184)
		for i := 0; i < 8192; i++ {
			v0 = int64(math.Acos(float64(i)*0.00024414062-1.0) * scaleAcos)
			*memmap.PtrUint32(0x5D4594, 338472+4*uintptr(i)) = uint32(v0)
		}
	}
	return int8(v0)
}

func sub_415BD0(a1 *server.Object) float64 {
	obj := a1
	if uint32(obj.ObjClass)&0x2000000 != 0 {
		if v1 := nox_xxx_equipClothFindDefByTT_413270(int32(obj.TypeInd)); v1 != nil {
			return float64((*server.Modifier)(v1).DamageCoeffOrArmor64)
		}
	}
	return 0.0
}

func nox_xxx_itemApplyDefendEffect_415C00(a1 int32) float64 {
	p := intPtr(a1)
	if uint32(AsObjectP(p).ObjClass)&0x2000000 == 0 {
		return 0.0
	}
	v1 := AsObjectP(p).InitData
	v2 := nox_xxx_equipClothFindDefByTT_413270(int32(AsObjectP(p).TypeInd))
	if v2 == nil {
		return 0.0
	}
	v6 := float32((*server.Modifier)(v2).DamageCoeffOrArmor64)
	if v4 := (*server.ModifierInitData)(v1).Modifiers[0]; v4 != nil {
		if v5 := v4.Defend76.Fnc; v5 != nil {
			v5.Func()(v4, uintptr(uint32(a1)), 0, uintptr(uint32(a1)), 0, unsafe.Pointer(&v6))
		}
	}
	return float64(v6)
}

func nox_xxx_playerDamageItems_4E2180(a1, a2, a3, a4, a5 int32) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v6 := uint32(obj1.ObjClass)
	var v10 float32
	if v6&4 != 0 {
		v10 = math.Float32frombits((*server.PlayerUpdateData)(obj1.UpdateData).Field57)
	} else {
		if v6&2 == 0 || byte(obj1.ObjSubClass)&0x10 == 0 {
			return
		}
		v10 = math.Float32frombits((*server.MonsterUpdateData)(obj1.UpdateData).Field518)
	}
	for v7 := unsafe.Pointer(AsObjectP(p1).InvFirstItem); v7 != nil; v7 = unsafe.Pointer(AsObjectP(v7).InvNextItem) {
		if uint32(AsObjectP(v7).ObjClass)&0x2000000 != 0 && uint32(AsObjectP(v7).ObjFlags)&0x100 != 0 {
			it := int32(uintptr(v7))
			// Match Game.exe 0x4E21DF..0x4E21F1 under x87 control word 0x0e7f.
			v11 := fpu.F32(fpu.Mul(fpu.Div(nox_xxx_itemApplyDefendEffect_415C00(it), float64(v10)), float64(a4)))
			nox_xxx_equipDamage_4E16D0(it, a1, a2, a3, v11, a5)
		}
	}
}

func sub_4E2220(a1 *server.Object) float64 {
	v5 := float32(1.0)
	for v1 := unsafe.Pointer(a1.InvFirstItem); v1 != nil; v1 = unsafe.Pointer(AsObjectP(v1).InvNextItem) {
		if uint32(AsObjectP(v1).ObjClass)&0x2000000 != 0 && uint8(AsObjectP(v1).Material)&0x10 != 0 && uint32(AsObjectP(v1).ObjFlags)&0x100 != 0 {
			if sub_4133D0((*nox_object_t)(v1)) == 0 {
				var v3 float64
				if uint32(AsObjectP(v1).ObjSubClass)&0x2000000 != 0 {
					v3 = float64(memmap.Float32(0x587000, 201108))
				} else {
					v3 = float64(sub_415BD0((*server.Object)(v1)))
				}
				// Match Game.exe 0x4E2274..0x4E2278 under x87 control word 0x0e7f.
				v5 = fpu.F32(fpu.Add(v3, float64(v5)))
			}
		}
	}
	return float64(v5)
}

func sub_4E2330(a1, a2, a3, a4 int32, a5 float32, a6 int32) int32 {
	p1 := intPtr(a1)
	var item unsafe.Pointer
	for i := unsafe.Pointer(AsObjectP(p1).InvFirstItem); i != nil; i = unsafe.Pointer(AsObjectP(i).InvNextItem) {
		if uint32(AsObjectP(i).ObjFlags)&0x100 != 0 && uint32(a4)&uint32(AsObjectP(i).ObjSubClass) != 0 {
			item = i
			break
		}
	}
	v7 := a3
	if a3 == 0 {
		v7 = a2
	}
	nox_xxx_equipDamage_4E16D0(int32(uintptr(item)), a1, a2, v7, a5, a6)
	if item == nil {
		return 0
	}
	if uint32(AsObjectP(item).ObjFlags)&0x20 == 0 {
		return 0
	}
	if uint8(AsObjectP(p1).ObjClass)&4 != 0 {
		nox_xxx_playerSetState_4FA020((*nox_object_t)(p1), 13)
	} else {
		nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))
	}
	return 1
}

func sub_4E6CE0(a1, a2 *float2) int32 {
	p1 := (*types.Pointf)(unsafe.Pointer(a1))
	p2 := (*types.Pointf)(unsafe.Pointer(a2))
	// Match Game.exe 0x4E6CE8..0x4E6D58 under x87 control word 0x0e7f and exact .rdata float32 slopes.
	dx := fpu.F32(fpu.Sub(float64(p2.X), float64(p1.X)))
	dy := fpu.F32(fpu.Sub(float64(p2.Y), float64(p1.Y)))
	dword_5d4594_1565628 = uint32(math.Float32bits(dx))
	dword_5d4594_1565632 = uint32(math.Float32bits(dy))
	c583bf0 := float64(math.Float32frombits(0x3ed37a5f))
	c583bec := float64(math.Float32frombits(0x401af288))
	c583be8 := float64(math.Float32frombits(0xc01af288))
	c583be4 := float64(math.Float32frombits(0xbed37a5f))
	f652 := fpu.F32(fpu.Sub(fpu.Mul(float64(dx), c583bf0), float64(dy)))
	*memmap.PtrFloat32(0x5D4594, 1565652) = f652
	v2 := fpu.Sub(fpu.Mul(float64(dx), c583bec), float64(dy))
	*memmap.PtrFloat32(0x5D4594, 1565656) = fpu.F32(v2)
	f636 := fpu.F32(fpu.Sub(fpu.Mul(float64(dx), c583be8), float64(dy)))
	*memmap.PtrFloat32(0x5D4594, 1565636) = f636
	f708 := fpu.F32(fpu.Sub(fpu.Mul(float64(dx), c583be4), float64(dy)))
	*memmap.PtrFloat32(0x5D4594, 1567708) = f708
	var mask uint32
	if !(f652 < 0.0) {
		mask |= 8
	}
	if !(v2 < 0.0) {
		mask |= 4
	}
	if !(f636 < 0.0) {
		mask |= 2
	}
	if f708 >= 0.0 {
		mask |= 1
	}
	*memmap.PtrUint32(0x5D4594, 1565640) = mask
	switch mask {
	case 0:
		return 2
	case 2:
		return 6
	case 3:
		return 4
	case 4:
		return 10
	case 0xB:
		return 5
	case 0xC:
		return 8
	case 0xD:
		return 9
	case 0xF:
		return 1
	default:
		return 0
	}
}

func nox_server_testTwoPointsAndDirection_4E6E50(a1 *float2, a2 int32, a3 *float2) int32 {
	var v5 [2]int32
	nox_xxx_xferIndexedDirection_509E20(a2, (*int2)(unsafe.Pointer(&v5[0])))
	v3 := int(v5[1] + v5[0] + 2*v5[1] + 4)
	oct := int(sub_4E6CE0(a1, a3))
	return int32(memmap.Uint32(0x587000, uintptr(202504+4*(oct+16*v3))))
}

func nox_xxx_teleportToMB_4E7190(a1 *uint8, a2 *float32) {
	p1 := unsafe.Pointer(a1)
	if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p1), 14) == 0 && uint8(AsObjectP(p1).ObjFlags)&2 == 0 &&
		(!nox_common_gameFlags_check_40A5C0(4096) || uint8(AsObjectP(p1).ObjClass)&2 == 0 || uint8(AsObjectP(p1).ObjSubClass)&8 == 0) &&
		(nox_common_gameFlags_check_40A5C0(2048) || uint8(AsObjectP(p1).ObjClass)&6 != 0) {
		nox_xxx_unitMove_4E7010((*nox_object_t)(p1), (*float2)(unsafe.Pointer(a2)))
	}
}

func nox_xxx_fnFindCloseDoors_4E8340(a1 *float32, a2 *ntype.Point32) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	if byte(obj1.ObjClass)&0x80 != 0 {
		v2 := (*server.DoorUpdateData)(obj1.UpdateData)
		pt := a2
		if v2.GridX == int32(pt.X) && v2.GridY == int32(pt.Y) {
			v2.Lock = 0
			if nox_common_gameFlags_check_40A5C0(4096) {
				sub_4E8390(int32(uintptr(p1)))
			}
		}
	}
}

func sub_4E86E0(a1 *server.Object, a2 *float32) {
	if a1 == nil || a2 == nil {
		return
	}
	obj1 := a1
	p2 := unsafe.Pointer(a2)
	obj2 := AsObjectP(p2)
	v12 := obj1.Mass
	v10 := obj2.Mass
	v8 := v10 + v12
	if v8 == 0 && v10 == 0 && v12 == 0 {
		qnan := math.Float32frombits(0xFFC00000)
		obj1.VelVec.X = qnan
		obj1.VelVec.Y = qnan
		obj2.VelVec.Y = qnan
		obj2.VelVec.X = qnan
		return
	}
	v4 := float64(v12-v10) / float64(v8)
	v9 := (v10 + v10) / v8
	x1 := obj1.VelVec.X
	y1 := obj1.VelVec.Y
	x2 := obj2.VelVec.X
	y2 := obj2.VelVec.Y
	v5 := float64(y1)*v4 + float64(v9)*float64(y2)
	v6 := float64(v10-v12) / float64(v8)
	v7 := float64(v12+v12) / float64(v8)
	v11 := float32(v6*float64(x2) + v7*float64(x1))
	v13 := float32(v6*float64(y2) + v7*float64(y1))
	obj1.VelVec.X = float32(float64(x1)*v4 + float64(v9)*float64(x2))
	obj1.VelVec.Y = float32(v5)
	obj2.VelVec.Y = v13
	obj2.VelVec.X = v11
}

func nox_xxx_collideFist_4EADF0(a1, a2 int32) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	if obj1.ZVal <= 0.0 && a2 != 0 {
		p2 := intPtr(a2)
		v3 := int32(int32(*(*uint32)(obj1.UpdateData)))
		v2 := int32(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))))
		callObjDamage262(AsObjectP(p2).Damage, a2, v2, a1, v3, 2)
	}
}

func sub_4EB250(a1 int32) int32 {
	type homingProjUpdateData struct {
		_      [12]byte
		Ignore uint32
		_      [8]byte
		State  uint8
	}
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v2 := (*homingProjUpdateData)(obj1.UpdateData)
	dword_5d4594_1567928 = 0
	*memmap.PtrUint32(0x5D4594, 1567932) = v2.Ignore
	*memmap.PtrUint32(0x5D4594, 1567840) = uint32(uintptr(unsafe.Pointer(AsObjectP(p1).ObjOwner)))
	*memmap.PtrUint32(0x5D4594, 1567924) = uint32(a1)
	*memmap.PtrUint32(0x5D4594, 1567836) = 1259902592
	x := obj1.PosVec.X
	y := obj1.PosVec.Y
	var a1a float4
	a1a.field_0 = float32(x - 400.0)
	a1a.field_4 = float32(y - 400.0)
	a1a.field_8 = float32(x + 400.0)
	a1a.field_C = float32(y + 400.0)
	nox_xxx_getUnitsInRect_517C10(&a1a, func(obj, data unsafe.Pointer) {
		sub_4EB340((*float32)(obj), (*types.Pointf)(data))
	}, unsafe.Pointer(&obj1.PosVec))
	result := int32(dword_5d4594_1567928)
	if result != 0 {
		v2.State = 2
		pt := intPtr(result)
		v4 := float64(AsObjectP(pt).PosVec.X - x)
		v5 := float64(AsObjectP(pt).PosVec.Y - y)
		v8 := float32(v5)
		q := math.Float64frombits(uint64(qword_581450_10176))
		v6 := float32(math.Sqrt(v5*float64(v8)+v4*v4) + q)
		spd := float64(obj1.SpeedCur)
		obj1.VelVec.X = float32(v4 * spd / float64(v6))
		obj1.VelVec.Y = float32(float64(v8) * spd / float64(v6))
	}
	return result
}

func sub_4EB340(a1 *float32, a2 *types.Pointf) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	if uint32(obj1.ObjClass)&0x20006 != 0 {
		if uint32(obj1.ObjFlags)&0x8020 == 0 &&
			nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p1), 0) == 0 &&
			uint32(uintptr(p1)) != memmap.Uint32(0x5D4594, 1567840) &&
			uint32(uintptr(p1)) != memmap.Uint32(0x5D4594, 1567932) {
			if nox_xxx_mapCheck_537110((*nox_object_t)(p1), (*nox_object_t)(intPtr(int32(memmap.Int32(0x5D4594, 1567924))))) != 0 {
				p2 := a2
				v2 := float64(p2.X - obj1.PosVec.X)
				v3 := float64(p2.Y - obj1.PosVec.Y)
				v4 := v3*v3 + v2*v2
				if v4 <= 160000.0 && v4 < float64(memmap.Float32(0x5D4594, 1567836)) {
					*memmap.PtrFloat32(0x5D4594, 1567836) = float32(v4)
					dword_5d4594_1567928 = uint32(uintptr(p1))
				}
			}
		}
	}
}

func nox_xxx_unitInitGenerator_4F0590(a1 *server.Object) int32 {
	type generatorInitData struct {
		_        [83]byte
		MaxRates [4]byte
		MaxCount byte
	}
	obj1 := a1
	v1 := (*generatorInitData)(obj1.UpdateData)
	switch v1.MaxRates[int(nox_xxx_getQuestStage_51A930())] {
	case 0:
		v1.MaxCount = uint8(int64(nox_xxx_gamedataGetFloat_419D40(internCStr("GeneratorMaxActiveCreaturesHigh"))))
	case 1:
		v1.MaxCount = uint8(int64(nox_xxx_gamedataGetFloat_419D40(internCStr("GeneratorMaxActiveCreaturesNormal"))))
	case 2:
		v1.MaxCount = uint8(int64(nox_xxx_gamedataGetFloat_419D40(internCStr("GeneratorMaxActiveCreaturesLow"))))
	case 3:
		v1.MaxCount = uint8(int64(nox_xxx_gamedataGetFloat_419D40(internCStr("GeneratorMaxActiveCreaturesSingular"))))
	}
	result := int32(int32(uint32(obj1.ObjSubClass)))
	switch {
	case result&1 != 0:
		result = nox_xxx_mathDirection4ToAngle_509E90(0)
		a1.Direction1 = server.Dir16(uint16(result))
	case result&2 != 0:
		result = nox_xxx_mathDirection4ToAngle_509E90(2)
		a1.Direction1 = server.Dir16(uint16(result))
	case result&4 != 0:
		result = nox_xxx_mathDirection4ToAngle_509E90(8)
		a1.Direction1 = server.Dir16(uint16(result))
	case result&8 != 0:
		result = nox_xxx_mathDirection4ToAngle_509E90(6)
		a1.Direction1 = server.Dir16(uint16(result))
	}
	a1.Direction2 = server.Dir16(uint16(obj1.Direction1))
	return result
}

func nox_xxx_unkDoubleSmth_56FE30() float64 {
	*memmap.PtrUint64(0x5D4594, 2516412) = memmap.Uint64(0x5D4594, 2516404)
	*memmap.PtrUint64(0x5D4594, 2516404) = memmap.Uint64(0x5D4594, 2516396)
	*memmap.PtrUint32(0x5D4594, 2516396) = memmap.Uint32(0x5D4594, 2516388)
	*memmap.PtrUint32(0x5D4594, 2516400) = memmap.Uint32(0x5D4594, 2516392)
	v0 := *memmap.PtrFloat64(0x5D4594, 2516388)**memmap.PtrFloat64(0x581450, 11376) +
		*memmap.PtrFloat64(0x5D4594, 2516404)**memmap.PtrFloat64(0x581450, 11368) +
		*memmap.PtrFloat64(0x5D4594, 2516412)**memmap.PtrFloat64(0x581450, 11360) +
		*memmap.PtrFloat64(0x5D4594, 2516412)**memmap.PtrFloat64(0x581450, 11352) +
		*memmap.PtrFloat64(0x5D4594, 2516420)
	*memmap.PtrFloat64(0x5D4594, 2516388) = v0 - v0
	*memmap.PtrFloat64(0x5D4594, 2516420) = v0 * *memmap.PtrFloat64(0x581450, 11344)
	return float64(*memmap.PtrFloat64(0x5D4594, 2516388))
}

func sub_56FF00(a1 int32) {
	v1 := uint32(a1)
	if v1 == 0 {
		v1 = 0xFFFFFFFF
	}
	scale := *memmap.PtrFloat64(0x581450, 11344)
	for off := uintptr(2516388); off < 2516428; off += 8 {
		v3 := (((v1 << 13) ^ v1) >> 17) ^ (v1 << 13) ^ v1
		v1 = (32 * v3) ^ v3
		*memmap.PtrFloat64(0x5D4594, off) = float64(v1) * scale
	}
	for v4 := 19; v4 != 0; v4-- {
		nox_xxx_unkDoubleSmth_56FE30()
	}
	dword_5d4594_2516380 = 0
	*memmap.PtrUint32(0x5D4594, 2516376) = 99
	dword_5d4594_2516372 = 100
}
