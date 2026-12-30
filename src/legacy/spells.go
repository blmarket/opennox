package legacy

import (
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

// Nox_magic_entity is an element of the "magicEntityClass" alloc class (see nox_xxx_spellByBookInsert_4FE340).
type Nox_magic_entity = nox_magic_entity_t

var _ = [1]struct{}{}[60-unsafe.Sizeof(Nox_magic_entity{})]

var (
	Nox_xxx_spellAwardAll1_4EFD80     func(p *server.Player)
	Nox_xxx_spellAwardAll2_4EFC80     func(p *server.Player)
	Nox_xxx_spellAwardAll3_4EFE10     func(p *server.Player)
	Nox_xxx_spellTitle_424930         func(ind int) (string, bool)
	Nox_xxx_spellDescription_424A30   func(ind int) (string, bool)
	Nox_xxx_spellIcon_424A90          func(ind int) unsafe.Pointer
	Nox_xxx_spellIconHighlight_424AB0 func(ind int) unsafe.Pointer
	Nox_xxx_castSpellByUser_4FDD20    func(a1 int, a2 *server.Object, a3 unsafe.Pointer) int
	Nox_xxx_spellWallCreate_4FFA90    func(sp *server.DurSpell) int
	Nox_xxx_spellWallUpdate_500070    func(sp *server.DurSpell) int
	Nox_xxx_spellWallDestroy_500080   func(sp *server.DurSpell)
)

func nox_xxx_spellGetDefArrayPtr_424820() unsafe.Pointer {
	return GetServer().S().Spells.PhonemeTree().C()
}

func nox_xxx_getEnchantSpell_424920(enc int) int {
	return int(server.EnchantID(enc).Spell())
}

func nox_xxx_getEnchantName_4248F0(enc int) *int8 {
	return internCStr(server.EnchantID(enc).String())
}

func nox_xxx_enchantByName_424880(cname *int8) int {
	id, ok := server.ParseEnchant(GoString(cname))
	if !ok {
		return -1
	}
	return int(id)
}

func nox_xxx_spellNameByN_424870(ind int) *int8 {
	s := spell.ID(ind).String()
	if s == "" {
		return nil
	}
	return internCStr(s)
}

func nox_xxx_spellNameToN_4243F0(cid *int8) int {
	id := GoString(cid)
	ind := spell.ParseID(id)
	if ind <= 0 {
		return 0
	}
	return int(ind)
}

func nox_xxx_spellAwardAll1_4EFD80(p *nox_playerInfo) { Nox_xxx_spellAwardAll1_4EFD80(asPlayerS(p)) }

func nox_xxx_spellAwardAll2_4EFC80(p *nox_playerInfo) { Nox_xxx_spellAwardAll2_4EFC80(asPlayerS(p)) }

func nox_xxx_spellAwardAll3_4EFE10(p *nox_playerInfo) { Nox_xxx_spellAwardAll3_4EFE10(asPlayerS(p)) }

func nox_xxx_spellFlySearchTarget_540610(cpos *float2, msl *nox_object_t, sflags int32, dist float32, a5 int32, self *nox_object_t) *nox_object_t {
	var pos *types.Pointf
	if cpos != nil {
		pos = &types.Pointf{X: float32(cpos.field_0), Y: float32(cpos.field_4)}
	}
	return asObjectC(GetServer().S().Nox_xxx_spellFlySearchTarget(pos, ToObjS(msl), things.SpellFlags(sflags), float32(dist), int(a5), asObjectS(self)))
}

func nox_xxx_spellGetAud44_424800(ind, a2 int) int {
	return int(GetServer().S().Spells.DefByInd(spell.ID(ind)).GetAudio(a2))
}

func nox_xxx_spellTitle_424930(ind int) *wchar2_t {
	s, ok := Nox_xxx_spellTitle_424930(ind)
	if !ok {
		return nil
	}
	return internWStr(s)
}

func nox_xxx_spellDescription_424A30(ind int) *wchar2_t {
	s, ok := Nox_xxx_spellDescription_424A30(ind)
	if !ok {
		return nil
	}
	return internWStr(s)
}

func nox_xxx_spellByTitle_424960(ctitle *wchar2_t) int {
	return int(GetServer().S().Spells.ByTitle((GoWString(ctitle))))
}

func nox_xxx_spellManaCost_4249A0(ind, a2 int) int {
	return GetServer().S().Spells.ManaCost(spell.ID(ind), a2)
}

func nox_xxx_spellPhonemes_424A20(ind, ind2 int) int8 {
	return int8(GetServer().S().Spells.Phoneme(spell.ID(ind), ind2))
}

func nox_xxx_spellHasFlags_424A50(ind, flags int) bool {
	return GetServer().S().Spells.HasFlags(spell.ID(ind), things.SpellFlags(flags))
}

func nox_xxx_spellFlags_424A70(ind int) uint32 {
	return uint32(GetServer().S().Spells.Flags(spell.ID(ind)))
}

func nox_xxx_spellIcon_424A90(ind int) unsafe.Pointer { return Nox_xxx_spellIcon_424A90(ind) }

func nox_xxx_spellIconHighlight_424AB0(ind int) unsafe.Pointer {
	return Nox_xxx_spellIconHighlight_424AB0(ind)
}

func nox_xxx_spellFirstValid_424AD0() int { return int(GetServer().S().Spells.FirstValid()) }

func nox_xxx_spellNextValid_424AF0(ind int) int {
	return int(GetServer().S().Spells.NextValid(spell.ID(ind)))
}

func nox_xxx_spellIsValid_424B50(ind int) bool {
	return GetServer().S().Spells.DefByInd(spell.ID(ind)).IsValid()
}

func nox_xxx_spellIsEnabled_424B70(ind int) bool {
	return GetServer().S().Spells.DefByInd(spell.ID(ind)).IsEnabled()
}

func nox_xxx_spellEnable_424B90(ind int) bool {
	return bool(GetServer().S().Spells.Enable(spell.ID(ind), true))
}

func nox_xxx_spellDisable_424BB0(ind int) bool {
	return bool(GetServer().S().Spells.Enable(spell.ID(ind), false))
}

func nox_xxx_spellCanUseInTrap_424BF0(ind int) bool {
	return bool(GetServer().S().Spells.CanUseInTraps(spell.ID(ind)))
}

func nox_xxx_spellPrice_424C40(ind int) int { return GetServer().S().Spells.Price(spell.ID(ind)) }

func nox_xxx_spellEnableAll_424BD0() { GetServer().S().Spells.EnableAll() }

func nox_xxx_spellAccept_4FD400(ispellID int, a2, a3p, a4p *nox_object_t, a5p *server.SpellAcceptArg, lvli int) int {
	if GetServer().Nox_xxx_spellAccept4FD400(spell.ID(ispellID), asObjectS(a2), asObjectS(a3p), asObjectS(a4p), a5p, lvli) {
		return 1
	}
	return 0
}

func nox_xxx_castSpellByUser_4FDD20(a1 int, a2 *nox_object_t, a3 unsafe.Pointer) int {
	return Nox_xxx_castSpellByUser_4FDD20(a1, asObjectS(a2), a3)
}

func nox_xxx_spellWallCreate_4FFA90(p *server.DurSpell) int {
	return Nox_xxx_spellWallCreate_4FFA90(p)
}

func nox_xxx_spellWallUpdate_500070(p *server.DurSpell) int {
	return Nox_xxx_spellWallUpdate_500070(p)
}

func nox_xxx_spellWallDestroy_500080(p *server.DurSpell) {
	Nox_xxx_spellWallDestroy_500080(p)
}

func nox_xxx_spellCancelSpellDo_4FE9D0(p *server.DurSpell) {
	GetServer().S().Spells.Dur.CancelSpell(p)
}

func nox_xxx_netStopRaySpell_4FEF90(p *server.DurSpell, obj *nox_object_t) {
	GetServer().S().NetStopRaySpell(p, asObjectS(obj))
}

func Nox_xxx_spellCastByBook_4FCB80() {
	nox_xxx_spellCastByBook_4FCB80()
}
func Nox_xxx_playerResetProtectionCRC_56F7D0(a1 uint32, a2 int) {
	nox_xxx_playerResetProtectionCRC_56F7D0(int32(a1), int32(a2))
}
func Nox_xxx_playerAwardSpellProtectionCRC_56FCE0(a1 uint32, a2 int, a3 int) {
	nox_xxx_playerAwardSpellProtectionCRC_56FCE0(int32(a1), int32(a2), int32(a3))
}
func Nox_xxx_playerApplyProtectionCRC_56FD50(a1 uint32, a2 unsafe.Pointer, a3 int) {
	nox_xxx_playerApplyProtectionCRC_56FD50(int32(a1), a2, int32(a3))
}
func Nox_xxx_spellGrantToPlayer_4FB550(a1 *server.Object, a2 spell.ID, a3 int, a4 int, a5 int) int {
	return int(nox_xxx_spellGrantToPlayer_4FB550(asObjectC(a1), int32(a2), int32(a3), int32(a4), int32(a5)))
}
func Nox_xxx_gameCaptureMagic_4FDC10(a1 spell.ID, a2 *server.Object) int {
	return int(nox_xxx_gameCaptureMagic_4FDC10(int32(a1), asObjectC(a2)))
}
func Nox_xxx_createSpellFly_4FDDA0(a1 *server.Object, a2 *server.Object, a3 spell.ID) {
	nox_xxx_createSpellFly_4FDDA0(asObjectC(a1), asObjectC(a2), int32(a3))
}
func Nox_xxx_spellGetPower_4FE7B0(a1 spell.ID, a2 *server.Object) int {
	return int(nox_xxx_spellGetPower_4FE7B0(int32(a1), asObjectC(a2)))
}

func spellPtrI32(p unsafe.Pointer) int32 {
	return int32(uintptr(p))
}

func Nox_xxx_spellArachna_52DC80(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_spellArachna_52DC80(int32(spellID), spellPtrI32(a2.CObj()), asObjectC(a3), spellPtrI32(a4.CObj()), sa))
}

func Nox_xxx_castBurn_52C3E0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castBurn_52C3E0(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), spellPtrI32(a4.CObj()), sa))
}

func Nox_xxx_spellCastCleansingFlame_52D5C0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_spellCastCleansingFlame_52D5C0(int32(spellID), asObjectC(a2), asObjectC(a3), asObjectC(a4), unsafe.Pointer(sa), int32(lvl)))
}

func Nox_xxx_castConfuse_52C1E0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castConfuse_52C1E0(int32(spellID), spellPtrI32(a2.CObj()), asObjectC(a3), spellPtrI32(a4.CObj()), (*int32)(unsafe.Pointer(sa)), int8(lvl)))
}

func Nox_xxx_castCurePoison_52CDB0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castCurePoison_52CDB0(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), spellPtrI32(a4.CObj()), (*int32)(unsafe.Pointer(sa)), int32(lvl)))
}

func Nox_xxx_castEquake_52DE40(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castEquake_52DE40(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), spellPtrI32(a4.CObj()), spellPtrI32(unsafe.Pointer(sa)), int32(lvl)))
}

func Nox_xxx_castFireball_52C790(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castFireball_52C790(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), spellPtrI32(a4.CObj()), spellPtrI32(unsafe.Pointer(sa)), int32(lvl)))
}

func Nox_xxx_castFist_52D3C0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castFist_52D3C0(int32(spellID), spellPtrI32(a2.CObj()), asObjectC(a3), spellPtrI32(a4.CObj()), sa, int32(lvl)))
}

func Nox_xxx_castFumble_52C060(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castFumble_52C060(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), a4, (*int32)(unsafe.Pointer(sa))))
}

func Sub_52BEB0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(sub_52BEB0(int32(spellID), spellPtrI32(a2.CObj()), asObjectC(a3), spellPtrI32(a4.CObj())))
}

func Sub_52DD50(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(sub_52DD50(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), spellPtrI32(a4.CObj()), unsafe.Pointer(sa)))
}

func Nox_xxx_castLock_52CE90(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castLock_52CE90(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), spellPtrI32(a4.CObj())))
}

func Sub_52CA80(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(sub_52CA80(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), spellPtrI32(a4.CObj())))
}

func Sub_52CBD0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(sub_52CBD0(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), spellPtrI32(a4.CObj())))
}

func Nox_xxx_castMeteor_52D9D0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castMeteor_52D9D0(int32(spellID), spellPtrI32(a2.CObj()), asObjectC(a3), spellPtrI32(a4.CObj()), sa, int32(lvl)))
}

func Nox_xxx_castMeteorShower_52D8A0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castMeteorShower_52D8A0(int32(spellID), spellPtrI32(a2.CObj()), asObjectC(a3), spellPtrI32(a4.CObj()), sa, int32(lvl)))
}

func Nox_xxx_castPixies_540440(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castPixies_540440(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), spellPtrI32(a4.CObj()), spellPtrI32(unsafe.Pointer(sa)), int32(lvl)))
}

func Nox_xxx_castPoison_52C720(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castPoison_52C720(int32(spellID), spellPtrI32(a2.CObj()), asObjectC(a3), spellPtrI32(a4.CObj()), (*int32)(unsafe.Pointer(sa)), int32(lvl)))
}

func Nox_xxx_castPull_52BFA0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castPull_52BFA0(int32(spellID), spellPtrI32(a2.CObj()), asObjectC(a3), a4, spellPtrI32(unsafe.Pointer(sa)), int32(lvl)))
}

func Nox_xxx_castPush_52C000(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castPush_52C000(int32(spellID), spellPtrI32(a2.CObj()), asObjectC(a3), a4, spellPtrI32(unsafe.Pointer(sa)), int32(lvl)))
}

func Nox_xxx_castSpellWinkORrestoreHealth_52BF20(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castSpellWinkORrestoreHealth_52BF20(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), spellPtrI32(a4.CObj()), (*int32)(unsafe.Pointer(sa))))
}

func Sub_52BF50(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(sub_52BF50(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), spellPtrI32(a4.CObj()), (*int32)(unsafe.Pointer(sa))))
}

func Nox_xxx_useShock_52C5A0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_useShock_52C5A0(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), a4, (*int32)(unsafe.Pointer(sa)), int32(lvl)))
}

func Nox_xxx_castStun_52C2C0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castStun_52C2C0(int32(spellID), spellPtrI32(a2.CObj()), asObjectC(a3), spellPtrI32(a4.CObj()), (*int32)(unsafe.Pointer(sa)), int8(lvl)))
}

func Nox_xxx_castTelekinesis_52D330(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castTelekinesis_52D330(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj()), spellPtrI32(a4.CObj()), (*int32)(unsafe.Pointer(sa)), int8(lvl)))
}

func Nox_xxx_castToxicCloud_52DB60(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(nox_xxx_castToxicCloud_52DB60(int32(spellID), spellPtrI32(a2.CObj()), asObjectC(a3), spellPtrI32(a4.CObj()), sa))
}

func Sub_52CCD0(spellID spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int {
	return int(sub_52CCD0(int32(spellID), spellPtrI32(a2.CObj()), spellPtrI32(a3.CObj())))
}

// Canonical permanent descriptors for server.DurSpell Create/Update/Destroy callbacks.
var (
	durSpellFuncBlink2 = server.NewDurSpellFunc("nox_xxx_spellBlink2_530310", func(sp *server.DurSpell) int {
		return int(nox_xxx_spellBlink2_530310(sp))
	})
	durSpellFuncBlink1 = server.NewDurSpellFunc("nox_xxx_spellBlink1_530380", func(sp *server.DurSpell) int {
		return int(nox_xxx_spellBlink1_530380(sp))
	})
	durSpellFuncSub52F460 = server.NewDurSpellFunc("sub_52F460", func(sp *server.DurSpell) int {
		return int(sub_52F460(sp.C()))
	})
	durSpellFuncCharmCreature1 = server.NewDurSpellFunc("nox_xxx_charmCreature1_5011F0", func(sp *server.DurSpell) int {
		return int(nox_xxx_charmCreature1_5011F0((*int32)(sp.C())))
	})
	durSpellFuncCharmCreatureFinish = server.NewDurSpellFunc("nox_xxx_charmCreatureFinish_5013E0", func(sp *server.DurSpell) int {
		return int(nox_xxx_charmCreatureFinish_5013E0(sp))
	})
	durSpellDestroyCharmCreature2 = server.NewDurSpellDestroyFunc("nox_xxx_charmCreature2_501690", func(sp *server.DurSpell) {
		_ = nox_xxx_charmCreature2_501690(sp)
	})
	durSpellFuncTurnUndeadCreate = server.NewDurSpellFunc("nox_xxx_spellTurnUndeadCreate_531310", func(sp *server.DurSpell) int {
		return int(nox_xxx_spellTurnUndeadCreate_531310((*uint32)(sp.C())))
	})
	durSpellFuncTurnUndeadUpdate = server.NewDurSpellFunc("nox_xxx_spellTurnUndeadUpdate_531410", func(_ *server.DurSpell) int {
		return int(nox_xxx_spellTurnUndeadUpdate_531410())
	})
	durSpellDestroyTurnUndeadDelete = server.NewDurSpellDestroyFunc("nox_xxx_spellTurnUndeadDelete_531420", func(sp *server.DurSpell) {
		_ = nox_xxx_spellTurnUndeadDelete_531420(spellPtrI32(sp.C()))
	})
	durSpellFuncDrainMana = server.NewDurSpellFunc("nox_xxx_spellDrainMana_52E210", func(sp *server.DurSpell) int {
		return int(nox_xxx_spellDrainMana_52E210(sp.C()))
	})
	durSpellFuncEnergyBoltStop = server.NewDurSpellFunc("nox_xxx_spellEnergyBoltStop_52E820", func(sp *server.DurSpell) int {
		return int(nox_xxx_spellEnergyBoltStop_52E820(spellPtrI32(sp.C())))
	})
	durSpellFuncEnergyBoltTick = server.NewDurSpellFunc("nox_xxx_spellEnergyBoltTick_52E850", func(sp *server.DurSpell) int {
		return int(nox_xxx_spellEnergyBoltTick_52E850(sp.C()))
	})
	durSpellDestroyNullsub29 = server.NewDurSpellDestroyFunc("nullsub_29", func(_ *server.DurSpell) {
		nullsub_29()
	})
	durSpellFuncFirewalkTick = server.NewDurSpellFunc("nox_xxx_firewalkTick_52ED40", func(sp *server.DurSpell) int {
		return int(nox_xxx_firewalkTick_52ED40((*float32)(sp.C())))
	})
	durSpellFuncSub52EF30 = server.NewDurSpellFunc("sub_52EF30", func(sp *server.DurSpell) int {
		return int(sub_52EF30(sp))
	})
	durSpellFuncSub52EFD0 = server.NewDurSpellFunc("sub_52EFD0", func(sp *server.DurSpell) int {
		return int(sub_52EFD0(spellPtrI32(sp.C())))
	})
	durSpellDestroySub52F1D0 = server.NewDurSpellDestroyFunc("sub_52F1D0", func(sp *server.DurSpell) {
		_ = sub_52F1D0(spellPtrI32(sp.C()))
	})
	durSpellFuncSub52F220 = server.NewDurSpellFunc("sub_52F220", func(sp *server.DurSpell) int {
		return int(sub_52F220((*int32)(sp.C())))
	})
	durSpellFuncSub52F2E0 = server.NewDurSpellFunc("sub_52F2E0", func(sp *server.DurSpell) int {
		return int(sub_52F2E0(sp.C()))
	})
	durSpellFuncOnStartLightning = server.NewDurSpellFunc("nox_xxx_onStartLightning_52F820", func(sp *server.DurSpell) int {
		return int(nox_xxx_onStartLightning_52F820(spellPtrI32(sp.C())))
	})
	durSpellFuncOnFrameLightning = server.NewDurSpellFunc("nox_xxx_onFrameLightning_52F8A0", func(sp *server.DurSpell) int {
		return int(nox_xxx_onFrameLightning_52F8A0(sp.C()))
	})
	durSpellDestroySub530100 = server.NewDurSpellDestroyFunc("sub_530100", func(sp *server.DurSpell) {
		_ = sub_530100(sp)
	})
	durSpellFuncCastShield1 = server.NewDurSpellFunc("nox_xxx_castShield1_52F5A0", func(sp *server.DurSpell) int {
		return int(nox_xxx_castShield1_52F5A0(sp))
	})
	durSpellFuncSub52F650 = server.NewDurSpellFunc("sub_52F650", func(sp *server.DurSpell) int {
		return int(sub_52F650(sp))
	})
	durSpellDestroySub52F670 = server.NewDurSpellDestroyFunc("sub_52F670", func(sp *server.DurSpell) {
		_ = sub_52F670(sp)
	})
	durSpellFuncCreateMoonglow = server.NewDurSpellFunc("nox_xxx_spellCreateMoonglow_531A00", func(sp *server.DurSpell) int {
		return int(nox_xxx_spellCreateMoonglow_531A00(sp))
	})
	durSpellDestroySub531AF0 = server.NewDurSpellDestroyFunc("sub_531AF0", func(sp *server.DurSpell) {
		_ = sub_531AF0(sp)
	})
	durSpellFuncManaBomb = server.NewDurSpellFunc("nox_xxx_manaBomb_530F90", func(sp *server.DurSpell) int {
		return int(nox_xxx_manaBomb_530F90(sp))
	})
	durSpellFuncManaBombBoom = server.NewDurSpellFunc("nox_xxx_manaBombBoom_5310C0", func(sp *server.DurSpell) int {
		return int(nox_xxx_manaBombBoom_5310C0(sp))
	})
	durSpellDestroySub531290 = server.NewDurSpellDestroyFunc("sub_531290", func(sp *server.DurSpell) {
		_ = sub_531290(spellPtrI32(sp.C()))
	})
	durSpellFuncPlasmaSmth = server.NewDurSpellFunc("nox_xxx_plasmaSmth_531580", func(sp *server.DurSpell) int {
		return int(nox_xxx_plasmaSmth_531580(spellPtrI32(sp.C())))
	})
	durSpellFuncPlasmaShot = server.NewDurSpellFunc("nox_xxx_plasmaShot_531600", func(sp *server.DurSpell) int {
		return int(nox_xxx_plasmaShot_531600(spellPtrI32(sp.C())))
	})
	durSpellDestroySub5319E0 = server.NewDurSpellDestroyFunc("sub_5319E0", func(sp *server.DurSpell) {
		_ = sub_5319E0(sp)
	})
	durSpellFuncSub531490 = server.NewDurSpellFunc("sub_531490", func(sp *server.DurSpell) int {
		return int(sub_531490(sp))
	})
	durSpellFuncSub5314F0 = server.NewDurSpellFunc("sub_5314F0", func(sp *server.DurSpell) int {
		return int(sub_5314F0(spellPtrI32(sp.C())))
	})
	durSpellDestroySub531560 = server.NewDurSpellDestroyFunc("sub_531560", func(sp *server.DurSpell) {
		_ = sub_531560(sp)
	})
	durSpellFuncSummonStart = server.NewDurSpellFunc("nox_xxx_summonStart_500DA0", func(sp *server.DurSpell) int {
		return int(nox_xxx_summonStart_500DA0(spellPtrI32(sp.C())))
	})
	durSpellFuncSummonFinish = server.NewDurSpellFunc("nox_xxx_summonFinish_5010D0", func(sp *server.DurSpell) int {
		return int(nox_xxx_summonFinish_5010D0((*summonSpellData)(sp.C())))
	})
	durSpellDestroySummonCancel = server.NewDurSpellDestroyFunc("nox_xxx_summonCancel_5011C0", func(sp *server.DurSpell) {
		nox_xxx_summonCancel_5011C0((*summonCancel90)(sp.C()))
	})
	durSpellFuncSub530CA0 = server.NewDurSpellFunc("sub_530CA0", func(sp *server.DurSpell) int {
		return int(sub_530CA0(sp))
	})
	durSpellFuncSub530D30 = server.NewDurSpellFunc("sub_530D30", func(sp *server.DurSpell) int {
		return int(sub_530D30(sp))
	})
	durSpellFuncTagCreature = server.NewDurSpellFunc("nox_xxx_spellTagCreature_530160", func(sp *server.DurSpell) int {
		return int(nox_xxx_spellTagCreature_530160(sp))
	})
	durSpellFuncSub530250 = server.NewDurSpellFunc("sub_530250", func(sp *server.DurSpell) int {
		return int(sub_530250(sp))
	})
	durSpellDestroySub530270 = server.NewDurSpellDestroyFunc("sub_530270", func(sp *server.DurSpell) {
		_ = sub_530270(sp)
	})
	durSpellFuncSub5305D0 = server.NewDurSpellFunc("sub_5305D0", func(sp *server.DurSpell) int {
		return int(sub_5305D0(sp))
	})
	durSpellFuncSub530650 = server.NewDurSpellFunc("sub_530650", func(sp *server.DurSpell) int {
		return int(sub_530650(sp))
	})
	durSpellFuncCastTele = server.NewDurSpellFunc("nox_xxx_castTele_530820", func(sp *server.DurSpell) int {
		return int(nox_xxx_castTele_530820(sp))
	})
	durSpellFuncSub530880 = server.NewDurSpellFunc("sub_530880", func(sp *server.DurSpell) int {
		return int(sub_530880(sp))
	})
	durSpellFuncExecdur = server.NewDurSpellFunc("sub_530A30_spell_execdur", func(sp *server.DurSpell) int {
		return int(sub_530A30_spell_execdur(spellPtrI32(sp.C())))
	})
	durSpellFuncCastTTT = server.NewDurSpellFunc("nox_xxx_castTTT_530B70", func(sp *server.DurSpell) int {
		return int(nox_xxx_castTTT_530B70(sp))
	})
	durSpellFuncWallCreate = server.NewDurSpellFunc("nox_xxx_spellWallCreate_4FFA90", func(sp *server.DurSpell) int {
		return nox_xxx_spellWallCreate_4FFA90(sp)
	})
	durSpellFuncWallUpdate = server.NewDurSpellFunc("nox_xxx_spellWallUpdate_500070", func(sp *server.DurSpell) int {
		return nox_xxx_spellWallUpdate_500070(sp)
	})
	durSpellDestroyWallDestroy = server.NewDurSpellDestroyFunc("nox_xxx_spellWallDestroy_500080", func(sp *server.DurSpell) {
		nox_xxx_spellWallDestroy_500080(sp)
	})
)

func Get_nox_xxx_spellBlink2_530310() *server.DurSpellFunc {
	return durSpellFuncBlink2
}

func Get_nox_xxx_spellBlink1_530380() *server.DurSpellFunc {
	return durSpellFuncBlink1
}

func Get_sub_52F460() *server.DurSpellFunc {
	return durSpellFuncSub52F460
}

func Get_nox_xxx_charmCreature1_5011F0() *server.DurSpellFunc {
	return durSpellFuncCharmCreature1
}

func Get_nox_xxx_charmCreatureFinish_5013E0() *server.DurSpellFunc {
	return durSpellFuncCharmCreatureFinish
}

func Get_nox_xxx_charmCreature2_501690() *server.DurSpellDestroyFunc {
	return durSpellDestroyCharmCreature2
}

func Get_nox_xxx_spellTurnUndeadCreate_531310() *server.DurSpellFunc {
	return durSpellFuncTurnUndeadCreate
}

func Get_nox_xxx_spellTurnUndeadUpdate_531410() *server.DurSpellFunc {
	return durSpellFuncTurnUndeadUpdate
}

func Get_nox_xxx_spellTurnUndeadDelete_531420() *server.DurSpellDestroyFunc {
	return durSpellDestroyTurnUndeadDelete
}

func Get_nox_xxx_spellDrainMana_52E210() *server.DurSpellFunc {
	return durSpellFuncDrainMana
}

func Get_nox_xxx_spellEnergyBoltStop_52E820() *server.DurSpellFunc {
	return durSpellFuncEnergyBoltStop
}

func Get_nox_xxx_spellEnergyBoltTick_52E850() *server.DurSpellFunc {
	return durSpellFuncEnergyBoltTick
}

func Get_nullsub_29() *server.DurSpellDestroyFunc {
	return durSpellDestroyNullsub29
}

func Get_nox_xxx_firewalkTick_52ED40() *server.DurSpellFunc {
	return durSpellFuncFirewalkTick
}

func Get_sub_52EF30() *server.DurSpellFunc {
	return durSpellFuncSub52EF30
}

func Get_sub_52EFD0() *server.DurSpellFunc {
	return durSpellFuncSub52EFD0
}

func Get_sub_52F1D0() *server.DurSpellDestroyFunc {
	return durSpellDestroySub52F1D0
}

func Get_sub_52F220() *server.DurSpellFunc {
	return durSpellFuncSub52F220
}

func Get_sub_52F2E0() *server.DurSpellFunc {
	return durSpellFuncSub52F2E0
}

func Get_nox_xxx_onStartLightning_52F820() *server.DurSpellFunc {
	return durSpellFuncOnStartLightning
}

func Get_nox_xxx_onFrameLightning_52F8A0() *server.DurSpellFunc {
	return durSpellFuncOnFrameLightning
}

func Get_sub_530100() *server.DurSpellDestroyFunc {
	return durSpellDestroySub530100
}

func Get_nox_xxx_castShield1_52F5A0() *server.DurSpellFunc {
	return durSpellFuncCastShield1
}

func Get_sub_52F650() *server.DurSpellFunc {
	return durSpellFuncSub52F650
}

func Get_sub_52F670() *server.DurSpellDestroyFunc {
	return durSpellDestroySub52F670
}

func Get_nox_xxx_spellCreateMoonglow_531A00() *server.DurSpellFunc {
	return durSpellFuncCreateMoonglow
}

func Get_sub_531AF0() *server.DurSpellDestroyFunc {
	return durSpellDestroySub531AF0
}

func Get_nox_xxx_manaBomb_530F90() *server.DurSpellFunc {
	return durSpellFuncManaBomb
}

func Get_nox_xxx_manaBombBoom_5310C0() *server.DurSpellFunc {
	return durSpellFuncManaBombBoom
}

func Get_sub_531290() *server.DurSpellDestroyFunc {
	return durSpellDestroySub531290
}

func Get_nox_xxx_plasmaSmth_531580() *server.DurSpellFunc {
	return durSpellFuncPlasmaSmth
}

func Get_nox_xxx_plasmaShot_531600() *server.DurSpellFunc {
	return durSpellFuncPlasmaShot
}

func Get_sub_5319E0() *server.DurSpellDestroyFunc {
	return durSpellDestroySub5319E0
}

func Get_sub_531490() *server.DurSpellFunc {
	return durSpellFuncSub531490
}

func Get_sub_5314F0() *server.DurSpellFunc {
	return durSpellFuncSub5314F0
}

func Get_sub_531560() *server.DurSpellDestroyFunc {
	return durSpellDestroySub531560
}

func Get_nox_xxx_summonStart_500DA0() *server.DurSpellFunc {
	return durSpellFuncSummonStart
}

func Get_nox_xxx_summonFinish_5010D0() *server.DurSpellFunc {
	return durSpellFuncSummonFinish
}

func Get_nox_xxx_summonCancel_5011C0() *server.DurSpellDestroyFunc {
	return durSpellDestroySummonCancel
}

func Get_sub_530CA0() *server.DurSpellFunc {
	return durSpellFuncSub530CA0
}

func Get_sub_530D30() *server.DurSpellFunc {
	return durSpellFuncSub530D30
}

func Get_nox_xxx_spellTagCreature_530160() *server.DurSpellFunc {
	return durSpellFuncTagCreature
}

func Get_sub_530250() *server.DurSpellFunc {
	return durSpellFuncSub530250
}

func Get_sub_530270() *server.DurSpellDestroyFunc {
	return durSpellDestroySub530270
}

func Get_sub_5305D0() *server.DurSpellFunc {
	return durSpellFuncSub5305D0
}

func Get_sub_530650() *server.DurSpellFunc {
	return durSpellFuncSub530650
}

func Get_nox_xxx_castTele_530820() *server.DurSpellFunc {
	return durSpellFuncCastTele
}

func Get_sub_530880() *server.DurSpellFunc {
	return durSpellFuncSub530880
}

func Get_sub_530A30_spell_execdur() *server.DurSpellFunc {
	return durSpellFuncExecdur
}

func Get_nox_xxx_castTTT_530B70() *server.DurSpellFunc {
	return durSpellFuncCastTTT
}

func Get_nox_xxx_spellWallCreate_4FFA90() *server.DurSpellFunc {
	return durSpellFuncWallCreate
}

func Get_nox_xxx_spellWallUpdate_500070() *server.DurSpellFunc {
	return durSpellFuncWallUpdate
}

func Get_nox_xxx_spellWallDestroy_500080() *server.DurSpellDestroyFunc {
	return durSpellDestroyWallDestroy
}
