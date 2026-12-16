package legacy

/*
#include "GAME3_3.h"

extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
extern nox_tileDef_t nox_tile_defs_arr[176];
extern uint32_t dword_5d4594_1565628;
extern uint32_t dword_5d4594_1565632;
extern uint32_t dword_5d4594_1567928;
extern uint64_t qword_581450_10176;
extern uint32_t dword_5d4594_2516380;
extern uint32_t dword_5d4594_2516372;

static inline float callModDefend262(void* fn, int a1, int a2, uint32_t a3, int a4, uint32_t a5, float a6) {
	((void (*)(int, int, uint32_t, int, uint32_t, float*))fn)(a1, a2, a3, a4, a5, &a6);
	return a6;
}

static inline void callObjDamage262(void* fn, int a1, int a2, int a3, int a4, int a5) {
	((void (*)(int, int, int, int, int))fn)(a1, a2, a3, a4, a5);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
)

// Functions of sudden death initialization, tile lookups and teleport checks, sine and cosine
// tables, cloth defense modifiers, item durability and shield damage, direction octant tests,
// unit teleports, door auto-close, fist collisions, homing targets, generator initialization, and
// protection PRNG state, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_40A970
func sub_40A970() {
	*memmap.PtrUint32(0x5D4594, 3520) = gameFrame()
	*memmap.PtrUint32(0x5D4594, 3536) = 0
	v3 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("SuddenDeathPlayerThreshold")))
	*memmap.PtrUint32(0x5D4594, 3476) = uint32(nox_float2int(C.float(v3)))
	v4 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("SuddenDeathLifeTime")))
	*memmap.PtrUint32(0x5D4594, 1392) = uint32(nox_float2int(C.float(v4)))
	for i := nox_common_playerInfoGetFirst_416EA0(); i != nil; i = nox_common_playerInfoGetNext_416EE0(i) {
		if ldU32(unsafe.Pointer(i), 3680)&0x100 != 0 {
			nox_xxx_playerUnsetStatus_417530(i, 256)
		}
	}
	nox_common_gameFlags_unset_40A540(0x4000000)
}

//export nox_xxx_tileNFromPoint_411160
func nox_xxx_tileNFromPoint_411160(a1 *C.float2) C.int {
	p1 := unsafe.Pointer(a1)
	x := *(*float32)(p1)
	y := *(*float32)(unsafe.Add(p1, 4))
	v12 := float32((float64(x) + 11.5) * 0.021739131)
	v13 := float32((float64(y) + 11.5) * 0.021739131)
	i := int(nox_float2int(C.float(v12)))
	j := int(nox_float2int(C.float(v13)))
	v14 := float32(float64(x) + 11.5)
	v15 := float32(float64(y) + 11.5)
	v4 := int32(nox_float2int(C.float(v14))) % 46
	v5 := int32(nox_float2int(C.float(v15))) % 46
	if i-1 <= 0 || i >= 127 || j-1 <= 0 || j >= 127 {
		return -1
	}
	rows := unsafe.Pointer(C.ptr_5D4594_2650668)
	var result C.int
	var v16 [2]C.int
	if v4 <= v5 {
		if 46-v4 <= v5 {
			cell := unsafe.Add(ldPtr(rows, 4*i), 44*j)
			result = C.int(int32(ldU32(cell, 24)))
			if f10 := (*C.int)(ldPtr(cell, 40)); f10 != nil {
				v16[0] = C.int(v4)
				v16[1] = C.int(v5 - 23)
				result = sub_411350(f10, &v16[0], result)
			}
		} else {
			cell := unsafe.Add(ldPtr(rows, 4*(i-1)), 44*j)
			result = C.int(int32(ldU32(cell, 4)))
			if f5 := (*C.int)(ldPtr(cell, 20)); f5 != nil {
				v16[1] = C.int(v5)
				v16[0] = C.int(v4 + 23)
				result = sub_411350(f5, &v16[0], result)
			}
		}
	} else if 46-v4 <= v5 {
		cell := unsafe.Add(ldPtr(rows, 4*i), 44*j)
		result = C.int(int32(ldU32(cell, 4)))
		if f5 := (*C.int)(ldPtr(cell, 20)); f5 != nil {
			v16[1] = C.int(v5)
			v16[0] = C.int(v4 - 23)
			result = sub_411350(f5, &v16[0], result)
		}
	} else {
		cell := unsafe.Add(ldPtr(rows, 4*i), 44*(j-1))
		result = C.int(int32(ldU32(cell, 24)))
		if f10 := (*C.int)(ldPtr(cell, 40)); f10 != nil {
			v16[0] = C.int(v4)
			v16[1] = C.int(v5 + 23)
			result = sub_411350(f10, &v16[0], result)
		}
	}
	return result
}

//export nox_xxx_mapTileAllowTeleport_411A90
func nox_xxx_mapTileAllowTeleport_411A90(a1 *C.float2) C.int {
	if memmap.Int32(0x587000, 26520) == -1 {
		for i := uint32(0); i < 176; i++ {
			name := GoString((*C.char)(unsafe.Pointer(&C.nox_tile_defs_arr[i].name[0])))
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
	return C.int(bool2int(
		v3 == memmap.Uint32(0x587000, 26516) ||
			v3 == memmap.Uint32(0x587000, 26520) ||
			v3 == memmap.Uint32(0x587000, 26524) ||
			v3 == memmap.Uint32(0x587000, 26528) ||
			v3 == memmap.Uint32(0x587000, 26532),
	))
}

//export nox_xxx_initSinCosTables_414C90
func nox_xxx_initSinCosTables_414C90() C.char {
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
	return C.char(v0)
}

//export sub_415BD0
func sub_415BD0(a1 C.int) C.double {
	p := intPtr(a1)
	if ldU32(p, 8)&0x2000000 != 0 {
		if v1 := unsafe.Pointer(nox_xxx_equipClothFindDefByTT_413270(int32(ldU16(p, 4)))); v1 != nil {
			return C.double(*(*float32)(unsafe.Add(v1, 64)))
		}
	}
	return 0.0
}

//export nox_xxx_itemApplyDefendEffect_415C00
func nox_xxx_itemApplyDefendEffect_415C00(a1 C.int) C.double {
	p := intPtr(a1)
	if ldU32(p, 8)&0x2000000 == 0 {
		return 0.0
	}
	v1 := ldPtr(p, 692)
	v2 := unsafe.Pointer(nox_xxx_equipClothFindDefByTT_413270(int32(ldU16(p, 4))))
	if v2 == nil {
		return 0.0
	}
	v6 := C.float(*(*float32)(unsafe.Add(v2, 64)))
	if v4 := ldPtr(v1, 0); v4 != nil {
		if v5 := ldPtr(v4, 76); v5 != nil {
			v6 = C.callModDefend262(v5, C.int(uintptr(v4)), a1, 0, a1, 0, v6)
		}
	}
	return C.double(v6)
}

//export nox_xxx_playerDamageItems_4E2180
func nox_xxx_playerDamageItems_4E2180(a1, a2, a3, a4 C.int, a5 C.float) {
	p1 := intPtr(a1)
	v6 := ldU32(p1, 8)
	var v10 float32
	if v6&4 != 0 {
		v10 = *(*float32)(unsafe.Add(ldPtr(p1, 748), 228))
	} else {
		if v6&2 == 0 || ldU8(p1, 12)&0x10 == 0 {
			return
		}
		v10 = *(*float32)(unsafe.Add(ldPtr(p1, 748), 2072))
	}
	v8 := C.int(int32(math.Float32bits(float32(a5))))
	for v7 := ldPtr(p1, 504); v7 != nil; v7 = ldPtr(v7, 496) {
		if ldU32(v7, 8)&0x2000000 != 0 && ldU32(v7, 16)&0x100 != 0 {
			it := C.int(uintptr(v7))
			v11 := float32(float64(nox_xxx_itemApplyDefendEffect_415C00(it)) / float64(v10) * float64(a4))
			nox_xxx_equipDamage_4E16D0(it, a1, a2, a3, C.float(v11), v8)
		}
	}
}

//export sub_4E2220
func sub_4E2220(a1 C.int) C.double {
	v5 := float32(1.0)
	for v1 := ldPtr(intPtr(a1), 504); v1 != nil; v1 = ldPtr(v1, 496) {
		if ldU32(v1, 8)&0x2000000 != 0 && ldU8(v1, 24)&0x10 != 0 && ldU32(v1, 16)&0x100 != 0 {
			if sub_4133D0((*nox_object_t)(v1)) == 0 {
				var v3 float64
				if ldU32(v1, 12)&0x2000000 != 0 {
					v3 = float64(memmap.Float32(0x587000, 201108))
				} else {
					v3 = float64(sub_415BD0(C.int(uintptr(v1))))
				}
				v5 = float32(v3 + float64(v5))
			}
		}
	}
	return C.double(v5)
}

//export sub_4E2330
func sub_4E2330(a1, a2, a3, a4 C.int, a5 C.float, a6 C.int) C.int {
	p1 := intPtr(a1)
	var item unsafe.Pointer
	for i := ldPtr(p1, 504); i != nil; i = ldPtr(i, 496) {
		if ldU32(i, 16)&0x100 != 0 && uint32(a4)&ldU32(i, 12) != 0 {
			item = i
			break
		}
	}
	v7 := a3
	if a3 == 0 {
		v7 = a2
	}
	nox_xxx_equipDamage_4E16D0(C.int(uintptr(item)), a1, a2, v7, a5, a6)
	if item == nil {
		return 0
	}
	if ldU32(item, 16)&0x20 == 0 {
		return 0
	}
	if ldU8(p1, 8)&4 != 0 {
		nox_xxx_playerSetState_4FA020((*nox_object_t)(p1), 13)
	} else {
		nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))
	}
	return 1
}

//export sub_4E6CE0
func sub_4E6CE0(a1, a2 *C.float2) C.int {
	p1 := unsafe.Pointer(a1)
	p2 := unsafe.Pointer(a2)
	dx := *(*float32)(p2) - *(*float32)(p1)
	dy := *(*float32)(unsafe.Add(p2, 4)) - *(*float32)(unsafe.Add(p1, 4))
	C.dword_5d4594_1565628 = C.uint32_t(math.Float32bits(dx))
	C.dword_5d4594_1565632 = C.uint32_t(math.Float32bits(dy))
	f652 := float32(float64(dx)*0.41304299 - float64(dy))
	*memmap.PtrFloat32(0x5D4594, 1565652) = f652
	v2 := float64(dx)*2.4210529 - float64(dy)
	*memmap.PtrFloat32(0x5D4594, 1565656) = float32(v2)
	f636 := float32(float64(dx)*-2.4210529 - float64(dy))
	*memmap.PtrFloat32(0x5D4594, 1565636) = f636
	f708 := float32(float64(dx)*-0.41304299 - float64(dy))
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

//export nox_server_testTwoPointsAndDirection_4E6E50
func nox_server_testTwoPointsAndDirection_4E6E50(a1 *C.float2, a2 C.int, a3 *C.float2) C.int {
	var v5 [2]C.int
	nox_xxx_xferIndexedDirection_509E20(a2, (*C.int2)(unsafe.Pointer(&v5[0])))
	v3 := int(v5[1] + v5[0] + 2*v5[1] + 4)
	oct := int(sub_4E6CE0(a1, a3))
	return C.int(memmap.Uint32(0x587000, uintptr(202504+4*(oct+16*v3))))
}

//export nox_xxx_teleportToMB_4E7190
func nox_xxx_teleportToMB_4E7190(a1 *C.uint8_t, a2 *C.float) {
	p1 := unsafe.Pointer(a1)
	if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p1), 14) == 0 && ldU8(p1, 16)&2 == 0 &&
		(!nox_common_gameFlags_check_40A5C0(4096) || ldU8(p1, 8)&2 == 0 || ldU8(p1, 12)&8 == 0) &&
		(nox_common_gameFlags_check_40A5C0(2048) || ldU8(p1, 8)&6 != 0) {
		nox_xxx_unitMove_4E7010((*nox_object_t)(p1), (*C.float2)(unsafe.Pointer(a2)))
	}
}

//export nox_xxx_fnFindCloseDoors_4E8340
func nox_xxx_fnFindCloseDoors_4E8340(a1 *C.float, a2 C.int) {
	p1 := unsafe.Pointer(a1)
	if ldU8(p1, 8)&0x80 != 0 {
		v2 := ldPtr(p1, 748)
		pt := (*ntype.Point32)(intPtr(a2))
		if ldU32(v2, 16) == uint32(pt.X) && ldU32(v2, 20) == uint32(pt.Y) {
			stU8(v2, 1, 0)
			if nox_common_gameFlags_check_40A5C0(4096) {
				sub_4E8390(C.int(uintptr(p1)))
			}
		}
	}
}

//export sub_4E86E0
func sub_4E86E0(a1 C.int, a2 *C.float) {
	if a1 == 0 || a2 == nil {
		return
	}
	p1 := intPtr(a1)
	p2 := unsafe.Pointer(a2)
	v12 := *(*float32)(unsafe.Add(p1, 120))
	v10 := *(*float32)(unsafe.Add(p2, 120))
	v8 := v10 + v12
	if v8 == 0 && v10 == 0 && v12 == 0 {
		qnan := math.Float32frombits(0xFFC00000)
		*(*float32)(unsafe.Add(p1, 80)) = qnan
		*(*float32)(unsafe.Add(p1, 84)) = qnan
		*(*float32)(unsafe.Add(p2, 84)) = qnan
		*(*float32)(unsafe.Add(p2, 80)) = qnan
		return
	}
	v4 := float64(v12-v10) / float64(v8)
	v9 := (v10 + v10) / v8
	x1 := *(*float32)(unsafe.Add(p1, 80))
	y1 := *(*float32)(unsafe.Add(p1, 84))
	x2 := *(*float32)(unsafe.Add(p2, 80))
	y2 := *(*float32)(unsafe.Add(p2, 84))
	v5 := float64(y1)*v4 + float64(v9)*float64(y2)
	v6 := float64(v10-v12) / float64(v8)
	v7 := float64(v12+v12) / float64(v8)
	v11 := float32(v6*float64(x2) + v7*float64(x1))
	v13 := float32(v6*float64(y2) + v7*float64(y1))
	*(*float32)(unsafe.Add(p1, 80)) = float32(float64(x1)*v4 + float64(v9)*float64(x2))
	*(*float32)(unsafe.Add(p1, 84)) = float32(v5)
	*(*float32)(unsafe.Add(p2, 84)) = v13
	*(*float32)(unsafe.Add(p2, 80)) = v11
}

//export nox_xxx_collideFist_4EADF0
func nox_xxx_collideFist_4EADF0(a1, a2 C.int) {
	p1 := intPtr(a1)
	if *(*float32)(unsafe.Add(p1, 104)) <= 0.0 && a2 != 0 {
		p2 := intPtr(a2)
		v3 := C.int(int32(ldU32(ldPtr(p1, 748), 0)))
		v2 := C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))))
		C.callObjDamage262(ldPtr(p2, 716), a2, v2, a1, v3, 2)
	}
}

//export sub_4EB250
func sub_4EB250(a1 C.int) C.int {
	p1 := intPtr(a1)
	v2 := ldPtr(p1, 748)
	C.dword_5d4594_1567928 = 0
	*memmap.PtrUint32(0x5D4594, 1567932) = ldU32(v2, 12)
	*memmap.PtrUint32(0x5D4594, 1567840) = ldU32(p1, 508)
	*memmap.PtrUint32(0x5D4594, 1567924) = uint32(a1)
	*memmap.PtrUint32(0x5D4594, 1567836) = 1259902592
	x := *(*float32)(unsafe.Add(p1, 56))
	y := *(*float32)(unsafe.Add(p1, 60))
	var a1a C.float4
	a1a.field_0 = C.float(x - 400.0)
	a1a.field_4 = C.float(y - 400.0)
	a1a.field_8 = C.float(x + 400.0)
	a1a.field_C = C.float(y + 400.0)
	nox_xxx_getUnitsInRect_517C10(&a1a, C.sub_4EB340, unsafe.Add(p1, 56))
	result := C.int(C.dword_5d4594_1567928)
	if result != 0 {
		stU8(v2, 24, 2)
		pt := intPtr(result)
		v4 := float64(*(*float32)(unsafe.Add(pt, 56)) - x)
		v5 := float64(*(*float32)(unsafe.Add(pt, 60)) - y)
		v8 := float32(v5)
		q := math.Float64frombits(uint64(C.qword_581450_10176))
		v6 := float32(math.Sqrt(v5*float64(v8)+v4*v4) + q)
		spd := float64(*(*float32)(unsafe.Add(p1, 544)))
		*(*float32)(unsafe.Add(p1, 80)) = float32(v4 * spd / float64(v6))
		*(*float32)(unsafe.Add(p1, 84)) = float32(float64(v8) * spd / float64(v6))
	}
	return result
}

//export sub_4EB340
func sub_4EB340(a1 *C.float, a2 C.int) {
	p1 := unsafe.Pointer(a1)
	if uint32(*(*float32)(unsafe.Add(p1, 8)))&0x20006 != 0 {
		if uint32(*(*float32)(unsafe.Add(p1, 16)))&0x8020 == 0 &&
			nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p1), 0) == 0 &&
			uint32(uintptr(p1)) != memmap.Uint32(0x5D4594, 1567840) &&
			uint32(uintptr(p1)) != memmap.Uint32(0x5D4594, 1567932) {
			if nox_xxx_mapCheck_537110((*nox_object_t)(p1), (*nox_object_t)(intPtr(C.int(memmap.Int32(0x5D4594, 1567924))))) != 0 {
				p2 := intPtr(a2)
				v2 := float64(*(*float32)(p2) - *(*float32)(unsafe.Add(p1, 56)))
				v3 := float64(*(*float32)(unsafe.Add(p2, 4)) - *(*float32)(unsafe.Add(p1, 60)))
				v4 := v3*v3 + v2*v2
				if v4 <= 160000.0 && v4 < float64(memmap.Float32(0x5D4594, 1567836)) {
					*memmap.PtrFloat32(0x5D4594, 1567836) = float32(v4)
					C.dword_5d4594_1567928 = C.uint32_t(uintptr(p1))
				}
			}
		}
	}
}

//export nox_xxx_unitInitGenerator_4F0590
func nox_xxx_unitInitGenerator_4F0590(a1 C.int) C.int {
	p1 := intPtr(a1)
	v1 := ldPtr(p1, 748)
	switch ldU8(v1, int(nox_xxx_getQuestStage_51A930())+83) {
	case 0:
		stU8(v1, 87, uint8(int64(nox_xxx_gamedataGetFloat_419D40(internCStr("GeneratorMaxActiveCreaturesHigh")))))
	case 1:
		stU8(v1, 87, uint8(int64(nox_xxx_gamedataGetFloat_419D40(internCStr("GeneratorMaxActiveCreaturesNormal")))))
	case 2:
		stU8(v1, 87, uint8(int64(nox_xxx_gamedataGetFloat_419D40(internCStr("GeneratorMaxActiveCreaturesLow")))))
	case 3:
		stU8(v1, 87, uint8(int64(nox_xxx_gamedataGetFloat_419D40(internCStr("GeneratorMaxActiveCreaturesSingular")))))
	}
	result := C.int(int32(ldU32(p1, 12)))
	switch {
	case result&1 != 0:
		result = nox_xxx_mathDirection4ToAngle_509E90(0)
		stU16(p1, 124, uint16(result))
	case result&2 != 0:
		result = nox_xxx_mathDirection4ToAngle_509E90(2)
		stU16(p1, 124, uint16(result))
	case result&4 != 0:
		result = nox_xxx_mathDirection4ToAngle_509E90(8)
		stU16(p1, 124, uint16(result))
	case result&8 != 0:
		result = nox_xxx_mathDirection4ToAngle_509E90(6)
		stU16(p1, 124, uint16(result))
	}
	stU16(p1, 126, ldU16(p1, 124))
	return result
}

//export nox_xxx_unkDoubleSmth_56FE30
func nox_xxx_unkDoubleSmth_56FE30() C.double {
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
	return C.double(*memmap.PtrFloat64(0x5D4594, 2516388))
}

//export sub_56FF00
func sub_56FF00(a1 C.int) {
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
	C.dword_5d4594_2516380 = 0
	*memmap.PtrUint32(0x5D4594, 2516376) = 99
	C.dword_5d4594_2516372 = 100
}
