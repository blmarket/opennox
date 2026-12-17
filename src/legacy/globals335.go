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

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type gameBallUpdate335 struct {
	Owner     uint32 // 0
	_         uint32 // 4
	LastTicks uint64 // 8
}

//export nox_xxx_updateBlackPowderBarrel_53C9A0
func nox_xxx_updateBlackPowderBarrel_53C9A0(a1 *C.float) {
	p1 := unsafe.Pointer(a1)
	s := GetServer().S()
	v2 := ldU32(p1, 34*4)
	v3 := ldU32(p1, 32*4)
	if v2 == v3 {
		stU32(p1, 34*4, s.Frame()+uint32(nox_common_randomInt_415FA0(1, 5)))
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
		v12.field_0 = C.float(ldF32(p1, 56))
		v12.field_4 = C.float(ldF32(p1, 60))
		for v6 := 0; v6 < 4; v6++ {
			v7 := nox_common_randomInt_415FA0(0, 1)
			v13 := float32(nox_common_randomFloat_416030(0.0, 15.0)) + 10.0
			v8 := nox_common_randomInt_415FA0(0, 255)
			off := uintptr(194136 + 8*v8)
			v12.field_8 = C.float(v13*memmap.Float32(0x587000, off) + ldF32(p1, 56))
			v12.field_C = C.float(v13*memmap.Float32(0x587000, off+4) + ldF32(p1, 60))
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
	if s.Frame()-ldU32(p2, 32*4) >= 5*s.TickRate() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p2))
		return
	}
	if ldU32(p2, 34*4) <= s.Frame() {
		v1 := unsafe.Pointer(uintptr(ldU32(p2, 187*4)))
		v2 := nox_common_randomInt_415FA0(0, 255)
		v3 := float64(nox_common_randomFloat_416030(4.0, 12.0))
		v4 := v3 * v3
		off := uintptr(194136 + 8*v2)
		a3 := float32(v4*float64(memmap.Float32(0x587000, off)) + float64(ldF32(p2, 56)))
		a4 := float32(v4*float64(memmap.Float32(0x587000, off+4)) + float64(ldF32(p2, 60)))
		a1, freeA1 := alloc.New(C.float4{})
		defer freeA1()
		a1.field_0 = C.float(ldF32(p2, 56))
		a1.field_4 = C.float(ldF32(p2, 60))
		a1.field_8 = C.float(a3)
		a1.field_C = C.float(a4)
		if uint8(nox_xxx_traceRay_5374B0(a1)) != 0 {
			cs, freeCs := alloc.CString("Meteor")
			defer freeCs()
			v8 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cs)))
			if v8 != nil {
				p8 := unsafe.Pointer(v8)
				stU32(unsafe.Pointer(uintptr(ldU32(p8, 187*4))), 0, ldU32(v1, 0))
				nox_xxx_createAt_4DAA50(v8, (*nox_object_t)(p2), C.float(a3), C.float(a4))
				stU32(p8, 20, ldU32(p8, 20)|0x20)
				nox_xxx_unitRaise_4E46F0(v8, 255.0)
				stU32(p8, 108, 0xC1000000)
			}
		}
		stU32(p2, 34*4, s.Frame()+uint32(nox_common_randomInt_415FA0(4, 8)))
	}
}

//export nox_xxx_meteorExplode_53D6E0
func nox_xxx_meteorExplode_53D6E0(a6 C.int) {
	p6 := unsafe.Pointer(uintptr(uint32(a6)))
	if ldF32(p6, 104) > 0.0 {
		return
	}
	v1 := unsafe.Pointer(uintptr(ldU32(p6, 748)))
	nox_xxx_aud_501960(87, (*C.nox_object_t)(p6), 0, 0)
	nox_xxx_sMakeScorch_537AF0((*C.float)(unsafe.Pointer(&AsObjectP(p6).PosVec.X)), 2)
	nox_xxx_earthquakeSend_4D9110((*C.float)(unsafe.Pointer(&AsObjectP(p6).PosVec.X)), 10)
	cs, freeCs := alloc.CString("MeteorExplode")
	defer freeCs()
	if v3 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cs))); v3 != nil {
		nox_xxx_createAt_4DAA50(v3, nil, C.float(ldF32(p6, 56)), C.float(ldF32(p6, 60)))
	}
	v4 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p6))
	dmg := int(int32(ldU32(v1, 0)))
	nox_xxx_mapDamageUnitsAround_4E25B0((*C.float)(unsafe.Pointer(&AsObjectP(p6).PosVec.X)), 80.0, 30.0, dmg, 7, v4, nil)
	px := ldF32(p6, 56)
	py := ldF32(p6, 60)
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
	if ldU32(p1, 34*4) < v1 {
		v2 := int(memmap.Uint32(0x5D4594, 2488708))
		if v2 == 0 {
			v2 = s.Types.IndByID("SmallSpider")
			*memmap.PtrUint32(0x5D4594, 2488708) = uint32(v2)
		}
		if v3 := nox_xxx_newObjectWithTypeInd_4E3450(v2); v3 != nil {
			nox_xxx_createAt_4DAA50(v3, (*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p1, 127*4)))), C.float(ldF32(p1, 56)), C.float(ldF32(p1, 60)))
		}
		stU32(p1, 34*4, s.Frame()+uint32(nox_common_randomInt_415FA0(1, 5)))
		v1 = s.Frame()
	}
	if v1-ldU32(p1, 32*4) > 3*s.TickRate() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export nox_xxx_updateChakramInMotion_53DCC0
func nox_xxx_updateChakramInMotion_53DCC0(a1 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	v2 := unsafe.Pointer(uintptr(ldU32(p1, 748)))
	v3 := uintptr(uint32(nox_xxx_inventoryGetFirst_4E7980(a1)))
	if v3 == 0 || ldU8(unsafe.Pointer(v3), 16)&0x20 != 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		return
	}
	if v4 := uintptr(ldU32(v2, 12)); v4 != 0 && ldU8(unsafe.Pointer(v4), 16)&0x20 != 0 {
		stU32(v2, 12, 0)
	}
	v5 := uintptr(ldU32(p1, 508))
	if v5 == 0 || ldU8(unsafe.Pointer(v5), 16)&0x20 != 0 {
		stU8(v2, 24, 1)
		stU32(v2, 8, 0)
	} else {
		stU32(v2, 16, ldU32(unsafe.Pointer(v5), 56))
		stU32(v2, 20, ldU32(unsafe.Pointer(v5), 60))
		skipSteer := false
		if nox_xxx_mapCheck_537110((*nox_object_t)(p1), (*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p1, 508))))) == 0 {
			stU32(v2, 8, 0)
		} else if ldU8(v2, 24) == 0 {
			stU32(v2, 8, ldU32(p1, 508))
		} else {
			skipSteer = true
		}
		if !skipSteer && ldU8(v2, 24) == 0 {
			if v6 := uintptr(ldU32(v2, 8)); v6 != 0 && ldU32(unsafe.Pointer(v6), 16)&0x8020 != 0 {
				stU32(v2, 8, 0)
				stU8(v2, 24, 1)
			} else {
				v8 := float64(ldF32(v2, 16)) - float64(ldF32(p1, 56))
				v9 := float64(ldF32(v2, 20)) - float64(ldF32(p1, 60))
				v11 := float32(v9)
				eps := math.Float64frombits(uint64(C.qword_581450_10176))
				v10 := float32(math.Sqrt(v9*float64(v11)+v8*v8) + eps)
				spd := float64(ldF32(p1, 544))
				stF32(p1, 80, float32(v8*spd/float64(v10)))
				stF32(p1, 84, float32(float64(v11)*spd/float64(v10)))
			}
		}
	}
	if s.Frame()-ldU32(p1, 128) > 5*s.TickRate() {
		stU8(v2, 24, 1)
		stU32(v2, 8, 0)
	}
}

//export nox_xxx_updateGameBall_53DF40
func nox_xxx_updateGameBall_53DF40(a3 C.int) {
	p3 := unsafe.Pointer(uintptr(uint32(a3)))
	s := GetServer().S()
	v1 := unsafe.Pointer(uintptr(ldU32(p3, 748)))
	stU32(p3, 112, 1008981770)
	if u0 := uintptr(ldU32(v1, 0)); u0 != 0 && ldU8(unsafe.Pointer(u0), 16)&0x20 != 0 {
		sub_4EB9B0(a3, 0)
		nox_xxx_netChangeTeamMb_419570(unsafe.Pointer(&AsObjectP(p3).TeamVal), C.int(ldU32(p3, 36)))
		sub_4E8290(1, 0)
	}
	gb := (*gameBallUpdate335)(v1)
	lastTicks := gb.LastTicks
	if uint64(nox_platform_get_ticks())-lastTicks > 20000 {
		sub_417F50(a3)
		return
	}
	v3 := ldU32(p3, 508)
	if v3 != 0 {
		if v3 != ldU32(v1, 0) || s.Frame()-ldU32(v1, 16) <= ldU32(v1, 20) {
			stU32(p3, 16, ldU32(p3, 16)|0x40)
			gb.LastTicks = uint64(nox_platform_get_ticks())
			v5 := unsafe.Pointer(uintptr(ldU32(p3, 508)))
			if ldU32(v5, 16)&0x8020 != 0 {
				nox_xxx_unitClearOwner_4EC300((*nox_object_t)(p3))
				sub_4EB9B0(a3, 0)
				nox_xxx_netChangeTeamMb_419570(unsafe.Pointer(&AsObjectP(p3).TeamVal), C.int(ldU32(p3, 36)))
				sub_4E8290(1, 0)
			} else {
				v7 := float64(ldF32(v5, 176)) + float64(ldF32(p3, 176)) + 10.0
				off := uintptr(194136 + 8*int32(int16(ldU16(v5, 124))))
				v11, freeV11 := alloc.New(C.float4{})
				defer freeV11()
				v11.field_0 = C.float(ldF32(v5, 56))
				v11.field_4 = C.float(ldF32(v5, 60))
				v11.field_8 = C.float(v7*float64(memmap.Float32(0x587000, off)) + float64(ldF32(v5, 56)))
				v11.field_C = C.float(v7*float64(memmap.Float32(0x587000, off+4)) + float64(ldF32(v5, 60)))
				if C.nox_xxx_mapTraceRay_535250(v11, nil, nil, 5) != 0 {
					nox_xxx_unitMove_4E7010((*nox_object_t)(p3), (*C.float2)(unsafe.Pointer(&v11.field_8)))
				}
			}
		} else {
			stU32(p3, 16, ldU32(p3, 16)&0xFFFFFFBF)
			stU32(p3, 520, 0)
			v4 := int32(int16(ldU16(unsafe.Pointer(uintptr(ldU32(p3, 508))), 124))) + int32(nox_common_randomInt_415FA0(-32, 32))
			if v4 < 0 {
				v4 += int32((uint32(255-v4) >> 8) << 8)
			}
			if v4 >= 256 {
				v4 += -256 * int32(uint32(v4)>>8)
			}
			off := uintptr(194136 + 8*v4)
			v11, freeV11 := alloc.New(C.float4{})
			defer freeV11()
			v11.field_0 = C.float(ldF32(p3, 56) - memmap.Float32(0x587000, off)*20.0)
			v11.field_4 = C.float(ldF32(p3, 60) - memmap.Float32(0x587000, off+4)*20.0)
			nox_xxx_objectApplyForce_52DF80(&v11.field_0, (*nox_object_t)(p3), 30.0)
			nox_xxx_unitClearOwner_4EC300((*nox_object_t)(p3))
			sub_4E8290(1, 0)
			nox_xxx_aud_501960(926, (*C.nox_object_t)(p3), 0, 0)
		}
	} else {
		v8 := float64(ldF32(p3, 84))
		v9 := float64(ldF32(p3, 80))
		stU32(p3, 16, ldU32(p3, 16)&^uint32(0x40))
		if float64(ldF32(v1, 24)) > math.Sqrt(v9*v9+v8*v8) {
			stU32(v1, 0, 0)
		}
	}
}
