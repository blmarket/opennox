package legacy

/*
#include "GAME4_2.h"
#include "GAME4_3.h"

extern uint64_t qword_581450_10176;
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type gameBallUpdate335 struct {
	Owner         uint32  // 0
	_             uint32  // 4
	LastTicks     uint64  // 8
	HoldStart     uint32  // 16
	HoldDuration  uint32  // 20
	ResetVelocity float32 // 24
}

var (
	_ = [1]struct{}{}[unsafe.Offsetof(gameBallUpdate335{}.LastTicks)-8]
	_ = [1]struct{}{}[unsafe.Offsetof(gameBallUpdate335{}.HoldStart)-16]
	_ = [1]struct{}{}[unsafe.Offsetof(gameBallUpdate335{}.HoldDuration)-20]
	_ = [1]struct{}{}[unsafe.Offsetof(gameBallUpdate335{}.ResetVelocity)-24]
)

//export nox_xxx_updateBlackPowderBarrel_53C9A0
func nox_xxx_updateBlackPowderBarrel_53C9A0(a1 *C.float) {
	p1 := unsafe.Pointer(a1)
	s := GetServer().S()
	v2 := AsObjectP(p1).Field34
	v3 := AsObjectP(p1).Field32
	if v2 == v3 {
		AsObjectP(p1).Field34 = s.Frame() + uint32(nox_common_randomInt_415FA0(1, 5))
		return
	}
	if v2 == s.Frame() {
		if memmap.Uint32(0x5D4594, 2488684) == 0 {
			*memmap.PtrUint32(0x5D4594, 2488684) = uint32(s.Types.IndByID("SmallFlame"))
			*memmap.PtrUint32(0x5D4594, 2488688) = uint32(s.Types.IndByID("MediumFlame"))
		}
		nox_xxx_mapDamageUnitsAround_4E25B0((*C.float)(unsafe.Pointer(&AsObjectP(p1).PosVec.X)), 100.0, 30.0, 30, 7, (*nox_object_t)(p1), nil)
		C.nox_xxx_mapPushUnitsAround_52E040(unsafe.Pointer(&AsObjectP(p1).PosVec), 100.0, 30.0, 60.0, (*C.nox_object_t)(p1), 0, 0)
		v12, freeV12 := alloc.New(C.float4{})
		defer freeV12()
		v12.field_0 = C.float(AsObjectP(p1).PosVec.X)
		v12.field_4 = C.float(AsObjectP(p1).PosVec.Y)
		for v6 := 0; v6 < 4; v6++ {
			v7 := nox_common_randomInt_415FA0(0, 1)
			v13 := float32(nox_common_randomFloat_416030(0.0, 15.0)) + 10.0
			v8 := nox_common_randomInt_415FA0(0, 255)
			off := uintptr(194136 + 8*v8)
			v12.field_8 = C.float(v13*memmap.Float32(0x587000, off) + AsObjectP(p1).PosVec.X)
			v12.field_C = C.float(v13*memmap.Float32(0x587000, off+4) + AsObjectP(p1).PosVec.Y)
			if C.nox_xxx_mapTraceRay_535250(v12, nil, nil, 1) != 0 {
				v10 := nox_xxx_newObjectWithTypeInd_4E3450(int(memmap.Uint32(0x5D4594, uintptr(2488684+4*v7))))
				if v10 != nil {
					nox_xxx_createAt_4DAA50(v10, nil, v12.field_8, v12.field_C)
					v11 := nox_common_randomInt_415FA0(5, 20)
					nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(unsafe.Pointer(v10)), C.int(int(s.TickRate())*v11))
				}
			}
		}
	} else if s.Frame()-v3 >= s.TickRate() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export nox_xxx_updateMeteorShower_53D5A0
func nox_xxx_updateMeteorShower_53D5A0(a2 *C.float) {
	p2 := unsafe.Pointer(a2)
	s := GetServer().S()
	if s.Frame()-AsObjectP(p2).Field32 >= 5*s.TickRate() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p2))
		return
	}
	if AsObjectP(p2).Field34 <= s.Frame() {
		v1 := AsObjectP(p2).UpdateData
		v2 := nox_common_randomInt_415FA0(0, 255)
		v3 := float64(nox_common_randomFloat_416030(4.0, 12.0))
		v4 := v3 * v3
		off := uintptr(194136 + 8*v2)
		a3 := float32(v4*float64(memmap.Float32(0x587000, off)) + float64(AsObjectP(p2).PosVec.X))
		a4 := float32(v4*float64(memmap.Float32(0x587000, off+4)) + float64(AsObjectP(p2).PosVec.Y))
		a1, freeA1 := alloc.New(C.float4{})
		defer freeA1()
		a1.field_0 = C.float(AsObjectP(p2).PosVec.X)
		a1.field_4 = C.float(AsObjectP(p2).PosVec.Y)
		a1.field_8 = C.float(a3)
		a1.field_C = C.float(a4)
		if uint8(nox_xxx_traceRay_5374B0(a1)) != 0 {
			cs, freeCs := alloc.CString("Meteor")
			defer freeCs()
			v8 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cs)))
			if v8 != nil {
				p8 := unsafe.Pointer(v8)
				*(*uint32)(AsObjectP(p8).UpdateData) = *(*uint32)(v1)
				nox_xxx_createAt_4DAA50(v8, (*nox_object_t)(p2), C.float(a3), C.float(a4))
				AsObjectP(p8).Field5 = AsObjectP(p8).Field5 | 0x20
				nox_xxx_unitRaise_4E46F0(v8, 255.0)
				AsObjectP(p8).Field27 = math.Float32frombits(0xC1000000)
			}
		}
		AsObjectP(p2).Field34 = s.Frame() + uint32(nox_common_randomInt_415FA0(4, 8))
	}
}

//export nox_xxx_meteorExplode_53D6E0
func nox_xxx_meteorExplode_53D6E0(a6 C.int) {
	p6 := unsafe.Pointer(uintptr(uint32(a6)))
	if AsObjectP(p6).ZVal > 0.0 {
		return
	}
	v1 := AsObjectP(p6).UpdateData
	nox_xxx_aud_501960(87, (*C.nox_object_t)(p6), 0, 0)
	nox_xxx_sMakeScorch_537AF0((*C.float)(unsafe.Pointer(&AsObjectP(p6).PosVec.X)), 2)
	nox_xxx_earthquakeSend_4D9110((*C.float)(unsafe.Pointer(&AsObjectP(p6).PosVec.X)), 10)
	cs, freeCs := alloc.CString("MeteorExplode")
	defer freeCs()
	if v3 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cs))); v3 != nil {
		nox_xxx_createAt_4DAA50(v3, nil, C.float(AsObjectP(p6).PosVec.X), C.float(AsObjectP(p6).PosVec.Y))
	}
	v4 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p6))
	dmg := int(int32(*(*uint32)(v1)))
	nox_xxx_mapDamageUnitsAround_4E25B0((*C.float)(unsafe.Pointer(&AsObjectP(p6).PosVec.X)), 80.0, 30.0, dmg, 7, v4, nil)
	px := AsObjectP(p6).PosVec.X
	py := AsObjectP(p6).PosVec.Y
	a1, freeA1 := alloc.New(C.int4{})
	defer freeA1()
	a1.field_0 = C.int(int32(px-80.0) / 23)
	a1.field_4 = C.int(int32(py-80.0) / 23)
	a1.field_8 = C.int(int32(px+80.0) / 23)
	a1.field_C = C.int(int32(py+80.0) / 23)
	nox_xxx_mapDamageToWalls_534FC0(a1, unsafe.Pointer(&AsObjectP(p6).PosVec), 80.0, dmg, 7, p6)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p6))
}

//export nox_xxx_updateArachnaphobia_53DA60
func nox_xxx_updateArachnaphobia_53DA60(a1 *C.int) {
	p1 := unsafe.Pointer(a1)
	s := GetServer().S()
	v1 := s.Frame()
	if AsObjectP(p1).Field34 < v1 {
		v2 := int(memmap.Uint32(0x5D4594, 2488708))
		if v2 == 0 {
			v2 = s.Types.IndByID("SmallSpider")
			*memmap.PtrUint32(0x5D4594, 2488708) = uint32(v2)
		}
		if v3 := nox_xxx_newObjectWithTypeInd_4E3450(v2); v3 != nil {
			nox_xxx_createAt_4DAA50(v3, (*nox_object_t)(unsafe.Pointer(AsObjectP(p1).ObjOwner)), C.float(AsObjectP(p1).PosVec.X), C.float(AsObjectP(p1).PosVec.Y))
		}
		AsObjectP(p1).Field34 = s.Frame() + uint32(nox_common_randomInt_415FA0(1, 5))
		v1 = s.Frame()
	}
	if v1-AsObjectP(p1).Field32 > 3*s.TickRate() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export nox_xxx_updateChakramInMotion_53DCC0
func nox_xxx_updateChakramInMotion_53DCC0(a1 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	v2 := AsObjectP(p1).UpdateData
	v3 := uintptr(uint32(nox_xxx_inventoryGetFirst_4E7980(a1)))
	if v3 == 0 || uint8(AsObjectP(unsafe.Pointer(v3)).ObjFlags)&0x20 != 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		return
	}
	if v4 := (*chakramUpdateData)(v2).LastHit; v4 != nil && uint8(v4.ObjFlags)&0x20 != 0 {
		(*chakramUpdateData)(v2).LastHit = nil
	}
	v5 := uintptr(unsafe.Pointer(AsObjectP(p1).ObjOwner))
	if v5 == 0 || uint8(AsObjectP(unsafe.Pointer(v5)).ObjFlags)&0x20 != 0 {
		(*chakramUpdateData)(v2).State = 1
		(*chakramUpdateData)(v2).Target = nil
	} else {
		(*chakramUpdateData)(v2).HomePos.X = math.Float32frombits(math.Float32bits(AsObjectP(unsafe.Pointer(v5)).PosVec.X))
		(*chakramUpdateData)(v2).HomePos.Y = math.Float32frombits(math.Float32bits(AsObjectP(unsafe.Pointer(v5)).PosVec.Y))
		skipSteer := false
		if nox_xxx_mapCheck_537110((*nox_object_t)(p1), (*nox_object_t)(unsafe.Pointer(AsObjectP(p1).ObjOwner))) == 0 {
			(*chakramUpdateData)(v2).Target = nil
		} else if (*chakramUpdateData)(v2).State == 0 {
			(*chakramUpdateData)(v2).Target = AsObjectP(p1).ObjOwner
		} else {
			skipSteer = true
		}
		if !skipSteer && (*chakramUpdateData)(v2).State == 0 {
			if v6 := (*chakramUpdateData)(v2).Target; v6 != nil && uint32(v6.ObjFlags)&0x8020 != 0 {
				(*chakramUpdateData)(v2).Target = nil
				(*chakramUpdateData)(v2).State = 1
			} else {
				v8 := float64((*chakramUpdateData)(v2).HomePos.X) - float64(AsObjectP(p1).PosVec.X)
				v9 := float64((*chakramUpdateData)(v2).HomePos.Y) - float64(AsObjectP(p1).PosVec.Y)
				v11 := float32(v9)
				eps := math.Float64frombits(uint64(C.qword_581450_10176))
				v10 := float32(math.Sqrt(v9*float64(v11)+v8*v8) + eps)
				spd := float64(AsObjectP(p1).SpeedCur)
				AsObjectP(p1).VelVec.X = float32(v8 * spd / float64(v10))
				AsObjectP(p1).VelVec.Y = float32(float64(v11) * spd / float64(v10))
			}
		}
	}
	if s.Frame()-AsObjectP(p1).Field32 > 5*s.TickRate() {
		(*chakramUpdateData)(v2).State = 1
		(*chakramUpdateData)(v2).Target = nil
	}
}

//export nox_xxx_updateGameBall_53DF40
func nox_xxx_updateGameBall_53DF40(a3 C.int) {
	p3 := unsafe.Pointer(uintptr(uint32(a3)))
	s := GetServer().S()
	v1 := AsObjectP(p3).UpdateData
	gb := (*gameBallUpdate335)(v1)
	AsObjectP(p3).Float28 = math.Float32frombits(1008981770)
	if u0 := uintptr(gb.Owner); u0 != 0 && uint8(AsObjectP(unsafe.Pointer(u0)).ObjFlags)&0x20 != 0 {
		sub_4EB9B0(a3, 0)
		nox_xxx_netChangeTeamMb_419570(unsafe.Pointer(&AsObjectP(p3).TeamVal), C.int(AsObjectP(p3).NetCode))
		sub_4E8290(1, 0)
	}
	lastTicks := gb.LastTicks
	if uint64(nox_platform_get_ticks())-lastTicks > 20000 {
		sub_417F50(a3)
		return
	}
	v3 := uint32(uintptr(unsafe.Pointer(AsObjectP(p3).ObjOwner)))
	if v3 != 0 {
		if v3 != gb.Owner || s.Frame()-gb.HoldStart <= gb.HoldDuration {
			AsObjectP(p3).ObjFlags = object.Flags(uint32(AsObjectP(p3).ObjFlags) | 0x40)
			gb.LastTicks = uint64(nox_platform_get_ticks())
			v5 := unsafe.Pointer(AsObjectP(p3).ObjOwner)
			if uint32(AsObjectP(v5).ObjFlags)&0x8020 != 0 {
				nox_xxx_unitClearOwner_4EC300((*nox_object_t)(p3))
				sub_4EB9B0(a3, 0)
				nox_xxx_netChangeTeamMb_419570(unsafe.Pointer(&AsObjectP(p3).TeamVal), C.int(AsObjectP(p3).NetCode))
				sub_4E8290(1, 0)
			} else {
				v7 := float64(AsObjectP(v5).Shape.Circle.R) + float64(AsObjectP(p3).Shape.Circle.R) + 10.0
				off := uintptr(194136 + 8*int32(int16(uint16(AsObjectP(v5).Direction1))))
				v11, freeV11 := alloc.New(C.float4{})
				defer freeV11()
				v11.field_0 = C.float(AsObjectP(v5).PosVec.X)
				v11.field_4 = C.float(AsObjectP(v5).PosVec.Y)
				v11.field_8 = C.float(v7*float64(memmap.Float32(0x587000, off)) + float64(AsObjectP(v5).PosVec.X))
				v11.field_C = C.float(v7*float64(memmap.Float32(0x587000, off+4)) + float64(AsObjectP(v5).PosVec.Y))
				if C.nox_xxx_mapTraceRay_535250(v11, nil, nil, 5) != 0 {
					nox_xxx_unitMove_4E7010((*nox_object_t)(p3), (*C.float2)(unsafe.Pointer(&v11.field_8)))
				}
			}
		} else {
			AsObjectP(p3).ObjFlags = object.Flags(uint32(AsObjectP(p3).ObjFlags) & 0xFFFFFFBF)
			AsObjectP(p3).Obj130 = nil
			v4 := int32(int16(uint16(AsObjectP(p3).ObjOwner.Direction1))) + int32(nox_common_randomInt_415FA0(-32, 32))
			if v4 < 0 {
				v4 += int32((uint32(255-v4) >> 8) << 8)
			}
			if v4 >= 256 {
				v4 += -256 * int32(uint32(v4)>>8)
			}
			off := uintptr(194136 + 8*v4)
			v11, freeV11 := alloc.New(C.float4{})
			defer freeV11()
			v11.field_0 = C.float(AsObjectP(p3).PosVec.X - memmap.Float32(0x587000, off)*20.0)
			v11.field_4 = C.float(AsObjectP(p3).PosVec.Y - memmap.Float32(0x587000, off+4)*20.0)
			nox_xxx_objectApplyForce_52DF80(&v11.field_0, (*nox_object_t)(p3), 30.0)
			nox_xxx_unitClearOwner_4EC300((*nox_object_t)(p3))
			sub_4E8290(1, 0)
			nox_xxx_aud_501960(926, (*C.nox_object_t)(p3), 0, 0)
		}
	} else {
		v8 := float64(AsObjectP(p3).VelVec.Y)
		v9 := float64(AsObjectP(p3).VelVec.X)
		AsObjectP(p3).ObjFlags = object.Flags(uint32(AsObjectP(p3).ObjFlags) &^ uint32(0x40))
		if float64(gb.ResetVelocity) > math.Sqrt(v9*v9+v8*v8) {
			gb.Owner = 0
		}
	}
}
