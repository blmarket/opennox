package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"testing"
	"unsafe"
)

func TestPlayerFieldLayout(t *testing.T) {
	var pl server.Player
	var ud server.PlayerUpdateData
	var use attackUseData
	var chakram chakramUpdateData
	var fanCol fanChakramCollideData
	check := func(base unsafe.Pointer, size uintptr, fields map[int]unsafe.Pointer) {
		t.Helper()
		b := unsafe.Slice((*byte)(base), size)
		for off, p := range fields {
			if unsafe.Pointer(&b[off]) != p {
				t.Errorf("wrong field at offset %d", off)
			}
		}
	}
	check(unsafe.Pointer(&pl), unsafe.Sizeof(pl), map[int]unsafe.Pointer{
		4: unsafe.Pointer(&pl.WeaponEquip), 2056: unsafe.Pointer(&pl.PlayerUnit), 2064: unsafe.Pointer(&pl.PlayerInd), 2140: unsafe.Pointer(&pl.Field2140),
		2164: unsafe.Pointer(&pl.GoldVal), 2168: unsafe.Pointer(&pl.Field2168), 2172: unsafe.Pointer(&pl.Field2172), 2184: unsafe.Pointer(&pl.StatsPending),
		3680: unsafe.Pointer(&pl.Field3680), 3684: unsafe.Pointer(&pl.Level), 4588: unsafe.Pointer(&pl.ProtPlayerGold),
	})
	check(unsafe.Pointer(&ud), unsafe.Sizeof(ud), map[int]unsafe.Pointer{
		4: unsafe.Pointer(&ud.ManaCur), 6: unsafe.Pointer(&ud.ManaPrev), 10: unsafe.Pointer(&ud.Field2_1),
		88: unsafe.Pointer(&ud.State), 104: unsafe.Pointer(&ud.Field26), 168: unsafe.Pointer(&ud.Waypoints[0]), 176: unsafe.Pointer(&ud.Waypoints[2]),
		180: unsafe.Pointer(&ud.WaypointCount), 181: unsafe.Pointer(&ud.WaypointIndex), 184: unsafe.Pointer(&ud.SpellPhonemeLeaf),
		192: unsafe.Pointer(&ud.TrapSpells[0]), 208: unsafe.Pointer(&ud.TrapSpells[4]), 212: unsafe.Pointer(&ud.TrapSpellsCnt),
		220: unsafe.Pointer(&ud.Field55), 224: unsafe.Pointer(&ud.Field56), 228: unsafe.Pointer(&ud.Field57), 232: unsafe.Pointer(&ud.Field58),
		236: unsafe.Pointer(&ud.Field59_0), 276: unsafe.Pointer(&ud.Player), 320: unsafe.Pointer(&ud.Field80),
		452: unsafe.Pointer(&ud.LastReported80[0]), 483: unsafe.Pointer(&ud.LastReported80[31]), 484: unsafe.Pointer(&ud.SentSilverKey[0]), 515: unsafe.Pointer(&ud.SentSilverKey[31]),
		516: unsafe.Pointer(&ud.SentGoldKey[0]), 547: unsafe.Pointer(&ud.SentGoldKey[31]), 548: unsafe.Pointer(&ud.Field137),
	})
	check(unsafe.Pointer(&use), unsafe.Sizeof(use), map[int]unsafe.Pointer{96: unsafe.Pointer(&use.Flags), 108: unsafe.Pointer(&use.Field108), 109: unsafe.Pointer(&use.Field109)})
	check(unsafe.Pointer(&chakram), unsafe.Sizeof(chakram), map[int]unsafe.Pointer{
		4: unsafe.Pointer(&chakram.Bounces), 8: unsafe.Pointer(&chakram.Target), 12: unsafe.Pointer(&chakram.LastHit),
		16: unsafe.Pointer(&chakram.HomePos.X), 20: unsafe.Pointer(&chakram.HomePos.Y), 24: unsafe.Pointer(&chakram.State),
	})
	check(unsafe.Pointer(&fanCol), unsafe.Sizeof(fanCol), map[int]unsafe.Pointer{4: unsafe.Pointer(&fanCol.Owner)})
}
func TestScheduledSpellRemoval(t *testing.T) {
	for n := byte(1); n <= 5; n++ {
		for _, front := range []bool{false, true} {
			ud := server.PlayerUpdateData{TrapSpells: [5]uint32{11, 22, 33, 44, 55}, TrapSpellsCnt: 0xabcd1200 | uint32(n), SpellCastStart: 123}
			want := ud.TrapSpells
			if front {
				for i := byte(0); i+1 < n; i++ {
					want[i] = want[i+1]
				}
				want[n-1] = 0
			}
			removeScheduledSpell(&ud, n, front)
			if ud.TrapSpells != want || ud.TrapSpellsCnt != 0xabcd1200|uint32(n-1) || ud.SpellCastStart != 123 {
				t.Fatalf("front=%v n=%d slots=%v count=%x", front, n, ud.TrapSpells, ud.TrapSpellsCnt)
			}
		}
	}
}

func TestPlayerConnectionLayout(t *testing.T) {
	var pl server.Player
	var ud server.PlayerUpdateData
	var ball ballStatus
	var flag flagStatus
	if unsafe.Offsetof(pl.NetData16) != 16 || unsafe.Offsetof(pl.Pos3632Vec) != 3632 || unsafe.Offsetof(pl.Field4700) != 4700 || unsafe.Offsetof(pl.Field3676) != 3676 || unsafe.Offsetof(pl.Field4792) != 4792 || unsafe.Offsetof(ud.Trade70) != 280 || unsafe.Offsetof(ud.Field138) != 552 || unsafe.Offsetof(ud.LastReport) != 324 || unsafe.Offsetof(ball.Unit) != 2 || unsafe.Offsetof(flag.Field1) != 1 || unsafe.Offsetof(flag.State) != 2 || unsafe.Offsetof(flag.Unit) != 4 {
		t.Fatal("connection layout changed")
	}
	fields := playerProtectionFields(&pl)
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&pl)), unsafe.Sizeof(pl))
	for i, word := range []int{1146, 1148, 1149, 1150, 1151, 1152, 1153, 1154, 1155, 1156, 1157, 1158, 1159, 1147, 1160, 1161} {
		if unsafe.Pointer(fields[i]) != unsafe.Pointer(&raw[word*4]) {
			t.Fatalf("protection field %d", i)
		}
	}
	for i := range ud.LastReport {
		ud.LastReport[i], ud.LastReported80[i], ud.SentSilverKey[i], ud.SentGoldKey[i] = 0xffffffff, 1, 2, 3
	}
	for i := range ud.LastReport {
		got := ud
		clearPlayerReports(&got, i)
		for j := range got.LastReport {
			if j == i {
				if got.LastReport[j] != 0 || got.LastReported80[j] != 0 || got.SentSilverKey[j] != 0 || got.SentGoldKey[j] != 0 {
					t.Fatalf("slot %d retained state", i)
				}
			} else if got.LastReport[j] != 0xffffffff || got.LastReported80[j] != 1 || got.SentSilverKey[j] != 2 || got.SentGoldKey[j] != 3 {
				t.Fatalf("slot %d changed clearing %d", j, i)
			}
		}
	}
}

func TestItemEffectLayout(t *testing.T) {
	var m server.ModifierEff
	var o server.Object
	var team server.Team
	var pl server.Player
	var ud server.PlayerUpdateData
	var settings server.Settings
	if unsafe.Offsetof(m.AttackPreHit52) != 52 || unsafe.Offsetof(m.AttackPreDmg64) != 64 || unsafe.Offsetof(m.Update100) != 100 || unsafe.Offsetof(m.Update100.Valf) != 4 || unsafe.Offsetof(m.Update100.Val) != 8 {
		t.Fatal("modifier layout changed")
	}
	if unsafe.Offsetof(o.InvHolder) != 492 || unsafe.Offsetof(o.Frame134) != 536 || unsafe.Offsetof(o.HealthData) != 556 || unsafe.Offsetof(o.Direction1) != 124 || unsafe.Offsetof(o.Damage) != 716 || unsafe.Offsetof(o.Init) != 688 {
		t.Fatal("object effect layout changed")
	}
	if unsafe.Offsetof(o.TeamVal) != 48 || unsafe.Offsetof(team.IDVal) != 57 || unsafe.Offsetof(pl.Field2068) != 2068 || unsafe.Offsetof(pl.Field2072) != 2072 || unsafe.Offsetof(ud.Field78) != 312 || unsafe.Offsetof(settings.Field52) != 52 {
		t.Fatal("team layout changed")
	}
}

func TestDamageFieldLayout(t *testing.T) {
	var m server.MonsterUpdateData
	var o server.Object
	var p server.PlayerUpdateData
	if unsafe.Offsetof(m.Field546) != 2184 || unsafe.Offsetof(m.Field547) != 2188 || unsafe.Offsetof(m.StatusFlags) != 1440 || unsafe.Offsetof(m.Field523_2) != 2094 || unsafe.Offsetof(p.Field40_0) != 160 {
		t.Fatal("damage state layout changed")
	}
	if unsafe.Offsetof(o.Obj130) != 520 || unsafe.Offsetof(o.Field131) != 524 || unsafe.Offsetof(o.Pos132) != 528 || unsafe.Offsetof(o.PrevPos) != 72 || unsafe.Offsetof(o.ObjOwner) != 508 || unsafe.Offsetof(o.Field128) != 512 || unsafe.Offsetof(o.Field129) != 516 || unsafe.Offsetof(o.DamageSound) != 720 || unsafe.Offsetof(o.Material) != 24 || unsafe.Offsetof(o.TeamVal.ID) != 4 {
		t.Fatal("damage object layout changed")
	}
}

func TestMonsterSoundSetLayout(t *testing.T) {
	var set monsterSoundSet
	if unsafe.Sizeof(set) != 84 || unsafe.Offsetof(set.listen_sound) != 4 || unsafe.Offsetof(set.taunt_sound) != 8 || unsafe.Offsetof(set.idle_sound) != 16 || unsafe.Offsetof(set.melee_attack_hitting_sound) != 32 || unsafe.Offsetof(set.flee_sound) != 48 || unsafe.Offsetof(set.retreat_sound) != 52 || unsafe.Offsetof(set.die_sound) != 60 || unsafe.Offsetof(set.injured_sound) != 64 || unsafe.Offsetof(set.move_sound) != 72 {
		t.Fatal("monster sound set layout changed")
	}
	set.injured_sound = 123
	if MonsterInjuredSound(unsafe.Pointer(&set)) != 123 {
		t.Fatal("wrong sound")
	}
}

func TestAppendTrapSpell(t *testing.T) {
	ud := server.PlayerUpdateData{TrapSpellsCnt: 0xaa123400}
	for i := uint32(1); i <= 5; i++ {
		appendTrapSpell(&ud, i)
		if ud.TrapSpells[i-1] != i || ud.TrapSpellsCnt != 0xaa123400+i {
			t.Fatalf("slot %d", i)
		}
	}
	appendTrapSpell(&ud, 99)
	if ud.TrapSpellsCnt != 0xaa123405 || ud.TrapSpells != [5]uint32{1, 2, 3, 4, 5} {
		t.Fatal("overflow")
	}
	var pl server.Player
	var s server.Settings
	if unsafe.Offsetof(ud.Field20_0) != 80 || unsafe.Offsetof(ud.Field20_1) != 82 || unsafe.Offsetof(ud.CursorObj) != 288 || unsafe.Offsetof(ud.Field47_0) != 188 || unsafe.Offsetof(ud.SpellCastStart) != 216 || unsafe.Offsetof(pl.CursorVec) != 2284 || unsafe.Offsetof(pl.Obj3640) != 3640 || unsafe.Offsetof(s.PlayerSkeletons58) != 58 || unsafe.Offsetof(s.BroadcastGestures62) != 62 {
		t.Fatal("spell layout changed")
	}
}

func TestSpellProjectileLayout(t *testing.T) {
	var data server.SpellProjectileUpdateData
	var obj server.Object
	var ud server.PlayerUpdateData
	var pl server.Player
	if unsafe.Offsetof(data.Field0) != 0 || unsafe.Offsetof(data.Field4) != 4 || unsafe.Offsetof(data.Field8) != 8 || unsafe.Offsetof(data.Spell12) != 12 || unsafe.Offsetof(data.Level16) != 16 {
		t.Fatal("spell projectile layout changed")
	}
	if unsafe.Offsetof(obj.Direction2) != 126 || unsafe.Offsetof(obj.SpeedCur) != 544 || unsafe.Offsetof(obj.Shape)+unsafe.Offsetof(obj.Shape.Circle) != 176 || unsafe.Offsetof(obj.BuffsPower) != 408 || unsafe.Offsetof(ud.CurTraps) != 244 || unsafe.Offsetof(pl.SpellLvl) != 3696 {
		t.Fatal("spell caster layout changed")
	}
	pl.Info().SetPlayerClass(2)
	if unsafe.Slice((*byte)(unsafe.Pointer(&pl)), unsafe.Sizeof(pl))[2251] != 2 {
		t.Fatal("player class offset changed")
	}
}

func TestDurationSpellLayout(t *testing.T) {
	var spell server.DurSpell
	var player server.Player
	var monster server.MonsterUpdateData
	var def server.MonsterDef
	var hp server.HealthData
	if unsafe.Offsetof(spell.Spell) != 4 || unsafe.Offsetof(spell.Level) != 8 || unsafe.Offsetof(spell.Caster16) != 16 || unsafe.Offsetof(spell.Flag20) != 20 || unsafe.Offsetof(spell.Target48) != 48 || unsafe.Offsetof(spell.Pos2) != 52 || unsafe.Offsetof(spell.Frame68) != 68 || unsafe.Offsetof(spell.Field72) != 72 || unsafe.Sizeof(summonRecord{}) != 14 {
		t.Fatal("duration spell layout changed")
	}
	if unsafe.Offsetof(monster.MonsterDef) != 484 || unsafe.Offsetof(monster.ScriptDeath) != 1264 || unsafe.Offsetof(def.HealthQuest72) != 72 || unsafe.Offsetof(hp.Max) != 4 {
		t.Fatal("summon layout changed")
	}
	if unsafe.Offsetof(player.SummonOrderAll) != 3648 || unsafe.Offsetof(player.BeastScrollLvl) != 4244 || unsafe.Offsetof(player.Field3664) != 3664 || unsafe.Offsetof(player.Field3668) != 3668 || unsafe.Offsetof(player.CameraFollowObj) != 3628 {
		t.Fatal("player spell layout changed")
	}
	player.BeastScrollLvl[0], player.BeastScrollLvl[40] = 1, 2
	for _, i := range []int{-1, 0, 1, 40, 41} {
		if hasBeastScroll(&player, i) != (i == 0 || i == 40) {
			t.Errorf("unexpected beast scroll %d", i)
		}
	}
}
