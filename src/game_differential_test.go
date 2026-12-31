//go:build !server

package opennox

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet/netxfer"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"
	"github.com/opennox/lobby"
	crypt "github.com/opennox/noxcrypt"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func saveGameGlobals(t *testing.T) {
	t.Helper()
	saveGameloopGlobals(t)
	origUseXWIS := useXWIS
	origHighRes := gameHighRes
	origIsServer := isServer
	origIsServerQuest := isServerQuest
	origServerExec := append([]string{}, serverExec...)
	orig311372 := dword_587000_311372
	orig2516476 := dword_5d4594_2516476
	origMovieCur := movieFilesStackCur
	origMovieStack := movieFilesStack
	origRenderGUI := nox_client_renderGUI_80828
	origDoDmgWalls := doDamageWalls
	origSysOp := consoleWaitSysOpPass
	orig1563064 := dword_5d4594_1563064
	orig1559960 := dword_5d4594_1559960
	origCreateOrJoin := legacy.Get_nox_game_createOrJoin_815048()
	orig2650652 := legacy.Get_dword_5d4594_2650652()
	orig1548524 := legacy.Get_dword_5d4594_1548524()
	orig527988 := legacy.Get_dword_5d4594_527988()
	orig251744 := legacy.Get_dword_5d4594_251744()
	origCurDialog := nox_gui_curDialog_830224
	origTOC := objectTypeCode16ByInd
	origTOCLen := objectTypeCode16ByInd_len

	saveMemmapBytes(t, 0x5D4594, 1556160, 4)
	saveMemmapBytes(t, 0x5D4594, 1556104, 4)
	saveMemmapBytes(t, 0x5D4594, 1548676, 8)
	saveMemmapBytes(t, 0x5D4594, 371380, 58*4)
	saveMemmapBytes(t, 0x5D4594, 371688, 4)
	saveMemmapBytes(t, 0x5D4594, 371700, 4)
	saveMemmapBytes(t, 0x5D4594, 1548484, 4)
	saveMemmapBytes(t, 0x5D4594, 1548708, 8)
	saveMemmapBytes(t, 0x5D4594, 826040, 16)

	t.Cleanup(func() {
		useXWIS = origUseXWIS
		gameHighRes = origHighRes
		isServer = origIsServer
		isServerQuest = origIsServerQuest
		serverExec = origServerExec
		dword_587000_311372 = orig311372
		dword_5d4594_2516476 = orig2516476
		movieFilesStackCur = origMovieCur
		movieFilesStack = origMovieStack
		nox_client_renderGUI_80828 = origRenderGUI
		doDamageWalls = origDoDmgWalls
		consoleWaitSysOpPass = origSysOp
		dword_5d4594_1563064 = orig1563064
		dword_5d4594_1559960 = orig1559960
		legacy.Set_nox_game_createOrJoin_815048(origCreateOrJoin)
		legacy.Set_dword_5d4594_2650652(orig2650652)
		legacy.Set_dword_5d4594_1548524(orig1548524)
		legacy.Set_dword_5d4594_527988(orig527988)
		legacy.Set_dword_5d4594_251744(orig251744)
		legacy.Set_nox_wnd_quitMenu_825760(nil)
		nox_gui_curDialog_830224 = origCurDialog
		objectTypeCode16ByInd = origTOC
		objectTypeCode16ByInd_len = origTOCLen
		if noxClient != nil {
			noxClient.Nox_client_setCursorType(gui.CursorSelect)
		}
	})
}

func TestDifferentialGameCommandsMoviesAndXWIS(t *testing.T) {
	s, c := setupDiffServerClient(t)
	saveGameGlobals(t)
	setupDiffRenderBuf(t, c, 640, 480)
	origPixImg := noxPixBuffer.img
	noxPixBuffer.img = c.r.PixBuffer()
	t.Cleanup(func() { noxPixBuffer.img = origPixImg })
	_ = attachDiffMockSeatWin(t, c, image.Pt(640, 480))
	c.Inp = input.New(c.Log, c.Seat, false, 0)
	c.r.partfx.Init(c.r)
	if renderData2 == nil {
		renderData2, _ = alloc.New(noxrender.RenderData{})
	}
	c.r.SetData(renderData2)

	dataDir := diffMakeTempDataDir(t, nil)
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	_ = s.Strings().ReadFile("nox.str")
	initConsole(s.Strings())
	if err := c.r.Fonts.Load(0); err != nil {
		t.Fatalf("Fonts.Load: %v", err)
	}
	if err := c.r.Bag.ReadVideoBag(); err != nil {
		t.Fatalf("ReadVideoBag: %v", err)
	}
	if err := c.gameResetVideoMode(true, true); err != nil {
		t.Fatalf("gameResetVideoMode: %v", err)
	}
	s.SetTickRate(30)
	s.Walls.Init()
	legacy.Nox_xxx_tileAlloc_410F60_init()
	s.NetList.Init()
	s.spells.Init(s)
	s.abilities.Init(s)
	t.Cleanup(func() {
		s.maybeStopRegister()
		s.spells.Free()
		s.Walls.Free()
		legacy.Nox_xxx_tileFree_410FC0_free()
		s.NetList.Free()
		c.GUI.DestroyAll()
		// Re-create live inventory slider so legacy dword_5d4594_1062508 is never left dangling after GUI.DestroyAll().
		datapath.SetData(dataDir)
		_ = legacy.Nox_xxx_wndCreateInventoryMB_465E00()
		nox_video_bagFree_42F4D0()
		noxCursors.Select = nil
		c.r.Fonts.Free()
		guiCon.root = nil
		guiCon.scrollbox = nil
		guiCon.input = nil
		s.Players.ResetAll()
		s.Objs.FreeObjects()
	})

	// 1. "show game" console command (extra tokens, offline, online, HD, EngineNoRendering).
	con, _ := newDiffConsole(s.Strings())
	ctx := console.AsServer(context.Background())
	showGameCmd := findSubCmd(noxCmdShow, "game")
	if showGameCmd == nil {
		t.Fatal("show game subcommand not found")
	}
	if showGameCmd.Func(ctx, con, []string{"extra"}) {
		t.Fatal("expected show game with extra token to return false")
	}
	noxflags.UnsetGame(noxflags.GameOnline)
	noxflags.SetEngine(noxflags.EngineNoRendering)
	gameHighRes = true
	if !showGameCmd.Func(ctx, con, nil) {
		t.Fatal("show game offline failed")
	}
	noxflags.SetGame(noxflags.GameOnline)
	noxflags.UnsetEngine(noxflags.EngineNoRendering)
	if !showGameCmd.Func(ctx, con, nil) {
		t.Fatal("show game online failed")
	}

	// 2. StateCharSelect registered state callback.
	c.GameAddStateCode(client.StateCharSelect)
	_ = c.GameStateSwitch()
	c.GUI.DestroyAll()

	// 3. Movie helpers, endgame dialogs, sub_578CD0/sub_578C60, rollLogo/Intro/NoxLogo.
	sub_578E00()
	if got := nox_xxx_GetEndgameDialog(); got != "" {
		t.Fatalf("endgame(-1) = %q", got)
	}
	for _, tc := range []struct {
		cls  int
		mask byte
		want string
	}{
		{0, 0, "gmcap14e.wav"},
		{0, 2, "gmcap13e.wav"},
		{0, 6, ""},
		{1, 0, "gmcap17e.wav"},
		{1, 1, "gmcap18e.wav"},
		{1, 5, ""},
		{2, 0, "gmcap16e.wav"},
		{2, 2, "gmcap15e.wav"},
		{2, 3, ""},
	} {
		dword_587000_311372 = tc.cls
		sub_578DE0(tc.mask)
		if got := nox_xxx_GetEndgameDialog(); got != tc.want {
			t.Fatalf("endgame(%d, %d) = %q, want %q", tc.cls, tc.mask, got, tc.want)
		}
	}

	// Push movie files up to stack capacity (2) and beyond.
	movieFilesStackCur = 0
	pushMovieFile("a.vqa")
	pushMovieFile("b.vqa")
	pushMovieFile("c.vqa")
	if movieFilesStackCur != 2 {
		t.Fatalf("movieFilesStackCur = %d, want 2", movieFilesStackCur)
	}
	movieFilesStackCur = 0

	// Movie dir with symlinked window/ (for Briefing.wnd & legal.wnd) and empty movies/ dir.
	movDir := diffMakeTempDataDir(t, map[string]bool{"movies": true, "gamedata.bin": true})
	datapath.SetData(movDir)
	t.Chdir(movDir)
	// Missing movie -> sub_578C60 (ensure Sub_44E560 != nil by initializing briefing window via Sub_44E560).
	_ = legacy.Sub_44E560()
	dword_587000_311372 = 0
	sub_578CD0() // warrior.vqa missing -> sub_578C60
	// Present warrior.vqa -> DrawGeneral(true)
	diffWriteFile(t, filepath.Join(movDir, "movies", "warrior.vqa"), []byte("badvqa"))
	movieFilesStackCur = 0
	sub_578CD0()

	// rollLogo / rollIntro / rollNoxLogo:
	isServer = false
	isServerQuest = false
	// (a) GameFlag26 set -> skips all 3 movies straight to legal screen
	noxflags.SetGame(noxflags.GameFlag26)
	if !nox_game_rollLogoAndStart_4AB1F0() {
		t.Fatal("rollLogo(GameFlag26) returned false")
	}
	// (b) GameFlag26 unset, movies missing -> falls through all 3 to legal screen
	noxflags.UnsetGame(noxflags.GameFlag26)
	sub_578DE0(0)
	if !nox_game_rollLogoAndStart_4AB1F0() {
		t.Fatal("rollLogo(missing) returned false")
	}
	// (c) sub_578DF0()&0x80 != 0 skips intro
	sub_578DE0(0x80)
	nox_game_rollIntroAndStart_4AB170()
	// (d) All 3 movie files present -> hits pushMovieFile + DrawGeneral in all 3 functions!
	for _, nm := range []string{"wwlogo.vqa", "intro.vqa", "noxlogo.vqa"} {
		diffWriteFile(t, filepath.Join(movDir, "movies", nm), []byte("badvqa"))
	}
	sub_578DE0(0)
	movieFilesStackCur = 0
	nox_game_rollLogoAndStart_4AB1F0()
	movieFilesStackCur = 0
	nox_game_rollIntroAndStart_4AB170()
	movieFilesStackCur = 0
	nox_game_rollNoxLogoAndStart_4AB0F0()

	// 4. parseGamedataBinPre & startServer & serverHost:
	// (a) Missing gamedata.bin -> parseGamedata returns 0 -> startServer returns false!
	t.Chdir(movDir)
	datapath.SetData(movDir)
	isServer = true
	isServerQuest = false
	if nox_game_rollLogoAndStart_4AB1F0() {
		t.Fatal("expected startServer false when gamedata.bin missing")
	}
	// (b) Valid nox-data -> startServer succeeds for both normal and quest mode!
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	if err := nox_xxx_loadAllBinFiles_415470(); err != nil {
		t.Fatalf("loadAllBinFiles: %v", err)
	}
	if sub_473670() != 0 {
		nox_client_toggleMap_473610()
	}
	isServer = true
	isServerQuest = false
	if !startServer() {
		t.Fatal("expected startServer(normal) == true")
	}
	isServerQuest = true
	if !startServer() {
		t.Fatal("expected startServer(quest) == true")
	}
	// (c) nox_xxx_serverHost_43B4D0 join branch (createOrJoin == 0)
	legacy.Set_nox_game_createOrJoin_815048(0)
	nox_xxx_serverHost_43B4D0()
	if c.Conn != nil {
		c.Conn.Close()
		c.Conn = nil
	}
	isServer = false
	isServerQuest = false

	// 5. XWIS / Lobby game info & maybeRegisterGameOnline / maybeStopRegister.
	for _, tc := range []struct {
		flag noxflags.GameFlag
		want lobby.GameMode
	}{
		{noxflags.GameModeKOTR, lobby.ModeKOTR},
		{noxflags.GameModeCTF, lobby.ModeCTF},
		{noxflags.GameModeFlagBall, lobby.ModeFlagBall},
		{noxflags.GameModeChat, lobby.ModeChat},
		{noxflags.GameModeArena, lobby.ModeArena},
		{noxflags.GameModeElimination, lobby.ModeElimination},
		{noxflags.GameModeQuest, lobby.ModeQuest},
		{noxflags.GameModeCoop, lobby.ModeCoop},
		{0, lobby.ModeCustom},
	} {
		if got := gameFlagsToMode(tc.flag); got != tc.want {
			t.Fatalf("gameFlagsToMode(%v) = %v, want %v", tc.flag, got, tc.want)
		}
	}
	for _, tc := range []struct {
		acc  lobby.GameAccess
		want xwis.Access
	}{
		{lobby.AccessOpen, xwis.AccessOpen},
		{lobby.AccessClosed, xwis.AccessClosed},
		{lobby.AccessPassword, xwis.AccessPrivate},
		{lobby.GameAccess("other"), xwis.AccessOpen},
	} {
		if got := gameAccessToXWIS(tc.acc); got != tc.want {
			t.Fatalf("gameAccessToXWIS(%v) = %v, want %v", tc.acc, got, tc.want)
		}
	}
	if !xwisIsQuest(&xwis.GameInfo{MapType: xwis.MapTypeQuest}) {
		t.Fatal("expected xwisIsQuest true")
	}
	qInfo := xwisInfoShort{
		Name: "Q", Map: "m", Port: 18590,
		Flags: noxflags.GameModeQuest, Access: lobby.AccessOpen, Level: 3,
		Res: image.Pt(640, 480),
	}
	gi := qInfo.GameInfo()
	if gi.Game.Quest == nil || gi.Game.Quest.Stage != 3 || gi.XWIS.FragLimit != 3 {
		t.Fatalf("unexpected Quest GameInfo: %+v", gi)
	}
	if !qInfo.Equal(&qInfo) {
		t.Fatal("expected Equal true")
	}

	// getGameInfo with Open, Password, Closed + players list.
	sst := getServerSettings()
	origFlags100 := sst.Flags100
	t.Cleanup(func() { sst.Flags100 = origFlags100 })
	pl1, _ := setupDiffPlayerWithUnit(t, s, 0, "Alice", player.Wizard, types.Ptf(10, 10))
	_ = pl1
	sst.Flags100 = server.ServerPrivate
	if got := s.getGameInfo(); got.Access != lobby.AccessPassword || len(got.Players) == 0 {
		t.Fatalf("getGameInfo(Private) = %+v", got)
	}
	sst.Flags100 = server.ServerClosed
	if got := s.getGameInfo(); got.Access != lobby.AccessClosed {
		t.Fatalf("getGameInfo(Closed) = %+v", got)
	}
	sst.Flags100 = 0
	if got := s.getGameInfo(); got.Access != lobby.AccessOpen {
		t.Fatalf("getGameInfo(Open) = %+v", got)
	}

	// maybeRegisterGameOnline: disabled, create, unchanged, update, stop!
	useXWIS = false
	s.maybeRegisterGameOnline()
	useXWIS = true
	noxflags.SetGame(noxflags.GameOnline)
	s.Announce = true
	s.maybeRegisterGameOnline() // creates srvReg.srv
	if s.srvReg.srv == nil {
		t.Fatal("expected srvReg.srv non-nil")
	}
	s.maybeRegisterGameOnline() // equal -> no-op
	sst.Flags100 = server.ServerClosed
	s.maybeRegisterGameOnline() // changed -> Update
	s.maybeStopRegister()
	if s.srvReg.srv != nil {
		t.Fatal("expected srvReg.srv nil after maybeStopRegister")
	}
	s.Announce = false

	// 6. Console exec helpers, execRuleFile, serverCmdLoadMap.
	if execConsoleCmd(context.Background(), "   ") {
		t.Fatal("expected false for blank execConsoleCmd")
	}
	consoleWaitSysOpPass = true
	if !execConsoleCmd(context.Background(), "mypass") || consoleWaitSysOpPass {
		t.Fatal("expected sysop password consumed")
	}
	if execConsoleCmdAuthed(context.Background(), " ") {
		t.Fatal("expected false for blank execConsoleCmdAuthed")
	}
	noxflags.SetGame(noxflags.GameHost)
	noxflags.SetEngine(noxflags.EngineNoRendering)
	_ = execConsoleCmd(context.Background(), "help")
	noxflags.UnsetGame(noxflags.GameHost)
	_ = execConsoleCmd(context.Background(), "help")
	execServerCmd("")
	execServerCmd("help")
	noxflags.UnsetEngine(noxflags.EngineNoRendering)

	if execRuleFile(context.Background(), con, filepath.Join(movDir, "no_such.rul")) {
		t.Fatal("expected false for missing rule file")
	}
	rulPath := filepath.Join(movDir, "test.rul")
	diffWriteFile(t, rulPath, []byte("\n   \nhelp\n"))
	if !execRuleFile(context.Background(), con, rulPath) {
		t.Fatal("expected true for valid rule file")
	}
	serverCmdLoadMap("")
	serverCmdLoadMap("estate")

	// 7. Settings2 helpers, solo/MP flags, chat map, sub_4D2230, sub_413980/4139C0, sub_417160, distance, walls damage.
	_ = nox_client_getChatMap_49FF40()
	s2 := sub_4165D0(1)
	if getCurrentSettings2Ind() != 1 || getCurrentSettings2() != s2 {
		t.Fatal("settings2 ind mismatch")
	}
	setCurrentSettings2Ind(0)
	nox_xxx_gameSetNoMPFlag_4DB230(1)
	if !nox_xxx_gameIsNotMultiplayer_4DB250() {
		t.Fatal("expected gameIsNotMultiplayer true")
	}
	nox_xxx_gameSetSwitchSolo_4DB220(1)
	if !nox_xxx_gameIsSwitchToSolo_4DB240() {
		t.Fatal("expected gameIsSwitchToSolo true")
	}
	nox_xxx_gameSetNoMPFlag_4DB230(0)
	nox_xxx_gameSetSwitchSolo_4DB220(0)

	// sub_4D2230: both 0xC000 and 1024 branches
	saveMemmapBytes(t, 0x5D4594, 3500, 16)
	for i := uintptr(0); i < 16; i++ {
		*memmap.PtrUint8(0x5D4594, 3500+i) = 0
	}
	noxflags.ResetGame()
	noxflags.SetGame(0x4000)
	legacy.Sub_409FB0_settings(0x4000, 0)
	sub_4D2230()
	noxflags.ResetGame()
	noxflags.SetGame(1024)
	legacy.Sub_409FB0_settings(1024, 0)
	sub_4D2230()

	// sub_413980 & sub_4139C0
	sub_413980(0)
	if legacy.Get_dword_5d4594_251744() != 0 {
		t.Fatal("expected 251744 == 0")
	}
	sub_413980(1)
	savedInp := c.Inp
	c.Inp = nil // GetInputSeq() returns 1 when Inp == nil
	orig831260 := legacy.Get_dword_5d4594_831260()
	legacy.Set_dword_5d4594_831260(0)
	legacy.Set_dword_5d4594_251744(1)
	sub_4139C0()
	legacy.Set_dword_5d4594_831260(orig831260)
	c.Inp = savedInp
	if legacy.Get_dword_5d4594_251744() != 0 {
		t.Fatal("expected 251744 cleared by sub_4139C0")
	}

	s.sub_417160()
	u1 := diffNewServerObj(s)
	u2 := diffNewServerObj(s)
	u1.PosVec = types.Ptf(0, 0)
	u2.PosVec = types.Ptf(3, 4)
	if d := nox_xxx_calcDistance_4E6C00(u1, u2); d < 4.9 || d > 5.1 {
		t.Fatalf("calcDistance = %v, want 5", d)
	}
	nox_xxx_gameSetWallsDamage_4E25A0(0)
	if doDamageWalls {
		t.Fatal("expected doDamageWalls false")
	}
	nox_xxx_gameSetWallsDamage_4E25A0(1)

	// 8. sub_41CC00, sub_4464D0, nox_xxx_playerSendMOTD_4DD140 + NetXfer done & abort callbacks!
	s.NetXfer.Reset(32)
	// Empty MOTD -> early return
	*memmap.PtrUint32(0x5D4594, 826044) = 0
	nox_xxx_playerSendMOTD_4DD140(1)
	// Non-empty MOTD -> load from motd.txt via Nox_motd_4463E0(1), then trigger both done and abort via NetXfer.Handle!
	motdDir := t.TempDir()
	diffWriteFile(t, filepath.Join(motdDir, "motd.txt"), []byte("Welcome!"))
	datapath.SetData(motdDir)
	t.Chdir(motdDir)
	legacy.Nox_motd_4463E0(1)
	datapath.SetData(dataDir)
	t.Chdir(dataDir)

	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	conn1 := server.XferConn{Conn: s.NetStr.ConnByPlayerInd(1)}
	nox_xxx_playerSendMOTD_4DD140(1)
	s.NetXfer.Handle(conn1, 0, &netxfer.MsgAccept{RecvID: 1, SendID: 0})
	s.NetXfer.Handle(conn1, 0, &netxfer.MsgAbort{RecvID: 1, Reason: netxfer.ErrClosed})
	nox_xxx_playerSendMOTD_4DD140(1)
	s.NetXfer.Handle(conn1, 0, &netxfer.MsgAccept{RecvID: 2, SendID: 0})
	s.NetXfer.Handle(conn1, 0, &netxfer.MsgDone{RecvID: 2})

	// sub_41CC00: send save to host as non-host client so StartSend runs and we trigger abort and done!
	origClientConn := s.ClientConn
	cliXfer, _ := s.NetStr.NewClient(&netstr.Options{BufferSize: 2048})
	s.ClientConn = func() *netstr.Client { return cliXfer }
	t.Cleanup(func() {
		s.ClientConn = origClientConn
		if cliXfer != nil {
			cliXfer.Close()
		}
	})
	noxflags.UnsetGame(noxflags.GameHost)
	connCli := server.XferConn{Conn: cliXfer.Conn}
	savePath := filepath.Join(t.TempDir(), "plr.dat")
	diffWriteFile(t, savePath, []byte("testdata"))
	sub_41CC00(savePath)
	s.NetXfer.Handle(connCli, 0, &netxfer.MsgAccept{RecvID: 3, SendID: 0})
	s.NetXfer.Handle(connCli, 0, &netxfer.MsgAbort{RecvID: 3, Reason: netxfer.ErrClosed})
	sub_41CC00(savePath)
	s.NetXfer.Handle(connCli, 0, &netxfer.MsgAccept{RecvID: 4, SendID: 0})
	s.NetXfer.Handle(connCli, 0, &netxfer.MsgDone{RecvID: 4})
	noxflags.SetGame(noxflags.GameHost)

	// 9. State anim switch helpers: 43C1E0, 43C220, 43C2F0.
	sub_578E00() // clear endgame class so showMainMenu doesn't play warrior.vqa
	for c.GameGetStateCode() >= 0 {
		c.GamePopState()
	}
	c.nox_game_checkStateSwitch_43C1E0()
	c.nox_game_checkStateOptions_43C220()
	c.nox_game_checkStateMenu_43C2F0()

	wAnim := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	animMain := nox_gui_makeAnimation(wAnim, 0, 0, 0, 0, 0, 0, 1, 1)
	animMain.StateID = client.StateMainMenu
	animMain.Func12Ptr = legacy.Get_nox_game_showMainMenu_4A1C00()
	c.GameAddStateCode(client.StateMainMenu)
	c.nox_game_checkStateOptions_43C220()
	c.nox_game_checkStateMenu_43C2F0()

	animOther := nox_gui_makeAnimation(wAnim, 0, 0, 0, 0, 0, 0, 1, 1)
	animOther.StateID = client.StateCharSelect
	animOther.Func12Ptr = legacy.Get_nox_game_showMainMenu_4A1C00()
	c.GameAddStateCode(client.StateCharSelect)
	c.nox_game_checkStateMenu_43C2F0()
	c.GameAddStateCode(client.StateCharSelect)
	c.nox_game_checkStateSwitch_43C1E0()
	animMain.Free()
	animOther.Free()
	wAnim.Destroy()
}

func TestDifferentialGameTicksDamageAndNetlist(t *testing.T) {
	s, c := setupDiffServerClient(t)
	saveGameGlobals(t)
	setupDiffRenderBuf(t, c, 640, 480)
	origPixImg := noxPixBuffer.img
	noxPixBuffer.img = c.r.PixBuffer()
	t.Cleanup(func() { noxPixBuffer.img = origPixImg })
	_ = attachDiffMockSeatWin(t, c, image.Pt(640, 480))
	c.Inp = input.New(c.Log, c.Seat, false, 0)
	c.r.partfx.Init(c.r)
	if renderData2 == nil {
		renderData2, _ = alloc.New(noxrender.RenderData{})
	}
	c.r.SetData(renderData2)

	dataDir := diffMakeTempDataDir(t, nil)
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	_ = s.Strings().ReadFile("nox.str")
	initConsole(s.Strings())
	if err := c.r.Fonts.Load(0); err != nil {
		t.Fatalf("Fonts.Load: %v", err)
	}
	if err := c.r.Bag.ReadVideoBag(); err != nil {
		t.Fatalf("ReadVideoBag: %v", err)
	}
	if err := c.gameResetVideoMode(true, true); err != nil {
		t.Fatalf("gameResetVideoMode: %v", err)
	}
	s.SetTickRate(30)
	s.Walls.Init()
	legacy.Nox_xxx_tileAlloc_410F60_init()
	s.NetList.Init()
	s.spells.Init(s)
	s.abilities.Init(s)
	if err := nox_xxx_loadAllBinFiles_415470(); err != nil {
		t.Fatalf("loadAllBinFiles: %v", err)
	}
	noxflags.SetGame(noxflags.GameHost)
	if err := s.newSession(); err != nil {
		t.Fatalf("newSession: %v", err)
	}
	s.Nox_xxx_equipArmor_415AB0()
	s.Nox_xxx_equipWeapon_4157C0()
	t.Cleanup(func() {
		s.nox_xxx_servEndSession_4D3200()
		s.nox_xxx_replayStopReadMB_4D3530()
		s.spells.Free()
		s.Walls.Free()
		legacy.Nox_xxx_tileFree_410FC0_free()
		s.NetList.Free()
		c.GUI.DestroyAll()
		// Re-create live inventory slider so legacy dword_5d4594_1062508 is never left dangling after GUI.DestroyAll().
		datapath.SetData(dataDir)
		_ = legacy.Nox_xxx_wndCreateInventoryMB_465E00()
		nox_video_bagFree_42F4D0()
		noxCursors.Select = nil
		c.r.Fonts.Free()
		guiCon.root = nil
		guiCon.scrollbox = nil
		guiCon.input = nil
		s.Players.ResetAll()
	})

	// 1. nox_xxx_gameTick_4D2580_server + A1 + A2 + B + C!
	// (a) dword_2650652 != 0, Sub_416650 != 0, Sub_41E2F0 == 8 -> v2 = true;
	//     EngineReplayRead, EngineLogBand, GameFlag4 -> A1 + A2(v2=true early return)
	legacy.Set_dword_5d4594_2650652(1)
	*memmap.PtrUint32(0x5D4594, 371700) = 1
	legacy.Set_dword_5d4594_527988(8)
	*memmap.PtrUint64(0x5D4594, 1548676) = 0
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient | noxflags.GameFlag4)
	origReplayErr := replay.err
	replay.err = os.ErrClosed
	t.Cleanup(func() { replay.err = origReplayErr })
	noxflags.SetEngine(noxflags.EngineReplayRead | noxflags.EngineLogBand)
	if !s.nox_xxx_gameTick_4D2580_server() {
		t.Fatal("expected gameTick(GameFlag4, v2=true) == true")
	}
	replay.err = origReplayErr
	if memmap.Uint64(0x5D4594, 1548676) == 0 {
		t.Fatal("expected A1 to set 1548676")
	}
	noxflags.UnsetEngine(noxflags.EngineReplayRead | noxflags.EngineLogBand)

	// (b) A2 expired (1548676 = 1, v2 = false):
	//     First with GameModeCoopTeam (early return after dropping items),
	//     then with v7.Field57 != 0, then with v7.Field57 == 0 && Sub_4D0D70() != 0 & matching current map!
	pl, u := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "TickPlr", player.Warrior, types.Ptf(100, 100))
	s.Players.SetHost(pl, u)
	*memmap.PtrUint64(0x5D4594, 1548676) = 1
	noxflags.SetGame(noxflags.GameModeCoopTeam | noxflags.GameFlag4)
	s.nox_xxx_gameTick_4D2580_server_A2(false)

	noxflags.UnsetGame(noxflags.GameModeCoopTeam)
	v7 := getSettings2ByInd(0)
	v7.Field57 = 1
	*memmap.PtrUint64(0x5D4594, 1548676) = 1
	noxflags.SetGame(noxflags.GameFlag4)
	s.nox_xxx_gameTick_4D2580_server_A2(false)
	if v7.Field57 != 0 {
		t.Fatal("expected v7.Field57 cleared")
	}

	// Map cycle branch (Field57 == 0, Sub_4D0D70 != 0, matching first map name -> advances to second!).
	cycDir := diffMakeTempDataDir(t, nil)
	diffWriteFile(t, filepath.Join(cycDir, "mapcycle.txt"), []byte("estate.map\nestate.map\n"))
	datapath.SetData(cycDir)
	t.Chdir(cycDir)
	*memmap.PtrUint32(0x5D4594, 1548484) = 1
	s.nox_xxx_gameSetMapPath_409D70("estate.map")
	*memmap.PtrUint64(0x5D4594, 1548676) = 1
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient | noxflags.GameModeArena | noxflags.GameFlag4)
	s.nox_xxx_gameTick_4D2580_server_A2(false)
	datapath.SetData(dataDir)
	t.Chdir(dataDir)

	// (c) !GameFlag4 && 1548524 == 0: server_B returns false (EnginePause) vs true!
	legacy.Set_dword_5d4594_2650652(0)
	legacy.Set_dword_5d4594_1548524(0)
	noxflags.UnsetGame(noxflags.GameFlag4)
	noxflags.SetEngine(noxflags.EnginePause)
	if !s.nox_xxx_gameTick_4D2580_server() {
		t.Fatal("expected true when server_B returns false")
	}
	noxflags.UnsetEngine(noxflags.EnginePause)
	if !s.nox_xxx_gameTick_4D2580_server() {
		t.Fatal("expected true when server_B returns true")
	}

	// (d) !GameFlag4 && 1548524 != 0: server_C fails on missing map (returns false), then succeeds on estate.map (returns true)!
	s.Teams.Create(1)
	legacy.Set_dword_5d4594_1548524(1)
	noxflags.SetGamePlay(noxflags.GameplayFlag2 | noxflags.GameplayFlag4)
	noxflags.UnsetGame(noxflags.GameFlag15 | noxflags.GameFlag16 | noxflags.GameModeChat)
	s.nox_xxx_gameSetMapPath_409D70("no_such_tick_c.map")
	if s.nox_xxx_gameTick_4D2580_server() {
		t.Fatal("expected false when server_C map load fails")
	}
	s.nox_xxx_gameSetMapPath_409D70("estate.map")
	if !s.nox_xxx_gameTick_4D2580_server() {
		t.Fatal("expected true when server_C succeeds on estate.map")
	}

	// 2. nox_xxx_gameTick_4D2580_server_D:
	// Clear estate.map objects (like InvLight) so saveCoopGame only saves clean state without client drawables.
	s.nox_xxx_mapSwitchLevel_4D12E0(true)
	// (a) pl == nil -> early return
	s.Players.ResetAll()
	s.nox_xxx_gameTick_4D2580_server_D()
	// (b) pl != nil, sub_4DCC10(u) != 1 -> early return
	plD, uD := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "ExitPlr", player.Warrior, types.Ptf(200, 200))
	s.Players.SetHost(plD, uD)
	sub_4DB170(false, nil, 0)
	s.nox_xxx_gameTick_4D2580_server_D()

	// Prepare exit collide object v28.
	exitObj := diffNewServerObj(s)
	cd, freeCD := alloc.New(server.ExitCollideData{})
	defer freeCD()
	cd.Pos = types.Ptf(333, 444)
	copy(cd.MapName[:], "estate.map\x00")
	exitObj.CollideData = unsafe.Pointer(cd)

	// (c) dead == true -> sub_4DCC10 returns 0, early return (Pos unchanged)
	uD.ObjFlags |= object.FlagDead
	sub_4DB170(true, exitObj.CObj(), 0)
	s.nox_xxx_gameTick_4D2580_server_D()
	if uD.PosVec != types.Ptf(200, 200) {
		t.Fatalf("dead exit expected Pos unchanged, got %v", uD.PosVec)
	}

	// (d) dead == false, saveCoopGame fails (bad save dir) with GameClient -> SaveErrorTitle dialog + moves to cd.Pos
	uD.ObjFlags &^= object.FlagDead
	uD.PosVec = types.Ptf(100, 100)
	noxflags.SetGame(noxflags.GameClient)
	origSaveName := saveName1557900
	t.Cleanup(func() { saveName1557900 = origSaveName })
	saveName1557900 = filepath.Join("nonexistent_dir_xyz", "badsave")
	sub_4DB170(true, exitObj.CObj(), 0)
	s.nox_xxx_gameTick_4D2580_server_D()
	sub_44A400()
	if uD.PosVec != cd.Pos {
		t.Fatalf("failed save exit expected Pos=%v, got %v", cd.Pos, uD.PosVec)
	}

	// (e) dead == false, saveCoopGame succeeds, tmp map missing -> logs error + SwitchMap!
	saveDir := diffMakeTempDataDir(t, map[string]bool{"save": true})
	datapath.SetData(saveDir)
	t.Chdir(saveDir)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeCoop | noxflags.GameHost | noxflags.GameClient)
	objectTypeCode16ByInd = make([]uint16, s.Types.Count()+1)
	objectTypeCode16ByInd_len = 0
	plD.PlayerInd = server.HostPlayerIndex
	plD.NetCodeVal = 100
	uD.NetCode = 100
	origCliNC := legacy.ClientPlayerNetCode()
	legacy.ClientSetPlayerNetCode(100)
	t.Cleanup(func() { legacy.ClientSetPlayerNetCode(origCliNC) })
	s.nox_xxx_gameSetMapPath_409D70("curmap.map")
	copy(cd.MapName[:], "nextmap.map\x00")
	saveName1557900 = "exittest"
	sub_4DB170(true, exitObj.CObj(), 0)
	s.nox_xxx_gameTick_4D2580_server_D()

	// (f) dead == false, saveCoopGame succeeds, tmp map EXISTS -> sets switchSolo & noMPFlag!
	diffWriteFile(t, datapath.Save(common.SaveTmp, "nextmap", "nextmap.map"), []byte("dummy"))
	sub_4DB170(true, exitObj.CObj(), 0)
	s.nox_xxx_gameTick_4D2580_server_D()
	if !nox_xxx_gameIsSwitchToSolo_4DB240() || !nox_xxx_gameIsNotMultiplayer_4DB250() {
		t.Fatalf("expected switchSolo & noMPFlag set when tmp map exists (mapSave=%v, savePlr=%v)",
			legacy.Nox_xxx_mapSaveMap_51E010(datapath.Save(common.SaveTmp, "curmap", "curmap.map"), 0),
			savePlayerData(datapath.Save(common.SaveTmp, common.PlayerFile), plD.PlayerIndex()))
	}
	nox_xxx_gameSetSwitchSolo_4DB220(0)
	nox_xxx_gameSetNoMPFlag_4DB230(0)
	datapath.SetData(dataDir)
	t.Chdir(dataDir)

	// 3. Nox_xxx_mapDamageUnitsAround:
	s.Map.Init()
	s.Walls.Reset()
	pos := types.Ptf(500, 500)
	mkIdxObj := func(p types.Pointf) *server.Object {
		o := diffNewServerObj(s)
		o.PosVec = p
		o.NewPos = p
		o.Shape.Kind = server.ShapeKindCircle
		o.Shape.Circle.R = 5
		o.Shape.Circle.R2 = 25
		o.ObjFlags |= object.FlagActive
		s.Map.AddObjectToIndex(o)
		return o
	}
	whoObj := mkIdxObj(types.Ptf(505, 500))
	skipObj := mkIdxObj(types.Ptf(510, 500))
	_ = mkIdxObj(types.Ptf(595, 595))     // inside rect [400..600] but dist > 100!
	_ = mkIdxObj(types.Ptf(500, 560))     // blocked by wall at grid (21, 23)!
	_ = mkIdxObj(types.Ptf(560, 500))     // dist 60 >= r2(40), < rr(100) -> falloff damage!
	// Place a blocking wall between (500,500) and (500,560) at grid (500/23, 530/23) = (21, 23).
	wl := s.Walls.CreateAtGrid(image.Pt(21, 23))
	wl.Flags4 = 0

	// Test r1 < r2 (rr = r2) first, then r1=100, r2=40 with damageWalls=false!
	s.Nox_xxx_mapDamageUnitsAround(pos, 20, 40, 10, object.DamageExplosion, whoObj, skipObj, false)
	s.Nox_xxx_mapDamageUnitsAround(pos, 100, 40, 20, object.DamageExplosion, whoObj, skipObj, false)

	// 4. nox_xxx_netlist_4DEB50: !GameClient, EngineReplayRead, normal with empty & non-empty packets!
	noxflags.UnsetGame(noxflags.GameClient)
	s.nox_xxx_netlist_4DEB50()
	noxflags.SetGame(noxflags.GameClient)
	replay.err = os.ErrClosed
	noxflags.SetEngine(noxflags.EngineReplayRead)
	s.nox_xxx_netlist_4DEB50()
	replay.err = origReplayErr
	noxflags.UnsetEngine(noxflags.EngineReplayRead)
	s.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
	s.NetList.AddToMsgListCli(server.HostPlayerIndex, netlist.Kind0, []byte{})
	s.NetList.AddToMsgListCli(server.HostPlayerIndex, netlist.Kind0, []byte{0x00})
	s.nox_xxx_netlist_4DEB50()

	// 5. sub_460E90 (true & false) & sub_473840.
	setCurPlayer(plD)
	legacy.Nox_xxx_cliPrepareGameplay1_460E60()
	sub_460E90() // Sub_460D40() == true
	sub_460E90() // Sub_460D40() == false
}

func writeMapSectionName(cf *cryptfile.CryptFile, name string) {
	buf := make([]byte, 1+len(name)+1)
	buf[0] = byte(len(name)) + 1
	copy(buf[1:], name)
	cf.Write(buf)
}

func writeEmptyServerMap(t *testing.T, dir, name string) {
	t.Helper()
	mapDir := filepath.Join(dir, "maps", name)
	if err := os.MkdirAll(mapDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mapPath := filepath.Join(mapDir, name+".map")
	if err := cryptfile.OpenGlobal(mapPath, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		t.Fatalf("OpenGlobal %s: %v", mapPath, err)
	}
	cf := cryptfile.Global()
	cf.WriteU32(0xFADEBEEF)
	cf.WriteU32(0)
	cf.WriteU32(0)
	writeMapSectionName(cf, "")
	cryptfile.Close()
}

func TestDifferentialGameSessionAndMapExit(t *testing.T) {
	s, c := setupDiffServerClient(t)
	saveGameGlobals(t)
	setupDiffRenderBuf(t, c, 640, 480)
	origPixImg := noxPixBuffer.img
	noxPixBuffer.img = c.r.PixBuffer()
	t.Cleanup(func() { noxPixBuffer.img = origPixImg })
	_ = attachDiffMockSeatWin(t, c, image.Pt(640, 480))
	c.Inp = input.New(c.Log, c.Seat, false, 0)
	c.r.partfx.Init(c.r)
	if renderData2 == nil {
		renderData2, _ = alloc.New(noxrender.RenderData{})
	}
	c.r.SetData(renderData2)

	dataDir := diffMakeTempDataDir(t, nil)
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	_ = s.Strings().ReadFile("nox.str")
	initConsole(s.Strings())
	if err := c.r.Fonts.Load(0); err != nil {
		t.Fatalf("Fonts.Load: %v", err)
	}
	if err := c.r.Bag.ReadVideoBag(); err != nil {
		t.Fatalf("ReadVideoBag: %v", err)
	}
	if err := c.gameResetVideoMode(true, true); err != nil {
		t.Fatalf("gameResetVideoMode: %v", err)
	}
	s.SetTickRate(30)
	s.Walls.Init()
	legacy.Nox_xxx_tileAlloc_410F60_init()
	s.NetList.Init()
	s.spells.Init(s)
	s.abilities.Init(s)
	if err := nox_xxx_loadAllBinFiles_415470(); err != nil {
		t.Fatalf("loadAllBinFiles: %v", err)
	}
	noxflags.SetGame(noxflags.GameHost)
	if err := s.newSession(); err != nil {
		t.Fatalf("newSession: %v", err)
	}
	s.Nox_xxx_equipArmor_415AB0()
	s.Nox_xxx_equipWeapon_4157C0()
	t.Cleanup(func() {
		s.nox_xxx_servEndSession_4D3200()
		s.spells.Free()
		s.Walls.Free()
		legacy.Nox_xxx_tileFree_410FC0_free()
		s.NetList.Free()
		c.GUI.DestroyAll()
		// Re-create live inventory slider so legacy dword_5d4594_1062508 is never left dangling after GUI.DestroyAll().
		datapath.SetData(dataDir)
		_ = legacy.Nox_xxx_wndCreateInventoryMB_465E00()
		nox_video_bagFree_42F4D0()
		noxCursors.Select = nil
		c.r.Fonts.Free()
		guiCon.root = nil
		guiCon.scrollbox = nil
		guiCon.input = nil
		s.Players.ResetAll()
		c.Conn = nil
	})

	pl, u := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "SessPlr", player.Warrior, types.Ptf(200, 200))
	s.Players.SetHost(pl, u)
	setCurPlayer(pl)

	// 1. initGameSession435CC0 error paths & optional demo window warnings & modes!
	// (a) Empty thing.bin (just 0x00000000 terminator) -> parseThingBinClient succeeds, loadGuides fails -> hits runInitSteps return err!
	emptyThingDir := diffMakeTempDataDir(t, map[string]bool{"thing.bin": true})
	emptyThingPath := filepath.Join(emptyThingDir, "thing.bin")
	if err := cryptfile.OpenGlobal(emptyThingPath, cryptfile.WriteOnly, crypt.ThingBin); err != nil {
		t.Fatalf("OpenGlobal empty thing.bin: %v", err)
	}
	cryptfile.Global().WriteU32(0)
	cryptfile.Close()
	closeThings()
	datapath.SetData(emptyThingDir)
	t.Chdir(emptyThingDir)
	if err := initGameSession435CC0(); err == nil || !strings.Contains(err.Error(), "nox_xxx_loadGuides_427070 failed") {
		t.Fatalf("expected loadGuides error, got %v", err)
	}
	closeThings()
	objectTypeCode16ByInd = nil
	objectTypeCode16ByInd_len = 0
	datapath.SetData(dataDir)
	t.Chdir(dataDir)

	// (a2) Missing required window file (quitmenu.wnd) -> nox_game_guiInit_473680 fails -> initGameSession returns "game gui Init failed"
	badGuiDir := diffMakeTempDataDir(t, map[string]bool{"window": true})
	winSrcAll := filepath.Join(diffDataPath(t), "window")
	winDstBad := filepath.Join(badGuiDir, "window")
	if err := os.MkdirAll(winDstBad, 0o755); err != nil {
		t.Fatal(err)
	}
	if ents, err := os.ReadDir(winSrcAll); err == nil {
		for _, we := range ents {
			if strings.EqualFold(we.Name(), "quitmenu.wnd") {
				continue
			}
			_ = os.Symlink(filepath.Join(winSrcAll, we.Name()), filepath.Join(winDstBad, we.Name()))
		}
	}
	datapath.SetData(badGuiDir)
	t.Chdir(badGuiDir)
	if err := initGameSession435CC0(); err == nil || !strings.Contains(err.Error(), "game gui Init failed") {
		t.Fatalf("expected game gui Init failed, got %v", err)
	}
	sub_435EB0()
	datapath.SetData(dataDir)
	t.Chdir(dataDir)

	// (b) Missing optional demo windows (GuiKick.wnd, GGOver.wnd, SKey.wnd) + nox_client_renderGUI_80828=false + GameModeCoop!
	demoDir := diffMakeTempDataDir(t, map[string]bool{"window": true})
	winSrc := filepath.Join(diffDataPath(t), "window")
	winDst := filepath.Join(demoDir, "window")
	if err := os.MkdirAll(winDst, 0o755); err != nil {
		t.Fatal(err)
	}
	winEntries, _ := os.ReadDir(winSrc)
	for _, we := range winEntries {
		ln := strings.ToLower(we.Name())
		if ln == "guikick.wnd" || ln == "ggover.wnd" || ln == "skey.wnd" {
			continue
		}
		_ = os.Symlink(filepath.Join(winSrc, we.Name()), filepath.Join(winDst, we.Name()))
	}
	datapath.SetData(demoDir)
	t.Chdir(demoDir)
	nox_client_renderGUI_80828 = false
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeCoop)
	if err := initGameSession435CC0(); err != nil {
		t.Fatalf("initGameSession435CC0(demo/coop) err: %v", err)
	}
	sub_435EB0()
	nox_client_renderGUI_80828 = true
	datapath.SetData(dataDir)
	t.Chdir(dataDir)

	// (c) Quest mode as non-host (!GameHost) + isServer=true with serverExec{"", "help"}!
	s.nox_xxx_setQuest_4D6F60(1)
	noxflags.UnsetGame(noxflags.GameHost | noxflags.GameModeCoop)
	cliConn, _ := s.NetStr.NewClient(&netstr.Options{BufferSize: 2048})
	c.Conn = cliConn
	isServer = true
	serverExec = []string{"", "help"}
	setCurPlayer(pl)
	if err := initGameSession435CC0(); err != nil {
		t.Fatalf("initGameSession435CC0(quest/isServer) err: %v", err)
	}
	sub_435EB0()
	cliConn.Close()
	c.Conn = nil
	s.nox_xxx_setQuest_4D6F60(0)
	isServer = false
	// Reload thing.bin after sub_435EB0() freed client/TOC thing tables.
	objectTypeCode16ByInd = nil
	objectTypeCode16ByInd_len = 0
	if err := nox_xxx_loadAllBinFiles_415470(); err != nil {
		t.Fatalf("reload loadAllBinFiles: %v", err)
	}
	objectTypeCode16ByInd = make([]uint16, s.Types.Count()+1)

	// 2. InitialMapLoad with empty map filename -> defaults to "tutorial.map"
	s.nox_xxx_gameSetMapPath_409D70("")
	debugMainloop = true
	_ = s.InitialMapLoad() // tutorial.map may or may not exist, either way line 739 runs!

	// 3. nox_xxx_mapExitAndCheckNext_4D1860_server comprehensive branch coverage!
	// (a) Synthetic map with 0 PlayerStarts -> "cannot find player starting position"
	synDir := diffMakeTempDataDir(t, nil)
	writeEmptyServerMap(t, synDir, "zero_starts")
	datapath.SetData(synDir)
	t.Chdir(synDir)
	s.nox_xxx_gameSetMapPath_409D70("zero_starts.map")
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	if err := s.nox_xxx_mapExitAndCheckNext_4D1860_server(); err == nil || !strings.Contains(err.Error(), "player starting position") {
		t.Fatalf("expected player starting position error, got %v", err)
	}

	// (b) Synthetic CTF map (MapInfo.Flags=8, 1 PlayerStart, 0 Flags) -> "invalid flag starting position(s)"
	writeCustomServerMap(t, s, synDir, "bad_ctf", 8, []string{"PlayerStart"}, nil, "")
	datapath.SetData(synDir)
	t.Chdir(synDir)
	s.nox_xxx_gameSetMapPath_409D70("bad_ctf.map")
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeCTF)
	getCurrentSettings2().Field52 = uint16(noxflags.GameModeCTF)
	if err := s.nox_xxx_mapExitAndCheckNext_4D1860_server(); err == nil || !strings.Contains(err.Error(), "flag starting position") {
		t.Fatalf("expected flag starting position error, got %v (objs=%d, psInd=%d, cached=%d)",
			err, len(s.Objs.AllNonMissiles()), s.Types.ByID("PlayerStart").Ind(), memmap.Uint32(0x5D4594, 1548708))
	}

	// (c) Synthetic FlagBall map (MapInfo.Flags=0x40, 1 PlayerStart, 2 Flags, 0 GameBallStart) -> "invalid ball starting position(s)"
	writeCustomServerMap(t, s, synDir, "bad_fb", 0x40, []string{"PlayerStart", "Flag", "Flag"}, nil, "")
	s.nox_xxx_gameSetMapPath_409D70("bad_fb.map")
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeFlagBall)
	getCurrentSettings2().Field52 = uint16(noxflags.GameModeFlagBall)
	if err := s.nox_xxx_mapExitAndCheckNext_4D1860_server(); err == nil || !strings.Contains(err.Error(), "ball starting position") {
		t.Fatalf("expected ball starting position error, got %v", err)
	}

	// (c2) Real FlagBall map (BankShot.map) -> succeeds & exercises starts.ballN++ and starts.flagN++!
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	s.nox_xxx_gameSetMapPath_409D70("bankshot.map")
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeFlagBall)
	getCurrentSettings2().Field52 = uint16(noxflags.GameModeFlagBall)
	if err := s.nox_xxx_mapExitAndCheckNext_4D1860_server(); err != nil {
		t.Fatalf("FlagBall map bankshot.map err: %v", err)
	}

	// (d) Online + KOTR + GameplayFlag4 + mapSwitchWPName (missing & found) + player lessons reset + Sub_40A180 != 0!
	writeCustomServerMap(t, s, synDir, "kotr_test", 0x10, []string{"PlayerStart"}, nil, "SpawnWP")
	datapath.SetData(synDir)
	t.Chdir(synDir)
	s.nox_xxx_gameSetMapPath_409D70("kotr_test.map")
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient | noxflags.GameOnline | noxflags.GameModeKOTR)
	noxflags.UnsetGamePlay(noxflags.GameplayFlag4)
	getCurrentSettings2().Field52 = uint16(noxflags.GameModeKOTR)
	saveMemmapBytes(t, 0x5D4594, 3500, 16)
	for i := uintptr(0); i < 16; i++ {
		*memmap.PtrUint8(0x5D4594, 3500+i) = 10 // time limit != 0 -> v13 = 1
	}
	getCurrentSettings2().Field57 = 0
	// Ensure 2 non-observer players so Nox_xxx_gamePlayIsAnyPlayers_40A8A0() != 0!
	pl.Field3680 = 0
	pl2, _ := setupDiffPlayerWithUnit(t, s, 1, "SessPlr2", player.Wizard, types.Ptf(220, 200))
	pl2.Field3680 = 0
	s.mapSwitchWPName = "NoSuchWaypointXYZ"
	if err := s.nox_xxx_mapExitAndCheckNext_4D1860_server(); err != nil {
		t.Fatalf("mapExit KOTR/Online err: %v", err)
	}
	// Run with valid waypoint "SpawnWP" AND GameplayFlag4 set so WP move, Teams.ResetYyy(), and Sub_4D2160() execute!
	s.mapSwitchWPName = "SpawnWP"
	noxflags.SetGamePlay(noxflags.GameplayFlag4)
	if err := s.nox_xxx_mapExitAndCheckNext_4D1860_server(); err != nil {
		t.Fatalf("mapExit KOTR/WP/GameplayFlag4 err: %v", err)
	}
	s.Players.ResetInd(1).Active = 0

	// (e) Chat mode with Team + Field_72!
	writeCustomServerMap(t, s, synDir, "chat_test", 0x80000000, []string{"PlayerStart"}, nil, "")
	s.nox_xxx_gameSetMapPath_409D70("chat_test.map")
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeChat)
	getCurrentSettings2().Field52 = uint16(noxflags.GameModeChat)
	s.TeamsReset()
	tm := s.Teams.Create(1)
	noxflags.UnsetGamePlay(noxflags.GameplayFlag2 | noxflags.GameplayFlag4)
	flagObj := s.NewObjectByTypeID("Flag")
	flagObj.PosVec = types.Ptf(300, 300)
	tm.Field_72 = unsafe.Pointer(flagObj)
	u.TeamVal.ID = tm.ID()
	if err := s.nox_xxx_mapExitAndCheckNext_4D1860_server(); err != nil {
		t.Fatalf("mapExit Chat/Team err: %v", err)
	}

	// (f) Quest mode + Doors.Sub_4D72C0() == true!
	writeCustomServerMap(t, s, synDir, "quest_test", 2, []string{"PlayerStart"}, nil, "")
	datapath.SetData(synDir)
	t.Chdir(synDir)
	s.nox_xxx_gameSetMapPath_409D70("quest_test.map")
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeQuest)
	getCurrentSettings2().Field52 = uint16(noxflags.GameModeQuest)
	s.Doors.Sub_4D72B0(true)
	if err := s.nox_xxx_mapExitAndCheckNext_4D1860_server(); err != nil {
		t.Fatalf("mapExit Quest err: %v", err)
	}

	// (g) Coop mode + switchToSolo + player-owned Pixie missile (survives mapSwitchLevel in Coop!) + sub_4DCC00()!
	writeCustomServerMap(t, s, synDir, "coop_test", 1, []string{"PlayerStart"}, nil, "")
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeCoop)
	getCurrentSettings2().Field52 = uint16(noxflags.GameModeCoop)
	nox_xxx_gameSetSwitchSolo_4DB220(1)
	dword_5d4594_1559960 = "coop_test.map"
	dword_5d4594_1563064 = true // sub_4DCC00() == true!

	// Add an owned MonsterNPC, an owned non-unit, and a player-owned Pixie missile in s.Objs.MissileList!
	plCoop, uCoop := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "CoopPlr", player.Warrior, types.Ptf(200, 200))
	s.Players.SetHost(plCoop, uCoop)
	pixieInd := s.Types.IndByID("Pixie")
	uCoop.ObjClass = object.ClassPlayer | object.ClassMissile
	uCoop.TypeInd = uint16(pixieInd)
	if pix := s.NewObjectByTypeID("Pixie"); pix != nil {
		pix.SetOwner(uCoop)
		s.CreateObjectAt(pix, nil, types.Ptf(200, 200))
		s.ObjectsAddPending()
	}
	// Owned MonsterNPC (include 0x100 so Nox_xxx_isUnit_4E5B50 returns 1!)
	npc := diffNewServerObj(s)
	npc.ObjClass = object.ClassMonster
	npc.ObjSubClass = object.SubClass(object.MonsterNPC) | 0x100
	npcUD, freeNpcUD := alloc.New(server.MonsterUpdateData{})
	defer freeNpcUD()
	npc.UpdateData = unsafe.Pointer(npcUD)
	npc.SetOwner(uCoop)
	// Owned non-unit (hits else-if m.Class().Has(1) && Sub_4E5B80(m) != 0)
	nonUnit := diffNewServerObj(s)
	nonUnit.ObjClass = object.ClassFlag
	nonUnit.SetOwner(uCoop)

	if err := s.nox_xxx_mapExitAndCheckNext_4D1860_server(); err != nil {
		t.Fatalf("mapExit Coop/Solo/4DCC00 err: %v", err)
	}
	nox_xxx_gameSetSwitchSolo_4DB220(0)

	// (h) DebugData "spring" & "SentryGlobe" in a synthetic map written with native section writers!
	writeCustomServerMap(t, s, synDir, "dbg_spring_globe", 4, []string{"PlayerStart", "SentryGlobe"}, map[string]string{
		"spring":      "1 2",
		"SentryGlobe": "2 1.5 2.5",
	}, "")
	datapath.SetData(synDir)
	t.Chdir(synDir)
	s.nox_xxx_gameSetMapPath_409D70("dbg_spring_globe.map")
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	getCurrentSettings2().Field52 = uint16(noxflags.GameModeArena)
	if err := s.nox_xxx_mapExitAndCheckNext_4D1860_server(); err != nil {
		t.Fatalf("mapExit dbg_spring_globe err: %v", err)
	}
}

func writeCustomServerMap(t *testing.T, s *Server, dir, name string, mapFlags uint32, objTypes []string, dbg map[string]string, wpName string) {
	t.Helper()
	// Prepare clean objects & debug data in server state, then serialize via native map saver.
	s.nox_xxx_mapSwitchLevel_4D12E0(true)
	if wpName != "" {
		wp := s.WPs.Nox_xxx_waypointNewNotMap_579970(1, types.Ptf(200, 200))
		wp.SetID(wpName)
		s.WPs.Sub_579CA0()
		s.Nox_xxx_waypoint_5799C0()
	}
	origIcons := map[*server.ObjectType]int{}
	for i, typName := range objTypes {
		obj := s.NewObjectByTypeID(typName)
		if obj == nil {
			t.Fatalf("missing object type %q", typName)
		}
		typ := s.Types.ByInd(int(obj.TypeInd))
		if _, seen := origIcons[typ]; !seen {
			origIcons[typ] = typ.Icon
		}
		if typ.Icon == -1 {
			typ.Icon = 0
		}
		s.CreateObjectAt(obj, nil, types.Ptf(200+float32(i)*40, 200))
		obj.Extent = uint32(i + 1)
	}
	defer func() {
		for typ, ic := range origIcons {
			typ.Icon = ic
		}
	}()
	s.ObjectsAddPending()
	s.Map.Debug.Reset()
	for k, v := range dbg {
		s.Map.Debug.Add(k, v)
	}
	// Set MapInfo flags at 0x973F18+3800 so Nox_server_mapRWMapInfo_42A6E0 writes them.
	*memmap.PtrUint32(0x973F18, 3800) = mapFlags

	mapDir := filepath.Join(dir, "maps", name)
	if err := os.MkdirAll(mapDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mapPath := filepath.Join(mapDir, name+".map")
	if err := cryptfile.OpenGlobal(mapPath, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		t.Fatalf("OpenGlobal %s: %v", mapPath, err)
	}
	cf := cryptfile.Global()
	// 0xFADEFACE + Flush() aligns MapInfo data to exactly 32 bytes after header for nox_common_checkMapFile.
	cf.WriteU32(0xFADEFACE)
	off := cf.Flush()
	cf.WriteU32(0) // v5a
	cf.WriteU32(0) // v5b

	writeSect := func(sectName string, fn func(*cryptfile.CryptFile, unsafe.Pointer) error) {
		writeMapSectionName(cf, sectName)
		cf.SectionStart()
		if err := fn(cf, nil); err != nil {
			t.Fatalf("write section %s: %v", sectName, err)
		}
		cf.SectionEnd()
	}
	writeSect("MapInfo", legacy.Nox_server_mapRWMapInfo_42A6E0)
	if wpName != "" {
		writeSect("WayPoints", legacy.Nox_server_mapRWWaypoints_506260)
	}
	writeSect("DebugData", nox_server_mapRWDebugData_5060D0)
	writeSect("ObjectTOC", legacy.Nox_server_mapRWObjectTOC_428B30)
	writeSect("ObjectData", nox_server_mapRWObjectData_504CF0)
	writeMapSectionName(cf, "")
	_ = cf.WriteChecksumAt(int64(off))
	cryptfile.Close()
}
