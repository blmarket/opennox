package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_firewalkTick_52ED40
func nox_xxx_firewalkTick_52ED40(raw *C.float) C.int {
	p := unsafe.Pointer(raw)
	dst := unsafe.Pointer(asDurSpell(p).Target48)
	if dst == nil || uint32(AsObjectP(dst).ObjFlags)&0x8020 != 0 {
		return 1
	}
	const base = 2487888
	if memmap.Uint32(0x5D4594, base) == 0 {
		for i, name := range []string{"SmallFlame", "MediumFlame", "Flame"} {
			*memmap.PtrUint32(0x5D4594, base+uintptr(4*i)) = uint32(GetServer().S().Types.IndByID(name))
		}
	}
	ds := (*server.DurSpell)(p)
	last := (*types.Pointf)(unsafe.Pointer(&ds.Field72))
	prev := (*types.Pointf)(unsafe.Pointer(&ds.Field80))
	pos := AsObjectP(dst).PosVec
	if asDurSpell(p).Frame60 == asDurSpell(p).Frame64 {
		*last, *prev = pos, pos
		asDurSpell(p).Frame64 = asDurSpell(p).Frame64 + 1
		return 0
	}
	delta := pos.Sub(*last)
	if math.Hypot(float64(delta.X), float64(delta.Y))-float64(AsObjectP(dst).Shape.Circle.R) <= 15 {
		return 0
	}
	maxSize := 0
	switch level := int32(asDurSpell(p).Level); {
	case level >= 4:
		maxSize = 2
	case level >= 2:
		maxSize = 1
	}
	at := *last
	for i := 0; i < 2; i++ {
		index := nox_common_randomInt_415FA0(0, maxSize)
		id := memmap.Uint32(0x5D4594, base+uintptr(index*4))
		if flame := nox_xxx_newObjectWithTypeInd_4E3450(int(id)); flame != nil {
			nox_xxx_createAt_4DAA50(flame, nil, C.float(at.X), C.float(at.Y))
			nox_xxx_audCreate_501A30(46, (*C.float2)(unsafe.Pointer(&at)), 0, 0)
			nox_xxx_unitSetDecayTime_511660(flame, C.int(25*gameFPS()))
		}
		// The original trail only interpolates diagonal steps.
		if d := at.Sub(*prev); d.X != 0 && d.Y != 0 {
			at.X -= d.X * 0.5
			at.Y -= d.Y * 0.5
		}
	}
	*prev, *last = *last, pos
	return 0
}

//export sub_52EF30
func sub_52EF30(id C.int) C.int {
	type staffFlagsUse372 struct {
		_     [96]byte
		Flags uint8
	}
	p := intPtr(id)
	src := unsafe.Pointer(asDurSpell(p).Caster16)
	if asDurSpell(p).Flag20 != 0 {
		src = unsafe.Pointer(asDurSpell(p).Obj24)
	} else if uint8(AsObjectP(src).ObjClass)&4 != 0 {
		if item := u32Ptr(asPlayerUpdate(AsObjectP(src).UpdateData).Field26); item != nil && uint32(AsObjectP(item).ObjSubClass)&0x200000 != 0 && (*staffFlagsUse372)(AsObjectP(item).UseData.Ptr).Flags&4 != 0 {
			asDurSpell(p).Flags88 |= 2
		}
	}
	asDurSpell(p).Field72 = int32(uint32(asDurSpell(p).Field72)&0xffff0000 | uint32(uint16(AsObjectP(src).Direction1)))
	pos := AsObjectP(src).PosVec
	if charge := GetServer().S().NewObjectByTypeID("ForceOfNatureCharge"); charge != nil {
		nox_xxx_createAt_4DAA50(asObjectC(charge), nil, C.float(pos.X), C.float(pos.Y))
		asDurSpell(p).Field76 = uintptr(uint32(uintptr(charge.CObj())))
	}
	return 0
}

func deathBallOffset(src unsafe.Pointer) float64 {
	shape := &AsObjectP(src).Shape
	switch shape.Kind {
	case server.ShapeKindCenter:
		return 4
	case server.ShapeKindCircle:
		return float64(shape.Circle.R) + 4
	case server.ShapeKindBox:
		return float64(max(shape.Box.W, shape.Box.H)) + 4
	default:
		return 24
	}
}

//export sub_52EFD0
func sub_52EFD0(id C.int) C.int {
	p := intPtr(id)
	src := unsafe.Pointer(asDurSpell(p).Caster16)
	caster := (*nox_object_t)(src)
	if src != nil && nox_xxx_testUnitBuffs_4FF350(caster, 8) != 0 {
		return 1
	}
	remaining := asDurSpell(p).Frame68 - gameFrame()
	if remaining == 7 && asDurSpell(p).Field76 != 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(u32Ptr(uint32(asDurSpell(p).Field76))))
		asDurSpell(p).Field76 = 0
	}
	trap := asDurSpell(p).Flag20
	if remaining != 1 {
		if trap == 0 && src != nil && uint8(AsObjectP(src).ObjClass)&4 != 0 {
			nox_xxx_playerSetState_4FA020(caster, 10)
		}
		return 0
	}
	s := GetServer().S()
	if ball := s.NewObjectByTypeID("DeathBall"); ball != nil {
		start := (*server.DurSpell)(p).Pos
		dir := uint16(asDurSpell(p).Field72)
		offset := 0.0
		if trap == 0 {
			start = AsObjectP(src).PosVec
			dir = uint16(AsObjectP(src).Direction1)
			offset = deathBallOffset(src)
		}
		vec := AsPointf(memmap.PtrOff(0x587000, uintptr(194136+8*int(int16(dir)))))
		end := types.Pointf{X: float32(float64(start.X) + float64(vec.X)*offset), Y: float32(float64(start.Y) + float64(vec.Y)*offset)}
		if !s.MapTraceRayAt(start, end, nil, nil, 5) {
			end = start
		}
		nox_xxx_createAt_4DAA50(asObjectC(ball), caster, C.float(end.X), C.float(end.Y))
		b := ball.CObj()
		if trap == 1 {
			AsObjectP(b).VelVec.X = 0
			AsObjectP(b).VelVec.Y = 0
		} else {
			AsObjectP(b).VelVec.X = vec.X * AsObjectP(b).SpeedCur
			AsObjectP(b).VelVec.Y = vec.Y * AsObjectP(b).SpeedCur
		}
		AsObjectP(b).Direction1 = server.Dir16(dir)
		AsObjectP(b).Direction2 = server.Dir16(dir)
		nox_xxx_aud_501960(38, caster, 0, 0)
	}
	return 1
}
