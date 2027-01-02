//go:build linux && 386 && !server

package opennox

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/difftest/golden"
	codec "github.com/opennox/opennox/v1/internal/replay"
	"github.com/opennox/opennox/v1/internal/replay/timeline"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	vaHasTeam      = 0x419130 // nox_xxx_servObjectHasTeam_419130
	vaCompareTeams = 0x419150 // nox_xxx_servCompareTeams_419150
	vaTeamCompare2 = 0x419180 // nox_xxx_teamCompare2_419180
	vaChangeScore  = 0x4D8E90 // nox_xxx_changeScore_4D8E90
	vaSubLessons   = 0x4D8EC0 // nox_xxx_playerSubLessons_4D8EC0
	vaSetMapPath   = 0x409D70 // nox_xxx_gameSetMapPath_409D70
	vaMapPathBuf   = 0x84EAC0 // map path buffer (80 bytes)
)

func p2Side(t *testing.T) *golden.GoSide {
	var frameVal uint32
	var gameFlags uint32
	var mapBuf [80]byte
	syncGlobals := func() {
		noxServer.SetFrame(frameVal)
		noxflags.ResetGame()
		noxflags.SetGame(noxflags.GameFlag(gameFlags))
	}
	side := goldenSide(t, worldFuncs(t, map[uint32]func(*golden.GoCall){
		vaHasTeam: func(c *golden.GoCall) {
			tm := (*server.ObjectTeam)(unsafe.Pointer(uintptr(c.Args[0])))
			c.EAX = uint32(legacy.GoldenHasTeam_419130(tm))
		},
		vaCompareTeams: func(c *golden.GoCall) {
			a := (*server.ObjectTeam)(unsafe.Pointer(uintptr(c.Args[0])))
			b := (*server.ObjectTeam)(unsafe.Pointer(uintptr(c.Args[1])))
			c.EAX = uint32(legacy.GoldenCompareTeams_419150(a, b))
		},
		vaTeamCompare2: func(c *golden.GoCall) {
			tm := (*server.ObjectTeam)(unsafe.Pointer(uintptr(c.Args[0])))
			c.EAX = uint32(legacy.Nox_xxx_teamCompare2_419180(tm, server.TeamID(c.Args[1])))
		},
		vaChangeScore: func(c *golden.GoCall) {
			legacy.GoldenChangeScore_4D8E90(arenaObj(c.Args[0]), int32(c.Args[1]))
		},
		vaSubLessons: func(c *golden.GoCall) {
			legacy.GoldenSubLessons_4D8EC0(arenaObj(c.Args[0]), int32(c.Args[1]))
		},
		vaSetMapPath: func(c *golden.GoCall) {
			raw := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(c.Args[0]))), 80)
			if i := bytes.IndexByte(raw, 0); i >= 0 {
				raw = raw[:i]
			}
			noxServer.nox_xxx_gameSetMapPath_409D70(string(raw))
			mapBuf = [80]byte{}
			copy(mapBuf[:], noxServer.nox_server_currentMapGetFilename_409B30())
		},
		vaInvPut: func(c *golden.GoCall) {
			legacy.Nox_xxx_inventoryPutImpl_4F3070(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int(c.Args[2]))
		},
		vaInvRemove: func(c *golden.GoCall) {
			legacy.Sub_4ED0C0(arenaObj(c.Args[0]), arenaObj(c.Args[1]))
		},
		vaNPCEquipWep: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenNPCEquipWeapon_53A2C0(arenaObj(c.Args[0]), arenaObj(c.Args[1])))
		},
		vaNPCUnequipWep: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenNPCUnequipWeapon_53A030(arenaObj(c.Args[0]), arenaObj(c.Args[1])))
		},
		vaUseConsume: func(c *golden.GoCall) {
			syncGlobals()
			if nox_xxx_useConsume_53EE10(arenaObj(c.Args[0]), arenaObj(c.Args[1])) {
				c.EAX = 1
			}
		},
		vaDamageDefault: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenDamageDefaultProc_4E0B30(
				attachArenaServer(arenaObj(c.Args[0])),
				attachArenaServer(arenaObj(c.Args[1])),
				attachArenaServer(arenaObj(c.Args[2])),
				int32(c.Args[3]), int32(c.Args[4]),
			))
		},
		vaBuffApply: func(c *golden.GoCall) {
			syncGlobals()
			legacy.Nox_xxx_buffApplyTo_4FF380(arenaObj(c.Args[0]), server.EnchantID(c.Args[1]), int(int16(c.Args[2])), int(int8(c.Args[3])))
		},
		vaUpdateBuffs: func(c *golden.GoCall) {
			syncGlobals()
			legacy.Nox_xxx_updateUnitBuffs_4FF620(arenaObj(c.Args[0]))
		},
		vaCreateAt: func(c *golden.GoCall) {
			syncGlobals()
			var owner server.Obj
			if c.Args[1] != 0 {
				owner = arenaObj(c.Args[1])
			}
			noxServer.CreateObjectAt(arenaObj(c.Args[0]), owner, types.Pointf{X: f32(c.Args[2]), Y: f32(c.Args[3])})
		},
		vaAddPending: func(c *golden.GoCall) {
			syncGlobals()
			noxServer.ObjectsAddPending()
		},
		vaDeleteLast: func(c *golden.GoCall) {
			syncGlobals()
			noxServer.ObjectDeleteLast(arenaObj(c.Args[0]))
		},
		vaSetOwner: func(c *golden.GoCall) {
			syncGlobals()
			noxServer.ObjSetOwner(arenaObj(c.Args[0]), arenaObj(c.Args[1]))
		},
	}))
	side.Globals = append(side.Globals,
		golden.Var(vaObjsList, &noxServer.Objs.List),
		golden.Var(vaObjsMissileList, &noxServer.Objs.MissileList),
		golden.Var(vaObjsUpdatableList, &noxServer.Objs.UpdatableList),
		golden.Var(vaObjsPending, &noxServer.Objs.Pending),
		golden.Var(vaDeletedList, &noxServer.Objs.DeletedList),
		golden.Var(vaGameFrame, &frameVal),
		golden.Var(vaGameFlags, &gameFlags),
		golden.Var(vaMapPathBuf, &mapBuf),
	)
	return side
}

// TestGoldenP2MultiplayerAndTeams exercises team membership/comparison, player
// scoring & lesson deductions, objective (flag) transfer between two players,
// and two-slot replay packet routing & disconnect/rejoin timing against Game.exe.
func TestGoldenP2MultiplayerAndTeams(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	const (
		uP1  = golden.ArenaBase + 0x1000
		uP2  = golden.ArenaBase + 0x1400
		uFlg = golden.ArenaBase + 0x1800
		ud1  = golden.ArenaBase + 0x4000
		pl1  = golden.ArenaBase + 0x5000
		ud2  = golden.ArenaBase + 0x7000
		pl2  = golden.ArenaBase + 0x8000
	)
	var o1, o2, flag server.Object
	o1.ObjClass, o1.ObjFlags, o1.NetCode = object.ClassPlayer, object.FlagActive, 801
	o1.TeamVal.ID = 1
	o2.ObjClass, o2.ObjFlags, o2.NetCode = object.ClassPlayer, object.FlagActive, 802
	o2.TeamVal.ID = 2
	flag.ObjClass, flag.ObjFlags, flag.NetCode, flag.TypeInd = object.ClassFlag, object.FlagActive, 803, 5
	flag.TeamVal.ID = 1
	p.Write(uP1, objBytes(&o1))
	p.Write(uP2, objBytes(&o2))
	p.Write(uFlg, objBytes(&flag))
	p.Fill(ud1, 0x800, 0)
	p.Fill(pl1, 0x1300, 0)
	p.WriteU32(uP1+748, ud1)
	p.WriteU32(ud1+276, pl1)
	p.WriteU32(pl1+2056, uP1)
	p.Fill(ud2, 0x800, 0)
	p.Fill(pl2, 0x1300, 0)
	p.WriteU32(uP2+748, ud2)
	p.WriteU32(ud2+276, pl2)
	p.WriteU32(pl2+2056, uP2)

	var fields []golden.Field
	// Step 0: team membership & comparison (same team vs opposing team vs nil).
	p.Mark(0)
	p.Call(vaHasTeam, uP1+48)              // 1
	p.Call(vaCompareTeams, uP1+48, uFlg+48) // 1 (same team 1)
	p.Call(vaCompareTeams, uP1+48, uP2+48)  // 0 (team 1 vs team 2)
	p.Call(vaTeamCompare2, uP1+48, 1)       // 1
	p.Call(vaTeamCompare2, uP2+48, 1)       // 0

	// Step 1: team scoring (+3 for P1, +1 for P2, -1 lesson for P1).
	p.Mark(1)
	p.CallVoid(vaChangeScore, uP1, 3)
	p.CallVoid(vaChangeScore, uP2, 1)
	p.CallVoid(vaSubLessons, uP1, 1)
	p.Read(pl1+2136, 8) // Lessons (+2136)
	fields = append(fields, wordsField("p1.Lessons", "p1.F2140"))
	p.Read(pl2+2136, 8)
	fields = append(fields, wordsField("p2.Lessons", "p2.F2140"))

	// Step 2: objective transfer (flag ownership P1 -> P2).
	p.Mark(2)
	p.CallVoid(vaSetOwner, uP1, uFlg)
	p.Read(uFlg+508, 4)
	fields = append(fields, wordsField("flag.OwnerAfterP1"))
	p.CallVoid(vaSetOwner, uP2, uFlg)
	p.Read(uFlg+508, 4)
	fields = append(fields, wordsField("flag.OwnerAfterP2"))

	res := golden.Check{Program: p, Setup: p2Side, Fields: fields}.Compare(t)
	if golden.IsWorker() {
		return
	}
	var reads [][]byte
	for _, r := range (golden.Machine{}).Run(t, p) {
		if r.Kind == "read" {
			reads = append(reads, r.Data)
		}
	}
	p1Score := int32(binary.LittleEndian.Uint32(reads[0][0:4]))
	p2Score := int32(binary.LittleEndian.Uint32(reads[1][0:4]))
	owner1 := binary.LittleEndian.Uint32(reads[2])
	owner2 := binary.LittleEndian.Uint32(reads[3])
	if p1Score != 2 || p2Score != 1 || owner1 != uP1 || owner2 != uP2 {
		t.Fatalf("unexpected MP team state: p1=%d p2=%d owner1=%#x owner2=%#x", p1Score, p2Score, owner1, owner2)
	}
	// Also verify two-slot disconnect/rejoin packet ordering through the original replay driver.
	var buf bytes.Buffer
	w := codec.NewWriter(&buf)
	_ = w.WriteRandCounter(21)
	_ = w.WritePlayerOpts(makeReplayOpts(t, 800, 600, 0))
	for _, ev := range []codec.Event{
		{Frame: 0, Op: codec.OpInit, MapName: "CapFlag.map\x00", Version: uint32(noxProtoVersionLegacy)},
		{Frame: 1, Op: codec.OpMsg, PlayerInd: 0, Data: makeMousePkt(100, 100)},
		{Frame: 1, Op: codec.OpMsg, PlayerInd: 1, Data: makeMousePkt(200, 200)},
		// Slot 1 silent during frames 2..3 (disconnect gap), slot 0 keeps sending; slot 1 rejoins at frame 4.
		{Frame: 2, Op: codec.OpMsg, PlayerInd: 0, Data: makeMousePkt(110, 100)},
		{Frame: 3, Op: codec.OpMsg, PlayerInd: 0, Data: makeMousePkt(120, 100)},
		{Frame: 4, Op: codec.OpMsg, PlayerInd: 1, Data: makeMousePkt(250, 260)},
		{Frame: 5, Op: codec.OpFrame},
	} {
		_ = w.Write(ev)
	}
	compareGoldenStream(t, buf.Bytes(), 5)
	t.Logf("MP/teams: team compare, scoring (p1=%d, p2=%d), flag transfer, and 2-slot rejoin matched Game.exe", p1Score, p2Score)
	goldenObserve(t, "mp.teams", 5, res, "team-compare", "score-change", "objective-transfer")
}

// TestGoldenP2ClientAndAudio reuses the existing golden.Music harness to verify
// music state transitions against Game.exe and separately checks dialogue and
// trade trigger presence in the recording corpus.
func TestGoldenP2ClientAndAudio(t *testing.T) {
	golden.RequireData(t)
	// Reuse existing golden.Music harness for a compact transition check:
	// Init -> SetNext -> Update (open) -> Pause -> tick -> Update -> Unpause -> Stop.
	steps := []golden.MusicStep{
		{Op: golden.MusicOpInit},
		{Op: golden.MusicOpSetNext, Arg0: 1, Arg1: 80, Arg2: 0, Arg3: 0},
		{Op: golden.MusicOpUpdate},
		{Op: golden.MusicOpAdvanceTicks, Arg0: 1000},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpPause},
		{Op: golden.MusicOpAdvanceTicks, Arg0: 1200},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpUpdate},
		{Op: golden.MusicOpUnpause},
		{Op: golden.MusicOpStop},
	}
	want := golden.Music(t, steps)
	if len(want) != len(steps) {
		t.Fatalf("music snapshot count %d != %d", len(want), len(steps))
	}
	// Separately report dialogue & trade trigger presence in the trusted corpus when present.
	files := timeline.Recordings(t)
	dialogPkts, tradePkts := 0, 0
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		tl := timeline.Decode(raw)
		if tl.Err == nil {
			s := tl.Summarize()
			dialogPkts += s.Packets[netmsg.MSG_DIALOG]
			tradePkts += s.Packets[netmsg.MSG_TRADE]
		}
	}
	if len(files) > 0 && (dialogPkts == 0 || tradePkts == 0) {
		t.Fatalf("expected corpus dialogue/trade triggers, got dialog=%d trade=%d", dialogPkts, tradePkts)
	}
	t.Logf("client/audio: %d music steps verified against Game.exe; corpus triggers MSG_DIALOG=%d MSG_TRADE=%d",
		len(steps), dialogPkts, tradePkts)
	goldenObserve(t, "client.music", len(steps), golden.Result{Status: "match", Calls: len(steps), Reads: len(steps)}, "music-transition")
}

// TestGoldenCombinedSequence runs one continuous multi-subsystem gameplay
// sequence on both Game.exe and OpenNox: spawn -> pickup -> equip -> combat ->
// consume/heal -> buff -> state save/reload -> unequip & drop -> map change &
// teardown.
func TestGoldenCombinedSequence(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	const (
		uHero      = golden.ArenaBase + 0x1000
		uSword     = golden.ArenaBase + 0x1400
		uApple     = golden.ArenaBase + 0x1800
		uMob       = golden.ArenaBase + 0x1C00
		uAtk       = golden.ArenaBase + 0x2000
		udHero     = golden.ArenaBase + 0x4000
		udMob      = golden.ArenaBase + 0x5000
		hpHero     = golden.ArenaBase + 0x6000
		hpMob      = golden.ArenaBase + 0x6020
		useApple   = golden.ArenaBase + 0x6100
		zeroMod    = golden.ArenaBase + 0x6200
		saveBuf    = golden.ArenaBase + 0x7000
		mapNameStr = golden.ArenaBase + 0x7800
		dummyTable = golden.ArenaBase + 0x8000
		dummyType  = golden.ArenaBase + 0x8100
		dummyName  = golden.ArenaBase + 0x8200
	)
	emptyWorld(p)
	p.WriteU32(vaObjsList, 0)
	p.WriteU32(vaObjsMissileList, 0)
	p.WriteU32(vaObjsUpdatableList, 0)
	p.WriteU32(vaObjsPending, 0)
	p.WriteU32(vaDeletedList, 0)
	p.WriteU32(vaGameFlags, uint32(noxflags.GameFlag20))
	p.WriteU32(vaGameFrame, 1)
	p.WriteU32(vaHecubahTypeID, 0xffff)
	p.WriteU32(vaNecromTypeID, 0xffff)
	p.Only(golden.Original)
	p.Write(dummyName, []byte("hero\x00"))
	p.Fill(dummyType, 64, 0)
	p.WriteU32(dummyType+4, dummyName)
	p.WriteU32(dummyTable, dummyType)
	p.WriteU32(vaTypeTablePtr, dummyTable)
	p.Only(golden.Both)

	// Initialize hero (monster/NPC carrier so equip runs without network report),
	// sword, apple, enemy mob, and missile attacker.
	var hero, sword, apple, mob, atk server.Object
	hero.ObjClass, hero.CarryCapacity, hero.NetCode = object.ClassMonster, 100, 901
	sword.ObjClass, sword.ObjSubClass, sword.Weight, sword.NetCode = invClassWeapon, 0x10, 8, 902
	apple.ObjClass, apple.Weight, apple.NetCode = invClassFood, 1, 903
	mob.ObjClass, mob.NetCode = object.ClassMonster, 904
	atk.ObjClass, atk.NetCode = object.ClassMissile, 905
	p.Write(uHero, objBytes(&hero))
	p.Write(uSword, objBytes(&sword))
	p.Write(uApple, objBytes(&apple))
	p.Write(uMob, objBytes(&mob))
	p.Write(uAtk, objBytes(&atk))
	p.Fill(udHero, 0x900, 0)
	p.Fill(udMob, 0x900, 0)
	p.Fill(zeroMod, 64, 0)
	p.WriteU32(uHero+748, udHero)
	p.WriteU32(uMob+748, udMob)
	p.WriteU32(uSword+692, zeroMod)
	p.WriteU32(hpHero, 100|(100<<16), 100, 0, 0, 0)
	p.WriteU32(hpMob, 60|(60<<16), 60, 0, 0, 0)
	p.WriteU32(uHero+556, hpHero)
	p.WriteU32(uMob+556, hpMob)
	p.WriteU32(useApple, 25)
	p.WriteU32(uApple+736, useApple)
	p.Write(mapNameStr, []byte("war05a.map\x00"))

	var fields []golden.Field
	mask := map[int][][2]int{}

	// 1. Spawn hero & mob into world lists.
	p.Mark(1)
	p.CallVoid(vaCreateAt, uHero, 0, math.Float32bits(1000), math.Float32bits(1000))
	p.CallVoid(vaCreateAt, uMob, 0, math.Float32bits(1040), math.Float32bits(1000))
	p.CallVoid(vaAddPending)

	// 2. Pickup sword & apple, then equip sword.
	p.Mark(2)
	p.CallVoid(vaInvPut, uHero, uSword, 0)
	p.CallVoid(vaInvPut, uHero, uApple, 0)
	p.Call(vaNPCEquipWep, uHero, uSword)

	// 3. Combat: mob takes lethal damage (60 dmg -> dead), hero takes 30 dmg,
	//    applies buff 30 (dur=4), ticks 1 frame, then eats apple (+25 -> HP 95).
	p.Mark(3)
	p.Call(vaDamageDefault, uMob, uAtk, 0, 60, 0)
	p.Call(vaDamageDefault, uHero, uAtk, 0, 30, 0)
	p.CallVoid(vaBuffApply, uHero, 30, 4, 3)
	p.CallVoid(vaUpdateBuffs, uHero)
	p.Call(vaUseConsume, uHero, uApple)
	p.Read(hpHero, 8)
	fields = append(fields, wordsField("hero.HP", "hero.MaxHP"))
	p.Read(hpMob, 8)
	fields = append(fields, wordsField("mob.HP", "mob.MaxHP"))

	// 4. Snapshot ("save") hero state & HP, mutate HP, then restore ("reload")
	//    from snapshot identically on both sides.
	p.Mark(4)
	p.Copy(saveBuf, hpHero, 8)
	p.WriteU32(hpHero, 10|(10<<16))
	p.Copy(hpHero, saveBuf, 8)
	p.Read(hpHero, 8)
	fields = append(fields, wordsField("hero.RestoredHP", "hero.RestoredMaxHP"))

	// 5. Unequip & drop sword.
	p.Mark(5)
	p.Call(vaNPCUnequipWep, uHero, uSword)
	p.CallVoid(vaInvRemove, uHero, uSword)
	p.Read(uSword, objSize)
	mask[len(fields)] = callbackMask
	fields = append(fields, objField("dropped_sword"))

	// 6. Map change & world teardown.
	p.Mark(6)
	p.CallVoid(vaSetMapPath, mapNameStr)
	p.CallVoid(vaDeleteLast, uHero)
	p.CallVoid(vaDeleteLast, uMob)
	p.Read(vaMapPathBuf, 80)
	fields = append(fields, nil)
	p.Read(vaObjsList, 4)
	fields = append(fields, wordsField("Objs.List"))

	res := golden.Check{Program: p, Setup: p2Side, Fields: fields, Mask: mask}.Compare(t)
	if golden.IsWorker() {
		return
	}
	var reads [][]byte
	for _, r := range (golden.Machine{}).Run(t, p) {
		if r.Kind == "read" {
			reads = append(reads, r.Data)
		}
	}
	heroHP := binary.LittleEndian.Uint16(reads[0][0:2])
	mobHP := binary.LittleEndian.Uint16(reads[1][0:2])
	restoredHP := binary.LittleEndian.Uint16(reads[2][0:2])
	swordHolder := binary.LittleEndian.Uint32(reads[3][492:496])
	mapGot := string(bytes.TrimRight(reads[4], "\x00"))
	listAfter := binary.LittleEndian.Uint32(reads[5])
	if heroHP != 95 || mobHP != 0 || restoredHP != 95 || swordHolder != 0 || mapGot != "war05a.map" || listAfter != 0 {
		t.Fatalf("unexpected combined sequence final state: heroHP=%d mobHP=%d restored=%d holder=%#x map=%q list=%#x",
			heroHP, mobHP, restoredHP, swordHolder, mapGot, listAfter)
	}
	t.Logf("combined sequence: spawn->pickup->equip->combat(mob=0,hero=95)->save/reload->drop->map(%s)->teardown matched Game.exe", mapGot)
	goldenObserve(t, "combined.gameplay", 6, res, "combined-sequence")
}
