package legacy

/*
#include <stdlib.h>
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
#include "server__script__script.h"

extern uint32_t dword_5d4594_2490504;
extern uint32_t dword_5d4594_2491580;
extern uint32_t dword_5d4594_2491588;
extern uint32_t dword_5d4594_2491592;
extern uint32_t dword_5d4594_2491704;
extern uint32_t dword_587000_292492;
extern unsigned int dword_5d4594_2650652;
extern unsigned int nox_player_netCode_85319C;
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

type mobGenUpdate291 struct {
	_       [64]byte
	Event64 uint32
}

type arrowCollideData291 struct {
	Dmg1 uint32
	Dmg2 uint32
}

//export sub_545240
func sub_545240(a1 C.int, a2 *C.float) C.char {
	p1 := intPtr(a1)
	pt := (*C.float2)(unsafe.Pointer(a2))
	v3 := float64(pt.field_0) - float64(AsObjectP(p1).PosVec.X)
	v4 := float64(pt.field_4) - float64(AsObjectP(p1).PosVec.Y)
	v5 := int(int16(AsObjectP(p1).Direction1))
	var v9 C.float2
	v9.field_4 = C.float(v4)
	v11 := float32(math.Sqrt(v4*float64(v9.field_4)+v3*v3) + 0.001)
	v9.field_0 = C.float(v3 / float64(v11))
	v6 := float64(v9.field_4) / float64(v11)
	v9.field_4 = C.float(v6)
	if v6*float64(memmap.Float32(0x587000, uintptr(194136+8*v5)))-float64(v9.field_0)*float64(memmap.Float32(0x587000, uintptr(194140+8*v5))) >= 0.0 {
		AsObjectP(p1).Direction2 = server.Dir16(uint16(AsObjectP(p1).Direction2) + 8)
	} else {
		AsObjectP(p1).Direction2 = server.Dir16(uint16(AsObjectP(p1).Direction2) - 8)
	}
	for uint16(AsObjectP(p1).Direction2) >= 256 {
		AsObjectP(p1).Direction2 = server.Dir16(uint16(AsObjectP(p1).Direction2) - 256)
	}
	v7 := C.sub_534120(a1, &v9)
	if v7 != 0 {
		v7 = C.int(byte(C.nox_xxx_monsterPopAction_50A160((*C.nox_object_t)(p1))))
	}
	return C.char(v7)
}

//export sub_545340
func sub_545340(a1 C.int) C.char {
	p1 := intPtr(a1)
	off1 := uintptr(194136 + 8*int(int16(AsObjectP(p1).Direction1)))
	v1x := memmap.Float32(0x587000, off1)
	v1y := memmap.Float32(0x587000, off1+4)
	ud := AsObjectP(p1).UpdateData
	v2 := int(currentMonsterAction(ud).ArgU32(0))
	off2 := uintptr(194136 + 8*v2)
	v3 := (*C.float2)(memmap.PtrOff(0x587000, off2))
	if float64(memmap.Float32(0x587000, off2+4))*float64(v1x)-float64(v1y)*float64(v3.field_0) >= 0.0 {
		AsObjectP(p1).Direction2 = server.Dir16(uint16(AsObjectP(p1).Direction2) + 8)
	} else {
		AsObjectP(p1).Direction2 = server.Dir16(uint16(AsObjectP(p1).Direction2) - 8)
	}
	for uint16(AsObjectP(p1).Direction2) >= 256 {
		AsObjectP(p1).Direction2 = server.Dir16(uint16(AsObjectP(p1).Direction2) - 256)
	}
	v4 := C.sub_534120(a1, v3)
	if v4 != 0 {
		v4 = C.int(byte(C.nox_xxx_monsterPopAction_50A160((*C.nox_object_t)(p1))))
	}
	return C.char(v4)
}

//export nox_xxx_mobActionGuard_546010
func nox_xxx_mobActionGuard_546010(a1 C.int) *C.int {
	p1 := intPtr(a1)
	pushAct := func(act int) *C.int {
		return (*C.int)(nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), act, internCStr("GAME5.c"), 0))
	}
	ud := (*server.MonsterUpdateData)(AsObjectP(p1).UpdateData)
	v1 := unsafe.Pointer(ud)
	v2 := unsafe.Pointer(&ud.AIStack[ud.AIStackInd])
	var result *C.int
	if C.sub_534440(a1) == 0 {
		result = (*C.int)(intPtr(C.sub_545E60((*C.nox_object_t)(p1))))
		if result != nil {
			return result
		}
	}
	if asMonsterUpdate(v1).CurrentEnemy != nil {
		if C.nox_xxx_monsterCanAttackAtWill_534390((*C.nox_object_t)(p1)) != 0 {
			result = pushAct(15)
			if result != nil {
				v4 := unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy)
				pr := unsafe.Pointer(result)
				(*server.AIStackItem)(pr).Args[0] = uintptr(math.Float32bits(AsObjectP(v4).PosVec.X))
				(*server.AIStackItem)(pr).Args[1] = uintptr(math.Float32bits(AsObjectP(v4).PosVec.Y))
				(*server.AIStackItem)(pr).Args[2] = uintptr(uint32(C.gameFrame()))
			}
			return result
		}
		if C.sub_5343C0(a1) != 0 {
			v5 := unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy)
			v6 := float64((*server.AIStackItem)(v2).ArgF32(0)) - float64(AsObjectP(v5).PosVec.X)
			v7 := float64((*server.AIStackItem)(v2).ArgF32(1)) - float64(AsObjectP(v5).PosVec.Y)
			r := float64(asMonsterUpdate(v1).SightRange)
			if r*r > v7*v7+v6*v6 {
				if C.nox_xxx_unitIsPlant_534A10(a1) != 0 {
					v8 := pushAct(63)
					if v8 != nil {
						(*server.AIStackItem)(unsafe.Pointer(v8)).Args[0] = uintptr(math.Float32bits(float32(float64(asMonsterUpdate(v1).SightRange) * 1.05)))
					}
				} else {
					v9 := pushAct(43)
					if v9 != nil {
						(*server.AIStackItem)(unsafe.Pointer(v9)).Args[0] = uintptr(0)
					}
					v10 := pushAct(52)
					if v10 != nil {
						p10 := unsafe.Pointer(v10)
						(*server.AIStackItem)(p10).Args[0] = uintptr(math.Float32bits(float32(float64(asMonsterUpdate(v1).SightRange) * 1.5)))
						(*server.AIStackItem)(p10).Args[2] = uintptr((*server.AIStackItem)(v2).ArgU32(0))
						(*server.AIStackItem)(p10).Args[3] = uintptr((*server.AIStackItem)(v2).ArgU32(1))
					}
					pushAct(40)
				}
				v11 := pushAct(15)
				if v11 != nil {
					v12 := unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy)
					p11 := unsafe.Pointer(v11)
					(*server.AIStackItem)(p11).Args[0] = uintptr(math.Float32bits(AsObjectP(v12).PosVec.X))
					(*server.AIStackItem)(p11).Args[1] = uintptr(math.Float32bits(AsObjectP(v12).PosVec.Y))
					(*server.AIStackItem)(p11).Args[2] = uintptr(uint32(C.gameFrame()))
				}
			}
		}
	}
	if C.nox_xxx_unitIsMimic_534840(a1) == 0 {
		result = (*C.int)(intPtr(C.nox_xxx_monsterLookAtDamager_5466B0(a1)))
		if result != nil {
			return result
		}
	}
	if C.nox_xxx_monsterCanAttackAtWill_534390((*C.nox_object_t)(p1)) != 0 {
		result = (*C.int)(intPtr(C.sub_5466F0((*C.nox_object_t)(p1))))
		if result != nil {
			return result
		}
	} else if C.nox_xxx_unitIsMimic_534840(a1) == 0 {
		result = (*C.int)(intPtr(C.sub_545DA0(a1)))
		if result != nil {
			return result
		}
	}
	if ((byte(C.gameFrame()) + uint8(AsObjectP(p1).NetCode)) & 0xF) == 0 {
		v13 := float64((*server.AIStackItem)(v2).ArgF32(0)) - float64(AsObjectP(p1).PosVec.X)
		v14 := float64((*server.AIStackItem)(v2).ArgF32(1)) - float64(AsObjectP(p1).PosVec.Y)
		if v14*v14+v13*v13 > 64.0 {
			if C.nox_xxx_monsterCanAttackAtWill_534390((*C.nox_object_t)(p1)) != 0 {
				pushAct(56)
				pushAct(59)
			}
			pushAct(44)
			result = pushAct(7)
			if result != nil {
				pr := unsafe.Pointer(result)
				(*server.AIStackItem)(pr).Args[0] = uintptr((*server.AIStackItem)(v2).ArgU32(0))
				(*server.AIStackItem)(pr).Args[1] = uintptr((*server.AIStackItem)(v2).ArgU32(1))
				(*server.AIStackItem)(pr).Args[2] = uintptr(0)
			}
			return result
		}
		if C.nox_xxx_unitIsMimic_534840(a1) != 0 {
			v16 := int((*server.AIStackItem)(v2).ArgU32(2))
			if C.sub_534120(a1, (*C.float2)(memmap.PtrOff(0x587000, uintptr(194136+8*v16)))) == 0 {
				v17 := pushAct(27)
				if v17 != nil {
					(*server.AIStackItem)(unsafe.Pointer(v17)).Args[0] = uintptr(uint32(v16))
				}
			}
		} else {
			if asMonsterUpdate(v1).Field282_1 > 0 {
				v16 := uint32(uintptr(unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy)))
				if v16 == 0 {
					v16 = asMonsterUpdate(v1).ObjectRefs[0]
					v20 := int(asMonsterUpdate(v1).Field282_1)
					for v19 := 0; v19 < v20; v19++ {
						cand := unsafe.Pointer(uintptr(asMonsterUpdate(v1).ObjectRefs[v19]))
						if uint8(AsObjectP(cand).ObjClass)&4 != 0 {
							v16 = uint32(uintptr(cand))
							break
						}
					}
				}
				p16 := u32Ptr(v16)
				var a2 C.float2
				a2.field_0 = C.float(AsObjectP(p16).PosVec.X - AsObjectP(p1).PosVec.X)
				v21 := float64(AsObjectP(p16).PosVec.Y) - float64(AsObjectP(p1).PosVec.Y)
				v22 := math.Sqrt(v21*v21+float64(a2.field_0)*float64(a2.field_0)) + 0.001
				a2.field_0 = C.float(float64(a2.field_0) / v22)
				a2.field_4 = C.float(v21 / v22)
				if C.sub_534120(a1, &a2) == 0 {
					v17 := pushAct(26)
					if v17 != nil {
						(*server.AIStackItem)(unsafe.Pointer(v17)).Args[0] = uintptr(v16)
					}
				}
			} else {
				v16 := int((*server.AIStackItem)(v2).ArgU32(2))
				if C.sub_534120(a1, (*C.float2)(memmap.PtrOff(0x587000, uintptr(194136+8*v16)))) == 0 {
					pushAct(56)
					v17 := pushAct(27)
					if v17 != nil {
						(*server.AIStackItem)(unsafe.Pointer(v17)).Args[0] = uintptr(uint32(v16))
					}
				}
			}
		}
	}
	if C.nox_xxx_unitIsMimic_534840(a1) != 0 ||
		uint32(C.gameFrame())-asMonsterUpdate(v1).Field137 <= uint32(C.gameFPS())>>1 ||
		(AsObjectP(p1).PosVec.X == AsObjectP(p1).PrevPos.X && AsObjectP(p1).PosVec.Y == AsObjectP(p1).PrevPos.Y) {
		result = (*C.int)(intPtr(C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(p1), 29)))
		if result == nil {
			result = (*C.int)(intPtr(C.nox_xxx_mobHealSomeone_5411A0((*C.nox_object_t)(p1))))
		}
	} else {
		result = pushAct(25)
		if result != nil {
			pr := unsafe.Pointer(result)
			(*server.AIStackItem)(pr).Args[0] = uintptr(math.Float32bits(AsObjectP(p1).PrevPos.X))
			(*server.AIStackItem)(pr).Args[1] = uintptr(math.Float32bits(AsObjectP(p1).PrevPos.Y))
		}
	}
	return result
}

//export nox_xxx_BuildWaypointPath_547F70
func nox_xxx_BuildWaypointPath_547F70(a1 *C.uint32_t, a2 C.int, a3 *C.uint32_t, a4 C.int) C.int {
	v4 := unsafe.Pointer(a1)
	if C.sub_547EE0(C.int(uintptr(v4)), 0x80) != 0 && C.sub_547EE0(a2, 0x80) != 0 {
		C.dword_5d4594_2490504++
		gen := uint32(C.dword_5d4594_2490504)
		asWaypoint(v4).Field15 = 0
		asWaypoint(v4).Field16 = 0
		asWaypoint(v4).Field14 = gen
		for v4 != nil {
			var v14 unsafe.Pointer
			for v4 != nil {
				if v4 == intPtr(a2) {
					v8 := 0
					*memmap.PtrUint32(0x5D4594, 2490500) = 0
					v9Off := uintptr(2489476)
					exceeded := false
					for {
						*memmap.PtrUint32(0x5D4594, v9Off) = uint32(uintptr(v4))
						v4 = unsafe.Pointer(uintptr(asWaypoint(v4).Field15))
						v9Off += 4
						v8++
						if v9Off == 2490500 {
							exceeded = true
							break
						}
						if v4 == nil {
							break
						}
					}
					if exceeded {
						cs := C.CString("BuildWaypointPath: Node list exceeded internal buffer.\n")
						c291_ai_debug_printf(cs)
						C.free(unsafe.Pointer(cs))
					}
					v10 := 0
					if v8 > 0 {
						out := unsafe.Slice((*uint32)(unsafe.Pointer(a3)), v8)
						v12Off := uintptr(2489472 + 4*v8)
						for {
							out[v10] = memmap.Uint32(0x5D4594, v12Off)
							if v10 == int(a4) {
								break
							}
							v10++
							v12Off -= 4
							if v10 >= v8 {
								break
							}
						}
					}
					if v10 != v8 {
						cs := C.CString("BuildWaypointPath: Node list too long.\n")
						c291_ai_debug_printf(cs)
						C.free(unsafe.Pointer(cs))
						*memmap.PtrUint32(0x5D4594, 2490500) = 1
					}
					return C.int(v10)
				}
				cnt := int(asWaypoint(v4).PointsCnt)
				if cnt != 0 {
					for v5 := 0; v5 < cnt; v5++ {
						v7 := unsafe.Pointer(asWaypoint(v4).Points[v5].Waypoint)
						if asWaypoint(v7).Field14 != uint32(C.dword_5d4594_2490504) {
							if C.sub_547EE0(C.int(uintptr(v7)), 0x80) != 0 {
								asWaypoint(v7).Field15 = uint32(uintptr(v4))
								asWaypoint(v7).Field16 = uint32(uintptr(v14))
								v14 = v7
								asWaypoint(v7).Field14 = uint32(C.dword_5d4594_2490504)
							}
						}
					}
				}
				v4 = unsafe.Pointer(uintptr(asWaypoint(v4).Field16))
			}
			v4 = v14
		}
	}
	*memmap.PtrUint32(0x5D4594, 2490500) = 2
	return 0
}

//export sub_549FA0
func sub_549FA0(a1 C.int) C.int {
	p1 := intPtr(a1)
	C.nox_xxx_aud_501960(487, (*C.nox_object_t)(p1), 0, 0)
	v1 := (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec))
	C.nox_xxx_netSendPointFx_522FF0(C.char(int8(-118)), v1)
	var v11 int
	if C.nox_common_gameFlags_check_40A5C0(2048) {
		v11 = int(nox_common_randomInt_415FA0(20, 30))
	} else {
		v11 = 6
	}
	if v11 > 0 {
		v3 := int(C.dword_5d4594_2491580)
		var a3 C.float2
		for v2 := 0; v2 < v11; v2++ {
			namePtr := (*C.char)(u32Ptr(memmap.Uint32(0x587000, uintptr(288240+4*v3))))
			v4 := unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(namePtr))
			if v4 == nil {
				break
			}
			sub_4ED970(30.0, v1, &a3)
			C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v4), nil, a3.field_0, a3.field_4)
			v8 := C.float(nox_common_randomFloat_416030(10.0, 70.0))
			C.nox_xxx_unitRaise_4E46F0((*C.nox_object_t)(v4), v8)
			AsObjectP(v4).Field27 = float32(nox_common_randomFloat_416030(-2.0, 0.0))
			v5 := float64(memmap.Uint8(0x587000, uintptr(287332+C.dword_5d4594_2491580)))
			AsObjectP(v4).ObjFlags = object.Flags(uint32(AsObjectP(v4).ObjFlags) | 0x800000)
			AsObjectP(v4).Field29 = math.Float32bits(float32(v5))
			v9 := C.float(nox_common_randomFloat_416030(5.0, 20.0))
			C.nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(v1)), (*C.nox_object_t)(v4), v9)
			var v6 int
			if C.nox_common_gameFlags_check_40A5C0(2048) {
				v6 = nox_common_randomInt_415FA0(10, 20)
			} else {
				v6 = nox_common_randomInt_415FA0(5, 10)
			}
			C.nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(v4), C.int(uint32(C.gameFPS())*uint32(v6)))
			mod := memmap.Uint32(0x587000, 287344)
			v3 = int((uint32(C.dword_5d4594_2491580) + 1) % mod)
			C.dword_5d4594_2491580 = C.uint32_t(v3)
		}
	}
	return 1
}

//export nox_xxx_monsterDeadTroll_54A270
func nox_xxx_monsterDeadTroll_54A270(a1 C.int) C.int {
	p1 := intPtr(a1)
	v1 := memmap.Uint32(0x5D4594, 2491584)
	if v1 == 0 {
		cs := C.CString("SmallToxicCloud")
		v1 = uint32(C.nox_xxx_getNameId_4E3AA0(cs))
		C.free(unsafe.Pointer(cs))
		*memmap.PtrUint32(0x5D4594, 2491584) = v1
	}
	v2 := unsafe.Pointer(C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(v1)))
	if v2 != nil {
		v3 := AsObjectP(v2).UpdateData
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v2), (*C.nox_object_t)(p1), C.float(AsObjectP(p1).PosVec.X), C.float(AsObjectP(p1).PosVec.Y))
		C.nox_xxx_aud_501960(644, (*C.nox_object_t)(p1), 0, 0)
		cs := C.CString("SmallToxicCloudLifetime")
		v5 := C.float(float64(C.nox_xxx_gamedataGetFloat_419D40(cs)) * float64(int32(C.gameFPS())))
		C.free(unsafe.Pointer(cs))
		*(*uint32)(v3) = uint32(C.nox_float2int(v5))
	}
	return 1
}

//export sub_54A4C0
func sub_54A4C0(a1 C.int) {
	p1 := intPtr(a1)
	C.nox_xxx_aud_501960(356, (*C.nox_object_t)(p1), 0, 0)
	v1 := (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec))
	C.nox_xxx_netSendPointFx_522FF0(C.char(int8(-118)), v1)
	cs := C.CString("Skull")
	v2 := unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(cs))
	C.free(unsafe.Pointer(cs))
	if v2 != nil {
		var a3 C.float2
		sub_4ED970(20.0, v1, &a3)
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v2), nil, a3.field_0, a3.field_4)
		C.nox_xxx_unitRaise_4E46F0((*C.nox_object_t)(v2), 40.0)
		v3 := nox_common_randomFloat_416030(-2.0, 0.0)
		AsObjectP(v2).Field27 = float32(v3)
		AsObjectP(v2).Field29 = math.Float32bits(4.0)
		AsObjectP(v2).ObjFlags = object.Flags(uint32(AsObjectP(v2).ObjFlags) | 0x800000)
		v15 := C.float(nox_common_randomFloat_416030(5.0, 25.0))
		C.nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(v1)), (*C.nox_object_t)(v2), v15)
		var v6 int
		if C.nox_common_gameFlags_check_40A5C0(2048) {
			v5 := nox_common_randomInt_415FA0(10, 20)
			C.nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(v2), C.int(uint32(C.gameFPS())*uint32(v5)))
			v6 = int(nox_common_randomInt_415FA0(10, 20))
		} else {
			v7 := nox_common_randomInt_415FA0(2, 5)
			C.nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(v2), C.int(uint32(C.gameFPS())*uint32(v7)))
			v6 = int(nox_common_randomInt_415FA0(5, 10))
		}
		if v6 > 0 {
			v8 := int(C.dword_5d4594_2491588)
			for v18 := 0; v18 < v6; v18++ {
				namePtr := (*C.char)(u32Ptr(memmap.Uint32(0x587000, uintptr(288868+4*v8))))
				v9 := unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(namePtr))
				if v9 == nil {
					break
				}
				sub_4ED970(20.0, v1, &a3)
				C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v9), nil, a3.field_0, a3.field_4)
				v16 := C.float(nox_common_randomFloat_416030(10.0, 35.0))
				C.nox_xxx_unitRaise_4E46F0((*C.nox_object_t)(v9), v16)
				v10 := nox_common_randomFloat_416030(-2.0, 0.0)
				AsObjectP(v9).Field27 = float32(v10)
				AsObjectP(v9).Field29 = math.Float32bits(4.0)
				AsObjectP(v9).ObjFlags = object.Flags(uint32(AsObjectP(v9).ObjFlags) | 0x800000)
				v17 := C.float(nox_common_randomFloat_416030(5.0, 25.0))
				C.nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(v1)), (*C.nox_object_t)(v9), v17)
				var v12 int
				if C.nox_common_gameFlags_check_40A5C0(2048) {
					v12 = nox_common_randomInt_415FA0(10, 20)
				} else {
					v12 = nox_common_randomInt_415FA0(2, 5)
				}
				C.nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(v9), C.int(uint32(C.gameFPS())*uint32(v12)))
				mod := memmap.Uint32(0x587000, 287348)
				v8 = int((uint32(C.dword_5d4594_2491588) + 1) % mod)
				C.dword_5d4594_2491588 = C.uint32_t(v8)
			}
		}
	}
}

//export sub_54A990
func sub_54A990(a1 *C.float2, a2 C.float, a3 C.int, a4 *C.float2) C.double {
	p3 := intPtr(a3)
	result := -1.0
	var v15 int8
	v21 := AsObjectP(p3).Shape.Box.LeftTop + AsObjectP(p3).NewPos.X
	v22 := AsObjectP(p3).Shape.Box.LeftBottom + AsObjectP(p3).NewPos.Y
	v25 := AsObjectP(p3).Shape.Box.LeftBottom2 + AsObjectP(p3).NewPos.X
	v26 := AsObjectP(p3).Shape.Box.LeftTop2 + AsObjectP(p3).NewPos.Y
	v23 := AsObjectP(p3).Shape.Box.RightTop + AsObjectP(p3).NewPos.X
	v24 := AsObjectP(p3).Shape.Box.RightBottom + AsObjectP(p3).NewPos.Y
	v27 := AsObjectP(p3).Shape.Box.RightBottom2 + AsObjectP(p3).NewPos.X
	v28 := AsObjectP(p3).Shape.Box.RightTop2 + AsObjectP(p3).NewPos.Y
	v31 := float32(float64(v22-v21+float32(a1.field_0)-float32(a1.field_4)) * 0.70709997)
	v29 := float32(float64(v26-v25+float32(a1.field_0)-float32(a1.field_4)) * 0.70709997)
	v17 := float32(float64(v24+v23-float32(a1.field_0)-float32(a1.field_4)) * 0.70709997)
	v18 := float32(float64(v22+v21-float32(a1.field_0)-float32(a1.field_4)) * 0.70709997)
	if v31 <= 0.0 {
		if v29 < 0.0 {
			v15 = 2
		}
	} else {
		v15 = 1
	}
	if v17 >= 0.0 {
		if v18 > 0.0 {
			v15 |= 4
		}
	} else {
		v15 |= 8
	}
	switch v15 {
	case 0:
		v19 := float32(a1.field_0) - AsObjectP(p3).NewPos.X
		v20 := float32(a1.field_4) - AsObjectP(p3).NewPos.Y
		if v19 == 0.0 && v20 == 0.0 {
			v8 := int(nox_common_randomInt_415FA0(0, 3))
			v19 = memmap.Float32(0x587000, uintptr(289928+8*v8))
			v20 = memmap.Float32(0x587000, uintptr(289932+8*v8))
		}
		result = math.Sqrt(float64(v20*v20 + v19*v19))
		if result == 0.0 {
			result = 0.1
		}
		a4.field_0 = C.float(float64(v19) / result)
		a4.field_4 = C.float(float64(v20) / result)
		return C.double(result)
	case 1:
		result = float64(float32(a2) - v31)
		a4.field_0 = C.float(0.70709997)
		a4.field_4 = C.float(-0.70709997)
		return C.double(result)
	case 2:
		result = float64(float32(a2) - -v29)
		a4.field_0 = C.float(-0.70709997)
		a4.field_4 = C.float(0.70709997)
		return C.double(result)
	case 4:
		result = float64(float32(a2) - v18)
		a4.field_0 = C.float(-0.70709997)
		a4.field_4 = C.float(-0.70709997)
		return C.double(result)
	case 5:
		v30 := float32(a1.field_0) - v21
		v9 := float64(float32(a1.field_4) - v22)
		v16 := float32(v9)
		v10 := math.Sqrt(v9*float64(v16) + float64(v30*v30))
		v32 := float32(v10)
		if v10 == 0.0 {
			v32 = 0.1
		}
		result = float64(float32(a2) - v32)
		if result >= 0.0 {
			a4.field_0 = C.float(v30 / v32)
			a4.field_4 = C.float(v16 / v32)
		}
		return C.double(result)
	case 6:
		v30 := float32(a1.field_0) - v25
		v13 := float64(float32(a1.field_4) - v26)
		v16 := float32(v13)
		v14 := math.Sqrt(v13*float64(v16) + float64(v30*v30))
		v32 := float32(v14)
		if v14 == 0.0 {
			v32 = 0.1
		}
		result = float64(float32(a2) - v32)
		if result >= 0.0 {
			a4.field_0 = C.float(v30 / v32)
			a4.field_4 = C.float(v16 / v32)
		}
		return C.double(result)
	case 8:
		result = float64(float32(a2) - -v17)
		a4.field_0 = C.float(0.70709997)
		a4.field_4 = C.float(0.70709997)
		return C.double(result)
	case 9:
		v30 := float32(a1.field_0) - v23
		v9 := float64(float32(a1.field_4) - v24)
		v16 := float32(v9)
		v10 := math.Sqrt(v9*float64(v16) + float64(v30*v30))
		v32 := float32(v10)
		if v10 == 0.0 {
			v32 = 0.1
		}
		result = float64(float32(a2) - v32)
		if result >= 0.0 {
			a4.field_0 = C.float(v30 / v32)
			a4.field_4 = C.float(v16 / v32)
		}
		return C.double(result)
	case 0xA:
		v30 := float32(a1.field_0) - v27
		v11 := float64(float32(a1.field_4) - v28)
		v16 := float32(v11)
		v12 := math.Sqrt(v11*float64(v16) + float64(v30*v30))
		v32 := float32(v12)
		if v12 == 0.0 {
			v32 = 0.1
		}
		result = float64(float32(a2) - v32)
		if result >= 0.0 {
			a4.field_0 = C.float(v30 / v32)
			a4.field_4 = C.float(v16 / v32)
		}
		return C.double(result)
	default:
		return C.double(result)
	}
}

//export nox_xxx_playerCursorScanFn_54AFB0
func nox_xxx_playerCursorScanFn_54AFB0(a1 C.int, a2 *C.float) {
	if memmap.Uint32(0x5D4594, 2491604) == 0 {
		cs := C.CString("Polyp")
		*memmap.PtrUint32(0x5D4594, 2491604) = uint32(C.nox_xxx_getNameId_4E3AA0(cs))
		C.free(unsafe.Pointer(cs))
	}
	v2 := intPtr(a1)
	p2 := unsafe.Pointer(a2)
	curPlr := C.int(C.dword_5d4594_2491592)
	if uint32(a1) != uint32(C.dword_5d4594_2491592) && (uint32(AsObjectP(v2).ObjFlags)&0x8020) == 0 &&
		(C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(v2), 0) == 0 || C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(intPtr(curPlr)), 21) != 0) &&
		((uint32(AsObjectP(v2).ObjClass)&0x80000206) != 0 || uint32(AsObjectP(v2).TypeInd) == memmap.Uint32(0x5D4594, 2491604)) {
		if C.nox_xxx_mapCheck_537110((*C.nox_object_t)(v2), (*C.nox_object_t)(intPtr(curPlr))) != 0 {
			okPlr := true
			if uint8(AsObjectP(v2).ObjClass)&4 != 0 {
				if AsObjectP(v2).NetCode == uint32(C.nox_player_netCode_85319C) && C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING) {
					okPlr = false
				} else {
					v3 := unsafe.Pointer(C.nox_common_playerInfoGetByID_417040(C.int(AsObjectP(v2).NetCode)))
					if v3 == nil || uint8(AsPlayerP(v3).Field3680)&1 != 0 {
						okPlr = false
					}
				}
			}
			if okPlr {
				if (uint32(AsObjectP(v2).ObjClass)&0x200) != 512 || (byte(uint32(AsObjectP(v2).ObjFlags)>>8)&0x40) != 0 {
					v5 := float64(AsObjectP(v2).PosVec.Y) - float64(AsObjectP(v2).ZVal)
					v14 := float32(v5)
					v17 := float32(v5)
					pt := (*C.float2)(p2)
					a2x := float32(pt.field_0)
					a2y := float32(pt.field_4)
					updateBest := func() {
						v12 := float64(AsObjectP(v2).ZVal + AsObjectP(v2).PosVec.Y)
						if v12 > float64(memmap.Float32(0x5D4594, 2491600)) {
							*memmap.PtrFloat32(0x5D4594, 2491600) = float32(v12)
							*memmap.PtrUint32(0x5D4594, 2491596) = uint32(uintptr(v2))
						}
					}
					if uint32(AsObjectP(v2).Shape.Kind) == 2 {
						r := AsObjectP(v2).Shape.Circle.R
						v13 := C.float(r * r)
						v7 := C.nox_float2int(v13)
						var a3, a1a C.float2
						a3.field_0 = C.float(AsObjectP(v2).PosVec.X - r)
						a1a.field_0 = C.float(r + AsObjectP(v2).PosVec.X)
						if float64(a2y) > float64(v17) {
							v8 := float64(a2x - AsObjectP(v2).PosVec.X)
							v9 := float64(a2y - v17)
							if float64(v7) <= v9*v9+v8*v8 {
								return
							}
							updateBest()
							return
						}
						v10 := float64(a2x)
						if float64(a2y) < float64(v14) {
							v11 := float64(a2y - v14)
							if float64(v7) <= v11*v11+(v10-float64(AsObjectP(v2).PosVec.X))*(v10-float64(AsObjectP(v2).PosVec.X)) {
								return
							}
							updateBest()
							return
						}
						if v10 > float64(a3.field_0) && float64(a2x) < float64(a1a.field_0) {
							updateBest()
							return
						}
					} else if uint32(AsObjectP(v2).Shape.Kind) == 3 {
						var a1a, a3 C.float2
						a1a.field_0 = C.float(AsObjectP(v2).PosVec.X)
						a1a.field_4 = C.float(v5)
						a3.field_0 = C.float(a2x)
						a3.field_4 = C.float(a2y)
						shapePtr := (*C.float)(unsafe.Pointer(&AsObjectP(v2).Shape))
						if C.nox_xxx_map_57B850(&a1a, shapePtr, &a3) != 0 {
							updateBest()
							return
						}
						a1a.field_4 = C.float(v5)
						if C.nox_xxx_map_57B850(&a1a, shapePtr, &a3) != 0 ||
							(AsObjectP(v2).Shape.Box.LeftBottom2+AsObjectP(v2).PosVec.X < a2x && float64(a2x) < float64(AsObjectP(v2).PosVec.X) &&
								v14+AsObjectP(v2).Shape.Box.LeftTop2 < a2y && v17+AsObjectP(v2).Shape.Box.LeftTop2 > a2y) {
							updateBest()
							return
						}
						if float64(a2x) >= float64(AsObjectP(v2).PosVec.X) && AsObjectP(v2).Shape.Box.RightTop+AsObjectP(v2).PosVec.X > a2x &&
							v14+AsObjectP(v2).Shape.Box.RightBottom < a2y && v17+AsObjectP(v2).Shape.Box.RightBottom > a2y {
							updateBest()
							return
						}
					}
				}
			}
		}
	}
}

//export sub_54BA60
func sub_54BA60(a1, a2, a3, a4 C.int) C.int {
	v4 := int32(memmap.Uint32(0x5D4594, 2491608))
	if v4 > 0 {
		for v5 := int32(0); v5 < int32(memmap.Uint32(0x5D4594, 2491608)); v5++ {
			if C.sub_521200((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, uintptr(2491612+4*v5))))) != nil {
				if memmap.Uint32(0x5D4594, 2491608) > 0 {
					for v10 := int32(0); v10 < int32(memmap.Uint32(0x5D4594, 2491608)); v10++ {
						C.sub_521A10((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, uintptr(2491612+4*v10)))))
					}
				}
				return 0
			}
			v4 = int32(memmap.Uint32(0x5D4594, 2491608))
		}
	}
	if v4 > 0 {
		for v7 := int32(0); v7 < int32(memmap.Uint32(0x5D4594, 2491608)); v7++ {
			C.nox_xxx_mapGenAddNewRoom_521730((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, uintptr(2491612+4*v7)))))
		}
	}
	C.sub_521A70((*C.nox_mapgen_room_t)(intPtr(a1)), (*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612))), a3)
	lastIdx := memmap.Uint32(0x5D4594, 2491608)
	C.sub_521A70((*C.nox_mapgen_room_t)(intPtr(a2)), (*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, uintptr(2491608+4*lastIdx)))), a4)
	return 1
}

//export nox_xxx_diePolyp_54CB10
func nox_xxx_diePolyp_54CB10(a1 C.int) {
	p1 := intPtr(a1)
	v1 := memmap.Uint32(0x5D4594, 2491672)
	if v1 == 0 {
		cs := C.CString("ToxicCloud")
		v1 = uint32(C.nox_xxx_getNameId_4E3AA0(cs))
		C.free(unsafe.Pointer(cs))
		*memmap.PtrUint32(0x5D4594, 2491672) = v1
	}
	v2 := unsafe.Pointer(C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(v1)))
	if v2 != nil {
		v3 := AsObjectP(v2).UpdateData
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v2), nil, C.float(AsObjectP(p1).PosVec.X), C.float(AsObjectP(p1).PosVec.Y))
		cs := C.CString("ToxicCloudLifetime")
		v4 := C.float(float64(C.nox_xxx_gamedataGetFloat_419D40(cs)) * float64(int32(C.gameFPS())))
		C.free(unsafe.Pointer(cs))
		*(*uint32)(v3) = uint32(C.nox_float2int(v4))
	}
	C.nox_xxx_aud_501960(284, (*C.nox_object_t)(p1), 0, 0)
	C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(p1))
}

//export nox_xxx_diePlayer_54D2B0
func nox_xxx_diePlayer_54D2B0(a1 C.int) C.int {
	v1 := a1
	p1 := intPtr(v1)
	var v2 C.int
	v3 := AsObjectP(p1).UpdateData
	if memmap.Uint32(0x5D4594, 2491688) == 0 {
		cs := C.CString("AnkhTradable")
		*memmap.PtrUint32(0x5D4594, 2491688) = uint32(C.nox_xxx_getNameId_4E3AA0(cs))
		C.free(unsafe.Pointer(cs))
	}
	if C.nox_common_gameFlags_check_40A5C0(2048) {
		C.sub_4DB170(0, nil, 0)
	}
	v24 := C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(p1).Obj130))))
	if v24 != 0 {
		v24 = C.int(uintptr(unsafe.Pointer(C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(intPtr(v24))))))
	}
	v4 := unsafe.Pointer(asPlayerUpdate(v3).Player)
	var v22 unsafe.Pointer
	var v6 C.int
	if AsPlayerP(v4).Field3600 != 0 && uint32(C.gameFrame())-uint32((*C.nox_playerInfo)(v4).field_3608) < uint32(10*C.gameFPS()) {
		v5 := unsafe.Pointer(C.nox_common_playerInfoFromNum_417090(C.int(AsPlayerP(v4).Field3604)))
		v6 = C.int(uintptr(v5))
		v22 = v5
		if v5 != nil {
			if (*C.nox_playerInfo)(v5).active != 0 && AsPlayerP(v5).PlayerUnit != nil {
				v2 = C.int(uintptr(unsafe.Pointer(C.nox_server_getObjectFromNetCode_4ECCB0(C.int(AsPlayerP(v5).NetCodeVal)))))
			} else {
				v22 = nil
				v2 = 0
				v6 = 0
			}
			if v24 == v2 {
				v2 = 0
			}
			if v1 == v2 {
				v2 = 0
			}
		}
	}
	report, freeReport := alloc.New(deathReport{})
	defer freeReport()
	if C.nox_common_gameFlags_check_40A5C0(0x2000) {
		var v7 byte
		if v24 != 0 && uint8(AsObjectP(intPtr(v24)).ObjClass)&4 != 0 {
			report.Killer = uint16(AsObjectP(intPtr(v24)).NetCode)
		}
		v8 := unsafe.Pointer(AsObjectP(p1).Obj130)
		skipV7Check := false
		if v8 != nil {
			v9 := uint32(AsObjectP(v8).ObjClass)
			if v9&2 != 0 {
				report.Kind = 1
				report.Cause = AsObjectP(v8).TypeInd
				skipV7Check = true
			} else if v9&4 != 0 {
				v7 = uint8(asPlayerUpdate(v3).Field76)
				report.Kind = v7
				report.Cause = uint16(asPlayerUpdate(v3).Field75)
			} else {
				v12 := AsObjectP(v8).ObjOwner
				if v12 != nil {
					v13 := uint32(v12.ObjClass)
					if v13&4 != 0 {
						v7 = uint8(asPlayerUpdate(v3).Field76)
						report.Kind = v7
						report.Cause = uint16(asPlayerUpdate(v3).Field75)
					} else if v13&2 != 0 {
						report.Kind = 1
						report.Cause = v12.TypeInd
						skipV7Check = true
					}
				}
			}
		}
		if !skipV7Check && v7 == 0 {
			report.Kind = uint8(asPlayerUpdate(v3).Field76)
			report.Cause = uint16(asPlayerUpdate(v3).Field75)
		}
		if v2 != 0 && uint8(AsObjectP(intPtr(v2)).ObjClass)&4 != 0 {
			report.Assist = uint16(AsObjectP(intPtr(v2)).NetCode)
		}
		report.Victim = uint16(AsObjectP(p1).NetCode)
		C.nox_xxx_netInformTextMsg2_4DA180(14, (*C.uchar)(unsafe.Pointer(report)))
		if report.Kind == 2 && report.Cause == 2 {
			C.sub_4FC0B0((*C.nox_object_t)(intPtr(v24)), 1)
		}
		v6 = C.int(uintptr(v22))
		asPlayerUpdate(v3).Field76 = 0
	}
	if AsObjectP(p1).Field131 == 16 {
		C.nox_xxx_aud_501960(299, (*C.nox_object_t)(p1), 0, 0)
	} else if asPlayerUpdate(v3).Player.Info().IsFemale() {
		C.nox_xxx_aud_501960(331, (*C.nox_object_t)(p1), 0, 0)
	} else {
		C.nox_xxx_aud_501960(321, (*C.nox_object_t)(p1), 0, 0)
	}
	AsObjectP(p1).ObjFlags = object.Flags(uint32(AsObjectP(p1).ObjFlags) | 0x8000)
	C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p1), 3)
	asPlayerUpdate(v3).Field47_0 = 0
	asPlayerUpdate(v3).SpellCastStart = 0
	clear(asPlayerUpdate(v3).TrapSpells[:])
	asPlayerUpdate(v3).TrapSpellsCnt &^= 0xff
	if C.nox_xxx_gamePlayIsAnyPlayers_40A8A0() != 0 {
		if C.nox_common_gameFlags_check_40A5C0(256) {
			nox_xxx_playerUpdateScore_54D980(v1, v24, v2, v6)
		} else if C.nox_common_gameFlags_check_40A5C0(16) {
			nox_xxx_playerHandleKotrDeath_54DC40(v1, v24)
		} else if C.nox_common_gameFlags_check_40A5C0(1024) {
			C.nox_xxx_playerHandleElimDeath_54D7A0(v1, v24)
		}
	}
	if C.nox_common_gameFlags_check_40A5C0(1024) && C.nox_xxx_servGamedataGet_40A020(1024) != 0 &&
		int32(asPlayerUpdate(v3).Player.Field2140) >= int32(uint16(C.nox_xxx_servGamedataGet_40A020(1024))) {
		C.nox_xxx_playerRemoveSpawnedStuff_4E5AD0((*C.nox_object_t)(p1))
	}
	AsObjectP(p1).ObjFlags = object.Flags(uint32(AsObjectP(p1).ObjFlags) | 0x10)
	C.nox_xxx_action_4DA9F0((*C.nox_object_t)(p1))
	if !C.nox_common_gameFlags_check_40A5C0(4096) {
		C.nox_xxx_dropAllItems_4EDA40((*C.uint32_t)(p1))
	}
	C.nox_xxx_netNotifyPlayerDied_54DF00(v1)
	v17 := unsafe.Pointer(asPlayerUpdate(v3).Player)
	asPlayerUpdate(v3).ManaCur = 0
	C.nox_xxx_protectMana_56F9E0(C.int(AsPlayerP(v17).ProtUnitManaCur), 0)
	C.nox_xxx_setUnitBuffFlags_4E48F0(v1, 0)
	C.nox_xxx_playerCancelAbils_4FC180((*C.nox_object_t)(p1))
	asPlayerUpdate(v3).Player.Field3600 = 0
	C.nox_xxx_playerCancelSpells_4FEAE0((*C.nox_object_t)(p1))
	C.nox_xxx_unitClearBuffs_4FF580((*C.nox_object_t)(p1))
	if asPlayerUpdate(v3).Trade70 != nil {
		C.nox_xxx_shopCancelSession_510DC0(unsafe.Pointer(asPlayerUpdate(v3).Trade70))
	}
	asPlayerUpdate(v3).Trade70 = nil
	var result C.int
	if C.nox_common_gameFlags_check_40A5C0(4096) {
		result = 1
		v19 := asPlayerUpdate(v3).Field80
		if v19 != 0 {
			asPlayerUpdate(v3).Field80 = v19 - 1
			result = C.sub_4D6130(v1)
		} else {
			v20 := unsafe.Pointer(asPlayerUpdate(v3).Player)
			asPlayerUpdate(v3).Field137 = uint32(C.gameFrame())
			report.Op = 0xF0
			report.Action = 2
			report.Cause = uint16(AsPlayerP(v20).Field4688)
			report.Killer = uint16(AsPlayerP(v20).Field4668)
			report.Victim = uint16(AsPlayerP(v20).Field4664)
			report.Assist = uint16(AsPlayerP(v20).Field4672)
			report.Kind = 0
			report.Reserved = [3]byte{}
			C.nox_xxx_netSendPacket0_4E5420(C.int(AsPlayerP(v20).PlayerInd), unsafe.Pointer(report), 14, 0, 1)
			C.sub_4D6000((*C.nox_object_t)(p1))
			C.sub_54CBD0(v1)
			cs := C.CString("QuestGameStartingExtraLives")
			v21 := C.float(C.nox_xxx_gamedataGetFloat_419D40(cs))
			C.free(unsafe.Pointer(cs))
			asPlayerUpdate(v3).Field80 = uint32(C.nox_float2int(v21))
			resPtr := unsafe.Pointer(asPlayerUpdate(v3).Player)
			result = C.int(uintptr(resPtr))
			asPlayerUpdate(v3).LastReported80[AsPlayerP(resPtr).PlayerInd] = uint8(asPlayerUpdate(v3).Field80)
		}
	}
	return result
}

//export nox_xxx_playerUpdateScore_54D980
func nox_xxx_playerUpdateScore_54D980(a1, a2, a3, a4 C.int) {
	v4 := a1
	p4 := intPtr(v4)
	var v5, v14, v15, v16 unsafe.Pointer
	v17 := AsObjectP(p4).UpdateData
	var v6 unsafe.Pointer
	if nox_xxx_servObjectHasTeam_419130(C.int(uintptr(p4)+48)) != 0 {
		v14 = unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(uint8(AsObjectP(p4).TeamVal.ID))))
	}
	if a2 != 0 {
		p2 := intPtr(a2)
		v6 = AsObjectP(p2).UpdateData
		if nox_xxx_servObjectHasTeam_419130(C.int(uintptr(p2)+48)) != 0 {
			v5 = unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(uint8(AsObjectP(p2).TeamVal.ID))))
		}
	}
	if a4 != 0 && a3 != 0 {
		p3 := intPtr(a3)
		v16 = AsObjectP(p3).UpdateData
		if nox_xxx_servObjectHasTeam_419130(C.int(uintptr(p3)+48)) != 0 {
			v15 = unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(uint8(AsObjectP(p3).TeamVal.ID))))
		}
	}
	var v9 unsafe.Pointer
	doSuicide := false
	if a2 == v4 {
		doSuicide = true
	} else if a2 != 0 {
		p2 := intPtr(a2)
		if uint8(AsObjectP(p2).ObjClass)&4 == 0 {
			C.nox_xxx_playerIncrementElimDeath_4D8D40(v4)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p4))
			v9 = v14
		} else if v5 != nil && v5 == v14 {
			C.nox_xxx_playerSubLessons_4D8EC0(a2, 1)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p2))
			C.nox_xxx_netChangeTeamID_419090(C.int(uintptr(v5)), C.int((*server.Team)(v5).Lessons-1))
			if C.dword_5d4594_2650652 != 0 && v6 != nil {
				C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v6).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v6).Player)))))
			}
			C.nox_xxx_playerIncrementElimDeath_4D8D40(v4)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p4))
			v9 = v14
		} else if v5 == nil && v14 == nil {
			C.nox_xxx_changeScore_4D8E90(a2, 1)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p2))
			if C.dword_5d4594_2650652 != 0 && v6 != nil && v17 != nil {
				C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v6).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v17).Player)))))
			}
			C.nox_xxx_playerIncrementElimDeath_4D8D40(v4)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p4))
			v9 = v14
		} else {
			C.nox_xxx_changeScore_4D8E90(a2, 1)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p2))
			C.nox_xxx_netChangeTeamID_419090(C.int(uintptr(v5)), C.int((*server.Team)(v5).Lessons+1))
			if C.dword_5d4594_2650652 != 0 && v6 != nil && v17 != nil {
				C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v6).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v17).Player)))))
			}
			C.nox_xxx_playerIncrementElimDeath_4D8D40(v4)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p4))
			v9 = v14
		}
	} else if a3 != 0 {
		C.nox_xxx_playerIncrementElimDeath_4D8D40(v4)
		C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p4))
		v9 = v14
	} else {
		doSuicide = true
	}
	if doSuicide {
		C.nox_xxx_playerSubLessons_4D8EC0(v4, 1)
		C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p4))
		v9 = v14
		if v14 != nil {
			C.nox_xxx_netChangeTeamID_419090(C.int(uintptr(v14)), C.int((*server.Team)(v14).Lessons-1))
		}
		if C.dword_5d4594_2650652 != 0 && v6 != nil {
			C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v6).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v6).Player)))))
		}
	}
	if a3 == 0 {
		return
	}
	var v10 unsafe.Pointer
	if v5 != nil {
		if v5 == v15 {
			return
		}
		v10 = v15
	} else {
		v10 = v15
		if v15 == nil {
			C.nox_xxx_changeScore_4D8E90(a3, 1)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(intPtr(a3)))
			if C.dword_5d4594_2650652 != 0 && v16 != nil && v17 != nil {
				C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v16).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v17).Player)))))
			}
			return
		}
	}
	if v9 != nil && v9 == v10 {
		return
	}
	if v10 != nil {
		C.nox_xxx_changeScore_4D8E90(a3, 1)
		C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(intPtr(a3)))
		C.nox_xxx_netChangeTeamID_419090(C.int(uintptr(v10)), C.int((*server.Team)(v10).Lessons+1))
		if C.dword_5d4594_2650652 != 0 && v16 != nil && v17 != nil {
			C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v16).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v17).Player)))))
		}
		return
	}
	C.nox_xxx_changeScore_4D8E90(a3, 1)
	C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(intPtr(a3)))
	if C.dword_5d4594_2650652 != 0 && v16 != nil && v17 != nil {
		C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v16).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v17).Player)))))
	}
}

//export nox_xxx_playerHandleKotrDeath_54DC40
func nox_xxx_playerHandleKotrDeath_54DC40(a1, a2 C.int) {
	p1 := intPtr(a1)
	var v2, v3 unsafe.Pointer
	v16 := AsObjectP(p1).UpdateData
	if nox_xxx_servObjectHasTeam_419130(C.int(uintptr(p1)+48)) != 0 {
		v3 = unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(uint8(AsObjectP(p1).TeamVal.ID))))
	}
	if a2 == 0 {
		return
	}
	p2 := intPtr(a2)
	v5 := AsObjectP(p2).UpdateData
	if nox_xxx_servObjectHasTeam_419130(C.int(uintptr(p2)+48)) != 0 {
		v2 = unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(uint8(AsObjectP(p2).TeamVal.ID))))
	}
	if uint8(AsObjectP(p2).ObjClass)&4 == 0 {
		return
	}
	var v9, v14 C.int
	if a2 == a1 || (v3 == v2 && v3 != nil) {
		if C.nox_xxx_unitIsCrown_4E7BE0(a2) == 0 {
			C.nox_xxx_playerIncrementElimDeath_4D8D40(a1)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p1))
			return
		}
		C.nox_xxx_playerSubLessons_4D8EC0(a2, 1)
		C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p2))
		if v2 != nil {
			C.nox_xxx_netChangeTeamID_419090(C.int(uintptr(v2)), C.int((*server.Team)(v2).Lessons-1))
		}
		if C.dword_5d4594_2650652 == 0 || v5 == nil {
			C.nox_xxx_playerIncrementElimDeath_4D8D40(a1)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p1))
			return
		}
		v9 = C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v5).Player))))
		v14 = C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v5).Player))))
	} else {
		if v2 == nil || v2 == v3 {
			if C.nox_xxx_unitIsCrown_4E7BE0(a2) != 0 || C.nox_xxx_unitIsCrown_4E7BE0(a1) != 0 {
				var key string
				if C.nox_xxx_unitIsCrown_4E7BE0(a2) != 0 {
					key = "KotRKingKillsPawnPoints"
				} else {
					key = "KotRPawnKillsKingPoints"
				}
				cs := C.CString(key)
				v15 := C.float(C.nox_xxx_gamedataGetFloat_419D40(cs))
				C.free(unsafe.Pointer(cs))
				v11 := C.nox_float2int(v15)
				C.nox_xxx_changeScore_4D8E90(a2, v11)
				C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p2))
				if C.dword_5d4594_2650652 != 0 && v5 != nil && v16 != nil {
					C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v5).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v16).Player)))))
				}
				if !C.nox_xxx_CheckGameplayFlags_417DA0(4) && C.nox_xxx_unitIsCrown_4E7BE0(a1) != 0 {
					C.sub_4ED050(a1, a2)
				}
			}
			C.nox_xxx_playerIncrementElimDeath_4D8D40(a1)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p1))
			return
		}
		if C.nox_xxx_unitIsCrown_4E7BE0(a2) != 0 {
			var key string
			if C.nox_xxx_unitIsCrown_4E7BE0(a1) != 0 {
				key = "KotRKingKillsKingPoints"
			} else {
				key = "KotRKingKillsPawnPoints"
			}
			cs := C.CString(key)
			v12 := C.float(C.nox_xxx_gamedataGetFloat_419D40(cs))
			C.free(unsafe.Pointer(cs))
			v7 := C.nox_float2int(v12)
			C.nox_xxx_changeScore_4D8E90(a2, v7)
			C.nox_xxx_netChangeTeamID_419090(C.int(uintptr(v2)), v7+C.int((*server.Team)(v2).Lessons))
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p2))
			if C.dword_5d4594_2650652 != 0 && v5 != nil && v16 != nil {
				C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v5).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v16).Player)))))
			}
			C.nox_xxx_playerIncrementElimDeath_4D8D40(a1)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p1))
			return
		}
		if C.nox_xxx_unitIsCrown_4E7BE0(a1) == 0 {
			C.nox_xxx_playerIncrementElimDeath_4D8D40(a1)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p1))
			return
		}
		cs := C.CString("KotRPawnKillsKingPoints")
		v13 := C.float(C.nox_xxx_gamedataGetFloat_419D40(cs))
		C.free(unsafe.Pointer(cs))
		v8 := C.nox_float2int(v13)
		C.nox_xxx_changeScore_4D8E90(a2, v8)
		C.nox_xxx_netChangeTeamID_419090(C.int(uintptr(v2)), v8+C.int((*server.Team)(v2).Lessons))
		C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p2))
		if C.dword_5d4594_2650652 == 0 || v5 == nil || v16 == nil {
			C.nox_xxx_playerIncrementElimDeath_4D8D40(a1)
			C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p1))
			return
		}
		v9 = C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v5).Player))))
		v14 = C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v16).Player))))
	}
	C.sub_425CA0(v9, v14)
	C.nox_xxx_playerIncrementElimDeath_4D8D40(a1)
	C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(p1))
}

//export nox_xxx_dieBarrel_54DFA0
func nox_xxx_dieBarrel_54DFA0(a1 C.int) {
	p1 := intPtr(a1)
	v1 := memmap.Uint32(0x5D4594, 2491696)
	if v1 == 0 {
		cs := C.CString("BarrelBreaking")
		v1 = uint32(C.nox_xxx_getNameId_4E3AA0(cs))
		C.free(unsafe.Pointer(cs))
		*memmap.PtrUint32(0x5D4594, 2491696) = v1
	}
	v2 := unsafe.Pointer(C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(v1)))
	if v2 != nil {
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v2), nil, C.float(AsObjectP(p1).PosVec.X), C.float(AsObjectP(p1).PosVec.Y))
	}
	C.nox_xxx_aud_501960(286, (*C.nox_object_t)(p1), 0, 0)
	C.nox_xxx_spawnSomeBarrel_4E7470(a1, a1+56)
	C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(p1))
}

//export nox_xxx_dieMarker_54E460
func nox_xxx_dieMarker_54E460(a1 C.int) {
	p1 := intPtr(a1)
	v1 := unsafe.Pointer(C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(p1)))
	if v1 != nil {
		v2 := AsObjectP(v1).UpdateData
		for v3 := 0; v3 < 4; v3++ {
			if uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v2).Field29[v3]))) == uint32(a1) {
				asPlayerUpdate(v2).Field29[v3] = nil
				break
			}
		}
	}
	C.nox_xxx_netSendPointFx_522FF0(C.char(int8(-118)), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
	C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(p1))
}

//export nox_xxx_dieBoulder_54E4B0
func nox_xxx_dieBoulder_54E4B0(a1 C.int) {
	p1 := intPtr(a1)
	C.nox_xxx_aud_501960(757, (*C.nox_object_t)(p1), 0, 0)
	v2 := (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec))
	C.nox_xxx_netSendPointFx_522FF0(C.char(int8(-118)), v2)
	v3 := int(nox_common_randomInt_415FA0(20, 30))
	if v3 <= 0 {
		C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(p1))
		return
	}
	v5 := int(C.dword_5d4594_2491704)
	var a3 C.float2
	for v4 := 0; ; {
		namePtr := (*C.char)(u32Ptr(memmap.Uint32(0x587000, uintptr(291512+4*v5))))
		v6 := unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(namePtr))
		if v6 == nil {
			return
		}
		sub_4ED970(30.0, v2, &a3)
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v6), nil, a3.field_0, a3.field_4)
		v9 := C.float(nox_common_randomFloat_416030(10.0, 70.0))
		C.nox_xxx_unitRaise_4E46F0((*C.nox_object_t)(v6), v9)
		AsObjectP(v6).Field27 = float32(nox_common_randomFloat_416030(-2.0, 0.0))
		v7 := float64(memmap.Uint8(0x587000, uintptr(290328+C.dword_5d4594_2491704)))
		AsObjectP(v6).ObjFlags = object.Flags(uint32(AsObjectP(v6).ObjFlags) | 0x800000)
		AsObjectP(v6).Field29 = math.Float32bits(float32(v7))
		v10 := C.float(nox_common_randomFloat_416030(5.0, 20.0))
		C.nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(v2)), (*C.nox_object_t)(v6), v10)
		v8 := nox_common_randomInt_415FA0(45, 75)
		C.nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(v6), C.int(uint32(C.gameFPS())*uint32(v8)))
		mod := memmap.Uint32(0x587000, 290340)
		v5 = int((uint32(C.dword_5d4594_2491704) + 1) % mod)
		v4++
		C.dword_5d4594_2491704 = C.uint32_t(v5)
		if v4 >= v3 {
			C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(p1))
			return
		}
	}
}

//export nox_xxx_mobGeneratorSpawn_54F070
func nox_xxx_mobGeneratorSpawn_54F070(a1, a2, a3 C.int) *C.uint32_t {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	p3 := intPtr(a3)
	v20 := AsObjectP(p1).UpdateData
	C.nox_xxx_getQuestStage_51A930()
	if memmap.Uint32(0x5D4594, 2491712) == 0 {
		cs := C.CString("Beholder")
		*memmap.PtrUint32(0x5D4594, 2491712) = uint32(C.nox_xxx_getNameId_4E3AA0(cs))
		C.free(unsafe.Pointer(cs))
	}
	res := C.sub_50DE80(a1, (*C.float)(p2))
	result := (*C.uint32_t)(intPtr(res))
	if result != nil {
		result = (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(AsObjectP(p3).TypeInd))))
		v5 := unsafe.Pointer(result)
		if v5 != nil {
			v6 := AsObjectP(v5).UpdateData
			v23 := v6
			nox_xxx_unitCreatureCopyUC_54F2B0(a3, C.int(uintptr(v5)))
			v7 := unsafe.Pointer(asMonsterUpdate(v6).MonsterDef)
			hpData := AsObjectP(v5).HealthData
			var v16 C.float
			if v7 != nil {
				v15 := C.float(float64(C.sub_4E40F0()) * float64(int32(asMonsterDef(v7).HealthQuest72)))
				hpData.Cur = uint16(C.nox_float2int(v15))
				v16 = C.float(float64(C.sub_4E40F0()) * float64(int32(asMonsterDef(v7).HealthQuest72)))
			} else {
				v8 := (*server.HealthData)(nox_xxx_objectTypeByIndHealthData(int(AsObjectP(v5).TypeInd)))
				v17 := C.float(float64(C.sub_4E40F0()) * float64(v8.Cur))
				hpData.Cur = uint16(C.nox_float2int(v17))
				v16 = C.float(float64(C.sub_4E40F0()) * float64(v8.Max))
			}
			hpData.Max = uint16(C.nox_float2int(v16))
			if hpData.Cur == 0 {
				hpData.Cur = 1
			}
			if hpData.Max == 0 {
				hpData.Max = 1
			}
			if uint32(AsObjectP(v5).TypeInd) == memmap.Uint32(0x5D4594, 2491712) {
				asMonsterUpdate(v23).Field376 = 0
			}
			if C.sub_50E030(a1, (*C.uint32_t)(v5)) != 0 {
				pos2 := (*C.float2)(p2)
				C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v5), nil, pos2.field_0, pos2.field_4)
				C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&(*mobGenUpdate291)(v20).Event64), v5, p1, 2)
				var v22 C.int4
				var a1a C.float2
				v22.field_0 = C.nox_float2int(C.float(AsObjectP(p1).PosVec.X))
				v22.field_4 = C.nox_float2int(C.float(AsObjectP(p1).PosVec.Y)) - 50
				a1a.field_0 = C.float(float64(pos2.field_0) - float64(AsObjectP(p1).PosVec.X))
				a1a.field_4 = C.float(float32(pos2.field_4) - AsObjectP(p1).PosVec.Y)
				C.nox_xxx_utilNormalizeVector_509F20(&a1a)
				v18 := C.float(float64(a1a.field_0)*30.0 + float64(pos2.field_0))
				v22.field_8 = C.nox_float2int(v18)
				v19 := C.float(float64(a1a.field_4)*30.0 + float64(pos2.field_4))
				v22.field_C = C.nox_float2int(v19)
				C.nox_xxx_sendGeneratorSpawnFX_523830(&v22, 10)
				C.nox_xxx_aud_501960(1002, (*C.nox_object_t)(v5), 0, 0)
			} else {
				result = (*C.uint32_t)(intPtr(C.nox_xxx_objectFreeMem_4E38A0((*C.nox_object_t)(v5))))
			}
		}
	}
	return result
}

//export nox_xxx_unitCreatureCopyUC_54F2B0
func nox_xxx_unitCreatureCopyUC_54F2B0(a1, a2 C.int) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	copy(unsafe.Slice((*byte)(AsObjectP(p2).UpdateData), 0x898), unsafe.Slice((*byte)(AsObjectP(p1).UpdateData), 0x898))
	if uint8(AsObjectP(p1).ObjSubClass)&0x10 != 0 {
		v3 := intPtr(C.nox_xxx_inventoryGetFirst_4E7980(a1))
		for v3 != nil {
			v5 := unsafe.Pointer(C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(AsObjectP(v3).TypeInd)))
			if v5 != nil {
				if uint32(AsObjectP(v5).ObjClass)&0x13001000 != 0 {
					C.nox_xxx_modifSetItemAttrs_4E4990((*C.nox_object_t)(v5), (*C.int)(AsObjectP(v3).InitData))
				}
				C.nox_xxx_inventoryPutImpl_4F3070((*C.nox_object_t)(p2), (*C.nox_object_t)(v5), 0)
				if uint32(AsObjectP(v3).ObjFlags)&0x100 != 0 {
					v6 := uint32(AsObjectP(v5).ObjClass)
					if v6&0x1001000 != 0 {
						C.nox_xxx_NPCEquipWeapon_53A2C0(a2, (*C.nox_object_t)(v5))
					} else if v6&0x2000000 != 0 {
						C.nox_xxx_NPCEquipArmor_53E520(a2, (*C.uint32_t)(v5))
					}
				}
			}
			v3 = intPtr(C.nox_xxx_inventoryGetNext_4E7990(C.int(uintptr(v3))))
		}
	}
	dir := uint16(AsObjectP(p1).Direction1)
	AsObjectP(p2).Direction1 = server.Dir16(dir)
	AsObjectP(p2).Direction2 = server.Dir16(dir)
}

//export nox_xxx_createArrowTrapProjectile_54FA80
func nox_xxx_createArrowTrapProjectile_54FA80(a1, a2 C.int) {
	p1 := intPtr(a1)
	v2 := float64(AsObjectP(p1).Shape.Circle.R) + 4.0
	v3 := 8 * int(int16(AsObjectP(p1).Direction1))
	v10 := C.float(v2*float64(memmap.Float32(0x587000, uintptr(194136+v3))) + float64(AsObjectP(p1).PosVec.X))
	v11 := C.float(v2*float64(memmap.Float32(0x587000, uintptr(194140+v3))) + float64(AsObjectP(p1).PosVec.Y))
	v5 := unsafe.Pointer(C.nox_xxx_newObjectWithTypeInd_4E3450(a2))
	if v5 != nil {
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(v5), (*C.nox_object_t)(p1), v10, v11)
		v6 := uint16(AsObjectP(p1).Direction1)
		AsObjectP(v5).Direction1 = server.Dir16(v6)
		AsObjectP(v5).Direction2 = server.Dir16(v6)
		d := 8 * int(int16(AsObjectP(p1).Direction1))
		AsObjectP(v5).VelVec.X = memmap.Float32(0x587000, uintptr(194136+d)) * AsObjectP(v5).SpeedCur
		AsObjectP(v5).VelVec.Y = memmap.Float32(0x587000, uintptr(194140+d)) * AsObjectP(v5).SpeedCur
		if memmap.Uint32(0x5D4594, 2491768) == 0 {
			cs1 := C.CString("MercArcherArrow")
			*memmap.PtrUint32(0x5D4594, 2491768) = uint32(C.nox_xxx_getNameId_4E3AA0(cs1))
			C.free(unsafe.Pointer(cs1))
			cs2 := C.CString("ArrowTrap1")
			*memmap.PtrUint32(0x5D4594, 2491772) = uint32(C.nox_xxx_getNameId_4E3AA0(cs2))
			C.free(unsafe.Pointer(cs2))
			cs3 := C.CString("ArrowTrap2")
			*memmap.PtrUint32(0x5D4594, 2491776) = uint32(C.nox_xxx_getNameId_4E3AA0(cs3))
			C.free(unsafe.Pointer(cs3))
		}
		objType := uint32(AsObjectP(p1).TypeInd)
		if objType == memmap.Uint32(0x5D4594, 2491772) || objType == memmap.Uint32(0x5D4594, 2491776) {
			v7 := (*arrowCollideData291)(AsObjectP(v5).CollideData)
			cs := C.CString("ArrowTrapDamage")
			v9 := C.float(C.nox_xxx_gamedataGetFloat_419D40(cs))
			C.free(unsafe.Pointer(cs))
			dmg := uint32(C.nox_float2int(v9))
			v7.Dmg1 = dmg
			v7.Dmg2 = dmg
		}
		if uint32(a2) == memmap.Uint32(0x5D4594, 2491768) {
			C.nox_xxx_aud_501960(889, (*C.nox_object_t)(p1), 0, 0)
		}
	}
}

//export sub_550760
func sub_550760(a1 C.int, a2, a3 *C.float2, a4 *C.float4, a5 *C.float2, a6 C.float) C.int {
	p1 := intPtr(a1)
	var v30 float32
	if float64(a4.field_0) <= float64(a5.field_0) {
		v30 = float32(a5.field_0)
	} else {
		v30 = float32(a4.field_0)
	}
	v8 := float64(a6 + a5.field_0)
	var v27 float32
	if float64(a4.field_8) >= v8 {
		v27 = float32(v8)
	} else {
		v27 = float32(a4.field_8)
	}
	if float64(v30) > v8 || float64(v27) < float64(a5.field_0) {
		return 0
	}
	v9 := float64(a2.field_4 - a5.field_4)
	v10 := float64(a3.field_4 - a5.field_4)
	if v10*v9 < 0.0 {
		v11 := float64(a5.field_4)
		v32 := float32(v10)
		var v12 float64
		if v32 >= 0.0 {
			v12 = v11 + 2.0
		} else {
			v12 = v11 - 2.0
		}
		a2.field_4 = C.float(v12)
		AsObjectP(p1).NewPos.X = float32(float64(a2.field_0-a2.field_4) * 0.70710677)
		AsObjectP(p1).NewPos.Y = float32(float64(a2.field_0+a2.field_4) * 0.70710677)
		a4.field_4 = C.float(float64(a2.field_4) - float64(AsObjectP(p1).Shape.Box.H)*0.5)
		a4.field_C = C.float(float64(AsObjectP(p1).Shape.Box.H)*0.5 + float64(a2.field_4))
		v9 = float64(a2.field_4 - a5.field_4)
	}
	if float64(a4.field_4) > float64(a5.field_4) || float64(a4.field_C) < float64(a5.field_4) {
		return 0
	}
	v26 := (v27 - v30) / (float32(a4.field_8) - float32(a4.field_0))
	v31 := float32(float64(AsObjectP(p1).VelVec.Y-AsObjectP(p1).VelVec.X) * 0.70710677)
	kVal := math.Float32frombits(uint32(C.dword_587000_292492))
	var v28 float32
	var v14 float64
	if v9 >= 0.0 {
		v28 = float32(a5.field_4 - a4.field_4)
		v14 = float64(kVal * v28)
	} else {
		v28 = float32(a4.field_C - a5.field_4)
		v14 = -float64(kVal * v28)
	}
	v33 := float32(v14)
	v16 := float64(C.nox_xxx_objectGetMass_4E4A70(a1))
	v18 := (math.Sqrt(v16*float64(kVal)*4.0)*float64(-v31)*0.5 + float64(v33)) * float64(v26)
	var v23 C.float2
	v23.field_0 = C.float(v18 * -0.70710677)
	v23.field_4 = C.float(v18 * 0.70710677)
	var v19 float64
	var v24x float32
	if v28 >= 0.0 {
		v19 = 0.70710677
		v24x = -0.70710677
	} else {
		v19 = -0.70710677
		v24x = 0.70710677
	}
	v20 := float64(v24x*AsObjectP(p1).VelVec.X) + v19*float64(AsObjectP(p1).VelVec.Y)
	if v20 < 0.0 {
		AsObjectP(p1).VelVec.X = float32(float64(AsObjectP(p1).VelVec.X) - v20*float64(v24x))
		AsObjectP(p1).VelVec.Y = float32(float64(AsObjectP(p1).VelVec.Y) - v20*v19)
	}
	v21 := -v19
	v25x := float32(v21)
	v29 := float32(v21*float64(AsObjectP(p1).VelVec.X) + float64(v24x*AsObjectP(p1).VelVec.Y))
	v23.field_0 = C.float(float64(v23.field_0) - float64(C.nox_xxx_objectGetMass_4E4A70(a1))*float64(v29)*float64(v25x)*0.69999999)
	v23.field_4 = C.float(float64(v23.field_4) - float64(C.nox_xxx_objectGetMass_4E4A70(a1))*float64(v29)*float64(v24x)*0.69999999)
	C.sub_548600((*C.nox_object_t)(p1), v23.field_0, v23.field_4)
	C.nox_xxx_collSysAddCollision_548630(a1, 0, &v23)
	return 1
}

//export sub_550A10
func sub_550A10(a1 C.int, a2, a3 *C.float2, a4 *C.float4, a5 *C.float2, a6 C.float) C.int {
	p1 := intPtr(a1)
	var v8 float64
	if float64(a5.field_4) >= float64(a4.field_4) {
		v8 = float64(a5.field_4)
	} else {
		v8 = float64(a4.field_4)
	}
	v31 := float32(v8)
	v9 := float64(a6 + a5.field_4)
	var v28 float32
	if float64(a4.field_C) >= v9 {
		v28 = float32(v9)
	} else {
		v28 = float32(a4.field_C)
	}
	if float64(v31) > v9 || float64(v28) < float64(a5.field_4) {
		return 0
	}
	v10 := float64(a2.field_0 - a5.field_0)
	v11 := float64(a3.field_0 - a5.field_0)
	if v11*v10 < 0.0 {
		v12 := float64(a5.field_0)
		v33 := float32(v11)
		var v13 float64
		if v33 >= 0.0 {
			v13 = v12 + 2.0
		} else {
			v13 = v12 - 2.0
		}
		a2.field_0 = C.float(v13)
		AsObjectP(p1).NewPos.X = float32(float64(a2.field_0-a2.field_4) * 0.70710677)
		AsObjectP(p1).NewPos.Y = float32(float64(a2.field_4+a2.field_0) * 0.70710677)
		a4.field_0 = C.float(float64(a2.field_0) - float64(AsObjectP(p1).Shape.Box.W)*0.5)
		a4.field_8 = C.float(float64(AsObjectP(p1).Shape.Box.W)*0.5 + float64(a2.field_0))
		v10 = float64(a2.field_0 - a5.field_0)
	}
	if float64(a4.field_0) > float64(a5.field_0) || float64(a4.field_8) < float64(a5.field_0) {
		return 0
	}
	v27 := (v28 - v31) / (float32(a4.field_C) - float32(a4.field_4))
	v32 := float32(float64(AsObjectP(p1).VelVec.X+AsObjectP(p1).VelVec.Y) * 0.70710677)
	kVal := math.Float32frombits(uint32(C.dword_587000_292492))
	var v29 float32
	var v15 float64
	if v10 >= 0.0 {
		v29 = float32(a5.field_0 - a4.field_0)
		v15 = float64(kVal * v29)
	} else {
		v29 = float32(a4.field_8 - a5.field_0)
		v15 = -float64(kVal * v29)
	}
	v34 := float32(v15)
	v17 := float64(C.nox_xxx_objectGetMass_4E4A70(a1))
	v19 := (math.Sqrt(v17*float64(kVal)*4.0)*float64(-v32)*0.5 + float64(v34)) * float64(v27) * 0.70710677
	var v24 C.float2
	v24.field_0 = C.float(v19)
	v24.field_4 = C.float(v19)
	var v20 float64
	var v25x float32
	if v29 >= 0.0 {
		v20 = 0.70710677
		v25x = 0.70710677
	} else {
		v20 = -0.70710677
		v25x = -0.70710677
	}
	v21 := float64(v25x*AsObjectP(p1).VelVec.X) + v20*float64(AsObjectP(p1).VelVec.Y)
	if v21 < 0.0 {
		AsObjectP(p1).VelVec.X = float32(float64(AsObjectP(p1).VelVec.X) - v21*float64(v25x))
		AsObjectP(p1).VelVec.Y = float32(float64(AsObjectP(p1).VelVec.Y) - v21*v20)
	}
	v22 := -v20
	v26x := float32(v22)
	v30 := float32(v22*float64(AsObjectP(p1).VelVec.X) + float64(v25x*AsObjectP(p1).VelVec.Y))
	v24.field_0 = C.float(float64(v24.field_0) - float64(C.nox_xxx_objectGetMass_4E4A70(a1))*float64(v30)*float64(v26x)*0.69999999)
	v24.field_4 = C.float(float64(v24.field_4) - float64(C.nox_xxx_objectGetMass_4E4A70(a1))*float64(v30)*float64(v25x)*0.69999999)
	C.sub_548600((*C.nox_object_t)(p1), v24.field_0, v24.field_4)
	C.nox_xxx_collSysAddCollision_548630(a1, 0, &v24)
	return 1
}

//export sub_550CB0
func sub_550CB0(a1, a2 *C.float2) C.char {
	v2 := float64(a1.field_4 - a2.field_4)
	if v2 <= 0.0 {
		return 2
	}
	return 4
}

//export sub_5516A0
func sub_5516A0(a1, a2 *C.float4, a3 *C.float2, a4, a6 C.int) C.int {
	v5 := C.int(0)
	v9 := C.int(0)
	v10 := 0
	if a4 > 0 {
		out := unsafe.Slice(a3, int(a4))
		for {
			if v10 >= 4 {
				break
			}
			v7 := &out[v9]
			var v6 C.int
			switch v10 {
			case 0:
				v6 = C.sub_551780(a1, a2.field_0, a2.field_8, a2.field_4, v7, a6)
			case 1:
				v6 = C.sub_551870(a1, a2.field_8, a2.field_4, a2.field_C, v7, a6)
			case 2:
				v6 = C.sub_551780(a1, a2.field_0, a2.field_8, a2.field_C, v7, a6)
			case 3:
				v6 = C.sub_551870(a1, a2.field_0, a2.field_4, a2.field_C, v7, a6)
			}
			v5 = v9
			if v6 != 0 {
				v5 = v9 + 1
				v9++
			}
			v10++
			if v5 >= a4 {
				break
			}
		}
	}
	return v5
}

func c291_ai_debug_printf(s *C.char) {
	nox_ai_debug_printf_5341A0(s)
}
