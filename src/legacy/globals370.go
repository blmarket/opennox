package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_spellDrainMana_52E210
func nox_xxx_spellDrainMana_52E210(raw C.float) C.int {
	// The duration callback passes its pointer in the bits of the float argument.
	p := u32Ptr(math.Float32bits(float32(raw)))
	caster := C.int(ldU32(p, 16))
	unit := intPtr(caster)
	trap := ldU32(p, 20) != 0
	if caster == 0 && !trap || nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(unit), 8) != 0 {
		return 1
	}
	start := unsafe.Pointer(&(*server.DurSpell)(p).Pos)
	if trap {
		center := start
		if caster != 0 {
			center = unsafe.Pointer(&AsObjectP(unit).PosVec)
		}
		if target := sub_52E610((*C.int)(center), caster); target != 0 {
			nox_xxx_playerManaSub_4EEBF0(target, 50)
		}
		return 1
	}
	if ldU8(unit, 8)&4 != 0 && uint16(nox_xxx_unitGetOldMana_4EEC80(caster)) >= uint16(nox_xxx_playerGetMaxMana_4EECB0(caster)) {
		return 1
	}
	if ldU8(unit, 8)&2 != 0 && sub_4FEA70(caster, (*C.float2)(start)) != 0 {
		return 1
	}
	if sub_4E6BD0(caster) != 0 || math.Abs(float64(ldF32(start, 0)-ldF32(unit, 56))) >= 5 || math.Abs(float64(ldF32(start, 4)-ldF32(unit, 60))) >= 5 {
		return 1
	}
	target := sub_52E610((*C.int)(unsafe.Pointer(&AsObjectP(unit).PosVec)), caster)
	stU32(p, 48, uint32(target))
	previous := ldPtr(p, 36)
	if target == 0 {
		if previous != nil {
			nox_xxx_netStopRaySpell_4FEF90(p, (*nox_object_t)(previous))
		}
		return 1
	}
	rate := GetServer().S().Balance.FloatInd("ManaDrainCoeff", int(ldU32(p, 8))-1)
	total := float32(rate + float64(ldF32(p, 72)))
	amount := nox_float2int(C.float(total))
	stF32(p, 72, total-float32(amount))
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
	stU32(p, 36, ldU32(p, 48))
	return 0
}

//export sub_52E450
func sub_52E450(caster, target, amount C.int) C.int {
	src, dst := intPtr(caster), intPtr(target)
	player := ldU8(src, 8)&4 != 0
	if player && uint16(nox_xxx_unitGetOldMana_4EEC80(caster)) >= ldU16(ldPtr(src, 748), 8) {
		return 0
	}
	quest := bool(nox_common_gameFlags_check_40A5C0(4096))
	class := ldU32(dst, 8)
	data := ldPtr(dst, 748)
	switch {
	case class&0x400000 != 0 && ldU8(dst, 12)&0x18 != 0:
		if nox_xxx_servObjectHasTeam_419130(target+48) != 0 && nox_xxx_servCompareTeams_419150(target+48, caster+48) == 0 {
			return 0
		}
		available := C.int(ldI32(data, 0))
		amount = min(amount, available)
		if !quest {
			stU32(data, 0, uint32(available-amount))
			if amount != 0 {
				nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(dst))
			}
		}
	case class&2 != 0:
		if ldU8(data, 1440)&0x20 != 0 {
			amount = 1
		}
	case class&4 != 0:
		amount = min(amount, C.int(ldU16(data, 4)))
		nox_xxx_playerManaSub_4EEBF0(target, amount)
	}
	if amount <= 0 {
		return 0
	}
	if quest && player {
		mult := &GetServer().S().Players.Mult
		switch ldU8(unitPlayerInfo(src), 2251) {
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
	if candidate == caster || sub_52E7C0(candidate) == 0 || ldU32(p, 16)&0x8020 != 0 {
		return
	}
	obj, src := (*nox_object_t)(p), (*nox_object_t)(intPtr(caster))
	class := ldU32(p, 8)
	weight := 1.0
	if class&2 != 0 {
		if caster != 0 && nox_xxx_unitIsEnemyTo_5330C0(src, obj) == 0 || ldU8(ldPtr(p, 748), 1440)&0x20 == 0 {
			return
		}
	} else if class&0x400000 == 0 || ldU8(p, 12)&0x18 == 0 {
		if class&4 == 0 || caster != 0 && nox_xxx_unitIsEnemyTo_5330C0(src, obj) == 0 || nox_xxx_unitsHaveSameTeam_4EC520(obj, src) != 0 || ldU8(unitPlayerInfo(p), 3680)&1 != 0 {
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
