package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_2487884;
extern uint32_t nox_xxx_energyBoltTarget_5d4594_2487880;
*/
import "C"

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

func boltFX(pos unsafe.Pointer) {
	op := byte(130)
	nox_xxx_netSendPointFx_522FF0(C.char(op), (*C.float2)(pos))
}

//export nox_xxx_spellEnergyBoltStop_52E820
func nox_xxx_spellEnergyBoltStop_52E820(id C.int) C.int {
	p := intPtr(id)
	if caster := ldPtr(p, 16); caster != nil {
		nox_xxx_spellCancelDurSpell_4FEB10(43, (*nox_object_t)(caster))
	}
	boltFX(unsafe.Pointer(&(*server.DurSpell)(p).Pos))
	return 0
}

func boltFacing(src, dst unsafe.Pointer) bool {
	return nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(src).PosVec)), C.int(int16(ldU16(src, 124))), (*C.float2)(unsafe.Pointer(&AsObjectP(dst).PosVec)))&1 != 0
}

//export nox_xxx_spellEnergyBoltSetTarget_52EC60
func nox_xxx_spellEnergyBoltSetTarget_52EC60(target, source C.int) {
	dst, src := intPtr(target), intPtr(source)
	class := ldU32(dst, 8)
	if class&0x20006 == 0 || ldU32(dst, 16)&0x8020 != 0 || target == source || class&2 != 0 && ldU32(dst, 12)&0x8000 != 0 {
		return
	}
	if source != 0 {
		a, b := (*nox_object_t)(src), (*nox_object_t)(dst)
		if nox_xxx_unitIsEnemyTo_5330C0(a, b) == 0 || memmap.Uint32(0x5D4594, 2487832) == 0 && (!boltFacing(src, dst) || nox_xxx_unitCanInteractWith_5370E0(a, b, 0) == 0) {
			return
		}
	}
	center := AsPointf(memmap.PtrOff(0x5D4594, 2487868))
	dx, dy := float64(ldF32(dst, 56)-center.X), float64(ldF32(dst, 60)-center.Y)
	if dist := dx*dx + dy*dy; dist < float64(math.Float32frombits(uint32(C.dword_5d4594_2487884))) {
		C.dword_5d4594_2487884 = C.uint32_t(math.Float32bits(float32(dist)))
		C.nox_xxx_energyBoltTarget_5d4594_2487880 = C.uint32_t(target)
	}
}

func findBoltTarget(pos unsafe.Pointer, r float32, caster C.int, trap bool) unsafe.Pointer {
	center := AsPointf(pos)
	*memmap.PtrFloat32(0x5D4594, 2487868) = center.X
	*memmap.PtrFloat32(0x5D4594, 2487872) = center.Y
	*memmap.PtrUint32(0x5D4594, 2487832) = uint32(bool2int(trap))
	C.nox_xxx_energyBoltTarget_5d4594_2487880 = 0
	C.dword_5d4594_2487884 = C.uint32_t(math.Float32bits(r * r))
	GetServer().S().Map.EachObjInCircle(center, r, func(it *server.Object) bool {
		nox_xxx_spellEnergyBoltSetTarget_52EC60(C.int(uintptr(it.CObj())), caster)
		return true
	})
	return u32Ptr(uint32(C.nox_xxx_energyBoltTarget_5d4594_2487880))
}

func boltDamage(dst unsafe.Pointer, owner C.int, damage C.int) {
	ccall.CallIntInt5(ldPtr(dst, 716), int(uintptr(dst)), int(owner), 0, int(damage), 17)
}

//export nox_xxx_spellEnergyBoltTick_52E850
func nox_xxx_spellEnergyBoltTick_52E850(raw C.float) C.int {
	p := u32Ptr(math.Float32bits(float32(raw)))
	caster := C.int(ldU32(p, 16))
	src := intPtr(caster)
	unit := (*nox_object_t)(src)
	trap := ldU32(p, 20) != 0
	if caster == 0 && !trap || caster != 0 && nox_xxx_testUnitBuffs_4FF350(unit, 8) != 0 {
		return 1
	}
	bal := &GetServer().S().Balance
	r := float32(bal.Float("LightningRange"))
	start := unsafe.Pointer(&(*server.DurSpell)(p).Pos)
	if trap {
		if dst := findBoltTarget(start, r, caster, true); dst != nil {
			boltDamage(dst, C.int(ldU32(p, 12)), nox_float2int(C.float(bal.Float("EnergyBoltGlyphDamage"))))
			spellSound367(24, 0, C.int(uintptr(dst)))
			boltFX(unsafe.Pointer(&AsObjectP(dst).PosVec))
		}
		return 1
	}
	if ldU8(src, 8)&2 != 0 && sub_4FEA70(caster, (*C.float2)(start)) != 0 {
		return 1
	}
	if gameFrame()-ldU32(p, 60) > 2 && sub_4E6BD0(caster) != 0 {
		return 1
	}
	dst := ldPtr(p, 48)
	obj := (*nox_object_t)(dst)
	if dst != nil && (ldU32(dst, 16)&0x8020 != 0 || !boltFacing(src, dst) || nox_xxx_calcDistance_4E6C00(obj, unit) > C.double(r) || nox_xxx_unitCanInteractWith_5370E0(unit, obj, 0) == 0) {
		dst = nil
		stU32(p, 48, 0)
	}
	if dst == nil && ldU8(src, 8)&4 != 0 {
		if selected := (*nox_object_t)(ldPtr(ldPtr(src, 748), 288)); selected != nil && nox_xxx_unitIsEnemyTo_5330C0(unit, selected) != 0 && nox_xxx_calcDistance_4E6C00(unit, selected) <= C.double(r) {
			dst = unsafe.Pointer(selected)
		}
	}
	if dst == nil {
		dst = findBoltTarget(unsafe.Pointer(&AsObjectP(src).PosVec), r, caster, false)
	}
	stU32(p, 48, uint32(uintptr(dst)))
	prev := ldPtr(p, 36)
	if dst == nil {
		if prev != nil {
			nox_xxx_netStopRaySpell_4FEF90(p, (*nox_object_t)(prev))
			stU32(p, 36, 0)
		}
		return 0
	}
	total := float32(bal.FloatInd("EnergyBoltDamage", int(ldU32(p, 8))-1) + float64(ldF32(p, 72)))
	amount := nox_float2int(C.float(total))
	stF32(p, 72, total-float32(amount))
	if prev != dst {
		if prev != nil {
			nox_xxx_netStopRaySpell_4FEF90(p, (*nox_object_t)(prev))
		}
		nox_xxx_netStartDurationRaySpell_4FF130(C.int(uintptr(p)))
	}
	boltDamage(dst, caster, amount)
	dst = ldPtr(p, 48)
	if ldU32(dst, 16)&0x8020 != 0 {
		boltFX(unsafe.Pointer(&AsObjectP(dst).PosVec))
	}
	stU32(p, 36, ldU32(p, 48))
	if ldU8(src, 8)&4 != 0 {
		nox_xxx_playerSetState_4FA020(unit, 10)
	}
	if gameFrame()%(gameFPS()/3) == 0 {
		nox_xxx_aud_501960(32, unit, 0, 0)
		nox_xxx_aud_501960(32, (*nox_object_t)(dst), 0, 0)
	}
	stU32(p, 68, gameFrame()+uint32(nox_float2int(C.float(bal.Float("LightningSearchTime")))))
	if ldU8(src, 8)&4 != 0 {
		nox_xxx_playerSetState_4FA020(unit, 10)
		nox_xxx_playerManaSub_4EEBF0(caster, 1)
		if nox_xxx_unitGetOldMana_4EEC80(caster) == 0 {
			return 1
		}
	}
	if ldU32(dst, 16)&0x8000 != 0 {
		stU32(p, 68, gameFrame()+1)
	}
	return 0
}
