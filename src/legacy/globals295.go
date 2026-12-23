package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "common__binfile.h"
#include "common__net_list.h"

extern uint32_t dword_5d4594_2386564;
extern void* nox_monsterBin_head_2386924;
extern uint32_t dword_5d4594_2487244;
extern uint32_t dword_5d4594_3835364;
extern uint32_t dword_5d4594_3835348;

static void c295_getUnitsInRect_sentry(float4* rect, void* data) {
	nox_xxx_getUnitsInRect_517C10(rect, (void (*)(nox_object_t*, void*))nox_xxx_sentry_511020, data);
}

static void c295_getUnitsInRect_5180B0(float4* rect, void* data) {
	nox_xxx_getUnitsInRect_517C10(rect, (void (*)(nox_object_t*, void*))sub_5180B0, data);
}

static void c295_call_5180B0_cb(void* fn, int obj, uint32_t arg) {
	((void (*)(int, uint32_t))fn)(obj, arg);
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

//export nox_xxx_updateSentryGlobe_510E60
func nox_xxx_updateSentryGlobe_510E60(a1 C.int) C.int {
	p1 := intPtr(a1)
	result := int32(AsObjectP(p1).ObjFlags)
	v2 := (*sentryUpdateData295)(AsObjectP(p1).UpdateData)
	if result >= 0 {
		AsObjectP(p1).Field125 = nil
		AsObjectP(p1).InvNextItem = AsObjectP(u32Ptr(uint32(C.dword_5d4594_2386564)))
		if C.dword_5d4594_2386564 != 0 {
			AsObjectP(u32Ptr(uint32(C.dword_5d4594_2386564))).Field125 = AsObjectP(p1)
		}
		C.dword_5d4594_2386564 = C.uint32_t(a1)
		result = int32(uint32(AsObjectP(p1).ObjFlags) | 0x80000000)
		AsObjectP(p1).ObjFlags = object.Flags(uint32(result))
	}
	if uint8(AsObjectP(p1).ObjFlags)&0x20 != 0 {
		result = int32(uintptr(unsafe.Pointer(C.nox_xxx_sentryUpdateList_510FD0((*C.uint32_t)(p1)))))
	}
	if uint32(AsObjectP(p1).ObjFlags)&0x1000000 != 0 {
		var a1a, v10 C.float4
		var a2 C.float2
		a1a.field_0 = C.float(AsObjectP(p1).PosVec.X)
		a1a.field_4 = C.float(AsObjectP(p1).PosVec.Y)
		ang := float64(v2.Angle)
		a1a.field_8 = C.float(math.Cos(ang)*600.0 + float64(AsObjectP(p1).PosVec.X))
		a1a.field_C = C.float(math.Sin(ang)*600.0 + float64(AsObjectP(p1).PosVec.Y))
		if C.nox_xxx_mapTraceRay_535250(&a1a, &a2, nil, 5) != 0 {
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
		line, freeLine := alloc.New(C.float4{})
		defer freeLine()
		args.Source = uint32(a1)
		args.Line = line
		C.c295_getUnitsInRect_sentry(&v10, unsafe.Pointer(args))
	} else {
		v2.Angle = v2.BaseAngle
	}
	return C.int(result)
}

//export sub_511100
func sub_511100(a1 C.int) {
	v2 := unsafe.Pointer(C.nox_common_playerInfoFromNum_417090(a1))
	v4 := float64(AsPlayerP(v2).Field10)
	v9 := float32(float64(AsPlayerP(v2).Pos3632Vec.X) - v4)
	v13 := float32(float64(AsPlayerP(v2).Field12))
	v10 := AsPlayerP(v2).Pos3632Vec.Y - v13
	v11 := float32(v4 + float64(AsPlayerP(v2).Pos3632Vec.X))
	i := v13 + AsPlayerP(v2).Pos3632Vec.Y
	for v3 := u32Ptr(uint32(C.dword_5d4594_2386564)); v3 != nil; v3 = unsafe.Pointer(AsObjectP(v3).InvNextItem) {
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
				C.sub_511250(a1, (*C.float)(v3))
			}
		} else {
			ud := (*sentryUpdateData295)(AsObjectP(v3).UpdateData)
			ud.Angle = ud.BaseAngle
		}
	}
}

//export nox_xxx_updateObjectsVelocity_5118A0
func nox_xxx_updateObjectsVelocity_5118A0(step C.float) C.int {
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
			cs := C.CString(n.name)
			*memmap.PtrUint32(0x5D4594, n.off) = uint32(C.nox_xxx_getNameId_4E3AA0(cs))
			C.free(unsafe.Pointer(cs))
		}
	}
	for i := C.sub_537740(); i != 0; i = C.sub_537750(i) {
		C.sub_5481C0(i)
	}
	C.nox_xxx_updateSprings_5113A0()
	result := C.sub_537740()
	for result != 0 {
		j := intPtr(result)
		if uint8(AsObjectP(j).ObjFlags)&2 != 0 || (uint8(AsObjectP(j).ObjClass)&2 != 0 && C.nox_xxx_checkMobAction_50A0D0((*C.nox_object_t)(j), 67) != 0) {
			AsObjectP(j).Pos24.Y = 0
			AsObjectP(j).Pos24.X = 0
			AsObjectP(j).VelVec.Y = 0
			AsObjectP(j).VelVec.X = 0
		} else {
			var v4 float64
			var v13 float32
			if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(j), 5) != 0 ||
				C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(j), 25) != 0 ||
				C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(j), 28) != 0 {
				v4 = float64(AsObjectP(j).Pos24.X)
				v13 = AsObjectP(j).Pos24.Y
			} else {
				v4 = float64(AsObjectP(j).Pos24.X + AsObjectP(j).ForceVec.X)
				v13 = AsObjectP(j).Pos24.Y + AsObjectP(j).ForceVec.Y
			}
			v5 := AsObjectP(j).NewPos.X
			AsObjectP(j).VelVec.X = AsObjectP(j).VelVec.X + float32((v4-float64(AsObjectP(j).VelVec.X*AsObjectP(j).Float28))*float64(step))
			AsObjectP(j).VelVec.Y = AsObjectP(j).VelVec.Y + (v13-AsObjectP(j).VelVec.Y*AsObjectP(j).Float28)*float32(step)
			var v16 C.float4
			v16.field_0 = C.float(v5)
			v16.field_4 = C.float(AsObjectP(j).NewPos.Y)
			v16.field_8 = C.float(float32(step)*AsObjectP(j).VelVec.X + AsObjectP(j).NewPos.X)
			v16.field_C = C.float(float32(step)*AsObjectP(j).VelVec.Y + AsObjectP(j).NewPos.Y)
			v8 := C.char(((uint32(AsObjectP(j).ObjFlags) >> 12) & 4) | 1)
			objType := uint32(AsObjectP(j).TypeInd)
			for off := uintptr(2386580); off < 2386620; off += 4 {
				if objType == memmap.Uint32(0x5D4594, off) {
					v8 = C.char(((uint32(AsObjectP(j).ObjFlags) >> 12) & 4) | 0x41)
					break
				}
			}
			if C.nox_xxx_mapTraceRay_535250(&v16, nil, nil, v8) != 0 {
				AsObjectP(j).NewPos.X = float32(v16.field_8)
				AsObjectP(j).NewPos.Y = float32(v16.field_C)
			}
			if uint32(AsObjectP(j).ObjFlags)&0x4000 == 0 && AsObjectP(j).HealthData != nil &&
				C.nox_xxx_tileNFromPoint_411160((*C.float2)(unsafe.Pointer(&AsObjectP(j).NewPos))) == 6 {
				var v15 C.float2
				C.nox_xxx_collSysAddCollision_548630(C.int(uintptr(j)), 6, &v15)
			}
			v10 := math.Abs(float64(AsObjectP(j).NewPos.X - AsObjectP(j).PosVec.X))
			v11 := math.Abs(float64(AsObjectP(j).NewPos.Y - AsObjectP(j).PosVec.Y))
			if v10 > 0.0099999998 || float64(float32(v11)) > 0.0099999998 {
				C.nox_xxx_unitNeedSync_4E44F0((*C.nox_object_t)(j))
				C.nox_xxx_objectUnkUpdateCoords_4E7290((*C.nox_object_t)(j))
				C.nox_xxx_moveUpdateSpecial_517970((*C.nox_object_t)(j))
			}
		}
		result = C.sub_537750(result)
	}
	return result
}

//export nox_xxx_monsterWalkTo_514110
func nox_xxx_monsterWalkTo_514110(obj *C.nox_object_t, x, y C.float) {
	p1 := unsafe.Pointer(obj)
	if int8(uint32(AsObjectP(p1).ObjFlags)>>8) >= 0 && uint8(AsObjectP(p1).ObjClass)&2 != 0 {
		C.nox_xxx_monsterClearActionStack_50A3A0(obj)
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

//export nox_xxx_monsterGoPatrol_515680
func nox_xxx_monsterGoPatrol_515680(a1p *C.nox_object_t, a2p unsafe.Pointer) {
	if a1p == nil {
		return
	}
	p1 := unsafe.Pointer(a1p)
	v2 := AsObjectP(p1).UpdateData
	if uint8(AsObjectP(p1).ObjClass)&2 != 0 && uint32(AsObjectP(p1).ObjFlags)&0x8000 == 0 {
		args := (*monsterPatrolArgs295)(a2p)
		var v5 C.float2
		v5.field_0 = C.float(args.X1 - args.X0)
		v5.field_4 = C.float(args.Y1 - args.Y0)
		C.nox_xxx_monsterClearActionStack_50A3A0(a1p)
		v4 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 4, internCStr("GAME4_1.c"), 317)
		if v4 != nil {
			(*server.AIStackItem)(v4).Args[0] = uintptr(math.Float32bits(args.X0))
			(*server.AIStackItem)(v4).Args[1] = uintptr(math.Float32bits(args.Y0))
			(*server.AIStackItem)(v4).Args[2] = uintptr(uint32(nox_xxx_math_509ED0(&v5)))
		}
		asMonsterUpdate(v2).SightRange = args.SightRange
	}
}

//export nox_xxx_monsterActionMelee_515A30
func nox_xxx_monsterActionMelee_515A30(a1p *C.nox_object_t, a2 *C.float2) {
	if a1p == nil {
		return
	}
	p1 := unsafe.Pointer(a1p)
	if uint8(AsObjectP(p1).ObjClass)&2 != 0 && uint32(AsObjectP(p1).ObjFlags)&0x8000 == 0 && C.nox_xxx_monsterCanMelee_534220(C.int(uintptr(p1))) != 0 {
		C.nox_xxx_monsterClearActionStack_50A3A0(a1p)
		v3 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 32, internCStr("GAME4_1.c"), 343)
		if v3 != nil {
			(*server.AIStackItem)(v3).Args[0] = uintptr(16)
		}
		nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 16, internCStr("GAME4_1.c"), 347)
		v4 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 51, internCStr("GAME4_1.c"), 348)
		if v4 != nil {
			(*server.AIStackItem)(v4).Args[0] = uintptr(math.Float32bits(float32(C.sub_534470(C.int(uintptr(p1)))) + AsObjectP(p1).Shape.Circle.R))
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

//export nox_xxx_monsterMissileAttack_515B80
func nox_xxx_monsterMissileAttack_515B80(a1p *C.nox_object_t, a2 *C.float2) {
	if a1p == nil || a2 == nil {
		return
	}
	p1 := unsafe.Pointer(a1p)
	if uint8(AsObjectP(p1).ObjClass)&2 != 0 && uint32(AsObjectP(p1).ObjFlags)&0x8000 == 0 && C.nox_xxx_monsterCanShoot_534280(C.int(uintptr(p1))) != 0 {
		C.nox_xxx_monsterClearActionStack_50A3A0(a1p)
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

//export sub_516D00
func sub_516D00(a1p *C.nox_object_t) C.uint {
	p1 := unsafe.Pointer(a1p)
	result := C.uint(uintptr(p1))
	if p1 != nil && uint8(AsObjectP(p1).ObjClass)&2 != 0 && uint32(AsObjectP(p1).ObjFlags)&0x8000 != 0 {
		ud := AsObjectP(p1).UpdateData
		asMonsterUpdate(ud).StatusFlags = object.MonsterStatus(uint32(asMonsterUpdate(ud).StatusFlags) & 0xFFEFFFFF)
		result = C.uint(C.nox_xxx_mobRaiseZombie_534AB0(C.int(uintptr(p1))))
	}
	return result
}

//export nox_xxx_loadMonsterBin_517010
func nox_xxx_loadMonsterBin_517010() C.int {
	C.nox_monsterBin_head_2386924 = nil
	cs := C.CString("monster.bin")
	v1 := C.nox_binfile_open_408CC0(cs, 0)
	C.free(unsafe.Pointer(cs))
	if v1 == nil {
		return 0
	}
	if C.nox_binfile_cryptSet_408D40(v1, 23) == 0 {
		return 0
	}
	v2, free2 := alloc.New([256]C.uint8_t{})
	defer free2()
	for C.nox_xxx_readStr_517090(v1, &v2[0]) != 0 && nox_xxx_servParseMonsterDef_517170(v1, (*C.char)(unsafe.Pointer(&v2[0]))) != 0 {
	}
	C.nox_binfile_close_408D90(v1)
	return 1
}

//export nox_xxx_servParseMonsterDef_517170
func nox_xxx_servParseMonsterDef_517170(a1 *C.FILE, a2 *C.char) C.int {
	v3 := nativeAlloc[C.nox_monsterDef_t]()
	if v3 == nil {
		return 0
	}
	p3 := unsafe.Pointer(v3)
	C.strcpy(&v3.name[0], a2)
	v10, free10 := alloc.New([256]C.char{})
	defer free10()
	p10u := (*C.uint8_t)(unsafe.Pointer(&v10[0]))
	csEnd := C.CString("END")
	defer C.free(unsafe.Pointer(csEnd))
	csArena := C.CString("ARENA")
	defer C.free(unsafe.Pointer(csArena))
	csSolo := C.CString("SOLO")
	defer C.free(unsafe.Pointer(csSolo))
	csNull := C.CString("NULL")
	defer C.free(unsafe.Pointer(csNull))

	for {
		if C.nox_xxx_readStr_517090(a1, p10u) == 0 || C.nox_strcmpi(csEnd, &v10[0]) == 0 {
			v3.next = (*C.nox_monsterDef_t)(C.nox_monsterBin_head_2386924)
			C.nox_monsterBin_head_2386924 = p3
			return 1
		}
		if C.nox_common_gameFlags_check_40A5C0(2048) || C.nox_common_gameFlags_check_40A5C0(0x200000) {
			if C.nox_strcmpi(csArena, &v10[0]) == 0 {
				C.sub_517140(a1)
				continue
			}
			if C.nox_strcmpi(csSolo, &v10[0]) == 0 {
				continue
			}
		}
		if C.nox_common_gameFlags_check_40A5C0(0x2000) {
			if C.nox_strcmpi(csSolo, &v10[0]) == 0 {
				C.sub_517140(a1)
				continue
			}
			if C.nox_strcmpi(csArena, &v10[0]) == 0 {
				continue
			}
		}
		v4Off := uintptr(248192)
		for memmap.Uint32(0x587000, v4Off) != 0 {
			if C.nox_strcmpi((*C.char)(u32Ptr(memmap.Uint32(0x587000, v4Off))), &v10[0]) == 0 {
				break
			}
			v4Off += 12
		}
		if memmap.Uint32(0x587000, v4Off) == 0 {
			C.free(p3)
			return 0
		}
		v6 := unsafe.Pointer(&unsafe.Slice((*byte)(p3), unsafe.Sizeof(*v3))[memmap.Uint32(0x587000, v4Off+8)])
		switch memmap.Uint32(0x587000, v4Off+4) {
		case 0:
			C.nox_xxx_readStr_517090(a1, p10u)
			*(*uint32)(v6) = uint32(C.atoi(&v10[0]))
		case 1:
			C.nox_xxx_readStr_517090(a1, p10u)
			*(*float32)(v6) = float32(C.atof(&v10[0]))
		case 2:
			C.nox_xxx_readStr_517090(a1, p10u)
			*(*uint32)(v6) = uint32(C.nox_xxx_utilFindSound_40AF50(&v10[0]))
		case 3:
			C.nox_xxx_readStr_517090(a1, p10u)
			if C.nox_xxx_monsterLoadStrikeFn_549040(v3, &v10[0]) == 0 {
				return 0
			}
		case 4:
			C.nox_xxx_readStr_517090(a1, p10u)
			if C.nox_xxx_monsterLoadDieFn_5490E0(v3, &v10[0]) == 0 {
				return 0
			}
		case 5:
			C.nox_xxx_readStr_517090(a1, p10u)
			if C.nox_xxx_monsterLoadDeadFn_549180(v3, &v10[0]) == 0 {
				return 0
			}
		case 6:
			var v9 C.uint32_t
			C.nox_xxx_readStr_517090(a1, p10u)
			C.set_bitmask_flags_from_plus_separated_names_423930(&v10[0], &v9, (**C.char)(memmap.PtrOff(0x587000, 247536)))
			*(*uint16)(v6) = uint16(v9)
		case 7:
			C.nox_xxx_readStr_517090(a1, (*C.uint8_t)(v6))
			if C.strcmp(csNull, (*C.char)(v6)) == 0 {
				*(*uint8)(v6) = 0
			}
		case 8:
			C.nox_xxx_readStr_517090(a1, p10u)
			v3.meleeAttackDamageType = 18
			v7 := C.uint32_t(0)
			for off := uintptr(247464); off < 247536; off += 4 {
				namePtr := (*C.char)(u32Ptr(memmap.Uint32(0x587000, off) + 7))
				if C.nox_strcmpi(&v10[0], namePtr) == 0 {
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

//export sub_518040
func sub_518040(arg0 C.int, a2 C.float, arg8, a4 C.int) C.int {
	if arg0 != 0 {
		args, freeArgs := alloc.New(radiusArgs{})
		defer freeArgs()
		*args = radiusArgs{Center: (*C.float2)(intPtr(arg0)), Radius: float32(a2), Callback: intPtr(arg8), Arg: uint32(a4)}
		rect := C.float4{
			field_0: args.Center.field_0 - a2, field_4: args.Center.field_4 - a2,
			field_8: args.Center.field_0 + a2, field_C: args.Center.field_4 + a2,
		}
		C.c295_getUnitsInRect_5180B0(&rect, unsafe.Pointer(args))
	}
	return arg0
}

//export sub_5180B0
func sub_5180B0(a1, a2 C.int) {
	if a1 == 0 || a2 == 0 {
		return
	}
	p1 := intPtr(a1)
	args := (*radiusArgs)(intPtr(a2))
	var v5 float64
	var v8 C.float2
	shape := uint32(AsObjectP(p1).Shape.Kind)
	if shape == 2 {
		v8.field_0 = C.float(float32(args.Center.field_0) - AsObjectP(p1).PosVec.X)
		v7 := float64(args.Center.field_4) - float64(AsObjectP(p1).PosVec.Y)
		v8.field_4 = C.float(v7)
		v4 := math.Sqrt(v7*float64(v8.field_4)+float64(v8.field_0)*float64(v8.field_0)) - float64(AsObjectP(p1).Shape.Circle.R)
		v5 = float64(args.Radius) - v4
	} else if shape == 3 {
		v5 = float64(sub_54A990(args.Center, C.float(args.Radius), a1, &v8))
	} else {
		v8.field_0 = C.float(float32(args.Center.field_0) - AsObjectP(p1).PosVec.X)
		v3 := float64(args.Center.field_4) - float64(AsObjectP(p1).PosVec.Y)
		v8.field_4 = C.float(v3)
		v4 := math.Sqrt(v3*float64(v8.field_4) + float64(v8.field_0)*float64(v8.field_0))
		v5 = float64(args.Radius) - v4
	}
	if v5 > 0.0 {
		C.c295_call_5180B0_cb(args.Callback, a1, C.uint32_t(args.Arg))
	}
}

//export nox_xxx_netSendComplexObject_518960
func nox_xxx_netSendComplexObject_518960(a1 C.int, a2 *C.uint32_t, a3 C.int) C.int {
	v3 := a1
	p4 := unsafe.Pointer(a2)
	if a3 != 0 {
		v5 := unsafe.Pointer(AsObjectP(p4).HealthData)
		if v5 != nil {
			v6 := AsObjectP(p4).UpdateData
			if uint32(C.gameFrame())-AsObjectP(p4).Frame134 > 2 {
				v7 := *(*int16)(v5)
				v8 := int16(asMonsterUpdate(v6).HealthGraph103[v3])
				if v7 != v8 {
					C.nox_xxx_netReportHealthDelta_4D8760(v3, C.short(AsObjectP(p4).NetCode), C.short(v7-v8))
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
	v18.Unit.set(uint16(C.nox_xxx_netGetUnitCodeServ_578AC0((*C.nox_object_t)(p4))))
	v18.X.set(uint16(C.nox_float2int(C.float(AsObjectP(p4).PosVec.X))))
	v18.Y.set(uint16(C.nox_float2int(C.float(AsObjectP(p4).PosVec.Y))))
	v13 := AsObjectP(p4).UpdateData
	v18.Animation = byte(C.nox_xxx_mobActionToAnimation_533790(C.int(uintptr(p4))))
	v18.Frame = asMonsterUpdate(v13).Field120_1
	if uint8(AsObjectP(p4).ObjSubClass)&0x10 != 0 && asMonsterUpdate(v13).Field523_2 != 0 && nox_common_randomInt_415FA0(0, 10) >= 8 {
		v18.Animation = 14
		var frMax, frDum C.int
		C.nox_xxx_animPlayerGetFrameRange_4F9F90(50, &frMax, &frDum)
		v18.Frame = byte(nox_common_randomInt_415FA0(0, int(frMax)))
	}
	var a2a C.int2
	C.nox_xxx_xferIndexedDirection_509E20(C.int(int16(AsObjectP(p4).Direction1)), &a2a)
	d := byte(a2a.field_0) + 3*byte(a2a.field_4) + 4
	if d > 3 {
		d--
	}
	v18.Animation |= 16 * d
	return C.int(bool2int(bool(C.nox_netlist_addToMsgListSrv_40EF40(v3, (*C.uchar)(p18), 11))))
}

//export nox_xxx_netSpriteUpdate_518AE0
func nox_xxx_netSpriteUpdate_518AE0(a1, a2 C.int, a3 *C.uint32_t) C.int {
	p3 := unsafe.Pointer(a3)
	v4 := uint16(C.nox_xxx_netGetUnitCodeServ_578AC0((*C.nox_object_t)(p3)))
	v5 := uint32(AsObjectP(p3).ObjClass)
	buf, freeBuf := alloc.New(spriteStatePacket{})
	defer freeBuf()
	pBuf := unsafe.Pointer(buf)
	buf.Unit.set(v4)
	if v5&0x400000 != 0 && uint32(AsObjectP(p3).ObjSubClass)&0x18 != 0 {
		buf.Op = 0xB3 // -77
		buf.State = *(*uint8)(AsObjectP(p3).UpdateData)
		return C.nox_xxx_netSendPacket1_4E5390(a2, C.int(uintptr(pBuf)), 4, 0, 1)
	}
	v7 := uint32(AsObjectP(p3).TypeInd)
	if v7 == memmap.Uint32(0x5D4594, 2386972) {
		buf.Op = 57
		buf.State = (*pentagramState)(AsObjectP(p3).UpdateData).Frame
		return C.nox_netlist_addToMsgListCli_40EBC0(a2, 1, (*C.uchar)(pBuf), 4)
	}
	if v7 == memmap.Uint32(0x5D4594, 2386980) {
		buf.Op = 57
		buf.State = ^(byte(uint32(AsObjectP(p3).ObjFlags) >> 24)) & 1
		return C.nox_netlist_addToMsgListCli_40EBC0(a2, 1, (*C.uchar)(pBuf), 4)
	}
	if v7 == memmap.Uint32(0x5D4594, 2386976) {
		buf.Op = 0xB4 // -76
		buf.State = *(*uint8)(AsObjectP(p3).UpdateData) & 1
		return C.nox_netlist_addToMsgListCli_40EBC0(a2, 1, (*C.uchar)(pBuf), 4)
	}
	if v5&0x4000 != 0 {
		buf.Op = 57
		buf.State = uint8(AsObjectP(p3).UpdateDataElevator().Field_4) >> 2
		return C.nox_netlist_addToMsgListCli_40EBC0(a2, 1, (*C.uchar)(pBuf), 4)
	}
	if v5&0x8000 != 0 {
		v12 := AsObjectP(p3).UpdateDataElevator()
		buf.Op = 57
		if v12 != nil && v12.Target != nil {
			buf.State = uint8(v12.Target.UpdateDataElevator().Field_4) >> 2
		} else {
			buf.State = 0
		}
		return C.nox_netlist_addToMsgListCli_40EBC0(a2, 1, (*C.uchar)(pBuf), 4)
	}
	if v5&0x80 != 0 {
		buf.Op = 0xB2 // -78
		buf.State = uint8((*server.DoorUpdateData)(AsObjectP(p3).UpdateData).Angle)
		return C.nox_netlist_addToMsgListCli_40EBC0(a2, 1, (*C.uchar)(pBuf), 4)
	}
	C.nox_xxx_netUpdateObjectSpecial_527E50((*C.nox_object_t)(intPtr(a1)), (*C.nox_object_t)(p3))
	return 0
}

//export nox_xxx_netPlayerObjSend_518C30
func nox_xxx_netPlayerObjSend_518C30(a1p, a2p *C.nox_object_t, a3, a4 C.int) C.int {
	p1 := unsafe.Pointer(a1p)
	p2 := unsafe.Pointer(a2p)
	v23 := AsObjectP(p1).UpdateData
	v6 := AsObjectP(p2).UpdateData
	v7 := int(asPlayerUpdate(v23).Player.PlayerInd)
	if a4 != 0 {
		v8 := AsObjectP(p2).HealthData
		if v8 != nil && uint32(C.gameFrame())-AsObjectP(p2).Frame134 > 2 {
			v9 := int16(v8.Cur)
			healthGraph := unsafe.Slice((*uint16)(unsafe.Pointer(&asPlayerUpdate(v6).Field3)), 32)
			v10 := int16(healthGraph[v7])
			if v9 != v10 {
				C.nox_xxx_netReportHealthDelta_4D8760(C.int(v7), C.short(AsObjectP(p2).NetCode), C.short(v9-v10))
				healthGraph[v7] = AsObjectP(p2).HealthData.Cur
			}
		}
	}
	if p1 == p2 {
		C.nox_xxx_playerReportAnything_4D9900(C.int(uintptr(p1)))
	}
	asPlayerUpdate(v23).Player.Briefings[11+int(asPlayerUpdate(v6).Player.PlayerInd)] = uint32(C.gameFrame())
	v22, free22 := alloc.New(playerUpdatePacket{})
	defer free22()
	p22 := unsafe.Pointer(v22)
	v22.Op = 0xC3 // -61
	v22.TypeID.set(AsObjectP(p2).TypeInd)
	v22.Unit.set(uint16(C.nox_xxx_netGetUnitCodeServ_578AC0(a2p)))
	v22.X.set(uint16(C.nox_float2int(C.float(AsObjectP(p2).PosVec.X))))
	v22.Y.set(uint16(C.nox_float2int(C.float(AsObjectP(p2).PosVec.Y))))
	v22.Animation = 0
	v22.State = byte(C.nox_common_mapPlrActionToStateId_4FA2B0(a2p))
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
		var frMax, frDiv C.int
		C.nox_xxx_animPlayerGetFrameRange_4F9F90(52, &frMax, &frDiv)
		diff := uint32(C.gameFrame()) - asPlayerUpdate(v6).Field41
		v18 := int32(diff / (uint32(frDiv) + 1))
		if v18 >= int32(frMax) || diff >= 4 {
			asPlayerUpdate(v6).Field41 = 0
		} else {
			v22.State = 52
			v22.Frame = byte(v18)
		}
	}
	var a2a C.int2
	C.nox_xxx_xferIndexedDirection_509E20(C.int(int16(AsObjectP(p2).Direction1)), &a2a)
	d := byte(a2a.field_0) + 3*byte(a2a.field_4) + 4
	if d > 3 {
		d--
	}
	v22.Animation |= 16 * d
	plInd := C.int(asPlayerUpdate(v23).Player.PlayerInd)
	if a3 != 0 {
		return C.int(bool2int(bool(C.nox_netlist_addToMsgListSrv_40EF40(plInd, (*C.uchar)(p22), 12))))
	}
	return C.nox_netlist_addToMsgListCli_40EBC0(plInd, 1, (*C.uchar)(p22), 12)
}

//export nox_xxx_netSendObjects2Plr_519410
func nox_xxx_netSendObjects2Plr_519410(a1p, a2p *C.nox_object_t) C.char {
	p1 := unsafe.Pointer(a1p)
	p2 := unsafe.Pointer(a2p)
	v13 := AsObjectP(p1).UpdateData
	v2 := C.int(0)
	v5 := int(asPlayerUpdate(v13).Player.PlayerInd)
	v4 := C.int(uint8(AsObjectP(p2).ObjFlags))
	if uint8(AsObjectP(p2).ObjFlags)&0x20 == 0 && uint32(AsObjectP(p2).ObjClass)&0x40000000 == 0 {
		v6 := uint32(1) << uint(v5)
		if p2 != p1 && v6&AsObjectP(p2).Field35 != 0 {
			flag := C.int(0)
			if v6&AsObjectP(p2).Field36 != 0 {
				flag = 1
			}
			C.nox_xxx_netFriendAddRemove_4D97A0(C.int(v5), (*C.uint32_t)(p2), flag)
			v4 = C.int(^byte(v6))
			AsObjectP(p2).Field35 = AsObjectP(p2).Field35 &^ v6
		}
		if v6&AsObjectP(p2).Field38 != 0 || uint8(AsObjectP(p2).ObjClass)&1 != 0 {
			ok := uint32(AsObjectP(p2).ObjFlags)&0x800 == 0 || C.nox_xxx_unitHasThatParent_4EC4F0(a2p, a1p) != 0
			if !ok {
				if C.nox_common_gameFlags_check_40A5C0(512) {
					v4 = 1
					ok = true
				} else {
					v4 = 0
				}
			}
			if ok {
				v8 := unsafe.Pointer(asPlayerUpdate(v13).Player)
				var v14 C.float4
				v14.field_0 = C.float(AsPlayerP(v8).Pos3632Vec.X)
				v14.field_4 = C.float(AsPlayerP(v8).Pos3632Vec.Y)
				v14.field_8 = C.float(AsObjectP(p2).PosVec.X)
				v14.field_C = C.float(AsObjectP(p2).PosVec.Y)
				v4 = C.int(uint32(AsObjectP(p2).ObjClass))
				visible := uint32(AsObjectP(p2).ObjClass)&0x20400000 != 0
				if !visible {
					v4 = C.nox_xxx_playerMapTracksObj_4173D0(C.int(v5), a2p)
					visible = v4 != 0
				}
				if !visible {
					v4 = C.nox_xxx_mapTraceRay_535250(&v14, nil, nil, 69)
					visible = v4 != 0
				}
				if visible {
					if v6&AsObjectP(p2).Field37 != 0 {
						if uint8(AsObjectP(p2).Field5)&0x20 != 0 {
							return C.char(v4)
						}
					} else if AsObjectP(p2).Field140[v5]&0xFFF != 0 {
						cur := AsObjectP(p2).Field140[v5]
						AsObjectP(p2).Field140[v5] = cur | ((cur & 0xFFF) << 16)
					}
					v11 := uint32(AsObjectP(p2).ObjClass)
					if v11&0x400000 != 0 {
						v2 = nox_xxx_netSpriteUpdate_518AE0(C.int(uintptr(p1)), C.int(v5), (*C.uint32_t)(p2))
					} else if v11&0x200000 != 0 {
						if v11&2 != 0 {
							v2 = nox_xxx_netSendComplexObject_518960(C.int(v5), (*C.uint32_t)(p2), 1)
						} else if v11&4 != 0 {
							v2 = nox_xxx_netPlayerObjSend_518C30(a1p, a2p, 1, 1)
						} else {
							v2 = C.nox_xxx_netSendPhantomPlrMb_5187E0(C.int(v5), C.int(uintptr(p2)))
						}
					} else if v11&0x100000 != 0 {
						v2 = C.nox_xxx_netSendSimpleObj_5188A0(C.int(v5), C.int(uintptr(p2)))
					} else {
						AsObjectP(p2).Field38 = 0
					}
					v4 = C.int(byte(C.nox_xxx_netUpdateObjectSpecial_527E50(a1p, a2p)))
					if v2 != 0 {
						nv := v6 | AsObjectP(p2).Field37
						AsObjectP(p2).Field38 = AsObjectP(p2).Field38 &^ v6
						AsObjectP(p2).Field37 = nv
						v4 = C.int(nv)
					}
				} else if v6&AsObjectP(p2).Field37 != 0 {
					if uint8(AsObjectP(p2).ObjClass)&6 != 0 {
						C.nox_xxx_netObjectOutOfSight_528A60(C.int(v5), (*C.uint32_t)(p2))
					} else {
						C.nox_xxx_netObjectInShadows_528A90(C.int(v5), (*C.uint32_t)(p2))
					}
					nv := ^v6 & AsObjectP(p2).Field37
					AsObjectP(p2).Field38 = AsObjectP(p2).Field38 | v6
					AsObjectP(p2).Field37 = nv
					v4 = C.int(nv)
				}
			}
		}
	}
	return C.char(v4)
}

//export nox_xxx_spawnHecubahQuest_51A5A0
func nox_xxx_spawnHecubahQuest_51A5A0(a1 *C.int) {
	p1 := unsafe.Pointer(a1)
	csH := C.CString("Hecubah")
	v1 := unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(csH))
	C.free(unsafe.Pointer(csH))
	v16 := float32(C.sub_4E40F0())
	if v1 != nil {
		v2 := AsObjectP(v1).UpdateData
		var v4 int32
		if def := asMonsterUpdate(v2).MonsterDef; def != nil {
			v4 = int32(def.HealthQuest72)
		} else {
			v4 = int32((*server.HealthData)(nox_xxx_objectTypeByIndHealthData(int(AsObjectP(v1).TypeInd))).Max)
		}
		if v16 < 1.0 {
			v16 = 1.0
		}
		v5 := float64(v4) * float64(v16)
		v17 := C.float(v5)
		C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(v1), C.uint16_t(int64(v5)))
		hpData := unsafe.Pointer(AsObjectP(v1).HealthData)
		(*server.HealthData)(hpData).Max = uint16(C.nox_float2int(v17))
		if *(*uint16)(hpData) == 0 {
			C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(v1), 1)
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
		csS := C.CString("HecubahQuestSkill")
		C.nox_xxx_gamedataGetFloat_419D40(csS)
		C.free(unsafe.Pointer(csS))
		asMonsterUpdate(v2).Field330 = math.Float32frombits(1062836634)
		pos := (*C.float2)(p1)
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v1), nil, pos.field_0, pos.field_4)
		csR := C.CString("RewardMarker")
		v7 := unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(csR))
		C.free(unsafe.Pointer(csR))
		if v7 != nil {
			for k := 0; k < 4; k++ {
				st := C.nox_game_getQuestStage_4E3CC0()
				rew := unsafe.Pointer(C.nox_server_rewardgen_activateMarker_4F0720(C.int(uintptr(v7)), C.uint(st+2)))
				if rew != nil {
					C.nox_xxx_inventoryPutImpl_4F3070((*C.nox_object_t)(v1), (*C.nox_object_t)(rew), 0)
				}
			}
			C.nox_xxx_objectFreeMem_4E38A0((*C.nox_object_t)(v7))
		}
	}
}

//export nox_xxx_spawnNecroQuest_51A7A0
func nox_xxx_spawnNecroQuest_51A7A0(a1 *C.int) {
	p1 := unsafe.Pointer(a1)
	csN := C.CString("Necromancer")
	v1 := unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(csN))
	C.free(unsafe.Pointer(csN))
	v10 := float32(C.sub_4E40F0())
	if v1 != nil {
		v2 := AsObjectP(v1).UpdateData
		var v4 int32
		if def := asMonsterUpdate(v2).MonsterDef; def != nil {
			v4 = int32(def.HealthQuest72)
		} else {
			v4 = int32((*server.HealthData)(nox_xxx_objectTypeByIndHealthData(int(AsObjectP(v1).TypeInd))).Max)
		}
		if v10 < 1.0 {
			v10 = 1.0
		}
		v5 := float64(v4) * float64(v10)
		v11 := C.float(v5)
		C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(v1), C.uint16_t(int64(v5)))
		hpData := unsafe.Pointer(AsObjectP(v1).HealthData)
		(*server.HealthData)(hpData).Max = uint16(C.nox_float2int(v11))
		if *(*uint16)(hpData) == 0 {
			C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(v1), 1)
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
		pos := (*C.float2)(p1)
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v1), nil, pos.field_0, pos.field_4)
		csR := C.CString("RewardMarker")
		v7 := unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(csR))
		C.free(unsafe.Pointer(csR))
		if v7 != nil {
			st := C.nox_game_getQuestStage_4E3CC0()
			rew := unsafe.Pointer(C.nox_server_rewardgen_activateMarker_4F0720(C.int(uintptr(v7)), C.uint(st+2)))
			if rew != nil {
				C.nox_xxx_inventoryPutImpl_4F3070((*C.nox_object_t)(v1), (*C.nox_object_t)(rew), 0)
			}
			C.nox_xxx_objectFreeMem_4E38A0((*C.nox_object_t)(v7))
		}
	}
}

//export nox_xxx_updateFallLogic_51B870
func nox_xxx_updateFallLogic_51B870(a1p *C.nox_object_t) {
	p1 := unsafe.Pointer(a1p)
	v2 := uint32(AsObjectP(p1).ObjFlags)
	v3 := float64(AsObjectP(p1).ZVal)
	if v2&0x40000 != 0 {
		v10 := C.float(v3 + float64(AsObjectP(p1).Field27))
		C.nox_xxx_unitRaise_4E46F0(a1p, v10)
		v4 := float64(AsObjectP(p1).Field27) - 1.0
		AsObjectP(p1).ForceVec.X = 0
		AsObjectP(p1).ForceVec.Y = 0
		AsObjectP(p1).VelVec.X = 0
		AsObjectP(p1).VelVec.Y = 0
		AsObjectP(p1).Field27 = float32(v4)
		v5 := float64(AsObjectP(p1).PosVec.X) - float64(AsObjectP(p1).Pos39.X)
		v6 := float64(AsObjectP(p1).PosVec.Y) - float64(AsObjectP(p1).Pos39.Y)
		v13 := float32(v6)
		v7 := math.Sqrt(v6*float64(v13) + v5*v5)
		v14 := float32(v7)
		if v7 > 0.0 {
			AsObjectP(p1).ForceVec.X = float32(v5 * -3.0 / float64(v14))
			AsObjectP(p1).ForceVec.Y = float32(float64(v13) * -3.0 / float64(v14))
		}
		if AsObjectP(p1).ZVal < -50.0 {
			C.nox_xxx_unitRaise_4E46F0(a1p, 90.0)
			AsObjectP(p1).ObjFlags = object.Flags(uint32(AsObjectP(p1).ObjFlags) & 0xFFFBFFFF)
			C.nox_xxx_unitMove_4E7010(a1p, (*C.float2)(unsafe.Pointer(&AsObjectP(p1).Field41)))
		}
	} else if v3 != 0.0 || AsObjectP(p1).Field27 != 0.0 {
		if v2&0x800000 != 0 {
			v11 := C.float(AsObjectP(p1).ZVal + AsObjectP(p1).Field27)
			C.nox_xxx_unitRaise_4E46F0(a1p, v11)
			if AsObjectP(p1).ZVal >= 0.0 {
				AsObjectP(p1).Field27 = float32(float64(AsObjectP(p1).Field27) - 0.5)
			} else {
				C.nox_xxx_unitRaise_4E46F0(a1p, 0.0)
				v8 := -float64(AsObjectP(p1).Field27) * float64(math.Float32frombits(AsObjectP(p1).Field29)) * 0.1
				AsObjectP(p1).Field27 = float32(v8)
				if v8 < 2.0 {
					C.nox_xxx_unitRaise_4E46F0(a1p, 0.0)
					AsObjectP(p1).Field27 = 0
				}
			}
		} else if v2&0x100000 == 0 {
			if AsObjectP(p1).ZVal > 0.0 {
				if AsObjectP(p1).Field27 <= 0.0 {
					AsObjectP(p1).ObjFlags = object.Flags(v2 | 0x20000)
				}
				v12 := C.float(AsObjectP(p1).ZVal + AsObjectP(p1).Field27)
				C.nox_xxx_unitRaise_4E46F0(a1p, v12)
				AsObjectP(p1).Field27 = float32(float64(AsObjectP(p1).Field27) - 1.0)
			}
			if AsObjectP(p1).ZVal <= 0.0 {
				v9 := float64(AsObjectP(p1).Field27)
				AsObjectP(p1).ObjFlags = object.Flags(uint32(AsObjectP(p1).ObjFlags) & 0xFFFDFFFF)
				if v9 < 0.0 && uint8(AsObjectP(p1).ObjClass)&1 == 0 {
					C.nox_xxx_unitHasCollideOrUpdateFn_537610(a1p)
					if AsObjectP(p1).Field27 < -10.0 && uint8(AsObjectP(p1).ObjClass)&4 != 0 {
						C.nox_xxx_aud_501960(280, a1p, 0, 0)
					}
				}
				C.nox_xxx_unitRaise_4E46F0(a1p, 0.0)
				AsObjectP(p1).Field27 = 0
			}
		}
	}
}

//export sub_51D120
func sub_51D120(a1 *C.float) *C.uint32_t {
	var v3 C.float2
	if C.nox_xxx_mapGenFixCoords_4D3D90((*C.float2)(unsafe.Pointer(a1)), &v3) == 0 {
		return nil
	}
	v2 := unsafe.Pointer(nox_xxx_waypointNew_5798F0(float32(v3.field_0), float32(v3.field_4)))
	if v2 != nil {
		if C.dword_5d4594_2487244 != 0 && memmap.Uint32(0x973F18, 35976) == 1 {
			fl := C.char(memmap.Uint8(0x973F18, 35972))
			C.sub_51D300(C.int(C.dword_5d4594_2487244), C.int(uintptr(v2)), fl)
			C.sub_51D300(C.int(uintptr(v2)), C.int(C.dword_5d4594_2487244), fl)
		}
		C.dword_5d4594_2487244 = C.uint32_t(uintptr(v2))
	}
	return (*C.uint32_t)(v2)
}

//export sub_51D1A0
func sub_51D1A0(a1 *C.float2) *C.float {
	var a2 C.float2
	if C.nox_xxx_mapGenFixCoords_4D3D90(a1, &a2) == 0 {
		return nil
	}
	return (*C.float)(unsafe.Pointer(sub_579AD0(float32(a2.field_0), float32(a2.field_4))))
}

//export sub_51D3F0
func sub_51D3F0(a1, a2 *C.float2) *C.float2 {
	if a1 == nil {
		return nil
	}
	if a2 == nil {
		return nil
	}
	v3 := sub_51D1A0(a1)
	if v3 == nil {
		return nil
	}
	res := sub_51D1A0(a2)
	if res == nil {
		return nil
	}
	return (*C.float2)(intPtr(C.sub_51D2C0(C.int(uintptr(unsafe.Pointer(v3))), C.int(uintptr(unsafe.Pointer(res))))))
}

//export sub_51D5E0
func sub_51D5E0(a1 *C.float) *C.float {
	if a1 == nil {
		return nil
	}
	if memmap.Uint32(0x973F18, 35912) == 255 {
		return (*C.float)(u32Ptr(1))
	}
	var v2 C.float2
	C.nox_xxx_mapGenFixCoords_4D3D90((*C.float2)(unsafe.Pointer(a1)), &v2)
	res := sub_51D8F0(&v2)
	if res == 0 {
		return nil
	}
	if C.dword_5d4594_3835364 == 1 {
		res = sub_527380(&v2.field_0)
		if res == 0 {
			return nil
		}
	}
	return (*C.float)(u32Ptr(1))
}

//export sub_51D8F0
func sub_51D8F0(a1 *C.float2) C.int {
	v1 := float64(a1.field_0) + 11.5
	v2 := float64(a1.field_4) + 11.5
	v16 := float32(v2)
	v3 := C.int(int64(v1 * 0.021739131))
	v4 := C.int(int64(v2 * 0.021739131))
	v5 := C.int(int32(int64(v1)) % 46)
	v6 := C.int(int64(v16) % 46)
	if memmap.Uint32(0x973F18, 35912) == 255 {
		return C.sub_51D9C0(v3, v4, v5, v6, 0)
	}
	tile, freeTile := alloc.New(tilePlacement{})
	defer freeTile()
	*tile = tilePlacement{Image: memmap.Uint32(0x973F18, 35912), Variation: uint32(C.dword_5d4594_3835348), X: 0xffffffff, Y: 0xffffffff, Field24: 255}
	return C.sub_51D9C0(v3, v4, v5, v6, C.int(uintptr(unsafe.Pointer(tile))))
}

type sentryArgs struct {
	Source uint32
	Line   *C.float4
}

type radiusArgs struct {
	Center   *C.float2
	Radius   float32
	Callback unsafe.Pointer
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
