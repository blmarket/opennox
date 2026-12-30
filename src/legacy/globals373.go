package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func sub_52F220(raw *int32) int32 {
	sd := (*server.DurSpell)(unsafe.Pointer(raw))
	caster := asObjectC(sd.Caster16)
	if caster == nil && sd.Flag20 == 0 {
		return 1
	}
	flags := int32(nox_xxx_spellFlags_424A70(int(sd.Spell)))
	pos := (*float2)(unsafe.Pointer(&sd.Pos2))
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
		nox_xxx_netPriMsgToPlayer_4DA2C0(caster, (*int8)(unsafe.Pointer(msg)), 0)
		free()
		return 1
	}
	if enemy := nox_xxx_unitIsEnemyTo_5330C0(caster, dst); enemy != 0 {
		return int32(enemy)
	}
	nox_xxx_netStartDurationRaySpell_4FF130(int32(uintptr(unsafe.Pointer(raw))))
	return 0
}

func sub_52F2E0(p unsafe.Pointer) int32 {
	dst, src := unsafe.Pointer(asDurSpell(p).Target48), unsafe.Pointer(asDurSpell(p).Caster16)
	target, caster := (*nox_object_t)(dst), (*nox_object_t)(src)
	id := int32(uint32(uintptr(unsafe.Pointer(asDurSpell(p).Caster16))))
	if dst == nil || uint32(AsObjectP(dst).ObjFlags)&0x8020 != 0 || src != nil && nox_xxx_testUnitBuffs_4FF350(caster, 8) != 0 {
		return 1
	}
	if nox_xxx_unitCanInteractWith_5370E0(caster, target, 0) == 0 || nox_xxx_unitGetOldMana_4EEC80((*server.Object)(intPtr(id))) == 0 {
		return 1
	}
	if uint8(AsObjectP(src).ObjClass)&2 != 0 && sub_4FEA70((*server.Object)(intPtr(id)), (*float2)(unsafe.Pointer(&(*server.DurSpell)(p).Pos))) != 0 || sub_4E6BD0((*server.Object)(intPtr(id))) != 0 {
		return 1
	}
	if nox_xxx_unitGetMaxHP_4EE7A0((*server.Object)(unsafe.Pointer(asDurSpell(p).Target48))) == nox_xxx_unitGetHP_4EE780(target) {
		return 1
	}
	total := math.Float32frombits(uint32(asDurSpell(p).Field72)) + *memmap.PtrFloat32(0x587000, 260360+4*uintptr(asDurSpell(p).Level))
	if uint8(AsObjectP(src).ObjClass)&4 != 0 {
		switch uint8(unitPlayerInfo((*server.Object)(src)).PlayerClass()) {
		case 0:
			total *= float32(get_nox_xxx_warriorMaxHealth_587000_312784())
		case 1:
			total *= float32(get_nox_xxx_wizardMaxHealth_587000_312816())
		case 2:
			total *= float32(get_nox_xxx_conjurerMaxHealth_587000_312800())
		}
	}
	amount := nox_float2int(float32(total))
	asDurSpell(p).Field72 = int32(math.Float32bits(total - float32(amount)))
	nox_xxx_unitAdjustHP_4EE460(target, amount)
	nox_xxx_playerManaSub_4EEBF0(id, 1)
	return 0
}

func sub_52F460(p unsafe.Pointer) int32 {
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
	id := int32(uint32(uintptr(unsafe.Pointer(asDurSpell(p).Target48))))
	if caster != nil && nox_xxx_testUnitBuffs_4FF350(caster, 8) != 0 {
		return 1
	}
	if uint8(AsObjectP(dst).ObjClass)&2 != 0 && sub_4FEA70((*server.Object)(intPtr(id)), (*float2)(unsafe.Pointer(&(*server.DurSpell)(p).Pos))) != 0 {
		return 1
	}
	if nox_xxx_playerGetMaxMana_4EECB0((*server.Object)(intPtr(id))) == nox_xxx_unitGetOldMana_4EEC80((*server.Object)(intPtr(id))) || uint16(nox_xxx_unitGetHP_4EE780(caster)) <= 1 {
		return 1
	}
	rate := GetServer().S().Balance.FloatInd("ChannelLifeCoeff", int(asDurSpell(p).Level)-1)
	total := float32(rate + float64(math.Float32frombits(uint32(asDurSpell(p).Field72))))
	amount := nox_float2int(float32(total))
	asDurSpell(p).Field72 = int32(math.Float32bits(total - float32(amount)))
	nox_xxx_playerManaAdd_4EEB80(target, int16(amount))
	nox_xxx_unitDamageClear_4EE5E0(caster, 1)
	return 0
}

func nox_xxx_castShield1_52F5A0(raw *server.DurSpell) int32 {
	sd := raw
	target := sd.Target48
	if target == nil || uint32(target.ObjFlags)&0x8020 != 0 || uint8(target.ObjClass)&6 == 0 || uint8(target.ObjClass)&2 != 0 && uint8(target.ObjSubClass)&4 != 0 {
		return 1
	}
	bal := &GetServer().S().Balance
	level := int(sd.Level) - 1
	duration := nox_float2int(float32(bal.FloatInd("ShieldDuration", level)))
	nox_xxx_buffApplyTo_4FF380(asObjectC(sd.Target48), 26, int16(duration), int8(sd.Level))
	sd.Frame68 = gameFrame() + uint32(duration)
	sd.Field72 = int32(nox_float2int(float32(bal.FloatInd("ShieldHealth", level))))
	return 0
}

func sub_52F670(id *server.DurSpell) int32 {
	if dst := id.Target48; dst != nil {
		return nox_xxx_spellBuffOff_4FF5B0(asObjectC(dst), 26)
	}
	return 0
}

func nox_xxx_unitShield_52F690(id *server.Object, amount int32) {
	target := id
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

func nox_xxx_unitShieldReduceDamage_52F710(id int32, damage *int32, owner, source int32) {
	if id == 0 || damage == nil {
		return
	}
	dst, src := intPtr(id), intPtr(source)
	unit := (*nox_object_t)(dst)
	nox_xxx_aud_501960(131, unit, 0, 0)
	var pos *float32
	if src != nil {
		pos = (*float32)(unsafe.Pointer(&AsObjectP(src).PosVec.X))
	}
	nox_xxx_netSendShieldFx_523670(id, pos)
	if int32(uint16(nox_xxx_unitGetHP_4EE780(unit))) > *damage {
		*damage /= 2
		if *damage == 0 {
			*damage = 1
		}
		nox_xxx_unitShield_52F690((*server.Object)(intPtr(id)), *damage)
		return
	}
	if uint8(AsObjectP(dst).ObjClass)&4 != 0 && uint8(unitPlayerInfo((*server.Object)(dst)).PlayerClass()) == 0 && asPlayerUpdate(AsObjectP(dst).UpdateData).State == 16 && src != nil && nox_server_testTwoPointsAndDirection_4E6E50((*float2)(unsafe.Pointer(&AsObjectP(dst).PosVec)), int32(int16(uint16(AsObjectP(dst).Direction1))), (*float2)(unsafe.Pointer(&AsObjectP(src).PrevPos)))&1 != 0 {
		*damage = 1
	} else {
		nox_xxx_unitSetHP_4E4560(unit, 2)
		*damage = 0
	}
	nox_xxx_unitShield_52F690((*server.Object)(intPtr(id)), 999999)
	AsObjectP(dst).Obj130 = AsObjectP(src)
	AsObjectP(dst).Field131 = uint32(owner)
	AsObjectP(dst).Frame134 = gameFrame()
}

func nox_xxx_onStartLightning_52F820(id int32) int32 {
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
	nox_xxx_netSendPointFx_522FF0(int8(op), (*float2)(unsafe.Pointer(&(*server.DurSpell)(p).Pos)))
	return 0
}
