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
	if caster := unsafe.Pointer(asDurSpell(p).Caster16); caster != nil {
		nox_xxx_spellCancelDurSpell_4FEB10(43, (*nox_object_t)(caster))
	}
	boltFX(unsafe.Pointer(&(*server.DurSpell)(p).Pos))
	return 0
}

func boltFacing(src, dst unsafe.Pointer) bool {
	return nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(src).PosVec)), C.int(int16(uint16(AsObjectP(src).Direction1))), (*C.float2)(unsafe.Pointer(&AsObjectP(dst).PosVec)))&1 != 0
}

//export nox_xxx_spellEnergyBoltSetTarget_52EC60
func nox_xxx_spellEnergyBoltSetTarget_52EC60(target, source C.int) {
	dst, src := intPtr(target), intPtr(source)
	class := uint32(AsObjectP(dst).ObjClass)
	if class&0x20006 == 0 || uint32(AsObjectP(dst).ObjFlags)&0x8020 != 0 || target == source || class&2 != 0 && uint32(AsObjectP(dst).ObjSubClass)&0x8000 != 0 {
		return
	}
	if source != 0 {
		a, b := (*nox_object_t)(src), (*nox_object_t)(dst)
		if nox_xxx_unitIsEnemyTo_5330C0(a, b) == 0 || memmap.Uint32(0x5D4594, 2487832) == 0 && (!boltFacing(src, dst) || nox_xxx_unitCanInteractWith_5370E0(a, b, 0) == 0) {
			return
		}
	}
	center := AsPointf(memmap.PtrOff(0x5D4594, 2487868))
	dx, dy := float64(AsObjectP(dst).PosVec.X-center.X), float64(AsObjectP(dst).PosVec.Y-center.Y)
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
	ccall.CallIntInt5(AsObjectP(dst).Damage, int(uintptr(dst)), int(owner), 0, int(damage), 17)
}

//export nox_xxx_spellEnergyBoltTick_52E850
func nox_xxx_spellEnergyBoltTick_52E850(raw C.float) C.int {
	p := u32Ptr(math.Float32bits(float32(raw)))
	caster := C.int(uint32(uintptr(unsafe.Pointer(asDurSpell(p).Caster16))))
	src := intPtr(caster)
	unit := (*nox_object_t)(src)
	trap := asDurSpell(p).Flag20 != 0
	if caster == 0 && !trap || caster != 0 && nox_xxx_testUnitBuffs_4FF350(unit, 8) != 0 {
		return 1
	}
	bal := &GetServer().S().Balance
	r := float32(bal.Float("LightningRange"))
	start := unsafe.Pointer(&(*server.DurSpell)(p).Pos)
	if trap {
		if dst := findBoltTarget(start, r, caster, true); dst != nil {
			boltDamage(dst, C.int(uint32(uintptr(unsafe.Pointer(asDurSpell(p).Obj12)))), nox_float2int(C.float(bal.Float("EnergyBoltGlyphDamage"))))
			spellSound367(24, 0, C.int(uintptr(dst)))
			boltFX(unsafe.Pointer(&AsObjectP(dst).PosVec))
		}
		return 1
	}
	if uint8(AsObjectP(src).ObjClass)&2 != 0 && sub_4FEA70(caster, (*C.float2)(start)) != 0 {
		return 1
	}
	if gameFrame()-asDurSpell(p).Frame60 > 2 && sub_4E6BD0(caster) != 0 {
		return 1
	}
	dst := unsafe.Pointer(asDurSpell(p).Target48)
	obj := (*nox_object_t)(dst)
	if dst != nil && (uint32(AsObjectP(dst).ObjFlags)&0x8020 != 0 || !boltFacing(src, dst) || nox_xxx_calcDistance_4E6C00(obj, unit) > C.double(r) || nox_xxx_unitCanInteractWith_5370E0(unit, obj, 0) == 0) {
		dst = nil
		asDurSpell(p).Target48 = nil
	}
	if dst == nil && uint8(AsObjectP(src).ObjClass)&4 != 0 {
		if selected := asObjectC(asPlayerUpdate(AsObjectP(src).UpdateData).CursorObj); selected != nil && nox_xxx_unitIsEnemyTo_5330C0(unit, selected) != 0 && nox_xxx_calcDistance_4E6C00(unit, selected) <= C.double(r) {
			dst = unsafe.Pointer(selected)
		}
	}
	if dst == nil {
		dst = findBoltTarget(unsafe.Pointer(&AsObjectP(src).PosVec), r, caster, false)
	}
	asDurSpell(p).Target48 = AsObjectP(dst)
	prev := unsafe.Pointer(uintptr(asDurSpell(p).Field36))
	if dst == nil {
		if prev != nil {
			nox_xxx_netStopRaySpell_4FEF90(p, (*nox_object_t)(prev))
			asDurSpell(p).Field36 = 0
		}
		return 0
	}
	total := float32(bal.FloatInd("EnergyBoltDamage", int(asDurSpell(p).Level)-1) + float64(math.Float32frombits(uint32(asDurSpell(p).Field72))))
	amount := nox_float2int(C.float(total))
	asDurSpell(p).Field72 = int32(math.Float32bits(total - float32(amount)))
	if prev != dst {
		if prev != nil {
			nox_xxx_netStopRaySpell_4FEF90(p, (*nox_object_t)(prev))
		}
		nox_xxx_netStartDurationRaySpell_4FF130(C.int(uintptr(p)))
	}
	boltDamage(dst, caster, amount)
	dst = unsafe.Pointer(asDurSpell(p).Target48)
	if uint32(AsObjectP(dst).ObjFlags)&0x8020 != 0 {
		boltFX(unsafe.Pointer(&AsObjectP(dst).PosVec))
	}
	asDurSpell(p).Field36 = uint32(uintptr(unsafe.Pointer(asDurSpell(p).Target48)))
	if uint8(AsObjectP(src).ObjClass)&4 != 0 {
		nox_xxx_playerSetState_4FA020(unit, 10)
	}
	if gameFrame()%(gameFPS()/3) == 0 {
		nox_xxx_aud_501960(32, unit, 0, 0)
		nox_xxx_aud_501960(32, (*nox_object_t)(dst), 0, 0)
	}
	asDurSpell(p).Frame68 = gameFrame() + uint32(nox_float2int(C.float(bal.Float("LightningSearchTime"))))
	if uint8(AsObjectP(src).ObjClass)&4 != 0 {
		nox_xxx_playerSetState_4FA020(unit, 10)
		nox_xxx_playerManaSub_4EEBF0(caster, 1)
		if nox_xxx_unitGetOldMana_4EEC80(caster) == 0 {
			return 1
		}
	}
	if uint32(AsObjectP(dst).ObjFlags)&0x8000 != 0 {
		asDurSpell(p).Frame68 = gameFrame() + 1
	}
	return 0
}
