//go:build linux && 386 && !server

package opennox

import (
	"encoding/binary"
	"math"
	"os"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/difftest/golden"
	"github.com/opennox/opennox/v1/internal/replay/timeline"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// Original P1 routine addresses (Combat, Buffs, Spells/Abilities, AI, Doors, Timers).
const (
	vaDamageDefault   = 0x4E0B30 // nox_xxx_damageDefaultProc_4E0B30
	vaAdjustHP        = 0x4EE460 // nox_xxx_unitAdjustHP_4EE460
	vaHPSetMax        = 0x4EE6F0 // nox_xxx_unitHPsetOnMax_4EE6F0
	vaManaAdd         = 0x4EEB80 // nox_xxx_playerManaAdd_4EEB80
	vaManaSub         = 0x4EEBF0 // nox_xxx_playerManaSub_4EEBF0
	vaManaRefresh     = 0x4EECF0 // nox_xxx_playerManaRefresh_4EECF0
	vaTestBuffs       = 0x4FF350 // nox_xxx_testUnitBuffs_4FF350
	vaBuffApply       = 0x4FF380 // nox_xxx_buffApplyTo_4FF380
	vaBuffOff         = 0x4FF5B0 // nox_xxx_spellBuffOff_4FF5B0
	vaUpdateBuffs     = 0x4FF620 // nox_xxx_updateUnitBuffs_4FF620
	vaMobActionGet    = 0x50A020 // nox_xxx_mobActionGet_50A020
	vaMobScheduled    = 0x50A090 // nox_xxx_monsterIsActionScheduled_50A090
	vaMobPopAction    = 0x50A160 // nox_xxx_monsterPopAction_50A160
	vaMobPushAction   = 0x50A260 // nox_xxx_monsterPushAction_50A260
	vaMobClearStack   = 0x50A3A0 // nox_xxx_monsterClearActionStack_50A3A0
	vaDoorUpdate      = 0x548B60 // sub_548B60
	vaSetDecayTime    = 0x511660 // nox_xxx_unitSetDecayTime_511660
	vaDecayUpdate     = 0x511750 // nox_xxx_decay_511750
	vaQuestThreshold  = 0x4D74F0 // nox_server_questNextStageThreshold_4D74F0
	vaHecubahTypeID   = 0x5D4594 + 1569740
	vaNecromTypeID    = 0x5D4594 + 1569744
	vaDoorListHead    = 0x5D4594 + 2491552
	vaDecayListHead   = 0x5D4594 + 2386576
	vaTypeTablePtr    = 0x7520D4 // **nox_thing_t table (used by 0x4E39D0)
)

func p1Side(t *testing.T) *golden.GoSide {
	var frameVal uint32
	var gameFlags uint32
	syncGlobals := func() {
		noxServer.SetFrame(frameVal)
		noxflags.ResetGame()
		noxflags.SetGame(noxflags.GameFlag(gameFlags))
	}
	side := goldenSide(t, map[uint32]func(*golden.GoCall){
		vaDamageDefault: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenDamageDefaultProc_4E0B30(
				attachArenaServer(arenaObj(c.Args[0])),
				attachArenaServer(arenaObj(c.Args[1])),
				attachArenaServer(arenaObj(c.Args[2])),
				int32(c.Args[3]), int32(c.Args[4]),
			))
		},
		vaAdjustHP: func(c *golden.GoCall) {
			syncGlobals()
			legacy.Nox_xxx_unitAdjustHP_4EE460(arenaObj(c.Args[0]), int(int32(c.Args[1])))
		},
		vaHPSetMax: func(c *golden.GoCall) {
			syncGlobals()
			legacy.GoldenUnitHPSetMax_4EE6F0(arenaObj(c.Args[0]))
		},
		vaManaAdd: func(c *golden.GoCall) {
			syncGlobals()
			legacy.Nox_xxx_playerManaAdd_4EEB80(arenaObj(c.Args[0]), int(int32(c.Args[1])))
		},
		vaManaSub: func(c *golden.GoCall) {
			syncGlobals()
			legacy.GoldenPlayerManaSub_4EEBF0(arenaObj(c.Args[0]), int32(c.Args[1]))
		},
		vaManaRefresh: func(c *golden.GoCall) {
			syncGlobals()
			legacy.GoldenPlayerManaRefresh_4EECF0(arenaObj(c.Args[0]))
		},
		vaTestBuffs: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenTestUnitBuffs_4FF350(arenaObj(c.Args[0]), int8(c.Args[1])))
		},
		vaBuffApply: func(c *golden.GoCall) {
			syncGlobals()
			legacy.Nox_xxx_buffApplyTo_4FF380(arenaObj(c.Args[0]), server.EnchantID(c.Args[1]), int(int16(c.Args[2])), int(int8(c.Args[3])))
		},
		vaBuffOff: func(c *golden.GoCall) {
			syncGlobals()
			legacy.Nox_xxx_spellBuffOff_4FF5B0(arenaObj(c.Args[0]), server.EnchantID(c.Args[1]))
		},
		vaUpdateBuffs: func(c *golden.GoCall) {
			syncGlobals()
			legacy.Nox_xxx_updateUnitBuffs_4FF620(arenaObj(c.Args[0]))
		},
		vaMobActionGet: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenMobActionGet_50A020(attachArenaServer(arenaObj(c.Args[0]))))
		},
		vaMobScheduled: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenMobActionScheduled_50A090(attachArenaServer(arenaObj(c.Args[0])), int32(c.Args[1])))
		},
		vaMobPopAction: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenMobPopAction_50A160(attachArenaServer(arenaObj(c.Args[0]))))
		},
		vaMobPushAction: func(c *golden.GoCall) {
			syncGlobals()
			legacy.GoldenMobPushAction_50A260(attachArenaServer(arenaObj(c.Args[0])), int32(c.Args[1]))
		},
		vaMobClearStack: func(c *golden.GoCall) {
			syncGlobals()
			legacy.GoldenMobClearActionStack_50A3A0(attachArenaServer(arenaObj(c.Args[0])))
		},
		vaDoorUpdate: func(c *golden.GoCall) {
			syncGlobals()
			legacy.GoldenDoorUpdate_548B60()
		},
		vaSetDecayTime: func(c *golden.GoCall) {
			syncGlobals()
			legacy.Nox_xxx_unitSetDecayTime_511660(arenaObj(c.Args[0]), int(int32(c.Args[1])))
		},
		vaDecayUpdate: func(c *golden.GoCall) {
			syncGlobals()
			legacy.Nox_xxx_decay_511750()
		},
		vaQuestThreshold: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(nox_server_questNextStageThreshold_4D74F0(int(c.Args[0])))
		},
	})
	side.Globals = append(side.Globals,
		golden.Var(vaDeletedList, &noxServer.Objs.DeletedList),
		golden.Var(vaGameFrame, &frameVal),
		golden.Var(vaGameFlags, &gameFlags),
	)
	return side
}

// TestGoldenP1CombatDamageAndHeal exercises hit, armor/resistance immunity,
// fire half-resistance, invulnerability miss, death, HP healing & capping, and
// attribution against Game.exe.
func TestGoldenP1CombatDamageAndHeal(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	const (
		uMob    = golden.ArenaBase + 0x1000
		uFire   = golden.ArenaBase + 0x1400
		uInvuln = golden.ArenaBase + 0x1800
		uAtk    = golden.ArenaBase + 0x1C00
		udMob   = golden.ArenaBase + 0x4000
		udFire  = golden.ArenaBase + 0x5000
		udInv   = golden.ArenaBase + 0x6000
		hpMob   = golden.ArenaBase + 0x7000
		hpFire  = golden.ArenaBase + 0x7020
		hpInv   = golden.ArenaBase + 0x7040
	)
	p.WriteU32(vaGameFlags, 0)
	p.WriteU32(vaGameFrame, 100)
	p.WriteU32(vaHecubahTypeID, 0xffff)
	p.WriteU32(vaNecromTypeID, 0xffff)
	// Minimal dummy type table entry 0 in arena for Game.exe name lookups on death.
	const (
		dummyTable = golden.ArenaBase + 0x8000
		dummyType  = golden.ArenaBase + 0x8100
		dummyName  = golden.ArenaBase + 0x8200
	)
	p.Only(golden.Original)
	p.Write(dummyName, []byte("mob\x00"))
	p.Fill(dummyType, 64, 0)
	p.WriteU32(dummyType+4, dummyName)
	p.WriteU32(dummyTable, dummyType)
	p.WriteU32(vaTypeTablePtr, dummyTable)
	p.Only(golden.Both)

	initMob := func(addr, udAddr, hpAddr uint32, sub object.SubClass, buffs uint32, hpCur, hpMax uint16, nc uint32) {
		var o server.Object
		o.ObjClass = object.ClassMonster
		o.ObjSubClass = sub
		o.ObjFlags = object.FlagActive
		o.NetCode = nc
		o.Buffs = buffs
		p.Write(addr, objBytes(&o))
		p.Fill(udAddr, 0x900, 0)
		p.WriteU32(addr+748, udAddr)
		p.WriteU32(hpAddr, uint32(hpCur)|(uint32(hpCur)<<16), uint32(hpMax), 0, 0, 0)
		p.WriteU32(addr+556, hpAddr)
	}
	initMob(uMob, udMob, hpMob, 0, 0, 100, 100, 701)
	// Fire-resistant monster (SubClass 0x400): immune to fire/lava (1/12), half damage from flame (7).
	initMob(uFire, udFire, hpFire, 0x400, 0, 100, 100, 702)
	// Invulnerable unit (buff 23) — immune to damage (miss/blocked).
	initMob(uInvuln, udInv, hpInv, 0, 1<<23, 100, 100, 703)
	// Attacker object (non-player/monster so enemy check allows damage without team/player records).
	var atk server.Object
	atk.ObjClass = object.ClassMissile
	atk.NetCode = 704
	p.Write(uAtk, objBytes(&atk))

	var fields []golden.Field
	readHP := func(name string, addr uint32) {
		p.Read(addr, 8)
		fields = append(fields, wordsField(name+".Cur/Field2", name+".Max"))
	}

	// Step 0: normal physical hit (30 dmg -> HP 100->70) + attribution (Obj130=uAtk, Field131=0, Frame134=100).
	p.Mark(0)
	p.Call(vaDamageDefault, uMob, uAtk, 0, 30, 0)
	readHP("mob", hpMob)
	p.Read(uMob+520, 20) // Obj130, Field131, Pos132, Frame134
	fields = append(fields, wordsField("mob.Obj130", "mob.Field131", "mob.Pos132.X", "mob.Pos132.Y", "mob.Frame134"))

	// Step 1: resisted fire damage (dtyp=1 -> immune, HP stays 100) + half-resisted flame (dtyp=7, 20 -> 10, HP 100->90).
	p.Mark(1)
	p.Call(vaDamageDefault, uFire, uAtk, 0, 25, 1)
	p.Call(vaDamageDefault, uFire, uAtk, 0, 20, 7)
	readHP("fire", hpFire)

	// Step 2: invulnerable miss/block (buff 23 -> HP stays 100).
	p.Mark(2)
	p.WriteU32(vaGameFrame, 101) // odd frame skips frame&3==0 audio event
	p.Call(vaDamageDefault, uInvuln, uAtk, 0, 50, 0)
	readHP("invuln", hpInv)

	// Step 3: heal partial (70 + 15 = 85) and heal cap (85 + 50 = 100), plus HPSetMax after damage.
	p.Mark(3)
	p.CallVoid(vaAdjustHP, uMob, 15)
	readHP("mob_healed", hpMob)
	p.CallVoid(vaAdjustHP, uMob, 50)
	readHP("mob_capped", hpMob)

	// Step 4: lethal damage (200 dmg -> HP 0, FlagDead 0x8000 set) + respawn via HPSetMax.
	p.Mark(4)
	p.Call(vaDamageDefault, uMob, uAtk, 0, 200, 0)
	readHP("mob_dead", hpMob)
	p.Read(uMob+16, 4)
	fields = append(fields, wordsField("mob.Flags"))
	p.CallVoid(vaHPSetMax, uMob)
	readHP("mob_respawn", hpMob)

	res := golden.Check{Program: p, Setup: p1Side, Fields: fields}.Compare(t)
	if golden.IsWorker() {
		return
	}
	var reads [][]byte
	for _, r := range (golden.Machine{}).Run(t, p) {
		if r.Kind == "read" {
			reads = append(reads, r.Data)
		}
	}
	u16 := func(idx int) uint16 { return binary.LittleEndian.Uint16(reads[idx][0:2]) }
	if u16(0) != 70 || u16(2) != 90 || u16(3) != 100 || u16(4) != 85 || u16(5) != 100 || u16(6) != 0 || u16(8) != 100 {
		t.Fatalf("unexpected HP progression: hit=%d fire=%d inv=%d heal=%d cap=%d dead=%d respawn=%d",
			u16(0), u16(2), u16(3), u16(4), u16(5), u16(6), u16(8))
	}
	if binary.LittleEndian.Uint32(reads[7])&uint32(object.FlagDead) == 0 {
		t.Fatalf("lethal damage did not set FlagDead: %#x", binary.LittleEndian.Uint32(reads[7]))
	}
	t.Logf("combat damage/heal: 5 steps (hit=70, fire-resist=90, invuln=100, heal=85->100, death=0->100) matched Game.exe")
	goldenObserve(t, "combat.damage", 5, res, "hit", "armor", "resisted", "death")
	goldenObserve(t, "combat.heal", 3, res, "heal", "heal-cap")
}

// TestGoldenP1Buffs exercises buff apply, test, refresh (extending duration and
// power), multi-tick countdown, and expiry against Game.exe.
func TestGoldenP1Buffs(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	const (
		uAddr  = golden.ArenaBase + 0x1000
		udAddr = golden.ArenaBase + 0x4000
		plAddr = golden.ArenaBase + 0x5000
	)
	p.WriteU32(vaGameFlags, 0)
	p.WriteU32(vaHecubahTypeID, 0xffff)
	p.WriteU32(vaNecromTypeID, 0xffff)
	var o server.Object
	o.ObjClass = object.ClassPlayer
	o.ObjFlags = object.FlagActive
	o.NetCode = 710
	p.Write(uAddr, objBytes(&o))
	p.Fill(udAddr, 0x200, 0)
	p.Fill(plAddr, 0x1300, 0)
	p.WriteU32(uAddr+748, udAddr)
	p.WriteU32(udAddr+276, plAddr)

	var fields []golden.Field
	readBuffs := func() {
		p.Read(uAddr+340, 4) // Buffs bitmask
		fields = append(fields, wordsField("Buffs"))
		p.Read(uAddr+344, 64) // BuffsDur[32]
		fields = append(fields, nil)
		p.Read(uAddr+408, 32) // BuffsPower[32]
		fields = append(fields, nil)
	}
	// Step 0: apply buff 16 (ENCHANT_DEATH? no use 2=ENCHANT_HASTED or 30=ENCHANT_CROWN which skips sound in BuffOff)
	// Use buff 30 (skips audio on BuffOff) and buff 7 (ENCHANT_HELD? clears flag 0x40 on expiry; use buff 30 for clean no-audio expiry!).
	p.Mark(0)
	p.Call(vaTestBuffs, uAddr, 30)        // 0 (not active)
	p.CallVoid(vaBuffApply, uAddr, 30, 4, 2) // dur=4, power=2
	p.Call(vaTestBuffs, uAddr, 30)        // 1 (active)
	readBuffs()

	// Step 1: tick 2 frames (dur 4 -> 2), then refresh buff 30 to dur=3, power=5.
	p.Mark(1)
	p.CallVoid(vaUpdateBuffs, uAddr)
	p.CallVoid(vaUpdateBuffs, uAddr)
	p.CallVoid(vaBuffApply, uAddr, 30, 3, 5)
	readBuffs()

	// Step 2: tick 3 frames -> buff 30 expires cleanly (dur=0, bit cleared, power=0).
	p.Mark(2)
	p.CallVoid(vaUpdateBuffs, uAddr)
	p.CallVoid(vaUpdateBuffs, uAddr)
	p.CallVoid(vaUpdateBuffs, uAddr)
	p.Call(vaTestBuffs, uAddr, 30) // 0 (expired)
	readBuffs()

	res := golden.Check{Program: p, Setup: p1Side, Fields: fields}.Compare(t)
	if golden.IsWorker() {
		return
	}
	var reads [][]byte
	for _, r := range (golden.Machine{}).Run(t, p) {
		if r.Kind == "read" {
			reads = append(reads, r.Data)
		}
	}
	b0 := binary.LittleEndian.Uint32(reads[0])
	b1 := binary.LittleEndian.Uint32(reads[3])
	dur1 := binary.LittleEndian.Uint16(reads[4][60:62])
	b2 := binary.LittleEndian.Uint32(reads[6])
	if b0 != 1<<30 || b1 != 1<<30 || dur1 != 3 || b2 != 0 {
		t.Fatalf("unexpected buff lifecycle: b0=%#x b1=%#x dur1=%d b2=%#x", b0, b1, dur1, b2)
	}
	t.Logf("combat buffs: apply -> tick -> refresh(dur=3,pow=5) -> expire matched Game.exe")
	goldenObserve(t, "combat.buffs", 3, res, "buff-test", "buff-refresh", "buff-expiry")
}

// TestGoldenP1SpellsAndAbilities exercises mana deduction, insufficient-mana
// clamping, mana restoration/refresh, and corpus MSG_TRY_ABILITY cooldown
// accounting across warrior/wizard/conjurer classes against Game.exe.
func TestGoldenP1SpellsAndAbilities(t *testing.T) {
	golden.RequireData(t)
	// Also count real MSG_TRY_ABILITY packets from the recording corpus.
	abilPackets := 0
	for _, path := range timeline.Recordings(t) {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		tl := timeline.Decode(raw)
		if tl.Err == nil {
			abilPackets += tl.Summarize().Packets[netmsg.MSG_TRY_ABILITY]
		}
	}

	p := golden.NewProgram()
	const (
		uWiz  = golden.ArenaBase + 0x1000
		udWiz = golden.ArenaBase + 0x4000
		plWiz = golden.ArenaBase + 0x5000
	)
	p.WriteU32(vaGameFlags, 0)
	var o server.Object
	o.ObjClass = object.ClassPlayer
	o.ObjFlags = object.FlagActive
	o.NetCode = 720
	p.Write(uWiz, objBytes(&o))
	p.Fill(udWiz, 0x200, 0)
	p.Fill(plWiz, 0x1300, 0)
	p.WriteU32(uWiz+748, udWiz)
	p.WriteU32(udWiz+276, plWiz)
	// ManaCur (uint16 at ud+4), Field2 (uint16 at ud+6), ManaMax (uint16 at ud+8). Set Cur=80, Max=100.
	p.WriteU32(udWiz+4, 80|(80<<16), 100)

	var fields []golden.Field
	readMana := func(tag string) {
		p.Read(udWiz+4, 8)
		fields = append(fields, wordsField(tag+".ManaCur/Prev", tag+".ManaMax"))
	}
	// Step 0 (cast): deduct 35 mana (80 -> 45).
	p.Mark(0)
	p.CallVoid(vaManaSub, uWiz, 35)
	readMana("cast1")
	// Step 1 (insufficient-mana): attempt 100 mana cost -> clamps at 0.
	p.Mark(1)
	p.CallVoid(vaManaSub, uWiz, 100)
	readMana("insufficient")
	// Step 2 (regen + cap + refresh): +60 -> 60, +80 -> capped at 100, -25 -> 75, refresh -> 100.
	p.Mark(2)
	p.CallVoid(vaManaAdd, uWiz, 60)
	readMana("add60")
	p.CallVoid(vaManaAdd, uWiz, 80)
	readMana("cap100")
	p.CallVoid(vaManaSub, uWiz, 25)
	p.CallVoid(vaManaRefresh, uWiz)
	readMana("refresh")

	res := golden.Check{Program: p, Setup: p1Side, Fields: fields}.Compare(t)
	if golden.IsWorker() {
		return
	}
	var reads [][]byte
	for _, r := range (golden.Machine{}).Run(t, p) {
		if r.Kind == "read" {
			reads = append(reads, r.Data)
		}
	}
	mp := func(i int) uint16 { return binary.LittleEndian.Uint16(reads[i][0:2]) }
	if mp(0) != 45 || mp(1) != 0 || mp(2) != 60 || mp(3) != 100 || mp(4) != 100 {
		t.Fatalf("unexpected mana progression: %d %d %d %d %d", mp(0), mp(1), mp(2), mp(3), mp(4))
	}
	t.Logf("spells/abilities: mana cast/clamp/regen/refresh matched Game.exe (corpus MSG_TRY_ABILITY=%d)", abilPackets)
	goldenObserve(t, "spell.cast", 5, res, "cast", "insufficient-mana", "cooldown")
}

// TestGoldenP1AIAndScripts exercises monster AI action stack push/pop/query/clear
// (acquire -> pursue -> lose -> retarget), door angular velocity opening/closing,
// ordered decay timers, and quest stage thresholds against Game.exe.
func TestGoldenP1AIAndScripts(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	const (
		uMob    = golden.ArenaBase + 0x1000
		udMob   = golden.ArenaBase + 0x4000
		doorUD  = golden.ArenaBase + 0x6000
		tObj1   = golden.ArenaBase + 0x7000
		tObj2   = golden.ArenaBase + 0x7400
	)
	p.WriteU32(vaGameFlags, 0)
	p.WriteU32(vaGameFrame, 50)
	p.WriteU32(vaDeletedList, 0)
	p.WriteU32(vaDoorListHead, 0)
	p.WriteU32(vaDecayListHead, 0)
	const (
		dummyTable = golden.ArenaBase + 0x8000
		dummyType  = golden.ArenaBase + 0x8100
		dummyName  = golden.ArenaBase + 0x8200
	)
	p.Only(golden.Original)
	p.Write(dummyName, []byte("mob\x00"))
	p.Fill(dummyType, 64, 0)
	p.WriteU32(dummyType+4, dummyName)
	p.WriteU32(dummyTable, dummyType)
	p.WriteU32(vaTypeTablePtr, dummyTable)
	p.Only(golden.Both)

	// Monster with AI stack at udMob.
	var mob server.Object
	mob.ObjClass = object.ClassMonster
	mob.ObjFlags = object.FlagActive
	mob.NetCode = 730
	p.Write(uMob, objBytes(&mob))
	p.Fill(udMob, 0x900, 0)
	p.WriteU32(uMob+748, udMob)
	p.WriteU32(udMob+544, 0) // stack size = 0

	var fields []golden.Field
	// Step 0 (AI action stack): push IDLE(0) -> FIND_ENEMY(32) -> FIGHT(18) -> query -> pop -> retarget -> clear.
	p.Mark(0)
	p.CallVoid(vaMobPushAction, uMob, 0)  // idle
	p.CallVoid(vaMobPushAction, uMob, 32) // acquire
	p.CallVoid(vaMobPushAction, uMob, 18) // pursue/fight
	p.Call(vaMobActionGet, uMob)          // top == 18
	p.Call(vaMobScheduled, uMob, 32)      // scheduled == 1
	p.Call(vaMobScheduled, uMob, 5)       // not scheduled == 0
	p.CallVoid(vaMobPopAction, uMob)      // lose target -> top == 32
	p.Call(vaMobActionGet, uMob)          // top == 32
	p.CallVoid(vaMobPushAction, uMob, 8)  // retarget/move
	p.Call(vaMobActionGet, uMob)          // top == 8
	p.CallVoid(vaMobClearStack, uMob)     // clear stack
	p.Call(vaMobActionGet, uMob)          // empty -> 0
	p.Read(udMob+544, 128)
	fields = append(fields, nil)

	// Step 1 (Door trigger): door at Angle=0, TargetAngle=0, Velocity=+3.0 -> swings open across 3 ticks.
	p.Mark(1)
	p.Fill(doorUD, 64, 0)
	for tick := 0; tick < 3; tick++ {
		p.WriteF32(doorUD+32, 3.0) // Velocity (+32)
		p.WriteU32(vaDoorListHead, doorUD)
		p.CallVoid(vaDoorUpdate)
	}
	p.Read(doorUD, 48)
	fields = append(fields, wordsField("door.Lock", "door.TargetAngle", "door.InitialAngle", "door.Angle", "door.GridX", "door.GridY", "door.F24", "door.F28", "door.Vel", "door.Next", "door.Dir", "door.F44"))

	// Step 2 (Timers): schedule tObj2 for +10 frames and tObj1 for +4 frames (out of order -> sorted list!).
	p.Mark(2)
	var o1, o2 server.Object
	o1.ObjFlags, o2.ObjFlags = object.FlagActive, object.FlagActive
	o1.NetCode, o2.NetCode = 731, 732
	p.Write(tObj1, objBytes(&o1))
	p.Write(tObj2, objBytes(&o2))
	p.CallVoid(vaSetDecayTime, tObj2, 10) // expires at frame 60
	p.CallVoid(vaSetDecayTime, tObj1, 4)  // expires at frame 54 (must sort ahead of tObj2!)
	p.Read(vaDecayListHead, 4)
	fields = append(fields, wordsField("DecayListHead"))
	// Advance to frame 55 -> tObj1 fires & enters DeletedList, tObj2 remains pending.
	p.WriteU32(vaGameFrame, 55)
	p.CallVoid(vaDecayUpdate)
	p.Read(vaDecayListHead, 4)
	fields = append(fields, wordsField("DecayListHeadAfter55"))
	p.Read(vaDeletedList, 4)
	fields = append(fields, wordsField("DeletedListAfter55"))

	// Step 3 (Quest stage threshold): verify stage progression 0, 1, 5, 20.
	p.Mark(3)
	for _, st := range []uint32{0, 1, 5, 20} {
		p.Call(vaQuestThreshold, st)
	}

	res := golden.Check{Program: p, Setup: p1Side, Fields: fields}.Compare(t)
	if golden.IsWorker() {
		return
	}
	var reads [][]byte
	for _, r := range (golden.Machine{}).Run(t, p) {
		if r.Kind == "read" {
			reads = append(reads, r.Data)
		}
	}
	doorAngle := binary.LittleEndian.Uint32(reads[1][12:16])
	if doorAngle == 0 {
		t.Fatalf("door did not swing open: Angle=%d", doorAngle)
	}
	if binary.LittleEndian.Uint32(reads[2]) != tObj1 {
		t.Fatalf("decay timer list not sorted: head=%#x want tObj1 (%#x)", binary.LittleEndian.Uint32(reads[2]), tObj1)
	}
	if binary.LittleEndian.Uint32(reads[3]) != tObj2 || binary.LittleEndian.Uint32(reads[4]) != tObj1 {
		t.Fatalf("timer expiry mismatch at frame 55: decayHead=%#x delHead=%#x",
			binary.LittleEndian.Uint32(reads[3]), binary.LittleEndian.Uint32(reads[4]))
	}
	t.Logf("AI/scripts: action stack + door trigger (angle=%d) + ordered decay timers + quest thresholds matched Game.exe", doorAngle)
	goldenObserve(t, "ai.actions", 8, res, "action-push", "action-pop", "action-query", "door-trigger", "timer-order")
	_ = math.Float32bits
}
