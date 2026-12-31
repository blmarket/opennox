package opennox

import (
	"bytes"
	"fmt"
	"image"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

func buildAllSpellsYAML() string {
	var b strings.Builder
	for i := spell.ID(1); i < server.SpellsMax; i++ {
		name := i.String()
		if !strings.HasPrefix(name, "SPELL_") {
			continue
		}
		fmt.Fprintf(&b, "- name: %s\n", name)
		fmt.Fprintf(&b, "  title: %s_Title\n", name)
		fmt.Fprintf(&b, "  desc: %s_Desc\n", name)
		if i == spell.SPELL_MAGIC_MISSILE {
			b.WriteString("  cast_sound: MagicMissileCast\n")
		}
	}
	return b.String()
}

func TestDifferentialSpellsCoreAndAccept(t *testing.T) {
	balYml := `AnchorEnchantDuration: 100
FearEnchantDuration: 100
HasteEnchantDuration: 100
InfravisionEnchantDuration: 100
InvisibilityEnchantDuration: 100
InvulnerabilityEnchantDuration: 100
LightEnchantDuration: 100
ProtectElectricityEnchantDuration: 100
ProtectPoisonEnchantDuration: 100
ProtectFireEnchantDuration: 100
RunEnchantDuration: 100
SlowEnchantDuration: 100
VampirismEnchantDuration: 100
CounterspellRange: 200
DeathRayDamage: 40
DeathRayInRadius: 10
DeathRayOutRadius: 30
PlasmaSearchTime: 20
MagicMissileCount: [1, 2, 3, 4, 5]
MaxTrapCount: 3
`
	env := setupDiffSpellEnv(t, balYml, buildAllSpellsYAML())
	s := env.s
	s.Spells.DefByInd(spell.SPELL_ANCHOR).Def.Flags |= things.SpellFlagUnk8 | things.SpellOffensive | things.SpellTargeted
	s.Spells.DefByInd(spell.SPELL_BLIND).Def.Flags |= things.SpellCanCounter | things.SpellOffensive
	s.Spells.DefByInd(spell.SPELL_CHAIN_LIGHTNING).Def.Flags |= things.SpellCanCounter | things.SpellOffensive
	s.Spells.DefByInd(spell.SPELL_HASTE).Def.Flags |= things.SpellCanCounter

	// Spell metadata lookups (missing, invalid, valid).
	if title, ok := nox_xxx_spellTitle_424930(0); ok || title != "" {
		t.Fatalf("spellTitle(0) = (%q, %v)", title, ok)
	}
	if title, ok := nox_xxx_spellTitle_424930(int(spell.SPELL_FIREBALL)); !ok || title == "" {
		t.Fatalf("spellTitle(FIREBALL) = (%q, %v)", title, ok)
	}
	if desc, ok := nox_xxx_spellDescription_424A30(0); ok || desc != "" {
		t.Fatalf("spellDescription(0) = (%q, %v)", desc, ok)
	}
	if desc, ok := nox_xxx_spellDescription_424A30(int(spell.SPELL_FIREBALL)); !ok || desc == "" {
		t.Fatalf("spellDescription(FIREBALL) = (%q, %v)", desc, ok)
	}
	if nox_xxx_spellIcon_424A90(0) != nil || nox_xxx_spellIcon_424A90(int(spell.SPELL_FIREBALL)) != nil {
		t.Fatalf("spellIcon mismatch")
	}
	if nox_xxx_spellIconHighlight_424AB0(0) != nil || nox_xxx_spellIconHighlight_424AB0(int(spell.SPELL_FIREBALL)) != nil {
		t.Fatalf("spellIconHighlight mismatch")
	}

	// nox_xxx_allocSpellRelatedArrays_4FC9B0 error when ImaginaryCaster missing, then success & free.
	if err := nox_xxx_allocSpellRelatedArrays_4FC9B0(); err == nil {
		t.Fatalf("expected error without ImaginaryCaster type")
	}
	for _, nm := range []string{"ImaginaryCaster", "MagicMissile", "SmallFist", "MediumFist", "LargeFist", "DeathBall", "Meteor", "Pixie"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: nm}); err != nil {
			t.Fatalf("ReadObjectType(%s): %v", nm, err)
		}
	}
	mmType := s.Types.ByID("MagicMissile")
	mmUD, _ := alloc.Malloc(unsafe.Sizeof(server.MissileUpdateData{}))
	mmType.UpdateData = mmUD
	mmType.UpdateDataSize = unsafe.Sizeof(server.MissileUpdateData{})
	s.Spells.DefByInd(spell.SPELL_MAGIC_MISSILE).Def.Missiles = new(things.MissilesSpellConf)
	s.Spells.DefByInd(spell.SPELL_MAGIC_MISSILE).Def.Missiles.SetDefaults()
	if err := nox_xxx_allocSpellRelatedArrays_4FC9B0(); err != nil {
		t.Fatalf("allocSpellRelatedArrays: %v", err)
	}
	t.Cleanup(func() {
		if nox_xxx_imagCasterUnit_1569664 != nil {
			nox_xxx_freeSpellRelated_4FCA80()
		}
	})
	nox_xxx_freeSpellRelated_4FCA80()
	if nox_xxx_imagCasterUnit_1569664 != nil {
		t.Fatalf("expected imagCaster cleared after free")
	}
	// Re-allocate so spellBookReact works cleanly.
	if err := nox_xxx_allocSpellRelatedArrays_4FC9B0(); err != nil {
		t.Fatalf("re-allocSpellRelatedArrays: %v", err)
	}

	// Award all beast scrolls, spells, warrior abilities, single spell.
	pWiz, wiz := setupDiffPlayerWithUnit(t, s, 0, "Wiz", player.Wizard, types.Ptf(200, 200))
	pCon, _ := setupDiffPlayerWithUnit(t, s, 1, "Con", player.Conjurer, types.Ptf(220, 200))
	pWar, war := setupDiffPlayerWithUnit(t, s, 2, "War", player.Warrior, types.Ptf(240, 200))
	s.Players.SetHost(pWiz, wiz)

	noxflags.SetEngine(noxflags.EngineAdmin)
	nox_xxx_spellAwardAll1_4EFD80(pWiz)
	if pWiz.BeastScrollLvl[1] != 1 {
		t.Fatalf("expected beast scroll enabled")
	}
	nox_xxx_spellAwardAll2_4EFC80(pWiz)
	if pWiz.SpellLvl[spell.SPELL_FIREBALL] != 3 {
		t.Fatalf("expected spell lvl 3, got %d", pWiz.SpellLvl[spell.SPELL_FIREBALL])
	}
	serverSetAllSpells(pWiz, true, 5)
	if pWiz.SpellLvl[spell.SPELL_FIREBALL] != 5 {
		t.Fatalf("expected spell lvl 5, got %d", pWiz.SpellLvl[spell.SPELL_FIREBALL])
	}
	nox_xxx_spellAwardAll3_4EFE10(pWiz) // non-warrior early return
	nox_xxx_spellAwardAll3_4EFE10(pWar)
	if pWar.SpellLvl[1] != 5 {
		t.Fatalf("expected warrior ability lvl 5, got %d", pWar.SpellLvl[1])
	}
	serverSetAllWarriorAbilities(pWar, true, 2)
	if pWar.SpellLvl[1] != 2 {
		t.Fatalf("expected warrior ability lvl 2, got %d", pWar.SpellLvl[1])
	}
	serverSetAllWarriorAbilities(pWar, false, 0)
	if pWar.SpellLvl[1] != 0 {
		t.Fatalf("expected warrior ability lvl 0, got %d", pWar.SpellLvl[1])
	}

	// Quest mode disabling spells grants defaults for Wizard & Conjurer.
	noxflags.UnsetEngine(noxflags.EngineAdmin)
	noxflags.SetGame(noxflags.GameModeQuest)
	nox_xxx_spellAwardAll1_4EFD80(pWiz)
	serverSetAllSpells(pWiz, false, 0)
	serverSetAllSpells(pCon, false, 0)
	noxflags.UnsetGame(noxflags.GameModeQuest)

	// serverSetSpell invalid & valid.
	serverSetSpell(pWiz, spell.SPELL_INVALID, 2)
	serverSetSpell(pWiz, spell.SPELL_HASTE, 4)
	if pWiz.SpellLvl[spell.SPELL_HASTE] != 4 {
		t.Fatalf("serverSetSpell HASTE = %d, want 4", pWiz.SpellLvl[spell.SPELL_HASTE])
	}

	// nox_xxx_spellBookReact_4FCB70.
	nox_xxx_spellBookReact_4FCB70()

	// Nox_xxx_spellAccept4FD400 early guards.
	sa := &server.SpellAcceptArg{Obj: wiz, Pos: wiz.Pos()}
	if s.Nox_xxx_spellAccept4FD400(0, wiz, wiz, wiz, sa, 1) {
		t.Fatalf("expected false for spellID=0")
	}
	if s.Nox_xxx_spellAccept4FD400(spell.SPELL_HASTE, wiz, nil, wiz, sa, 1) {
		t.Fatalf("expected false for obj3=nil")
	}
	if s.Nox_xxx_spellAccept4FD400(spell.SPELL_HASTE, nil, wiz, wiz, sa, 1) {
		t.Fatalf("expected false for a2=nil")
	}
	if s.Nox_xxx_spellAccept4FD400(spell.SPELL_HASTE, wiz, wiz, wiz, nil, 1) {
		t.Fatalf("expected false for sa=nil")
	}
	if s.Nox_xxx_spellAccept4FD400(spell.ID(999), wiz, wiz, wiz, sa, 1) {
		t.Fatalf("expected false for unknown spell")
	}
	// SpellFlagUnk8 + non-unit target -> returns false.
	nonUnit := diffNewServerObj(s)
	nonUnit.ObjClass = object.ClassWeapon
	if s.Nox_xxx_spellAccept4FD400(spell.SPELL_ANCHOR, wiz, wiz, wiz, &server.SpellAcceptArg{Obj: nonUnit}, 1) {
		t.Fatalf("expected false for SpellFlagUnk8 on non-unit")
	}
	// gameCaptureMagic returning 0 -> SoundPermanentFizzle + false.
	// Spell has flag 0x80000 and player has WeaponEquip&1 != 0 in CTF mode.
	s.Spells.DefByInd(spell.SPELL_HASTE).Def.Flags |= things.SpellFlags(0x80000)
	noxflags.SetGame(noxflags.GameModeCTF)
	pWiz.WeaponEquip = 1
	if s.Nox_xxx_spellAccept4FD400(spell.SPELL_HASTE, wiz, wiz, wiz, sa, 1) {
		t.Fatalf("expected false when gameCaptureMagic returns 0")
	}
	pWiz.WeaponEquip = 0
	noxflags.UnsetGame(noxflags.GameModeCTF)
	s.Spells.DefByInd(spell.SPELL_HASTE).Def.Flags &^= things.SpellFlags(0x80000)

	// Default switch case (unsupported effectID) returns true.
	s.Spells.DefByInd(spell.SPELL_HASTE).Effect = spell.ID(9999)
	if !s.Nox_xxx_spellAccept4FD400(spell.SPELL_HASTE, wiz, wiz, wiz, sa, 1) {
		t.Fatalf("expected true for default effectID")
	}
	s.Spells.DefByInd(spell.SPELL_HASTE).Effect = spell.SPELL_HASTE

	// lvl > 5 clamping + fnc returning 0 (SoundPermanentFizzle) using SPELL_HASTE with sa.Obj == nil.
	if s.Nox_xxx_spellAccept4FD400(spell.SPELL_HASTE, wiz, wiz, wiz, &server.SpellAcceptArg{Obj: nil}, 9) {
		t.Fatalf("expected false when castHaste gets nil target")
	}

	// Cover ALL duration spell switch cases in Nox_xxx_spellAccept4FD400 safely by passing a dead obj3
	// (and sa.Obj == nil for SHIELD/MOONGLOW/OVAL_SHIELD), so duration.New returns false immediately without
	// invoking legacy blob Create callbacks!
	deadObj := diffNewServerObj(s)
	deadObj.ObjFlags = object.FlagDead
	deadObj.TypeInd = 1 // != GlyphID
	nilSA := &server.SpellAcceptArg{Obj: nil, Pos: types.Ptf(200, 200)}
	durSpells := []spell.ID{
		spell.SPELL_BLINK,
		spell.SPELL_CHANNEL_LIFE,
		spell.SPELL_CHARM,
		spell.SPELL_TURN_UNDEAD,
		spell.SPELL_DRAIN_MANA,
		spell.SPELL_LIGHTNING,
		spell.SPELL_FIREWALK,
		spell.SPELL_FORCE_OF_NATURE,
		spell.SPELL_GREATER_HEAL,
		spell.SPELL_CHAIN_LIGHTNING,
		spell.SPELL_SHIELD,
		spell.SPELL_MOONGLOW,
		spell.SPELL_MANA_BOMB,
		spell.SPELL_PLASMA,
		spell.SPELL_OVAL_SHIELD,
		spell.SPELL_SUMMON_BAT,
		spell.SPELL_SWAP,
		spell.SPELL_TAG,
		spell.SPELL_TELEPORT_TO_MARK_1,
		spell.SPELL_TELEPORT_POP,
		spell.SPELL_TELEPORT_TO_TARGET,
		spell.SPELL_WALL,
	}
	for _, spID := range durSpells {
		if s.Nox_xxx_spellAccept4FD400(spID, wiz, deadObj, deadObj, nilSA, 1) {
			t.Fatalf("expected false for dead caster on duration spell %v", spID)
		}
	}

	// Wire scorch type ID so castDeathRay -> Nox_xxx_sMakeScorch_537AF0 creates a valid object.
	saveMemmapBytes(t, 0x5D4594, 2488636, 4)
	saveMemmapBytes(t, 0x587000, 276828, 24)
	*memmap.PtrUint32(0x5D4594, 2488636) = 1
	scorchInd := uint32(s.Types.IndByID("ImaginaryCaster"))
	*memmap.PtrUint32(0x587000, 276828) = scorchInd
	*memmap.PtrUint32(0x587000, 276836) = scorchInd
	*memmap.PtrUint32(0x587000, 276844) = scorchInd

	// Cover all Go-implemented instant spell switch cases.
	goInstant := []spell.ID{
		spell.SPELL_ANCHOR,
		spell.SPELL_BLIND,
		spell.SPELL_COUNTERSPELL,
		spell.SPELL_DEATH,
		spell.SPELL_DEATH_RAY,
		spell.SPELL_DETECT_MAGIC,
		spell.SPELL_DETONATE_GLYPHS,
		spell.SPELL_FEAR,
		spell.SPELL_FREEZE,
		spell.SPELL_GLYPH,
		spell.SPELL_HASTE,
		spell.SPELL_INFRAVISION,
		spell.SPELL_INVISIBILITY,
		spell.SPELL_INVULNERABILITY,
		spell.SPELL_LIGHT,
		spell.SPELL_MAGIC_MISSILE,
		spell.SPELL_NULLIFY,
		spell.SPELL_PROTECTION_FROM_ELECTRICITY,
		spell.SPELL_PROTECTION_FROM_FIRE,
		spell.SPELL_PROTECTION_FROM_POISON,
		spell.SPELL_RUN,
		spell.SPELL_SLOW,
		spell.SPELL_VAMPIRISM,
		spell.SPELL_VILLAIN,
	}
	for _, spID := range goInstant {
		_ = s.Nox_xxx_spellAccept4FD400(spID, wiz, wiz, wiz, sa, 1)
	}

	// Cover all legacy instant spell switch cases.
	legacyInstant := []spell.ID{
		spell.SPELL_ARACHNAPHOBIA,
		spell.SPELL_BURN,
		spell.SPELL_CLEANSING_FLAME,
		spell.SPELL_CONFUSE,
		spell.SPELL_CURE_POISON,
		spell.SPELL_EARTHQUAKE,
		spell.SPELL_FIREBALL,
		spell.SPELL_FIST,
		spell.SPELL_FUMBLE,
		spell.SPELL_INVERSION,
		spell.SPELL_LESSER_HEAL,
		spell.SPELL_LOCK,
		spell.SPELL_MARK,
		spell.SPELL_MARK_1,
		spell.SPELL_METEOR,
		spell.SPELL_METEOR_SHOWER,
		spell.SPELL_PIXIE_SWARM,
		spell.SPELL_POISON,
		spell.SPELL_PULL,
		spell.SPELL_PUSH,
		spell.SPELL_RESTORE_HEALTH,
		spell.SPELL_RESTORE_MANA,
		spell.SPELL_SHOCK,
		spell.SPELL_STUN,
		spell.SPELL_TELEKINESIS,
		spell.SPELL_TOXIC_CLOUD,
		spell.SPELL_TRIGGER_GLYPH,
	}
	for _, spID := range legacyInstant {
		func() {
			defer func() { _ = recover() }()
			_ = s.Nox_xxx_spellAccept4FD400(spID, wiz, wiz, wiz, nilSA, 1)
		}()
	}

	// castSpellBy, nox_xxx_castSpellByUser_4FDD20 (returns 1 and 0), castSpell (offensive + targeted fly).
	asObjectS(wiz).ApplyEnchant(server.ENCHANT_INVISIBLE, 100, 1)
	asObjectS(wiz).ApplyEnchant(server.ENCHANT_INVULNERABLE, 100, 1)
	if !s.castSpellBy(spell.SPELL_BLIND, 1, wiz, war, war.Pos()) {
		t.Fatalf("castSpellBy BLIND failed")
	}
	if wiz.HasEnchant(server.ENCHANT_INVISIBLE) || wiz.HasEnchant(server.ENCHANT_INVULNERABLE) {
		t.Fatalf("offensive castSpell did not disable invis/invuln")
	}
	// Targeted spell with u != a3.Obj calls createSpellFly and returns true.
	if !s.castSpellBy(spell.SPELL_ANCHOR, 1, wiz, war, war.Pos()) {
		t.Fatalf("castSpellBy targeted ANCHOR failed")
	}
	// nox_xxx_castSpellByUser_4FDD20 with lvl=-1 (auto power): success (1) and failure (0).
	if got := nox_xxx_castSpellByUser_4FDD20(int(spell.SPELL_HASTE), wiz, unsafe.Pointer(sa)); got != 1 {
		t.Fatalf("castSpellByUser HASTE = %d, want 1", got)
	}
	if got := nox_xxx_castSpellByUser_4FDD20(int(spell.SPELL_INVALID), wiz, unsafe.Pointer(sa)); got != 0 {
		t.Fatalf("castSpellByUser INVALID = %d, want 0", got)
	}
}

func TestDifferentialSpellsDuration(t *testing.T) {
	spellsYml := `- name: SPELL_HASTE
  cast_sound: HasteCast
  off_sound: HasteOff
- name: SPELL_PLASMA
  flags: [TARGETED]
  on_sound: PlasmaOn
  off_sound: PlasmaOff
- name: SPELL_CHAIN_LIGHTNING
`
	env := setupDiffSpellEnv(t, "", spellsYml)
	s := env.s
	dur := &s.spells.duration

	if err := s.Types.ReadObjectType(&things.Thing{Name: "Glyph"}); err != nil {
		t.Fatalf("ReadObjectType Glyph: %v", err)
	}
	glyphID := s.Types.GlyphID()

	_, pPlr := setupDiffPlayerWithUnit(t, s, 0, "Wiz", player.Wizard, types.Ptf(200, 200))
	_, pWar := setupDiffPlayerWithUnit(t, s, 1, "War", player.Warrior, types.Ptf(210, 200))
	mon := diffNewServerObj(s)
	mon.ObjClass = object.ClassMonster
	monMud, freeMonMud := alloc.New(server.MonsterUpdateData{})
	t.Cleanup(freeMonMud)
	mon.UpdateData = unsafe.Pointer(monMud)
	glyph := diffNewServerObj(s)
	glyph.TypeInd = uint16(glyphID)
	glyph.PosVec = types.Ptf(250, 250)

	sa := &server.SpellAcceptArg{Obj: pPlr, Pos: pPlr.Pos()}

	// New guards: u2==nil, u2 dead with non-glyph u3.
	if dur.New(spell.SPELL_HASTE, pPlr, nil, pPlr, sa, 1, nil, nil, nil, 10) {
		t.Fatalf("New with u2=nil should fail")
	}
	pPlr.ObjFlags |= object.FlagDead
	if dur.New(spell.SPELL_HASTE, pPlr, pPlr, pPlr, sa, 1, nil, nil, nil, 10) {
		t.Fatalf("New with dead u2 and non-glyph u3 should fail")
	}
	pPlr.ObjFlags &^= object.FlagDead

	// New with SPELL_PLASMA (SpellTargeted -> GetOnSound) and duplicate PLASMA hitting Sub4FEE50 early return true!
	if !dur.New(spell.SPELL_PLASMA, pPlr, pPlr, pPlr, sa, 1, nil, nil, nil, 10) {
		t.Fatalf("New PLASMA failed")
	}
	if !dur.New(spell.SPELL_PLASMA, pPlr, pPlr, pPlr, sa, 1, nil, nil, nil, 10) {
		t.Fatalf("duplicate PLASMA should return true via Sub4FEE50")
	}

	// New with glyph u3 sets Flag20 = 1, Obj24 = glyph, Pos = glyph.Pos().
	var destroyed int
	dFn := server.NewDurSpellDestroyFunc("test_dur_destroy", func(sp *server.DurSpell) { destroyed++ })
	if !dur.New(spell.SPELL_HASTE, pPlr, pPlr, glyph, sa, 1, nil, nil, dFn, 5) {
		t.Fatalf("New with glyph failed")
	}
	if dur.List.Flag20 != 1 || dur.List.Obj24 != glyph {
		t.Fatalf("glyph dur spell fields mismatch")
	}

	// New with CallCreate returning non-zero -> cancels spell and returns false!
	failCreate := server.NewDurSpellFunc("test_fail_create", func(sp *server.DurSpell) int { return 1 })
	if dur.New(spell.SPELL_HASTE, pPlr, mon, mon, sa, 1, failCreate, nil, nil, 5) {
		t.Fatalf("New with failing create should return false")
	}
	// Trigger onNewSpell cleanup of canceled spell via next New call.
	dur.onNewSpell()

	// spellCastByPlayer:
	// 1. Flag88&1 -> destroys (Monster caster exercises ClassMonster branch in destroyDurSpell).
	if !dur.New(spell.SPELL_HASTE, mon, mon, mon, sa, 1, nil, nil, dFn, 10) {
		t.Fatalf("New monster dur spell failed")
	}
	dur.CancelSpell(dur.List)
	dur.spellCastByPlayer()

	// 2. Player Warrior with AbilityBerserk active vs inactive in destroyDurSpell.
	s.Abils.GetFor(pWar).ExecList = &server.ExecAbilityClass{Abil: server.AbilityBerserk, Active: 1, Frame: 999}
	if !dur.New(spell.SPELL_HASTE, pWar, pWar, pWar, sa, 1, nil, nil, nil, 10) {
		t.Fatalf("New warrior dur spell failed")
	}
	dur.CancelSpell(dur.List)
	dur.spellCastByPlayer()
	s.Abils.GetFor(pWar).ExecList = nil

	// 3. Caster16 dead -> nil; Obj12 destroyed -> nil; Caster16==nil && Flag20==0 -> cancels.
	obj12 := diffNewServerObj(s)
	obj12.ObjFlags = object.FlagDestroyed
	casterTemp := diffNewServerObj(s)
	casterTemp.ObjClass = object.ClassPlayer
	pudTemp, freePudTemp := alloc.New(server.PlayerUpdateData{})
	t.Cleanup(freePudTemp)
	pudTemp.Player = pPlr.ControllingPlayer()
	casterTemp.UpdateData = unsafe.Pointer(pudTemp)
	if !dur.New(spell.SPELL_HASTE, obj12, casterTemp, casterTemp, sa, 1, nil, nil, nil, 50) {
		t.Fatalf("New temp spell failed")
	}
	casterTemp.ObjFlags |= object.FlagDead
	dur.spellCastByPlayer()
	// Next tick destroys it (Caster16 is nil).
	dur.spellCastByPlayer()

	// 4. Obj24 destroyed -> nil; Frame68 <= Frame -> cancels; Update != 0 -> cancels.
	updFail := server.NewDurSpellFunc("test_upd_fail", func(sp *server.DurSpell) int { return 1 })
	if !dur.New(spell.SPELL_HASTE, pPlr, pPlr, glyph, sa, 1, nil, updFail, nil, 100) {
		t.Fatalf("New glyph update spell failed")
	}
	glyph.ObjFlags |= object.FlagDestroyed
	dur.spellCastByPlayer() // clears Obj24 and calls updFail -> cancels
	dur.spellCastByPlayer() // destroys

	// Frame68 expiration.
	s.SetFrame(100)
	if !dur.New(spell.SPELL_HASTE, pPlr, pPlr, pPlr, sa, 1, nil, nil, nil, 5) {
		t.Fatalf("New expiring spell failed")
	}
	s.SetFrame(110)
	dur.spellCastByPlayer() // Frame68 (105) <= 110 -> cancels
	dur.spellCastByPlayer() // destroys (Wizard player exercises PlayerState13 in destroyDurSpell)

	// Exhaust 512-slot DurSpell allocator so New hits p == nil!
	dur.Sub4FE8A0(0)
	for i := 0; i < 512; i++ {
		if dur.NewRaw() == nil {
			t.Fatalf("unexpected nil DurSpell at %d", i)
		}
	}
	if dur.New(spell.SPELL_HASTE, pPlr, pPlr, pPlr, sa, 1, nil, nil, nil, 10) {
		t.Fatalf("expected New to fail when pool exhausted")
	}
	dur.Sub4FE8A0(0)
}

func TestDifferentialCounterDeathRayMissilesSummon(t *testing.T) {
	balYml := `CounterspellRange: 200
DeathRayDamage: 40
DeathRayInRadius: 10
DeathRayOutRadius: 30
MagicMissileCount: [2, 3, 4, 5, 6]
`
	spellsYml := `- name: SPELL_COUNTERSPELL
  cast_sound: CounterspellCast
- name: SPELL_HASTE
- name: SPELL_BLIND
- name: SPELL_CHAIN_LIGHTNING
- name: SPELL_DEATH_RAY
  cast_sound: DeathRayCast
- name: SPELL_MAGIC_MISSILE
  cast_sound: MagicMissileCast
`
	env := setupDiffSpellEnv(t, balYml, spellsYml)
	s := env.s
	c := env.c
	s.Spells.DefByInd(spell.SPELL_HASTE).Def.Flags |= things.SpellCanCounter
	s.Spells.DefByInd(spell.SPELL_BLIND).Def.Flags |= things.SpellCanCounter
	s.Spells.DefByInd(spell.SPELL_CHAIN_LIGHTNING).Def.Flags |= things.SpellCanCounter

	// Register object types needed for counterspell, missiles, summon.
	for _, nm := range []string{"Magic", "DeathBall", "DeathBallFragment", "MagicMissile"} {
		spd := 10
		if err := s.Types.ReadObjectType(&things.Thing{Name: nm, Class: []things.Class{"MISSILE"}, Speed: &spd}); err != nil {
			t.Fatalf("ReadObjectType(%s): %v", nm, err)
		}
	}
	diffRegisterMonsterType(t, s, "Urchin")
	// Allocate MissileUpdateData for MagicMissile type so CastCustom can write mud.Owner/Target/SpellID.
	mmType := s.Types.ByID("MagicMissile")
	mmUD, _ := alloc.Malloc(unsafe.Sizeof(server.MissileUpdateData{}))
	mmType.UpdateData = mmUD
	mmType.UpdateDataSize = unsafe.Sizeof(server.MissileUpdateData{})

	_, caster := setupDiffPlayerWithUnit(t, s, 0, "Caster", player.Wizard, types.Ptf(200, 200))
	caster.ControllingPlayer().SetCursorPos(image.Pt(300, 200))
	diffAddObjToMap(s, caster)

	// --- spell_counter.go ---
	// 1. nox_xxx_cspellRemoveSpell_52BC90: non-counterspell missile, destroyed missile, MagicID, DeathBallID, default missile.
	nonCounterMsl := diffNewServerObj(s)
	nonCounterMsl.ObjClass = object.ClassMissile
	nox_xxx_cspellRemoveSpell_52BC90(nonCounterMsl)

	destroyedMsl := diffNewServerObj(s)
	destroyedMsl.ObjClass = object.ClassMissile
	destroyedMsl.ObjSubClass = object.SubClass(object.MissileMissileCounterSpell)
	destroyedMsl.ObjFlags = object.FlagDestroyed
	nox_xxx_cspellRemoveSpell_52BC90(destroyedMsl)

	magicMsl := diffNewServerObj(s)
	magicMsl.ObjClass = object.ClassMissile
	magicMsl.ObjSubClass = object.SubClass(object.MissileMissileCounterSpell)
	magicMsl.TypeInd = uint16(s.Types.MagicID())
	magicMsl.PosVec = types.Ptf(210, 200)
	diffAddObjToMap(s, magicMsl)

	dbMsl := diffNewServerObj(s)
	dbMsl.ObjClass = object.ClassMissile
	dbMsl.ObjSubClass = object.SubClass(object.MissileMissileCounterSpell)
	dbMsl.TypeInd = uint16(s.Types.DeathBallID())
	dbMsl.PosVec = types.Ptf(215, 200)
	diffAddObjToMap(s, dbMsl)

	otherMsl := diffNewServerObj(s)
	otherMsl.ObjClass = object.ClassMissile
	otherMsl.ObjSubClass = object.SubClass(object.MissileMissileCounterSpell)
	otherMsl.TypeInd = uint16(s.Types.IndByID("MagicMissile"))
	otherMsl.PosVec = types.Ptf(220, 200)
	diffAddObjToMap(s, otherMsl)

	// Add duration spell in range to be canceled by Counterspell.
	clDur := s.Spells.Dur.NewRaw()
	clDur.Spell = uint32(spell.SPELL_CHAIN_LIGHTNING)
	clDur.Pos = types.Ptf(210, 200)
	clDur.Flags88 = 0x2 // tests `|| spl == SPELL_CHAIN_LIGHTNING`
	s.Spells.Dur.Add(clDur)

	// Add enchanted unit in range: 1 enchant with dur=0 (skipped), 1 non-counterable enchant (skipped), 1 counterable enchant (removed!).
	encUnit := diffNewServerObj(s)
	encUnit.ObjClass = object.ClassMonster
	encUnit.PosVec = types.Ptf(225, 200)
	encMud, freeEncMud := alloc.New(server.MonsterUpdateData{})
	t.Cleanup(freeEncMud)
	encUnit.UpdateData = unsafe.Pointer(encMud)
	asObjectS(encUnit).ApplyEnchant(server.ENCHANT_HASTED, 100, 1)
	asObjectS(encUnit).ApplyEnchant(server.ENCHANT_AFRAID, 100, 1)  // not CAN_COUNTER
	asObjectS(encUnit).ApplyEnchant(server.ENCHANT_BLINDED, 100, 1) // set dur=0 below
	encUnit.BuffsDur[server.ENCHANT_BLINDED] = 0
	diffAddObjToMap(s, encUnit)

	if got := nox_xxx_castCounterSpell_52BBB0(spell.SPELL_COUNTERSPELL, caster, caster, caster, nil, 1); got != 1 {
		t.Fatalf("castCounterSpell = %d, want 1", got)
	}
	if clDur.Flags88&0x1 == 0 {
		t.Fatalf("Counterspell did not cancel Chain Lightning dur spell")
	}
	if encUnit.HasEnchant(server.ENCHANT_HASTED) {
		t.Fatalf("Counterspell did not remove HASTED enchant")
	}

	// nox_xxx_changeOwner_52BE40: non-magic missile, SPELL_SWAP, and normal target swap.
	nox_xxx_changeOwner_52BE40(nonCounterMsl, caster)
	invMsl := diffNewServerObj(s)
	invMsl.ObjClass = object.ClassMissile
	invMsl.ObjSubClass = object.SubClass(object.MissileMagic | object.MissileMissileCounterSpell)
	invUD, freeInvUD := alloc.New(server.MissileUpdateData{})
	t.Cleanup(freeInvUD)
	invMsl.UpdateData = unsafe.Pointer(invUD)
	invUD.SpellID = int32(spell.SPELL_SWAP)
	nox_xxx_changeOwner_52BE40(invMsl, caster)

	invMsl2 := diffNewServerObj(s)
	invMsl2.ObjClass = object.ClassMissile
	invMsl2.ObjSubClass = object.SubClass(object.MissileMagic)
	invUD2, freeInvUD2 := alloc.New(server.MissileUpdateData{})
	t.Cleanup(freeInvUD2)
	invUD2.Owner = encUnit
	invUD2.Target = caster
	invUD2.SpellID = int32(spell.SPELL_FIREBALL)
	invMsl2.UpdateData = unsafe.Pointer(invUD2)
	nox_xxx_changeOwner_52BE40(invMsl2, caster)
	if invUD2.Owner != caster || invUD2.Target != encUnit {
		t.Fatalf("changeOwner did not swap owner/target")
	}

	// --- spell_death_ray.go ---
	saveMemmapBytes(t, 0x5D4594, 2488636, 4)
	saveMemmapBytes(t, 0x587000, 276828, 24)
	*memmap.PtrUint32(0x5D4594, 2488636) = 1
	scorchInd := uint32(s.Types.IndByID("Magic"))
	*memmap.PtrUint32(0x587000, 276828) = scorchInd
	*memmap.PtrUint32(0x587000, 276836) = scorchInd
	*memmap.PtrUint32(0x587000, 276844) = scorchInd
	if castDeathRay(spell.SPELL_DEATH_RAY, caster, caster, nil, &server.SpellAcceptArg{}, 1) != 0 {
		t.Fatalf("castDeathRay(a4=nil) != 0")
	}
	if castDeathRay(spell.SPELL_DEATH_RAY, caster, caster, caster, nil, 1) != 0 {
		t.Fatalf("castDeathRay(a5=nil) != 0")
	}
	// Blocked ray with player caster -> NetInformTextMsg + 0.
	diffRegisterWallDef(t, s, "RayBlockWall", 0)
	wl := s.Walls.CreateAtGrid(image.Pt(10, 8)) // between (200,200) and (260,200)
	wl.Dir0 = 0
	if castDeathRay(spell.SPELL_DEATH_RAY, caster, caster, caster, &server.SpellAcceptArg{Pos: types.Ptf(260, 200)}, 1) != 0 {
		t.Fatalf("expected blocked death ray to return 0")
	}
	s.Walls.DeleteAtGrid(image.Pt(10, 8))
	// Clear ray -> 1.
	if castDeathRay(spell.SPELL_DEATH_RAY, caster, caster, caster, &server.SpellAcceptArg{Pos: types.Ptf(260, 200)}, 1) != 1 {
		t.Fatalf("expected clear death ray to return 1")
	}

	// clientFXDeathRay: disconnected, dist < 0 overflow, dr == nil, dr != nil.
	saveMemmapBytes(t, 0x5D4594, 815764, 4)
	origViolet := spellDRayVioletSpark
	t.Cleanup(func() { spellDRayVioletSpark = origViolet })
	spellDRayVioletSpark = 0

	*memmap.PtrUint32(0x5D4594, 815764) = 0
	c.clientFXDeathRay(image.Pt(10, 10), image.Pt(20, 10)) // not connected

	*memmap.PtrUint32(0x5D4594, 815764) = 1
	// Overflow int32 dx*dx (50000*50000 > MaxInt32 -> negative) so math.Sqrt(negative) -> NaN -> int(NaN)+1 < 0.
	c.clientFXDeathRay(image.Pt(0, 0), image.Pt(50000, 0))

	// Connected, c.Objs initialized, VioletSpark not registered -> dr == nil continue branch.
	c.Objs.Init(32)
	t.Cleanup(func() { c.Objs.Free() })
	c.Things.Nox_things_free_44C580_B()
	spellDRayVioletSpark = 0
	c.clientFXDeathRay(image.Pt(10, 10), image.Pt(16, 10))

	// Register VioletSpark in c.Things -> dr != nil full spark creation!
	var tb bytes.Buffer
	appendStr8 := func(str string) {
		tb.WriteByte(byte(len(str)))
		tb.WriteString(str)
	}
	appendStr8("VioletSpark")
	appendStr8("")
	appendStr8("")
	raw := tb.Bytes()
	if err := c.Things.ReadType(binfile.NewMemFile(unsafe.Pointer(&raw[0]), len(raw)), make([]byte, 256)); err != nil {
		t.Fatalf("c.Things.ReadType VioletSpark: %v", err)
	}
	spellDRayVioletSpark = 0
	c.clientFXDeathRay(image.Pt(10, 10), image.Pt(18, 10))
	if spellDRayVioletSpark == 0 {
		t.Fatalf("expected spellDRayVioletSpark resolved")
	}

	// --- spell_missiles.go ---
	mmDef := s.Spells.DefByInd(spell.SPELL_MAGIC_MISSILE)
	mmDef.Def.Missiles = new(things.MissilesSpellConf)
	mmDef.Def.Missiles.SetDefaults()
	mmDef.Def.Missiles.Count = 0 // triggers Balance.FloatInd("MagicMissileCount", lvl-1)
	if got := s.spells.missiles.Cast(spell.SPELL_MAGIC_MISSILE, caster, caster, caster, nil, 1); got != 1 {
		t.Fatalf("missiles.Cast (Balance count) = %d, want 1", got)
	}
	// Now caster already owns 2 missiles; casting again with fixed Count=2 hits curCnt+cnt > maxCnt -> cnt <= 0!
	mmDef.Def.Missiles.Count = 2
	if got := s.spells.missiles.Cast(spell.SPELL_MAGIC_MISSILE, caster, caster, caster, nil, 1); got != 0 {
		t.Fatalf("missiles.Cast (too many) = %d, want 0", got)
	}
	// Increase max count to 4 so curCnt+cnt > maxCnt clamps cnt = 4 - 2 = 2, and place an even-parity wall right next to caster to hit !MapTraceRay continue!
	mmDef.Def.Missiles.Count = 4
	caster.PosVec = types.Ptf(195.5, 195.5) // center of grid (8, 8)
	caster.Shape.Circle.R = 60
	wl2 := s.Walls.CreateAtGrid(image.Pt(10, 8)) // even parity (10+8=18) East of (195.5, 195.5)
	wl2.Dir0 = 0
	caster.Direction1 = 0 // East into wall
	if got := s.spells.missiles.Cast(spell.SPELL_MAGIC_MISSILE, caster, caster, caster, nil, 1); got != 1 {
		t.Fatalf("missiles.Cast (clamped+wall) = %d, want 1", got)
	}
	s.Walls.DeleteAtGrid(image.Pt(10, 8))

	// --- spell_summon.go ---
	saveMemmapBytes(t, 0x5D4594, 740100, 28*10)
	*memmap.PtrUint8(0x5D4594, 740100+28*1) = 2
	origNoLimit := cheatSummonNoLimit
	t.Cleanup(func() { cheatSummonNoLimit = origNoLimit })

	cheatSummonNoLimit = true
	if !nox_xxx_checkSummonedCreaturesLimit_500D70(caster, 1) {
		t.Fatalf("cheatSummonNoLimit should return true")
	}
	cheatSummonNoLimit = false
	if !nox_xxx_checkSummonedCreaturesLimit_500D70(caster, 1) {
		t.Fatalf("summon limit should allow size 2 <= 4")
	}
	// unitDoSummonAt: owner == nil, non-player owner, player owner with team, and full object pool (obj == nil)!
	urchinID := s.Types.IndByID("Urchin")
	if got := nox_xxx_unitDoSummonAt_5016C0(urchinID, types.Ptf(200, 200), nil, 16); got == nil {
		t.Fatalf("summon with nil owner failed")
	}
	nonPlrOwner := diffNewServerObj(s)
	nonPlrOwner.ObjClass = object.ClassMonster
	if got := nox_xxx_unitDoSummonAt_5016C0(urchinID, types.Ptf(200, 200), nonPlrOwner, 16); got == nil {
		t.Fatalf("summon with non-player owner failed")
	}
	// Give caster a team so owner.HasTeam() branch executes!
	tm := s.Teams.Create(1)
	if tm != nil {
		caster.TeamVal.ID = tm.ID()
	}
	if got := nox_xxx_unitDoSummonAt_5016C0(urchinID, types.Ptf(200, 200), caster, 32); got == nil {
		t.Fatalf("summon with player owner + team failed")
	}
	// Invalid type ID returns nil safely.
	if nox_xxx_unitDoSummonAt_5016C0(99999, types.Ptf(200, 200), nil, 0) != nil {
		t.Fatalf("expected nil for unknown type ID")
	}
}
