package opennox

import (
	"bytes"
	"encoding/binary"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

func buildAbilBin(id string, f36 byte, refs []struct {
	ind  int32
	ind2 byte
	name string
}, nameID, descID, s1, s2, s3 string) []byte {
	var b bytes.Buffer
	writeStr8 := func(s string) {
		b.WriteByte(byte(len(s)))
		b.WriteString(s)
	}
	writeStr16 := func(s string) {
		_ = binary.Write(&b, binary.LittleEndian, uint16(len(s)))
		b.WriteString(s)
	}
	writeStr8(id)
	b.WriteByte(f36)
	for _, r := range refs {
		_ = binary.Write(&b, binary.LittleEndian, r.ind)
		if r.ind == -1 {
			b.WriteByte(r.ind2)
			writeStr8(r.name)
		}
	}
	writeStr8(nameID)
	writeStr16(descID)
	writeStr8(s1)
	writeStr8(s2)
	writeStr8(s3)
	return b.Bytes()
}

func TestDifferentialAbilitiesCore(t *testing.T) {
	balYml := `BerserkerChargeDelay: 10
BerserkerChargeDuration: 20
WarcryDelay: 12
WarCryDuration: 25
HarpoonDelay: 15
HarpoonDuration: 30
TreadLightlyDelay: 18
TreadLightlyDuration: 35
EyeOfTheWolfDelay: 20
EyeOfTheWolfDuration: 40
`
	spellsYml := `- name: SPELL_NULLIFY
`
	env := setupDiffSpellEnv(t, balYml, spellsYml)
	s := env.s
	ab := &s.abilities

	// Uninitialized abilityNameToN panics.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected panic on uninitialized abilityNameToN")
			}
		}()
		var uninit serverAbilities
		_ = uninit.nox_xxx_abilityNameToN_424D80("ABILITY_BERSERKER_CHARGE")
	}()

	// reloadGamedata + getters + bookFirstKnownAbil/bookNextKnownAbil when empty.
	ab.reloadGamedata()
	if got := nox_xxx_abilityCooldown_4252D0(int(server.AbilityBerserk)); got != 10 {
		t.Fatalf("Berserk delay = %d, want 10", got)
	}
	if got := nox_xxx_abilityCooldown_4252D0(int(server.AbilityInvalid)); got != 0 {
		t.Fatalf("Invalid delay = %d, want 0", got)
	}
	if got := nox_xxx_bookFirstKnownAbil_425330(); got != 0 {
		t.Fatalf("bookFirstKnownAbil empty = %d, want 0", got)
	}
	if got := nox_xxx_bookNextKnownAbil_425350(0); got != 0 {
		t.Fatalf("bookNextKnownAbil empty = %d, want 0", got)
	}
	if got := nox_xxx_abilityGetName_0_425260(int(server.AbilityInvalid)); got != "" {
		t.Fatalf("invalid ability name = %q", got)
	}
	if got := nox_xxx_abilityGetName_0_425260(int(server.AbilityBerserk)); got != "" {
		t.Fatalf("unknown ability name = %q", got)
	}
	if got := sub_4252F0(int(server.AbilityInvalid)); got != "" {
		t.Fatalf("invalid ability desc = %q", got)
	}
	if got := nox_xxx_spellGetAbilityIcon_425310(-1, 0); got != nil {
		t.Fatalf("negative abil icon != nil")
	}
	if got := nox_xxx_spellGetAbilityIcon_425310(int(server.AbilityMax), 0); got != nil {
		t.Fatalf("overflow abil icon != nil")
	}
	if got := ab.getIcon(server.AbilityBerserk, 99); got != nil {
		t.Fatalf("invalid icon index != nil")
	}
	if got := ab.getSound(server.AbilityBerserk, 99); got != 0 {
		t.Fatalf("invalid sound index != 0")
	}

	// thingsReadAll: n <= 0 returns nil.
	{
		var b bytes.Buffer
		_ = binary.Write(&b, binary.LittleEndian, int32(0))
		raw := b.Bytes()
		if err := ab.thingsReadAll(binfile.NewMemFile(unsafe.Pointer(&raw[0]), len(raw))); err != nil {
			t.Fatalf("thingsReadAll(0) err = %v", err)
		}
	}
	// thingsReadAll: n = 1 with error propagates error.
	{
		var b bytes.Buffer
		_ = binary.Write(&b, binary.LittleEndian, int32(1))
		raw := b.Bytes()
		if err := ab.thingsReadAll(binfile.NewMemFile(unsafe.Pointer(&raw[0]), len(raw))); err == nil {
			t.Fatalf("expected error on truncated thingsReadAll")
		}
	}

	// Exercise all thingsRead & readImageRefAbil error branches.
	readAbil := func(raw []byte) error {
		mf := binfile.NewMemFile(unsafe.Pointer(&raw[0]), len(raw))
		return ab.thingsRead(mf)
	}
	// 1. Truncated id string.
	if err := readAbil([]byte{5, 'A'}); err == nil {
		t.Fatalf("expected error on truncated id")
	}
	// 2. Unsupported ability name.
	if err := readAbil([]byte{3, 'B', 'A', 'D'}); err == nil {
		t.Fatalf("expected error on unsupported ability")
	}
	// Valid full payload, then slice prefixes to hit every error branch!
	fullRefs := []struct {
		ind  int32
		ind2 byte
		name string
	}{
		{ind: 1},
		{ind: -1, ind2: 0, name: "img2"},
		{ind: 2},
	}
	full := buildAbilBin("ABILITY_BERSERKER_CHARGE", 7, fullRefs, "NameID", "DescID",
		sound.SoundHitWoodBreakable.String(),
		sound.SoundHitMetalBreakable.String(),
		sound.SoundHitStoneBreakable.String(),
	)
	// Truncate inside icon 1 (-1 with missing string), icon 2, icon 3, name, desc, sound1, sound2, sound3.
	badIcon1 := buildAbilBin("ABILITY_BERSERKER_CHARGE", 1, []struct {
		ind  int32
		ind2 byte
		name string
	}{{ind: -1, ind2: 0, name: "x"}}, "", "", "", "", "")
	// Slice right before the name bytes of icon 1 -> ReadString8 error inside readImageRefAbil.
	idLen := 1 + len("ABILITY_BERSERKER_CHARGE")
	// icon1 starts at idLen+1; after int32(-1) + byte(0) + byte(len=1), cutting off the last char fails ReadString8.
	if err := readAbil(badIcon1[:idLen+1+4+1+1]); err == nil {
		t.Fatalf("expected error on icon1 ReadString8")
	}
	// icon2 fail: icon1=0 (4 bytes), icon2=-1 + ind2 + len=5 without chars.
	{
		var b bytes.Buffer
		b.WriteByte(byte(len("ABILITY_BERSERKER_CHARGE")))
		b.WriteString("ABILITY_BERSERKER_CHARGE")
		b.WriteByte(1)
		_ = binary.Write(&b, binary.LittleEndian, int32(0))
		_ = binary.Write(&b, binary.LittleEndian, int32(-1))
		b.WriteByte(0)
		b.WriteByte(5) // truncated
		if err := readAbil(b.Bytes()); err == nil {
			t.Fatalf("expected error on icon2")
		}
	}
	// icon3 fail: icon1=0, icon2=0, icon3=-1 + ind2 + len=5 without chars.
	{
		var b bytes.Buffer
		b.WriteByte(byte(len("ABILITY_BERSERKER_CHARGE")))
		b.WriteString("ABILITY_BERSERKER_CHARGE")
		b.WriteByte(1)
		_ = binary.Write(&b, binary.LittleEndian, int32(0))
		_ = binary.Write(&b, binary.LittleEndian, int32(0))
		_ = binary.Write(&b, binary.LittleEndian, int32(-1))
		b.WriteByte(0)
		b.WriteByte(5)
		if err := readAbil(b.Bytes()); err == nil {
			t.Fatalf("expected error on icon3")
		}
	}
	// Truncate name, desc, sound1, sound2, sound3.
	{
		prefix := func() *bytes.Buffer {
			var b bytes.Buffer
			b.WriteByte(byte(len("ABILITY_BERSERKER_CHARGE")))
			b.WriteString("ABILITY_BERSERKER_CHARGE")
			b.WriteByte(1)
			_ = binary.Write(&b, binary.LittleEndian, int32(0))
			_ = binary.Write(&b, binary.LittleEndian, int32(0))
			_ = binary.Write(&b, binary.LittleEndian, int32(0))
			return &b
		}
		// bad name
		b := prefix()
		b.WriteByte(5)
		if err := readAbil(b.Bytes()); err == nil {
			t.Fatalf("expected error on name")
		}
		// bad desc
		b = prefix()
		b.WriteByte(1)
		b.WriteByte('n')
		_ = binary.Write(b, binary.LittleEndian, uint16(5))
		if err := readAbil(b.Bytes()); err == nil {
			t.Fatalf("expected error on desc")
		}
		// bad sound1
		b = prefix()
		b.WriteByte(1)
		b.WriteByte('n')
		_ = binary.Write(b, binary.LittleEndian, uint16(1))
		b.WriteByte('d')
		b.WriteByte(5)
		if err := readAbil(b.Bytes()); err == nil {
			t.Fatalf("expected error on sound1")
		}
		// bad sound2
		b = prefix()
		b.WriteByte(1)
		b.WriteByte('n')
		_ = binary.Write(b, binary.LittleEndian, uint16(1))
		b.WriteByte('d')
		b.WriteByte(0)
		b.WriteByte(5)
		if err := readAbil(b.Bytes()); err == nil {
			t.Fatalf("expected error on sound2")
		}
		// bad sound3
		b = prefix()
		b.WriteByte(1)
		b.WriteByte('n')
		_ = binary.Write(b, binary.LittleEndian, uint16(1))
		b.WriteByte('d')
		b.WriteByte(0)
		b.WriteByte(0)
		b.WriteByte(5)
		if err := readAbil(b.Bytes()); err == nil {
			t.Fatalf("expected error on sound3")
		}
	}

	// Read valid abilities: first with GameClient unset (exercises ind != -1 in readImageRefAbil),
	// then with GameClient set using ind == -1 (exercises ThingsImageRef safely without video.bag).
	if err := readAbil(full); err != nil {
		t.Fatalf("thingsRead(full) err = %v", err)
	}
	noxflags.SetGame(noxflags.GameClient)
	extRefs := []struct {
		ind  int32
		ind2 byte
		name string
	}{
		{ind: -1, ind2: 0, name: "img1"},
		{ind: -1, ind2: 0, name: "img2"},
		{ind: -1, ind2: 0, name: "img3"},
	}
	rec1 := buildAbilBin("ABILITY_BERSERKER_CHARGE", 7, extRefs, "NameID", "DescID",
		sound.SoundHitWoodBreakable.String(),
		sound.SoundHitMetalBreakable.String(),
		sound.SoundHitStoneBreakable.String(),
	)
	rec2 := buildAbilBin("ABILITY_WARCRY", 9, extRefs, "WarcryName", "WarcryDesc", "", "", "")
	{
		var b bytes.Buffer
		_ = binary.Write(&b, binary.LittleEndian, int32(2))
		b.Write(rec1)
		b.Write(rec2)
		raw := b.Bytes()
		if err := ab.thingsReadAll(binfile.NewMemFile(unsafe.Pointer(&raw[0]), len(raw))); err != nil {
			t.Fatalf("thingsReadAll valid err = %v", err)
		}
	}
	noxflags.UnsetGame(noxflags.GameClient)
	ab.Free()
	ab.Init(s)
	// Reload gamedata since thingsRead resets *def = AbilityDef{}.
	ab.reloadGamedata()

	// Verify icons, sounds, book iteration, field36.
	img0 := &noxrender.Image{}
	img1 := &noxrender.Image{}
	img2 := &noxrender.Image{}
	ab.defs[server.AbilityBerserk].icon8 = img0
	ab.defs[server.AbilityBerserk].icon12 = img1
	ab.defs[server.AbilityBerserk].icon16 = img2
	if ab.getIcon(server.AbilityBerserk, 0) != img0 ||
		ab.getIcon(server.AbilityBerserk, 1) != img1 ||
		ab.getIcon(server.AbilityBerserk, 2) != img2 {
		t.Fatalf("ability icons mismatch")
	}
	ab.defs[server.AbilityBerserk].icon8 = nil
	if nox_xxx_spellGetAbilityIcon_425310(int(server.AbilityBerserk), 0) != nil {
		t.Fatalf("expected nil icon handle")
	}
	if ab.getSound(server.AbilityBerserk, 0) != sound.SoundHitWoodBreakable ||
		ab.getSound(server.AbilityBerserk, 1) != sound.SoundHitMetalBreakable ||
		ab.getSound(server.AbilityBerserk, 2) != sound.SoundHitStoneBreakable {
		t.Fatalf("ability sounds mismatch")
	}
	if got := nox_xxx_bookFirstKnownAbil_425330(); got != int(server.AbilityBerserk) {
		t.Fatalf("bookFirstKnownAbil = %d, want %d", got, server.AbilityBerserk)
	}
	if got := nox_xxx_bookNextKnownAbil_425350(int(server.AbilityBerserk)); got != int(server.AbilityWarcry) {
		t.Fatalf("bookNextKnownAbil = %d, want %d", got, server.AbilityWarcry)
	}
	if got := nox_xxx_bookNextKnownAbil_425350(int(server.AbilityWarcry)); got != 0 {
		t.Fatalf("bookNextKnownAbil end = %d, want 0", got)
	}
	if got := sub_425450(int(server.AbilityBerserk)); got != 7 {
		t.Fatalf("sub_425450 = %d, want 7", got)
	}
	_ = nox_xxx_abilityGetName_0_425260(int(server.AbilityBerserk))
	_ = sub_4252F0(int(server.AbilityBerserk))

	// Setup Warrior and Wizard players.
	pWar, war := setupDiffPlayerWithUnit(t, s, 0, "Warrior", player.Warrior, types.Ptf(200, 200))
	s.Players.SetHost(pWar, war)
	for i := server.AbilityInvalid + 1; i < server.AbilityMax; i++ {
		pWar.SpellLvl[i] = 3
	}
	_, wiz := setupDiffPlayerWithUnit(t, s, 1, "Wizard", player.Wizard, types.Ptf(220, 200))
	nonPlr := diffNewServerObj(s)
	nonPlr.ObjClass = object.ClassMonster

	// Do guards: nil, invalid abil, dead, non-player, non-warrior.
	nox_xxx_playerExecuteAbil_4FBB70(nil, int(server.AbilityBerserk))
	ab.Do(war, server.AbilityInvalid)
	war.ObjFlags |= object.FlagDead
	ab.Do(war, server.AbilityBerserk)
	war.ObjFlags &^= object.FlagDead
	ab.Do(nonPlr, server.AbilityBerserk)
	ab.Do(wiz, server.AbilityBerserk)

	// CTF flag blocks Berserk.
	noxflags.SetGame(noxflags.GameModeCTF)
	nonFlagItem := diffNewServerObj(s)
	nonFlagItem.ObjClass = object.ClassWeapon
	flagItem := diffNewServerObj(s)
	flagItem.ObjClass = object.ClassFlag
	nonFlagItem.InvNextItem = flagItem
	war.InvFirstItem = nonFlagItem
	ab.Do(war, server.AbilityBerserk)
	if s.Abils.IsActive(war, server.AbilityBerserk) {
		t.Fatalf("Berserk should be blocked while carrying CTF flag")
	}
	war.InvFirstItem = nil
	noxflags.UnsetGame(noxflags.GameModeCTF)

	// Mutual exclusion: Berserk blocked by Warcry/Harpoon, Warcry blocked by Berserk/Harpoon, Harpoon blocked by Warcry/Berserk.
	ad := s.Abils.GetFor(war)
	ad.ExecList = &server.ExecAbilityClass{Abil: server.AbilityWarcry, Active: 1, Frame: 999}
	ab.Do(war, server.AbilityBerserk)
	ab.Do(war, server.AbilityHarpoon)
	ab.Do(war, server.AbilityWarcry) // same abil already active

	ad.ExecList = &server.ExecAbilityClass{Abil: server.AbilityBerserk, Active: 1, Frame: 999}
	ab.Do(war, server.AbilityWarcry)
	ab.Do(war, server.AbilityHarpoon)

	ad.ExecList = &server.ExecAbilityClass{Abil: server.AbilityHarpoon, Active: 1, Frame: 999}
	ab.Do(war, server.AbilityBerserk)
	ab.Do(war, server.AbilityWarcry)
	ad.ExecList = nil

	// PlayerState12 and airborne (non-coop) block abilities.
	war.UpdateDataPlayer().State = server.PlayerState12
	ab.Do(war, server.AbilityBerserk)
	war.UpdateDataPlayer().State = server.PlayerState13
	war.ObjFlags |= object.FlagAirborne
	ab.Do(war, server.AbilityBerserk)
	war.ObjFlags &^= object.FlagAirborne

	// SpellLvl == 0 offline blocks ability.
	pWar.SpellLvl[server.AbilityBerserk] = 0
	ab.Do(war, server.AbilityBerserk)
	pWar.SpellLvl[server.AbilityBerserk] = 3

	// Field3656 == 1 blocks Berserk.
	pWar.Field3656 = 1
	ab.Do(war, server.AbilityBerserk)
	pWar.Field3656 = 0

	// Cooldown != 0 blocks ability.
	ad.Cooldowns[server.AbilityBerserk] = 5
	ab.Do(war, server.AbilityBerserk)
	ad.Cooldowns[server.AbilityBerserk] = 0

	// Execute Berserk (ad.ExecList == nil), then TreadLightly (ad.ExecList != nil -> sets Prev!).
	ab.Do(war, server.AbilityBerserk)
	if !s.Abils.IsActive(war, server.AbilityBerserk) {
		t.Fatalf("Berserk should be active after Do")
	}
	ab.Do(war, server.AbilityTreadLightly)
	if !s.Abils.IsActive(war, server.AbilityTreadLightly) {
		t.Fatalf("TreadLightly should be active after Do")
	}
	ab.Do(war, server.AbilityInfravis)
	// Also test sub_4FC670 + sub_4FC680 in Coop mode.
	noxflags.SetGame(noxflags.GameModeCoop)
	sub_4FC670(int(server.AbilityWarcry))
	ab.sub_4FC680()
	if ab.curxxx != 0 {
		t.Fatalf("sub_4FC680 did not clear curxxx")
	}
	noxflags.UnsetGame(noxflags.GameModeCoop)

	// netAbilRepotState wrapper.
	nox_xxx_netAbilRepotState_4D8100(war, server.AbilityBerserk, 1)

	// do() with dead unit returns early, and all 5 switch branches.
	war.ObjFlags |= object.FlagDead
	ab.do(war, server.AbilityBerserk)
	war.ObjFlags &^= object.FlagDead
	ab.do(war, server.AbilityWarcry)
	ab.do(war, server.AbilityHarpoon)

	// DisableAbility: nil, invalid, Harpoon, TreadLightly, Infravis, Warcry.
	sub_4FC300(nil, int(server.AbilityWarcry))
	sub_4FC300(war, int(server.AbilityInvalid))
	sub_4FC300(war, int(server.AbilityHarpoon))
	sub_4FC300(war, int(server.AbilityTreadLightly))
	sub_4FC300(war, int(server.AbilityInfravis))
	sub_4FC300(war, int(server.AbilityWarcry))

	// Update(): test cooldown countdown to 0, non-expired ExecList, expired Berserk & non-Berserk (head, middle, tail), and dead unit cleanup.
	s.SetFrame(200)
	ad.Cooldowns[server.AbilityBerserk] = 1
	ad.Cooldowns[server.AbilityWarcry] = 3
	n1 := &server.ExecAbilityClass{Abil: server.AbilityWarcry, Frame: 300, Active: 1}  // keep
	n2 := &server.ExecAbilityClass{Abil: server.AbilityBerserk, Frame: 150, Active: 1} // expire middle
	n3 := &server.ExecAbilityClass{Abil: server.AbilityTreadLightly, Frame: 150, Active: 1} // expire tail
	n1.Next = n2
	n2.Prev = n1
	n2.Next = n3
	n3.Prev = n2
	ad.ExecList = n1
	ab.Update()
	if ad.Cooldowns[server.AbilityBerserk] != 0 || ad.Cooldowns[server.AbilityWarcry] != 2 {
		t.Fatalf("Update cooldowns mismatch: %d %d", ad.Cooldowns[server.AbilityBerserk], ad.Cooldowns[server.AbilityWarcry])
	}
	if ad.ExecList != n1 || n1.Next != nil {
		t.Fatalf("Update did not expire middle and tail cleanly")
	}
	// Expire head (prev == nil, next != nil -> sets next.Prev = nil).
	n4 := &server.ExecAbilityClass{Abil: server.AbilityInfravis, Frame: 500, Active: 1, Prev: n1}
	n1.Next = n4
	n1.Frame = 100
	ab.Update()
	if ad.ExecList != n4 || n4.Prev != nil {
		t.Fatalf("Update did not expire head cleanly")
	}
	// Dead unit removes node immediately regardless of Frame.
	war.ObjFlags |= object.FlagDead
	ab.Update()
	if ad.ExecList != nil {
		t.Fatalf("Update did not clean dead unit ExecList")
	}
	war.ObjFlags &^= object.FlagDead

	// ResetAbility: nil, missing unit, head/middle/tail matches.
	sub_4FC0B0(nil, int(server.AbilityBerserk))
	sub_4FC0B0(wiz, int(server.AbilityBerserk)) // not in ByUnit
	r1 := &server.ExecAbilityClass{Abil: server.AbilityBerserk, Active: 1}
	r2 := &server.ExecAbilityClass{Abil: server.AbilityWarcry, Active: 1, Prev: r1}
	r3 := &server.ExecAbilityClass{Abil: server.AbilityBerserk, Active: 1, Prev: r2}
	r1.Next = r2
	r2.Next = r3
	ad.ExecList = r1
	sub_4FC0B0(war, int(server.AbilityBerserk)) // removes head r1 (next!=nil, prev==nil) and tail r3 (prev!=nil, next==nil)
	if ad.ExecList != r2 || r2.Prev != nil || r2.Next != nil {
		t.Fatalf("ResetAbility head/tail unlink mismatch")
	}
	// Remove middle node.
	m1 := &server.ExecAbilityClass{Abil: server.AbilityInfravis, Active: 1}
	m2 := &server.ExecAbilityClass{Abil: server.AbilityWarcry, Active: 1, Prev: m1}
	m3 := &server.ExecAbilityClass{Abil: server.AbilityTreadLightly, Active: 1, Prev: m2}
	m1.Next = m2
	m2.Next = m3
	ad.ExecList = m1
	sub_4FC0B0(war, int(server.AbilityWarcry))
	if m1.Next != m3 || m3.Prev != m1 {
		t.Fatalf("ResetAbility middle unlink mismatch")
	}

	// CancelAbilities: nil, missing unit, list with prev != nil sentinel & next != nil, then normal list.
	nox_xxx_playerCancelAbils_4FC180(nil)
	nox_xxx_playerCancelAbils_4FC180(wiz)
	sentinel := &server.ExecAbilityClass{}
	c1 := &server.ExecAbilityClass{Abil: server.AbilityBerserk, Active: 1, Prev: sentinel}
	c2 := &server.ExecAbilityClass{Abil: server.AbilityWarcry, Active: 1, Prev: c1}
	c1.Next = c2
	ad.ExecList = c1
	nox_xxx_playerCancelAbils_4FC180(war)
	if sentinel.Next != nil {
		t.Fatalf("CancelAbilities did not unlink sentinel chain")
	}
	c3 := &server.ExecAbilityClass{Abil: server.AbilityBerserk, Active: 1}
	c4 := &server.ExecAbilityClass{Abil: server.AbilityWarcry, Active: 1, Prev: c3}
	c3.Next = c4
	ad.ExecList = c3
	nox_xxx_playerCancelAbils_4FC180(war)
	if ad.ExecList != nil {
		t.Fatalf("CancelAbilities did not clear ExecList")
	}
}

func TestDifferentialBerserkWarcryTread(t *testing.T) {
	spellsYml := `- name: SPELL_NULLIFY
`
	env := setupDiffSpellEnv(t, "", spellsYml)
	s := env.s
	s.abilities.defs[server.AbilityWarcry].duration = 60

	// Berserk: nil, confused player, non-player.
	nox_xxx_warriorBerserker_53FEB0(nil)
	_, war := setupDiffPlayerWithUnit(t, s, 0, "War", player.Warrior, types.Ptf(300, 300))
	war.Direction1 = 32
	asObjectS(war).ApplyEnchant(server.ENCHANT_CONFUSED, 50, 1)
	asObjectS(war).ApplyEnchant(server.ENCHANT_INVISIBLE, 50, 1)
	asObjectS(war).ApplyEnchant(server.ENCHANT_INVULNERABLE, 50, 1)
	war.UpdateDataPlayer().Field59_0 = 9
	nox_xxx_warriorBerserker_53FEB0(war)
	if war.UpdateDataPlayer().Field59_0 != 0 || war.HasEnchant(server.ENCHANT_INVISIBLE) || war.HasEnchant(server.ENCHANT_INVULNERABLE) {
		t.Fatalf("Berserk did not clear Field59_0 / enchants")
	}

	// TreadLightly: nil, non-player, State5 -> State13, State != State5.
	nox_xxx_warriorTreadLightly_5400B0(nil, 40)
	mon := diffNewServerObj(s)
	mon.ObjClass = object.ClassMonster
	nox_xxx_warriorTreadLightly_5400B0(mon, 40)
	war.UpdateDataPlayer().State = server.PlayerState5
	war.UpdateDataPlayer().Player.SpellLvl[server.AbilityTreadLightly] = 2
	nox_xxx_warriorTreadLightly_5400B0(war, 40)
	if !war.HasEnchant(server.ENCHANT_SNEAK) || war.UpdateDataPlayer().State == server.PlayerState5 {
		t.Fatalf("TreadLightly did not apply sneak / exit State5")
	}

	// Warcry: nil, and full circle scan over every filter branch.
	nox_xxx_warriorWarcry_53FF40(nil)
	diffAddObjToMap(s, war)

	// 1. Non-unit in circle.
	nonUnit := diffNewServerObj(s)
	nonUnit.ObjClass = object.ClassWeapon
	nonUnit.PosVec = types.Ptf(310, 300)
	diffAddObjToMap(s, nonUnit)

	// 2. Dead unit in circle.
	deadUnit := diffNewServerObj(s)
	deadUnit.ObjClass = object.ClassMonster
	deadUnit.ObjFlags = object.FlagDead
	deadUnit.PosVec = types.Ptf(315, 300)
	diffAddObjToMap(s, deadUnit)

	// 3. Player with nil ControllingPlayer().
	nilPlrUnit := diffNewServerObj(s)
	nilPlrUnit.ObjClass = object.ClassPlayer
	nilPlrUnit.PosVec = types.Ptf(320, 300)
	nilPud, freeNilPud := alloc.New(server.PlayerUpdateData{})
	t.Cleanup(freeNilPud)
	nilPud.Player = nil
	nilPlrUnit.UpdateData = unsafe.Pointer(nilPud)
	diffAddObjToMap(s, nilPlrUnit)

	// 4. Other Warrior player (skipped).
	_, war2 := setupDiffPlayerWithUnit(t, s, 1, "War2", player.Warrior, types.Ptf(325, 300))
	diffAddObjToMap(s, war2)

	// 5. Wizard player with Field3680&1 != 0 (observer, skipped).
	pObs, obs := setupDiffPlayerWithUnit(t, s, 2, "Obs", player.Wizard, types.Ptf(330, 300))
	pObs.Field3680 = 1
	diffAddObjToMap(s, obs)

	// 6. Enemy Wizard player (nullified!).
	_, wiz := setupDiffPlayerWithUnit(t, s, 3, "Wiz", player.Wizard, types.Ptf(335, 300))
	diffAddObjToMap(s, wiz)

	// 7. Monster without MonStatusCanCastSpells (skipped).
	monNoCast := diffNewServerObj(s)
	monNoCast.ObjClass = object.ClassMonster
	monNoCast.PosVec = types.Ptf(340, 300)
	mudNoCast, freeMud1 := alloc.New(server.MonsterUpdateData{})
	t.Cleanup(freeMud1)
	monNoCast.UpdateData = unsafe.Pointer(mudNoCast)
	diffAddObjToMap(s, monNoCast)

	// 8. Monster with MonStatusCanCastSpells (nullified!).
	monCast := diffNewServerObj(s)
	monCast.ObjClass = object.ClassMonster
	monCast.PosVec = types.Ptf(345, 300)
	mudCast, freeMud2 := alloc.New(server.MonsterUpdateData{})
	t.Cleanup(freeMud2)
	mudCast.StatusFlags = object.MonStatusCanCastSpells
	monCast.UpdateData = unsafe.Pointer(mudCast)
	diffAddObjToMap(s, monCast)

	nox_xxx_warriorWarcry_53FF40(war)
	if !wiz.HasEnchant(server.ENCHANT_ANTI_MAGIC) {
		t.Fatalf("Warcry did not nullify enemy Wizard (def=%v vision=%v flags=%v pos=%v)",
			s.Spells.DefByInd(spell.SPELL_NULLIFY), s.MapTraceVision(wiz, war), wiz.Flags(), wiz.Pos())
	}
	if !monCast.HasEnchant(server.ENCHANT_ANTI_MAGIC) {
		t.Fatalf("Warcry did not nullify spellcasting monster")
	}
	if war2.HasEnchant(server.ENCHANT_ANTI_MAGIC) || obs.HasEnchant(server.ENCHANT_ANTI_MAGIC) || monNoCast.HasEnchant(server.ENCHANT_ANTI_MAGIC) {
		t.Fatalf("Warcry nullified excluded unit")
	}
}

func TestDifferentialHarpoon(t *testing.T) {
	balYml := `HarpoonDamage: 25
HarpoonForce: 30
MaxHarpoonDistance: 400
MinHarpoonDistance: 20
MaxHarpoonFlightDistance: 350
MaxHarpoonExistence: 120
`
	env := setupDiffSpellEnv(t, balYml, "")
	s := env.s
	h := &s.abilities.harpoon
	h.damage = 0
	h.maxDist = 0

	// Free() is a no-op; verify callable.
	h.Free()

	// getHarpoonData: nil, non-player panic.
	if h.getHarpoonData(nil) != nil {
		t.Fatalf("getHarpoonData(nil) != nil")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected panic on non-player getHarpoonData")
			}
		}()
		mon := diffNewServerObj(s)
		mon.ObjClass = object.ClassMonster
		_ = h.getHarpoonData(mon)
	}()

	// Nil guards on Do, createBolt, UpdatePlayer, breakForOwner, Update.
	h.Do(nil)
	h.createBolt(nil)
	h.UpdatePlayer(nil)
	nox_xxx_harpoonBreakForPlr_537520(nil)
	nox_xxx_updateHarpoon_54F380(nil)

	pWar, war := setupDiffPlayerWithUnit(t, s, 0, "Harpooner", player.Warrior, types.Ptf(200, 200))
	pWar.SetCursorPos(image.Pt(300, 200))
	war.Shape.Circle.R = 10
	war.Direction1 = 0 // East

	// Do before HarpoonBolt type exists -> bolt == nil path in createBolt.
	h.Do(war)
	d := h.getHarpoonData(war)
	if d.bolt != nil {
		t.Fatalf("expected nil bolt before HarpoonBolt type registered")
	}
	if aim := d.getAim(); aim != pWar.CursorPos() {
		t.Fatalf("getAim = %v, want %v", aim, pWar.CursorPos())
	}

	// Register HarpoonBolt object type and launch bolt!
	spd := 10
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:  "HarpoonBolt",
		Class: []things.Class{"MISSILE"},
		Speed: &spd,
	}); err != nil {
		t.Fatalf("ReadObjectType HarpoonBolt: %v", err)
	}
	// Ensure CollideData & UpdateData buffers are allocated on created bolts (freed by s.Types.Free).
	boltType := s.Types.ByID("HarpoonBolt")
	boltCD, _ := alloc.Malloc(16)
	boltUD, _ := alloc.Malloc(16)
	boltType.CollideData = boltCD
	boltType.CollideDataSize = 16
	boltType.UpdateData = boltUD
	boltType.UpdateDataSize = 16
	h.Do(war)
	if d.bolt == nil {
		t.Fatalf("expected HarpoonBolt created")
	}
	bolt := d.bolt
	// Re-run createBolt with CollideData initialized on type.
	bolt.ObjFlags = 0
	s.Objs.AddToUpdatable(bolt)

	// UpdatePlayer: target nil, target alive, target destroyed.
	h.UpdatePlayer(war)
	targ := diffNewServerObj(s)
	targ.TypeInd = 1
	targ.ObjClass = object.ClassMonster
	targ.ObjFlags = 0
	targ.PosVec = types.Ptf(260, 200)
	targ.Mass = 10
	targMud, freeTargMud := alloc.New(server.MonsterUpdateData{})
	t.Cleanup(freeTargMud)
	targ.UpdateData = unsafe.Pointer(targMud)
	diffAddObjToMap(s, targ)
	d.target = targ
	h.UpdatePlayer(war)
	targ.ObjFlags |= object.FlagDestroyed
	h.UpdatePlayer(war)
	if d.bolt != nil || d.target != nil {
		t.Fatalf("UpdatePlayer did not break harpoon on destroyed target")
	}
	targ.ObjFlags &^= object.FlagDestroyed

	// Helper to spawn fresh bolt owned by war.
	spawnBolt := func() *server.Object {
		b := diffNewServerObj(s)
		b.ObjClass = object.ClassMissile
		b.PosVec = types.Ptf(230, 200)
		b.NewPos = b.PosVec
		b.SpeedCur = 12
		b.Direction1 = 0
		b.ObjOwner = war
		ud, freeUD := alloc.Malloc(16)
		t.Cleanup(freeUD)
		b.UpdateData = ud
		cd, freeCD := alloc.Malloc(16)
		t.Cleanup(freeCD)
		b.CollideData = cd
		d.bolt = b
		d.target = nil
		d.frame35 = 0
		d.frame38 = 0
		return b
	}

	// Collide tests:
	// 1. targ == nil (hits wall/map).
	b := spawnBolt()
	nox_xxx_collideHarpoon_4EB6A0(b, nil)
	if h.damage != 25 || d.bolt != nil {
		t.Fatalf("Collide(nil) damage=%d bolt=%v", h.damage, d.bolt)
	}
	// 2. targ == owner and dead targ -> ignored.
	b = spawnBolt()
	h.Collide(b, war)
	if d.bolt == nil {
		t.Fatalf("Collide(owner) should not break")
	}
	targ.ObjFlags |= object.FlagDead
	h.Collide(b, targ)
	targ.ObjFlags &^= object.FlagDead

	// 3. CallDamage returns false -> default damage sound + break.
	targ.Damage = server.NewDamage("test_no_dmg", func(a1, a2, a3 *server.Object, dmg int, typ object.DamageType) int {
		return 0
	})
	h.Collide(b, targ)
	if d.bolt != nil {
		t.Fatalf("Collide with CallDamage=false should break")
	}

	// 4. CallDamage returns true, owner == nil, GameplayFlag1 set -> d == nil early return!
	b = spawnBolt()
	b.ObjOwner = nil
	noxflags.SetGamePlay(noxflags.GameplayFlag1)
	targ.Damage = server.NewDamage("test_yes_dmg", func(a1, a2, a3 *server.Object, dmg int, typ object.DamageType) int {
		return 1
	})
	h.Collide(b, targ)
	noxflags.UnsetGamePlay(noxflags.GameplayFlag1)

	// 5. CallDamage returns true with valid enemy -> attaches target!
	b = spawnBolt()
	noxflags.SetGamePlay(noxflags.GameplayFlag1)
	h.Collide(b, targ)
	noxflags.UnsetGamePlay(noxflags.GameplayFlag1)
	if d.target != targ || !b.Flags().Has(object.FlagNoCollide) {
		t.Fatalf("Collide did not attach target: target=%v flags=%v", d.target, b.Flags())
	}

	// Update tests:
	// 1. bolt.Owner() == nil -> returns.
	bNoOwn := diffNewServerObj(s)
	h.Update(bNoOwn)

	// 2. owner dead -> breaks.
	b = spawnBolt()
	war.ObjFlags |= object.FlagDead
	nox_xxx_updateHarpoon_54F380(b)
	war.ObjFlags &^= object.FlagDead
	if d.bolt != nil {
		t.Fatalf("Update with dead owner did not break")
	}

	// 3. obj4 dead -> breaks.
	b = spawnBolt()
	deadTracked := diffNewServerObj(s)
	deadTracked.ObjFlags = object.FlagDead
	*(**server.Object)(b.UpdateData) = deadTracked
	h.Update(b)
	if d.bolt != nil {
		t.Fatalf("Update with dead tracked obj4 did not break")
	}

	// 4. d.target == nil, obj4 == nil: search finds enemy target behind bolt (cleared) -> attaches frame35.
	tm1 := s.Teams.Create(1)
	tm2 := s.Teams.Create(2)
	if tm1 != nil && tm2 != nil {
		war.TeamVal.ID = tm1.ID()
		targ.TeamVal.ID = tm2.ID()
	}
	b = spawnBolt()
	b.PosVec = types.Ptf(250, 200)
	b.Direction1 = 128 // West; targ is at (260, 200) which is East (behind bolt!)
	targ.PosVec = types.Ptf(260, 200)
	targ.NewPos = targ.PosVec
	targ.ObjFlags &^= object.FlagDead | object.FlagDestroyed
	h.Update(b)
	if d.frame35 != s.Frame() {
		t.Fatalf("Update did not set frame35=%d, got %d", s.Frame(), d.frame35)
	}
	if *(**server.Object)(b.UpdateData) != nil {
		t.Fatalf("expected target behind bolt to be cleared")
	}

	// 5. d.target == nil, obj4 != nil -> steers VelVec toward obj4.
	*(**server.Object)(b.UpdateData) = targ
	h.Update(b)
	if b.VelVec.X == 0 && b.VelVec.Y == 0 {
		t.Fatalf("expected bolt steered toward obj4")
	}

	// 6. d.target == nil, dist > maxFlight -> breaks.
	b.PosVec = types.Ptf(700, 200)
	h.Update(b)
	if d.bolt != nil {
		t.Fatalf("Update dist > maxFlight did not break")
	}

	// 7. d.target != nil branches:
	// 7a. dist > maxDist
	b = spawnBolt()
	d.target = targ
	d.frame35 = s.Frame()
	d.frame38 = s.Frame()
	b.PosVec = types.Ptf(700, 200)
	h.Update(b)
	if d.bolt != nil {
		t.Fatalf("Update dist > maxDist did not break")
	}
	// 7b. dist < minDist
	b = spawnBolt()
	d.target = targ
	d.frame35 = s.Frame()
	d.frame38 = s.Frame()
	b.PosVec = types.Ptf(205, 200)
	h.Update(b)
	if d.bolt != nil {
		t.Fatalf("Update dist < minDist did not break")
	}
	// 7c. lifetime exceeded
	b = spawnBolt()
	d.target = targ
	d.frame35 = 10
	d.frame38 = 200
	s.SetFrame(200)
	b.PosVec = types.Ptf(260, 200)
	h.Update(b)
	if d.bolt != nil {
		t.Fatalf("Update lifetime exceeded did not break")
	}
	// 7d. stuck check (Frame - frame38 > 30 and target didn't move)
	b = spawnBolt()
	d.target = targ
	d.frame35 = 180
	d.frame38 = 100
	d.targPos = targ.Pos()
	b.PosVec = types.Ptf(260, 200)
	h.Update(b)
	if d.bolt != nil {
		t.Fatalf("Update stuck target did not break")
	}
	// 7e. target moved enough (Frame - frame38 > 30, dx*dx+dy*dy >= 1.0) + dead target check
	b = spawnBolt()
	d.target = targ
	d.frame35 = 180
	d.frame38 = 100
	d.targPos = types.Ptf(100, 100)
	b.PosVec = types.Ptf(260, 200)
	targ.ObjFlags |= object.FlagDead
	h.Update(b)
	targ.ObjFlags &^= object.FlagDead
	if d.bolt != nil {
		t.Fatalf("Update dead target did not break")
	}
	// 7f. blocked by wall (!MapTraceRayAt)
	diffRegisterWallDef(t, s, "SolidWall", 0)
	b = spawnBolt()
	d.target = targ
	d.frame35 = 180
	d.frame38 = 190
	b.PosVec = types.Ptf(260, 200)
	wl := s.Walls.CreateAtGrid(image.Pt(10, 8)) // between (200,200) and (260,200) at grid (8..11, 8)
	if wl != nil {
		wl.Dir0 = 0
		h.Update(b)
		s.Walls.DeleteAtGrid(image.Pt(10, 8))
	}
	// 7g. healthy tracking path!
	b = spawnBolt()
	d.target = targ
	d.frame35 = 180
	d.frame38 = 190
	b.PosVec = types.Ptf(260, 200)
	targ.PosVec = types.Ptf(260, 200)
	h.Update(b)
	if d.bolt != b || b.PosVec != targ.PosVec {
		t.Fatalf("Update healthy tracking failed: bolt=%v pos=%v", d.bolt, b.PosVec)
	}
}
