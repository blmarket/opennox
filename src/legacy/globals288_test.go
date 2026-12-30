package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

type testServer288 struct {
	Server
	rec func(string, ...any)
}

func (ts *testServer288) Sub40A040settings(a1, a2 int) {
	ts.rec("Sub40A040(%d,%d)", a1, a2)
}

func TestSmallLegacyFiles288(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(30)
	platform.RandSeed(288288)
	s.Rand.Logic.Reset(288288)
	newServerObjs(t, s, 16)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	sounds := traceSounds(t, s)

	tg := newTestGUI(t)
	var calls []any
	r201 := &testRender201{calls: &calls, data: new(noxrender.RenderData), bag: &noxrender.RenderSprites{}}
	cl := client.NewClient(nil, nil, s)
	cl.GUI = tg.g
	cl.Objs.Init(16)
	t.Cleanup(cl.Objs.Free)
	lightMem := newCmem(t, 32)
	vpObj, freeVpObj := alloc.New(noxrender.Viewport{})
	defer freeVpObj()
	rc := &testClient283{
		testClient278: &testClient278{
			testClient277: &testClient277{
				testClient275: &testClient275{
					testClient: &testClient{c: cl},
					r:          &testRender275{testRender201: r201},
					sm:         strman.New(),
					light:      unsafe.Slice((*uint32)(lightMem.ptr(0)), 8),
					calls:      &calls,
				},
				ctrl: &testCtrl234{calls: &calls},
			},
			vp: vpObj,
		},
	}

	oldGetClient := GetClient
	oldGetServer := GetServer
	oldGetConsole := GetConsole
	oldSetCutSize := Nox_draw_setCutSize_476700
	oldIsConn := Nox_client_isConnected
	oldTicks := PlatformTicks
	oldGameFlags := noxflags.GetGame()
	oldEngineFlags := noxflags.GetEngine()
	oldConn, old2650652 := ctest288GetQualState()
	oldTok6 := memmap.Uint32(0x587000, 94468+4*6)
	oldTok7 := memmap.Uint32(0x587000, 94468+4*7)
	wRespawn, freeRespawn := alloc.CString16("respawn")
	defer freeRespawn()
	wSysop, freeSysop := alloc.CString16("sysop")
	defer freeSysop()
	*memmap.PtrUint32(0x587000, 94468+4*6) = uint32(uintptr(unsafe.Pointer(wRespawn)))
	*memmap.PtrUint32(0x587000, 94468+4*7) = uint32(uintptr(unsafe.Pointer(wSysop)))

	t.Cleanup(func() {
		*memmap.PtrUint32(0x587000, 94468+4*6) = oldTok6
		*memmap.PtrUint32(0x587000, 94468+4*7) = oldTok7
		GetClient = oldGetClient
		GetServer = oldGetServer
		GetConsole = oldGetConsole
		Nox_draw_setCutSize_476700 = oldSetCutSize
		Nox_client_isConnected = oldIsConn
		PlatformTicks = oldTicks
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngineFlags)
		ctest288SetQualState(oldConn, old2650652)
		ctest288SetConsoleIsServer(0)
		ctest288SetNoxworldState(0, 0, 0, 0, 0)
		ctest288SetNoxworldWindows(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	})

	con := console.New(nil)
	GetConsole = func() *console.Console { return con }
	GetClient = func() Client { return rc }

	h := sha1.New()
	rec := func(format string, args ...any) {
		fmt.Fprintf(h, format+"\n", args...)
	}
	Nox_draw_setCutSize_476700 = func(cutPerc, a2 int) {
		rec("setCutSize(%d,%d)", cutPerc, a2)
	}
	Nox_client_isConnected = func() bool { return false }
	PlatformTicks = func() uint64 { return 50000 }
	baseSrv := GetServer()
	GetServer = func() Server { return &testServer288{Server: baseSrv, rec: rec} }

	mkToks := func(strs ...string) (**uint16, func()) {
		arr, freeArr := alloc.Malloc(uintptr(len(strs)) * unsafe.Sizeof(uintptr(0)))
		ptrs := unsafe.Slice((**uint16)(arr), len(strs))
		var frees []func()
		for i, st := range strs {
			p, f := alloc.CString16(st)
			ptrs[i] = p
			frees = append(frees, f)
		}
		return (**uint16)(arr), func() {
			for _, f := range frees {
				f()
			}
			freeArr()
		}
	}

	// =========================================================================
	// Part A: client__system__parsecmd.c
	// =========================================================================
	noxflags.ResetGame()
	ctest288SetConsoleIsServer(0)

	// 1. cycle, weapons, staffs
	toks, freeToks := mkToks("set", "cycle", "on")
	rec("cycle_2=%d cycle_on=%d", ctest288CmdSetCycle(2, 2, toks), ctest288CmdSetCycle(2, 3, toks))
	freeToks()
	toks, freeToks = mkToks("set", "cycle", "off")
	rec("cycle_off=%d", ctest288CmdSetCycle(2, 3, toks))
	freeToks()
	toks, freeToks = mkToks("set", "cycle", "bad")
	rec("cycle_bad=%d", ctest288CmdSetCycle(2, 3, toks))
	freeToks()

	toks, freeToks = mkToks("set", "weapons", "on")
	rec("weap_on=%d", ctest288CmdSetWeapons(2, 3, toks))
	freeToks()
	toks, freeToks = mkToks("set", "weapons", "off")
	rec("weap_off=%d", ctest288CmdSetWeapons(2, 3, toks))
	freeToks()

	toks, freeToks = mkToks("set", "staffs", "on")
	rec("staff_on=%d", ctest288CmdSetStaffs(2, 3, toks))
	freeToks()
	toks, freeToks = mkToks("set", "staffs", "off")
	rec("staff_off=%d", ctest288CmdSetStaffs(2, 3, toks))
	freeToks()

	// 2. set name
	toks, freeToks = mkToks("set", "name", "My", "Server")
	rec("name_2=%d name_4=%d", ctest288CmdSetName(2, 2, toks), ctest288CmdSetName(2, 4, toks))
	freeToks()

	// 3. set monsters
	toks, freeToks = mkToks("set", "monsters", "on")
	rec("mnstr_on=%d", ctest288CmdSetMnstrs(2, 3, toks))
	freeToks()
	toks, freeToks = mkToks("set", "monsters", "off")
	rec("mnstr_off=%d", ctest288CmdSetMnstrs(2, 3, toks))
	freeToks()

	// 4. set spell
	toks, freeToks = mkToks("set", "spell", "NoSuchSpell", "on")
	noxflags.SetGame(128)
	rec("spell_chat=%d", ctest288CmdSetSpell(2, 4, toks))
	noxflags.ResetGame()
	rec("spell_invalid=%d", ctest288CmdSetSpell(2, 4, toks))
	freeToks()

	// 5. ban, kick, set players, list users
	toks, freeToks = mkToks("ban", "Nobody")
	rec("ban_1=%d ban_2=%d", ctest288CmdBan(1, 1, toks), ctest288CmdBan(1, 2, toks))
	rec("kick_1=%d kick_2=%d", ctest288CmdKick(1, 1, toks), ctest288CmdKick(1, 2, toks))
	freeToks()

	toks, freeToks = mkToks("set", "players", "16")
	rec("plr_2=%d plr_16=%d plr_16b=%d", ctest288CmdSetPlayers(2, 2, toks), ctest288CmdSetPlayers(2, 3, toks), ctest288CmdSetPlayers(2, 3, toks))
	freeToks()
	toks, freeToks = mkToks("set", "players", "2000")
	rec("plr_2000=%d", ctest288CmdSetPlayers(2, 3, toks))
	freeToks()
	toks, freeToks = mkToks("set", "players", "-5")
	rec("plr_neg=%d", ctest288CmdSetPlayers(2, 3, toks))
	freeToks()

	rec("list_users=%d", ctest288CmdListUsers(0, 1, nil))

	// 6. mute / unmute helpers
	wNobody, freeNobody := alloc.CString16("Nobody")
	defer freeNobody()
	rec("57A0F0=%d 57A130=%d 57A080=%d 57A0C0=%d",
		ctest288Sub57A0F0(wNobody), ctest288Sub57A130(wNobody),
		ctest288Sub57A080(wNobody), ctest288Sub57A0C0(wNobody))
	toks, freeToks = mkToks("mute", "Nobody")
	rec("mute=%d unmute=%d", ctest288CmdMute(1, 2, toks), ctest288CmdUnmute(1, 2, toks))
	freeToks()

	// 7. nox_xxx_serverHandleClientConsole_443E90
	rec("hcc_nil=%d", ctest288HandleClientConsole(nil, 0, wNobody))
	plMem := newCmem(t, 4800)
	unitMem := newCmem(t, 1024)
	*(*uint32)(plMem.ptr(2056)) = uint32(uintptr(unitMem.ptr(0))) // playerUnit
	noxflags.ResetGame()
	rec("hcc_3=%d", ctest288HandleClientConsole((*nox_playerInfo)(plMem.ptr(0)), 3, wNobody))
	rec("hcc_5=%d", ctest288HandleClientConsole((*nox_playerInfo)(plMem.ptr(0)), 5, wNobody))
	rec("hcc_def=%d", ctest288HandleClientConsole((*nox_playerInfo)(plMem.ptr(0)), 99, wNobody))
	noxflags.SetGame(1)
	rec("hcc_4=%d", ctest288HandleClientConsole((*nox_playerInfo)(plMem.ptr(0)), 4, wNobody))
	noxflags.SetGame(8)
	rec("hcc_0_f8=%d", ctest288HandleClientConsole((*nox_playerInfo)(plMem.ptr(0)), 0, wNobody))
	noxflags.ResetGame()

	// 8. offonly1, offonly2, motd, list_maps, cheat_level, window, qual, time, lessons, menu_options
	rec("off1_1=%d", ctest288CmdOffonly1(1, 1, nil))
	toks, freeToks = mkToks("a", "b", "NoSuchMode")
	rec("off2_2=%d off2_3=%d", ctest288CmdOffonly2(2, 2, toks), ctest288CmdOffonly2(2, 3, toks))
	freeToks()
	rec("motd_1=%d", ctest288CmdShowMotd(1, 1, nil))
	rec("list_maps=%d", ctest288CmdListMaps(0, 1, nil))
	noxflags.SetGame(0x2000)
	rec("cheat_lvl_f2000=%d", ctest288CmdCheatLevel(2, 2, nil))
	noxflags.ResetGame()
	rec("cheat_lvl_2=%d cheat_lvl_3=%d", ctest288CmdCheatLevel(2, 2, nil), ctest288CmdCheatLevel(2, 3, nil))
	toks, freeToks = mkToks("window", "10")
	rec("win_1=%d win_10=%d", ctest288CmdWindow(1, 1, toks), ctest288CmdWindow(1, 2, toks))
	freeToks()
	toks, freeToks = mkToks("window", "+5")
	rec("win_p5=%d", ctest288CmdWindow(1, 2, toks))
	freeToks()

	ctest288CmdQualModem()
	c1, d1 := ctest288GetQualState()
	ctest288CmdQualIsdn()
	c2, d2 := ctest288GetQualState()
	ctest288CmdQualCable()
	c3, d3 := ctest288GetQualState()
	ctest288CmdQualT1()
	c4, d4 := ctest288GetQualState()
	ctest288CmdQualLan()
	c5, d5 := ctest288GetQualState()
	rec("qual=%d:%d,%d:%d,%d:%d,%d:%d,%d:%d", c1, d1, c2, d2, c3, d3, c4, d4, c5, d5)

	toks, freeToks = mkToks("set", "time", "20")
	rec("time_2=%d time_3=%d", ctest288CmdSetTime(2, 2, toks), ctest288CmdSetTime(2, 3, toks))
	rec("lessons_2=%d lessons_3=%d", ctest288CmdSetLessons(2, 2, toks), ctest288CmdSetLessons(2, 3, toks))
	freeToks()

	noxflags.SetGame(8)
	rec("menu_opt=%d", ctest288CmdMenuOptions())
	noxflags.ResetGame()

	// =========================================================================
	// Part B: client__shell__noxworld.c
	// =========================================================================
	var nwCalls []string
	mkNWWin := func(parent *gui.Window, id uint) *gui.Window {
		w := tg.g.NewWindowRaw(parent, gui.StatusEnabled, 0, 0, 100, 20, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			if raw, ok := ev.(*gui.RawEvent); ok {
				if raw.Event == 16397 && raw.Arg1 != 0 {
					nwCalls = append(nwCalls, fmt.Sprintf("id=%d add=%q col=%d", win.ID(), alloc.GoString16((*uint16)(unsafe.Pointer(raw.Arg1))), int32(raw.Arg2)))
				} else {
					nwCalls = append(nwCalls, fmt.Sprintf("id=%d ev=%d", win.ID(), raw.Event))
				}
			}
			return gui.RawEventResp(1)
		})
		w.SetID(id)
		return w
	}

	wWorld := mkNWWin(nil, 10000)
	w984 := mkNWWin(wWorld, 10020)
	w988 := mkNWWin(wWorld, 10021)
	w992 := mkNWWin(wWorld, 10099)
	w996 := mkNWWin(wWorld, 10011)
	w5000 := mkNWWin(wWorld, 10033)
	w5004 := mkNWWin(wWorld, 10034)
	wGL := mkNWWin(wWorld, 10037)
	wC1 := mkNWWin(wWorld, 10038)
	wC2 := mkNWWin(wWorld, 10039)
	wC3 := mkNWWin(wWorld, 10040)
	wC4 := mkNWWin(wWorld, 10041)
	wC5 := mkNWWin(wWorld, 10042)
	w10043 := mkNWWin(wWorld, 10043)
	w10005 := mkNWWin(wWorld, 10005)
	w10002 := mkNWWin(wWorld, 10002)

	ctest288SetNoxworldWindows(
		(*nox_window)(wWorld.C()), w984.C(), w988.C(), w992.C(), w996.C(), w5000.C(), (*nox_window)(w5004.C()),
		wGL.C(), wC1.C(), wC2.C(), wC3.C(), wC4.C(), wC5.C(),
	)

	// 9. sub_4383A0
	nwCalls = nil
	ctest288SetNoxworldState(0, 0, 0, 0, 0)
	rec("4383A0=%d calls=%d", ctest288Sub4383A0(), len(nwCalls))
	st0, lan0 := ctest288GetNoxworldState()
	rec("4383A0_state=%d lan=%d", st0, lan0)

	// 10. sub_438770
	ctest288SetNoxworldState(8, 0, 0, 0, 0)
	rec("438770_s8=%d", ctest288Sub438770())
	st1, _ := ctest288GetNoxworldState()
	rec("438770_after8=%d", st1)
	// Now state==9 and target is ticks+1000 -> should stay 9
	rec("438770_s9=%d", ctest288Sub438770())
	// State==3 with far-future deadline -> returns 1
	ctest288SetNoxworldState(3, 0, 0, 0, ^uint64(0))
	rec("438770_s3=%d", ctest288Sub438770())
	// Default state
	ctest288SetNoxworldState(99, 0, 0, 0, 0)
	rec("438770_s99=%d", ctest288Sub438770())

	// 11. nox_client_gui_serverInfoBlock_4394D0
	srvMem := newCmem(t, 256)
	*(*uint32)(srvMem.ptr(96)) = 9999   // ping
	*(*uint8)(srvMem.ptr(103)) = 2      // players
	*(*uint8)(srvMem.ptr(104)) = 8      // max_players
	*(*uint16)(srvMem.ptr(109)) = 18590 // port
	alloc.StrCopy(unsafe.Slice((*byte)(srvMem.ptr(111)), 16), "estate")
	alloc.StrCopy(unsafe.Slice((*byte)(srvMem.ptr(120)), 32), "TestSrv")
	*(*uint16)(srvMem.ptr(163)) = 0x5020 // CTF + Quest + Individual ladder
	*(*uint16)(srvMem.ptr(165)) = 3      // stage
	nwCalls = nil
	ctest288ServerInfoBlock((*Nox_gui_server_ent_t)(srvMem.ptr(0)))
	rec("infoBlock1=%d", len(nwCalls))
	for _, c := range nwCalls {
		rec("  %s", c)
	}

	// Second info block: ping=42, Clan ladder (0x8000), no server name (addr fallback)
	*(*uint32)(srvMem.ptr(96)) = 42
	*(*byte)(srvMem.ptr(120)) = 0
	*(*uint16)(srvMem.ptr(163)) = 0x8100 // Arena + Clan
	nwCalls = nil
	ctest288ServerInfoBlock((*Nox_gui_server_ent_t)(srvMem.ptr(0)))
	rec("infoBlock2=%d", len(nwCalls))

	// 12. nox_xxx_windowMultiplayerSub_439E70
	rec("mpSub_17=%d", ctest288WindowMultiplayerSub(0, 0x17, nil, 0))
	nwCalls = nil
	rec("mpSub_16403=%d calls=%d", ctest288WindowMultiplayerSub(0, 16403, nil, 0), len(nwCalls))
	nwCalls = nil
	rec("mpSub_4000=%d calls=%d", ctest288WindowMultiplayerSub(0, 0x4000, w10043.C(), 0), len(nwCalls))
	nwCalls = nil
	rec("mpSub_10005=%d calls=%d", ctest288WindowMultiplayerSub(0, 16391, w10005.C(), 0), len(nwCalls))
	noxflags.SetGame(0x1000000)
	rec("mpSub_10002_blocked=%d", ctest288WindowMultiplayerSub(0, 16391, w10002.C(), 0))
	noxflags.ResetGame()

	// 13. sub_43A810
	polyInit := cvar(ctestvar_dword_5d4594_1305788()).restored(t)
	*(*uint32)(polyInit.ptr(0)) = 1
	*memmap.PtrUint32(0x5D4594, 814900) = 0
	nwCalls = nil
	ctest288SetNoxworldState(0, 0, 0, 1, 0)
	ctest288Sub43A810()
	ctest288SetNoxworldState(0, 0, 0, 0, 0)
	ctest288Sub43A810()
	rec("43A810_calls=%d", len(nwCalls))

	// 14. nox_gui_wol_newServerLine_43B7C0 (LAN mode)
	ctest288SetNoxworldState(0, 1, 0, 0, 0)
	*memmap.PtrUint8(0x5D4594, 815120) = 0
	*(*uint32)(srvMem.ptr(96)) = 55
	*(*uint8)(srvMem.ptr(102)) = 0x30 // private + closed
	*(*uint16)(srvMem.ptr(163)) = 0x1020
	*(*uint16)(srvMem.ptr(165)) = 4
	alloc.StrCopy(unsafe.Slice((*byte)(srvMem.ptr(120)), 32), "LanGame")
	nwCalls = nil
	ctest288NewServerLine((*nox_gui_server_ent_t)(srvMem.ptr(0)))
	rec("lanLine1=%d", len(nwCalls))
	for _, c := range nwCalls {
		rec("  %s", c)
	}

	// Second LAN line: open, ping=9999, non-quest
	*(*uint32)(srvMem.ptr(96)) = 9999
	*(*uint8)(srvMem.ptr(102)) = 0
	*(*uint16)(srvMem.ptr(163)) = 0x100
	nwCalls = nil
	ctest288NewServerLine((*nox_gui_server_ent_t)(srvMem.ptr(0)))
	rec("lanLine2=%d", len(nwCalls))

	rec("sounds=%d", len(sounds.evs))

	got := hex.EncodeToString(h.Sum(nil))
	const want = "cff8257b692be08cf2b1f3a9cba6f79d745cebb6"
	if got != want {
		t.Fatalf("golden hash mismatch: got %s, want %s", got, want)
	}
}
