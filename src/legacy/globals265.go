package legacy

/*
#include "GAME4_2.h"
#include "GAME4_3.h"
*/
import "C"

import (
	"github.com/opennox/libs/types"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export nox_script_GetQuestFloat_514C60
func nox_script_GetQuestFloat_514C60() C.int {
	v0 := nox_script_pop()
	v2 := float32(sub_500770(nox_script_getString_512E40(v0)))
	nox_script_push(int(int32(math.Float32bits(v2))))
	return 0
}

//export nox_xxx_mapGenSetRoomPos_521880
func nox_xxx_mapGenSetRoomPos_521880(a1 *C.nox_mapgen_room_t, a2 *C.float2) C.int {
	a1.pos = *a2
	nox_xxx_mapGenRoundFloatToPtr_520DF0(a2, (*C.uint32_t)(unsafe.Pointer(&a1.grid_pos)))
	return nox_xxx_mapGenUpdateRoomRect_521850(a1)
}

//export sub_521B00
func sub_521B00(a1, a2 *C.nox_mapgen_room_t) C.double {
	return C.double(float64(nox_xxx_mapGenRandFunc_526AC0(0, a1.width-a2.width))*32.526913 + float64(a1.pos.field_0))
}

//export sub_521B30
func sub_521B30(a1, a2 *C.nox_mapgen_room_t) C.double {
	return C.double(float64(nox_xxx_mapGenRandFunc_526AC0(0, a1.height-a2.height))*32.526913 + float64(a1.pos.field_4))
}

//export sub_521B60
func sub_521B60(a1, a2 *C.nox_mapgen_room_t) C.double {
	return C.double(float64(a2.pos.field_0) - float64(nox_xxx_mapGenRandFunc_526AC0(0, a1.width-a2.width))*32.526913)
}

//export sub_521B90
func sub_521B90(a1, a2 *C.nox_mapgen_room_t) C.double {
	return C.double(float64(a2.pos.field_4) - float64(nox_xxx_mapGenRandFunc_526AC0(0, a1.height-a2.height))*32.526913)
}

//export nox_xxx_netClientPredictLinear_523530
func nox_xxx_netClientPredictLinear_523530(a1 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	obj1 := AsObjectP(p1)
	var v14 [14]byte
	v14[0] = 0xB5
	*(*uint16)(unsafe.Pointer(&v14[1])) = uint16(nox_xxx_netGetUnitCodeServ_578AC0((*nox_object_t)(p1)))
	*(*uint16)(unsafe.Pointer(&v14[3])) = obj1.TypeInd
	*(*uint16)(unsafe.Pointer(&v14[5])) = uint16(int64(float64(obj1.PosVec.X)))
	*(*uint16)(unsafe.Pointer(&v14[7])) = uint16(int64(float64(obj1.PosVec.Y)))
	*(*uint16)(unsafe.Pointer(&v14[9])) = uint16(obj1.Direction1)
	v14[11] = byte(int64(float64(obj1.Float28) * 16.0))
	v14[12] = byte(int64(float64(obj1.VelVec.X) * 16.0))
	v14[13] = byte(int64(float64(obj1.VelVec.Y) * 16.0))
	for it := nox_xxx_getFirstPlayerUnit_4DA7C0(); it != nil; it = nox_xxx_getNextPlayerUnit_4DA7F0(it) {
		pit := unsafe.Pointer(it)
		ind := int((*server.PlayerUpdateData)(AsObjectP(pit).UpdateData).Player.PlayerInd)
		nox_netlist_addToMsgListCli_40EBC0(ind, 1, (*C.uchar)(unsafe.Pointer(&v14[0])), 14)
	}
	return 0
}

//export nox_xxx_sendSummonStartFX_5236F0
func nox_xxx_sendSummonStartFX_5236F0(a1 C.short, a2 *C.float, a3 C.char, a4, a5 C.short) C.int {
	p2 := unsafe.Pointer(a2)
	var v9 [12]byte
	v9[0] = 126
	*(*uint16)(unsafe.Pointer(&v9[1])) = uint16(int64(float64((*types.Pointf)(p2).X)))
	*(*uint16)(unsafe.Pointer(&v9[3])) = uint16(int64(float64((*types.Pointf)(p2).Y)))
	*(*uint16)(unsafe.Pointer(&v9[5])) = uint16(a1)
	*(*uint16)(unsafe.Pointer(&v9[7])) = uint16(a4)
	v9[9] = byte(a3)
	*(*uint16)(unsafe.Pointer(&v9[10])) = uint16(a5)
	return nox_xxx_netSendPacket0_4E5420(255, unsafe.Pointer(&v9[0]), 12, 0, 1)
}

//export sub_523C30
func sub_523C30(a1 *C.nox_mapgen_room_t, a2 C.int) C.int {
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	result := C.int(uintptr(unsafe.Pointer(a1)))
	switch a1.kind {
	case 2:
		(*types.Pointf)(p2).X = float32((float64(a1.rect.field_8) + float64(a1.rect.field_0)) * 0.5)
		v := math.Float32bits(float32(a1.rect.field_4))
		(*types.Pointf)(p2).Y = math.Float32frombits(v)
		result = C.int(int32(v))
	case 3:
		(*types.Pointf)(p2).X = float32((float64(a1.rect.field_8) + float64(a1.rect.field_0)) * 0.5)
		(*types.Pointf)(p2).Y = float32(a1.rect.field_C)
	case 4:
		(*types.Pointf)(p2).X = float32(a1.rect.field_8)
		(*types.Pointf)(p2).Y = float32((float64(a1.rect.field_C) + float64(a1.rect.field_4)) * 0.5)
	case 5:
		(*types.Pointf)(p2).X = float32(a1.rect.field_0)
		(*types.Pointf)(p2).Y = float32((float64(a1.rect.field_C) + float64(a1.rect.field_4)) * 0.5)
	}
	return result
}

//export sub_523CB0
func sub_523CB0(a1 *C.nox_mapgen_room_t, a2 C.int) C.int {
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	result := C.int(uintptr(unsafe.Pointer(a1)))
	switch a1.kind {
	case 2:
		(*types.Pointf)(p2).X = float32((float64(a1.rect.field_8) + float64(a1.rect.field_0)) * 0.5)
		v := math.Float32bits(float32(a1.rect.field_C))
		(*types.Pointf)(p2).Y = math.Float32frombits(v)
		result = C.int(int32(v))
	case 3:
		(*types.Pointf)(p2).X = float32((float64(a1.rect.field_8) + float64(a1.rect.field_0)) * 0.5)
		(*types.Pointf)(p2).Y = float32(a1.rect.field_4)
	case 4:
		(*types.Pointf)(p2).X = float32(a1.rect.field_0)
		(*types.Pointf)(p2).Y = float32((float64(a1.rect.field_C) + float64(a1.rect.field_4)) * 0.5)
	case 5:
		(*types.Pointf)(p2).X = float32(a1.rect.field_8)
		(*types.Pointf)(p2).Y = float32((float64(a1.rect.field_C) + float64(a1.rect.field_4)) * 0.5)
	}
	return result
}

//export sub_524070
func sub_524070(a1 C.int, a2 *C.nox_mapgen_room_t) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	result := sub_524090(a2, &(*mapDecorTable)(p1).Decor[0])
	a2.decor = result
	return C.int(uintptr(unsafe.Pointer(result)))
}

//export sub_526260
func sub_526260(a1 *C.nox_mapgen_room_t, a2 *C.float) C.longlong {
	p2 := unsafe.Pointer(a2)
	v2 := int(*memmap.PtrUint32(0x5D4594, 2487588+4*uintptr(*memmap.PtrUint32(0x5D4594, 2487608))))
	(*types.Pointf)(p2).X = *memmap.PtrFloat32(0x5D4594, uintptr(2487612+8*v2))
	(*types.Pointf)(p2).Y = *memmap.PtrFloat32(0x5D4594, uintptr(2487616+8*v2))
	*memmap.PtrUint32(0x5D4594, 2487608)++
	(*types.Pointf)(p2).X = float32(float64((*types.Pointf)(p2).X) - float64(a1.size.field_0)*0.5)
	(*types.Pointf)(p2).Y = float32(float64((*types.Pointf)(p2).Y) - float64(a1.size.field_4)*0.5)
	(*types.Pointf)(p2).X = float32(float64(int32(int64(float64((*types.Pointf)(p2).X)*0.030743772))) * 32.526913)
	result := int64(float64((*types.Pointf)(p2).Y) * 0.030743772)
	(*types.Pointf)(p2).Y = float32(float64(int32(result)) * 32.526913)
	return C.longlong(result)
}

//export sub_526BC0
func sub_526BC0(a1, a2 C.float) C.double {
	return C.double(float64(uint32(nox_platform_rand()))*float64(float32(a2)-float32(a1))*0.000030518509 + float64(a1))
}

//export sub_52BEB0
func sub_52BEB0(a1, a2, a3, a4 C.int) C.int {
	p4 := unsafe.Pointer(uintptr(uint32(a4)))
	v6 := float32(GetServer().S().Balance.Float("InversionRange"))
	nox_xxx_getMissilesInCircle_518170((*C.float2)(unsafe.Pointer(&AsObjectP(p4).PosVec)), v6, unsafe.Pointer(C.nox_xxx_changeOwner_52BE40), (*nox_object_t)(unsafe.Pointer(uintptr(uint32(a3)))))
	v4 := nox_xxx_spellGetAud44_424800(int(a1), 0)
	nox_xxx_aud_501960(int32(v4), (*nox_object_t)(p4), 0, 0)
	return 1
}

//export sub_52D060
func sub_52D060(a1, a2 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	v2 := AsObjectP(p1).UpdateData
	var v5 C.float4
	v5.field_0 = C.float(float64(int32(23*(*[6]uint32)(v2)[4])) - 34.0)
	v5.field_4 = C.float(float64(int32(23*(*[6]uint32)(v2)[5])) - 34.0)
	v5.field_8 = C.float(float64(int32(23*(*[6]uint32)(v2)[4])) + 34.0)
	v3 := int32((*[6]uint32)(v2)[5])
	*memmap.PtrUint32(0x5D4594, 2487716) = uint32(a2)
	v5.field_C = C.float(float64(23*v3) + 34.0)
	nox_xxx_getUnitsInRect_517C10(&v5, unsafe.Pointer(C.sub_52CE60), nil)
	*memmap.PtrUint32(0x5D4594, 2487716) = 0
}

//export sub_52E610
func sub_52E610(a1 *C.int, a2 C.int) C.int {
	p1 := unsafe.Pointer(a1)
	*memmap.PtrUint32(0x5D4594, 2487828) = 0
	*memmap.PtrUint32(0x5D4594, 2487876) = 1287568416
	*memmap.PtrUint32(0x5D4594, 2487836) = *(*uint32)(p1)
	*memmap.PtrUint32(0x5D4594, 2487840) = (*[2]uint32)(p1)[1]
	v3 := C.float(GetServer().S().Balance.Float("ManaDrainRange"))
	nox_xxx_unitsGetInCircle_517F90((*C.float2)(p1), v3, unsafe.Pointer(C.sub_52E660), unsafe.Pointer(uintptr(uint32(a2))))
	return C.int(int32(*memmap.PtrUint32(0x5D4594, 2487828)))
}

//export nox_xxx_projAddVelocitySmth_533080
func nox_xxx_projAddVelocitySmth_533080(a1, a2 C.int, a3 C.float, a4 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	obj1 := AsObjectP(p1)
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	obj2 := AsObjectP(p2)
	p4 := unsafe.Pointer(uintptr(uint32(a4)))
	v5 := float64(obj2.PosVec.X) - float64(obj1.PosVec.X)
	v6 := float64(obj2.PosVec.Y) - float64(obj1.PosVec.Y)
	v7 := math.Sqrt(v6*v6+v5*v5) / float64(a3)
	(*types.Pointf)(p4).X = float32(v7*float64(obj2.VelVec.X) + float64(obj2.PosVec.X))
	(*types.Pointf)(p4).Y = float32(v7*float64(obj2.VelVec.Y) + float64(obj2.PosVec.Y))
	return a2
}

//export sub_534120
func sub_534120(a1 C.int, a2 *C.float2) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	dir := int(int16((*[63]uint16)(p1)[62]))
	val := float64(*memmap.PtrFloat32(0x587000, uintptr(194140+8*dir)))*float64(a2.field_4) +
		float64(*memmap.PtrFloat32(0x587000, uintptr(194136+8*dir)))*float64(a2.field_0)
	return C.int(bool2int(val > 0.89999998))
}

//export nox_xxx_monsterIsMoveing_534320
func nox_xxx_monsterIsMoveing_534320(a1 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	return C.int(bool2int(float64(AsObjectP(p1).SpeedBase) >= 0.0099999998))
}

//export nox_xxx_monsterCanAttackAtWill_534390
func nox_xxx_monsterCanAttackAtWill_534390(a1 *nox_object_t) C.int {
	p1 := unsafe.Pointer(a1)
	return C.int(bool2int(float64((*server.MonsterUpdateData)(AsObjectP(p1).UpdateData).Aggression) > 0.66000003))
}

//export sub_5343C0
func sub_5343C0(a1 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	v1 := AsObjectP(p1).UpdateData
	val := float64((*server.MonsterUpdateData)(v1).Aggression)
	return C.int(bool2int(val < 0.66000003 && val > 0.33000001))
}

//export sub_534400
func sub_534400(a1 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	v1 := AsObjectP(p1).UpdateData
	val := float64((*server.MonsterUpdateData)(v1).Aggression)
	return C.int(bool2int(val < 0.33000001 && val > 0.079999998))
}

//export nox_xxx_mobCastRandomRecoil_541490
func nox_xxx_mobCastRandomRecoil_541490(a1 C.int, a2 *C.float, a3 *C.float2) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(a2)
	obj2 := AsObjectP(p2)
	v5 := float32(1.0 - float64((*server.MonsterUpdateData)(AsObjectP(p1).UpdateData).Field330))
	*a3 = *(*C.float2)(unsafe.Pointer(&obj2.PosVec))
	v4 := float32(float64(v5) + 1.0)
	v3 := float64(nox_common_randomFloat_416030(C.float(v5), C.float(v4)))
	a3.field_0 = C.float(float64(a3.field_0) - v3*float64(obj2.VelVec.X)*6.0)
	a3.field_4 = C.float(float64(a3.field_4) - v3*float64(obj2.VelVec.Y)*6.0)
	v6 := float32(float64(v5)*0.80000001 + 0.2)
	a3.field_0 = C.float(float64(nox_common_randomFloat_416030(-60.0, 60.0))*float64(v6) + float64(a3.field_0))
	a3.field_4 = C.float(float64(nox_common_randomFloat_416030(-60.0, 60.0))*float64(v6) + float64(a3.field_4))
}

//export sub_544AE0
func sub_544AE0(a1 C.int, a2 C.float) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	*memmap.PtrUint32(0x5D4594, 2489440) = 0
	*memmap.PtrUint32(0x5D4594, 2489448) = 1259902592
	nox_xxx_unitsGetInCircle_517F90((*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)), a2, unsafe.Pointer(C.sub_544B20), p1)
	return C.int(int32(*memmap.PtrUint32(0x5D4594, 2489440)))
}

//export sub_544B20
func sub_544B20(a1, a2 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	obj1 := AsObjectP(p1)
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	obj2 := AsObjectP(p2)
	if uint32(obj1.ObjClass)&0x1000000 != 0 && nox_xxx_playerClassCanUseItem_57B3D0((*nox_object_t)(p1), 0) != 0 &&
		nox_xxx_unitCanInteractWith_5370E0((*nox_object_t)(p2), (*nox_object_t)(p1), 0) != 0 {
		v2 := float64(obj1.PosVec.X) - float64(obj2.PosVec.X)
		v3 := float64(obj1.PosVec.Y) - float64(obj2.PosVec.Y)
		v4 := v3*v3 + v2*v2
		if v4 < float64(*memmap.PtrFloat32(0x5D4594, 2489448)) {
			*memmap.PtrFloat32(0x5D4594, 2489448) = float32(v4)
			*memmap.PtrUint32(0x5D4594, 2489440) = uint32(a1)
		}
	}
}

type mapDecorTable struct {
	_     [184]byte
	Decor [8]C.int
}
