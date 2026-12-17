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
	dst := ldPtr(p, 48)
	if dst == nil || ldU32(dst, 16)&0x8020 != 0 {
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
	if ldU32(p, 60) == ldU32(p, 64) {
		*last, *prev = pos, pos
		stU32(p, 64, ldU32(p, 64)+1)
		return 0
	}
	delta := pos.Sub(*last)
	if math.Hypot(float64(delta.X), float64(delta.Y))-float64(ldF32(dst, 176)) <= 15 {
		return 0
	}
	maxSize := 0
	switch level := ldI32(p, 8); {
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
	p := intPtr(id)
	src := ldPtr(p, 16)
	if ldU32(p, 20) != 0 {
		src = ldPtr(p, 24)
	} else if ldU8(src, 8)&4 != 0 {
		if item := ldPtr(ldPtr(src, 748), 104); item != nil && ldU32(item, 12)&0x200000 != 0 && ldU8(ldPtr(item, 736), 96)&4 != 0 {
			stU8(p, 88, ldU8(p, 88)|2)
		}
	}
	stU16(p, 72, ldU16(src, 124))
	pos := AsObjectP(src).PosVec
	if charge := GetServer().S().NewObjectByTypeID("ForceOfNatureCharge"); charge != nil {
		nox_xxx_createAt_4DAA50(asObjectC(charge), nil, C.float(pos.X), C.float(pos.Y))
		stU32(p, 76, uint32(uintptr(charge.CObj())))
	}
	return 0
}

func deathBallOffset(src unsafe.Pointer) float64 {
	switch ldU32(src, 172) {
	case 1:
		return 4
	case 2:
		return float64(ldF32(src, 176)) + 4
	case 3:
		return float64(max(ldF32(src, 184), ldF32(src, 188))) + 4
	default:
		return 24
	}
}

//export sub_52EFD0
func sub_52EFD0(id C.int) C.int {
	p := intPtr(id)
	src := ldPtr(p, 16)
	caster := (*nox_object_t)(src)
	if src != nil && nox_xxx_testUnitBuffs_4FF350(caster, 8) != 0 {
		return 1
	}
	remaining := ldU32(p, 68) - gameFrame()
	if remaining == 7 && ldPtr(p, 76) != nil {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(ldPtr(p, 76)))
		stU32(p, 76, 0)
	}
	trap := ldU32(p, 20)
	if remaining != 1 {
		if trap == 0 && src != nil && ldU8(src, 8)&4 != 0 {
			nox_xxx_playerSetState_4FA020(caster, 10)
		}
		return 0
	}
	s := GetServer().S()
	if ball := s.NewObjectByTypeID("DeathBall"); ball != nil {
		start := (*server.DurSpell)(p).Pos
		dir := ldU16(p, 72)
		offset := 0.0
		if trap == 0 {
			start = AsObjectP(src).PosVec
			dir = ldU16(src, 124)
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
			stF32(b, 80, 0)
			stF32(b, 84, 0)
		} else {
			stF32(b, 80, vec.X*ldF32(b, 544))
			stF32(b, 84, vec.Y*ldF32(b, 544))
		}
		stU16(b, 124, dir)
		stU16(b, 126, dir)
		nox_xxx_aud_501960(38, caster, 0, 0)
	}
	return 1
}
