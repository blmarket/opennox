package legacy

/*
#include <stdlib.h>
#include <string.h>
#include <stddef.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "client__system__ctrlevnt.h"
#include "common__binfile.h"
#include "common__crypt.h"
#include "common__net_list.h"
#include "common__system__team.h"
#include "server__gamemech__explevel.h"
#include "server__magic__plyrspel.h"
#include "server__system__trade.h"
#include "client__gui__window.h"
#include "client__video__draw_common.h"
#include "common__magic__speltree.h"
#include "server__script__script.h"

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

static size_t c295_monsterDef_name_off() {
	return offsetof(nox_monsterDef_t, name);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_updateSentryGlobe_510E60
func nox_xxx_updateSentryGlobe_510E60(a1 C.int) C.int {
	p1 := intPtr(a1)
	result := ldI32(p1, 16)
	v2 := ldPtr(p1, 748)
	if result >= 0 {
		stU32(p1, 500, 0)
		stU32(p1, 496, uint32(C.dword_5d4594_2386564))
		if C.dword_5d4594_2386564 != 0 {
			stU32(u32Ptr(uint32(C.dword_5d4594_2386564)), 500, uint32(a1))
		}
		C.dword_5d4594_2386564 = C.uint32_t(a1)
		result = int32(ldU32(p1, 16) | 0x80000000)
		stU32(p1, 16, uint32(result))
	}
	if ldU8(p1, 16)&0x20 != 0 {
		result = int32(uintptr(unsafe.Pointer(C.nox_xxx_sentryUpdateList_510FD0((*C.uint32_t)(p1)))))
	}
	if ldU32(p1, 16)&0x1000000 != 0 {
		var a1a, v10 C.float4
		var a2 C.float2
		a1a.field_0 = C.float(ldF32(p1, 56))
		a1a.field_4 = C.float(ldF32(p1, 60))
		ang := float64(ldF32(v2, 0))
		a1a.field_8 = C.float(math.Cos(ang)*600.0 + float64(ldF32(p1, 56)))
		a1a.field_C = C.float(math.Sin(ang)*600.0 + float64(ldF32(p1, 60)))
		if C.nox_xxx_mapTraceRay_535250(&a1a, &a2, nil, 5) != 0 {
			stF32(p1, 156, float32(a1a.field_8))
			stF32(p1, 160, float32(a1a.field_C))
		} else {
			stF32(p1, 156, float32(a2.field_0))
			stF32(p1, 160, float32(a2.field_4))
			a1a.field_8 = a2.field_0
			a1a.field_C = a2.field_4
		}
		stF32(v2, 0, ldF32(v2, 8)+ldF32(v2, 0))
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
		v8, free8 := alloc.Make([]uint32{}, 2)
		defer free8()
		a1aCopy, freeCopy := alloc.New(a1a)
		defer freeCopy()
		v8[0] = uint32(a1)
		v8[1] = uint32(uintptr(unsafe.Pointer(a1aCopy)))
		C.c295_getUnitsInRect_sentry(&v10, unsafe.Pointer(&v8[0]))
	} else {
		stU32(v2, 0, ldU32(v2, 4))
	}
	return C.int(result)
}

//export sub_511100
func sub_511100(a1 C.int) {
	v2 := unsafe.Pointer(C.nox_common_playerInfoFromNum_417090(a1))
	v4 := float64(ldU16(v2, 10))
	v9 := float32(float64(ldF32(v2, 908*4)) - v4)
	v13 := float32(float64(ldU16(v2, 12)))
	v10 := ldF32(v2, 909*4) - v13
	v11 := float32(v4 + float64(ldF32(v2, 908*4)))
	i := v13 + ldF32(v2, 909*4)
	for v3 := u32Ptr(uint32(C.dword_5d4594_2386564)); v3 != nil; v3 = ldPtr(v3, 496) {
		if ldU32(v3, 16)&0x1000000 != 0 {
			var v5 float64
			var v6, v7, v8 float32
			x1, x2 := ldF32(v3, 56), ldF32(v3, 156)
			if float64(x1) >= float64(x2) {
				v5 = float64(x1)
				v6 = x2
			} else {
				v5 = float64(x2)
				v6 = x1
			}
			y1, y2 := ldF32(v3, 60), ldF32(v3, 160)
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
			ud := ldPtr(v3, 748)
			stU32(ud, 0, ldU32(ud, 4))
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
		if ldU8(j, 16)&2 != 0 || (ldU8(j, 8)&2 != 0 && C.nox_xxx_checkMobAction_50A0D0((*C.nox_object_t)(j), 67) != 0) {
			stU32(j, 100, 0)
			stU32(j, 96, 0)
			stU32(j, 84, 0)
			stU32(j, 80, 0)
		} else {
			var v4 float64
			var v13 float32
			if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(j), 5) != 0 ||
				C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(j), 25) != 0 ||
				C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(j), 28) != 0 {
				v4 = float64(ldF32(j, 96))
				v13 = ldF32(j, 100)
			} else {
				v4 = float64(ldF32(j, 96) + ldF32(j, 88))
				v13 = ldF32(j, 100) + ldF32(j, 92)
			}
			v5 := ldF32(j, 64)
			stF32(j, 80, ldF32(j, 80)+float32((v4-float64(ldF32(j, 80)*ldF32(j, 112)))*float64(step)))
			stF32(j, 84, ldF32(j, 84)+(v13-ldF32(j, 84)*ldF32(j, 112))*float32(step))
			var v16 C.float4
			v16.field_0 = C.float(v5)
			v16.field_4 = C.float(ldF32(j, 68))
			v16.field_8 = C.float(float32(step)*ldF32(j, 80) + ldF32(j, 64))
			v16.field_C = C.float(float32(step)*ldF32(j, 84) + ldF32(j, 68))
			v8 := C.char(((ldU32(j, 16) >> 12) & 4) | 1)
			objType := uint32(ldU16(j, 4))
			for off := uintptr(2386580); off < 2386620; off += 4 {
				if objType == memmap.Uint32(0x5D4594, off) {
					v8 = C.char(((ldU32(j, 16) >> 12) & 4) | 0x41)
					break
				}
			}
			if C.nox_xxx_mapTraceRay_535250(&v16, nil, nil, v8) != 0 {
				stF32(j, 64, float32(v16.field_8))
				stF32(j, 68, float32(v16.field_C))
			}
			if ldU32(j, 16)&0x4000 == 0 && ldU32(j, 556) != 0 &&
				C.nox_xxx_tileNFromPoint_411160((*C.float2)(unsafe.Add(j, 64))) == 6 {
				var v15 C.float2
				C.nox_xxx_collSysAddCollision_548630(C.int(uintptr(j)), 6, &v15)
			}
			v10 := math.Abs(float64(ldF32(j, 64) - ldF32(j, 56)))
			v11 := math.Abs(float64(ldF32(j, 68) - ldF32(j, 60)))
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
	if int8(ldU32(p1, 16)>>8) >= 0 && ldU8(p1, 8)&2 != 0 {
		C.nox_xxx_monsterClearActionStack_50A3A0(obj)
		v4 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 32, internCStr("GAME4_1.c"), 287)
		if v4 != nil {
			stU32(v4, 4, 8)
		}
		res := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 8, internCStr("GAME4_1.c"), 291)
		if res != nil {
			stF32(res, 4, float32(x))
			stF32(res, 8, float32(y))
			stU32(res, 12, 0)
		}
	}
}

//export nox_xxx_monsterGoPatrol_515680
func nox_xxx_monsterGoPatrol_515680(a1p *C.nox_object_t, a2p unsafe.Pointer) {
	if a1p == nil {
		return
	}
	p1 := unsafe.Pointer(a1p)
	v2 := ldPtr(p1, 748)
	if ldU8(p1, 8)&2 != 0 && ldU32(p1, 16)&0x8000 == 0 {
		var v5 C.float2
		v5.field_0 = C.float(ldF32(a2p, 8) - ldF32(a2p, 0))
		v5.field_4 = C.float(ldF32(a2p, 12) - ldF32(a2p, 4))
		C.nox_xxx_monsterClearActionStack_50A3A0(a1p)
		v4 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 4, internCStr("GAME4_1.c"), 317)
		if v4 != nil {
			stU32(v4, 4, ldU32(a2p, 0))
			stU32(v4, 8, ldU32(a2p, 4))
			stU32(v4, 12, uint32(nox_xxx_math_509ED0(&v5)))
		}
		stU32(v2, 1312, ldU32(a2p, 16))
	}
}

//export nox_xxx_monsterActionMelee_515A30
func nox_xxx_monsterActionMelee_515A30(a1p *C.nox_object_t, a2 *C.float2) {
	if a1p == nil {
		return
	}
	p1 := unsafe.Pointer(a1p)
	if ldU8(p1, 8)&2 != 0 && ldU32(p1, 16)&0x8000 == 0 && C.nox_xxx_monsterCanMelee_534220(C.int(uintptr(p1))) != 0 {
		C.nox_xxx_monsterClearActionStack_50A3A0(a1p)
		v3 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 32, internCStr("GAME4_1.c"), 343)
		if v3 != nil {
			stU32(v3, 4, 16)
		}
		nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 16, internCStr("GAME4_1.c"), 347)
		v4 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 51, internCStr("GAME4_1.c"), 348)
		if v4 != nil {
			stF32(v4, 4, float32(C.sub_534470(C.int(uintptr(p1))))+ldF32(p1, 176))
			stF32(v4, 12, float32(a2.field_0))
			stF32(v4, 16, float32(a2.field_4))
		}
		v5 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 7, internCStr("GAME4_1.c"), 354)
		if v5 != nil {
			stF32(v5, 4, float32(a2.field_0))
			stF32(v5, 8, float32(a2.field_4))
			stU32(v5, 12, 0)
		}
	}
}

//export nox_xxx_monsterMissileAttack_515B80
func nox_xxx_monsterMissileAttack_515B80(a1p *C.nox_object_t, a2 *C.float2) {
	if a1p == nil || a2 == nil {
		return
	}
	p1 := unsafe.Pointer(a1p)
	if ldU8(p1, 8)&2 != 0 && ldU32(p1, 16)&0x8000 == 0 && C.nox_xxx_monsterCanShoot_534280(C.int(uintptr(p1))) != 0 {
		C.nox_xxx_monsterClearActionStack_50A3A0(a1p)
		v3 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 32, internCStr("GAME4_1.c"), 380)
		if v3 != nil {
			stU32(v3, 4, 17)
		}
		v4 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 17, internCStr("GAME4_1.c"), 384)
		if v4 != nil {
			stF32(v4, 4, float32(a2.field_0))
			stF32(v4, 8, float32(a2.field_4))
			stU32(v4, 12, 0)
		}
	}
}

//export sub_516D00
func sub_516D00(a1p *C.nox_object_t) C.uint {
	p1 := unsafe.Pointer(a1p)
	result := C.uint(uintptr(p1))
	if p1 != nil && ldU8(p1, 8)&2 != 0 && ldU32(p1, 16)&0x8000 != 0 {
		ud := ldPtr(p1, 748)
		stU32(ud, 1440, ldU32(ud, 1440)&0xFFEFFFFF)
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
	v2, free2 := alloc.Make([]C.uint8_t{}, 256)
	defer free2()
	for C.nox_xxx_readStr_517090(v1, &v2[0]) != 0 && nox_xxx_servParseMonsterDef_517170(v1, (*C.char)(unsafe.Pointer(&v2[0]))) != 0 {
	}
	C.nox_binfile_close_408D90(v1)
	return 1
}

//export nox_xxx_servParseMonsterDef_517170
func nox_xxx_servParseMonsterDef_517170(a1 *C.FILE, a2 *C.char) C.int {
	v3 := (*C.nox_monsterDef_t)(C.calloc(1, C.sizeof_nox_monsterDef_t))
	if v3 == nil {
		return 0
	}
	p3 := unsafe.Pointer(v3)
	C.strcpy((*C.char)(unsafe.Add(p3, uintptr(C.c295_monsterDef_name_off()))), a2)
	v10, free10 := alloc.Make([]C.char{}, 256)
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
		v6 := unsafe.Add(p3, uintptr(memmap.Uint32(0x587000, v4Off+8)))
		switch memmap.Uint32(0x587000, v4Off+4) {
		case 0:
			C.nox_xxx_readStr_517090(a1, p10u)
			stU32(v6, 0, uint32(C.atoi(&v10[0])))
		case 1:
			C.nox_xxx_readStr_517090(a1, p10u)
			stF32(v6, 0, float32(C.atof(&v10[0])))
		case 2:
			C.nox_xxx_readStr_517090(a1, p10u)
			stU32(v6, 0, uint32(C.nox_xxx_utilFindSound_40AF50(&v10[0])))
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
			stU16(v6, 0, uint16(v9))
		case 7:
			C.nox_xxx_readStr_517090(a1, (*C.uint8_t)(v6))
			if C.strcmp(csNull, (*C.char)(v6)) == 0 {
				stU8(v6, 0, 0)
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
		p0 := intPtr(arg0)
		a3, free3 := alloc.Make([]uint32{}, 4)
		defer free3()
		a3[0] = uint32(arg0)
		a3[1] = math.Float32bits(float32(a2))
		a3[2] = uint32(arg8)
		a3[3] = uint32(a4)
		var rect C.float4
		rect.field_0 = C.float(float64(ldF32(p0, 0)) - float64(a2))
		rect.field_4 = C.float(float64(ldF32(p0, 4)) - float64(a2))
		rect.field_8 = C.float(float64(a2) + float64(ldF32(p0, 0)))
		rect.field_C = C.float(float64(a2) + float64(ldF32(p0, 4)))
		C.c295_getUnitsInRect_5180B0(&rect, unsafe.Pointer(&a3[0]))
	}
	return arg0
}

//export sub_5180B0
func sub_5180B0(a1, a2 C.int) {
	if a1 == 0 || a2 == 0 {
		return
	}
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	var v5 float64
	var v8 C.float2
	shape := ldU32(p1, 172)
	if shape == 2 {
		v6 := ldPtr(p2, 0)
		v8.field_0 = C.float(ldF32(v6, 0) - ldF32(p1, 56))
		v7 := float64(ldF32(v6, 4)) - float64(ldF32(p1, 60))
		v8.field_4 = C.float(v7)
		v4 := math.Sqrt(v7*float64(v8.field_4)+float64(v8.field_0)*float64(v8.field_0)) - float64(ldF32(p1, 176))
		v5 = float64(ldF32(p2, 4)) - v4
	} else if shape == 3 {
		v5 = float64(sub_54A990((*C.float2)(ldPtr(p2, 0)), C.float(ldF32(p2, 4)), a1, &v8))
	} else {
		v2 := ldPtr(p2, 0)
		v8.field_0 = C.float(ldF32(v2, 0) - ldF32(p1, 56))
		v3 := float64(ldF32(v2, 4)) - float64(ldF32(p1, 60))
		v8.field_4 = C.float(v3)
		v4 := math.Sqrt(v3*float64(v8.field_4) + float64(v8.field_0)*float64(v8.field_0))
		v5 = float64(ldF32(p2, 4)) - v4
	}
	if v5 > 0.0 {
		C.c295_call_5180B0_cb(ldPtr(p2, 8), a1, C.uint32_t(ldU32(p2, 12)))
	}
}

//export nox_xxx_netSendComplexObject_518960
func nox_xxx_netSendComplexObject_518960(a1 C.int, a2 *C.uint32_t, a3 C.int) C.int {
	v3 := a1
	p4 := unsafe.Pointer(a2)
	if a3 != 0 {
		v5 := ldPtr(p4, 139*4)
		if v5 != nil {
			v6 := ldPtr(p4, 187*4)
			if uint32(C.gameFrame())-ldU32(p4, 134*4) > 2 {
				v7 := ldI16(v5, 0)
				v8 := ldI16(v6, int(2*v3+412))
				if v7 != v8 {
					C.nox_xxx_netReportHealthDelta_4D8760(v3, C.short(ldU32(p4, 36)), C.short(v7-v8))
					stU16(v6, int(2*v3+412), ldU16(ldPtr(p4, 139*4), 0))
				}
			}
		}
	}
	v18, free18 := alloc.Make([]byte{}, 11)
	defer free18()
	p18 := unsafe.Pointer(&v18[0])
	v18[0] = 48
	stU16(p18, 3, ldU16(p4, 4))
	stU16(p18, 1, uint16(C.nox_xxx_netGetUnitCodeServ_578AC0((*C.nox_object_t)(p4))))
	stU16(p18, 5, uint16(C.nox_float2int(C.float(ldF32(p4, 56)))))
	stU16(p18, 7, uint16(C.nox_float2int(C.float(ldF32(p4, 60)))))
	v13 := ldPtr(p4, 187*4)
	v18[9] = byte(C.nox_xxx_mobActionToAnimation_533790(C.int(uintptr(p4))))
	v18[10] = ldU8(v13, 481)
	if ldU8(p4, 12)&0x10 != 0 && ldU8(v13, 2094) != 0 && nox_common_randomInt_415FA0(0, 10) >= 8 {
		v18[9] = 14
		var frMax, frDum C.int
		C.nox_xxx_animPlayerGetFrameRange_4F9F90(50, &frMax, &frDum)
		v18[10] = byte(nox_common_randomInt_415FA0(0, int(frMax)))
	}
	var a2a C.int2
	C.nox_xxx_xferIndexedDirection_509E20(C.int(ldI16(p4, 124)), &a2a)
	d := byte(a2a.field_0) + 3*byte(a2a.field_4) + 4
	if d > 3 {
		d--
	}
	v18[9] |= 16 * d
	return C.int(bool2int(bool(C.nox_netlist_addToMsgListSrv_40EF40(v3, (*C.uchar)(p18), 11))))
}

//export nox_xxx_netSpriteUpdate_518AE0
func nox_xxx_netSpriteUpdate_518AE0(a1, a2 C.int, a3 *C.uint32_t) C.int {
	p3 := unsafe.Pointer(a3)
	v4 := uint16(C.nox_xxx_netGetUnitCodeServ_578AC0((*C.nox_object_t)(p3)))
	v5 := ldU32(p3, 8)
	buf, freeBuf := alloc.Make([]byte{}, 4)
	defer freeBuf()
	pBuf := unsafe.Pointer(&buf[0])
	stU16(pBuf, 1, v4)
	if v5&0x400000 != 0 && ldU32(p3, 12)&0x18 != 0 {
		buf[0] = 0xB3 // -77
		buf[3] = ldU8(ldPtr(p3, 187*4), 0)
		return C.nox_xxx_netSendPacket1_4E5390(a2, C.int(uintptr(pBuf)), 4, 0, 1)
	}
	v7 := uint32(ldU16(p3, 4))
	if v7 == memmap.Uint32(0x5D4594, 2386972) {
		buf[0] = 57
		buf[3] = ldU8(ldPtr(p3, 187*4), 20)
		return C.nox_netlist_addToMsgListCli_40EBC0(a2, 1, (*C.uchar)(pBuf), 4)
	}
	if v7 == memmap.Uint32(0x5D4594, 2386980) {
		buf[0] = 57
		buf[3] = ^(byte(ldU32(p3, 16) >> 24)) & 1
		return C.nox_netlist_addToMsgListCli_40EBC0(a2, 1, (*C.uchar)(pBuf), 4)
	}
	if v7 == memmap.Uint32(0x5D4594, 2386976) {
		buf[0] = 0xB4 // -76
		buf[3] = ldU8(ldPtr(p3, 187*4), 0) & 1
		return C.nox_netlist_addToMsgListCli_40EBC0(a2, 1, (*C.uchar)(pBuf), 4)
	}
	if v5&0x4000 != 0 {
		buf[0] = 57
		buf[3] = ldU8(ldPtr(p3, 187*4), 16) >> 2
		return C.nox_netlist_addToMsgListCli_40EBC0(a2, 1, (*C.uchar)(pBuf), 4)
	}
	if v5&0x8000 != 0 {
		v12 := ldPtr(p3, 187*4)
		buf[0] = 57
		if v12 != nil && ldPtr(v12, 4) != nil {
			v13 := ldPtr(v12, 4)
			buf[3] = ldU8(ldPtr(v13, 748), 16) >> 2
		} else {
			buf[3] = 0
		}
		return C.nox_netlist_addToMsgListCli_40EBC0(a2, 1, (*C.uchar)(pBuf), 4)
	}
	if v5&0x80 != 0 {
		buf[0] = 0xB2 // -78
		buf[3] = ldU8(ldPtr(p3, 187*4), 12)
		return C.nox_netlist_addToMsgListCli_40EBC0(a2, 1, (*C.uchar)(pBuf), 4)
	}
	C.nox_xxx_netUpdateObjectSpecial_527E50((*C.nox_object_t)(intPtr(a1)), (*C.nox_object_t)(p3))
	return 0
}

//export nox_xxx_netPlayerObjSend_518C30
func nox_xxx_netPlayerObjSend_518C30(a1p, a2p *C.nox_object_t, a3, a4 C.int) C.int {
	p1 := unsafe.Pointer(a1p)
	p2 := unsafe.Pointer(a2p)
	v23 := ldPtr(p1, 748)
	v6 := ldPtr(p2, 187*4)
	v7 := int(ldU8(ldPtr(v23, 276), 2064))
	if a4 != 0 {
		v8 := ldPtr(p2, 139*4)
		if v8 != nil && uint32(C.gameFrame())-ldU32(p2, 134*4) > 2 {
			v9 := ldI16(v8, 0)
			v10 := ldI16(v6, 2*v7+12)
			if v9 != v10 {
				C.nox_xxx_netReportHealthDelta_4D8760(C.int(v7), C.short(ldU32(p2, 36)), C.short(v9-v10))
				stU16(v6, 2*v7+12, ldU16(ldPtr(p2, 139*4), 0))
			}
		}
	}
	if p1 == p2 {
		C.nox_xxx_playerReportAnything_4D9900(C.int(uintptr(p1)))
	}
	stU32(ldPtr(v23, 276), 4*int(ldU8(ldPtr(v6, 276), 2064))+4452, uint32(C.gameFrame()))
	v22, free22 := alloc.Make([]byte{}, 12)
	defer free22()
	p22 := unsafe.Pointer(&v22[0])
	v22[0] = 0xC3 // -61
	stU16(p22, 3, ldU16(p2, 4))
	stU16(p22, 1, uint16(C.nox_xxx_netGetUnitCodeServ_578AC0(a2p)))
	stU16(p22, 5, uint16(C.nox_float2int(C.float(ldF32(p2, 56)))))
	stU16(p22, 7, uint16(C.nox_float2int(C.float(ldF32(p2, 60)))))
	v22[9] = 0
	v22[11] = byte(C.nox_common_mapPlrActionToStateId_4FA2B0(a2p))
	v16 := ldU8(v6, 88)
	switch v16 {
	case 1, 2, 10, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 32:
		v22[10] = ldU8(v6, 236)
	default:
		v22[10] = 0xFF
	}
	if ldU16(v6, 160) != 0 && nox_common_randomInt_415FA0(0, 10) >= 8 {
		v22[11] = 50
		v22[10] = 0xFF
	}
	if (v16 == 3 || v16 == 4) && ldU32(p2, 131*4) == 16 {
		v22[11] = 51
		v22[10] = 0xFF
	}
	if ldU8(v6, 88) != 30 && ldU32(v6, 164) != 0 {
		var frMax, frDiv C.int
		C.nox_xxx_animPlayerGetFrameRange_4F9F90(52, &frMax, &frDiv)
		diff := uint32(C.gameFrame()) - ldU32(v6, 164)
		v18 := int32(diff / (uint32(frDiv) + 1))
		if v18 >= int32(frMax) || diff >= 4 {
			stU32(v6, 164, 0)
		} else {
			v22[11] = 52
			v22[10] = byte(v18)
		}
	}
	var a2a C.int2
	C.nox_xxx_xferIndexedDirection_509E20(C.int(ldI16(p2, 124)), &a2a)
	d := byte(a2a.field_0) + 3*byte(a2a.field_4) + 4
	if d > 3 {
		d--
	}
	v22[9] |= 16 * d
	plInd := C.int(ldU8(ldPtr(v23, 276), 2064))
	if a3 != 0 {
		return C.int(bool2int(bool(C.nox_netlist_addToMsgListSrv_40EF40(plInd, (*C.uchar)(p22), 12))))
	}
	return C.nox_netlist_addToMsgListCli_40EBC0(plInd, 1, (*C.uchar)(p22), 12)
}

//export nox_xxx_netSendObjects2Plr_519410
func nox_xxx_netSendObjects2Plr_519410(a1p, a2p *C.nox_object_t) C.char {
	p1 := unsafe.Pointer(a1p)
	p2 := unsafe.Pointer(a2p)
	v13 := ldPtr(p1, 748)
	v2 := C.int(0)
	v5 := int(ldU8(ldPtr(v13, 276), 2064))
	v4 := C.int(ldU8(p2, 16))
	if ldU8(p2, 16)&0x20 == 0 && ldU32(p2, 8)&0x40000000 == 0 {
		v6 := uint32(1) << uint(v5)
		if p2 != p1 && v6&ldU32(p2, 140) != 0 {
			flag := C.int(0)
			if v6&ldU32(p2, 144) != 0 {
				flag = 1
			}
			C.nox_xxx_netFriendAddRemove_4D97A0(C.int(v5), (*C.uint32_t)(p2), flag)
			v4 = C.int(^byte(v6))
			stU32(p2, 140, ldU32(p2, 140)&^v6)
		}
		if v6&ldU32(p2, 152) != 0 || ldU8(p2, 8)&1 != 0 {
			ok := ldU32(p2, 16)&0x800 == 0 || C.nox_xxx_unitHasThatParent_4EC4F0(a2p, a1p) != 0
			if !ok {
				if C.nox_common_gameFlags_check_40A5C0(512) {
					v4 = 1
					ok = true
				} else {
					v4 = 0
				}
			}
			if ok {
				v8 := ldPtr(v13, 276)
				var v14 C.float4
				v14.field_0 = C.float(ldF32(v8, 3632))
				v14.field_4 = C.float(ldF32(v8, 3636))
				v14.field_8 = C.float(ldF32(p2, 56))
				v14.field_C = C.float(ldF32(p2, 60))
				v4 = C.int(ldU32(p2, 8))
				visible := ldU32(p2, 8)&0x20400000 != 0
				if !visible {
					v4 = C.nox_xxx_playerMapTracksObj_4173D0(C.int(v5), a2p)
					visible = v4 != 0
				}
				if !visible {
					v4 = C.nox_xxx_mapTraceRay_535250(&v14, nil, nil, 69)
					visible = v4 != 0
				}
				if visible {
					if v6&ldU32(p2, 148) != 0 {
						if ldU8(p2, 20)&0x20 != 0 {
							return C.char(v4)
						}
					} else if ldU32(p2, 4*v5+560)&0xFFF != 0 {
						cur := ldU32(p2, 4*v5+560)
						stU32(p2, 4*v5+560, cur|((cur&0xFFF)<<16))
					}
					v11 := ldU32(p2, 8)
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
						stU32(p2, 152, 0)
					}
					v4 = C.int(byte(C.nox_xxx_netUpdateObjectSpecial_527E50(a1p, a2p)))
					if v2 != 0 {
						nv := v6 | ldU32(p2, 148)
						stU32(p2, 152, ldU32(p2, 152)&^v6)
						stU32(p2, 148, nv)
						v4 = C.int(nv)
					}
				} else if v6&ldU32(p2, 148) != 0 {
					if ldU8(p2, 8)&6 != 0 {
						C.nox_xxx_netObjectOutOfSight_528A60(C.int(v5), (*C.uint32_t)(p2))
					} else {
						C.nox_xxx_netObjectInShadows_528A90(C.int(v5), (*C.uint32_t)(p2))
					}
					nv := ^v6 & ldU32(p2, 148)
					stU32(p2, 152, ldU32(p2, 152)|v6)
					stU32(p2, 148, nv)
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
		v2 := ldPtr(v1, 187*4)
		var v4 int32
		v3 := ldPtr(v2, 121*4)
		if v3 != nil {
			v4 = ldI32(v3, 72)
		} else {
			v4 = int32(ldU16(nox_xxx_objectTypeByIndHealthData(int(ldU16(v1, 4))), 4))
		}
		if v16 < 1.0 {
			v16 = 1.0
		}
		v5 := float64(v4) * float64(v16)
		v17 := C.float(v5)
		C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(v1), C.uint16_t(int64(v5)))
		hpData := ldPtr(v1, 139*4)
		stU16(hpData, 4, uint16(C.nox_float2int(v17)))
		if ldU16(hpData, 0) == 0 {
			C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(v1), 1)
		}
		if ldU16(hpData, 4) == 0 {
			stU16(hpData, 4, 1)
		}
		stU32(v2, 411*4, 0x10000000)
		stU32(v2, 423*4, 0x10000000)
		stU32(v2, 340*4, 4)
		stU32(v2, 326*4, 1062501089)
		stU32(v2, 510*4, 3)
		stU32(v2, 410*4, 0x8000000)
		stU32(v2, 444*4, 0x20000000)
		stU32(v2, 388*4, 0x40000000)
		stU32(v2, 415*4, 0x40000000)
		csS := C.CString("HecubahQuestSkill")
		C.nox_xxx_gamedataGetFloat_419D40(csS)
		C.free(unsafe.Pointer(csS))
		stU32(v2, 330*4, 1062836634)
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v1), nil, C.float(ldF32(p1, 0)), C.float(ldF32(p1, 4)))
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
		v2 := ldPtr(v1, 187*4)
		var v4 int32
		v3 := ldPtr(v2, 121*4)
		if v3 != nil {
			v4 = ldI32(v3, 72)
		} else {
			v4 = int32(ldU16(nox_xxx_objectTypeByIndHealthData(int(ldU16(v1, 4))), 4))
		}
		if v10 < 1.0 {
			v10 = 1.0
		}
		v5 := float64(v4) * float64(v10)
		v11 := C.float(v5)
		C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(v1), C.uint16_t(int64(v5)))
		hpData := ldPtr(v1, 139*4)
		stU16(hpData, 4, uint16(C.nox_float2int(v11)))
		if ldU16(hpData, 0) == 0 {
			C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(v1), 1)
		}
		if ldU16(hpData, 4) == 0 {
			stU16(hpData, 4, 1)
		}
		stU32(v2, 340*4, 4)
		stU32(v2, 411*4, 0x10000000)
		stU32(v2, 423*4, 0x10000000)
		stU32(v2, 326*4, 1062501089)
		stU32(v2, 510*4, 1)
		stU32(v2, 410*4, 0x8000000)
		stU32(v2, 444*4, 0x20000000)
		stU32(v2, 415*4, 0x40000000)
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v1), nil, C.float(ldF32(p1, 0)), C.float(ldF32(p1, 4)))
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
	v2 := ldU32(p1, 16)
	v3 := float64(ldF32(p1, 104))
	if v2&0x40000 != 0 {
		v10 := C.float(v3 + float64(ldF32(p1, 108)))
		C.nox_xxx_unitRaise_4E46F0(a1p, v10)
		v4 := float64(ldF32(p1, 108)) - 1.0
		stU32(p1, 88, 0)
		stU32(p1, 92, 0)
		stU32(p1, 80, 0)
		stU32(p1, 84, 0)
		stF32(p1, 108, float32(v4))
		v5 := float64(ldF32(p1, 56)) - float64(ldF32(p1, 156))
		v6 := float64(ldF32(p1, 60)) - float64(ldF32(p1, 160))
		v13 := float32(v6)
		v7 := math.Sqrt(v6*float64(v13) + v5*v5)
		v14 := float32(v7)
		if v7 > 0.0 {
			stF32(p1, 88, float32(v5*-3.0/float64(v14)))
			stF32(p1, 92, float32(float64(v13)*-3.0/float64(v14)))
		}
		if ldF32(p1, 104) < -50.0 {
			C.nox_xxx_unitRaise_4E46F0(a1p, 90.0)
			stU32(p1, 16, ldU32(p1, 16)&0xFFFBFFFF)
			C.nox_xxx_unitMove_4E7010(a1p, (*C.float2)(unsafe.Add(p1, 164)))
		}
	} else if v3 != 0.0 || ldF32(p1, 108) != 0.0 {
		if v2&0x800000 != 0 {
			v11 := C.float(ldF32(p1, 104) + ldF32(p1, 108))
			C.nox_xxx_unitRaise_4E46F0(a1p, v11)
			if ldF32(p1, 104) >= 0.0 {
				stF32(p1, 108, float32(float64(ldF32(p1, 108))-0.5))
			} else {
				C.nox_xxx_unitRaise_4E46F0(a1p, 0.0)
				v8 := -float64(ldF32(p1, 108)) * float64(ldF32(p1, 116)) * 0.1
				stF32(p1, 108, float32(v8))
				if v8 < 2.0 {
					C.nox_xxx_unitRaise_4E46F0(a1p, 0.0)
					stU32(p1, 108, 0)
				}
			}
		} else if v2&0x100000 == 0 {
			if ldF32(p1, 104) > 0.0 {
				if ldF32(p1, 108) <= 0.0 {
					stU32(p1, 16, v2|0x20000)
				}
				v12 := C.float(ldF32(p1, 104) + ldF32(p1, 108))
				C.nox_xxx_unitRaise_4E46F0(a1p, v12)
				stF32(p1, 108, float32(float64(ldF32(p1, 108))-1.0))
			}
			if ldF32(p1, 104) <= 0.0 {
				v9 := float64(ldF32(p1, 108))
				stU32(p1, 16, ldU32(p1, 16)&0xFFFDFFFF)
				if v9 < 0.0 && ldU8(p1, 8)&1 == 0 {
					C.nox_xxx_unitHasCollideOrUpdateFn_537610(a1p)
					if ldF32(p1, 108) < -10.0 && ldU8(p1, 8)&4 != 0 {
						C.nox_xxx_aud_501960(280, a1p, 0, 0)
					}
				}
				C.nox_xxx_unitRaise_4E46F0(a1p, 0.0)
				stU32(p1, 108, 0)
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
		res = C.sub_527380(&v2.field_0)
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
	v8, free8 := alloc.Make([]uint32{}, 8)
	defer free8()
	v8[0] = memmap.Uint32(0x973F18, 35912)
	v8[1] = uint32(C.dword_5d4594_3835348)
	v8[2] = 0
	v8[3] = 0xFFFFFFFF
	v8[4] = 0xFFFFFFFF
	v8[5] = 0
	v8[6] = 255
	v8[7] = 0
	return C.sub_51D9C0(v3, v4, v5, v6, C.int(uintptr(unsafe.Pointer(&v8[0]))))
}
