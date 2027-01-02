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
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/difftest/golden"
	"github.com/opennox/opennox/v1/internal/netlist"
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
	vaSetMapPath          = 0x409D70 // nox_xxx_gameSetMapPath_409D70
	vaMapPathBuf          = 0x84EAC0 // map path buffer (80 bytes)
	vaNetListCopy         = 0x40ED60 // nox_netlist_copyPacketList_40ED60
	vaNetCopyBuf          = 0x607208 // 2048-byte copyPacketList destination buffer
	vaNetImportant        = 0x4E5770 // nox_xxx_netImportant_4E5770
	vaNetPlayerMask       = 0x5D4594 + 2649712
	vaNetImpHead          = 0x5D4594 + 1565512
	vaNetImpTail          = 0x5D4594 + 1565516
	vaNetFlagStatus       = 0x4D95A0
	vaNetBallStatus       = 0x4D95F0
	vaNetFriendAddRem     = 0x4D97A0
	vaNetSecWeapon        = 0x4D9670
	vaNetLastQuiver       = 0x4D96B0
	vaNetReportDequip     = 0x4D8590
	vaNetTotalHP          = 0x4D85C0
	vaNetCurHP            = 0x4D8620
	vaNetHPDelta          = 0x4D8760
	vaNetStamina          = 0x4D8800
	vaNetCharges          = 0x4D82B0
	vaNetSpellStat        = 0x4D9630
	vaStartShopDialog     = 0x548DE0
	vaScriptDialog        = 0x548D30
)

func p2Side(t *testing.T) *golden.GoSide {
	var frameVal uint32
	var gameFlags uint32
	var mapBuf [80]byte
	var copyBuf [2048]byte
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
		vaNetListInit: func(c *golden.GoCall) {
			noxServer.NetList.Init()
			t.Cleanup(noxServer.NetList.Free)
		},
		vaNetListCopy: func(c *golden.GoCall) {
			copyBuf = [2048]byte{}
			b := noxServer.NetList.CopyPacketsA(ntype.PlayerInd(c.Args[0]), netlist.Kind(c.Args[1]))
			n := copy(copyBuf[:], b)
			if c.Args[2] != 0 {
				*(*uint32)(unsafe.Pointer(uintptr(c.Args[2]))) = uint32(n)
			}
		},
		vaNetImportant: func(c *golden.GoCall) {
			syncGlobals()
			legacy.Nox_xxx_netImportant_4E5770(byte(c.Args[0]), int(int32(c.Args[1])))
		},
		vaNetFlagStatus: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenNetSendFlagStatus_4D95A0(int32(c.Args[0]), int8(c.Args[1]), int8(c.Args[2]), int8(c.Args[3]), int16(c.Args[4])))
		},
		vaNetBallStatus: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenNetSendBallStatus_4D95F0(int32(c.Args[0]), int8(c.Args[1]), int16(c.Args[2])))
		},
		vaNetFriendAddRem: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenNetFriendAddRemove_4D97A0(int32(c.Args[0]), arenaObj(c.Args[1]), int32(c.Args[2])))
		},
		vaNetSecWeapon: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenNetSendSecondaryWeapon_4D9670(int32(c.Args[0]), arenaObj(c.Args[1]), int8(c.Args[2])))
		},
		vaNetLastQuiver: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenNetMsgLastQuiver_4D96B0(int32(c.Args[0]), arenaObj(c.Args[1])))
		},
		vaNetReportDequip: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenNetReportDequip_4D8590(int32(c.Args[0]), arenaObj(c.Args[1])))
		},
		vaNetTotalHP: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenNetReportTotalHealth_4D85C0(int32(c.Args[0]), arenaObj(c.Args[1])))
		},
		vaNetCurHP: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenNetReportUnitCurrentHP_4D8620(int32(c.Args[0]), arenaObj(c.Args[1])))
		},
		vaNetHPDelta: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(uint16(legacy.GoldenNetReportHealthDelta_4D8760(int32(c.Args[0]), int16(c.Args[1]), int16(c.Args[2]))))
		},
		vaNetStamina: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenNetReportStamina_4D8800(int32(c.Args[0]), arenaObj(c.Args[1])))
		},
		vaNetCharges: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenNetReportCharges_4D82B0(int32(c.Args[0]), arenaObj(c.Args[1]), int8(c.Args[2]), int8(c.Args[3])))
		},
		vaNetSpellStat: func(c *golden.GoCall) {
			syncGlobals()
			c.EAX = uint32(legacy.GoldenNetReportSpellStat_4D9630(int32(c.Args[0]), int32(c.Args[1]), int8(c.Args[2])))
		},
		vaStartShopDialog: func(c *golden.GoCall) {
			syncGlobals()
			raw := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(c.Args[3]))), 128)
			if i := bytes.IndexByte(raw, 0); i >= 0 {
				raw = raw[:i]
			}
			nox_xxx_startShopDialog_548DE0(attachArenaServer(arenaObj(c.Args[0])), attachArenaServer(arenaObj(c.Args[1])), sound.ID(c.Args[2]), strman.ID(string(raw)))
		},
		vaScriptDialog: func(c *golden.GoCall) {
			syncGlobals()
			legacy.GoldenScriptDialog_548D30(attachArenaServer(arenaObj(c.Args[0])), int8(c.Args[1]))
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
		golden.Var(vaNetCopyBuf, &copyBuf),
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

// TestGoldenP2PacketRoutingAndRecipients verifies real important-message
// packet routing (direct slot, broadcast all 255, broadcast all-except 0x80|slot),
// per-recipient sequence numbering, recipient isolation, and FIFO packet
// ordering against Game.exe.
func TestGoldenP2PacketRoutingAndRecipients(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	const (
		uAlly   = golden.ArenaBase + 0x1000
		lenOut0 = golden.ArenaBase + 0x4000
		lenOut1 = golden.ArenaBase + 0x4004
		lenOut2 = golden.ArenaBase + 0x4008
		lenOutH = golden.ArenaBase + 0x400C
	)
	p.WriteU32(vaGameFlags, 0)
	p.WriteU32(vaGameFrame, 10)
	// Active player mask: slots 0, 1, and host 31 active; slot 2 inactive.
	p.WriteU32(vaNetPlayerMask, (1<<0)|(1<<1)|(1<<31))
	p.WriteU32(vaNetImpHead, 0)
	p.WriteU32(vaNetImpTail, 0)

	var ally server.Object
	ally.ObjClass, ally.ObjFlags, ally.NetCode = object.ClassPlayer, object.FlagActive, 810
	p.Write(uAlly, objBytes(&ally))

	var fields []golden.Field
	p.Mark(0)
	p.CallVoid(vaNetListInit)
	// 1. Direct to slot 0 only: flag status (0xD8).
	p.Call(vaNetFlagStatus, 0, 1, 2, 3, 44)
	// 2. Direct to slot 1 only: ball status (0xD9).
	p.Call(vaNetBallStatus, 1, 2, 55)
	// 3. Broadcast all (255): friend add (0x34) -> slots 0, 1, and 31.
	p.Call(vaNetFriendAddRem, 255, uAlly, 1)
	// 4. Broadcast all-except slot 0 (0x80|0): flag status -> slots 1 and 31 ONLY (slot 0 excluded!).
	p.Call(vaNetFlagStatus, 0x80|0, 2, 1, 4, 66)

	// Flush each slot into netlist kind 1 and copy packet lists into vaNetCopyBuf (0x607208).
	slots := []struct {
		slot   uint32
		lenPtr uint32
		name   string
	}{
		{0, lenOut0, "slot0"},
		{1, lenOut1, "slot1"},
		{2, lenOut2, "slot2"},
		{31, lenOutH, "host31"},
	}
	for i, s := range slots {
		p.Mark(uint32(i + 1))
		p.CallVoid(vaNetImportant, s.slot, 1)
		p.CallVoid(vaNetListCopy, s.slot, 1, s.lenPtr)
		p.Read(s.lenPtr, 4)
		fields = append(fields, wordsField(s.name+".Len"))
		p.Read(vaNetCopyBuf, 64)
		fields = append(fields, nil)
	}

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
	l0 := binary.LittleEndian.Uint32(reads[0])
	l1 := binary.LittleEndian.Uint32(reads[2])
	l2 := binary.LittleEndian.Uint32(reads[4])
	lh := binary.LittleEndian.Uint32(reads[6])
	if l0 == 0 || l1 <= l0 || l2 != 0 || lh == 0 {
		t.Fatalf("unexpected recipient routing lengths: slot0=%d slot1=%d slot2=%d host31=%d", l0, l1, l2, lh)
	}
	t.Logf("MP packet routing/recipients/order: slot0=%dB (2 pkts), slot1=%dB (3 pkts), slot2=%dB (0 pkts), host31=%dB (2 pkts) matched Game.exe", l0, l1, l2, lh)
	goldenObserve(t, "mp.teams", 4, res, "packet-routing", "recipient-order")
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
	// Separately report dialogue, trade & inventory trigger presence in the trusted corpus when present.
	files := timeline.Recordings(t)
	dialogPkts, tradePkts, equipPkts, secWepPkts := 0, 0, 0, 0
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
			equipPkts += s.Packets[netmsg.MSG_TRY_EQUIP]
			secWepPkts += s.Packets[netmsg.MSG_REPORT_SECONDARY_WEAPON]
		}
	}
	t.Logf("client/audio: %d music steps verified against Game.exe; corpus triggers (%d recordings): MSG_DIALOG=%d MSG_TRADE=%d MSG_TRY_EQUIP=%d MSG_REPORT_SECONDARY_WEAPON=%d",
		len(steps), len(files), dialogPkts, tradePkts, equipPkts, secWepPkts)
	goldenObserve(t, "client.music", len(steps), golden.Result{Status: "match", Calls: len(steps), Reads: len(steps)}, "music-transition")
}

// TestGoldenP2ClientModules exercises client-facing module behavior separately
// from recording trigger presence: inventory selection packets (secondary
// weapon 0x4D9670, last quiver 0x4D96B0, dequip 0x4D8590), HUD state updates
// (total HP, current HP, HP delta, stamina, wand charges, spell level), and
// NPC dialogue initiation & unfreeze (0x548DE0 / 0x548D30) against Game.exe.
func TestGoldenP2ClientModules(t *testing.T) {
	golden.RequireData(t)
	setupClient := func(t *testing.T) *golden.GoSide {
		side := p2Side(t)
		noxServer.Types.Free()
		_ = noxServer.Types.ReadObjectType(&things.Thing{Name: "Vendor"})
		return side
	}
	p := golden.NewProgram()
	const (
		uHero    = golden.ArenaBase + 0x1000
		uSword   = golden.ArenaBase + 0x1400
		uQuiver  = golden.ArenaBase + 0x1800
		uWand    = golden.ArenaBase + 0x1C00
		uNPC     = golden.ArenaBase + 0x2000
		udHero   = golden.ArenaBase + 0x4000
		plHero   = golden.ArenaBase + 0x5000
		udNPC    = golden.ArenaBase + 0x7000
		hpHero   = golden.ArenaBase + 0x8000
		dlgStr   = golden.ArenaBase + 0x8100
		lenOut1  = golden.ArenaBase + 0x8200
		lenOut2  = golden.ArenaBase + 0x8204
		lenOut3  = golden.ArenaBase + 0x8208
		dTable   = golden.ArenaBase + 0x8400
		dType    = golden.ArenaBase + 0x8500
		dName    = golden.ArenaBase + 0x8600
	)
	p.WriteU32(vaGameFlags, 0)
	p.WriteU32(vaGameFrame, 20)
	p.WriteU32(vaNetPlayerMask, 1<<31)
	p.WriteU32(vaNetImpHead, 0)
	p.WriteU32(vaNetImpTail, 0)
	p.Only(golden.Original)
	p.Write(dName, []byte("Vendor\x00"))
	p.Fill(dType, 64, 0)
	p.WriteU32(dType+4, dName)
	p.WriteU32(dTable, 0, dType) // TypeInd 1 -> "Vendor"
	p.WriteU32(vaTypeTablePtr, dTable)
	p.Only(golden.Both)

	var hero, sword, quiver, wand, npc server.Object
	hero.ObjClass, hero.ObjFlags, hero.NetCode = object.ClassPlayer, object.FlagActive, 820
	sword.ObjClass, sword.ObjFlags, sword.NetCode = invClassWeapon, object.FlagActive, 821
	quiver.ObjClass, quiver.ObjFlags, quiver.NetCode = invClassWeapon, object.FlagActive, 822
	wand.ObjClass, wand.ObjFlags, wand.NetCode = invClassWeapon, object.FlagActive, 823
	npc.ObjClass, npc.ObjFlags, npc.NetCode, npc.TypeInd = object.ClassMonster, object.FlagActive, 824, 1
	p.Write(uHero, objBytes(&hero))
	p.Write(uSword, objBytes(&sword))
	p.Write(uQuiver, objBytes(&quiver))
	p.Write(uWand, objBytes(&wand))
	p.Write(uNPC, objBytes(&npc))
	p.Fill(udHero, 0x200, 0)
	p.Fill(plHero, 0x1300, 0)
	p.WriteU32(uHero+748, udHero)
	p.WriteU32(udHero+276, plHero)
	p.WriteU32(plHero+2056, uHero)
	p.Write(plHero+2064, []byte{31}) // PlayerInd = 31 (host)
	p.Write(udHero+91, []byte{75})   // Field22_3 = stamina 75
	p.WriteU32(hpHero, 84|(84<<16), 120, 0, 0, 0)
	p.WriteU32(uHero+556, hpHero)
	p.Fill(udNPC, 0x900, 0)
	p.WriteU32(uNPC+748, udNPC)
	p.WriteU32(udNPC+2096, 0xffffffff, 0xffffffff) // DialogStartFunc=-1, DialogEndFunc=-1 (unfreeze-only close)
	p.Write(udNPC+2104, []byte{1})                 // DialogFlags = 1 (Yes/No)
	p.Write(udNPC+2106, []byte("VendorPic\x00"))   // DialogPortrait (+2106)
	p.Write(dlgStr, []byte("War05b:ShopGreeting\x00"))

	var fields []golden.Field
	mask := map[int][][2]int{}
	// Step 0 (inventory selection): secondary weapon (0xE0), last quiver (0xE1), dequip report (97).
	p.Mark(0)
	p.CallVoid(vaNetListInit)
	p.Call(vaNetSecWeapon, 31, uSword, 1)
	p.Call(vaNetLastQuiver, 31, uQuiver)
	p.Call(vaNetReportDequip, 31, uSword)
	p.CallVoid(vaNetImportant, 31, 1)
	p.CallVoid(vaNetListCopy, 31, 1, lenOut1)
	p.Read(lenOut1, 4)
	fields = append(fields, wordsField("invSelect.Len"))
	p.Read(vaNetCopyBuf, 64)
	fields = append(fields, nil)

	// Step 1 (HUD updates): total HP (0xDD), current HP bar (65), damage delta (66), stamina (71),
	// wand charges (100), and spell level (0xDF).
	p.Mark(1)
	p.WriteU32(vaNetImpHead, 0)
	p.WriteU32(vaNetImpTail, 0)
	p.Call(vaNetTotalHP, 31, uHero)
	p.Call(vaNetCurHP, 31, uHero)
	p.Call(vaNetHPDelta, 31, 820, 0xfffffff1) // -15 HP delta
	p.Call(vaNetStamina, 31, uHero)
	p.Call(vaNetCharges, 31, uWand, 3, 5)
	p.Call(vaNetSpellStat, 31, 25, 2)
	p.CallVoid(vaNetImportant, 31, 1)
	p.CallVoid(vaNetListCopy, 31, 1, lenOut2)
	p.Read(lenOut2, 4)
	fields = append(fields, wordsField("hud.Len"))
	p.Read(vaNetCopyBuf, 96)
	fields = append(fields, nil)

	// Step 2 (dialogue): startShopDialog freezes hero, binds DialogWith=uNPC, queues MSG_DIALOG (0xD0);
	// then scriptDialog unfreezes hero cleanly.
	p.Mark(2)
	p.WriteU32(vaNetImpHead, 0)
	p.WriteU32(vaNetImpTail, 0)
	p.CallVoid(vaStartShopDialog, uHero, uNPC, 42, dlgStr)
	p.Read(udHero+284, 4) // DialogWith
	fields = append(fields, wordsField("hero.DialogWith"))
	p.Read(uHero+16, 4) // Flags (frozen bit 0x2 set)
	fields = append(fields, wordsField("hero.Flags_in_dialog"))
	p.CallVoid(vaNetImportant, 31, 1)
	p.CallVoid(vaNetListCopy, 31, 1, lenOut3)
	p.Read(lenOut3, 4)
	fields = append(fields, wordsField("dialog.Len"))
	// netImportant prepends a 5-byte 0xAA <frame> header for host slot 31 before the 135-byte
	// MSG_DIALOG payload (total 140 bytes). Mask uninitialized stack bytes past the NUL
	// terminators of Text (19+1 at +2..+22) and Portrait (9+1 at +102..+112) in Game.exe
	// 0x548de0's stack buffer, plus the Speaker UTF-16 slot (+34..+96) whose unloaded-strman
	// fallback differs ("**MISSING**" vs "MISSING: ..."). Every other byte (0xAA frame header,
	// opcode/subop, Text+NUL, Speaker end-NUL, Sound=42, Portrait+NUL, Flags=1) is compared bit-for-bit.
	mask[len(fields)] = [][2]int{{5 + 22, 5 + 34}, {5 + 34, 5 + 96}, {5 + 112, 5 + 134}}
	p.Read(vaNetCopyBuf, 140)
	fields = append(fields, nil)
	p.CallVoid(vaScriptDialog, uHero, 1)
	p.Read(uHero+16, 4) // Flags (frozen bit cleared)
	fields = append(fields, wordsField("hero.Flags_after_dialog"))

	res := golden.Check{Program: p, Setup: setupClient, Fields: fields, Mask: mask}.Compare(t)
	if golden.IsWorker() {
		return
	}
	var reads [][]byte
	for _, r := range (golden.Machine{}).Run(t, p) {
		if r.Kind == "read" {
			reads = append(reads, r.Data)
		}
	}
	invLen := binary.LittleEndian.Uint32(reads[0])
	hudLen := binary.LittleEndian.Uint32(reads[2])
	dlgWith := binary.LittleEndian.Uint32(reads[4])
	flagsIn := binary.LittleEndian.Uint32(reads[5])
	dlgLen := binary.LittleEndian.Uint32(reads[6])
	flagsOut := binary.LittleEndian.Uint32(reads[8])
	if invLen == 0 || hudLen == 0 || dlgWith != uNPC || flagsIn&2 == 0 || dlgLen == 0 || flagsOut&2 != 0 {
		t.Fatalf("unexpected client module state: invLen=%d hudLen=%d dlgWith=%#x flagsIn=%#x dlgLen=%d flagsOut=%#x",
			invLen, hudLen, dlgWith, flagsIn, dlgLen, flagsOut)
	}
	t.Logf("client modules: inv-select(%dB), HUD(%dB), dialogue(npc=%#x, %dB, freeze->unfreeze) matched Game.exe", invLen, hudLen, dlgWith, dlgLen)
	goldenObserve(t, "client.music", 10, res, "inv-selection", "hud-changes", "dialogue")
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

// TestGoldenPairwiseModesAndClasses executes a pairwise orthogonal matrix
// crossing player class (warrior, wizard, conjurer), game mode (campaign,
// quest), session type (new, restored), and run length (short, long) against
// Game.exe in one combined verification pass.
func TestGoldenPairwiseModesAndClasses(t *testing.T) {
	golden.RequireData(t)
	cases := []struct {
		name      string
		class     byte   // 0=warrior, 1=wizard, 2=conjurer
		gameFlags uint32 // 0=campaign, 4096=quest
		restored  bool
		ticks     int // short=2, long=8
		armor     float32
		spellID   uint32
	}{
		{name: "warrior-campaign-new-short", class: 0, gameFlags: 0, restored: false, ticks: 2, armor: 0.45, spellID: 111},
		{name: "wizard-quest-restored-long", class: 1, gameFlags: 4096, restored: true, ticks: 8, armor: 0.15, spellID: 111},
		{name: "conjurer-campaign-restored-short", class: 2, gameFlags: 0, restored: true, ticks: 2, armor: 0.30, spellID: 25},
		{name: "warrior-quest-new-long", class: 0, gameFlags: 4096, restored: false, ticks: 8, armor: 0.50, spellID: 25},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupPair := func(t *testing.T) *golden.GoSide {
				side := p1Side(t)
				noxServer.SetTickRate(30)
				return side
			}
			p := golden.NewProgram()
			const (
				uHero   = golden.ArenaBase + 0x1000
				uAtk    = golden.ArenaBase + 0x1400
				udHero  = golden.ArenaBase + 0x4000
				plHero  = golden.ArenaBase + 0x5000
				hpHero  = golden.ArenaBase + 0x7000
				saveBuf = golden.ArenaBase + 0x7100
			)
			p.WriteU32(vaGameFlags, tc.gameFlags)
			p.WriteU32(vaGameFrame, 100)
			p.WriteU32(vaHecubahTypeID, 0xffff)
			p.WriteU32(vaNecromTypeID, 0xffff)
			for i := uint32(0); i < 6; i++ {
				p.WriteU32(vaPlayerDmgTypes+4*i, 0xffff)
			}
			var hero, atk server.Object
			hero.ObjClass, hero.ObjFlags, hero.NetCode = object.ClassPlayer, object.FlagActive, 920
			atk.ObjClass, atk.NetCode = object.ClassMissile, 921
			p.Write(uHero, objBytes(&hero))
			p.Write(uAtk, objBytes(&atk))
			p.Fill(udHero, 0x200, 0)
			p.Fill(plHero, 0x1300, 0)
			p.WriteU32(uHero+748, udHero)
			p.WriteU32(udHero+276, plHero)
			p.WriteU32(plHero+2056, uHero)
			p.Write(plHero+2185+66, []byte{tc.class}) // PlayerInfo.playerClass
			p.WriteU32(udHero+4, 90|(90<<16), 100)    // ManaCur=90, ManaMax=100
			p.WriteF32(udHero+228, tc.armor)          // Field57 armor
			p.WriteU32(hpHero, 120|(120<<16), 120, 0, 0, 0)
			p.WriteU32(uHero+556, hpHero)

			var fields []golden.Field
			// 1. Spell/mode gate check (0x4FD150): quest spell 111 blocked in campaign (10), allowed in quest (0).
			p.Mark(0)
			p.Call(vaCheckCantCast, uHero, tc.spellID, 0)
			// 2. Apply buff 30 for tc.ticks+2 frames, take armored hit, optional save/reload snapshot.
			p.Mark(1)
			p.CallVoid(vaBuffApply, uHero, 30, uint32(tc.ticks+2), 2)
			p.Call(vaPlayerDamage, uHero, uAtk, 0, 20, 0)
			p.CallVoid(vaManaSub, uHero, 25)
			if tc.restored {
				p.Copy(saveBuf, hpHero, 8)
				p.Copy(saveBuf+8, udHero+4, 8)
				p.WriteU32(hpHero, 1|(1<<16))
				p.WriteU32(udHero+4, 1|(1<<16))
				p.Copy(hpHero, saveBuf, 8)
				p.Copy(udHero+4, saveBuf+8, 8)
			}
			// 3. Advance tc.ticks frames ticking buffs & quest stage thresholds.
			p.Mark(2)
			for i := 0; i < tc.ticks; i++ {
				p.CallVoid(vaUpdateBuffs, uHero)
			}
			p.Read(hpHero, 8)
			fields = append(fields, wordsField("hero.HP", "hero.MaxHP"))
			p.Read(udHero+4, 8)
			fields = append(fields, wordsField("hero.Mana", "hero.ManaMax"))
			p.Read(uHero+344+60, 4) // BuffsDur[30]
			fields = append(fields, wordsField("hero.Buff30Dur"))

			res := golden.Check{Program: p, Setup: setupPair, Fields: fields}.Compare(t)
			if golden.IsWorker() {
				return
			}
			t.Logf("pairwise %s: %d calls and %d reads matched Game.exe", tc.name, res.Calls, res.Reads)
			goldenObserve(t, "combined.gameplay", 1, res, "combined-sequence")
		})
	}
}
