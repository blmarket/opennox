package server

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
)

func TestDifferentialSpellPixieAndEnchant(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)
	s.NetSendPacketXxx = func(a1 int, buf []byte, a4, a5, a6 int) int { return len(buf) }
	s.Map.Init()
	t.Cleanup(func() { s.Map.Free() })

	u := &Object{serverHandle: s.handle, ObjClass: object.ClassMonster, PosVec: types.Ptf(100, 100)}
	noxflags.ResetGame()
	_ = s.PixieFindTarget(u)
	noxflags.SetGame(noxflags.GameModeQuest)
	_ = s.PixieFindTarget(u)

	// PixieIdleAnimate: positive cross product wrapping >= 256 and negative cross product wrapping < 0.
	obj := &Object{Direction2: 250}
	PixieIdleAnimate(obj, types.Ptf(0, 1), 20)
	if obj.Direction2 >= 256 {
		t.Fatalf("PixieIdleAnimate wrap high failed: %d", obj.Direction2)
	}
	obj.Direction2 = 5
	PixieIdleAnimate(obj, types.Ptf(0, -1), 20)
	if obj.Direction2 >= 256 {
		t.Fatalf("PixieIdleAnimate wrap low failed: %d", obj.Direction2)
	}

	// Enchants.
	id, ok := ParseEnchant("ENCHANT_INVISIBLE")
	if !ok || id != ENCHANT_INVISIBLE {
		t.Fatalf("ParseEnchant(ENCHANT_INVISIBLE) = (%v, %v)", id, ok)
	}
	if _, ok := ParseEnchant("NO_SUCH_ENCHANT"); ok {
		t.Fatalf("expected unknown enchant false")
	}
	if ENCHANT_INVISIBLE.String() != "ENCHANT_INVISIBLE" {
		t.Fatalf("EnchantID.String() = %q", ENCHANT_INVISIBLE.String())
	}
	if EnchantID(200).String() != "EnchantID(200)" {
		t.Fatalf("unknown EnchantID.String() = %q", EnchantID(200).String())
	}
	if ENCHANT_INVISIBLE.Spell() != spell.SPELL_INVISIBILITY {
		t.Fatalf("EnchantID.Spell() = %v", ENCHANT_INVISIBLE.Spell())
	}
}

func TestDifferentialSpellAbilities(t *testing.T) {
	s := newTestServer(t)
	s.SetFrame(100)
	s.Abils.Reset()

	if AbilityInvalid.Valid() || !AbilityBerserk.Valid() || AbilityMax.Valid() {
		t.Fatalf("Ability.Valid unexpected")
	}
	if AbilityBerserk.String() != "ABILITY_BERSERKER_CHARGE" || Ability(99).String() != "Ability(99)" {
		t.Fatalf("Ability.String unexpected: %q / %q", AbilityBerserk.String(), Ability(99).String())
	}

	if s.Abils.GetFor(nil) != nil {
		t.Fatalf("GetFor(nil) != nil")
	}
	u := &Object{serverHandle: s.handle, NetCode: 10}
	if s.Abils.IsActive(u, AbilityBerserk) || s.Abils.IsActiveVal(u, AbilityBerserk) || s.Abils.IsAnyActive(u) {
		t.Fatalf("expected inactive before GetFor")
	}
	s.Abils.Sub4FC070(u, AbilityBerserk, 10)
	if s.Abils.Sub4FC030(u, AbilityBerserk) != -1 {
		t.Fatalf("expected -1 for unknown unit")
	}
	s.Abils.Sub4FC440(u, AbilityBerserk)
	s.Abils.DisableAbilityAaa(nil, AbilityBerserk)
	s.Abils.DisableAbilityAaa(u, AbilityInvalid)
	s.Abils.DisableAbilityAaa(u, AbilityBerserk)

	ad := s.Abils.GetFor(u)
	if s.Abils.GetFor(u) != ad {
		t.Fatalf("GetFor second call returned different struct")
	}
	// Empty ExecList queries.
	if s.Abils.IsActive(u, AbilityBerserk) || s.Abils.IsActiveVal(u, AbilityBerserk) || s.Abils.IsAnyActive(u) {
		t.Fatalf("expected inactive on empty ExecList")
	}
	if s.Abils.Sub4FC030(u, AbilityBerserk) != -1 {
		t.Fatalf("expected -1 on empty ExecList")
	}

	// Build a 3-node doubly-linked ExecList: n1(Warcry) <-> n2(Berserk) <-> n3(Harpoon).
	n1 := &ExecAbilityClass{Abil: AbilityWarcry, Active: 1, Frame: 120}
	n2 := &ExecAbilityClass{Abil: AbilityBerserk, Active: 1, Frame: 150, Prev: n1}
	n3 := &ExecAbilityClass{Abil: AbilityHarpoon, Active: 0, Frame: 180, Prev: n2}
	n1.Next = n2
	n2.Next = n3
	ad.ExecList = n1

	if !s.Abils.IsAnyActive(u) || !s.Abils.IsActive(u, AbilityBerserk) || s.Abils.IsActive(u, AbilityInfravis) {
		t.Fatalf("IsActive mismatch")
	}
	if !s.Abils.IsActiveVal(u, AbilityBerserk) || s.Abils.IsActiveVal(u, AbilityHarpoon) || s.Abils.IsActiveVal(u, AbilityInfravis) {
		t.Fatalf("IsActiveVal mismatch")
	}
	s.Abils.Sub4FC070(u, AbilityBerserk, 25)
	if got := s.Abils.Sub4FC030(u, AbilityBerserk); got != 25 {
		t.Fatalf("Sub4FC030 = %d, want 25", got)
	}
	if got := s.Abils.Sub4FC030(u, AbilityInfravis); got != -1 {
		t.Fatalf("Sub4FC030 missing = %d, want -1", got)
	}
	s.Abils.Sub4FC440(u, AbilityBerserk)
	if s.Abils.IsActiveVal(u, AbilityBerserk) {
		t.Fatalf("Sub4FC440 did not deactivate")
	}

	// Disable middle node (prev!=nil && next!=nil), then head node (prev==nil), then tail node.
	s.Abils.DisableAbilityAaa(u, AbilityBerserk)
	s.Abils.DisableAbilityAaa(u, AbilityWarcry)
	s.Abils.DisableAbilityAaa(u, AbilityHarpoon)
	if s.Abils.IsAnyActive(u) {
		t.Fatalf("expected empty ExecList after disabling all")
	}

	// Cooldowns via Players.ByID.
	if s.Abils.GetCooldown(u, AbilityBerserk) != 0 {
		t.Fatalf("GetCooldown unknown player != 0")
	}
	s.Abils.SetCooldown(u, AbilityBerserk, 5)
	pl := s.Players.NewRaw(0)
	pl.NetCodeVal = 10
	pl.PlayerUnit = &Object{serverHandle: s.handle}
	// Player exists, but PlayerUnit not yet in ByUnit.
	if s.Abils.GetCooldown(u, AbilityBerserk) != 0 {
		t.Fatalf("GetCooldown uncached unit != 0")
	}
	s.Abils.SetCooldown(u, AbilityBerserk, 5)
	_ = s.Abils.GetFor(pl.PlayerUnit)
	s.Abils.SetCooldown(u, AbilityBerserk, 77)
	if got := s.Abils.GetCooldown(u, AbilityBerserk); got != 77 {
		t.Fatalf("GetCooldown = %d, want 77", got)
	}
}

func TestDifferentialDurSpells(t *testing.T) {
	s := newTestServer(t)
	s.NetSendPacketXxx = func(a1 int, buf []byte, a4, a5, a6 int) int { return len(buf) }
	s.Spells.Init()
	t.Cleanup(func() { s.Spells.Free() })

	// Nil callback panics.
	for _, fn := range []func(){
		func() { NewDurSpellFunc("bad", nil) },
		func() { NewDurSpellDestroyFunc("bad", nil) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("expected panic on nil callback")
				}
			}()
			fn()
		}()
	}

	var createCalled, updateCalled, destroyCalled int
	cFn := NewDurSpellFunc("test_c", func(sp *DurSpell) int { createCalled++; return 11 })
	uFn := NewDurSpellFunc("test_u", func(sp *DurSpell) int { updateCalled++; return 22 })
	dFn := NewDurSpellDestroyFunc("test_d", func(sp *DurSpell) { destroyCalled++ })

	// Add spells and test callbacks, C(), Add, Unlink, NewLightningSub, Sub4FEE50.
	sp1 := s.Spells.Dur.NewRaw()
	if sp1 == nil || sp1.C() != unsafe.Pointer(sp1) {
		t.Fatalf("NewRaw / C mismatch")
	}
	if sp1.CallCreate() != 0 || sp1.CallUpdate() != 0 {
		t.Fatalf("nil CallCreate/Update != 0")
	}
	sp1.CallDestroy()
	sp1.Create, sp1.Update, sp1.Destroy = cFn, uFn, dFn
	if sp1.CallCreate() != 11 || sp1.CallUpdate() != 22 {
		t.Fatalf("CallCreate/Update mismatch")
	}
	sp1.CallDestroy()
	if createCalled != 1 || updateCalled != 1 || destroyCalled != 1 {
		t.Fatalf("callback counts unexpected")
	}

	pl := s.Players.NewRaw(0)
	var pud PlayerUpdateData
	pud.Player = pl
	caster := &Object{serverHandle: s.handle, ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&pud)}
	target := &Object{serverHandle: s.handle, ObjClass: object.ClassMonster}

	sp1.Spell = uint32(spell.SPELL_CHAIN_LIGHTNING)
	sp1.Caster16 = caster
	sp1.Target48 = target
	s.Spells.Dur.Add(sp1)

	sp2 := s.Spells.Dur.NewRaw()
	sp2.Spell = uint32(spell.SPELL_LIGHTNING)
	sp2.Caster16 = caster
	sp2.Target48 = target
	s.Spells.Dur.Add(sp2)

	sp3 := s.Spells.Dur.NewRaw()
	sp3.Spell = uint32(spell.SPELL_SUMMON_BAT)
	sp3.Caster16 = caster
	sp3.Target48 = caster // player target kept in Sub4FE8A0(1)
	s.Spells.Dur.Add(sp3)

	// Sub108 and Sub104 chains for NewLightningSub & FreeRecursive.
	s.Spells.Dur.NewLightningSub(sp1, caster, target)
	s.Spells.Dur.NewLightningSub(sp1, caster, target)
	sub104 := s.Spells.Dur.NewRaw()
	sp1.Sub104 = sub104

	if !s.Spells.Dur.Sub4FEE50(spell.SPELL_CHAIN_LIGHTNING, caster) {
		t.Fatalf("Sub4FEE50 should find sp1")
	}
	if s.Spells.Dur.Sub4FEE50(spell.SPELL_FIREBALL, caster) {
		t.Fatalf("Sub4FEE50 should not find fireball")
	}

	// Register offensive flag for SPELL_LIGHTNING so CancelOffensiveFor matches sp2.
	s.Spells.byID = map[spell.ID]*SpellDef{
		spell.SPELL_LIGHTNING: {
			ID:  spell.SPELL_LIGHTNING,
			Def: things.Spell{Flags: things.SpellOffensive},
		},
	}
	s.Spells.Dur.CancelOffensiveFor(caster)
	if sp2.Flags88&1 == 0 {
		t.Fatalf("CancelOffensiveFor did not cancel sp2")
	}
	// CancelFor exact match (Chain Lightning) + summon family match (Summon Urchin cancels Summon Bat).
	s.Spells.Dur.CancelFor(spell.SPELL_CHAIN_LIGHTNING, caster)
	s.Spells.Dur.CancelFor(spell.SPELL_SUMMON_URCHIN, caster)
	if sp1.Flags88&1 == 0 || sp3.Flags88&1 == 0 {
		t.Fatalf("CancelFor did not cancel sp1/sp3")
	}

	// Unlink middle node (prev!=nil && next!=nil) and re-add.
	s.Spells.Dur.Unlink(sp2)
	s.Spells.Dur.Add(sp2)

	// Sub4FE8A0(1) frees non-player targets (sp1 with Sub108/Sub104, sp2) and keeps sp3 (Target48=player).
	s.Spells.Dur.Sub4FE8A0(1)
	if s.Spells.Dur.List != sp3 {
		t.Fatalf("Sub4FE8A0(1) did not keep player spell")
	}
	// Sub4FE8A0(0) frees everything.
	s.Spells.Dur.Sub4FE8A0(0)
	if s.Spells.Dur.List != nil {
		t.Fatalf("Sub4FE8A0(0) did not clear list")
	}

	// Exhaust 512-slot DurSpell allocator to hit p == nil in NewLightningSub.
	for i := 0; i < 512; i++ {
		if s.Spells.Dur.NewRaw() == nil {
			t.Fatalf("unexpected nil at %d", i)
		}
	}
	s.Spells.Dur.NewLightningSub(&DurSpell{}, caster, target)
}

func TestDifferentialSpellsAndDebugAndRayStop(t *testing.T) {
	saveGameFlags(t)
	origData := datapath.Data()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	t.Cleanup(func() {
		datapath.SetData(origData)
		_ = os.Chdir(origWD)
	})

	s := newTestServer(t)
	s.NetSendPacketXxx = func(a1 int, buf []byte, a4, a5, a6 int) int { return len(buf) }
	s.Map.Init()
	t.Cleanup(func() { s.Map.Free() })

	if ids := SpellIDs(); len(ids) != SpellsMax-1 {
		t.Fatalf("SpellIDs len = %d", len(ids))
	}

	// Nil SpellDef / DebugSpellDef / PhonemeLeaf guards.
	var nilSD *SpellDef
	if nilSD.IsValid() || nilSD.IsEnabled() || nilSD.GetCastSound() != 0 || nilSD.GetOnSound() != 0 || nilSD.GetOffSound() != 0 || nilSD.GetAudio(0) != 0 {
		t.Fatalf("nil SpellDef methods should return zero/false")
	}
	if nilSD.Dump() != nil {
		t.Fatalf("nil SpellDef.Dump() != nil")
	}
	var nilLeaf *PhonemeLeaf
	if nilLeaf.Next(spell.PhonKA) != nil {
		t.Fatalf("nil PhonemeLeaf.Next != nil")
	}

	// Setup balance for ManaCost and Price tests.
	dir := t.TempDir()
	datapath.SetData(dir)
	balYml := "EnergyBoltTrapCost: 11\nLightningTrapCost: 22\nManaBombTrapCost: 33\nQuestSpellWorthMultiplier: 2.5\n"
	if err := os.WriteFile(filepath.Join(dir, "gamedata.yml"), []byte(balYml), 0644); err != nil {
		t.Fatalf("write gamedata.yml: %v", err)
	}
	if err := s.Balance.Read(); err != nil {
		t.Fatalf("Balance.Read: %v", err)
	}

	// Empty serverSpells queries before loading spells.
	if s.Spells.DefByInd(0) != nil || s.Spells.ByTitle("nope") != 0 || s.Spells.FirstValid() != 0 || s.Spells.NextValid(0) != 0 || s.Spells.NextValid(SpellsMax) != 0 {
		t.Fatalf("empty serverSpells queries unexpected")
	}
	if s.Spells.Flags(spell.SPELL_FIREBALL) != 0 || s.Spells.Enable(spell.SPELL_FIREBALL, false) || s.Spells.ManaCost(0, 0) != 0 ||
		s.Spells.Phoneme(spell.SPELL_FIREBALL, 0) != 0 || s.Spells.CanUseInTraps(spell.SPELL_FIREBALL) || s.Spells.Price(spell.SPELL_FIREBALL) != 0 {
		t.Fatalf("empty spell accessors unexpected")
	}

	// Read from binary MemFile when spells.yml does not exist (with trailing bytes for rd.Buffered()!=0).
	var zeroBuf bytes.Buffer
	_ = binary.Write(&zeroBuf, binary.LittleEndian, uint32(0))
	zeroBuf.WriteByte(0xAA) // trailing byte so Buffered()!=0
	zb := zeroBuf.Bytes()
	if err := s.Spells.Read(binfile.NewMemFile(unsafe.Pointer(&zb[0]), len(zb)), nil, false); err != nil {
		t.Fatalf("Read empty bag: %v", err)
	}
	// Truncated binary MemFile -> error path when spells.yml missing.
	shortBuf := []byte{1}
	if err := s.Spells.Read(binfile.NewMemFile(unsafe.Pointer(&shortBuf[0]), len(shortBuf)), nil, false); err == nil {
		t.Fatalf("expected error on truncated bag")
	}

	// Invalid spells.yml -> non-IsNotExist error branch (make spells.yml a directory so open/read fails with EISDIR).
	badDir := filepath.Join(dir, "spells.yml")
	if err := os.Mkdir(badDir, 0755); err != nil {
		t.Fatalf("mkdir bad spells.yml: %v", err)
	}
	if err := s.Spells.Read(binfile.NewMemFile(unsafe.Pointer(&zb[0]), len(zb)), nil, false); err == nil {
		t.Fatalf("expected error on directory spells.yml")
	}
	_ = os.Remove(badDir)

	// Valid spells.yml with multiple spells including SPELL_MAGIC_MISSILE, SPELL_LIGHTNING, SPELL_CHAIN_LIGHTNING, SPELL_MANA_BOMB, SPELL_BLINK, plus Effect & Phonemes.
	spellsYml := `- name: SPELL_MAGIC_MISSILE
  title: MagicMissileTitle
  desc: MagicMissileDesc
  mana_cost: 10
  price: 100
  effect: SPELL_FIREBALL
  phonemes: [ka, un]
  cast_sound: ` + sound.SoundHitWoodBreakable.String() + `
  on_sound: ` + sound.SoundHitMetalBreakable.String() + `
  off_sound: ` + sound.SoundHitStoneBreakable.String() + `
- name: SPELL_LIGHTNING
  title: LightningTitle
  mana_cost: 15
  price: 200
  phonemes: [ka, do]
- name: SPELL_CHAIN_LIGHTNING
  title: ChainTitle
  mana_cost: 20
- name: SPELL_MANA_BOMB
  title: ManaBombTitle
  mana_cost: 25
- name: SPELL_BLINK
  title: BlinkTitle
  mana_cost: 12
`
	if err := os.WriteFile(filepath.Join(dir, "spells.yml"), []byte(spellsYml), 0644); err != nil {
		t.Fatalf("write spells.yml: %v", err)
	}
	// Truncated bag while spells.yml exists -> SkipSpellsSect error path.
	if err := s.Spells.Read(binfile.NewMemFile(unsafe.Pointer(&shortBuf[0]), len(shortBuf)), nil, false); err == nil {
		t.Fatalf("expected SkipSpellsSect error on truncated bag")
	}
	// Dump error path: make spells.yml a directory in temp cwd.
	dumpErrDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dumpErrDir, "spells.yml"), 0755); err != nil {
		t.Fatalf("mkdir spells.yml: %v", err)
	}
	if err := os.Chdir(dumpErrDir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	if err := s.Spells.Read(binfile.NewMemFile(unsafe.Pointer(&zb[0]), len(zb)), nil, true); err == nil {
		t.Fatalf("expected WriteSpellsYAML error")
	}
	// Dump success path + loadImage callback in fresh temp cwd.
	dumpOkDir := t.TempDir()
	if err := os.Chdir(dumpOkDir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	var imgCalls int
	loader := func(ref *things.ImageRef) unsafe.Pointer {
		imgCalls++
		return nil
	}
	if err := s.Spells.Read(binfile.NewMemFile(unsafe.Pointer(&zb[0]), len(zb)), loader, true); err != nil {
		t.Fatalf("Read spells.yml + dump: %v", err)
	}
	if imgCalls == 0 {
		t.Fatalf("expected loadImage called")
	}
	// Invalid spell ID in YAML hits createSpellFrom error return inside Read.
	if err := os.WriteFile(filepath.Join(dir, "spells.yml"), []byte("- name: SPELL_DOES_NOT_EXIST\n"), 0644); err != nil {
		t.Fatalf("write bad id spells.yml: %v", err)
	}
	if err := s.Spells.Read(binfile.NewMemFile(unsafe.Pointer(&zb[0]), len(zb)), nil, false); err == nil {
		t.Fatalf("expected unsupported spell error")
	}

	// Verify loaded SpellDefs, PhonemeTree, DebugSpellDef MarshalJSON, etc.
	mm := s.Spells.DefByInd(spell.SPELL_MAGIC_MISSILE)
	if !mm.IsValid() || !mm.IsEnabled() {
		t.Fatalf("mm not valid/enabled")
	}
	if mm.GetCastSound() == 0 || mm.GetOnSound() == 0 || mm.GetOffSound() == 0 ||
		mm.GetAudio(0) != mm.GetCastSound() || mm.GetAudio(1) != mm.GetOnSound() ||
		mm.GetAudio(2) != mm.GetOffSound() || mm.GetAudio(9) != 0 {
		t.Fatalf("SpellDef audio accessors mismatch")
	}
	if data, err := json.Marshal(mm); err != nil || len(data) == 0 {
		t.Fatalf("SpellDef.MarshalJSON failed: %v", err)
	}
	if s.Spells.ByTitle(mm.Title) != spell.SPELL_MAGIC_MISSILE {
		t.Fatalf("ByTitle mismatch")
	}
	defs := s.Spells.Defs()
	if len(defs) < 5 {
		t.Fatalf("Defs len = %d", len(defs))
	}
	s.Spells.AllowAll = true
	if !s.Spells.HasFlags(spell.SPELL_MAGIC_MISSILE, things.SpellClassAny) {
		t.Fatalf("AllowAll did not add SpellClassAny")
	}
	s.Spells.AllowAll = false
	if !s.Spells.Enable(spell.SPELL_MAGIC_MISSILE, false) || mm.IsEnabled() {
		t.Fatalf("Enable(false) failed")
	}
	s.Spells.EnableAll()
	if !mm.IsEnabled() {
		t.Fatalf("EnableAll failed")
	}
	first := s.Spells.FirstValid()
	if first == 0 {
		t.Fatalf("FirstValid == 0")
	}
	next := s.Spells.NextValid(first)
	if next == 0 {
		t.Fatalf("NextValid == 0")
	}
	if s.Spells.NextValid(SpellsMax-1) != 0 {
		t.Fatalf("NextValid at end != 0")
	}

	tree := s.Spells.PhonemeTree()
	if tree.C() != unsafe.Pointer(tree) {
		t.Fatalf("PhonemeLeaf.C mismatch")
	}
	if tree.Next(spell.PhonKA) == nil || tree.Next(spell.PhonMax) != nil {
		t.Fatalf("PhonemeLeaf.Next mismatch")
	}
	if s.Spells.Phoneme(spell.SPELL_MAGIC_MISSILE, -1) != 0 ||
		s.Spells.Phoneme(spell.SPELL_MAGIC_MISSILE, 99) != 0 ||
		s.Spells.Phoneme(spell.SPELL_MAGIC_MISSILE, 0) != spell.PhonKA {
		t.Fatalf("Spells.Phoneme mismatch")
	}

	// ManaCost trap costs & normal cost.
	if s.Spells.ManaCost(spell.SPELL_LIGHTNING, 2) != 11 ||
		s.Spells.ManaCost(spell.SPELL_CHAIN_LIGHTNING, 2) != 22 ||
		s.Spells.ManaCost(spell.SPELL_MANA_BOMB, 2) != 33 ||
		s.Spells.ManaCost(spell.SPELL_MAGIC_MISSILE, 0) != 10 {
		t.Fatalf("ManaCost mismatch")
	}

	// CanUseInTraps & Price (normal vs Quest).
	noxflags.ResetGame()
	if !s.Spells.CanUseInTraps(spell.SPELL_BLINK) || s.Spells.Price(spell.SPELL_MAGIC_MISSILE) != 100 {
		t.Fatalf("normal CanUseInTraps/Price mismatch")
	}
	noxflags.SetGame(noxflags.GameModeQuest)
	if s.Spells.CanUseInTraps(spell.SPELL_BLINK) || s.Spells.Price(spell.SPELL_MAGIC_MISSILE) != 250 {
		t.Fatalf("quest CanUseInTraps/Price mismatch")
	}
	noxflags.ResetGame()

	// Nox_xxx_spellFlySearchTarget: cover all branches!
	pl := s.Players.NewRaw(0)
	var pud PlayerUpdateData
	pud.Player = pl
	var md MonsterUpdateData
	self := &Object{serverHandle: s.handle, TypeInd: 10, ObjClass: object.ClassPlayer, PosVec: types.Ptf(100, 100), UpdateData: unsafe.Pointer(&pud)}
	enemy := &Object{serverHandle: s.handle, TypeInd: 11, ObjClass: object.ClassMonster, PosVec: types.Ptf(120, 100), TeamVal: ObjectTeam{ID: 2}, UpdateData: unsafe.Pointer(&md)}
	self.TeamVal = ObjectTeam{ID: 1}
	pud.CursorObj = enemy
	if got := s.Nox_xxx_spellFlySearchTarget(nil, nil, things.SpellOffensive, 200, 1, self); got != enemy {
		t.Fatalf("CursorObj shortcut = %v, want enemy", got)
	}
	pud.CursorObj = nil

	// pos == nil && msl == nil -> nil.
	if got := s.Nox_xxx_spellFlySearchTarget(nil, nil, 0, 100, 0, nil); got != nil {
		t.Fatalf("nil pos and msl should return nil")
	}

	// Put several objects in s.Map to cover all filter branches in EachObjInRect.
	addToMap := func(o *Object) {
		o.serverHandle = s.handle
		o.TypeInd = 12
		o.ObjFlags |= object.FlagActive
		o.NewPos = o.PosVec
		o.Shape = makeCircleShape(10)
		if o.ObjClass.Has(object.ClassMonster) && o.UpdateData == nil {
			o.UpdateData = unsafe.Pointer(&md)
		}
		s.Map.AddObjectToIndex(o)
	}
	msl := &Object{ObjClass: object.ClassMissile, PosVec: types.Ptf(100, 100), TeamVal: ObjectTeam{ID: 1}, ObjOwner: self}
	addToMap(msl) // a5==0 && msl==it skip
	nonTarget := &Object{ObjClass: object.ClassSimple, PosVec: types.Ptf(105, 100)}
	addToMap(nonTarget)
	mon8000 := &Object{ObjClass: object.ClassMonster, ObjSubClass: 0x8000, PosVec: types.Ptf(106, 100)}
	addToMap(mon8000)
	plObs := s.Players.NewRaw(1)
	plObs.Field3680 = 1
	var pudObs PlayerUpdateData
	pudObs.Player = plObs
	obsPlayer := &Object{ObjClass: object.ClassPlayer, PosVec: types.Ptf(107, 100), UpdateData: unsafe.Pointer(&pudObs)}
	addToMap(obsPlayer)
	deadMon := &Object{ObjClass: object.ClassMonster, ObjFlags: object.FlagDead, PosVec: types.Ptf(108, 100)}
	addToMap(deadMon)
	mon4000 := &Object{ObjClass: object.ClassMonster, ObjSubClass: 0x4000, PosVec: types.Ptf(109, 100)}
	addToMap(mon4000)
	friendly := &Object{ObjClass: object.ClassMonster, PosVec: types.Ptf(110, 100), TeamVal: ObjectTeam{ID: 1}, ObjOwner: self}
	addToMap(friendly)
	farEnemy := &Object{ObjClass: object.ClassMonster, PosVec: types.Ptf(290, 290), TeamVal: ObjectTeam{ID: 2}}
	addToMap(farEnemy)
	// Wall between msl (100,100) and blockedEnemy (160,100) to hit !CanInteract.
	s.Walls.Init()
	s.Walls.defsCnt = 2
	t.Cleanup(func() { s.Walls.Free() })
	w := s.Walls.CreateAtGrid(image.Pt(5, 4)) // around x=115..138, y=92..115
	_ = w
	blockedEnemy := &Object{ObjClass: object.ClassMonster, PosVec: types.Ptf(160, 100), TeamVal: ObjectTeam{ID: 2}}
	addToMap(blockedEnemy)
	// Good enemy clearly visible at (80, 100).
	goodEnemy := &Object{ObjClass: object.ClassMonster, PosVec: types.Ptf(80, 100), TeamVal: ObjectTeam{ID: 2}}
	addToMap(goodEnemy)

	// 1) pos == nil, msl != nil
	if got := s.Nox_xxx_spellFlySearchTarget(nil, msl, things.SpellOffensive, 200, 0, nil); got != goodEnemy {
		t.Fatalf("search(nil, msl) = %v, want goodEnemy", got)
	}
	// 2) pos != nil, msl != nil, clear ray
	clearPos := types.Ptf(90, 100)
	_ = s.Nox_xxx_spellFlySearchTarget(&clearPos, msl, things.SpellOffensive, 200, 0, nil)
	// 3) pos != nil, msl != nil, blocked ray (falls back to pos1)
	blockedPos := types.Ptf(160, 100)
	_ = s.Nox_xxx_spellFlySearchTarget(&blockedPos, msl, things.SpellOffensive, 200, 0, nil)
	// 4) pos != nil, msl == nil
	_ = s.Nox_xxx_spellFlySearchTarget(&clearPos, nil, 0, 200, 1, nil)
	// 5) owner != nil && !CanInteract(owner, it, 0): place owner behind wall while msl has clear LOS to goodEnemy.
	self.PosVec = types.Ptf(160, 100)
	_ = s.Nox_xxx_spellFlySearchTarget(&clearPos, msl, things.SpellOffensive, 200, 0, nil)
	// 6) msl itself in main index with a5==0 hits !(a5!=0 || msl!=it).
	_ = s.Nox_xxx_spellFlySearchTarget(nil, goodEnemy, 0, 200, 0, nil)

	// NetStopRaySpell: all switch cases + nil guards.
	s.NetStopRaySpell(nil, goodEnemy)
	s.NetStopRaySpell(&DurSpell{}, goodEnemy)
	s.NetStopRaySpell(&DurSpell{Caster16: self}, nil)
	for _, sid := range []spell.ID{
		spell.SPELL_FIREBALL, // default
		spell.SPELL_PLASMA,
		spell.SPELL_CHARM,
		spell.SPELL_CHAIN_LIGHTNING_BOLT,
		spell.SPELL_DRAIN_MANA,
		spell.SPELL_LIGHTNING,
		spell.SPELL_GREATER_HEAL,
	} {
		s.NetStopRaySpell(&DurSpell{Spell: uint32(sid), Caster16: self, Target48: goodEnemy}, goodEnemy)
	}
	// Greater heal self-cast returns early.
	s.NetStopRaySpell(&DurSpell{Spell: uint32(spell.SPELL_GREATER_HEAL), Caster16: self, Target48: self}, self)
	// Chain lightning loops over Sub108.
	s.NetStopRaySpell(&DurSpell{
		Spell:    uint32(spell.SPELL_CHAIN_LIGHTNING),
		Caster16: self,
		Sub108:   &DurSpell{Spell: uint32(spell.SPELL_CHAIN_LIGHTNING_BOLT), Caster16: self, Target48: goodEnemy},
	}, goodEnemy)

	// Sub_57AEE0 & SpellIsSummon.
	if !Sub_57AEE0(spell.SPELL_FIREBALL, self) {
		t.Fatalf("non-summon Sub_57AEE0 should be true")
	}
	if !Sub_57AEE0(spell.SPELL_SUMMON_BAT, self) {
		t.Fatalf("summon with 0 creatures should be true")
	}
	if !SpellIsSummon(spell.SPELL_SUMMON_BAT) || SpellIsSummon(spell.SPELL_FIREBALL) {
		t.Fatalf("SpellIsSummon mismatch")
	}
}
