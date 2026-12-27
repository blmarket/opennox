package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_spellDrainMana_52E210
func nox_xxx_spellDrainMana_52E210(raw C.float) C.int {
	// The duration callback passes its pointer in the bits of the float argument.
	p := u32Ptr(math.Float32bits(float32(raw)))
	caster := C.int(uint32(uintptr(unsafe.Pointer(asDurSpell(p).Caster16))))
	unit := intPtr(caster)
	trap := asDurSpell(p).Flag20 != 0
	if caster == 0 && !trap || nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(unit), 8) != 0 {
		return 1
	}
	start := &asDurSpell(p).Pos
	if trap {
		center := unsafe.Pointer(start)
		if caster != 0 {
			center = unsafe.Pointer(&AsObjectP(unit).PosVec)
		}
		if target := sub_52E610((*C.int)(center), caster); target != 0 {
			nox_xxx_playerManaSub_4EEBF0(target, 50)
		}
		return 1
	}
	if uint8(AsObjectP(unit).ObjClass)&4 != 0 && uint16(nox_xxx_unitGetOldMana_4EEC80(caster)) >= uint16(nox_xxx_playerGetMaxMana_4EECB0(caster)) {
		return 1
	}
	if uint8(AsObjectP(unit).ObjClass)&2 != 0 && sub_4FEA70(caster, (*C.float2)(unsafe.Pointer(start))) != 0 {
		return 1
	}
	if sub_4E6BD0(caster) != 0 || math.Abs(float64(start.X-AsObjectP(unit).PosVec.X)) >= 5 || math.Abs(float64(start.Y-AsObjectP(unit).PosVec.Y)) >= 5 {
		return 1
	}
	target := sub_52E610((*C.int)(unsafe.Pointer(&AsObjectP(unit).PosVec)), caster)
	asDurSpell(p).Target48 = AsObjectP(intPtr(target))
	previous := unsafe.Pointer(uintptr(asDurSpell(p).Field36))
	if target == 0 {
		if previous != nil {
			nox_xxx_netStopRaySpell_4FEF90(p, (*nox_object_t)(previous))
		}
		return 1
	}
	rate := GetServer().S().Balance.FloatInd("ManaDrainCoeff", int(asDurSpell(p).Level)-1)
	total := float32(rate + float64(math.Float32frombits(uint32(asDurSpell(p).Field72))))
	amount := nox_float2int(C.float(total))
	asDurSpell(p).Field72 = int32(math.Float32bits(total - float32(amount)))
	if intPtr(target) != previous {
		if previous != nil {
			nox_xxx_netStopRaySpell_4FEF90(p, (*nox_object_t)(previous))
		}
		nox_xxx_netStartDurationRaySpell_4FF130(C.int(uintptr(p)))
	}
	if sub_52E450(caster, target, amount) != 0 && gameFrame()%(gameFPS()>>1) == 0 {
		nox_xxx_aud_501960(230, (*nox_object_t)(unit), 0, 0)
		nox_xxx_aud_501960(229, (*nox_object_t)(intPtr(target)), 0, 0)
	}
	asDurSpell(p).Field36 = uint32(uintptr(unsafe.Pointer(asDurSpell(p).Target48)))
	return 0
}

//export sub_52E450
func sub_52E450(caster, target, amount C.int) C.int {
	src, dst := intPtr(caster), intPtr(target)
	player := uint8(AsObjectP(src).ObjClass)&4 != 0
	if player && uint16(nox_xxx_unitGetOldMana_4EEC80(caster)) >= asPlayerUpdate(AsObjectP(src).UpdateData).ManaMax {
		return 0
	}
	quest := bool(nox_common_gameFlags_check_40A5C0(4096))
	class := uint32(AsObjectP(dst).ObjClass)
	data := AsObjectP(dst).UpdateData
	switch {
	case class&0x400000 != 0 && uint8(AsObjectP(dst).ObjSubClass)&0x18 != 0:
		if nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&AsObjectP(dst).TeamVal)))) != 0 &&
			nox_xxx_servCompareTeams_419150(C.int(uintptr(unsafe.Pointer(&AsObjectP(dst).TeamVal))), C.int(uintptr(unsafe.Pointer(&AsObjectP(src).TeamVal)))) == 0 {
			return 0
		}
		available := C.int(*(*int32)(data))
		amount = min(amount, available)
		if !quest {
			*(*uint32)(data) = uint32(available - amount)
			if amount != 0 {
				nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(dst))
			}
		}
	case class&2 != 0:
		if uint8(asMonsterUpdate(data).StatusFlags)&0x20 != 0 {
			amount = 1
		}
	case class&4 != 0:
		amount = min(amount, C.int(asPlayerUpdate(data).ManaCur))
		nox_xxx_playerManaSub_4EEBF0(target, amount)
	}
	if amount <= 0 {
		return 0
	}
	if quest && player {
		mult := &GetServer().S().Players.Mult
		switch uint8(AsPlayerP(unitPlayerInfo(src)).PlayerClass()) {
		case 0:
			amount = nox_float2int(C.float(float64(amount) * float64(mult.Warrior.Mana)))
		case 1:
			amount = nox_float2int(C.float(float64(amount) * float64(mult.Wizard.Mana)))
		case 2:
			amount = nox_float2int(C.float(float64(amount) * float64(mult.Conjurer.Mana)))
		}
	}
	nox_xxx_playerManaAdd_4EEB80((*nox_object_t)(src), C.short(amount))
	return 1
}

//export sub_52E660
func sub_52E660(candidate, caster C.int) {
	p := intPtr(candidate)
	if candidate == caster || sub_52E7C0(candidate) == 0 || uint32(AsObjectP(p).ObjFlags)&0x8020 != 0 {
		return
	}
	obj, src := (*nox_object_t)(p), (*nox_object_t)(intPtr(caster))
	class := uint32(AsObjectP(p).ObjClass)
	weight := 1.0
	if class&2 != 0 {
		if caster != 0 && nox_xxx_unitIsEnemyTo_5330C0(src, obj) == 0 || uint8(asMonsterUpdate(AsObjectP(p).UpdateData).StatusFlags)&0x20 == 0 {
			return
		}
	} else if class&0x400000 == 0 || uint8(AsObjectP(p).ObjSubClass)&0x18 == 0 {
		if class&4 == 0 || caster != 0 && nox_xxx_unitIsEnemyTo_5330C0(src, obj) == 0 || nox_xxx_unitsHaveSameTeam_4EC520(obj, src) != 0 || uint8(AsPlayerP(unitPlayerInfo(p)).Field3680)&1 != 0 {
			return
		}
		// Players compete at half their squared distance to the caster.
		weight = 0.5
	}
	center := AsPointf(memmap.PtrOff(0x5D4594, 2487836))
	pos := asObjectS(obj).Pos()
	dx, dy := float64(center.X-pos.X), float64(center.Y-pos.Y)
	dist := weight * (dx*dx + dy*dy)
	best := memmap.PtrFloat32(0x5D4594, 2487876)
	if dist < float64(*best) && GetServer().S().MapTraceRayAt(center, pos, nil, nil, 5) {
		*memmap.PtrUint32(0x5D4594, 2487828) = uint32(candidate)
		*best = float32(dist)
	}
}
