//go:build !server

package opennox

import (
	"encoding/binary"
	"errors"
	"image"
	"net"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"
	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/serial"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

var diffEmptyAudioTbl [2]uint32

func saveGameloopGlobals(t *testing.T) {
	t.Helper()
	origDebug := debugMainloop
	origGV20 := g_v20
	origConnOK := mainloopConnectResultOK
	origCont := mainloopContinue
	origContMenu := continueMenuOrHost
	origInitSw := initialStateSwitch
	origStopErr := mainloopStopError
	origNoSkip := mainloopNoSkip
	origFrameLim := useFrameLimit
	origHook := mainloopHook
	origConnHostFn := mainloopConnectOrHostFunc
	origResetFn := mainloopResetFunc
	origCleanFn := mainloopCleanupFunc
	origCmainFn := mainloopCmainFunc
	origRecFn := mainloopRecursiveFunc
	origDialTO := connectDialTimeout
	origMapValFn := mapValidateFunc
	origSelSrvFn := getSelectedServerEntry
	origGuiFlag := nox_client_gui_flag_815132
	origClosing := nox_xxx_serverIsClosing_825764
	origNotMP := gameIsNotMultiplayer
	origSolo := gameIsSwitchToSolo
	origPlayState := nox_game_playState_811372
	origVer := getVersionCode()
	origUseMap := noxGetUseMapFrame()
	origDisableMapDraw := legacy.Get_nox_gameDisableMapDraw_5d4594_2650672()
	origGuiConEnabled := guiCon.enabled

	saveDiffFlags(t)
	saveMemmapBytes(t, 0x5D4594, 816400, 4)
	saveMemmapBytes(t, 0x587000, 91840, 4)
	saveMemmapBytes(t, 0x587000, 85724, 4)
	saveMemmapBytes(t, 0x5D4594, 1046544, 4)
	saveMemmapBytes(t, 0x5D4594, 1096672, 4)
	saveMemmapBytes(t, 0x973F18, 3800, 4)

	// Ensure audio name table pointer is safe (Count=0) if an earlier audio test freed audio.bag without clearing Count.
	legacy.Sub_451850(nil, unsafe.Pointer(&diffEmptyAudioTbl))

	t.Cleanup(func() {
		legacy.Sub_451850(nil, unsafe.Pointer(&diffEmptyAudioTbl))
		if noxClient != nil && noxClient.r != nil {
			noxClient.r.FadeReset()
		}
		legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(origDisableMapDraw)
		legacy.Set_nox_wnd_quitMenu_825760(nil)
		guiCon.Enable(origGuiConEnabled)
		debugMainloop = origDebug
		g_v20 = origGV20
		mainloopConnectResultOK = origConnOK
		mainloopContinue = origCont
		continueMenuOrHost = origContMenu
		initialStateSwitch = origInitSw
		mainloopStopError = origStopErr
		mainloopNoSkip = origNoSkip
		useFrameLimit = origFrameLim
		mainloopHook = origHook
		mainloopConnectOrHostFunc = origConnHostFn
		mainloopResetFunc = origResetFn
		mainloopCleanupFunc = origCleanFn
		mainloopCmainFunc = origCmainFn
		mainloopRecursiveFunc = origRecFn
		connectDialTimeout = origDialTO
		mapValidateFunc = origMapValFn
		getSelectedServerEntry = origSelSrvFn
		nox_client_gui_flag_815132 = origGuiFlag
		nox_xxx_serverIsClosing_825764 = origClosing
		gameIsNotMultiplayer = origNotMP
		gameIsSwitchToSolo = origSolo
		nox_game_playState_811372 = origPlayState
		setVersionCode(origVer)
		noxSetUseMapFrame(origUseMap)
	})
}

func TestDifferentialGameloopControlsAndState(t *testing.T) {
	s, c := setupDiffServerClient(t)
	saveGameloopGlobals(t)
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
	nox_client_gui_flag_815132 = 0
	noxflags.SetEngine(noxflags.EnginePause)
	c.Nox_client_setCursorType(gui.CursorSelect)
	origCursorVis := sub_48B3E0(false)
	t.Cleanup(func() { sub_48B3E0(origCursorVis) })

	dataDir := diffMakeTempDataDir(t, nil)
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	if err := s.Strings().ReadFile("nox.str"); err != nil {
		t.Fatalf("ReadFile nox.str: %v", err)
	}
	if err := c.r.Fonts.Load(0); err != nil {
		t.Fatalf("Fonts.Load: %v", err)
	}
	if err := c.r.Bag.ReadVideoBag(); err != nil {
		t.Fatalf("ReadVideoBag: %v", err)
	}
	s.Walls.Init()
	legacy.Nox_xxx_tileAlloc_410F60_init()
	noxflags.SetGame(noxflags.GameClient)
	if err := nox_xxx_loadAllBinFiles_415470(); err != nil {
		t.Fatalf("loadAllBinFiles: %v", err)
	}
	nox_xxx_cursorLoadAll_477710()
	c.Nox_client_setCursorType(gui.CursorSelect)
	t.Cleanup(func() {
		s.Walls.Free()
		legacy.Nox_xxx_tileFree_410FC0_free()
		nox_video_bagFree_42F4D0()
		noxCursors.Select = nil
		c.r.Fonts.Free()
		c.GUI.DestroyAll()
	})

	// 1. Simple setters & flags with debugMainloop=true.
	debugMainloop = true
	nox_xxx_setContinueMenuOrHost_43DDD0(0)
	if continueMenuOrHost {
		t.Fatal("expected continueMenuOrHost == false")
	}
	nox_xxx_setContinueMenuOrHost_43DDD0(1)
	if !continueMenuOrHost {
		t.Fatal("expected continueMenuOrHost == true")
	}
	setEnableFrameLimit(false)
	if useFrameLimit {
		t.Fatal("expected useFrameLimit == false")
	}
	setEnableFrameLimit(true)
	nox_game_exit_xxx_43DE60()
	if mainloopContinue {
		t.Fatal("expected mainloopContinue == false")
	}
	nox_game_exit_xxx2()
	if continueMenuOrHost || mainloopContinue {
		t.Fatal("expected both false after nox_game_exit_xxx2")
	}
	mainloopStopError = false
	mainloopStop()
	if !mainloopStopError {
		t.Fatal("expected mainloopStopError == true")
	}
	mainloopStopError = false

	// 2. caller() valid and out-of-range skip.
	if got := caller(0); !strings.Contains(got, "gameloop_differential_test.go") {
		t.Fatalf("caller(0) = %q", got)
	}
	if got := caller(1000); got != "<unknown>" {
		t.Fatalf("caller(1000) = %q, want <unknown>", got)
	}

	// 3. mainloopFrameLimit branches.
	setEnableFrameLimit(false)
	c.mainloopFrameLimit()

	setEnableFrameLimit(true)
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient | noxflags.GameFlag29)
	noxflags.UnsetEngine(noxflags.EngineNoRendering)
	noxflags.SetEngine(noxflags.EnginePause)
	c.mainloopFrameLimit() // paused -> returns immediately

	noxflags.UnsetEngine(noxflags.EnginePause)
	// dt > 0: frame ahead by 1 frame (~33ms) -> LoopSleep(dt)
	nox_ticks_reset_416D40()
	s.SetFrame(s.Frame() + 1)
	c.mainloopFrameLimit()
	// dt <= 0: frame behind -> returns immediately
	s.SetFrame(0)
	nox_ticks_reset_416D40()
	c.mainloopFrameLimit()

	// Fallback RateWait branch (without GameFlag29)
	noxflags.UnsetGame(noxflags.GameFlag29)
	s.SetRateLimit(1000)
	c.mainloopFrameLimit()

	// 4. mainloopInit & mainloopPre (with and without mainloopHook).
	s.SetTickRate(30)
	s.mainloopInit()
	if got := memmap.Uint32(0x5D4594, 816400); got != s.SecToFrames(60) {
		t.Fatalf("mainloopInit set %d, want %d", got, s.SecToFrames(60))
	}
	hookCalled := false
	mainloopHook = func() { hookCalled = true }
	s.mainloopPre()
	if !hookCalled {
		t.Fatal("expected mainloopHook called")
	}
	mainloopHook = nil
	s.mainloopPre()

	// 5. nox_game_cdMaybeSwitchState_413800.
	initialStateSwitch = true
	c.nox_game_cdMaybeSwitchState_413800() // early return
	initialStateSwitch = false
	for c.GameGetStateCode() >= 0 {
		c.GamePopState()
	}
	gui.RegisterState(9992, "DiffFailState", func() bool { return false })
	c.GameAddStateCode(9992)
	mainloopContinue = true
	continueMenuOrHost = true
	c.nox_game_cdMaybeSwitchState_413800() // state returns false -> nox_game_exit_xxx2()
	if mainloopContinue || continueMenuOrHost {
		t.Fatal("expected exit when GameStateSwitch returns false")
	}

	// 6. nox_xxx_printCentered_445490.
	nox_xxx_printCentered_445490("")
	nox_xxx_printCentered_445490("Centered test message")

	// 7. sub_413960.
	legacy.Set_dword_5d4594_251744(99)
	sub_413960()
	if legacy.Get_dword_5d4594_251744() != 0 {
		t.Fatal("expected dword_5d4594_251744 == 0")
	}

	// 8. nox_client_quit_4460C0: all branches.
	noxflags.UnsetGame(noxflags.GameModeMask | noxflags.GameHost)
	nox_xxx_serverIsClosing_825764 = false
	nox_client_quit_4460C0()
	if !nox_xxx_serverIsClosing_825764 {
		t.Fatal("expected serverIsClosing true")
	}

	noxflags.SetGame(noxflags.GameModeQuest | noxflags.GameHost)
	nox_client_quit_4460C0() // sub_4DCD40

	noxflags.UnsetGame(noxflags.GameHost)
	sub_4460A0(0)
	nox_client_quit_4460C0() // !sub_4460B0 -> Nox_xxx_netSavePlayer_41CE00 + sub_4460A0(1)
	if !sub_4460B0() {
		t.Fatal("expected sub_4460B0() == true")
	}
	nox_client_quit_4460C0() // sub_4460B0 == true -> sub_4460A0(0) + sub_446140
	if sub_4460B0() {
		t.Fatal("expected sub_4460B0() == false")
	}

	// 9. nox_client_showConnError_43D0A0: all 13 switch cases!
	for _, code := range []int{-23, -22, -21, -20, -19, -18, -15, -13, -12, -6, -4, -3, 99} {
		nox_client_showConnError_43D0A0(code)
		sub_44A400()
	}

	// 10. sub_470510, sub_470550, sub_4703F0: initialize rank windows via Nox_xxx_guiDrawRank_46E870.
	if legacy.Nox_xxx_guiDrawRank_46E870() == 0 {
		t.Fatal("Nox_xxx_guiDrawRank_46E870 failed")
	}

	// (a) sub_470510 with 1090120 == 2
	legacy.Set_dword_5d4594_1090120(2)
	sub_470510()
	// (b) sub_470510 with 1090120 == 1 (non-Quest skips 1 -> 2)
	noxflags.UnsetGame(noxflags.GameModeQuest)
	legacy.Set_dword_5d4594_1090120(1)
	sub_470510()
	if legacy.Get_dword_5d4594_1090120() != 2 {
		t.Fatalf("expected non-Quest mode to skip 1->2, got %d", legacy.Get_dword_5d4594_1090120())
	}
	// (c) sub_4703F0 through 3, 4, 5->0
	sub_4703F0() // 2 -> 3
	sub_4703F0() // 3 -> 4
	sub_4703F0() // 4 -> 5 -> 0
	if legacy.Get_dword_5d4594_1090120() != 0 {
		t.Fatalf("expected wrap 5->0, got %d", legacy.Get_dword_5d4594_1090120())
	}
	// (d) Quest mode allows state 1
	noxflags.SetGame(noxflags.GameModeQuest)
	sub_4703F0() // 0 -> 1
	if legacy.Get_dword_5d4594_1090120() != 1 {
		t.Fatalf("expected Quest state 1, got %d", legacy.Get_dword_5d4594_1090120())
	}
	// (e) sub_470550 resets non-zero to 0
	sub_470550()
	if legacy.Get_dword_5d4594_1090120() != 0 {
		t.Fatalf("expected sub_470550 to reset to 0, got %d", legacy.Get_dword_5d4594_1090120())
	}

	// 11. nox_xxx_cliDrawConnectedLoop_43B360 & nox_client_guiXxxDestroy_4A24A0 & sub_4A1BD0.
	origMaxSz := videoGetMaxSize()
	t.Cleanup(func() { videoSetMaxSize(origMaxSz) })
	entry := &serverBrowserEntry{}
	getSelectedServerEntry = func() unsafe.Pointer { return unsafe.Pointer(entry) }

	// (a) Empty Addr + ResFlags >= 0
	entry.ResFlags = 0
	if got := nox_xxx_cliDrawConnectedLoop_43B360(); got != 1 {
		t.Fatalf("cliDrawConnectedLoop = %d, want 1", got)
	}
	if clientGetServerHost() != "localhost" {
		t.Fatalf("expected localhost, got %q", clientGetServerHost())
	}
	// (b) Non-empty Addr + valid ResFlags (<0, ID 1 = 800x600)
	copy(entry.Addr[:], "127.0.0.1\x00")
	entry.ResFlags = int8(-128 | 1) // 0x81 -> id 1
	if got := nox_xxx_cliDrawConnectedLoop_43B360(); got != 1 {
		t.Fatalf("cliDrawConnectedLoop = %d, want 1", got)
	}
	if clientGetServerHost() != "127.0.0.1" {
		t.Fatalf("expected 127.0.0.1, got %q", clientGetServerHost())
	}
	// (c) Invalid ResFlags (<0, ID 0x7F not found)
	entry.ResFlags = -1 // 0xFF -> id 0x7F
	_ = nox_xxx_cliDrawConnectedLoop_43B360()
	if videoGetMaxSize() != noxVideoMax {
		t.Fatalf("expected noxVideoMax for unknown mode ID, got %v", videoGetMaxSize())
	}

	// 12. nox_xxx_mapLoad_40A380 & nox_xxx_gameSetMapPath_409D70.
	s.nox_xxx_gameSetMapPath_409D70("estate.map")
	s.nox_xxx_mapLoad_40A380()
	if !noxflags.HasGame(noxflags.GameHost | noxflags.GameClient) {
		t.Fatal("expected GameHost|GameClient set by mapLoad_40A380")
	}
}

func TestDifferentialGameloopMainloopAndCmain(t *testing.T) {
	s, c := setupDiffServerClient(t)
	saveGameloopGlobals(t)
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
	nox_client_gui_flag_815132 = 0
	noxflags.SetEngine(noxflags.EnginePause)
	c.Nox_client_setCursorType(gui.CursorSelect)
	origCursorVis := sub_48B3E0(false)
	t.Cleanup(func() { sub_48B3E0(origCursorVis) })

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
	s.Walls.Init()
	legacy.Nox_xxx_tileAlloc_410F60_init()
	noxflags.SetGame(noxflags.GameClient)
	if err := nox_xxx_loadAllBinFiles_415470(); err != nil {
		t.Fatalf("loadAllBinFiles: %v", err)
	}
	nox_xxx_cursorLoadAll_477710()
	c.Nox_client_setCursorType(gui.CursorSelect)
	t.Cleanup(func() {
		s.Walls.Free()
		legacy.Nox_xxx_tileFree_410FC0_free()
		nox_video_bagFree_42F4D0()
		noxCursors.Select = nil
		c.r.Fonts.Free()
		c.GUI.DestroyAll()
		c.SetDrawFunc(nil)
		s.SetUpdateFunc(nil)
		s.SetUpdateFunc2(nil)
	})

	debugMainloop = true
	useFrameLimit = false
	initialStateSwitch = true
	s.SetTickRate(30)

	// 1. mainloop_43E290(false): cover all branches in the loop + MAINLOOP_EXIT (!exitPath).
	// (a) Normal iteration -> !srv.Update() -> connectOrHost returns (true, err) -> cmainLoop -> next iter !c.Update() -> connectOrHost returns (true, nil) -> recursive(true) -> next iter stopError -> cleanup + nox_exit(0)!
	step := 0
	cmainCalls := 0
	recCalls := 0
	cleanupCalls := 0
	mainloopCmainFunc = func(*Client) { cmainCalls++ }
	mainloopRecursiveFunc = func(*Client, bool) { recCalls++ }
	mainloopCleanupFunc = func() { cleanupCalls++ }

	s.SetUpdateFunc(func() bool {
		step++
		switch step {
		case 1:
			return true // normal continue
		case 2:
			return false // !c.srv.Update() -> MAINLOOP_EXIT
		default:
			return true
		}
	})
	c.SetDrawFunc(func() bool {
		if step == 3 {
			return false // !c.Update() -> MAINLOOP_EXIT
		}
		if step == 4 {
			mainloopStopError = true // triggers cleanup + nox_exit(0)
		}
		return true
	})
	connCall := 0
	mainloopConnectOrHostFunc = func() (bool, error) {
		connCall++
		if connCall == 1 {
			return true, errors.New("connect failed")
		}
		return true, nil
	}
	func() {
		defer func() {
			r := recover()
			if e, ok := r.(ErrExit); !ok || e != 0 {
				t.Fatalf("expected ErrExit(0), got %#v", r)
			}
		}()
		c.mainloop_43E290(false)
	}()
	if cmainCalls != 1 || recCalls != 1 || cleanupCalls != 1 {
		t.Fatalf("unexpected call counts: cmain=%d rec=%d cleanup=%d", cmainCalls, recCalls, cleanupCalls)
	}

	// (b) mainloop_43E290(true): exitPath with mainloopResetFunc error, then success -> cmainLoop, then break via mainloopContinue=false.
	resetCalls := 0
	cmainCalls = 0
	mainloopResetFunc = func() error {
		resetCalls++
		if resetCalls == 1 {
			return errors.New("reset err")
		}
		return nil
	}
	mainloopCmainFunc = func(*Client) {
		cmainCalls++
		mainloopContinue = false
	}
	s.SetUpdateFunc(func() bool { return false })
	c.mainloop_43E290(true)
	if resetCalls != 2 || cmainCalls != 1 {
		t.Fatalf("exitPath calls: reset=%d cmain=%d", resetCalls, cmainCalls)
	}

	// (c) mainloop_43E290: Downloading() true -> !done continue, then done && err != nil -> exit!
	cliConn, err := s.NetStr.NewClient(&netstr.Options{BufferSize: 2048})
	if err != nil {
		t.Fatal(err)
	}
	defer cliConn.Close()
	c.Conn = cliConn
	dlTick := 0
	dlCh := make(chan error, 1)
	mainloopHook = func() {
		dlTick++
		if dlTick == 1 {
			c.mapsend.setDownloading(true)
			c.mapsend.native = false
			c.mapsend.downloadOK = false
			c.mapsend.done = dlCh
			c.mapsend.cancel = func() {}
		} else if dlTick == 2 {
			// Push an error to dlCh so mapDownloadLoop returns (true, err) -> MAINLOOP_EXIT -> cleanup+exit(0)!
			dlCh <- errors.New("dl failed")
		}
	}
	func() {
		defer func() {
			r := recover()
			if e, ok := r.(ErrExit); !ok || e != 0 {
				t.Fatalf("expected ErrExit(0) on mapDownloadLoop err, got %#v\n%s", r, debug.Stack())
			}
		}()
		c.mainloop_43E290(false)
	}()
	mainloopHook = nil
	c.mapsend.setDownloading(false)
	c.mapsend.done = nil

	// (d) mainloop_43E290: nox_xxx_gameChangeMap_43DEB0 returns ErrMapDownload (downloading=true -> continue),
	//     then returns non-ErrMapDownload error (downloading=false -> MAINLOOP_EXIT)!
	chgStep := 0
	mapValidateFunc = func(name string, crc uint32) int {
		if chgStep == 1 {
			return 0 // invalid -> non-host sets GameFlag21 -> map_download_start -> ErrMapDownload
		}
		return 6 // valid -> mapCliReadAll fails on nonexistent map -> error!
	}
	mainloopHook = func() {
		chgStep++
		if chgStep == 1 {
			noxflags.UnsetGame(noxflags.GameHost)
			noxflags.SetGame(noxflags.GameFlag24)
			s.nox_xxx_gameSetMapPath_409D70("nonexistent_dl.map")
		} else if chgStep == 2 {
			c.mapsend.setDownloading(false)
			noxflags.SetGame(noxflags.GameFlag24)
			noxflags.UnsetGame(noxflags.GameFlag21)
			s.nox_xxx_gameSetMapPath_409D70("nonexistent_err.map")
		}
	}
	func() {
		defer func() {
			r := recover()
			if e, ok := r.(ErrExit); !ok || e != 0 {
				t.Fatalf("expected ErrExit(0) on changeMap err, got %#v\n%s", r, debug.Stack())
			}
		}()
		c.mainloop_43E290(false)
	}()
	mainloopHook = nil
	c.mapsend.setDownloading(false)
	c.Conn = nil
	noxflags.UnsetGame(noxflags.GameFlag21 | noxflags.GameFlag24)
	mapValidateFunc = legacy.Nox_xxx_mapValidateMB_4CF470

	// 2. nox_xxx_cliWaitForJoinData_43BFE0 & its update closure.
	*memmap.PtrUint32(0x587000, 91840) = 1
	if !nox_xxx_cliWaitForJoinData_43BFE0() {
		t.Fatal("expected true when memmap(0x587000,91840)!=0")
	}
	if memmap.Uint32(0x587000, 91840) != 0 || nox_client_gui_flag_815132 != 1 {
		t.Fatal("expected 91840 cleared and gui_flag=1")
	}
	// Invoke the UpdateFunc closure for both gui_flag != 0 (true) and == 0 (ClearScreen, false).
	if !s.Update() {
		t.Fatal("expected Update() == true when gui_flag != 0")
	}
	nox_client_gui_flag_815132 = 0
	if s.Update() {
		t.Fatal("expected Update() == false when gui_flag == 0")
	}

	// State returning false -> waitForJoinData returns false.
	for c.GameGetStateCode() >= 0 {
		c.GamePopState()
	}
	gui.RegisterState(9993, "DiffFailState2", func() bool { return false })
	c.GameAddStateCode(9993)
	if nox_xxx_cliWaitForJoinData_43BFE0() {
		t.Fatal("expected false when GameStateSwitch returns false")
	}

	// Valid state on stack -> GameStateSwitch returns true!
	gui.RegisterState(9991, "DiffTestState", func() bool { return true })
	c.GameAddStateCode(9991)
	if !nox_xxx_cliWaitForJoinData_43BFE0() {
		t.Fatal("expected true with valid state")
	}

	// 3. cmainLoop: waitForJoinData false, and waitForJoinData true with g_v20=true.
	for c.GameGetStateCode() >= 0 {
		c.GamePopState()
	}
	c.GameAddStateCode(9993)
	c.cmainLoop() // returns early because waitForJoinData returns false

	recCalls = 0
	mainloopRecursiveFunc = func(*Client, bool) { recCalls++ }
	g_v20 = true
	*memmap.PtrUint32(0x587000, 91840) = 1
	c.cmainLoop()
	if g_v20 || recCalls != 1 {
		t.Fatalf("cmainLoop: g_v20=%v recCalls=%d", g_v20, recCalls)
	}

	// 4. mainloopMaybeSwitchMapXXX: all branches!
	nox_client_gui_flag_815132 = 1
	mainloopMaybeSwitchMapXXX() // gui_flag != 0 -> early return

	nox_client_gui_flag_815132 = 0
	noxflags.UnsetGame(noxflags.GameOnline)
	mainloopMaybeSwitchMapXXX() // !GameOnline -> early return

	noxflags.SetGame(noxflags.GameOnline)
	noxflags.UnsetGame(noxflags.GameFlag24 | noxflags.GameFlag21)
	// (a) DoSwitchMap != 0 + frame >= 816400
	legacy.Nox_server_gameSettingsUpdated_40A670()
	s.SetFrame(100)
	*memmap.PtrUint32(0x5D4594, 816400) = 50
	mainloopMaybeSwitchMapXXX()
	if memmap.Uint32(0x5D4594, 816400) <= 100 {
		t.Fatal("expected 816400 advanced")
	}
	// (b) DoSwitchMap == 0, Sub_459D60 != 0, Sub_459DA0 != 0 -> calls Sub_4DF020 & Sub_459D50(0)
	legacy.Nox_server_gameUnsetMapLoad_40A690()
	legacy.Sub_445770()
	legacy.Set_nox_wnd_quitMenu_825760(nil)
	legacy.Nox_xxx_guiServerOptionsHide_4597E0(1)
	legacy.Nox_xxx_guiServerOptsLoad_457500()
	*memmap.PtrUint32(0x5D4594, 1046544) = 1
	mainloopMaybeSwitchMapXXX()
	if memmap.Uint32(0x5D4594, 1046544) != 0 {
		t.Fatal("expected Sub_459D50(0) cleared 1046544")
	}
	legacy.Nox_xxx_guiServerOptionsHide_4597E0(1)
}

func TestDifferentialGameloopConnectResetAndMaps(t *testing.T) {
	s, c := setupDiffServerClient(t)
	saveGameloopGlobals(t)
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
	nox_client_gui_flag_815132 = 0
	noxflags.SetEngine(noxflags.EnginePause)
	c.Nox_client_setCursorType(gui.CursorSelect)
	origCursorVis := sub_48B3E0(false)
	t.Cleanup(func() { sub_48B3E0(origCursorVis) })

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
	noxflags.SetGame(noxflags.GameClient)
	if err := nox_xxx_loadAllBinFiles_415470(); err != nil {
		t.Fatalf("loadAllBinFiles: %v", err)
	}
	nox_xxx_cursorLoadAll_477710()
	c.Nox_client_setCursorType(gui.CursorSelect)
	s.SetTickRate(30)
	s.Walls.Init()
	legacy.Nox_xxx_tileAlloc_410F60_init()
	s.NetList.Init()
	s.spells.Init(s)
	s.abilities.Init(s)
	t.Cleanup(func() {
		s.nox_xxx_replayStopSave_4D33B0()
		s.nox_xxx_replayStopReadMB_4D3530()
		s.spells.Free()
		s.Walls.Free()
		legacy.Nox_xxx_tileFree_410FC0_free()
		s.NetList.Free()
		c.GUI.DestroyAll()
		datapath.SetData(dataDir)
		_ = legacy.Nox_xxx_wndCreateInventoryMB_465E00()
		nox_video_bagFree_42F4D0()
		noxCursors.Select = nil
		c.r.Fonts.Free()
		c.Conn = nil
		s.Players.ResetAll()
		s.Objs.FreeObjects()
	})

	debugMainloop = true
	connectDialTimeout = 30 * time.Millisecond

	// 1. Server.MainLoop():
	// (a) newSession error when thing.bin is missing (clear cached noxLoadedThings first).
	closeThings()
	noThingDir0 := diffMakeTempDataDir(t, map[string]bool{"thing.bin": true})
	datapath.SetData(noThingDir0)
	t.Chdir(noThingDir0)
	if err := s.MainLoop(); err == nil {
		t.Fatal("expected MainLoop newSession error when thing.bin is missing")
	}
	datapath.SetData(dataDir)
	t.Chdir(dataDir)

	// (b) MainLoop succeeds and runs 2 ticks then exits when Update returns false!
	s.SetServerPort(18595)
	mlTicks := 0
	mainloopStopError = false
	mainloopHook = func() {
		mlTicks++
		if mlTicks == 1 {
			s.SetUpdateFunc(func() bool { return true })
		} else {
			s.SetUpdateFunc(func() bool { return false })
		}
	}
	if err := s.MainLoop(); err != nil {
		t.Fatalf("MainLoop err: %v", err)
	}
	mainloopHook = nil
	if mlTicks < 2 {
		t.Fatalf("expected >= 2 MainLoop ticks, got %d", mlTicks)
	}
	s.nox_xxx_servEndSession_4D3200()

	// (c) MainLoop InitialMapLoad error (missing so_beach.map in temp dir).
	emptyMapDir := diffMakeTempDataDir(t, map[string]bool{"maps": true})
	t.Chdir(emptyMapDir)
	if err := s.MainLoop(); err == nil {
		t.Fatal("expected MainLoop InitialMapLoad error")
	}
	s.nox_xxx_servEndSession_4D3200()
	t.Chdir(dataDir)

	// 2. CONNECT_SERVER:
	noxflags.UnsetGame(noxflags.GameHost)
	popts := &PlayerOpts{Screen: image.Pt(640, 480), Serial: "TESTSERIAL"}
	// (a) Dial error (invalid port < 1024).
	if err := CONNECT_SERVER("127.0.0.1", 10, popts); err == nil {
		t.Fatal("expected Dial invalid port error")
	}
	// (b) Mock UDP server replying to join packet -> Dial succeeds!
	// If setMapFrame is false, DialWait times out in connectDialTimeout (30ms).
	// If setMapFrame is true, DialWait succeeds and checks version!
	origSleep := s.NetStr.Sleep
	s.NetStr.Sleep = func(time.Duration) { time.Sleep(time.Millisecond) }
	t.Cleanup(func() { s.NetStr.Sleep = origSleep })

	startMockJoinServer := func(t *testing.T, setMapFrame bool, ver NoxVersion) (int, func()) {
		t.Helper()
		pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			var buf [2048]byte
			acked := false
			for {
				_ = pc.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
				n, addr, err := pc.ReadFrom(buf[:])
				if err != nil {
					return
				}
				if n >= 3 && !acked {
					acked = true
					// Reply with MSG_SERVER_ACCEPT so Dial() completes immediately!
					resp := []byte{0, 0, byte(netmsg.MSG_SERVER_ACCEPT), 1, 0, 0, 0, 0}
					_, _ = pc.WriteTo(resp, addr)
					if setMapFrame {
						// Wait briefly so Dial() returns and CONNECT_SERVER resets UseMapFrame to 0, then set it!
						time.Sleep(15 * time.Millisecond)
						setVersionCode(ver)
						noxSetUseMapFrame(1)
					}
					return
				}
			}
		}()
		return pc.LocalAddr().(*net.UDPAddr).Port, func() {
			pc.Close()
			<-done
		}
	}

	// DialWait timeout error (server ACKs Dial, never sets UseMapFrame).
	connectDialTimeout = 30 * time.Millisecond
	portTimeout, stopTimeout := startMockJoinServer(t, false, 0)
	if err := CONNECT_SERVER("127.0.0.1", portTimeout, popts); err == nil {
		t.Fatal("expected DialWait timeout error")
	}
	stopTimeout()
	if c.Conn != nil {
		c.Conn.Close()
		c.Conn = nil
	}

	connectDialTimeout = 500 * time.Millisecond
	portBadVer, stopBadVer := startMockJoinServer(t, true, NoxVersion(0x12345))
	err := CONNECT_SERVER("127.0.0.1", portBadVer, popts)
	stopBadVer()
	if err == nil {
		t.Fatal("expected version mismatch error from CONNECT_SERVER")
	}
	if ce, ok := err.(*netstr.ConnectFailErr); !ok || ce.Code != -20 {
		t.Fatalf("expected ConnectFailErr(-20), got %#v", err)
	}
	if c.Conn != nil {
		c.Conn.Close()
		c.Conn = nil
	}

	portGoodVer, stopGoodVer := startMockJoinServer(t, true, NOX_CLIENT_VERS_CODE)
	err = CONNECT_SERVER("127.0.0.1", portGoodVer, popts)
	stopGoodVer()
	if err != nil {
		t.Fatalf("CONNECT_SERVER good version err: %v", err)
	}
	if gameGetPlayState() != 2 {
		t.Fatalf("expected playState == 2, got %d", gameGetPlayState())
	}
	if c.Conn != nil {
		c.Conn.Close()
		c.Conn = nil
	}

	// 3. CONNECT_RESULT_FAIL: plain error & ConnectFailErr, Host|Client|EngineGameLoopMemdump.
	if err := s.newSession(); err != nil {
		t.Fatalf("newSession before CONNECT_RESULT_FAIL: %v", err)
	}
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	noxflags.SetEngine(noxflags.EngineGameLoopMemdump)
	CONNECT_RESULT_FAIL(errors.New("plain error"))
	sub_44A400()
	noxflags.UnsetGame(noxflags.GameHost)
	tmpConn, _ := s.NetStr.NewClient(&netstr.Options{BufferSize: 2048})
	c.Conn = tmpConn
	CONNECT_RESULT_FAIL(netstr.NewConnectErr(-20, errors.New("ver")))
	sub_44A400()
	c.Conn = nil
	noxflags.UnsetEngine(noxflags.EngineGameLoopMemdump)

	// 4. CONNECT_RESULT_OK:
	// (a) replayStartReadingOrSaving error (corrupt replay file open in read mode)
	badRep := filepath.Join(t.TempDir(), "empty.rep")
	diffWriteFile(t, badRep, []byte{1, 2, 3, 4})
	if err := s.nox_xxx_replayFileOpen_4D34C0(badRep); err == nil {
		// replay header is 4 bytes? If open succeeded, StartReadingOrSaving will fail on EOF!
		if err := CONNECT_RESULT_OK(); err == nil {
			t.Fatal("expected replay error in CONNECT_RESULT_OK")
		}
		s.nox_xxx_replayStopReadMB_4D3530()
	}

	// (b) GameHost with missing map -> servInitialMapLoad fails!
	noxflags.SetGame(noxflags.GameHost)
	noxflags.UnsetGame(noxflags.GameClient | noxflags.GameOnline)
	s.nox_xxx_gameSetMapPath_409D70("nonexistent_connect_ok.map")
	if err := CONNECT_RESULT_OK(); err == nil {
		t.Fatal("expected servInitialMapLoad error in CONNECT_RESULT_OK")
	}

	// (c) !GameHost && !GameClient -> SetUpdateFunc(nil), SetDrawFunc(nil), returns nil!
	noxflags.UnsetGame(noxflags.GameHost | noxflags.GameClient)
	if err := CONNECT_RESULT_OK(); err != nil {
		t.Fatalf("CONNECT_RESULT_OK (!Host,!Client): %v", err)
	}

	// (d) !GameHost && GameClient, mode (800,600) != pixbuf (640,480) -> gameUpdateVideoMode fails when fonts missing!
	noxflags.SetGame(noxflags.GameClient)
	noxflags.UnsetGame(noxflags.GameFlag21)
	c.videoSetGameMode(image.Pt(800, 600))
	noFontDir := diffMakeTempDataDir(t, map[string]bool{"default.fnt": true})
	datapath.SetData(noFontDir)
	t.Chdir(noFontDir)
	if err := CONNECT_RESULT_OK(); err == nil || !strings.Contains(err.Error(), "gameUpdateVideoMode") {
		t.Fatalf("expected gameUpdateVideoMode error, got %v", err)
	}
	// (e) mode (0,0) -> defaults to 640x480, fonts present, missing thing.bin -> initGameSession435CC0 error!
	c.videoSetGameMode(image.Pt(0, 0))
	closeThings()
	noThingDir := diffMakeTempDataDir(t, map[string]bool{"thing.bin": true})
	datapath.SetData(noThingDir)
	t.Chdir(noThingDir)
	if err := CONNECT_RESULT_OK(); err == nil || !strings.Contains(err.Error(), "failed to init game session") {
		t.Fatalf("expected init game session error, got %v", err)
	}
	// Restore video/fonts after previous failed gameUpdateVideoMode.
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	if err := c.gameResetVideoMode(true, true); err != nil {
		t.Fatalf("restore gameResetVideoMode: %v", err)
	}
	// (f) Full success with GameHost|GameClient|GameOnline, EngineGameLoopMemdump, Sub_43AF40 != 0!
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient | noxflags.GameOnline)
	noxflags.SetEngine(noxflags.EngineGameLoopMemdump)
	legacy.Set_nox_game_createOrJoin_815048(1)
	s.nox_xxx_gameSetMapPath_409D70("estate.map")
	if err := s.newSession(); err != nil {
		t.Fatalf("newSession: %v", err)
	}
	hostPl, hostU := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "HostPlr", player.Warrior, types.Ptf(100, 100))
	s.Players.SetHost(hostPl, hostU)
	setCurPlayer(hostPl)
	if err := CONNECT_RESULT_OK(); err != nil {
		t.Fatalf("CONNECT_RESULT_OK full success err: %v", err)
	}
	noxflags.UnsetEngine(noxflags.EngineGameLoopMemdump)

	// 5. sub_435EB0 (GameHost & !GameHost) and mainloopReset (video error & full success).
	sub_435EB0() // GameHost path
	// Re-init minimal client buffers for !GameHost sub_435EB0 + mainloopReset.
	setCurPlayer(hostPl)
	if err := initGameSession435CC0(); err != nil {
		t.Fatalf("initGameSession435CC0: %v", err)
	}
	noxflags.UnsetGame(noxflags.GameHost)
	cliConn, _ := s.NetStr.NewClient(&netstr.Options{BufferSize: 2048})
	c.Conn = cliConn
	sub_435EB0() // !GameHost path
	cliConn.Close()
	c.Conn = nil

	// mainloopReset: video mode error first (missing default.fnt, with menu mode != pixbuf size)
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	noxflags.SetEngine(noxflags.EngineGameLoopMemdump)
	setCurPlayer(hostPl)
	if err := initGameSession435CC0(); err != nil {
		t.Fatalf("initGameSession435CC0: %v", err)
	}
	videoSetMenuMode(image.Pt(800, 600))
	datapath.SetData(noFontDir)
	t.Chdir(noFontDir)
	if err := mainloopReset(); err == nil {
		t.Fatal("expected mainloopReset gameUpdateVideoMode error")
	}
	videoSetMenuMode(image.Pt(640, 480))
	// mainloopReset: full success
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	if err := c.gameResetVideoMode(true, true); err != nil {
		t.Fatalf("restore gameResetVideoMode: %v", err)
	}
	setCurPlayer(hostPl)
	if err := initGameSession435CC0(); err != nil {
		t.Fatalf("initGameSession435CC0: %v", err)
	}
	if err := mainloopReset(); err != nil {
		t.Fatalf("mainloopReset err: %v", err)
	}
	noxflags.UnsetEngine(noxflags.EngineGameLoopMemdump)

	// 6. CONNECT_OR_HOST:
	serial.SetSerial(serial.Generate())
	save := clientCurSave()
	save.Flags |= 0x4
	// (a) Host replay error -> CONNECT_RESULT_FAIL
	if err := s.newSession(); err != nil {
		t.Fatalf("newSession before CONNECT_OR_HOST replay fail: %v", err)
	}
	noxflags.SetGame(noxflags.GameHost)
	badRep2 := filepath.Join(t.TempDir(), "short.rep")
	diffWriteFile(t, badRep2, []byte{1, 2, 3, 4})
	if err := s.nox_xxx_replayFileOpen_4D34C0(badRep2); err == nil {
		if err := CONNECT_OR_HOST(); err == nil {
			t.Fatal("expected CONNECT_OR_HOST replay error")
		}
		s.nox_xxx_replayStopReadMB_4D3530()
		sub_44A400()
	}
	// (b) Non-host CONNECT_SERVER error -> CONNECT_RESULT_FAIL
	noxflags.UnsetGame(noxflags.GameHost)
	clientSetServerHost("")
	if err := CONNECT_OR_HOST(); err == nil {
		t.Fatal("expected CONNECT_OR_HOST connect error")
	}
	sub_44A400()

	// (c) Host CONNECT_OR_HOST success (with CONNECT_RESULT_OK failing on missing map, then succeeding!)
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	if err := s.newSession(); err != nil {
		t.Fatalf("newSession: %v", err)
	}
	s.nox_xxx_gameSetMapPath_409D70("nonexistent_coh.map")
	if err := CONNECT_OR_HOST(); err == nil {
		t.Fatal("expected CONNECT_OR_HOST connect result error")
	}
	s.nox_xxx_gameSetMapPath_409D70("estate.map")
	if err := CONNECT_OR_HOST(); err != nil {
		t.Fatalf("CONNECT_OR_HOST success err: %v", err)
	}
	_ = mainloopReset()

	// 7. mainloopConnectOrHost:
	// (a) mainloopConnectResultOK == true retry path
	mainloopConnectResultOK = true
	noxflags.UnsetGame(noxflags.GameHost | noxflags.GameClient)
	if again, err := mainloopConnectOrHost(); !again || err != nil {
		t.Fatalf("mainloopConnectOrHost retry: again=%v err=%v", again, err)
	}
	mainloopConnectResultOK = false

	// (b) GameHost newSession error (missing thing.bin)
	closeThings()
	datapath.SetData(noThingDir)
	t.Chdir(noThingDir)
	noxflags.SetGame(noxflags.GameHost)
	if again, err := mainloopConnectOrHost(); again || err == nil {
		t.Fatalf("expected newSession fail: again=%v err=%v", again, err)
	}
	datapath.SetData(dataDir)
	t.Chdir(dataDir)

	// (c) MapGen error path (GameHost|GameFlag23 + EngineFlag1, empty data dir)
	mainloopNoSkip = true
	noxflags.SetGame(noxflags.GameHost | noxflags.GameFlag23)
	noxflags.SetEngine(noxflags.EngineFlag1)
	datapath.SetData(t.TempDir())
	if again, err := mainloopConnectOrHost(); again || err != nil {
		t.Fatalf("expected MapGen error to return (false, nil), got (%v, %v)", again, err)
	}
	s.nox_xxx_servEndSession_4D3200()
	// (c2) Non-host clientResetSpriteAndGui resets all players.
	noxflags.UnsetGame(noxflags.GameHost)
	nox_xxx_clientResetSpriteAndGui_4357D0(false)

	// (d) Normal host path (GameFlag23 unset -> skips MapGen and calls CONNECT_OR_HOST)
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	noxflags.SetGame(noxflags.GameHost)
	noxflags.UnsetGame(noxflags.GameClient | noxflags.GameFlag23)
	noxflags.UnsetEngine(noxflags.EngineFlag1)
	s.nox_xxx_gameSetMapPath_409D70("estate.map")
	if again, err := mainloopConnectOrHost(); !again || err != nil {
		t.Fatalf("expected again=true, err=nil, got again=%v err=%v", again, err)
	}
	s.nox_xxx_servEndSession_4D3200()

	// 8. map_download_finish:
	// (a) downloadOK == false -> returns 0
	c.mapsend.downloadOK = false
	noxflags.SetGame(noxflags.GameFlag21 | noxflags.GameFlag24)
	if got := c.map_download_finish(); got != 0 {
		t.Fatalf("map_download_finish(!ok) = %d, want 0", got)
	}
	// (b) downloadOK == true, mode (0,0), read error -> returns 0
	c.mapsend.downloadOK = true
	c.videoSetGameMode(image.Pt(0, 0))
	s.nox_xxx_gameSetMapPath_409D70("nonexistent_dl_fin.map")
	if got := c.map_download_finish(); got != 0 {
		t.Fatalf("map_download_finish(bad map) = %d, want 0", got)
	}
	// (c) downloadOK == true, valid tiny map, Host & non-Host -> returns 1
	guiCon.Init(image.Pt(640, 480))
	t.Cleanup(func() {
		guiCon.root = nil
		guiCon.scrollbox = nil
		guiCon.input = nil
	})
	tinyDir := filepath.Join(t.TempDir(), "maps", "tinymap")
	if err := os.MkdirAll(tinyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	tinyMapPath := filepath.Join(tinyDir, "tinymap.map")
	if err := cryptfile.OpenGlobal(tinyMapPath, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		t.Fatalf("OpenGlobal tiny map: %v", err)
	}
	cf := cryptfile.Global()
	cf.WriteU32(0xFADEBEEF)
	cf.WriteU32(0)
	cf.WriteU32(0)
	cf.WriteString8("ObjectData")
	cf.SectionStart()
	cf.WriteU16(1)
	cf.WriteU16(0)
	cf.SectionEnd()
	cf.WriteString8("")
	cryptfile.Close()
	t.Chdir(filepath.Dir(filepath.Dir(tinyDir)))

	s.nox_xxx_gameSetMapPath_409D70("tinymap.map")
	noxflags.SetGame(noxflags.GameHost | noxflags.GameFlag21 | noxflags.GameFlag24)
	if got := c.map_download_finish(); got != 1 {
		t.Fatalf("map_download_finish(host) = %d, want 1", got)
	}
	noxflags.UnsetGame(noxflags.GameHost)
	noxflags.SetGame(noxflags.GameFlag21)
	cliConn2, _ := s.NetStr.NewClient(&netstr.Options{BufferSize: 2048})
	c.Conn = cliConn2
	if got := c.map_download_finish(); got != 1 {
		t.Fatalf("map_download_finish(client) = %d, want 1", got)
	}

	// 9. nox_xxx_gameChangeMap_43DEB0:
	// (a) gameIsNotMultiplayer=true with '/' in path, valid map -> read fails on nonexistent
	gameIsNotMultiplayer = true
	dword_5d4594_1559960 = "maps/nonexistent_solo.map"
	mapValidateFunc = func(string, uint32) int { return 6 }
	noxflags.SetGame(noxflags.GameFlag24 | noxflags.GameHost)
	if err := nox_xxx_gameChangeMap_43DEB0(); err == nil {
		t.Fatal("expected read map error")
	}

	// (b) Valid map read succeeds as Host & as Client, with memmap(0x973F18, 3800) < 0
	gameIsNotMultiplayer = false
	s.nox_xxx_gameSetMapPath_409D70("tinymap.map")
	*memmap.PtrInt32(0x973F18, 3800) = -1
	noxflags.SetGame(noxflags.GameFlag24 | noxflags.GameHost)
	if err := nox_xxx_gameChangeMap_43DEB0(); err != nil {
		t.Fatalf("changeMap host valid err: %v", err)
	}
	noxflags.UnsetGame(noxflags.GameHost)
	noxflags.SetGame(noxflags.GameFlag24)
	if err := nox_xxx_gameChangeMap_43DEB0(); err != nil {
		t.Fatalf("changeMap client valid err: %v", err)
	}

	// (c) Invalid map as Host -> server ready + fade
	mapValidateFunc = func(string, uint32) int { return 0 }
	noxflags.SetGame(noxflags.GameFlag24 | noxflags.GameHost)
	if err := nox_xxx_gameChangeMap_43DEB0(); err != nil {
		t.Fatalf("changeMap host invalid err: %v", err)
	}

	// (d) Invalid map as Client with v3&1 != 0 && v3&4 == 0 (read-only CRC mismatch dialog!)
	// Click BOTH Yes (confirm) and No (cancel) callbacks!
	mapValidateFunc = func(string, uint32) int { return 1 } // bit 0 set, bit 2 clear
	noxflags.UnsetGame(noxflags.GameHost | noxflags.GameFlag21)
	noxflags.SetGame(noxflags.GameFlag24)
	if err := nox_xxx_gameChangeMap_43DEB0(); err != nil {
		t.Fatalf("changeMap client ro dialog err: %v", err)
	}
	if func_5D4594_830220 != nil {
		func_5D4594_830220()
	}
	// Re-trigger and invoke cancel callback!
	noxflags.UnsetGame(noxflags.GameFlag21)
	noxflags.SetGame(noxflags.GameFlag24)
	if err := nox_xxx_gameChangeMap_43DEB0(); err != nil {
		t.Fatalf("changeMap client ro dialog 2 err: %v", err)
	}
	if func_5d4594_830216 != nil {
		func_5d4594_830216()
	}

	// (e) Invalid map as Client with v3 == 0 -> sets GameFlag21 -> map_download_start -> ErrMapDownload!
	mapValidateFunc = func(string, uint32) int { return 0 }
	noxflags.UnsetGame(noxflags.GameHost | noxflags.GameFlag21)
	noxflags.SetGame(noxflags.GameFlag24)
	if err := nox_xxx_gameChangeMap_43DEB0(); !errors.Is(err, ErrMapDownload) {
		t.Fatalf("expected ErrMapDownload, got %v", err)
	}
	c.mapsend.CloseDialog()
	c.mapsend.setDownloading(false)

	cliConn2.Close()
	c.Conn = nil
	_ = binary.LittleEndian
	_ = player.Warrior
	_ = types.Pointf{}
	_ = alloc.GoString
	_ = netlist.Kind0
	_ = client.StateMovies
	_ = os.ErrNotExist
}
