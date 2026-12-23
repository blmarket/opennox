package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export sub_52F220
func sub_52F220(raw *C.int) C.int {
	sd := (*server.DurSpell)(unsafe.Pointer(raw))
	caster := asObjectC(sd.Caster16)
	if caster == nil && sd.Flag20 == 0 {
		return 1
	}
	flags := C.int(nox_xxx_spellFlags_424A70(int(sd.Spell)))
	pos := (*C.float2)(unsafe.Pointer(&sd.Pos2))
	if sd.Flag20 != 0 {
		if dst := nox_xxx_spellFlySearchTarget_540610(pos, nil, flags, 400, 1, nil); dst != nil {
			nox_xxx_unitAdjustHP_4EE460(dst, 20)
		}
		return 1
	}
	dst := nox_xxx_spellFlySearchTarget_540610(pos, caster, flags, 400, 1, caster)
	sd.Target48 = asObjectS(dst)
	if dst == nil {
		msg, free := alloc.CString("ExecDur.c:GreaterHealNoTarget")
		nox_xxx_netPriMsgToPlayer_4DA2C0(caster, (*C.char)(unsafe.Pointer(msg)), 0)
		free()
		return 1
	}
	if enemy := nox_xxx_unitIsEnemyTo_5330C0(caster, dst); enemy != 0 {
		return C.int(enemy)
	}
	nox_xxx_netStartDurationRaySpell_4FF130(C.int(uintptr(unsafe.Pointer(raw))))
	return 0
}

//export sub_52F2E0
func sub_52F2E0(raw C.float) C.int {
	p := u32Ptr(math.Float32bits(float32(raw)))
	dst, src := unsafe.Pointer(asDurSpell(p).Target48), unsafe.Pointer(asDurSpell(p).Caster16)
	target, caster := (*nox_object_t)(dst), (*nox_object_t)(src)
	id := C.int(uint32(uintptr(unsafe.Pointer(asDurSpell(p).Caster16))))
	if dst == nil || uint32(AsObjectP(dst).ObjFlags)&0x8020 != 0 || src != nil && nox_xxx_testUnitBuffs_4FF350(caster, 8) != 0 {
		return 1
	}
	if nox_xxx_unitCanInteractWith_5370E0(caster, target, 0) == 0 || nox_xxx_unitGetOldMana_4EEC80(id) == 0 {
		return 1
	}
	if uint8(AsObjectP(src).ObjClass)&2 != 0 && sub_4FEA70(id, (*C.float2)(unsafe.Pointer(&(*server.DurSpell)(p).Pos))) != 0 || sub_4E6BD0(id) != 0 {
		return 1
	}
	if nox_xxx_unitGetMaxHP_4EE7A0(C.int(uint32(uintptr(unsafe.Pointer(asDurSpell(p).Target48))))) == nox_xxx_unitGetHP_4EE780(target) {
		return 1
	}
	total := math.Float32frombits(uint32(asDurSpell(p).Field72)) + *memmap.PtrFloat32(0x587000, 260360+4*uintptr(asDurSpell(p).Level))
	if uint8(AsObjectP(src).ObjClass)&4 != 0 {
		switch uint8(AsPlayerP(unitPlayerInfo(src)).PlayerClass()) {
		case 0:
			total *= float32(get_nox_xxx_warriorMaxHealth_587000_312784())
		case 1:
			total *= float32(get_nox_xxx_wizardMaxHealth_587000_312816())
		case 2:
			total *= float32(get_nox_xxx_conjurerMaxHealth_587000_312800())
		}
	}
	amount := nox_float2int(C.float(total))
	asDurSpell(p).Field72 = int32(math.Float32bits(total - float32(amount)))
	nox_xxx_unitAdjustHP_4EE460(target, amount)
	nox_xxx_playerManaSub_4EEBF0(id, 1)
	return 0
}

//export sub_52F460
func sub_52F460(raw C.float) C.int {
	p := u32Ptr(math.Float32bits(float32(raw)))
	dst := unsafe.Pointer(asDurSpell(p).Target48)
	if dst == nil || uint32(AsObjectP(dst).ObjFlags)&0x8020 != 0 {
		return 1
	}
	target := (*nox_object_t)(dst)
	if asDurSpell(p).Flag20 != 0 {
		nox_xxx_playerManaAdd_4EEB80(target, 20)
		nox_xxx_unitDamageClear_4EE5E0(target, 20)
		return 1
	}
	caster := (*nox_object_t)(unsafe.Pointer(asDurSpell(p).Caster16))
	id := C.int(uint32(uintptr(unsafe.Pointer(asDurSpell(p).Target48))))
	if caster != nil && nox_xxx_testUnitBuffs_4FF350(caster, 8) != 0 {
		return 1
	}
	if uint8(AsObjectP(dst).ObjClass)&2 != 0 && sub_4FEA70(id, (*C.float2)(unsafe.Pointer(&(*server.DurSpell)(p).Pos))) != 0 {
		return 1
	}
	if nox_xxx_playerGetMaxMana_4EECB0(id) == nox_xxx_unitGetOldMana_4EEC80(id) || uint16(nox_xxx_unitGetHP_4EE780(caster)) <= 1 {
		return 1
	}
	rate := GetServer().S().Balance.FloatInd("ChannelLifeCoeff", int(asDurSpell(p).Level)-1)
	total := float32(rate + float64(math.Float32frombits(uint32(asDurSpell(p).Field72))))
	amount := nox_float2int(C.float(total))
	asDurSpell(p).Field72 = int32(math.Float32bits(total - float32(amount)))
	nox_xxx_playerManaAdd_4EEB80(target, C.short(amount))
	nox_xxx_unitDamageClear_4EE5E0(caster, 1)
	return 0
}

//export nox_xxx_castShield1_52F5A0
func nox_xxx_castShield1_52F5A0(raw *C.uint32_t) C.int {
	sd := (*server.DurSpell)(unsafe.Pointer(raw))
	target := sd.Target48
	if target == nil || uint32(target.ObjFlags)&0x8020 != 0 || uint8(target.ObjClass)&6 == 0 || uint8(target.ObjClass)&2 != 0 && uint8(target.ObjSubClass)&4 != 0 {
		return 1
	}
	bal := &GetServer().S().Balance
	level := int(sd.Level) - 1
	duration := nox_float2int(C.float(bal.FloatInd("ShieldDuration", level)))
	nox_xxx_buffApplyTo_4FF380(asObjectC(sd.Target48), 26, C.short(duration), C.char(sd.Level))
	sd.Frame68 = gameFrame() + uint32(duration)
	sd.Field72 = int32(nox_float2int(C.float(bal.FloatInd("ShieldHealth", level))))
	return 0
}

//export sub_52F670
func sub_52F670(id C.int) C.int {
	if dst := asDurSpell(intPtr(id)).Target48; dst != nil {
		return nox_xxx_spellBuffOff_4FF5B0(asObjectC(dst), 26)
	}
	return 0
}

//export nox_xxx_unitShield_52F690
func nox_xxx_unitShield_52F690(id, amount C.int) {
	target := (*server.Object)(intPtr(id))
	dur := &GetServer().S().Spells.Dur
	for sd := dur.List; sd != nil; sd = sd.Next {
		if sd.Target48 != target || spell.ID(sd.Spell) != spell.SPELL_SHIELD {
			continue
		}
		if target != nil && uint32(target.ObjFlags)&0x8020 == 0 && sd.Field72 > int32(amount) {
			sd.Field72 -= int32(amount)
		} else {
			dur.CancelSpell(sd)
		}
		return
	}
	nox_xxx_spellBuffOff_4FF5B0(asObjectC(target), 26)
}

//export nox_xxx_unitShieldReduceDamage_52F710
func nox_xxx_unitShieldReduceDamage_52F710(id C.int, damage *C.int, owner, source C.int) {
	if id == 0 || damage == nil {
		return
	}
	dst, src := intPtr(id), intPtr(source)
	unit := (*nox_object_t)(dst)
	nox_xxx_aud_501960(131, unit, 0, 0)
	var pos *C.float
	if src != nil {
		pos = (*C.float)(unsafe.Pointer(&AsObjectP(src).PosVec.X))
	}
	nox_xxx_netSendShieldFx_523670(id, pos)
	if C.int(uint16(nox_xxx_unitGetHP_4EE780(unit))) > *damage {
		*damage /= 2
		if *damage == 0 {
			*damage = 1
		}
		nox_xxx_unitShield_52F690(id, *damage)
		return
	}
	if uint8(AsObjectP(dst).ObjClass)&4 != 0 && uint8(AsPlayerP(unitPlayerInfo(dst)).PlayerClass()) == 0 && asPlayerUpdate(AsObjectP(dst).UpdateData).State == 16 && src != nil && nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(dst).PosVec)), C.int(int16(uint16(AsObjectP(dst).Direction1))), (*C.float2)(unsafe.Pointer(&AsObjectP(src).PrevPos)))&1 != 0 {
		*damage = 1
	} else {
		nox_xxx_unitSetHP_4E4560(unit, 2)
		*damage = 0
	}
	nox_xxx_unitShield_52F690(id, 999999)
	AsObjectP(dst).Obj130 = AsObjectP(src)
	AsObjectP(dst).Field131 = uint32(owner)
	AsObjectP(dst).Frame134 = gameFrame()
}

//export nox_xxx_onStartLightning_52F820
func nox_xxx_onStartLightning_52F820(id C.int) C.int {
	type staffFlagsUse373 struct {
		_     [96]byte
		Flags uint8
	}
	p := intPtr(id)
	asDurSpell(p).Field72 = int32(0)
	asDurSpell(p).Field76 = uintptr(0)
	src := unsafe.Pointer(asDurSpell(p).Caster16)
	if src != nil {
		nox_xxx_spellCancelDurSpell_4FEB10(24, (*nox_object_t)(src))
	}
	if asDurSpell(p).Flag20 == 0 && uint8(AsObjectP(src).ObjClass)&4 != 0 {
		if item := u32Ptr(asPlayerUpdate(AsObjectP(src).UpdateData).Field26); item != nil && uint32(AsObjectP(item).ObjSubClass)&0x40000 != 0 && (*staffFlagsUse373)(AsObjectP(item).UseData.Ptr).Flags&4 != 0 {
			asDurSpell(p).Field72 = int32(uint32(uintptr(item)))
			asDurSpell(p).Flags88 |= 2
		}
	}
	op := byte(129)
	nox_xxx_netSendPointFx_522FF0(C.char(op), (*C.float2)(unsafe.Pointer(&(*server.DurSpell)(p).Pos)))
	return 0
}
