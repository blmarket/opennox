package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/fpu"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/funcptr"
	"github.com/opennox/opennox/v1/internal/gamenet"
	"github.com/opennox/opennox/v1/server"
)

type radiusCallbackFunc = funcptr.Callback[func(obj int32, arg uint32)]

var (
	radiusCbSub538510 = funcptr.New("sub_538510", func(obj int32, arg uint32) {
		sub_538510(obj, int32(arg))
	})
	radiusCbSub5386A0 = funcptr.New("sub_5386A0", func(obj int32, arg uint32) {
		sub_5386A0(obj, int32(arg))
	})
)

func nox_xxx_updateSentryGlobe_510E60(a1 int32) int32 {
	p1 := intPtr(a1)
	result := int32(AsObjectP(p1).ObjFlags)
	v2 := (*sentryUpdateData295)(AsObjectP(p1).UpdateData)
	if result >= 0 {
		AsObjectP(p1).Field125 = nil
		AsObjectP(p1).InvNextItem = AsObjectP(u32Ptr(uint32(dword_5d4594_2386564)))
		if dword_5d4594_2386564 != 0 {
			AsObjectP(u32Ptr(uint32(dword_5d4594_2386564))).Field125 = AsObjectP(p1)
		}
		dword_5d4594_2386564 = uint32(a1)
		result = int32(uint32(AsObjectP(p1).ObjFlags) | 0x80000000)
		AsObjectP(p1).ObjFlags = object.Flags(uint32(result))
	}
	if uint8(AsObjectP(p1).ObjFlags)&0x20 != 0 {
		result = int32(uintptr(unsafe.Pointer(nox_xxx_sentryUpdateList_510FD0((*uint32)(p1)))))
	}
	if uint32(AsObjectP(p1).ObjFlags)&0x1000000 != 0 {
		var a1a, v10 float4
		var a2 float2
		a1a.field_0 = float32(AsObjectP(p1).PosVec.X)
		a1a.field_4 = float32(AsObjectP(p1).PosVec.Y)
		ang := float64(v2.Angle)
		a1a.field_8 = float32(math.Cos(ang)*600.0 + float64(AsObjectP(p1).PosVec.X))
		a1a.field_C = float32(math.Sin(ang)*600.0 + float64(AsObjectP(p1).PosVec.Y))
		if nox_xxx_mapTraceRay_535250(&a1a, &a2, nil, 5) != 0 {
			AsObjectP(p1).Pos39.X = float32(a1a.field_8)
			AsObjectP(p1).Pos39.Y = float32(a1a.field_C)
		} else {
			AsObjectP(p1).Pos39.X = float32(a2.field_0)
			AsObjectP(p1).Pos39.Y = float32(a2.field_4)
			a1a.field_8 = a2.field_0
			a1a.field_C = a2.field_4
		}
		v2.Angle = v2.Speed + v2.Angle
		if float64(a1a.field_0) >= float64(a1a.field_8) {
			v10.field_8 = a1a.field_0
			v10.field_0 = a1a.field_8
		} else {
			v10.field_0 = a1a.field_0
			v10.field_8 = a1a.field_8
		}
		if float64(a1a.field_4) >= float64(a1a.field_C) {
			v10.field_C = a1a.field_4
			v10.field_4 = a1a.field_C
		} else {
			v10.field_4 = a1a.field_4
			v10.field_C = a1a.field_C
		}
		args, freeArgs := alloc.New(sentryArgs{})
		defer freeArgs()
		line, freeLine := alloc.New(float4{})
		defer freeLine()
		args.Source = uint32(a1)
		args.Line = line
		c295_getUnitsInRect_sentry(&v10, unsafe.Pointer(args))
	} else {
		v2.Angle = v2.BaseAngle
	}
	return int32(result)
}

func sub_511100(a1 int32) {
	v2 := unsafe.Pointer(nox_common_playerInfoFromNum_417090(int(a1)))
	v4 := float64(AsPlayerP(v2).Field10)
	v9 := float32(float64(AsPlayerP(v2).Pos3632Vec.X) - v4)
	v13 := float32(float64(AsPlayerP(v2).Field12))
	v10 := AsPlayerP(v2).Pos3632Vec.Y - v13
	v11 := float32(v4 + float64(AsPlayerP(v2).Pos3632Vec.X))
	i := v13 + AsPlayerP(v2).Pos3632Vec.Y
	for v3 := u32Ptr(uint32(dword_5d4594_2386564)); v3 != nil; v3 = unsafe.Pointer(AsObjectP(v3).InvNextItem) {
		if uint32(AsObjectP(v3).ObjFlags)&0x1000000 != 0 {
			var v5 float64
			var v6, v7, v8 float32
			x1, x2 := AsObjectP(v3).PosVec.X, AsObjectP(v3).Pos39.X
			if float64(x1) >= float64(x2) {
				v5 = float64(x1)
				v6 = x2
			} else {
				v5 = float64(x2)
				v6 = x1
			}
			y1, y2 := AsObjectP(v3).PosVec.Y, AsObjectP(v3).Pos39.Y
			if float64(y1) >= float64(y2) {
				v8 = y1
				v7 = y2
			} else {
				v7 = y1
				v8 = y2
			}
			if float64(v9) < v5 && float64(v11) > float64(v6) && float64(v10) < float64(v8) && float64(i) > float64(v7) {
				sub_511250(a1, (*float32)(v3))
			}
		} else {
			ud := (*sentryUpdateData295)(AsObjectP(v3).UpdateData)
			ud.Angle = ud.BaseAngle
		}
	}
}

func nox_xxx_updateObjectsVelocity_5118A0(step float32) int32 {
	if memmap.Uint32(0x5D4594, 2386580) == 0 {
		names := []struct {
			off  uintptr
			name string
		}{
			{2386580, "SmallFlameCleanse"},
			{2386584, "SmallFlameCleanse"},
			{2386588, "MediumFlameCleanse"},
			{2386592, "FlameCleanse"},
			{2386596, "LargeFlameCleanse"},
			{2386600, "SmallBlueFlameCleanse"},
			{2386604, "SmallBlueFlameCleanse"},
			{2386608, "MediumBlueFlameCleanse"},
			{2386612, "BlueFlameCleanse"},
			{2386616, "LargeBlueFlameCleanse"},
		}
		for _, n := range names {
			cs, free_cs := cStr(n.name)
			*memmap.PtrUint32(0x5D4594, n.off) = objectTypeIndByIDC(cs)
			free_cs()
		}
	}
	for i := sub_537740(); i != 0; i = sub_537750((*server.Object)(intPtr(i))) {
		sub_5481C0(i)
	}
	nox_xxx_updateSprings_5113A0()
	result := sub_537740()
	for result != 0 {
		j := intPtr(result)
		if uint8(AsObjectP(j).ObjFlags)&2 != 0 || (uint8(AsObjectP(j).ObjClass)&2 != 0 && nox_xxx_checkMobAction_50A0D0((*nox_object_t)(j), 67) != 0) {
			AsObjectP(j).Pos24.Y = 0
			AsObjectP(j).Pos24.X = 0
			AsObjectP(j).VelVec.Y = 0
			AsObjectP(j).VelVec.X = 0
		} else {
			// Match Game.exe 0x5119dc..0x511a56 under x87 FPU control word
			// 0x0e7f (_PC_53 | _RC_CHOP): ax stays in 53-bit precision while ay
			// spills to float32 at 0x18(%esp), and VelVec/NewPos integrate in
			// 53-bit chop precision before storing to float32.
			var ax float64
			var ay float32
			if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(j), 5) != 0 ||
				nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(j), 25) != 0 ||
				nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(j), 28) != 0 {
				ax = float64(AsObjectP(j).Pos24.X)
				ay = AsObjectP(j).Pos24.Y
			} else {
				ax = fpu.Add(float64(AsObjectP(j).Pos24.X), float64(AsObjectP(j).ForceVec.X))
				ay = fpu.F32(fpu.Add(float64(AsObjectP(j).Pos24.Y), float64(AsObjectP(j).ForceVec.Y)))
			}
			v5 := AsObjectP(j).NewPos.X
			ax = fpu.Sub(ax, fpu.Mul(float64(AsObjectP(j).Float28), float64(AsObjectP(j).VelVec.X)))
			ay = fpu.F32(fpu.Sub(float64(ay), fpu.Mul(float64(AsObjectP(j).VelVec.Y), float64(AsObjectP(j).Float28))))
			AsObjectP(j).VelVec.X = fpu.F32(fpu.Add(fpu.Mul(ax, float64(step)), float64(AsObjectP(j).VelVec.X)))
			AsObjectP(j).VelVec.Y = fpu.F32(fpu.Add(fpu.Mul(float64(ay), float64(step)), float64(AsObjectP(j).VelVec.Y)))
			var v16 float4
			v16.field_0 = float32(v5)
			v16.field_4 = float32(AsObjectP(j).NewPos.Y)
			v16.field_8 = fpu.F32(fpu.Add(fpu.Mul(float64(step), float64(AsObjectP(j).VelVec.X)), float64(AsObjectP(j).NewPos.X)))
			v16.field_C = fpu.F32(fpu.Add(fpu.Mul(float64(step), float64(AsObjectP(j).VelVec.Y)), float64(AsObjectP(j).NewPos.Y)))
			v8 := int8(((uint32(AsObjectP(j).ObjFlags) >> 12) & 4) | 1)
			objType := uint32(AsObjectP(j).TypeInd)
			for off := uintptr(2386580); off < 2386620; off += 4 {
				if objType == memmap.Uint32(0x5D4594, off) {
					v8 = int8(((uint32(AsObjectP(j).ObjFlags) >> 12) & 4) | 0x41)
					break
				}
			}
			if nox_xxx_mapTraceRay_535250(&v16, nil, nil, v8) != 0 {
				AsObjectP(j).NewPos.X = float32(v16.field_8)
				AsObjectP(j).NewPos.Y = float32(v16.field_C)
			}
			if uint32(AsObjectP(j).ObjFlags)&0x4000 == 0 && AsObjectP(j).HealthData != nil &&
				nox_xxx_tileNFromPoint_411160((*float2)(unsafe.Pointer(&AsObjectP(j).NewPos))) == 6 {
				var v15 float2
				nox_xxx_collSysAddCollision_548630(int32(uintptr(j)), 6, &v15)
			}
			v10 := math.Abs(float64(AsObjectP(j).NewPos.X - AsObjectP(j).PosVec.X))
			v11 := math.Abs(float64(AsObjectP(j).NewPos.Y - AsObjectP(j).PosVec.Y))
			if v10 > 0.0099999998 || float64(float32(v11)) > 0.0099999998 {
				nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(j))
				nox_xxx_objectUnkUpdateCoords_4E7290((*nox_object_t)(j))
				nox_xxx_moveUpdateSpecial_517970((*nox_object_t)(j))
			}
		}
		result = sub_537750((*server.Object)(intPtr(result)))
	}
	return result
}

func nox_xxx_monsterWalkTo_514110(obj *nox_object_t, x, y float32) {
	p1 := unsafe.Pointer(obj)
	if int8(uint32(AsObjectP(p1).ObjFlags)>>8) >= 0 && uint8(AsObjectP(p1).ObjClass)&2 != 0 {
		nox_xxx_monsterClearActionStack_50A3A0(obj)
		v4 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 32, internCStr("GAME4_1.c"), 287)
		if v4 != nil {
			(*server.AIStackItem)(v4).Args[0] = uintptr(8)
		}
		res := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 8, internCStr("GAME4_1.c"), 291)
		if res != nil {
			(*server.AIStackItem)(res).Args[0] = uintptr(math.Float32bits(float32(x)))
			(*server.AIStackItem)(res).Args[1] = uintptr(math.Float32bits(float32(y)))
			(*server.AIStackItem)(res).Args[2] = uintptr(0)
		}
	}
}

func nox_xxx_monsterGoPatrol_515680(a1p *nox_object_t, a2p *monsterPatrolArgs295) {
	if a1p == nil {
		return
	}
	p1 := unsafe.Pointer(a1p)
	v2 := AsObjectP(p1).UpdateData
	if uint8(AsObjectP(p1).ObjClass)&2 != 0 && uint32(AsObjectP(p1).ObjFlags)&0x8000 == 0 {
		args := a2p
		var v5 float2
		v5.field_0 = float32(args.X1 - args.X0)
		v5.field_4 = float32(args.Y1 - args.Y0)
		nox_xxx_monsterClearActionStack_50A3A0(a1p)
		v4 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 4, internCStr("GAME4_1.c"), 317)
		if v4 != nil {
			(*server.AIStackItem)(v4).Args[0] = uintptr(math.Float32bits(args.X0))
			(*server.AIStackItem)(v4).Args[1] = uintptr(math.Float32bits(args.Y0))
			(*server.AIStackItem)(v4).Args[2] = uintptr(uint32(nox_xxx_math_509ED0(&v5)))
		}
		asMonsterUpdate(v2).SightRange = args.SightRange
	}
}

func nox_xxx_monsterActionMelee_515A30(a1p *nox_object_t, a2 *float2) {
	if a1p == nil {
		return
	}
	p1 := unsafe.Pointer(a1p)
	if uint8(AsObjectP(p1).ObjClass)&2 != 0 && uint32(AsObjectP(p1).ObjFlags)&0x8000 == 0 && nox_xxx_monsterCanMelee_534220(int32(uintptr(p1))) != 0 {
		nox_xxx_monsterClearActionStack_50A3A0(a1p)
		v3 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 32, internCStr("GAME4_1.c"), 343)
		if v3 != nil {
			(*server.AIStackItem)(v3).Args[0] = uintptr(16)
		}
		nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 16, internCStr("GAME4_1.c"), 347)
		v4 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 51, internCStr("GAME4_1.c"), 348)
		if v4 != nil {
			(*server.AIStackItem)(v4).Args[0] = uintptr(math.Float32bits(float32(sub_534470((*server.Object)(p1))) + AsObjectP(p1).Shape.Circle.R))
			(*server.AIStackItem)(v4).Args[2] = uintptr(math.Float32bits(float32(a2.field_0)))
			(*server.AIStackItem)(v4).Args[3] = uintptr(math.Float32bits(float32(a2.field_4)))
		}
		v5 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 7, internCStr("GAME4_1.c"), 354)
		if v5 != nil {
			(*server.AIStackItem)(v5).Args[0] = uintptr(math.Float32bits(float32(a2.field_0)))
			(*server.AIStackItem)(v5).Args[1] = uintptr(math.Float32bits(float32(a2.field_4)))
			(*server.AIStackItem)(v5).Args[2] = uintptr(0)
		}
	}
}

func nox_xxx_monsterMissileAttack_515B80(a1p *nox_object_t, a2 *float2) {
	if a1p == nil || a2 == nil {
		return
	}
	p1 := unsafe.Pointer(a1p)
	if uint8(AsObjectP(p1).ObjClass)&2 != 0 && uint32(AsObjectP(p1).ObjFlags)&0x8000 == 0 && nox_xxx_monsterCanShoot_534280((*server.Object)(p1)) != 0 {
		nox_xxx_monsterClearActionStack_50A3A0(a1p)
		v3 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 32, internCStr("GAME4_1.c"), 380)
		if v3 != nil {
			(*server.AIStackItem)(v3).Args[0] = uintptr(17)
		}
		v4 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 17, internCStr("GAME4_1.c"), 384)
		if v4 != nil {
			(*server.AIStackItem)(v4).Args[0] = uintptr(math.Float32bits(float32(a2.field_0)))
			(*server.AIStackItem)(v4).Args[1] = uintptr(math.Float32bits(float32(a2.field_4)))
			(*server.AIStackItem)(v4).Args[2] = uintptr(0)
		}
	}
}

func sub_516D00(a1p *nox_object_t) uint32 {
	p1 := unsafe.Pointer(a1p)
	result := uint32(uintptr(p1))
	if p1 != nil && uint8(AsObjectP(p1).ObjClass)&2 != 0 && uint32(AsObjectP(p1).ObjFlags)&0x8000 != 0 {
		ud := AsObjectP(p1).UpdateData
		asMonsterUpdate(ud).StatusFlags = object.MonsterStatus(uint32(asMonsterUpdate(ud).StatusFlags) & 0xFFEFFFFF)
		result = uint32(nox_xxx_mobRaiseZombie_534AB0(int32(uintptr(p1))))
	}
	return result
}

func nox_xxx_loadMonsterBin_517010() int32 {
	nox_monsterBin_head_2386924 = nil
	cs, free_cs := cStr("monster.bin")
	v1 := nox_binfile_open_408CC0(cs, 0)
	free_cs()
	if v1 == nil {
		return 0
	}
	if nox_binfile_cryptSet_408D40(v1, 23) == 0 {
		return 0
	}
	v2, free2 := alloc.New([256]uint8{})
	defer free2()
	for nox_xxx_readStr_517090(v1, &v2[0]) != 0 && nox_xxx_servParseMonsterDef_517170(v1, (*int8)(unsafe.Pointer(&v2[0]))) != 0 {
	}
	nox_binfile_close_408D90(v1)
	return 1
}

func nox_xxx_servParseMonsterDef_517170(a1 *FILE, a2 *int8) int32 {
	v3 := nativeAlloc[nox_monsterDef_t]()
	if v3 == nil {
		return 0
	}
	p3 := unsafe.Pointer(v3)
	cStrcpy(&v3.name[0], a2)
	v10, free10 := alloc.New([256]int8{})
	defer free10()
	p10u := (*uint8)(unsafe.Pointer(&v10[0]))
	csEnd, free_csEnd := cStr("END")
	defer free_csEnd()
	csArena, free_csArena := cStr("ARENA")
	defer free_csArena()
	csSolo, free_csSolo := cStr("SOLO")
	defer free_csSolo()
	csNull, free_csNull := cStr("NULL")
	defer free_csNull()

	for {
		if nox_xxx_readStr_517090(a1, p10u) == 0 || nox_strcmpi(csEnd, &v10[0]) == 0 {
			v3.next = (*nox_monsterDef_t)(nox_monsterBin_head_2386924)
			nox_monsterBin_head_2386924 = p3
			return 1
		}
		if nox_common_gameFlags_check_40A5C0(2048) || nox_common_gameFlags_check_40A5C0(0x200000) {
			if nox_strcmpi(csArena, &v10[0]) == 0 {
				sub_517140(a1)
				continue
			}
			if nox_strcmpi(csSolo, &v10[0]) == 0 {
				continue
			}
		}
		if nox_common_gameFlags_check_40A5C0(0x2000) {
			if nox_strcmpi(csSolo, &v10[0]) == 0 {
				sub_517140(a1)
				continue
			}
			if nox_strcmpi(csArena, &v10[0]) == 0 {
				continue
			}
		}
		v4Off := uintptr(248192)
		for memmap.Uint32(0x587000, v4Off) != 0 {
			if nox_strcmpi((*int8)(u32Ptr(memmap.Uint32(0x587000, v4Off))), &v10[0]) == 0 {
				break
			}
			v4Off += 12
		}
		if memmap.Uint32(0x587000, v4Off) == 0 {
			alloc.FreePinned(p3)
			return 0
		}
		v6 := unsafe.Pointer(&unsafe.Slice((*byte)(p3), unsafe.Sizeof(*v3))[memmap.Uint32(0x587000, v4Off+8)])
		switch memmap.Uint32(0x587000, v4Off+4) {
		case 0:
			nox_xxx_readStr_517090(a1, p10u)
			*(*uint32)(v6) = uint32(cAtoi(&v10[0]))
		case 1:
			nox_xxx_readStr_517090(a1, p10u)
			*(*float32)(v6) = float32(cAtof(&v10[0]))
		case 2:
			nox_xxx_readStr_517090(a1, p10u)
			*(*uint32)(v6) = uint32(nox_xxx_utilFindSound_40AF50(&v10[0]))
		case 3:
			nox_xxx_readStr_517090(a1, p10u)
			if nox_xxx_monsterLoadStrikeFn_549040(v3, &v10[0]) == 0 {
				return 0
			}
		case 4:
			nox_xxx_readStr_517090(a1, p10u)
			if nox_xxx_monsterLoadDieFn_5490E0(v3, &v10[0]) == 0 {
				return 0
			}
		case 5:
			nox_xxx_readStr_517090(a1, p10u)
			if nox_xxx_monsterLoadDeadFn_549180(v3, &v10[0]) == 0 {
				return 0
			}
		case 6:
			var v9 uint32
			nox_xxx_readStr_517090(a1, p10u)
			set_bitmask_flags_from_plus_separated_names_423930(&v10[0], &v9, (**int8)(memmap.PtrOff(0x587000, 247536)))
			*(*uint16)(v6) = uint16(v9)
		case 7:
			nox_xxx_readStr_517090(a1, (*uint8)(v6))
			if cStrcmp(csNull, (*int8)(v6)) == 0 {
				*(*uint8)(v6) = 0
			}
		case 8:
			nox_xxx_readStr_517090(a1, p10u)
			v3.meleeAttackDamageType = 18
			v7 := uint32(0)
			for off := uintptr(247464); off < 247536; off += 4 {
				namePtr := (*int8)(u32Ptr(memmap.Uint32(0x587000, off) + 7))
				if nox_strcmpi(&v10[0], namePtr) == 0 {
					v3.meleeAttackDamageType = v7
					break
				}
				v7++
			}
			if v3.meleeAttackDamageType == 18 {
				return 0
			}
		}
	}
}

func sub_518040(arg0 int32, a2 float32, fn *radiusCallbackFunc, a4 int32) int32 {
	if arg0 != 0 {
		args, freeArgs := alloc.New(radiusArgs{})
		defer freeArgs()
		*args = radiusArgs{Center: (*float2)(intPtr(arg0)), Radius: float32(a2), Callback: fn, Arg: uint32(a4)}
		rect := float4{
			field_0: args.Center.field_0 - a2, field_4: args.Center.field_4 - a2,
			field_8: args.Center.field_0 + a2, field_C: args.Center.field_4 + a2,
		}
		c295_getUnitsInRect_5180B0(&rect, unsafe.Pointer(args))
	}
	return arg0
}

func sub_5180B0(a1 int32, a2 *radiusArgs) {
	if a1 == 0 || a2 == nil {
		return
	}
	p1 := intPtr(a1)
	args := a2
	var v5 float64
	var v8 float2
	shape := uint32(AsObjectP(p1).Shape.Kind)
	if shape == 2 {
		v8.field_0 = float32(float32(args.Center.field_0) - AsObjectP(p1).PosVec.X)
		v7 := float64(args.Center.field_4) - float64(AsObjectP(p1).PosVec.Y)
		v8.field_4 = float32(v7)
		v4 := math.Sqrt(v7*float64(v8.field_4)+float64(v8.field_0)*float64(v8.field_0)) - float64(AsObjectP(p1).Shape.Circle.R)
		v5 = float64(args.Radius) - v4
	} else if shape == 3 {
		v5 = float64(sub_54A990(args.Center, float32(args.Radius), (*server.Object)(intPtr(a1)), &v8))
	} else {
		v8.field_0 = float32(float32(args.Center.field_0) - AsObjectP(p1).PosVec.X)
		v3 := float64(args.Center.field_4) - float64(AsObjectP(p1).PosVec.Y)
		v8.field_4 = float32(v3)
		v4 := math.Sqrt(v3*float64(v8.field_4) + float64(v8.field_0)*float64(v8.field_0))
		v5 = float64(args.Radius) - v4
	}
	if v5 > 0.0 && args.Callback != nil {
		args.Callback.Func()(a1, uint32(args.Arg))
	}
}

func nox_xxx_netSendComplexObject_518960(a1 int32, a2 *uint32, a3 int32) int32 {
	v3 := a1
	p4 := unsafe.Pointer(a2)
	if a3 != 0 {
		v5 := unsafe.Pointer(AsObjectP(p4).HealthData)
		if v5 != nil {
			v6 := AsObjectP(p4).UpdateData
			if gameFrame()-AsObjectP(p4).Frame134 > 2 {
				v7 := *(*int16)(v5)
				v8 := int16(asMonsterUpdate(v6).HealthGraph103[v3])
				if v7 != v8 {
					nox_xxx_netReportHealthDelta_4D8760(v3, int16(AsObjectP(p4).NetCode), int16(v7-v8))
					asMonsterUpdate(v6).HealthGraph103[v3] = *(*uint16)(unsafe.Pointer(AsObjectP(p4).HealthData))
				}
			}
		}
	}
	v18, free18 := alloc.New(objectUpdatePacket{})
	defer free18()
	p18 := unsafe.Pointer(v18)
	v18.Op = 48
	v18.TypeID.set(AsObjectP(p4).TypeInd)
	v18.Unit.set(uint16(nox_xxx_netGetUnitCodeServ_578AC0((*nox_object_t)(p4))))
	v18.X.set(uint16(nox_float2int(float32(AsObjectP(p4).PosVec.X))))
	v18.Y.set(uint16(nox_float2int(float32(AsObjectP(p4).PosVec.Y))))
	v13 := AsObjectP(p4).UpdateData
	v18.Animation = byte(nox_xxx_mobActionToAnimation_533790(int32(uintptr(p4))))
	v18.Frame = asMonsterUpdate(v13).Field120_1
	if uint8(AsObjectP(p4).ObjSubClass)&0x10 != 0 && asMonsterUpdate(v13).Field523_2 != 0 && nox_common_randomInt_415FA0(0, 10) >= 8 {
		v18.Animation = 14
		var frMax, frDum int32
		nox_xxx_animPlayerGetFrameRange_4F9F90(50, &frMax, &frDum)
		v18.Frame = byte(nox_common_randomInt_415FA0(0, int(frMax)))
	}
	var a2a int2
	nox_xxx_xferIndexedDirection_509E20(int32(int16(AsObjectP(p4).Direction1)), &a2a)
	d := byte(a2a.field_0) + 3*byte(a2a.field_4) + 4
	if d > 3 {
		d--
	}
	v18.Animation |= 16 * d
	return bool2Cint(bool(nox_netlist_addToMsgListSrv_40EF40(int(v3), (*uint8)(p18), 11)))
}

func nox_xxx_netSpriteUpdate_518AE0(a1 *nox_object_t, a2 int32, a3 *uint32) int32 {
	p3 := unsafe.Pointer(a3)
	v4 := uint16(nox_xxx_netGetUnitCodeServ_578AC0((*nox_object_t)(p3)))
	v5 := uint32(AsObjectP(p3).ObjClass)
	buf, freeBuf := alloc.New([4]byte{})
	defer freeBuf()
	pBuf := unsafe.Pointer(buf)
	if v5&0x400000 != 0 && uint32(AsObjectP(p3).ObjSubClass)&0x18 != 0 {
		*buf = gamenet.EncodeSpriteState(0xB3, v4, *(*uint8)(AsObjectP(p3).UpdateData))
		return nox_xxx_netSendPacket1_4E5390(a2, int32(uintptr(pBuf)), 4, 0, 1)
	}
	v7 := uint32(AsObjectP(p3).TypeInd)
	if v7 == memmap.Uint32(0x5D4594, 2386972) {
		*buf = gamenet.EncodeSpriteState(57, v4, (*pentagramState)(AsObjectP(p3).UpdateData).Frame)
		return int32(nox_netlist_addToMsgListCli_40EBC0(int(a2), 1, (*uint8)(pBuf), 4))
	}
	if v7 == memmap.Uint32(0x5D4594, 2386980) {
		*buf = gamenet.EncodeSpriteState(57, v4, ^(byte(uint32(AsObjectP(p3).ObjFlags)>>24))&1)
		return int32(nox_netlist_addToMsgListCli_40EBC0(int(a2), 1, (*uint8)(pBuf), 4))
	}
	if v7 == memmap.Uint32(0x5D4594, 2386976) {
		*buf = gamenet.EncodeSpriteState(0xB4, v4, *(*uint8)(AsObjectP(p3).UpdateData)&1)
		return int32(nox_netlist_addToMsgListCli_40EBC0(int(a2), 1, (*uint8)(pBuf), 4))
	}
	if v5&0x4000 != 0 {
		*buf = gamenet.EncodeSpriteState(57, v4, uint8(AsObjectP(p3).UpdateDataElevator().Field_4)>>2)
		return int32(nox_netlist_addToMsgListCli_40EBC0(int(a2), 1, (*uint8)(pBuf), 4))
	}
	if v5&0x8000 != 0 {
		v12 := AsObjectP(p3).UpdateDataElevator()
		var state byte
		if v12 != nil && v12.Target != nil {
			state = uint8(v12.Target.UpdateDataElevator().Field_4) >> 2
		}
		*buf = gamenet.EncodeSpriteState(57, v4, state)
		return int32(nox_netlist_addToMsgListCli_40EBC0(int(a2), 1, (*uint8)(pBuf), 4))
	}
	if v5&0x80 != 0 {
		*buf = gamenet.EncodeSpriteState(0xB2, v4, uint8((*server.DoorUpdateData)(AsObjectP(p3).UpdateData).Angle))
		return int32(nox_netlist_addToMsgListCli_40EBC0(int(a2), 1, (*uint8)(pBuf), 4))
	}
	nox_xxx_netUpdateObjectSpecial_527E50(a1, (*nox_object_t)(p3))
	return 0
}

func nox_xxx_netPlayerObjSend_518C30(a1p, a2p *nox_object_t, a3, a4 int32) int32 {
	p1 := unsafe.Pointer(a1p)
	p2 := unsafe.Pointer(a2p)
	v23 := AsObjectP(p1).UpdateData
	v6 := AsObjectP(p2).UpdateData
	v7 := int(asPlayerUpdate(v23).Player.PlayerInd)
	if a4 != 0 {
		v8 := AsObjectP(p2).HealthData
		if v8 != nil && gameFrame()-AsObjectP(p2).Frame134 > 2 {
			v9 := int16(v8.Cur)
			healthGraph := unsafe.Slice((*uint16)(unsafe.Pointer(&asPlayerUpdate(v6).Field3)), 32)
			v10 := int16(healthGraph[v7])
			if v9 != v10 {
				nox_xxx_netReportHealthDelta_4D8760(int32(v7), int16(AsObjectP(p2).NetCode), int16(v9-v10))
				healthGraph[v7] = AsObjectP(p2).HealthData.Cur
			}
		}
	}
	if p1 == p2 {
		nox_xxx_playerReportAnything_4D9900(int32(uintptr(p1)))
	}
	asPlayerUpdate(v23).Player.Briefings[11+int(asPlayerUpdate(v6).Player.PlayerInd)] = gameFrame()
	v22, free22 := alloc.New(playerUpdatePacket{})
	defer free22()
	p22 := unsafe.Pointer(v22)
	v22.Op = 0xC3 // -61
	v22.TypeID.set(AsObjectP(p2).TypeInd)
	v22.Unit.set(uint16(nox_xxx_netGetUnitCodeServ_578AC0(a2p)))
	v22.X.set(uint16(nox_float2int(float32(AsObjectP(p2).PosVec.X))))
	v22.Y.set(uint16(nox_float2int(float32(AsObjectP(p2).PosVec.Y))))
	v22.Animation = 0
	v22.State = byte(nox_common_mapPlrActionToStateId_4FA2B0(a2p))
	v16 := uint8(asPlayerUpdate(v6).State)
	switch v16 {
	case 1, 2, 10, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 32:
		v22.Frame = asPlayerUpdate(v6).Field59_0
	default:
		v22.Frame = 0xFF
	}
	if asPlayerUpdate(v6).Field40_0 != 0 && nox_common_randomInt_415FA0(0, 10) >= 8 {
		v22.State = 50
		v22.Frame = 0xFF
	}
	if (v16 == 3 || v16 == 4) && AsObjectP(p2).Field131 == 16 {
		v22.State = 51
		v22.Frame = 0xFF
	}
	if asPlayerUpdate(v6).State != 30 && asPlayerUpdate(v6).Field41 != 0 {
		var frMax, frDiv int32
		nox_xxx_animPlayerGetFrameRange_4F9F90(52, &frMax, &frDiv)
		diff := gameFrame() - asPlayerUpdate(v6).Field41
		v18 := int32(diff / (uint32(frDiv) + 1))
		if v18 >= int32(frMax) || diff >= 4 {
			asPlayerUpdate(v6).Field41 = 0
		} else {
			v22.State = 52
			v22.Frame = byte(v18)
		}
	}
	var a2a int2
	nox_xxx_xferIndexedDirection_509E20(int32(int16(AsObjectP(p2).Direction1)), &a2a)
	d := byte(a2a.field_0) + 3*byte(a2a.field_4) + 4
	if d > 3 {
		d--
	}
	v22.Animation |= 16 * d
	plInd := int32(asPlayerUpdate(v23).Player.PlayerInd)
	if a3 != 0 {
		return bool2Cint(bool(nox_netlist_addToMsgListSrv_40EF40(int(plInd), (*uint8)(p22), 12)))
	}
	return int32(nox_netlist_addToMsgListCli_40EBC0(int(plInd), 1, (*uint8)(p22), 12))
}

func nox_xxx_netSendObjects2Plr_519410(a1p, a2p *nox_object_t) int8 {
	p1 := unsafe.Pointer(a1p)
	p2 := unsafe.Pointer(a2p)
	v13 := AsObjectP(p1).UpdateData
	v2 := int32(0)
	v5 := int(asPlayerUpdate(v13).Player.PlayerInd)
	v4 := int32(uint8(AsObjectP(p2).ObjFlags))
	if uint8(AsObjectP(p2).ObjFlags)&0x20 == 0 && uint32(AsObjectP(p2).ObjClass)&0x40000000 == 0 {
		v6 := uint32(1) << uint(v5)
		if p2 != p1 && v6&AsObjectP(p2).Field35 != 0 {
			flag := int32(0)
			if v6&AsObjectP(p2).Field36 != 0 {
				flag = 1
			}
			nox_xxx_netFriendAddRemove_4D97A0(int32(v5), (*nox_object_t)(p2), flag)
			v4 = int32(^byte(v6))
			AsObjectP(p2).Field35 = AsObjectP(p2).Field35 &^ v6
		}
		if v6&AsObjectP(p2).Field38 != 0 || uint8(AsObjectP(p2).ObjClass)&1 != 0 {
			ok := uint32(AsObjectP(p2).ObjFlags)&0x800 == 0 || nox_xxx_unitHasThatParent_4EC4F0(a2p, a1p) != 0
			if !ok {
				if nox_common_gameFlags_check_40A5C0(512) {
					v4 = 1
					ok = true
				} else {
					v4 = 0
				}
			}
			if ok {
				v8 := unsafe.Pointer(asPlayerUpdate(v13).Player)
				var v14 float4
				v14.field_0 = float32(AsPlayerP(v8).Pos3632Vec.X)
				v14.field_4 = float32(AsPlayerP(v8).Pos3632Vec.Y)
				v14.field_8 = float32(AsObjectP(p2).PosVec.X)
				v14.field_C = float32(AsObjectP(p2).PosVec.Y)
				v4 = int32(uint32(AsObjectP(p2).ObjClass))
				visible := uint32(AsObjectP(p2).ObjClass)&0x20400000 != 0
				if !visible {
					v4 = nox_xxx_playerMapTracksObj_4173D0(int32(v5), a2p)
					visible = v4 != 0
				}
				if !visible {
					v4 = int32(nox_xxx_mapTraceRay_535250(&v14, nil, nil, 69))
					visible = v4 != 0
				}
				if visible {
					if v6&AsObjectP(p2).Field37 != 0 {
						if uint8(AsObjectP(p2).Field5)&0x20 != 0 {
							return int8(v4)
						}
					} else if AsObjectP(p2).Field140[v5]&0xFFF != 0 {
						cur := AsObjectP(p2).Field140[v5]
						AsObjectP(p2).Field140[v5] = cur | ((cur & 0xFFF) << 16)
					}
					v11 := uint32(AsObjectP(p2).ObjClass)
					if v11&0x400000 != 0 {
						v2 = nox_xxx_netSpriteUpdate_518AE0((*nox_object_t)(p1), int32(v5), (*uint32)(p2))
					} else if v11&0x200000 != 0 {
						if v11&2 != 0 {
							v2 = nox_xxx_netSendComplexObject_518960(int32(v5), (*uint32)(p2), 1)
						} else if v11&4 != 0 {
							v2 = nox_xxx_netPlayerObjSend_518C30(a1p, a2p, 1, 1)
						} else {
							v2 = nox_xxx_netSendPhantomPlrMb_5187E0(int32(v5), int32(uintptr(p2)))
						}
					} else if v11&0x100000 != 0 {
						v2 = nox_xxx_netSendSimpleObj_5188A0(int32(v5), int32(uintptr(p2)))
					} else {
						AsObjectP(p2).Field38 = 0
					}
					v4 = int32(byte(nox_xxx_netUpdateObjectSpecial_527E50(a1p, a2p)))
					if v2 != 0 {
						nv := v6 | AsObjectP(p2).Field37
						AsObjectP(p2).Field38 = AsObjectP(p2).Field38 &^ v6
						AsObjectP(p2).Field37 = nv
						v4 = int32(nv)
					}
				} else if v6&AsObjectP(p2).Field37 != 0 {
					if uint8(AsObjectP(p2).ObjClass)&6 != 0 {
						nox_xxx_netObjectOutOfSight_528A60(int32(v5), (*nox_object_t)(p2))
					} else {
						nox_xxx_netObjectInShadows_528A90(int32(v5), (*nox_object_t)(p2))
					}
					nv := ^v6 & AsObjectP(p2).Field37
					AsObjectP(p2).Field38 = AsObjectP(p2).Field38 | v6
					AsObjectP(p2).Field37 = nv
					v4 = int32(nv)
				}
			}
		}
	}
	return int8(v4)
}

func nox_xxx_spawnHecubahQuest_51A5A0(a1 *float2) {
	csH, free_csH := cStr("Hecubah")
	v1 := unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(csH))
	free_csH()
	v16 := float32(sub_4E40F0())
	if v1 != nil {
		v2 := AsObjectP(v1).UpdateData
		var v4 int32
		if def := asMonsterUpdate(v2).MonsterDef; def != nil {
			v4 = int32(def.HealthQuest72)
		} else {
			v4 = int32(nox_xxx_objectTypeByIndHealthData(int(AsObjectP(v1).TypeInd)).Max)
		}
		if v16 < 1.0 {
			v16 = 1.0
		}
		v5 := float64(v4) * float64(v16)
		v17 := float32(v5)
		nox_xxx_unitSetHP_4E4560((*nox_object_t)(v1), uint16(int64(v5)))
		hpData := unsafe.Pointer(AsObjectP(v1).HealthData)
		(*server.HealthData)(hpData).Max = uint16(nox_float2int(v17))
		if *(*uint16)(hpData) == 0 {
			nox_xxx_unitSetHP_4E4560((*nox_object_t)(v1), 1)
		}
		if (*server.HealthData)(hpData).Max == 0 {
			(*server.HealthData)(hpData).Max = 1
		}
		asMonsterUpdate(v2).Field411 = 0x10000000
		asMonsterUpdate(v2).Field423 = 0x10000000
		asMonsterUpdate(v2).AIAction340 = 4
		asMonsterUpdate(v2).Aggression = math.Float32frombits(1062501089)
		asMonsterUpdate(v2).Field510 = 3
		asMonsterUpdate(v2).Field410 = 0x8000000
		asMonsterUpdate(v2).Field444 = 0x20000000
		asMonsterUpdate(v2).Field388 = 0x40000000
		asMonsterUpdate(v2).Field415 = 0x40000000
		csS, free_csS := cStr("HecubahQuestSkill")
		nox_xxx_gamedataGetFloat_419D40(csS)
		free_csS()
		asMonsterUpdate(v2).Field330 = math.Float32frombits(1062836634)
		pos := a1
		nox_xxx_createAt_4DAA50((*nox_object_t)(v1), nil, pos.field_0, pos.field_4)
		csR, free_csR := cStr("RewardMarker")
		v7 := unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(csR))
		free_csR()
		if v7 != nil {
			for k := 0; k < 4; k++ {
				st := nox_game_getQuestStage_4E3CC0()
				rew := unsafe.Pointer(nox_server_rewardgen_activateMarker_4F0720(int32(uintptr(v7)), uint32(st+2)))
				if rew != nil {
					nox_xxx_inventoryPutImpl_4F3070((*nox_object_t)(v1), (*nox_object_t)(rew), 0)
				}
			}
			nox_xxx_objectFreeMem_4E38A0((*nox_object_t)(v7))
		}
	}
}

func nox_xxx_spawnNecroQuest_51A7A0(a1 *float2) {
	csN, free_csN := cStr("Necromancer")
	v1 := unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(csN))
	free_csN()
	v10 := float32(sub_4E40F0())
	if v1 != nil {
		v2 := AsObjectP(v1).UpdateData
		var v4 int32
		if def := asMonsterUpdate(v2).MonsterDef; def != nil {
			v4 = int32(def.HealthQuest72)
		} else {
			v4 = int32(nox_xxx_objectTypeByIndHealthData(int(AsObjectP(v1).TypeInd)).Max)
		}
		if v10 < 1.0 {
			v10 = 1.0
		}
		v5 := float64(v4) * float64(v10)
		v11 := float32(v5)
		nox_xxx_unitSetHP_4E4560((*nox_object_t)(v1), uint16(int64(v5)))
		hpData := unsafe.Pointer(AsObjectP(v1).HealthData)
		(*server.HealthData)(hpData).Max = uint16(nox_float2int(v11))
		if *(*uint16)(hpData) == 0 {
			nox_xxx_unitSetHP_4E4560((*nox_object_t)(v1), 1)
		}
		if (*server.HealthData)(hpData).Max == 0 {
			(*server.HealthData)(hpData).Max = 1
		}
		asMonsterUpdate(v2).AIAction340 = 4
		asMonsterUpdate(v2).Field411 = 0x10000000
		asMonsterUpdate(v2).Field423 = 0x10000000
		asMonsterUpdate(v2).Aggression = math.Float32frombits(1062501089)
		asMonsterUpdate(v2).Field510 = 1
		asMonsterUpdate(v2).Field410 = 0x8000000
		asMonsterUpdate(v2).Field444 = 0x20000000
		asMonsterUpdate(v2).Field415 = 0x40000000
		pos := a1
		nox_xxx_createAt_4DAA50((*nox_object_t)(v1), nil, pos.field_0, pos.field_4)
		csR, free_csR := cStr("RewardMarker")
		v7 := unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(csR))
		free_csR()
		if v7 != nil {
			st := nox_game_getQuestStage_4E3CC0()
			rew := unsafe.Pointer(nox_server_rewardgen_activateMarker_4F0720(int32(uintptr(v7)), uint32(st+2)))
			if rew != nil {
				nox_xxx_inventoryPutImpl_4F3070((*nox_object_t)(v1), (*nox_object_t)(rew), 0)
			}
			nox_xxx_objectFreeMem_4E38A0((*nox_object_t)(v7))
		}
	}
}

func nox_xxx_updateFallLogic_51B870(a1p *nox_object_t) {
	p1 := unsafe.Pointer(a1p)
	v2 := uint32(AsObjectP(p1).ObjFlags)
	v3 := float64(AsObjectP(p1).ZVal)
	if v2&0x40000 != 0 {
		v10 := fpu.F32(fpu.Add(v3, float64(AsObjectP(p1).Field27)))
		nox_xxx_unitRaise_4E46F0(a1p, v10)
		v4 := fpu.Sub(float64(AsObjectP(p1).Field27), 1.0)
		AsObjectP(p1).ForceVec.X = 0
		AsObjectP(p1).ForceVec.Y = 0
		AsObjectP(p1).VelVec.X = 0
		AsObjectP(p1).VelVec.Y = 0
		AsObjectP(p1).Field27 = fpu.F32(v4)
		v5 := fpu.Sub(float64(AsObjectP(p1).PosVec.X), float64(AsObjectP(p1).Pos39.X))
		v6 := fpu.Sub(float64(AsObjectP(p1).PosVec.Y), float64(AsObjectP(p1).Pos39.Y))
		v13 := fpu.F32(v6)
		v7 := fpu.Sqrt(fpu.Add(fpu.Mul(v6, float64(v13)), fpu.Mul(v5, v5)))
		v14 := fpu.F32(v7)
		if v7 > 0.0 {
			AsObjectP(p1).ForceVec.X = fpu.F32(fpu.Div(fpu.Mul(v5, -3.0), float64(v14)))
			AsObjectP(p1).ForceVec.Y = fpu.F32(fpu.Div(fpu.Mul(float64(v13), -3.0), float64(v14)))
		}
		if AsObjectP(p1).ZVal < -50.0 {
			nox_xxx_unitRaise_4E46F0(a1p, 90.0)
			AsObjectP(p1).ObjFlags = object.Flags(uint32(AsObjectP(p1).ObjFlags) & 0xFFFBFFFF)
			nox_xxx_unitMove_4E7010(a1p, (*float2)(unsafe.Pointer(&AsObjectP(p1).Field41)))
		}
	} else if v3 != 0.0 || AsObjectP(p1).Field27 != 0.0 {
		if v2&0x800000 != 0 {
			v11 := fpu.F32(fpu.Add(float64(AsObjectP(p1).ZVal), float64(AsObjectP(p1).Field27)))
			nox_xxx_unitRaise_4E46F0(a1p, v11)
			if AsObjectP(p1).ZVal >= 0.0 {
				AsObjectP(p1).Field27 = fpu.F32(fpu.Sub(float64(AsObjectP(p1).Field27), 0.5))
			} else {
				nox_xxx_unitRaise_4E46F0(a1p, 0.0)
				const k01 = float32(0.1) // 0x583b54 = 0x3dcccccd
				v8 := fpu.Mul(fpu.Mul(-float64(AsObjectP(p1).Field27), float64(math.Float32frombits(AsObjectP(p1).Field29))), float64(k01))
				AsObjectP(p1).Field27 = fpu.F32(v8)
				if v8 < 2.0 {
					nox_xxx_unitRaise_4E46F0(a1p, 0.0)
					AsObjectP(p1).Field27 = 0
				}
			}
		} else if v2&0x100000 == 0 {
			if AsObjectP(p1).ZVal > 0.0 {
				if AsObjectP(p1).Field27 <= 0.0 {
					AsObjectP(p1).ObjFlags = object.Flags(v2 | 0x20000)
				}
				v12 := fpu.F32(fpu.Add(float64(AsObjectP(p1).ZVal), float64(AsObjectP(p1).Field27)))
				nox_xxx_unitRaise_4E46F0(a1p, v12)
				AsObjectP(p1).Field27 = fpu.F32(fpu.Sub(float64(AsObjectP(p1).Field27), 1.0))
			}
			if AsObjectP(p1).ZVal <= 0.0 {
				v9 := float64(AsObjectP(p1).Field27)
				AsObjectP(p1).ObjFlags = object.Flags(uint32(AsObjectP(p1).ObjFlags) & 0xFFFDFFFF)
				if v9 < 0.0 && uint8(AsObjectP(p1).ObjClass)&1 == 0 {
					nox_xxx_unitHasCollideOrUpdateFn_537610(a1p)
					if AsObjectP(p1).Field27 < -10.0 && uint8(AsObjectP(p1).ObjClass)&4 != 0 {
						nox_xxx_aud_501960(280, a1p, 0, 0)
					}
				}
				nox_xxx_unitRaise_4E46F0(a1p, 0.0)
				AsObjectP(p1).Field27 = 0
			}
		}
	}
}

func sub_51D8F0(a1 *float2) int32 {
	v1 := float64(a1.field_0) + 11.5
	v2 := float64(a1.field_4) + 11.5
	v16 := float32(v2)
	v3 := int32(int64(v1 * 0.021739131))
	v4 := int32(int64(v2 * 0.021739131))
	v5 := int32(int32(int64(v1)) % 46)
	v6 := int32(int64(v16) % 46)
	if memmap.Uint32(0x973F18, 35912) == 255 {
		return sub_51D9C0(v3, v4, v5, v6, nil)
	}
	tile, freeTile := alloc.New(tilePlacement{})
	defer freeTile()
	*tile = tilePlacement{Image: memmap.Uint32(0x973F18, 35912), Variation: uint32(dword_5d4594_3835348), X: 0xffffffff, Y: 0xffffffff, Field24: 255}
	return sub_51D9C0(v3, v4, v5, v6, tile)
}

type sentryArgs struct {
	Source uint32
	Line   *float4
}

type radiusArgs struct {
	Center   *float2
	Radius   float32
	Callback *radiusCallbackFunc
	Arg      uint32
}

type sentryUpdateData295 struct {
	Angle     float32 // 0
	BaseAngle float32 // 4
	Speed     float32 // 8
}

type monsterPatrolArgs295 struct {
	X0, Y0     float32 // 0, 4
	X1, Y1     float32 // 8, 12
	SightRange float32 // 16
}
