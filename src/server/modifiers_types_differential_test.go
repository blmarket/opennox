package server

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	crypt "github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestDifferentialObjectUse(t *testing.T) {
	// UseDataPtr SetPtr, Set, Free, and all As* conversions.
	var ptr UseDataPtr
	c1, _ := alloc.New(ConsumeUseData{Value: 10})
	ptr.Set(c1)
	if ptr.AsConsume().Value != 10 {
		t.Fatalf("AsConsume = %d, want 10", ptr.AsConsume().Value)
	}
	// Set same pointer does not free.
	ptr.Set(c1)
	if ptr.AsConsume().Value != 10 {
		t.Fatalf("Set same ptr corrupted data")
	}
	// Set different pointer frees previous.
	p1, _ := alloc.New(PotionUseData{Value: 20})
	ptr.Set(p1)
	if ptr.AsPotion().Value != 20 {
		t.Fatalf("AsPotion = %d, want 20", ptr.AsPotion().Value)
	}
	// Set(nil) frees.
	ptr.Set(nil)
	if ptr.Ptr != nil {
		t.Fatalf("Set(nil) did not clear Ptr")
	}

	// SetPtr transitions: nil -> non-nil -> same -> different -> nil.
	cast1, _ := alloc.New(CastUseData{Spell: 3})
	ptr.SetPtr(cast1.UseDataPtr())
	if ptr.AsCast().Spell != 3 {
		t.Fatalf("AsCast mismatch")
	}
	ptr.SetPtr(cast1.UseDataPtr())
	enc1, _ := alloc.New(EnchantUseData{Enchant: 4, Dur: 50})
	ptr.SetPtr(enc1.UseDataPtr())
	if ptr.AsEnchant().Enchant != 4 || ptr.AsEnchant().Dur != 50 {
		t.Fatalf("AsEnchant mismatch")
	}
	sr1, _ := alloc.New(SpellRewardUseData{Spell: 7})
	ptr.Set(sr1)
	if ptr.AsSpellReward().Spell != 7 {
		t.Fatalf("AsSpellReward mismatch")
	}
	ar1, _ := alloc.New(AbilityRewardUseData{Ability: 2})
	ptr.Set(ar1)
	if ptr.AsAbilityReward().Ability != 2 {
		t.Fatalf("AsAbilityReward mismatch")
	}
	fg1, _ := alloc.New(FieldGuideUseData{})
	fg1.SetCreature("Urchin")
	ptr.Set(fg1)
	if ptr.AsFieldGuide().Creature() != "Urchin" {
		t.Fatalf("AsFieldGuide.Creature() = %q", ptr.AsFieldGuide().Creature())
	}
	ptr.SetPtr(nil)
	if ptr.Ptr != nil {
		t.Fatalf("SetPtr(nil) did not clear Ptr")
	}

	// Dead pointer panics in useDataPtrAs.
	dead := UseDataPtr{Ptr: unsafe.Pointer(uintptr(alloc.DeadWord))}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected dead UseDataPtr to panic")
			}
		}()
		_ = dead.AsCast()
	}()

	// Parse functions: ConsumeUse, PotionUse, CastUse, EnchantUse (valid & error cases).
	var ot ObjectType
	cData, freeC := alloc.New(ConsumeUseData{})
	defer freeC()
	ot.UseData.Ptr = cData.UseDataPtr()
	if err := parseUseConsume(&ot, []string{"42"}); err != nil || cData.Value != 42 {
		t.Fatalf("parseUseConsume valid: %v, %d", err, cData.Value)
	}
	if err := parseUseConsume(&ot, nil); err == nil {
		t.Fatalf("parseUseConsume empty expected error")
	}

	pData, freeP := alloc.New(PotionUseData{})
	defer freeP()
	ot.UseData.Ptr = pData.UseDataPtr()
	if err := parseUsePotion(&ot, []string{"75"}); err != nil || pData.Value != 75 {
		t.Fatalf("parseUsePotion valid: %v, %d", err, pData.Value)
	}
	if err := parseUsePotion(&ot, nil); err == nil {
		t.Fatalf("parseUsePotion empty expected error")
	}

	castData, freeCast := alloc.New(CastUseData{})
	defer freeCast()
	ot.UseData.Ptr = castData.UseDataPtr()
	if err := parseUseCast(&ot, []string{"SPELL_FIREBALL"}); err != nil || spell.ID(castData.Spell) != spell.SPELL_FIREBALL {
		t.Fatalf("parseUseCast valid: %v, %d", err, castData.Spell)
	}
	if err := parseUseCast(&ot, nil); err == nil {
		t.Fatalf("parseUseCast empty expected error")
	}

	encData, freeEnc := alloc.New(EnchantUseData{})
	defer freeEnc()
	ot.UseData.Ptr = encData.UseDataPtr()
	if err := parseUseEnchant(&ot, []string{"ENCHANT_INVISIBLE", "120"}); err != nil || encData.Dur != 120 {
		t.Fatalf("parseUseEnchant valid: %v, %+v", err, encData)
	}
	if err := parseUseEnchant(&ot, []string{"NOT_AN_ENCHANT", "10"}); err == nil {
		t.Fatalf("parseUseEnchant invalid enchant expected error")
	}
	if err := parseUseEnchant(&ot, []string{"ENCHANT_INVISIBLE", "nan"}); err == nil {
		t.Fatalf("parseUseEnchant invalid dur expected error")
	}
}

func TestDifferentialObjectFuncs(t *testing.T) {
	// Test all New* constructors (non-nil and nil panic) and duplicate Register* panics.
	mustPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Fatalf("expected %s to panic", name)
			}
		}()
		fn()
	}

	cFn := NewCreate("diff_c", func(*Object) {})
	iFn := NewInit("diff_i", func(*Object) {})
	uFn := NewUpdate("diff_u", func(*Object) {})
	colFn := NewCollide("diff_col", func(*Object, *Object, *types.Pointf) int { return 0 })
	useFn := NewUse("diff_use", func(*Object, *Object) bool { return true })
	dmgFn := NewDamage("diff_dmg", func(*Object, *Object, *Object, int, object.DamageType) int { return 0 })
	dmgsFn := NewDamageSound("diff_dmgs", func(*Object, *Object) int { return 0 })
	dieFn := NewDeath("diff_die", func(*Object) {})
	drpFn := NewDrop("diff_drp", func(*Object, *Object, types.Pointf) bool { return true })
	pckFn := NewPickup("diff_pck", func(*Object, *Object, int, int) bool { return true })
	xfrFn := NewXfer("diff_xfr", func(*Object, unsafe.Pointer) int { return 0 })

	for name, fn := range map[string]func(){
		"NewCreate":      func() { NewCreate("n", nil) },
		"NewInit":        func() { NewInit("n", nil) },
		"NewUpdate":      func() { NewUpdate("n", nil) },
		"NewCollide":     func() { NewCollide("n", nil) },
		"NewUse":         func() { NewUse("n", nil) },
		"NewDamage":      func() { NewDamage("n", nil) },
		"NewDamageSound": func() { NewDamageSound("n", nil) },
		"NewDeath":       func() { NewDeath("n", nil) },
		"NewDrop":        func() { NewDrop("n", nil) },
		"NewPickup":      func() { NewPickup("n", nil) },
		"NewXfer":        func() { NewXfer("n", nil) },
	} {
		mustPanic(name+"(nil)", fn)
	}

	const key = "__diff_test_fn__"
	t.Cleanup(func() {
		delete(createFuncs, key)
		delete(initFuncs, key)
		delete(updateFuncs, key)
		delete(updateParseFuncs, key)
		delete(collideFuncs, key)
		delete(collideParseFuncs, key)
		delete(useFuncs, key)
		delete(useParseFuncs, key)
		delete(damageFuncs, key)
		delete(damageSoundFuncs, key)
		delete(deathFuncs, key)
		delete(deathParseFuncs, key)
		delete(dropFuncs, key)
		delete(pickupFuncs, key)
		delete(xferFuncs, key)
	})

	noopParse := func(*ObjectType, []string) error { return nil }

	RegisterObjectCreate(key, cFn)
	mustPanic("dup Create", func() { RegisterObjectCreate(key, cFn) })
	RegisterObjectInit(key, iFn, 4)
	mustPanic("dup Init", func() { RegisterObjectInit(key, iFn, 4) })
	RegisterObjectUpdate(key, uFn, 4)
	mustPanic("dup Update", func() { RegisterObjectUpdate(key, uFn, 4) })
	RegisterObjectUpdateParse(key, noopParse)
	mustPanic("dup UpdateParse", func() { RegisterObjectUpdateParse(key, noopParse) })
	RegisterObjectCollide(key, colFn, 4)
	mustPanic("dup Collide", func() { RegisterObjectCollide(key, colFn, 4) })
	RegisterObjectCollideParse(key, noopParse)
	mustPanic("dup CollideParse", func() { RegisterObjectCollideParse(key, noopParse) })
	RegisterObjectUse(key, useFn, 4)
	mustPanic("dup Use", func() { RegisterObjectUse(key, useFn, 4) })
	RegisterObjectUseParse(key, noopParse)
	mustPanic("dup UseParse", func() { RegisterObjectUseParse(key, noopParse) })
	RegisterObjectDamage(key, dmgFn)
	mustPanic("dup Damage", func() { RegisterObjectDamage(key, dmgFn) })
	RegisterObjectDamageSound(key, dmgsFn)
	mustPanic("dup DamageSound", func() { RegisterObjectDamageSound(key, dmgsFn) })
	RegisterObjectDeath(key, dieFn, 4)
	mustPanic("dup Death", func() { RegisterObjectDeath(key, dieFn, 4) })
	RegisterObjectDeathParse(key, noopParse)
	mustPanic("dup DeathParse", func() { RegisterObjectDeathParse(key, noopParse) })
	RegisterObjectDrop(key, drpFn)
	mustPanic("dup Drop", func() { RegisterObjectDrop(key, drpFn) })
	RegisterObjectPickup(key, pckFn)
	mustPanic("dup Pickup", func() { RegisterObjectPickup(key, pckFn) })
	RegisterObjectXfer(key, xfrFn)
	mustPanic("dup Xfer", func() { RegisterObjectXfer(key, xfrFn) })

	// Built-in parse hooks: BreakInit, AudEventDrop, AudEventPickup.
	s := newTestServer(t)
	ot := &ObjectType{s: &s.Types, ind: 7}
	if err := initParseFuncs["BreakInit"](ot, nil); err != nil || ot.Field9 != 2 {
		t.Fatalf("BreakInit failed: %v, Field9=%d", err, ot.Field9)
	}
	sndName := sound.SoundWeaponEffectFire.String()
	if err := dropParseFuncs["AudEventDrop"](ot, []string{sndName}); err != nil || s.DropSound(7) == 0 {
		t.Fatalf("AudEventDrop failed: %v, snd=%v", err, s.DropSound(7))
	}
	if err := pickupParseFuncs["AudEventPickup"](ot, []string{sndName}); err != nil || s.PickupSound(7) == 0 {
		t.Fatalf("AudEventPickup failed: %v, snd=%v", err, s.PickupSound(7))
	}
}

func writeModBin(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, name)
	f, err := os.Create(p)
	if err != nil {
		t.Fatalf("Create(%s): %v", p, err)
	}
	w, err := crypt.NewWriter(f, crypt.ModifierBin)
	if err != nil {
		_ = f.Close()
		t.Fatalf("crypt.NewWriter: %v", err)
	}
	if _, err := w.Write([]byte(text)); err != nil {
		_ = w.Close()
		_ = f.Close()
		t.Fatalf("Write: %v", err)
	}
	if err := w.Close(); err != nil {
		_ = f.Close()
		t.Fatalf("Close writer: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("Close file: %v", err)
	}
}

func TestDifferentialModifiers(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)

	// ModifierInitData.HasModifiers.
	var mid ModifierInitData
	if mid.HasModifiers() {
		t.Fatalf("empty ModifierInitData.HasModifiers = true")
	}
	mid.Modifiers[2] = &ModifierEff{}
	if !mid.HasModifiers() {
		t.Fatalf("populated ModifierInitData.HasModifiers = false")
	}

	// NewModif* (nil panics & valid) + RegisterModif* (duplicate panics).
	mustPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Fatalf("expected %s to panic", name)
			}
		}()
		fn()
	}
	mustPanic("NewModifDamage(nil)", func() { NewModifDamage("n", nil) })
	mustPanic("NewModifDefend(nil)", func() { NewModifDefend("n", nil) })
	mustPanic("NewModifUpdate(nil)", func() { NewModifUpdate("n", nil) })
	mustPanic("NewModifEngage(nil)", func() { NewModifEngage("n", nil) })

	var updCalled bool
	mdFn := NewModifDamage("diff_md", func(*ModifierEff, uintptr, uintptr, uintptr, uintptr) {})
	mdefFn := NewModifDefend("diff_mdef", func(*ModifierEff, uintptr, uintptr, uintptr, uintptr, unsafe.Pointer) {})
	mupdFn := NewModifUpdate("diff_mupd", func(*ModifierEff, *Object, unsafe.Pointer) { updCalled = true })
	mengFn := NewModifEngage("diff_meng", func(*ModifierEff, uintptr, uintptr) int { return 1 })

	const mkey = "DiffModEff"
	const badKey = "DiffBadParse"
	t.Cleanup(func() {
		delete(modDamageEffects, mkey)
		delete(modDamageEffects, badKey)
		delete(modDefendEffects, mkey)
		delete(modUpdateEffects, mkey)
		delete(modEngageEffects, mkey)
	})
	RegisterModifDamageEffect(mkey, mdFn, ModEffectParseFloat)
	RegisterModifDamageEffect(badKey, mdFn, func(*ModifierEff, ModParseTarg, string) bool { return false })
	mustPanic("dup RegisterModifDamageEffect", func() { RegisterModifDamageEffect(mkey, mdFn, nil) })
	RegisterModifDefendEffect(mkey, mdefFn, ModEffectParseInt)
	RegisterModifUpdateEffect(mkey, mupdFn, nil)
	RegisterModifEngageEffect(mkey, mengFn, ModEffectParseInt)

	// ModEffectParseInt / ModEffectParseFloat (valid & invalid).
	var iv int32
	var fv float32
	ModEffectParseInt(nil, ModParseTarg{Int: &iv}, "123 rest")
	if iv != 123 {
		t.Fatalf("ModEffectParseInt(123) = %d", iv)
	}
	ModEffectParseInt(nil, ModParseTarg{Int: &iv}, "notanint")
	if iv != -1 {
		t.Fatalf("ModEffectParseInt(invalid) = %d, want -1", iv)
	}
	ModEffectParseFloat(nil, ModParseTarg{Float: &fv}, "2.5 rest")
	if fv != 2.5 {
		t.Fatalf("ModEffectParseFloat(2.5) = %v", fv)
	}
	ModEffectParseFloat(nil, ModParseTarg{Float: &fv}, "notafloat")
	if fv != -1 {
		t.Fatalf("ModEffectParseFloat(invalid) = %v, want -1", fv)
	}

	// Point datapath at TempDir and restore after test.
	oldData := datapath.Data()
	tmpDir := t.TempDir()
	datapath.SetData(tmpDir)
	t.Cleanup(func() { datapath.SetData(oldData) })

	// Missing file returns error.
	if err := s.Modif.Nox_xxx_parseModifierBin_412930("missing.bin"); err == nil {
		t.Fatalf("expected error on missing modifier.bin")
	}

	// Full valid modifier.bin covering Weapons (2 entries for linked list prev/next, colors, +/- indices, DamageCoeff),
	// Armor (2 entries, Armor field), Effectiveness, Material, Enchants (UserColor1, Desc/PriDesc/SecondDesc/IdentifyDesc,
	// all 8 effect hooks, AllowWeapons + and - terms, AllowArmor, AllowPos).
	validMod := `
WEAPON_DEFINITIONS
	Sword
		DESC = SwordDesc;
		COLOR1 = 10 20 30;
		EFFECTIVENESS = COLOR1;
		MATERIAL = COLOR1;
		PRIMARYENCHANTMENT = COLOR1;
		SECONDARYENCHANTMENT = COLOR1;
		CLASSUSE = Warrior;
		DURABILITY = 100;
		REQUIRED_STRENGTH = 10;
		DAMAGE_MIN = 5;
		DAMAGE_TYPE = BLADE;
		RANGE = 40.0;
		DAMAGE_COEFFICIENT = 1.5;
	END
	Bow
		CLASSUSE = Conjurer;
		DURABILITY = 50;
	END
END
ARMOR_DEFINITIONS
	LeatherArmor
		DESC = ArmorDesc;
		COLOR1 = 1 2 3;
		CLASSUSE = Warrior+Wizard;
		ARMOR_VALUE = 15.0;
	END
	ChainTunic
		CLASSUSE = Warrior;
	END
END
EFFECTIVENESS
	Eff1
		DESC = EffDesc;
		IDENTIFYDESC = EffIdent;
		WORTH = 100;
		COLOR = 5 6 7;
		ATTACKEFFECT = DiffModEff 3.5;
		ATTACKPREHITEFFECT = DiffModEff 2.0;
		ATTACKPREDAMAGEEFFECT = DiffModEff 1.0;
		DEFENDEFFECT = DiffModEff 4;
		DEFENDCOLLIDEEFFECT = DiffModEff 5;
		UPDATEEFFECT = DiffModEff;
		ENGAGEEFFECT = DiffModEff 6;
		DISENGAGEEFFECT = DiffModEff 7;
		ALLOWED_WEAPONS = ALL_WEAPONS + BOW - CROSSBOW;
		ALLOWED_ARMOR = ALL_ARMOR - PLATE_HELM;
		ALLOWED_POSITION = PRIMARY + SECONDARY;
	END
	Eff2
		PRIMARYDESC = Eff2Pri;
		SECONDARYDESC = Eff2Sec;
		WORTH = 50;
	END
END
MATERIAL
	Mat1
		WORTH = 10;
	END
END
ENCHANTMENT
	UserColor1
		COLOR = 11 22 33;
		WORTH = 25;
	END
END
`
	writeModBin(t, tmpDir, "modifier.bin", validMod)
	if err := s.Modif.Nox_xxx_parseModifierBin_412930("modifier.bin"); err != nil {
		t.Fatalf("parseModifierBin valid: %v", err)
	}
	if s.Modif.Colors[0][0] != (types.RGB{R: 11, G: 22, B: 33}) {
		t.Fatalf("UserColor1 = %+v", s.Modif.Colors[0][0])
	}

	// Register Sword and LeatherArmor types, then exercise Nox_xxx_equipWeapon_4131A0 in:
	// 1. Neither Host nor Client (early return without ready)
	// 2. Client mode (uses ClientTypeByID)
	// 3. Host mode (uses IndByID)
	// 4. Already ready (idempotent)
	_ = s.Types.ReadObjectType(&things.Thing{Name: "Sword"})
	_ = s.Types.ReadObjectType(&things.Thing{Name: "LeatherArmor"})
	s.Types.ClientTypeByID = func(id string) int { return s.Types.IndByID(id) }

	noxflags.ResetGame()
	s.Modif.ready = false
	s.Nox_xxx_equipWeapon_4131A0() // hits !GameClient return in weapons loop
	// Hit !GameClient return in armor loop by clearing weapons temporarily.
	savedW := s.Modif.Dword_5d4594_251600
	s.Modif.Dword_5d4594_251600 = nil
	s.Nox_xxx_equipWeapon_4131A0()
	s.Modif.Dword_5d4594_251600 = savedW

	noxflags.SetGame(noxflags.GameClient)
	s.Nox_xxx_equipWeapon_4131A0()
	s.Nox_xxx_equipWeapon_4131A0() // already ready

	s.Modif.ready = false
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	s.Nox_xxx_equipWeapon_4131A0()

	// Accessors on Modifier and ModifierEff.
	swordInd := s.Types.IndByID("Sword")
	armorInd := s.Types.IndByID("LeatherArmor")
	wMod := s.Modif.Nox_xxx_getProjectileClassById413250(swordInd)
	if wMod == nil || wMod.C() != unsafe.Pointer(wMod) || wMod.Index() != swordInd || wMod.ColorIndexes()[0] != 1 {
		t.Fatalf("weapon Modifier accessors mismatch: %+v", wMod)
	}
	_ = wMod.Desc()
	if s.Modif.Nox_xxx_getProjectileClassById413250(99999) != nil {
		t.Fatalf("missing weapon mod != nil")
	}
	aMod := s.Modif.Nox_xxx_equipClothFindDefByTT413270(armorInd)
	if aMod == nil || aMod.Index() != armorInd {
		t.Fatalf("armor Modifier accessors mismatch")
	}
	if s.Modif.Nox_xxx_equipClothFindDefByTT413270(99999) != nil {
		t.Fatalf("missing armor mod != nil")
	}

	effID := s.Modif.Nox_xxx_modifGetIdByName413290("Eff1")
	eff := s.Modif.Nox_xxx_modifGetDescById413330(effID)
	if eff == nil || eff.C() != unsafe.Pointer(eff) || eff.NamePtr() == nil || eff.DescPtr() == nil ||
		eff.Index() != effID || eff.Name() != "Eff1" {
		t.Fatalf("ModifierEff accessors mismatch")
	}
	_ = eff.Desc()
	eff2 := s.Modif.ListByType(0)
	if eff2 == nil || eff2.SecDescPtr() == nil {
		t.Fatalf("ListByType(0) / SecDescPtr mismatch")
	}
	eff.CallUpdateNil(nil)
	if !updCalled {
		t.Fatalf("CallUpdateNil did not invoke Update100")
	}
	if s.Modif.Nox_xxx_modifGetDescById413330(math.MaxUint8) != nil ||
		s.Modif.Nox_xxx_modifGetDescById413330(99999) != nil ||
		s.Modif.Nox_xxx_modifGetIdByName413290("") != math.MaxUint8 ||
		s.Modif.Nox_xxx_modifGetIdByName413290("NoSuchMod") != math.MaxUint8 {
		t.Fatalf("ModifierEff miss lookups failed")
	}

	// Nox_xxx_fireEffect_4E0550.
	var fireDmg int
	targ := &Object{
		serverHandle: s.handle,
		PosVec:       types.Ptf(50, 60),
		Damage:       NewDamage("fire_test", func(_ *Object, _ *Object, _ *Object, dmg int, _ object.DamageType) int { fireDmg = dmg; return 1 }),
	}
	s.NetSendPacketXxx = func(int, []byte, int, int, int) int { return 0 }
	s.Nox_xxx_fireEffect_4E0550(eff, nil, nil, targ)
	if fireDmg != 2 {
		t.Fatalf("fireEffect dmg = %d, want 2", fireDmg)
	}

	// Free all modifiers cleanly.
	s.Modif.Nox_xxx_freeWeaponArmorDefAndModifs_413060()

	// Error cases in Nox_xxx_parseModifierBin_412930 (every failing branch in weapons, armor, eff, mat, ench, allowlist, effect parse).
	errMods := []struct {
		name string
		text string
	}{
		{"bad_weapon_class", "WEAPON_DEFINITIONS\n W\n CLASSUSE = BadClass;\n END\nEND\n"},
		{"bad_armor_class", "ARMOR_DEFINITIONS\n A\n CLASSUSE = BadClass;\n END\nEND\n"},
		{"bad_eff_unknown_fn", "EFFECTIVENESS\n E\n ATTACKEFFECT = UnknownFn;\n END\nEND\n"},
		{"bad_eff_parse_fail", "EFFECTIVENESS\n E\n ATTACKEFFECT = DiffBadParse 1;\n END\nEND\n"},
		{"bad_eff_allow_w_base", "EFFECTIVENESS\n E\n ALLOWED_WEAPONS = BAD_BASE;\n END\nEND\n"},
		{"bad_eff_allow_w_term", "EFFECTIVENESS\n E\n ALLOWED_WEAPONS = ALL_WEAPONS + BAD_TERM;\n END\nEND\n"},
		{"bad_eff_allow_armor", "EFFECTIVENESS\n E\n ALLOWED_ARMOR = BAD_ARMOR;\n END\nEND\n"},
		{"bad_eff_allow_pos", "EFFECTIVENESS\n E\n ALLOWED_POSITION = BAD_POS;\n END\nEND\n"},
		{"bad_material", "MATERIAL\n M\n ALLOWED_POSITION = BAD_POS;\n END\nEND\n"},
		{"bad_enchant", "ENCHANTMENT\n N\n ALLOWED_POSITION = BAD_POS;\n END\nEND\n"},
	}
	for _, tc := range errMods {
		fname := tc.name + ".bin"
		writeModBin(t, tmpDir, fname, tc.text)
		if err := s.Modif.Nox_xxx_parseModifierBin_412930(fname); err == nil {
			t.Fatalf("case %s expected error, got nil", tc.name)
		}
		s.Modif.Nox_xxx_freeWeaponArmorDefAndModifs_413060()
	}
}

func TestDifferentialObjectTypes(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)

	// Exercise all cached fast ID helpers.
	fastNames := []string{
		"NPC", "Mimic", "CarnivorousPlant", "Polyp", "WillOWisp",
		"FishSmall", "FishBig", "Rat", "GreenFrog", "GameBall",
		"Crown", "Bomber", "Glyph", "SilverKey", "Gold",
		"QuestGoldPile", "QuestGoldChest", "Pixie", "Hecubah", "Necromancer",
		"Zombie", "VileZombie", "DeathBall", "Magic", "Flag",
	}
	for _, name := range fastNames {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType(%s): %v", name, err)
		}
	}
	fastIDs := []int{
		s.Types.NPCID(), s.Types.MimicID(), s.Types.CarnivorousPlantID(), s.Types.PolypID(), s.Types.WillOWispID(),
		s.Types.FishSmallID(), s.Types.FishBigID(), s.Types.RatID(), s.Types.GreenFrogID(), s.Types.GameBallID(),
		s.Types.CrownID(), s.Types.BomberID(), s.Types.GlyphID(), s.Types.SilverKeyID(), s.Types.GoldID(),
		s.Types.GoldPileID(), s.Types.GoldChestID(), s.Types.PixieID(), s.Types.HecubahID(), s.Types.NecromancerID(),
		s.Types.ZombieID(), s.Types.VileZombieID(), s.Types.DeathBallID(), s.Types.MagicID(), s.Types.FlagID(),
	}
	for i, id := range fastIDs {
		if id <= 0 {
			t.Fatalf("fastID[%d] (%s) = %d", i, fastNames[i], id)
		}
	}

	// Register temporary test callbacks & failing parsers for every parse* hook.
	const (
		okKey     = "__ot_ok__"
		zeroKey   = "__ot_zero__"
		errKey    = "__ot_err__"
		monUpdKey = "__ot_mon_upd__"
		trgUpdKey = "__ot_trg_upd__"
		holColKey = "__ot_hol_col__"
	)
	t.Cleanup(func() {
		delete(createFuncs, okKey)
		delete(initFuncs, okKey)
		delete(initFuncs, errKey)
		delete(initParseFuncs, errKey)
		delete(updateFuncs, okKey)
		delete(updateFuncs, zeroKey)
		delete(updateFuncs, errKey)
		delete(updateFuncs, monUpdKey)
		delete(updateFuncs, trgUpdKey)
		delete(updateParseFuncs, okKey)
		delete(updateParseFuncs, errKey)
		delete(collideFuncs, okKey)
		delete(collideFuncs, zeroKey)
		delete(collideFuncs, errKey)
		delete(collideFuncs, holColKey)
		delete(collideParseFuncs, okKey)
		delete(collideParseFuncs, errKey)
		delete(useFuncs, okKey)
		delete(useFuncs, zeroKey)
		delete(useFuncs, errKey)
		delete(useParseFuncs, okKey)
		delete(useParseFuncs, errKey)
		delete(damageFuncs, okKey)
		delete(damageSoundFuncs, okKey)
		delete(deathFuncs, okKey)
		delete(deathFuncs, zeroKey)
		delete(deathFuncs, errKey)
		delete(deathParseFuncs, okKey)
		delete(deathParseFuncs, errKey)
		delete(dropFuncs, okKey)
		delete(dropFuncs, errKey)
		delete(dropParseFuncs, okKey)
		delete(dropParseFuncs, errKey)
		delete(pickupFuncs, okKey)
		delete(pickupFuncs, errKey)
		delete(pickupParseFuncs, okKey)
		delete(pickupParseFuncs, errKey)
		delete(xferFuncs, okKey)
	})
	failParse := func(*ObjectType, []string) error { return errors.New("boom") }
	okParse := func(*ObjectType, []string) error { return nil }

	RegisterObjectCreate(okKey, NewCreate(okKey, func(*Object) {}))
	RegisterObjectInit(okKey, NewInit(okKey, func(*Object) {}), 8)
	RegisterObjectInit(errKey, nil, 8)
	initParseFuncs[errKey] = failParse

	RegisterObjectUpdate(okKey, NewUpdate(okKey, func(*Object) {}), 16)
	RegisterObjectUpdate(zeroKey, nil, 0)
	RegisterObjectUpdate(errKey, nil, 16)
	RegisterObjectUpdate(monUpdKey, nil, unsafe.Sizeof(MonsterUpdateData{}))
	RegisterObjectUpdate(trgUpdKey, nil, 64)
	RegisterObjectUpdateParse(okKey, okParse)
	RegisterObjectUpdateParse(errKey, failParse)

	RegisterObjectCollide(okKey, NewCollide(okKey, func(*Object, *Object, *types.Pointf) int { return 0 }), 16)
	RegisterObjectCollide(zeroKey, nil, 0)
	RegisterObjectCollide(errKey, nil, 16)
	RegisterObjectCollide(holColKey, nil, unsafe.Sizeof(HoleCollideData{}))
	RegisterObjectCollideParse(okKey, okParse)
	RegisterObjectCollideParse(errKey, failParse)

	RegisterObjectUse(okKey, NewUse(okKey, func(*Object, *Object) bool { return true }), 16)
	RegisterObjectUse(zeroKey, nil, 0)
	RegisterObjectUse(errKey, nil, 16)
	RegisterObjectUseParse(okKey, okParse)
	RegisterObjectUseParse(errKey, failParse)

	RegisterObjectDamage(okKey, NewDamage(okKey, func(*Object, *Object, *Object, int, object.DamageType) int { return 0 }))
	RegisterObjectDamageSound(okKey, NewDamageSound(okKey, func(*Object, *Object) int { return 0 }))

	RegisterObjectDeath(okKey, NewDeath(okKey, func(*Object) {}), 16)
	RegisterObjectDeath(zeroKey, nil, 0)
	RegisterObjectDeath(errKey, nil, 16)
	RegisterObjectDeathParse(okKey, okParse)
	RegisterObjectDeathParse(errKey, failParse)

	RegisterObjectDrop(okKey, NewDrop(okKey, func(*Object, *Object, types.Pointf) bool { return true }))
	RegisterObjectDrop(errKey, nil)
	dropParseFuncs[okKey] = okParse
	dropParseFuncs[errKey] = failParse

	RegisterObjectPickup(okKey, NewPickup(okKey, func(*Object, *Object, int, int) bool { return true }))
	RegisterObjectPickup(errKey, nil)
	pickupParseFuncs[okKey] = okParse
	pickupParseFuncs[errKey] = failParse

	RegisterObjectXfer(okKey, NewXfer(okKey, func(*Object, unsafe.Pointer) int { return 0 }))

	// Rich ReadObjectType covering fields, warnings on bad class/subclass/flag/material, shapes, special names, Monster/Trigger/Hole, Draw.
	price := 100
	spd := 64
	hp := 50
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:        "Boulder",
		Mass:        5,
		Weight:      10,
		Price:       &price,
		Experience:  25,
		ZSize:       &things.ZSize{Bottom: 20, Top: 10}, // v2 < v1 clamp
		Speed:       &spd,
		Class:       []things.Class{"IMMOBILE", "MISSILE", "WEAPON", "BAD_CLASS"},
		SubClass:    []things.SubClass{"STAFF", "BAD_SUB"},
		Flags:       []things.Flag{"ACTIVE", "BAD_FLAG"},
		Material:    []things.Material{"WOOD", "BAD_MAT"},
		Health:      &hp,
		Menu:        &things.ImageRef{Ind: 3},
		Extent:      things.Circle{R: 10},
		OnCreate:    &things.ProcFunc{Name: okKey},
		OnInit:      &things.ProcFunc{Name: okKey},
		OnUpdate:    &things.ProcFunc{Name: okKey},
		OnCollide:   &things.ProcFunc{Name: okKey},
		OnUse:       &things.ProcFunc{Name: okKey},
		OnDamage:    &things.ProcFunc{Name: okKey},
		DamageSound: okKey,
		OnDie:       &things.ProcFunc{Name: okKey},
		OnDrop:      &things.ProcFunc{Name: okKey},
		OnPickup:    &things.ProcFunc{Name: okKey},
		OnXfer:      &things.ProcFunc{Name: okKey},
	}); err != nil {
		t.Fatalf("ReadObjectType(Boulder): %v", err)
	}
	boulder := s.Types.ByID("Boulder")
	if boulder.Health().C() != unsafe.Pointer(boulder.Health()) || boulder.Material() == 0 ||
		boulder.WeaponClass() == 0 || boulder.OtherClass() == 0 || boulder.ArmorClass() != 0 || boulder.MonsterClass() != 0 ||
		!strings.Contains(boulder.String(), "Boulder") {
		t.Fatalf("Boulder accessors failed")
	}
	// Non-monster UpdateDataMonster panics.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected UpdateDataMonster on non-monster to panic")
			}
		}()
		boulder.UpdateDataMonster()
	}()
	// MarshalJSON + nil ObjectType.
	if jb, err := boulder.MarshalJSON(); err != nil || !strings.Contains(string(jb), "Boulder") {
		t.Fatalf("MarshalJSON failed: %s, %v", jb, err)
	}
	var nilOT *ObjectType
	if nilOT.Ind() != 0 || nilOT.dump() != nil || s.Types.protectType(nil) != 0 {
		t.Fatalf("nil ObjectType helpers failed")
	}

	// Rock7, Center, Box, Armor, OtherClass on non-unit, Monster + MonsterDraw, Trigger, Hole, PlayerDraw.
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:   "Rock7",
		Extent: things.Center{},
		OnInit: &things.ProcFunc{Name: "NoInit"},
	}); err != nil {
		t.Fatalf("ReadObjectType(Rock7): %v", err)
	}
	if s.Types.ByID("Rock7").OtherClass() != 0 || s.Types.ByID("Rock7").WeaponClass() != 0 {
		t.Fatalf("Rock7 OtherClass/WeaponClass != 0")
	}
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:      "ArmorType",
		Class:     []things.Class{"ARMOR"},
		SubClass:  []things.SubClass{"SHIELD"},
		Extent:    things.Box{W: 20, H: 20},
		OnUpdate:  &things.ProcFunc{Name: zeroKey},
		OnCollide: &things.ProcFunc{Name: zeroKey},
		OnUse:     &things.ProcFunc{Name: zeroKey},
		OnDie:     &things.ProcFunc{Name: zeroKey},
	}); err != nil {
		t.Fatalf("ReadObjectType(ArmorType): %v", err)
	}
	if s.Types.ByID("ArmorType").ArmorClass() == 0 {
		t.Fatalf("ArmorType ArmorClass == 0")
	}
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:     "MonType",
		Class:    []things.Class{"MONSTER"},
		SubClass: []things.SubClass{"NPC"},
		OnUpdate: &things.ProcFunc{Name: monUpdKey},
		Draw: things.MonsterDraw{
			Anims: []things.MonsterAnimation{
				{Type: 0, Sound: "SwordSwing", FramesPerDir: 4, Field10: 1, Kind: things.AnimationLoop},
			},
		},
	}); err != nil {
		t.Fatalf("ReadObjectType(MonType): %v", err)
	}
	if s.Types.ByID("MonType").MonsterClass() == 0 {
		t.Fatalf("MonType MonsterClass == 0")
	}
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:     "TrgType",
		Class:    []things.Class{"TRIGGER"},
		OnUpdate: &things.ProcFunc{Name: trgUpdKey},
	}); err != nil {
		t.Fatalf("ReadObjectType(TrgType): %v", err)
	}
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:      "HolType",
		Class:     []things.Class{"HOLE"},
		OnCollide: &things.ProcFunc{Name: holColKey},
	}); err != nil {
		t.Fatalf("ReadObjectType(HolType): %v", err)
	}
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:  "PlType",
		Class: []things.Class{"PLAYER"},
		Draw: things.PlayerDraw{
			Anims: map[player.AnimType]*things.PlayerAnim{
				player.AnimIdle: {FramesPerDir: 8, Field8: 2},
			},
		},
	}); err != nil {
		t.Fatalf("ReadObjectType(PlType): %v", err)
	}
	if f1, f2 := s.PlayerAnimFrames(0); f1 != 8 || f2 != 2 {
		t.Fatalf("PlayerAnimFrames(0) = (%d,%d), want (8,2)", f1, f2)
	}
	if f1, f2 := s.PlayerAnimFrames(-1); f1 != 0 || f2 != 0 {
		t.Fatalf("PlayerAnimFrames(-1) = (%d,%d), want (0,0)", f1, f2)
	}

	// Unknown handlers log & return nil; error paths in every parse* + unsupported shape + MonsterDraw errors.
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:      "UnknownHandlers",
		OnInit:    &things.ProcFunc{Name: "__unk_i__"},
		OnUpdate:  &things.ProcFunc{Name: "__unk_u__"},
		OnCollide: &things.ProcFunc{Name: "__unk_c__"},
		OnUse:     &things.ProcFunc{Name: "__unk_use__"},
		OnDie:     &things.ProcFunc{Name: "__unk_die__"},
		OnDrop:    &things.ProcFunc{Name: "__unk_drp__"},
		OnPickup:  &things.ProcFunc{Name: "__unk_pck__"},
	}); err != nil {
		t.Fatalf("UnknownHandlers: %v", err)
	}

	// objectDirectionInitParse invalid arg1 / arg2 / count.
	var dirOT ObjectType
	dirBuf, freeDir := alloc.Make([]int32{}, 2)
	defer freeDir()
	dirOT.InitData = unsafe.Pointer(&dirBuf[0])
	if err := objectDirectionInitParse(&dirOT, []string{"1"}); err == nil {
		t.Fatalf("dir parse 1 arg expected error")
	}
	if err := objectDirectionInitParse(&dirOT, []string{"bad", "2"}); err == nil {
		t.Fatalf("dir parse bad arg0 expected error")
	}
	if err := objectDirectionInitParse(&dirOT, []string{"1", "bad"}); err == nil {
		t.Fatalf("dir parse bad arg1 expected error")
	}
	if err := objectDirectionInitParse(&dirOT, []string{"10", "20"}); err != nil || dirBuf[0] != 10 || dirBuf[1] != 20 {
		t.Fatalf("dir parse valid failed: %v, %v", err, dirBuf)
	}

	badThings := []*things.Thing{
		{Name: "BadShape", Extent: struct{ things.Extent }{}},
		{Name: "BadCreate", OnCreate: &things.ProcFunc{Name: "__bad_create__"}},
		{Name: "BadInit", OnInit: &things.ProcFunc{Name: errKey}},
		{Name: "BadUpdate", OnUpdate: &things.ProcFunc{Name: errKey}},
		{Name: "BadCollide", OnCollide: &things.ProcFunc{Name: errKey}},
		{Name: "BadUse", OnUse: &things.ProcFunc{Name: errKey}},
		{Name: "BadDie", OnDie: &things.ProcFunc{Name: errKey}},
		{Name: "BadDrop", OnDrop: &things.ProcFunc{Name: errKey}},
		{Name: "BadPickup", OnPickup: &things.ProcFunc{Name: errKey}},
		{Name: "BadXfer", OnXfer: &things.ProcFunc{Name: "__bad_xfer__"}},
		{Name: "BadMonNoUD", Class: []things.Class{"MONSTER"}, Draw: things.MonsterDraw{}},
		{Name: "BadMonAnimIdx", Class: []things.Class{"MONSTER"}, OnUpdate: &things.ProcFunc{Name: monUpdKey}, Draw: things.MonsterDraw{Anims: []things.MonsterAnimation{{Type: 99}}}},
	}
	for _, bt := range badThings {
		if err := s.Types.ReadObjectType(bt); err == nil {
			t.Fatalf("expected error for %s", bt.Name)
		}
	}

	// ByInd, List, Count, enable/disable (both allowed states), CheckTypes (ok, circle too big, box too big), ProtectTypeCheck.
	if s.Types.ByInd(math.MaxUint16) != nil || s.Types.ByInd(-1) != nil || len(s.Types.List()) == 0 || s.Types.Count() <= 1 {
		t.Fatalf("ByInd/List/Count mismatch")
	}
	boulder.SetAllowed(false)
	boulder.SetAllowed(false) // already false
	s.ProtectTypeCheck()
	boulder.SetAllowed(true)
	boulder.SetAllowed(true) // already true
	s.ProtectTypeCheck()
	if err := s.CheckTypes(); err != nil {
		t.Fatalf("CheckTypes valid: %v", err)
	}
	// Oversized circle.
	origR := boulder.Shape.Circle.R
	boulder.Shape.Circle.R = 50
	if err := s.CheckTypes(); err == nil {
		t.Fatalf("CheckTypes oversized circle expected error")
	}
	boulder.Shape.Circle.R = origR
	// Oversized box.
	armorT := s.Types.ByID("ArmorType")
	armorT.flags &^= object.FlagNoCollide
	armorT.Shape.Box.W = 200
	armorT.Shape.Box.H = 200
	if err := s.CheckTypes(); err == nil {
		t.Fatalf("CheckTypes oversized box expected error")
	}
	armorT.Shape.Box.W = 20
	armorT.Shape.Box.H = 20

	// Sub_4F40A0: all branches.
	if s.Sub_4F40A0(nil) != 0 {
		t.Fatalf("Sub_4F40A0(nil) != 0")
	}
	okObj := &Object{TypeInd: uint16(boulder.Ind()), ObjFlags: boulder.Flags(), Field5: boulder.Field9}
	okObj.ScriptPickup.Func = -1
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	if s.Sub_4F40A0(okObj) != 0 {
		t.Fatalf("Sub_4F40A0(okObj) != 0")
	}
	okObj.ScriptPickup.Func = 5
	if s.Sub_4F40A0(okObj) != -1 {
		t.Fatalf("Sub_4F40A0(ScriptPickup) != -1")
	}
	okObj.ScriptPickup.Func = -1
	noxflags.SetGame(noxflags.GameFlag22)
	okObj.Field189 = &ObjectEditData{}
	okObj.Field189.Handlers[0][0] = 'x'
	if s.Sub_4F40A0(okObj) != -1 {
		t.Fatalf("Sub_4F40A0(GameFlag22 handler) != -1")
	}
	okObj.Field189.Handlers[0][0] = 0
	okObj.Field5 ^= 0x2
	if s.Sub_4F40A0(okObj) != -1 {
		t.Fatalf("Sub_4F40A0(Field5 diff) != -1")
	}
	okObj.Field5 = boulder.Field9
	okObj.ObjFlags ^= 0x2
	if s.Sub_4F40A0(okObj) != -1 {
		t.Fatalf("Sub_4F40A0(ObjFlags diff) != -1")
	}
	okObj.ObjFlags = boulder.Flags()
	okObj.TeamVal.ID = 1
	if s.Sub_4F40A0(okObj) != -1 {
		t.Fatalf("Sub_4F40A0(Team) != -1")
	}
	okObj.TeamVal.ID = 0
	okObj.Field129 = &Object{}
	if s.Sub_4F40A0(okObj) != -1 {
		t.Fatalf("Sub_4F40A0(Field129) != -1")
	}
	okObj.Field129 = nil
	okObj.InvFirstItem = &Object{}
	if s.Sub_4F40A0(okObj) != -1 {
		t.Fatalf("Sub_4F40A0(InvFirstItem) != -1")
	}
	okObj.InvFirstItem = nil
	idPtr, freeID := alloc.CString("myid")
	defer freeID()
	okObj.IDPtr = unsafe.Pointer(idPtr)
	if s.Sub_4F40A0(okObj) != -1 {
		t.Fatalf("Sub_4F40A0(ID) != -1")
	}

	// FreeObjectTypes & idempotent second Free().
	s.FreeObjectTypes()
	s.FreeObjectTypes()
}
