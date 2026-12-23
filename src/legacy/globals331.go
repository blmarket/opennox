package legacy

/*
#include "GAME4_2.h"
#include "GAME4_3.h"

extern uint32_t dword_5d4594_2488620;

static inline void g331_call_collide(int a1, int a2, float2* a3) {
	void (*fn)(int, int, float2*) = (void (*)(int, int, float2*))((nox_object_t*)(uintptr_t)a1)->func_collide;
	fn(a1, a2, a3);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_orderUnit_533900
func nox_xxx_orderUnit_533900(ownerp, creaturep *C.nox_object_t, orderType C.int) {
	if ownerp == nil {
		return
	}
	owner := uintptr(unsafe.Pointer(ownerp))
	if creaturep != nil {
		nox_xxx_enactUnitOrder_5339A0(C.int(owner), C.int(uintptr(unsafe.Pointer(creaturep))), orderType)
		return
	}
	if uint8(AsObjectP(unsafe.Pointer(owner)).ObjClass)&4 != 0 && (orderType == 4 || orderType == 3 || orderType == 5) {
		ud := AsObjectP(unsafe.Pointer(owner)).UpdateData
		pl := unsafe.Pointer(asPlayerUpdate(ud).Player)
		nox_xxx_orderUnitLocal_500C70(C.int(AsPlayerP(pl).PlayerInd), orderType)
	}
	for i := uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(owner)).Field129)); i != 0; i = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(i)).Field128)) {
		if uint8(AsObjectP(unsafe.Pointer(i)).ObjClass)&2 != 0 {
			if uint8(asMonsterUpdate(AsObjectP(unsafe.Pointer(i)).UpdateData).StatusFlags)&0x80 != 0 {
				nox_xxx_enactUnitOrder_5339A0(C.int(owner), C.int(i), orderType)
			}
		}
	}
}

//export nox_xxx_enactUnitOrder_5339A0
func nox_xxx_enactUnitOrder_5339A0(source, unit, orderId C.int) {
	pu := unsafe.Pointer(uintptr(uint32(unit)))
	ps := unsafe.Pointer(uintptr(uint32(source)))
	v3 := AsObjectP(pu).UpdateData
	if source == 0 || uint8(AsObjectP(pu).ObjClass)&2 == 0 {
		return
	}
	if !((nox_xxx_unitIsZombie_534A40(unit) != 0 && orderId == 0) || uint32(AsObjectP(pu).ObjFlags)&0x8000 == 0) {
		return
	}
	if asMonsterUpdate(v3).MonsterDef == nil {
		v5 := nox_xxx_monsterDefByTT_517560(C.int(AsObjectP(pu).TypeInd))
		asMonsterUpdate(v3).MonsterDef = asMonsterDef(unsafe.Pointer(v5))
		if v5 == nil {
			return
		}
	}
	switch orderId {
	case 0:
		if uint32(uintptr(unsafe.Pointer(AsObjectP(pu).ObjOwner))) == uint32(source) {
			nox_xxx_banishUnit_5017F0(unit)
		}
	case 1:
		if uint8(AsObjectP(ps).ObjClass)&4 != 0 {
			nox_xxx_playerObserveMonster_4DDE80((*nox_object_t)(ps), (*nox_object_t)(pu))
		}
	case 2:
		if uint8(AsObjectP(ps).ObjClass)&4 != 0 {
			cs, freeCs := alloc.CString("MonUtil.c:idle")
			defer freeCs()
			C.nox_xxx_monsterCmdSend_528BD0(unit, source, (*C.char)(unsafe.Pointer(cs)), 0)
		}
		if sfx := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(pu)); sfx != nil {
			nox_xxx_aud_501960(int32((*monsterSoundSet)(sfx).recognize_sound), (*C.nox_object_t)(pu), 0, 0)
		}
		asMonsterUpdate(v3).Aggression = math.Float32frombits(1056964608)
		asMonsterUpdate(v3).StatusFlags = object.MonsterStatus(uint32(asMonsterUpdate(v3).StatusFlags) &^ uint32(0x40))
		nox_xxx_monsterClearActionStack_50A3A0((*nox_object_t)(pu))
		g330PushAction(unit, 0)
	case 3:
		if nox_xxx_monsterIsMoveing_534320(unit) != 0 {
			if uint8(AsObjectP(ps).ObjClass)&4 != 0 {
				cs, freeCs := alloc.CString("MonUtil.c:guarding")
				defer freeCs()
				C.nox_xxx_monsterCmdSend_528BD0(unit, source, (*C.char)(unsafe.Pointer(cs)), 0)
			}
			if sfx := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(pu)); sfx != nil {
				nox_xxx_aud_501960(int32((*monsterSoundSet)(sfx).recognize_sound), (*C.nox_object_t)(pu), 0, 0)
			}
			asMonsterUpdate(v3).Aggression = math.Float32frombits(1056964608)
			if nox_xxx_monsterCanShoot_534280(unit) != 0 {
				asMonsterUpdate(v3).StatusFlags = object.MonsterStatus(uint32(asMonsterUpdate(v3).StatusFlags) | 0x40)
			}
			asMonsterUpdate(v3).SightRange = math.Float32frombits(1132068864)
			nox_xxx_monsterClearActionStack_50A3A0((*nox_object_t)(pu))
			if v10 := g330PushAction(unit, 4); v10 != nil {
				(*server.AIStackItem)(v10).Args[0] = uintptr(math.Float32bits(AsObjectP(pu).PosVec.X))
				(*server.AIStackItem)(v10).Args[1] = uintptr(math.Float32bits(AsObjectP(pu).PosVec.Y))
				(*server.AIStackItem)(v10).Args[2] = uintptr(uint32(int32(int16(uint16(AsObjectP(pu).Direction1)))))
			}
		}
	case 4:
		v11 := AsObjectP(pu).UpdateData
		if nox_xxx_monsterIsMoveing_534320(unit) != 0 {
			if uint8(AsObjectP(ps).ObjClass)&4 != 0 {
				cs, freeCs := alloc.CString("MonUtil.c:escorting")
				defer freeCs()
				C.nox_xxx_monsterCmdSend_528BD0(unit, source, (*C.char)(unsafe.Pointer(cs)), 0)
			}
			if sfx := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(pu)); sfx != nil {
				nox_xxx_aud_501960(int32((*monsterSoundSet)(sfx).recognize_sound), (*C.nox_object_t)(pu), 0, 0)
			}
			asMonsterUpdate(v11).Aggression = math.Float32frombits(1062501089)
			asMonsterUpdate(v11).StatusFlags = object.MonsterStatus(uint32(asMonsterUpdate(v11).StatusFlags) &^ uint32(0x40))
			nox_xxx_monsterClearActionStack_50A3A0((*nox_object_t)(pu))
			if v14 := g330PushAction(unit, 3); v14 != nil {
				(*server.AIStackItem)(v14).Args[0] = uintptr(math.Float32bits(AsObjectP(ps).PosVec.X))
				(*server.AIStackItem)(v14).Args[1] = uintptr(math.Float32bits(AsObjectP(ps).PosVec.Y))
				(*server.AIStackItem)(v14).Args[2] = uintptr(uint32(source))
			}
		}
	case 5:
		if nox_xxx_monsterIsMoveing_534320(unit) != 0 {
			if sfx := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(pu)); sfx != nil {
				nox_xxx_aud_501960(int32((*monsterSoundSet)(sfx).recognize_sound), (*C.nox_object_t)(pu), 0, 0)
			}
			if uint8(AsObjectP(ps).ObjClass)&4 != 0 {
				cs, freeCs := alloc.CString("MonUtil.c:Hunting")
				defer freeCs()
				C.nox_xxx_monsterCmdSend_528BD0(unit, source, (*C.char)(unsafe.Pointer(cs)), 0)
			}
			asMonsterUpdate(v3).Aggression = math.Float32frombits(1062501089)
			asMonsterUpdate(v3).StatusFlags = object.MonsterStatus(uint32(asMonsterUpdate(v3).StatusFlags) &^ uint32(0x40))
			nox_xxx_monsterClearActionStack_50A3A0((*nox_object_t)(pu))
			g330PushAction(unit, 5)
		}
	}
}

//export nox_xxx_mobCalcDir_533CC0
func nox_xxx_mobCalcDir_533CC0(a1 C.int, a2 *C.float) {
	if a1 == 0 {
		return
	}
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := (*C.float2)(unsafe.Pointer(a2))
	v2, freeV2 := alloc.New(C.float2{})
	defer freeV2()
	v2.field_0 = C.float(float32(p2.field_0) - AsObjectP(p1).PosVec.X)
	v2.field_4 = C.float(float32(p2.field_4) - AsObjectP(p1).PosVec.Y)
	AsObjectP(p1).Direction2 = server.Dir16(uint16(nox_xxx_math_509ED0(v2)))
}

//export sub_533EB0
func sub_533EB0(a1, a2 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	a3, freeA3 := alloc.New(C.float2{})
	defer freeA3()
	a3.field_0 = C.float(AsObjectP(p1).PrevPos.X)
	a3.field_4 = C.float(AsObjectP(p1).PrevPos.Y)
	if sub_54E6F0(a2, a1) == 0 {
		return
	}
	dir := int32(int16(uint16(AsObjectP(p2).Direction1)))
	if nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), C.int(dir), a3)&1 == 0 {
		return
	}
	off := uintptr(194136 + 8*dir)
	vx := float64(memmap.Float32(0x587000, off))
	vy := float64(memmap.Float32(0x587000, off+4))
	v5 := float64(AsObjectP(p1).VelVec.X) * vx
	v6 := float64(AsObjectP(p1).VelVec.Y) * vy
	if v5+v6 >= 0.0 {
		return
	}
	v10 := AsObjectP(p1).PosVec.X - AsObjectP(p2).PosVec.X
	v11 := AsObjectP(p1).PosVec.Y - AsObjectP(p2).PosVec.Y
	v8 := vx*float64(v11) + -vy*float64(v10)
	if v8 < 0.0 {
		v8 = -v8
	}
	if v8 >= 20.0 {
		return
	}
	velX := float64(AsObjectP(p1).VelVec.X)
	velY := float64(AsObjectP(p1).VelVec.Y)
	v9 := math.Sqrt(velX*velX + velY*velY)
	v13 := float32(velX / v9)
	v14 := float32(math.Sqrt(float64(v11)*float64(v11) + float64(v10)*float64(v10)))
	if velY/v9*float64(-(v11/v14))+float64(v13)*float64(-(v10/v14)) <= 0.69999999 {
		return
	}
	if C.nox_xxx_unitCanInteractWith_5370E0((*C.nox_object_t)(p2), (*C.nox_object_t)(p1), 0) != 0 {
		if float64(v14) < float64(memmap.Float32(0x5D4594, 2487988)) {
			*memmap.PtrUint32(0x5D4594, 2487956) = uint32(a1)
			*memmap.PtrFloat32(0x5D4594, 2487988) = v14
		}
	}
}

//export sub_537770
func sub_537770(a1p *C.nox_object_t) {
	a1 := uintptr(unsafe.Pointer(a1p))
	p1 := unsafe.Pointer(a1)
	s := GetServer().S()
	if memmap.Uint32(0x5D4594, 2488624) == 0 {
		*memmap.PtrUint32(0x5D4594, 2488624) = uint32(s.Types.IndByID("SmallFist"))
		*memmap.PtrUint32(0x5D4594, 2488628) = uint32(s.Types.IndByID("MediumFist"))
		*memmap.PtrUint32(0x5D4594, 2488632) = uint32(s.Types.IndByID("LargeFist"))
	}
	if uint8(AsObjectP(p1).ObjFlags)&0x60 != 0 {
		return
	}
	C.dword_5d4594_2488620 = 0
	v3, freeV3 := alloc.New(C.int(0))
	defer freeV3()
	v4, freeV4 := alloc.New(C.float2{})
	defer freeV4()
	if uint8(nox_xxx_projectileTraceHit_537850(C.int(a1), v3, v4)) == 0 {
		return
	}
	hit := uint32(*v3)
	if hit != 0 {
		tid := uint32(AsObjectP(unsafe.Pointer(uintptr(hit))).TypeInd)
		if tid == memmap.Uint32(0x5D4594, 2488624) || tid == memmap.Uint32(0x5D4594, 2488628) || tid == memmap.Uint32(0x5D4594, 2488632) {
			return
		}
	}
	C.g331_call_collide(C.int(a1), C.int(hit), v4)
	C.dword_5d4594_2488620 = 0
	if hit != 0 {
		v4.field_0 = -v4.field_0
		v4.field_4 = -v4.field_4
		C.g331_call_collide(C.int(hit), C.int(a1), v4)
	}
}

//export nox_xxx_projectileTraceHit_537850
func nox_xxx_projectileTraceHit_537850(a1 C.int, a2 *C.int, a3 *C.float2) C.char {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	var v4 uint32
	var v27x, v27y float32

	dx := AsObjectP(p1).NewPos.X - AsObjectP(p1).PosVec.X
	dy := AsObjectP(p1).NewPos.Y - AsObjectP(p1).PosVec.Y
	v6 := float64(dy)*float64(dy) + float64(dx)*float64(dx)

	v28, freeV28 := alloc.New(C.float2{})
	defer freeV28()
	v29, freeV29 := alloc.New(C.float2{})
	defer freeV29()

	if v6 <= 36.0 {
		v29.field_0 = C.float(AsObjectP(p1).PosVec.X)
		v29.field_4 = C.float(AsObjectP(p1).PosVec.Y)
		v28.field_0 = C.float(AsObjectP(p1).NewPos.X)
		v28.field_4 = C.float(AsObjectP(p1).NewPos.Y)
		if v9 := uint32(sub_54E810(a1, v28, C.int(uintptr(unsafe.Pointer(v29))))); v9 != 0 {
			v4 = v9
			v27x = float32(v29.field_0) - AsObjectP(unsafe.Pointer(uintptr(v9))).PosVec.X
			v27y = float32(v29.field_4) - AsObjectP(unsafe.Pointer(uintptr(v9))).PosVec.Y
		}
	} else {
		v15 := int(math.Sqrt(v6*0.027777778)) + 1
		v17 := float64(v15)
		v29.field_0 = C.float(AsObjectP(p1).PosVec.X)
		v29.field_4 = C.float(AsObjectP(p1).PosVec.Y)
		v28.field_0 = v29.field_0
		v28.field_4 = v29.field_4
		stepX := float32(float64(dx) / v17)
		stepY := float32(float64(dy) / v17)
		for v18 := 0; v18 < v15; v18++ {
			v28.field_0 = C.float(float32(v28.field_0) + stepX)
			v28.field_4 = C.float(float32(v28.field_4) + stepY)
			if v9 := uint32(sub_54E810(a1, v28, C.int(uintptr(unsafe.Pointer(v29))))); v9 != 0 {
				v4 = v9
				v27x = float32(v29.field_0) - AsObjectP(unsafe.Pointer(uintptr(v9))).PosVec.X
				v27y = float32(v29.field_4) - AsObjectP(unsafe.Pointer(uintptr(v9))).PosVec.Y
				break
			}
			v29.field_0 = v28.field_0
			v29.field_4 = v28.field_4
		}
	}

	a1a, freeA1a := alloc.New(C.float4{})
	defer freeA1a()
	a2a, freeA2a := alloc.New(C.float2{})
	defer freeA2a()
	a3a, freeA3a := alloc.New(C.int2{})
	defer freeA3a()
	v31, freeV31 := alloc.New(C.float2{})
	defer freeV31()

	a1a.field_0 = C.float(AsObjectP(p1).PosVec.X)
	a1a.field_4 = C.float(AsObjectP(p1).PosVec.Y)
	a1a.field_8 = C.float(AsObjectP(p1).NewPos.X)
	a1a.field_C = C.float(AsObjectP(p1).NewPos.Y)

	v13 := false
	if C.nox_xxx_mapTraceRay_535250(a1a, a2a, a3a, 5) == 0 {
		*memmap.PtrInt32(0x5D4594, 2488612) = int32(a3a.field_0)
		*memmap.PtrInt32(0x5D4594, 2488616) = int32(a3a.field_4)
		a1a.field_8 = a2a.field_0
		a1a.field_C = a2a.field_4
		C.dword_5d4594_2488620 = 1
		v13 = sub_57CDB0(a3a, &a1a.field_0, v31) != 0
		AsObjectP(p1).NewPos.X = math.Float32frombits(math.Float32bits(AsObjectP(p1).PosVec.X))
		AsObjectP(p1).NewPos.Y = math.Float32frombits(math.Float32bits(AsObjectP(p1).PosVec.Y))
	}

	if v4 != 0 {
		if !v13 {
			a3.field_0 = C.float(v27x)
			a3.field_4 = C.float(v27y)
			*a2 = C.int(v4)
			return 1
		}
		v19 := float64(AsObjectP(p1).PosVec.X) - float64(AsObjectP(unsafe.Pointer(uintptr(v4))).PosVec.X)
		v20 := float64(AsObjectP(p1).PosVec.Y) - float64(AsObjectP(unsafe.Pointer(uintptr(v4))).PosVec.Y)
		v21 := v20*v20 + v19*v19
		v22 := float64(AsObjectP(p1).PosVec.X) - float64(a2a.field_0)
		v23 := float64(AsObjectP(p1).PosVec.Y) - float64(a2a.field_4)
		if v21 < v23*v23+v22*v22 {
			a3.field_0 = C.float(v27x)
			a3.field_4 = C.float(v27y)
			*a2 = C.int(v4)
			return 1
		}
		a3.field_0 = v31.field_0
		a3.field_4 = v31.field_4
		*a2 = 0
		return 1
	}
	if v13 {
		a3.field_0 = v31.field_0
		a3.field_4 = v31.field_4
		*a2 = 0
		return 1
	}
	return 0
}

//export nox_xxx_sMakeScorch_537AF0
func nox_xxx_sMakeScorch_537AF0(a1 *C.float, a2 C.int) {
	if memmap.Uint32(0x5D4594, 2488636) == 0 {
		nox_xxx_scorchInit_537BD0()
	}
	var tid int
	switch a2 {
	case 0:
		tid = int(memmap.Uint32(0x587000, uintptr(276828+8*nox_common_randomInt_415FA0(0, 0))))
	case 1:
		tid = int(memmap.Uint32(0x587000, uintptr(276836+8*nox_common_randomInt_415FA0(0, 0))))
	case 2:
		tid = int(memmap.Uint32(0x587000, uintptr(276844+8*nox_common_randomInt_415FA0(0, 0))))
	default:
		return
	}
	v3 := nox_xxx_newObjectWithTypeInd_4E3450(tid)
	if v3 != nil {
		p1 := (*C.float2)(unsafe.Pointer(a1))
		nox_xxx_createAt_4DAA50(v3, nil, p1.field_0, p1.field_4)
		var v4 int
		if noxflags.HasGame(noxflags.GameFlag(4096)) {
			v4 = nox_common_randomInt_415FA0(5, 8)
		} else {
			v4 = nox_common_randomInt_415FA0(10, 20)
		}
		nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(unsafe.Pointer(v3)), C.int(int(GetServer().S().TickRate())*v4))
	}
}
