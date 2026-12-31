package opennox

import (
	"context"
	"image"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/lobby"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialGUIMainMenu(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffGUIRender(t, c, 640, 480)
	setupDiffInput(t, c)

	origMainBg := gui.MainBg
	origWinMenu := winMainMenu
	origTop := winMainMenuAnimTop
	origBot := winMainMenuAnimBottom
	origOptsBack := guiOptsBack
	origGuiFlag := nox_client_gui_flag_815132
	origMovieCur := movieFilesStackCur
	origMovieStack := movieFilesStack
	origAnimState := gui.AnimGlobalState()
	origDiscover := discoverListServersWith
	discoverListServersWith = func(ctx context.Context, log *slog.Logger, conn *net.UDPConn) ([]discover.Server, error) {
		return nil, nil
	}
	t.Cleanup(func() {
		sub_44A400()
		legacy.Nox_client_guiXxx_43A9D0()
		discoverListServersWith = origDiscover
		if winMainMenuAnimTop != nil {
			winMainMenuAnimTop.Free()
		}
		if winMainMenuAnimBottom != nil {
			winMainMenuAnimBottom.Free()
		}
		gui.MainBg = origMainBg
		winMainMenu = origWinMenu
		winMainMenuAnimTop = origTop
		winMainMenuAnimBottom = origBot
		guiOptsBack = origOptsBack
		nox_client_gui_flag_815132 = origGuiFlag
		movieFilesStackCur = origMovieCur
		movieFilesStack = origMovieStack
		gui.SetAnimGlobalState(origAnimState)
		sub4D6F40(false)
		sub_4D6F90(0)
		s.nox_xxx_setQuest_4D6F60(0)
		c.r.FadeReset()
		c.r.Fonts.Free()
	})
	saveMemmapBytes(t, 0x5D4594, 832472, 4)
	saveMemmapBytes(t, 0x5D4594, 1096424, 4)
	saveMemmapBytes(t, 0x5D4594, 1096672, 4)
	saveMemmapBytes(t, 0x587000, 168832, 5*48)

	// sub_4A2490
	if gui.EventRespInt(sub_4A2490(nil, gui.WindowFocus(true))) != 1 {
		t.Fatalf("sub_4A2490(WindowFocus) != 1")
	}
	if sub_4A2490(nil, gui.WindowDestroy{}) != nil {
		t.Fatalf("sub_4A2490(other) != nil")
	}

	// Missing files -> false / 0
	setupDiffDataDir(t, t.TempDir())
	if sub_4A1A60() {
		t.Fatalf("expected sub_4A1A60 false when OptsBack.wnd missing")
	}
	if c.nox_xxx_wndLoadMainBG_4A2210() != 0 {
		t.Fatalf("expected nox_xxx_wndLoadMainBG_4A2210 == 0 when OptsBack.wnd missing")
	}
	if nox_game_showMainMenu_4A1C00() != 0 {
		t.Fatalf("expected nox_game_showMainMenu_4A1C00 == 0 when MainMenu.wnd missing")
	}

	// Real nox-data
	setupDiffDataDir(t, diffDataPath(t))
	_ = strMan.ReadFile(datapath.Data("nox.csf"))
	_ = c.Strings().ReadFile(datapath.Data("nox.csf"))
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts: %v", err)
	}

	if c.nox_xxx_wndLoadMainBG_4A2210() != 1 {
		t.Fatalf("nox_xxx_wndLoadMainBG_4A2210 failed")
	}
	// Also exercise early break when entries[i].Name == nil
	entries := memmap.PtrT[[5]mainBgAnimEntry](0x587000, 168832)
	origEntry4Name := entries[4].Name
	entries[4].Name = nil
	if c.nox_xxx_wndLoadMainBG_4A2210() != 1 {
		t.Fatalf("nox_xxx_wndLoadMainBG_4A2210 with nil entry failed")
	}
	entries[4].Name = origEntry4Name
	sub_4A24C0(1)
	sub_4A24C0(0)

	// Show main menu with GameFlag26 unset
	noxflags.UnsetGame(noxflags.GameFlag26)
	if nox_game_showMainMenu_4A1C00() != 1 {
		t.Fatalf("nox_game_showMainMenu_4A1C00 failed")
	}
	sub_4A2530()
	sub_4A2500()

	// Anim state helpers
	sub_43BE40(int(gui.AnimInDone))
	if sub_43BE30() != int(gui.AnimInDone) {
		t.Fatalf("sub_43BE30 mismatch")
	}
	sub_4A19D0()

	// guiOptsBackProc: hover, default, AnimIn/AnimOut block, ID 151 (ColorSelect & non-ColorSelect),
	// ID 152 (MainMenu -> quit dialog, non-MainMenu + sub4D6F30 + ColorSelect), other ID
	if gui.EventRespInt(guiOptsBackProc(guiOptsBack, &WindowEvent0x4005{Win: guiOptsBack})) != 1 {
		t.Fatalf("guiOptsBackProc 0x4005 != 1")
	}
	if guiOptsBackProc(guiOptsBack, gui.WindowFocus(true)) != nil {
		t.Fatalf("guiOptsBackProc default != nil")
	}
	b151 := guiOptsBack.ChildByID(151)
	b152 := guiOptsBack.ChildByID(152)
	bOther := c.GUI.NewWindowRaw(guiOptsBack, gui.StatusEnabled, 0, 0, 10, 10, nil)
	bOther.SetID(155)

	gui.SetAnimGlobalState(gui.AnimOut)
	sub4D6F40(false)
	if gui.EventRespInt(guiOptsBackProc(guiOptsBack, &WindowEvent0x4007{Win: b151})) != 1 {
		t.Fatalf("expected 1 when blocked by AnimOut")
	}

	gui.SetAnimGlobalState(gui.AnimInDone)
	c.GameAddStateCode(client.StateColorSelect)
	guiOptsBackProc(guiOptsBack, &WindowEvent0x4007{Win: b151})
	c.GameAddStateCode(client.StateMainMenu)
	guiOptsBackProc(guiOptsBack, &WindowEvent0x4007{Win: b152})
	sub_44A400() // close quit dialog
	c.GameAddStateCode(client.StateColorSelect)
	sub4D6F40(true)
	guiOptsBackProc(guiOptsBack, &WindowEvent0x4007{Win: b152})
	sub4D6F40(false)
	guiOptsBackProc(guiOptsBack, &WindowEvent0x4007{Win: bOther})

	// sub_4A18E0 / sub4A18E0: all branches
	legacy.Set_dword_5d4594_831260(1)
	if sub_4A18E0(winMainMenu, 17, int(keybind.KeyEsc), 1) != 1 {
		t.Fatalf("expected 1 when sub_450560() is true")
	}
	legacy.Set_dword_5d4594_831260(0)
	if sub4A18E0(winMainMenu, gui.WindowFocus(true)) != nil {
		t.Fatalf("expected nil for non-keypress")
	}
	if sub4A18E0(winMainMenu, gui.WindowKeyPress{Key: keybind.KeyA, Pressed: true}) != nil {
		t.Fatalf("expected nil for non-Esc key")
	}
	if gui.EventRespInt(sub4A18E0(winMainMenu, gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: false})) != 1 {
		t.Fatalf("expected 1 for Esc key release")
	}
	gui.SetAnimGlobalState(gui.AnimIn)
	sub4D6F40(true)
	if gui.EventRespInt(sub4A18E0(winMainMenu, gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true})) != 1 {
		t.Fatalf("expected 1 for Esc during AnimIn")
	}
	gui.SetAnimGlobalState(gui.AnimInDone)
	// StateMainMenu -> opens quit dialog
	c.GameAddStateCode(client.StateMainMenu)
	sub4A18E0(winMainMenu, gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true})
	// While dialog is open, sub44A4A0()==true -> returns nil
	if sub4A18E0(winMainMenu, gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true}) != nil {
		t.Fatalf("expected nil while dialog is open")
	}
	sub_44A400()
	// StateColorSelect with sub4D6F30()==true (covers sub_4D6F90(2) inside !sub44A4A0())
	c.GameAddStateCode(client.StateColorSelect)
	sub4D6F40(true)
	sub4A18E0(winMainMenu, gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true})
	sub4D6F40(false)
	// StateServerList (needs noxworld loaded and PleaseWait dialog dismissed so !sub44A4A0() runs sub_4373A0)
	if legacy.Get_nox_game_showGameSel_4379F0().Func()() != 0 {
		sub_44A400()
		c.GameAddStateCode(client.StateServerList)
		sub4D6F40(true)
		sub4A18E0(winMainMenu, gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true})
		sub4D6F40(false)
	}

	// nox_xxx_windowMainMenuProc_4A1DC0:
	// Hover, default, blocked when anim != AnimInDone
	if gui.EventRespInt(nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4005{Win: winMainMenu})) != 1 {
		t.Fatalf("menu proc 0x4005 != 1")
	}
	if nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, gui.WindowFocus(true)) != nil {
		t.Fatalf("menu proc default != nil")
	}
	winMainMenuAnimTop.SetState(gui.AnimIn)
	noxflags.UnsetGame(noxflags.GameFlag26)
	b111 := winMainMenu.ChildByID(111)
	b112 := winMainMenu.ChildByID(112)
	b121 := winMainMenu.ChildByID(121)
	b122 := winMainMenu.ChildByID(122)
	b131 := winMainMenu.ChildByID(131)
	if gui.EventRespInt(nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: b111})) != 1 {
		t.Fatalf("menu proc blocked by AnimIn != 1")
	}
	winMainMenuAnimTop.SetState(gui.AnimInDone)

	// Default button ID
	bDef := c.GUI.NewWindowRaw(winMainMenu, gui.StatusEnabled, 0, 0, 10, 10, nil)
	bDef.SetID(199)
	nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: bDef})

	// ID 122 (Briefing) with real data (Sub_44E560() != nil)
	nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: b122})

	// sub_44E320 branches:
	// 1. dword_831220 == 255 and nox_client_gui_flag_815132 == 1 -> restores menu + schedules FadeOutScreen
	nox_client_gui_flag_815132 = 1
	sub_44E320()
	// Drive FadeOutScreen callback to completion
	for i := 0; i < 40; i++ {
		c.r.DrawFade(true)
	}
	// 2. dword_831220 != 255 and memmap & 0x5 != 0 -> locks briefing and returns early
	legacy.Sub_44E560()
	legacy.Nox_client_lockScreenBriefing_450160(254, 1, 0)
	*memmap.PtrUint32(0x5D4594, 832472) = 1
	sub_44E320()
	*memmap.PtrUint32(0x5D4594, 832472) = 0

	// ID 111 (Solo), 112 (MP), 131 (Solo Quest) with real nox-data (gamedata.bin + solo maps)
	// Ensure minimap closed so sub_473670() == 0 branch runs for 112 & 131
	*memmap.PtrUint32(0x5D4594, 1096424) = 0
	*memmap.PtrUint32(0x5D4594, 1096672) = 0
	winMainMenuAnimTop.SetState(gui.AnimInDone)
	nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: b112})

	*memmap.PtrUint32(0x5D4594, 1096424) = 0
	winMainMenuAnimTop.SetState(gui.AnimInDone)
	nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: b131})

	// ID 111 with solo maps present + save files present vs absent
	// Create a temp data dir that copies/links gamedata.bin, monster.bin, maps/con01a/con01a.map, and save/
	tmpSolo := t.TempDir()
	diffWriteFile(t, filepath.Join(tmpSolo, "maps", "con01a", "con01a.map"), []byte("x"))
	// First: no gamedata.bin -> parseGamedataBinPre_4D1630() == 0 for 111, 112, 131, plus ID 121 without intro.vqa
	setupDiffDataDir(t, tmpSolo)
	winMainMenuAnimTop.SetState(gui.AnimInDone)
	nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: b111})
	winMainMenuAnimTop.SetState(gui.AnimInDone)
	nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: b112})
	winMainMenuAnimTop.SetState(gui.AnimInDone)
	nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: b131})
	winMainMenuAnimTop.SetState(gui.AnimInDone)
	nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: b121}) // intro.vqa missing

	// ID 121 with movies/intro.vqa present -> triggers pushMovieFile + sub4B0640 callback
	diffWriteFile(t, filepath.Join(tmpSolo, "movies", "intro.vqa"), []byte("vqa"))
	winMainMenuAnimTop.SetState(gui.AnimInDone)
	nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: b121})
	if func_5d4594_1311924 != nil {
		func_5d4594_1311924()
	}

	// ID 111 without solo maps -> opens caution dialog (needs dlg.wnd from nox-data)
	tmpNoSolo := t.TempDir()
	diffWriteFile(t, filepath.Join(tmpNoSolo, "window", "dlg.wnd"), mustReadFile(t, filepath.Join(diffDataPath(t), "window", "dlg.wnd")))
	setupDiffDataDir(t, tmpNoSolo)
	winMainMenuAnimTop.SetState(gui.AnimInDone)
	nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: b111})
	sub_44A400()

	// ID 111 with solo maps + gamedata.bin + monster.bin (countSaveFiles == 0 and != 0)
	setupDiffDataDir(t, diffDataPath(t))
	winMainMenuAnimTop.SetState(gui.AnimInDone)
	nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: b111})
	// Now test with a save directory containing current/player.plr? Use tmp dir with real gamedata.bin + monster.bin + save
	tmpWithSave := t.TempDir()
	for _, rel := range []string{"gamedata.bin", "monster.bin"} {
		diffWriteFile(t, filepath.Join(tmpWithSave, rel), mustReadFile(t, filepath.Join(diffDataPath(t), rel)))
	}
	diffWriteFile(t, filepath.Join(tmpWithSave, "maps", "con01a", "con01a.map"), []byte("x"))
	// Create a valid-looking save slot directory ("save0001/player.plr") or empty -> test both 0 saves and >0 saves
	setupDiffDataDir(t, tmpWithSave)
	winMainMenuAnimTop.SetState(gui.AnimInDone)
	nox_xxx_windowMainMenuProc_4A1DC0(winMainMenu, &WindowEvent0x4007{Win: b111})
	// Also test GameFlag26 auto-click inside nox_game_showMainMenu4A1C00 + winMainMenuAnimOutDoneFnc
	var doneCalled bool
	winMainMenuAnimTop.Func13Ptr = gui.NewAnimFunc("test_menu_done", func() int {
		doneCalled = true
		return 1
	})
	if got := winMainMenuAnimOutDoneFnc(); got != 1 || !doneCalled {
		t.Fatalf("winMainMenuAnimOutDoneFnc failed: got=%d done=%v", got, doneCalled)
	}

	setupDiffDataDir(t, diffDataPath(t))
	noxflags.SetGame(noxflags.GameFlag26)
	if !nox_game_showMainMenu4A1C00() {
		t.Fatalf("nox_game_showMainMenu4A1C00 with GameFlag26 failed")
	}
	noxflags.UnsetGame(noxflags.GameFlag26)
}

func TestDifferentialGUIQuit(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffGUIRender(t, c, 640, 480)
	setupDiffInput(t, c)
	s.NetList.Init()

	origClosing := nox_xxx_serverIsClosing_825764
	orig825752 := dword_5d4594_825752
	orig825768 := dword_5d4594_825768
	orig2650652 := legacy.Get_dword_5d4594_2650652()
	t.Cleanup(func() {
		sub_44A400()
		nox_xxx_serverIsClosing_825764 = origClosing
		dword_5d4594_825752 = orig825752
		dword_5d4594_825768 = orig825768
		legacy.Set_dword_5d4594_2650652(orig2650652)
		s.Players.ResetAll()
		sub4D6F40(false)
		sub_4D6F90(0)
		s.nox_xxx_setQuest_4D6F60(0)
		c.r.Fonts.Free()
	})
	saveMemmapBytes(t, 0x5D4594, 825772, 256)
	saveMemmapBytes(t, 0x5D4594, 1062544, 4)

	// Missing QuitMenu.wnd -> returns 0
	setupDiffDataDir(t, t.TempDir())
	if got := nox_xxx_wndLoadQuitMenu_445790(); got != 0 {
		t.Fatalf("expected 0 when QuitMenu.wnd missing, got %d", got)
	}

	// Real QuitMenu.wnd with height > 768
	setupDiffDataDir(t, diffDataPath(t))
	_ = strMan.ReadFile(datapath.Data("nox.csf"))
	_ = c.Strings().ReadFile(datapath.Data("nox.csf"))
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts: %v", err)
	}
	videoSetWindowSize(image.Pt(1024, 900))
	if got := nox_xxx_wndLoadQuitMenu_445790(); got != 1 {
		t.Fatalf("nox_xxx_wndLoadQuitMenu_445790 = %d, want 1", got)
	}
	// Invoke QuitMenu window Func93 and Draw callbacks via ChildByID(9000)
	if qwin := c.GUI.ChildByID(9000); qwin != nil {
		if gui.EventRespInt(qwin.Func93(gui.WindowFocus(true))) != 1 {
			t.Fatalf("QuitMenu Func93 != 1")
		}
		qwin.Show()
		qwin.Draw()
	} else {
		t.Fatalf("expected QuitMenu window ID 9000")
	}
	videoSetWindowSize(image.Pt(640, 480))

	sub_467440(7)
	if memmap.Uint32(0x5D4594, 1062544) != 7 {
		t.Fatalf("sub_467440 did not write memmap")
	}

	// sub_446190 branch 1: GameHost + GameFlag26 + >1 players (opens ShuttingDown dialog) + dword_2650652!=0 & Sub_41E2F0()==9
	s.Players.NewRaw(1)
	s.Players.NewRaw(2)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameFlag26 | noxflags.GameOnline)
	dword_5d4594_825768 = 0
	legacy.Set_dword_5d4594_2650652(1)
	sub_446190()
	sub_44A400()

	// sub_446190 branch 2: Quest mode with sub4D6F30()==true, not host, offline (!GameOnline -> goto LABEL_20)
	s.Players.ResetAll()
	noxflags.ResetGame()
	s.nox_xxx_setQuest_4D6F60(1)
	sub4D6F40(true)
	dword_5d4594_825768 = 0
	legacy.Set_dword_5d4594_2650652(0)
	sub_446190()

	// sub_446190 branch 3: GameHost with 1 player -> calls sub_446380 (GameOnline && !GameModeQuest && !sub4D6F30)
	s.Players.NewRaw(1)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameOnline)
	s.nox_xxx_setQuest_4D6F60(0)
	sub4D6F40(false)
	dword_5d4594_825768 = 0
	sub_446190()

	// clientLoadCoopAuto445B40: failure path (missing save -> opens SaveErrorTitle dialog)
	tmpSave := t.TempDir()
	diffWriteFile(t, filepath.Join(tmpSave, "window", "dlg.wnd"), mustReadFile(t, filepath.Join(diffDataPath(t), "window", "dlg.wnd")))
	setupDiffDataDir(t, tmpSave)
	if got := clientLoadCoopAuto445B40(); got != 1 {
		t.Fatalf("clientLoadCoopAuto445B40 (missing) = %d, want 1", got)
	}
	sub_44A400()

	// clientLoadCoopAuto445B40: success path with a real SaveAuto slot
	setupDiffCoopSaveWorld(t, s)
	if err := s.Types.ReadObjectType(&things.Thing{Name: "SaveGameLocation"}); err != nil {
		t.Fatal(err)
	}
	s.nox_xxx_gameSetMapPath_409D70("coopmap.map")
	plHost, uHost := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "QuitHero", player.Warrior, types.Ptf(200, 200))
	plHost.PlayerInd = server.HostPlayerIndex
	plHost.NetCodeVal = 100
	uHost.NetCode = 100
	origCliNC := legacy.ClientPlayerNetCode()
	legacy.ClientSetPlayerNetCode(100)
	t.Cleanup(func() {
		legacy.ClientSetPlayerNetCode(origCliNC)
	})
	noxflags.SetGame(noxflags.GameModeCoop | noxflags.GameHost | noxflags.GameClient)
	if !saveCoopGame(common.SaveAuto) {
		t.Fatalf("saveCoopGame(SaveAuto) failed")
	}
	if got := clientLoadCoopAuto445B40(); got != 1 {
		t.Fatalf("clientLoadCoopAuto445B40 (valid) = %d, want 1", got)
	}
}

// fakeLobbyPacketConn implements net.PacketConn for deterministic WaitForLobbyResults tests.
type fakeLobbyPacketConn struct {
	pkts []struct {
		from net.Addr
		data []byte
	}
	idx int
}

func (f *fakeLobbyPacketConn) ReadFrom(p []byte) (int, net.Addr, error) {
	if f.idx >= len(f.pkts) {
		return 0, nil, net.ErrClosed
	}
	pkt := f.pkts[f.idx]
	f.idx++
	n := copy(p, pkt.data)
	return n, pkt.from, nil
}
func (f *fakeLobbyPacketConn) WriteTo(p []byte, addr net.Addr) (int, error) { return len(p), nil }
func (f *fakeLobbyPacketConn) Close() error                                 { return nil }
func (f *fakeLobbyPacketConn) LocalAddr() net.Addr                          { return &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 18590} }
func (f *fakeLobbyPacketConn) SetDeadline(t time.Time) error                { return nil }
func (f *fakeLobbyPacketConn) SetReadDeadline(t time.Time) error            { return nil }
func (f *fakeLobbyPacketConn) SetWriteDeadline(t time.Time) error           { return nil }

func TestDifferentialGUINoxWorld(t *testing.T) {
	_, c := setupDiffServerClient(t)
	setupDiffGUIRender(t, c, 640, 480)
	setupDiffInput(t, c)

	origDiscover := discoverListServersWith
	orig815060 := dword_5d4594_815060
	origGet87408 := getNoxWorld87408
	origCreateOrJoin := legacy.Get_nox_game_createOrJoin_815048()
	origOptsBack := guiOptsBack
	t.Cleanup(func() {
		sub_44A400()
		legacy.Nox_client_guiXxx_43A9D0()
		sub_554D10()
		discoverListServersWith = origDiscover
		dword_5d4594_815060 = orig815060
		getNoxWorld87408 = origGet87408
		legacy.Set_nox_game_createOrJoin_815048(origCreateOrJoin)
		guiOptsBack = origOptsBack
		// Drain discoverDone
		select {
		case <-discoverDone:
		default:
		}
		c.r.Fonts.Free()
	})
	saveMemmapBytes(t, 0x5D4594, 815076, 8)

	setupDiffDataDir(t, diffDataPath(t))
	_ = strMan.ReadFile(datapath.Data("nox.csf"))
	_ = c.Strings().ReadFile(datapath.Data("nox.csf"))
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts: %v", err)
	}
	sub_4A1A60()

	// Load noxworld.wnd so all legacy window pointers are valid
	if legacy.Get_nox_game_showGameSel_4379F0().Func()() == 0 {
		t.Fatalf("nox_game_showGameSel_4379F0 failed")
	}

	// LobbyServerInfo.String() with Ping == 0 and Ping > 0
	s1 := &LobbyServerInfo{
		Server: discover.Server{
			Game: lobby.Game{
				Name:    "TestSrv",
				Address: "127.0.0.1",
				Port:    18590,
				Map:     "estate",
			},
			IP:     netip.MustParseAddr("127.0.0.1"),
			Source: "lan",
		},
	}
	if s1.String() == "" {
		t.Fatalf("expected non-empty LobbyServerInfo.String()")
	}
	s1.Ping = 42 * time.Millisecond
	if s1.String() == "" {
		t.Fatalf("expected non-empty LobbyServerInfo.String() with ping")
	}

	// onLobbyServerPacket
	if onLobbyServerPacket(diffQuietLogger(), "127.0.0.1", 18590, "TestSrv", nil) {
		t.Fatalf("expected onLobbyServerPacket to return false")
	}

	// sub_420100 & nox_client_setConnError_43AFA0
	_ = sub_420100()
	nox_client_setConnError_43AFA0(noxnet.ConnectError(1))

	// nox_xxx_createSocketLocal, sendToServer, sub_554D10, clientWaitForLobbyResults
	sub_554D10()
	if _, err := sendToServer(netip.MustParseAddrPort("127.0.0.1:18590"), []byte{1, 2, 3}); err != client.ErrLobbyNoSocket {
		t.Fatalf("expected ErrLobbyNoSocket, got %v", err)
	}
	if _, err := waitForLobbyResults(nil, 0); err != client.ErrLobbyNoSocket {
		t.Fatalf("waitForLobbyResults(nil) = %v, want ErrLobbyNoSocket", err)
	}

	// Bind an ephemeral UDP socket to force an error on duplicate bind
	occ, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		t.Fatalf("ListenUDP: %v", err)
	}
	defer occ.Close()
	occPort := occ.LocalAddr().(*net.UDPAddr).Port
	if err := nox_xxx_createSocketLocal(occPort); err == nil {
		t.Fatalf("expected bind error on already-bound port %d", occPort)
	}

	// Create socket on ephemeral port (0), then call again while already open
	if err := nox_xxx_createSocketLocal(0); err != nil {
		t.Fatalf("nox_xxx_createSocketLocal(0): %v", err)
	}
	if err := nox_xxx_createSocketLocal(0); err != nil {
		t.Fatalf("second nox_xxx_createSocketLocal should return nil, got %v", err)
	}
	if n, err := sendToServer(netip.MustParseAddrPort("127.0.0.1:18590"), []byte{1}); err != nil || n != 0 {
		t.Fatalf("sendToServer short packet = (%d, %v)", n, err)
	}
	if n, err := sendToServer(netip.MustParseAddrPort("127.0.0.1:18590"), []byte{1, 2, 3, 4}); err != nil || n != 4 {
		t.Fatalf("sendToServer valid packet = (%d, %v)", n, err)
	}
	if !clientWaitForLobbyResults() {
		t.Fatalf("clientWaitForLobbyResults returned false")
	}

	// waitForLobbyResults callbacks via fakeLobbyPacketConn
	// Set Sub_43B6D0() == 1 by clicking 10001 on noxworld, or directly check after clicking 10001
	worldWin := legacy.Get_nox_wol_wnd_world_814980()
	// Make sure Sub_43B6D0() != 0 (click 10001 on noxworld.wnd)
	if b10001 := worldWin.ChildByID(10001); b10001 != nil {
		worldWin.Func94(&WindowEvent0x4007{Win: b10001})
	}
	srvAddr := legacy.Nox_client_getServerAddr_43B300()
	fromAddr := net.UDPAddrFromAddrPort(netip.AddrPortFrom(srvAddr, 18590))
	infoPkt := make([]byte, 80)
	infoPkt[2] = byte(netmsg.MSG_SERVER_INFO)
	copy(infoPkt[72:], "TestName\x00")

	packets := [][]byte{
		infoPkt,
		{0, 0, byte(netmsg.MSG_PASSWORD_REQUIRED), 0},
		{0, 0, byte(netmsg.MSG_SERVER_PING), 0, 1, 2, 3, 4},
		{0, 0, byte(netmsg.MSG_SERVER_ERROR), 1},
		{0, 0, byte(netmsg.MSG_SERVER_ERROR), byte(noxnet.ErrDupSerial)},
		{0, 0, byte(netmsg.MSG_SERVER_JOIN_OK), 0},
		{0, 0, byte(netmsg.MSG_SERVER_JOIN_FAIL), 0},
	}
	for _, pkt := range packets {
		legacy.Sub_43AF90(3) // state 3 so OnConnectErr(ErrDupSerial) and OnJoinOK trigger Sub_43AF90(7)
		fc := &fakeLobbyPacketConn{
			pkts: []struct {
				from net.Addr
				data []byte
			}{{from: fromAddr, data: pkt}},
		}
		if _, err := waitForLobbyResults(fc, 0); err != nil {
			t.Fatalf("waitForLobbyResults(op=%d): %v", pkt[2], err)
		}
	}

	// Reset dword_5d4594_815044 back to 0 via button 4002 on noxworld
	if b4002 := worldWin.ChildByID(4002); b4002 != nil {
		worldWin.Func94(&WindowEvent0x4007{Win: b4002})
	} else {
		fake4002 := c.GUI.NewWindowRaw(worldWin, gui.StatusEnabled, 0, 0, 10, 10, nil)
		fake4002.SetID(4002)
		worldWin.Func94(&WindowEvent0x4007{Win: fake4002})
	}

	// clientOnLobbyServer: all guard & clamping branches
	dword_5d4594_815060 = 1
	clientOnLobbyServer(diffQuietLogger(), s1) // ignored: dword_815060 != 0
	dword_5d4594_815060 = 0
	legacy.Set_nox_wol_server_result_cnt_815088(0)
	clientOnLobbyServer(diffQuietLogger(), &LobbyServerInfo{}) // ignored: empty Address

	// Valid server with Ping<=0, clamped Cur/Max players, then duplicate
	s2 := &LobbyServerInfo{
		Server: discover.Server{
			Game: lobby.Game{
				Name:    "SrvA",
				Address: "10.0.0.1",
				Port:    18590,
				Map:     "estate",
				Players: lobby.PlayersInfo{Cur: -1, Max: -1},
			},
			IP: netip.MustParseAddr("10.0.0.1"),
		},
		Version: uint32(noxProtoVersionHighRes),
	}
	clientOnLobbyServer(diffQuietLogger(), s2)
	clientOnLobbyServer(diffQuietLogger(), s2) // duplicate rejected by Sub_4A0410

	// Valid server with Ping > 0 and normal player counts
	s3 := &LobbyServerInfo{
		Server: discover.Server{
			Game: lobby.Game{
				Name:    "SrvB",
				Address: "10.0.0.2",
				Port:    18591,
				Map:     "estate",
				Players: lobby.PlayersInfo{Cur: 2, Max: 8},
			},
			IP:   netip.MustParseAddr("10.0.0.2"),
			Ping: 35 * time.Millisecond,
		},
		Version: uint32(noxProtoVersionLegacy),
	}
	clientOnLobbyServer(diffQuietLogger(), s3)

	// nox_client_refreshServerList_4378B0 & sub_438770_waitList
	// 1. Early return when dialog is open
	NewDialogWindow(nil, "Busy", "Busy", 0, nil, nil)
	nox_client_refreshServerList_4378B0()
	sub_44A400()

	// 2. Stub discoverListServersWith to return servers covering Quest, AccessClosed, AccessPassword, HighRes
	discoverListServersWith = func(ctx context.Context, log *slog.Logger, conn *net.UDPConn) ([]discover.Server, error) {
		return []discover.Server{
			{
				Game: lobby.Game{
					Name:    "QuestClosed",
					Address: "10.0.0.10",
					Port:    18590,
					Mode:    lobby.ModeQuest,
					Access:  lobby.AccessClosed,
					Quest:   &lobby.QuestInfo{Stage: 3},
					Res:     lobby.Resolution{HighRes: true, Width: 1280, Height: 720},
					Players: lobby.PlayersInfo{Cur: 1, Max: 4},
				},
				IP: netip.MustParseAddr("10.0.0.10"),
			},
			{
				Game: lobby.Game{
					Name:    "ArenaPass",
					Address: "10.0.0.11",
					Port:    18591,
					Mode:    lobby.ModeArena,
					Access:  lobby.AccessPassword,
					Players: lobby.PlayersInfo{Cur: 2, Max: 8},
				},
				IP: netip.MustParseAddr("10.0.0.11"),
			},
		}, nil
	}
	// First test waitList timeout (nothing in discoverDone) and dword_815060 != 0 early return
	dword_5d4594_815060 = 1
	sub_438770_waitList()
	dword_5d4594_815060 = 0
	sub_438770_waitList() // 10ms timeout branch

	// Now trigger refresh and wait for discoverDone to be processed
	nox_client_refreshServerList_4378B0()
	for i := 0; i < 50 && dword_5d4594_815060 == 0; i++ {
		sub_438770_waitList()
	}
	if dword_5d4594_815060 != 1 {
		t.Fatalf("expected dword_5d4594_815060 == 1 after waitList")
	}

	// sub_4373A0: all 4 branches + visible dword_815000 hide branch
	if w815000 := legacy.Get_dword_5d4594_815000(); w815000 != nil {
		w815000.Show()
	}
	// Branch 1: 87408==1 && createOrJoin==1
	getNoxWorld87408 = func() int { return 1 }
	legacy.Set_nox_game_createOrJoin_815048(1)
	sub_4373A0()
	// Branch 2: 87408==1 && createOrJoin==0
	legacy.Set_nox_game_createOrJoin_815048(0)
	sub_4373A0()

	// Set dword_587000_87412 = 0 by clicking 10054 on noxworld.wnd
	if b10054 := worldWin.ChildByID(10054); b10054 != nil {
		worldWin.Func94(&WindowEvent0x4007{Win: b10054})
		// Drain discover goroutine spawned by 10054
		for i := 0; i < 50 && dword_5d4594_815060 == 0; i++ {
			sub_438770_waitList()
		}
		sub_44A400()
	}
	// Branch 3: 87408==0 && 87412!= -1 && createOrJoin==1
	getNoxWorld87408 = func() int { return 0 }
	legacy.Set_nox_game_createOrJoin_815048(1)
	sub_4373A0()
	// Branch 4: 87408==0 && 87412!= -1 && createOrJoin==0
	legacy.Set_nox_game_createOrJoin_815048(0)
	sub_4373A0()

	sub_554D10()
}

func mustReadFile(t testing.TB, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return b
}
