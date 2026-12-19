package legacy

/*
#include "GAME1.h"
#include "GAME4_2.h"
#include "GAME5.h"
#include "GAME5_2.h"
int nox_xxx_inventoryNameSignInit_4671E0();

extern uint32_t dword_5d4594_2491592;
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func bool2Cint(v bool) C.int {
	if v {
		return 1
	}
	return 0
}

//export sub_534440
func sub_534440(a1 C.int) C.int {
	p1 := intPtr(a1)
	v1 := AsObjectP(p1).UpdateData
	return bool2Cint(asMonsterUpdate(v1).Aggression < float32(0.079999998))
}

//export sub_534470
func sub_534470(a1 C.int) C.double {
	p1 := intPtr(a1)
	v1 := AsObjectP(p1).UpdateData
	def := unsafe.Pointer(asMonsterUpdate(v1).MonsterDef)
	return C.double(asMonsterDef(def).MeleeAttackRange112)
}

//export nox_xxx_mobActionRandomWalk_545020
func nox_xxx_mobActionRandomWalk_545020(a1 C.int) C.char {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	v2 := int16(sub_545090(a1))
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

//export sub_545090
func sub_545090(a1 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := int32(obj1.Direction1) + int32(nox_common_randomInt_415FA0(-20, 20))
	if v1 < 0 {
		v1 += int32((uint32(255-v1) >> 8) << 8)
	}
	if v1 >= 256 {
		v1 += -256 * int32(uint32(v1)>>8)
	}
	v2 := uint32(obj1.ObjSubClass)
	if v2&0x400 == 0 {
		var v4 C.float2
		off := uintptr(int(v1) * 8)
		v4.field_0 = C.float(float32(float64(*memmap.PtrFloat32(0x587000, 194136+off))*30.0 + float64(obj1.PosVec.X)))
		v4.field_4 = C.float(float32(float64(*memmap.PtrFloat32(0x587000, 194140+off))*30.0 + float64(obj1.PosVec.Y)))
		if nox_xxx_tileNFromPoint_411160(&v4) == 6 {
			v1 += 64
		}
		if v1 >= 256 {
			v1 += -256 * int32(uint32(v1)>>8)
		}
	}
	return C.int(v1)
}

//export nox_xxx_monsterCanResumeAttack_545520
func nox_xxx_monsterCanResumeAttack_545520(a1 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := unsafe.Pointer(obj1.HealthData)
	var v2 float64
	if maxHP := (*[3]uint16)(v1)[2]; maxHP != 0 {
		v2 = float64(*(*uint16)(v1)) / float64(maxHP)
	} else {
		v2 = 1.0
	}
	ud := obj1.UpdateData
	return bool2Cint(v2 >= float64(asMonsterUpdate(ud).ResumeLevel))
}

//export nox_xxx_strikeOgre_549220
func nox_xxx_strikeOgre_549220(a1 C.float) C.int {
	v4 := math.Float32bits(float32(a1))
	p1 := unsafe.Pointer(uintptr(v4))
	obj1 := AsObjectP(p1)
	v1 := (*C.float2)(unsafe.Pointer(&obj1.PosVec))
	ud := obj1.UpdateData
	def := unsafe.Pointer(asMonsterUpdate(ud).MonsterDef)
	v2 := float64(asMonsterDef(def).MeleeAttackRange112) + float64(obj1.Shape.Circle.R)
	*memmap.PtrUint32(0x5D4594, 2491556) = 0
	v5 := float32(v2 + float64(*memmap.PtrFloat32(0x587000, 287328)))
	nox_xxx_unitsGetInCircle_517F90(v1, C.float(v5), unsafe.Pointer(C.sub_549270), p1)
	return C.int(int32(*memmap.PtrUint32(0x5D4594, 2491556)))
}

//export nox_xxx_monsterPickMeleeTarget_549440
func nox_xxx_monsterPickMeleeTarget_549440(a3, a2 C.int) C.int {
	p3 := intPtr(a3)
	v2 := AsObjectP(p3).UpdateData
	def := unsafe.Pointer(asMonsterUpdate(v2).MonsterDef)
	v3 := float64(asMonsterDef(def).MeleeAttackRange112) + float64(AsObjectP(p3).Shape.Circle.R) + float64(*memmap.PtrFloat32(0x587000, 287328))
	var a1 C.float4
	a1.field_0 = C.float(float32(float64(AsObjectP(p3).PosVec.X) - v3))
	a1.field_4 = C.float(float32(float64(AsObjectP(p3).PosVec.Y) - v3))
	a1.field_8 = C.float(float32(v3 + float64(AsObjectP(p3).PosVec.X)))
	v4 := v3 + float64(AsObjectP(p3).PosVec.Y)
	*memmap.PtrUint32(0x5D4594, 2491568) = uint32(a2)
	a1.field_C = C.float(float32(v4))
	v5 := math.Float32bits(asMonsterDef(def).MeleeAttackRange112)
	*memmap.PtrUint32(0x5D4594, 2491564) = 0
	*memmap.PtrUint32(0x5D4594, 2491572) = v5
	nox_xxx_getUnitsInRect_517C10(&a1, unsafe.Pointer(C.sub_5494C0), p3)
	return C.int(int32(*memmap.PtrUint32(0x5D4594, 2491564)))
}

//export nox_xxx_strikeStoneGolem_5497E0
func nox_xxx_strikeStoneGolem_5497E0(a1 C.float) C.int {
	*memmap.PtrUint32(0x5D4594, 2491560) = 0
	return nox_xxx_sendEquakeAfterGolem_549800(a1)
}

//export nox_xxx_sendEquakeAfterGolem_549800
func nox_xxx_sendEquakeAfterGolem_549800(a1 C.float) C.int {
	v4 := math.Float32bits(float32(a1))
	p1 := unsafe.Pointer(uintptr(v4))
	obj1 := AsObjectP(p1)
	v1 := (*C.float2)(unsafe.Pointer(&obj1.PosVec))
	ud := obj1.UpdateData
	def := unsafe.Pointer(asMonsterUpdate(ud).MonsterDef)
	v2 := float64(asMonsterDef(def).MeleeAttackRange112) + float64(obj1.Shape.Circle.R)
	*memmap.PtrUint32(0x5D4594, 2491576) = 0
	v5 := float32(v2 + float64(*memmap.PtrFloat32(0x587000, 287328)))
	nox_xxx_unitsGetInCircle_517F90(v1, C.float(v5), unsafe.Pointer(C.nox_xxx_monsterAttackAreaDamage_549860), p1)
	nox_xxx_earthquakeSend_4D9110(&v1.field_0, 30)
	return C.int(int32(*memmap.PtrUint32(0x5D4594, 2491576)))
}

//export nox_xxx_strikeMechGolem_549960
func nox_xxx_strikeMechGolem_549960(a1 C.float) C.int {
	*memmap.PtrUint32(0x5D4594, 2491560) = 1
	return nox_xxx_sendEquakeAfterGolem_549800(a1)
}

//export sub_549E00
func sub_549E00(a1 C.int) C.int {
	p1 := intPtr(a1)
	pos := unsafe.Pointer(&AsObjectP(p1).PosVec)
	C.nox_xxx_mapPushUnitsAround_52E040(pos, 150.0, 10.0, 150.0, (*C.nox_object_t)(p1), 0, 0)
	nox_xxx_mapDamageUnitsAround_4E25B0((*C.float)(pos), 150.0, 10.0, 148, 7, (*nox_object_t)(p1), nil)
	C.nox_xxx_netSparkExplosionFx_5231B0((*C.float)(pos), C.char(255-256))
	nox_xxx_aud_501960(42, (*nox_object_t)(p1), 0, 0)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	return 1
}

//export sub_549E70
func sub_549E70(a1 C.int) C.int {
	p1 := intPtr(a1)
	C.nox_xxx_netSendPointFx_522FF0(C.char(129-256), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
	return 1
}

//export sub_54A250
func sub_54A250(a1 C.int) C.int {
	p1 := intPtr(a1)
	C.nox_xxx_netSendPointFx_522FF0(C.char(129-256), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
	return 1
}

//export nox_xxx_findObjectAtCursor_54AF40
func nox_xxx_findObjectAtCursor_54AF40(a1p *nox_object_t) *nox_object_t {
	p1 := unsafe.Pointer(a1p)
	ud := AsObjectP(p1).UpdateData
	v1 := unsafe.Pointer(asPlayerUpdate(ud).Player)
	var a1a C.float2
	a1a.field_0 = C.float(float32(float64(int32(uint32(AsPlayerP(v1).CursorVec.X)))))
	v2 := float64(int32(uint32(AsPlayerP(v1).CursorVec.Y)))
	C.dword_5d4594_2491592 = C.uint32_t(uintptr(p1))
	a1a.field_4 = C.float(float32(v2))
	*memmap.PtrUint32(0x5D4594, 2491596) = 0
	*memmap.PtrUint32(0x5D4594, 2491600) = 0
	nox_xxx_unitsGetInCircle_517F90(&a1a, 100.0, unsafe.Pointer(C.nox_xxx_playerCursorScanFn_54AFB0), unsafe.Pointer(&a1a))
	return (*nox_object_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 2491596))))
}

//export nox_xxx_dieGameBall_54E620
func nox_xxx_dieGameBall_54E620(a1 C.int) C.int {
	return C.sub_417F50(a1)
}

//export sub_54E810
func sub_54E810(a1 C.int, a2 *C.float2, a3 C.int) C.int {
	var a3a [4]C.int
	a3a[0] = a1
	a3a[1] = 0
	a3a[2] = a3
	a3a[3] = C.int(uintptr(unsafe.Pointer(a2)))
	sub_517B70(a2, unsafe.Pointer(C.sub_54E850), unsafe.Pointer(&a3a[0]))
	return a3a[1]
}

//export sub_54EF00
func sub_54EF00(a3 *C.float) C.int {
	p3 := unsafe.Pointer(a3)
	x := *(*float32)(p3)
	y := (*[2]float32)(p3)[1]
	*memmap.PtrUint32(0x5D4594, 2491708) = 0
	var a1 C.float4
	a1.field_0 = C.float(float32(float64(x) - 15.0))
	a1.field_4 = C.float(float32(float64(y) - 15.0))
	a1.field_8 = C.float(float32(float64(x) + 15.0))
	a1.field_C = C.float(float32(float64(y) + 15.0))
	nox_xxx_getUnitsInRect_517C10(&a1, unsafe.Pointer(C.sub_54EF60), p3)
	return C.int(int32(*memmap.PtrUint32(0x5D4594, 2491708)))
}

//export sub_54FBF0
func sub_54FBF0(a3 C.int) C.int {
	p3 := intPtr(a3)
	x := AsObjectP(p3).PosVec.X
	y := AsObjectP(p3).PosVec.Y
	var a1 C.float4
	a1.field_0 = C.float(float32(float64(x) - 350.0))
	a1.field_4 = C.float(float32(float64(y) - 350.0))
	a1.field_8 = C.float(float32(float64(x) + 350.0))
	v1 := float64(y) + 350.0
	*memmap.PtrUint32(0x5D4594, 2491764) = 0
	a1.field_C = C.float(float32(v1))
	nox_xxx_getUnitsInRect_517C10(&a1, unsafe.Pointer(C.nox_xxx_unitIsAttackReachable_54FC50), p3)
	return C.int(int32(*memmap.PtrUint32(0x5D4594, 2491764)))
}

//export sub_550280
func sub_550280(a1 C.int, a2, a3 C.float, a4, a5, a6, a7 C.int) C.int {
	p1 := intPtr(a1)
	p6 := intPtr(a6)
	p7 := intPtr(a7)
	v7 := (float64(*(*float32)(p6)) - float64(*(*float32)(p1)) + float64((*[2]float32)(p6)[1]) - float64((*[2]float32)(p1)[1])) * 0.70709997 * 0.70709997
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
	p7f := (*C.float2)(p7)
	p7f.field_0 = C.float(float32(v7 + float64(*(*float32)(p1))))
	p7f.field_4 = C.float(float32(v7 + float64((*[2]float32)(p1)[1])))
	return 1
}

//export sub_5502F0
func sub_5502F0(a1 *C.float2, a2, a3 C.float, a4, a5 C.int, a6, a7 *C.float2) C.int {
	v7 := 23.0 - ((float64(a6.field_4)-float64(a1.field_4))*0.70709997-(float64(a6.field_0)-(float64(a1.field_0)+23.0))*0.70709997)*0.70709997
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
	a7.field_0 = C.float(float32(v7 + float64(a1.field_0)))
	a7.field_4 = C.float(float32(23.0 - v7 + float64(a1.field_4)))
	return 1
}

//export sub_551780
func sub_551780(a1 *C.float4, a2, a3, a4 C.float, a5 *C.float2, a6 C.int) C.int {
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
	a5.field_0 = C.float(float32((1.0-float64(v11))*float64(a3) + float64(v11)*float64(a2)))
	return 1
}

//export sub_551870
func sub_551870(a1 *C.float4, a2, a3, a4 C.float, a5 *C.float2, a6 C.int) C.int {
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
	a5.field_4 = C.float(float32((1.0-float64(v11))*float64(a4) + float64(v11)*float64(a3)))
	return 1
}

//export sub_551A90
func sub_551A90(a1 *C.float2, a2 *C.float4) C.int {
	return bool2Cint(float64(a1.field_0) >= float64(a2.field_0) &&
		float64(a1.field_0) <= float64(a2.field_8) &&
		float64(a1.field_4) >= float64(a2.field_4) &&
		float64(a1.field_4) <= float64(a2.field_C))
}

//export nox_xxx_protect_56F240
func nox_xxx_protect_56F240() C.int {
	return C.sub_56FF80(1, -1)
}

//export nox_xxx_j_inventoryNameSignInit_467460
func nox_xxx_j_inventoryNameSignInit_467460() C.int {
	return C.nox_xxx_inventoryNameSignInit_4671E0()
}
