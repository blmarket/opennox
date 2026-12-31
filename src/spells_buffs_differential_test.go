package opennox

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet/netmsg"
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

type diffCapturedPacket struct {
	playerIdx int
	data      []byte
}

type diffSpellEnv struct {
	s       *Server
	c       *Client
	packets []diffCapturedPacket
}

func setupDiffSpellEnv(t *testing.T, balanceYml, spellsYml string) *diffSpellEnv {
	t.Helper()
	s, c := setupDiffServerClient(t)
	env := &diffSpellEnv{s: s, c: c}

	s.NetSendPacketXxx = func(a1 int, buf []byte, a4, a5, a6 int) int {
		cp := make([]byte, len(buf))
		copy(cp, buf)
		env.packets = append(env.packets, diffCapturedPacket{playerIdx: a1, data: cp})
		return len(buf)
	}

	s.NetList.Init()
	s.Types.Free()
	s.Objs.Init(256)
	s.Map.Init()
	s.Walls.Init()
	s.Walls.ResetDefs()
	s.Spells.Init()
	s.spells.Init(s)
	s.Abils.Reset()
	s.Players.ResetAll()
	s.TeamsReset()
	s.SetTickRate(30)
	s.SetFrame(100)
	// Prevent TypeInd==0 synthetic objects from matching Hecubah/Necromancer immunity in buffApplyTo.
	saveMemmapBytes(t, 0x5D4594, 1569740, 8)
	*memmap.PtrUint32(0x5D4594, 1569740) = 9999
	*memmap.PtrUint32(0x5D4594, 1569744) = 9998

	t.Cleanup(func() {
		s.Players.SetHost(nil, nil)
		s.Players.ResetAll()
		s.spells.Free()
		s.Spells.Free()
		s.Walls.Free()
		s.Map.Free()
		s.Types.Free()
		s.Balance.Free()
		s.Abils.Reset()
		s.TeamsReset()
		s.NetList.Free()
	})

	dir := t.TempDir()
	datapath.SetData(dir)

	if balanceYml != "" {
		if err := os.WriteFile(filepath.Join(dir, "gamedata.yml"), []byte(balanceYml), 0o644); err != nil {
			t.Fatalf("write gamedata.yml: %v", err)
		}
		if err := s.Balance.Read(); err != nil {
			t.Fatalf("Balance.Read: %v", err)
		}
	}

	if spellsYml != "" {
		if err := os.WriteFile(filepath.Join(dir, "spells.yml"), []byte(spellsYml), 0o644); err != nil {
			t.Fatalf("write spells.yml: %v", err)
		}
		var zeroBuf bytes.Buffer
		_ = binary.Write(&zeroBuf, binary.LittleEndian, uint32(0))
		zb := zeroBuf.Bytes()
		mf := binfile.NewMemFile(unsafe.Pointer(&zb[0]), len(zb))
		if err := s.Spells.Read(mf, nil, false); err != nil {
			t.Fatalf("Spells.Read: %v", err)
		}
	}
	return env
}

func diffAddObjToMap(s *Server, obj *server.Object) {
	if obj.Shape.Kind == server.ShapeKindNone {
		obj.Shape.Kind = server.ShapeKindCenter
	}
	obj.ObjFlags |= object.FlagActive
	obj.NewPos = obj.PosVec
	s.Map.AddObjectToIndex(obj)
}

func diffRegisterWallDef(t *testing.T, s *Server, name string, flags uint32) int {
	t.Helper()
	var b bytes.Buffer
	writeU8 := func(v byte) { b.WriteByte(v) }
	writeU32 := func(v uint32) { _ = binary.Write(&b, binary.LittleEndian, v) }
	writeI32 := func(v int32) { _ = binary.Write(&b, binary.LittleEndian, v) }
	writeStr8 := func(str string) {
		writeU8(byte(len(str)))
		b.WriteString(str)
	}
	writeU64Align := func(v uint64) {
		if over := b.Len() % 8; over != 0 {
			b.Write(make([]byte, 8-over))
		}
		_ = binary.Write(&b, binary.LittleEndian, v)
	}
	writeU32(0)
	writeStr8(name)
	writeU32(flags)
	writeI32(1)
	writeI32(2)
	writeU8(3)
	writeU8(100)
	writeU64Align(0)
	writeStr8("")
	writeStr8("")
	writeStr8("")
	writeU8(7)
	for dir := server.WallDirUp; dir <= server.WallDirLeftHalfArrowUp; dir++ {
		writeU64Align(0)
	}
	writeU32(0x454E4420)
	data := b.Bytes()
	buf, free := alloc.Make(data, len(data))
	defer free()
	mf := binfile.NewMemFile(unsafe.Pointer(&buf[0]), len(buf))
	defer alloc.Free(mf)
	if err := s.Walls.ReadWall(mf); err != nil {
		t.Fatalf("ReadWall(%q): %v", name, err)
	}
	return s.Walls.DefIndByName(name)
}

var diffMonUpdOnce sync.Once

func diffRegisterMonsterType(t *testing.T, s *Server, name string, subClass ...things.SubClass) {
	t.Helper()
	diffMonUpdOnce.Do(func() {
		server.RegisterObjectUpdate("DiffSpellMonsterUpdate", nil, unsafe.Sizeof(server.MonsterUpdateData{}))
	})
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:     name,
		Class:    []things.Class{"MONSTER"},
		SubClass: subClass,
		OnUpdate: &things.ProcFunc{Name: "DiffSpellMonsterUpdate"},
	}); err != nil {
		t.Fatalf("ReadObjectType(%q): %v", name, err)
	}
}

func TestDifferentialBuffAndProtectSpells(t *testing.T) {
	balYml := `AnchorEnchantDuration: 150
FearEnchantDuration: 120
HasteEnchantDuration: 180
InfravisionEnchantDuration: 210
InvisibilityEnchantDuration: 240
InvulnerabilityEnchantDuration: 270
LightEnchantDuration: 300
ProtectElectricityEnchantDuration: 330
ProtectPoisonEnchantDuration: 360
ProtectFireEnchantDuration: 390
RunEnchantDuration: 420
SlowEnchantDuration: 450
VampirismEnchantDuration: 100
QuestVampDurMultiplier: 2.5
`
	spellsYml := `- name: SPELL_LIGHTNING
  flags: [OFFENSIVE]
- name: SPELL_INVISIBILITY
- name: SPELL_INVULNERABILITY
`
	env := setupDiffSpellEnv(t, balYml, spellsYml)
	s := env.s
	s.abilities.defs[server.AbilityWarcry].duration = 90

	_, caster := setupDiffPlayerWithUnit(t, s, 0, "Caster", player.Wizard, types.Ptf(100, 100))
	_, target := setupDiffPlayerWithUnit(t, s, 1, "Target", player.Warrior, types.Ptf(120, 100))
	sa := &server.SpellAcceptArg{Obj: target, Pos: target.Pos()}

	// Nil target returns 0.
	if got := castBuffSpell(spell.SPELL_ANCHOR, server.ENCHANT_ANCHORED, 1, nil, spellBuffConf{Dur: 10}); got != 0 {
		t.Fatalf("castBuffSpell(nil) = %d, want 0", got)
	}

	// Test every single buff/protect spell wrapper and verify exact enchant & duration.
	type buffCase struct {
		name string
		sp   spell.ID
		enc  server.EnchantID
		fn   func(spell.ID, *server.Object, *server.Object, *server.Object, *server.SpellAcceptArg, int) int
		lvl  int
		dur  int
	}
	cases := []buffCase{
		{"anchor", spell.SPELL_ANCHOR, server.ENCHANT_ANCHORED, castAnchor, 1, 150},
		{"blind", spell.SPELL_BLIND, server.ENCHANT_BLINDED, castBlind, 1, 4 * 30},
		{"death", spell.SPELL_DEATH, server.ENCHANT_DEATH, castDeath, 1, 450},
		{"detect_magic", spell.SPELL_DETECT_MAGIC, server.ENCHANT_DETECTING, castDetectMagic, 1, 60 * 30},
		{"fear", spell.SPELL_FEAR, server.ENCHANT_AFRAID, castFear, 1, 120},
		{"freeze", spell.SPELL_FREEZE, server.ENCHANT_FREEZE, castFreeze, 1, 4 * 30},
		{"haste", spell.SPELL_HASTE, server.ENCHANT_HASTED, castHaste, 1, 180},
		{"infravision", spell.SPELL_INFRAVISION, server.ENCHANT_INFRAVISION, castInfravision, 1, 210},
		{"invisibility", spell.SPELL_INVISIBILITY, server.ENCHANT_INVISIBLE, castInvisibility, 1, 240},
		{"invulnerability", spell.SPELL_INVULNERABILITY, server.ENCHANT_INVULNERABLE, castInvulnerability, 1, 270},
		{"light", spell.SPELL_LIGHT, server.ENCHANT_LIGHT, castLight, 1, 300},
		{"nullify", spell.SPELL_NULLIFY, server.ENCHANT_ANTI_MAGIC, castNullify, 1, 90},
		{"protect_elec", spell.SPELL_PROTECTION_FROM_ELECTRICITY, server.ENCHANT_PROTECT_FROM_ELECTRICITY, castProtectElectricity, 1, 330},
		{"protect_poison", spell.SPELL_PROTECTION_FROM_POISON, server.ENCHANT_PROTECT_FROM_POISON, castProtectPoison, 1, 360},
		{"protect_fire", spell.SPELL_PROTECTION_FROM_FIRE, server.ENCHANT_PROTECT_FROM_FIRE, castProtectFire, 1, 390},
		{"run", spell.SPELL_RUN, server.ENCHANT_RUN, castRun, 1, 420},
		{"slow", spell.SPELL_SLOW, server.ENCHANT_SLOWED, castSlow, 1, 450},
		{"vampirism_arena", spell.SPELL_VAMPIRISM, server.ENCHANT_VAMPIRISM, castVampirism, 1, 100},
		{"villain", spell.SPELL_VILLAIN, server.ENCHANT_VILLAIN, castVillain, 3, 12 * 30 * 3},
	}

	// Add an offensive duration spell on target so Defensive buffs exercise CancelOffensiveFor.
	offDur := s.Spells.Dur.NewRaw()
	offDur.Spell = uint32(spell.SPELL_LIGHTNING)
	offDur.Caster16 = target
	s.Spells.Dur.Add(offDur)

	for _, tc := range cases {
		env.packets = nil
		if got := tc.fn(tc.sp, caster, caster, caster, sa, tc.lvl); got != 1 {
			t.Fatalf("%s: got %d, want 1", tc.name, got)
		}
		if !target.HasEnchant(tc.enc) {
			t.Fatalf("%s: target missing enchant %v", tc.name, tc.enc)
		}
		if gotDur := target.EnchantDur(tc.enc); gotDur != tc.dur {
			t.Fatalf("%s: enchant dur = %d, want %d", tc.name, gotDur, tc.dur)
		}
		if tc.sp == spell.SPELL_INVISIBILITY {
			if offDur.Flags88&0x1 == 0 {
				t.Fatalf("invisibility did not cancel offensive duration spell")
			}
			foundFX := false
			for _, p := range env.packets {
				if len(p.data) >= 2 && netmsg.Op(p.data[0]) == netmsg.MSG_FX_SMOKE_BLAST {
					foundFX = true
					break
				}
			}
			_ = foundFX
		}
	}

	// Once guard on castDeath: casting again while ENCHANT_DEATH is active returns 0.
	if got := castDeath(spell.SPELL_DEATH, caster, caster, caster, sa, 1); got != 0 {
		t.Fatalf("castDeath twice = %d, want 0", got)
	}

	// Quest multiplier on castVampirism: 100 * 2.5 = 250.
	noxflags.SetGame(noxflags.GameModeQuest)
	if got := castVampirism(spell.SPELL_VAMPIRISM, caster, caster, caster, sa, 1); got != 1 {
		t.Fatalf("castVampirism in quest = %d, want 1", got)
	}
	if gotDur := target.EnchantDur(server.ENCHANT_VAMPIRISM); gotDur != 250 {
		t.Fatalf("quest vampirism dur = %d, want 250", gotDur)
	}

	// spell_infra.go: warrior Infravis ability (nil, non-player, valid player).
	nox_xxx_warriorInfravis_540110(nil, 50)
	nonPlr := diffNewServerObj(s)
	nonPlr.ObjClass = object.ClassMonster
	nox_xxx_warriorInfravis_540110(nonPlr, 50)

	target.UpdateDataPlayer().Player.SpellLvl[server.AbilityInfravis] = 4
	asObjectS(target).DisableEnchant(server.ENCHANT_INFRAVISION)
	env.packets = nil
	nox_xxx_warriorInfravis_540110(target, 77)
	if !target.HasEnchant(server.ENCHANT_INFRAVISION) || target.EnchantDur(server.ENCHANT_INFRAVISION) != 77 {
		t.Fatalf("warriorInfravis did not apply enchant dur=77, got %d", target.EnchantDur(server.ENCHANT_INFRAVISION))
	}
	if len(env.packets) == 0 || netmsg.Op(env.packets[0].data[0]) != netmsg.MSG_REPORT_ACTIVE_ABILITIES {
		t.Fatalf("warriorInfravis did not send active ability report")
	}
}
