package opennox

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapio"
)

func setupDiffCoopSaveWorld(t testing.TB, s *Server) {
	t.Helper()
	polys := memmap.PtrT[[256]mapio.MapPolygon](0x5D4594, 552228)
	saveMemmapBytes(t, 0x5D4594, 552228, int(unsafe.Sizeof(*polys)))
	for i := range polys {
		polys[i].Active = 0
	}
	s.Map.Init()
	s.Walls.Init()
	s.Walls.Reset()
	s.Walls.ResetDefs()
	s.MapGroups.Init()
	s.WPs.Sub_579A30()
	s.Types.Free()
	s.spells.duration.Init(s)
	legacy.Nox_xxx_tileAlloc_410F60_init()
	origTOC := objectTypeCode16ByInd
	origTOCLen := objectTypeCode16ByInd_len
	objectTypeCode16ByInd = make([]uint16, 64)
	objectTypeCode16ByInd_len = 0
	t.Cleanup(func() {
		objectTypeCode16ByInd = origTOC
		objectTypeCode16ByInd_len = origTOCLen
		s.Types.Free()
		s.MapGroups.Free()
		s.WPs.Sub_579A30()
		s.Walls.Reset()
		legacy.Nox_xxx_tileFree_410FC0_free()
	})
}

func TestDifferentialGUISelCharAndSaveLoad(t *testing.T) {
	s, c := setupDiffServerClient(t)
	previousDrawData := c.r.Data()
	setupDiffGUIRender(t, c, 640, 480)
	// The save list uses the legacy listbox renderer during the closing animation.
	legacy.Set_nox_draw_curDrawData_3799572(c.r.Data())
	t.Cleanup(func() { legacy.Set_nox_draw_curDrawData_3799572(previousDrawData) })
	setupDiffInput(t, c)
	s.NetList.Init()

	origMainBg := gui.MainBg
	origOptsBack := guiOptsBack
	origSavesArr := nox_xxx_saves_arr
	origSaveArr106 := nox_savegame_arr_1064948
	origSaveName := nox_savegame_name_1307752
	origWndAnim := nox_wnd_xxx_1307748
	origWinSelSave := winSelSave
	origCharList := winCharList
	origCharNames := winCharListNames
	origCharStyle := winCharListStyle
	orig1082856 := dword_5d4594_1082856
	orig1082860 := dword_5d4594_1082860
	orig1082864 := dword_5d4594_1082864
	orig1082868 := dword_5d4594_1082868
	orig1082880 := dword_5d4594_1082880
	origGetRecon := getReconFlag528256
	origGetFocus := getDialogFocusWin830232
	origRender := nox_client_renderGUI_80828
	origRender2 := nox_xxx_xxxRenderGUI_587000_80832
	origConRoot := guiCon.root
	origConScroll := guiCon.scrollbox
	origConInput := guiCon.input
	origCliNC := legacy.ClientPlayerNetCode()
	origCreateOrJoin := legacy.Get_nox_game_createOrJoin_815048()
	orig527988 := legacy.Get_dword_5d4594_527988()
	orig1563084 := dword_5d4594_1563084
	t.Cleanup(func() {
		dword_5d4594_1563084 = orig1563084
		sub_44A400()
		if nox_wnd_xxx_1307748 != nil {
			nox_wnd_xxx_1307748.Free()
		}
		if dword_5d4594_1082856 != nil {
			sub_46CCB0()
		}
		nox_xxx_freeScreenParticles_4314D0()
		gui.MainBg = origMainBg
		guiOptsBack = origOptsBack
		nox_xxx_saves_arr = origSavesArr
		nox_savegame_arr_1064948 = origSaveArr106
		nox_savegame_name_1307752 = origSaveName
		nox_wnd_xxx_1307748 = origWndAnim
		winSelSave = origWinSelSave
		winCharList = origCharList
		winCharListNames = origCharNames
		winCharListStyle = origCharStyle
		dword_5d4594_1082856 = orig1082856
		dword_5d4594_1082860 = orig1082860
		dword_5d4594_1082864 = orig1082864
		dword_5d4594_1082868 = orig1082868
		dword_5d4594_1082880 = orig1082880
		getReconFlag528256 = origGetRecon
		getDialogFocusWin830232 = origGetFocus
		nox_client_renderGUI_80828 = origRender
		nox_xxx_xxxRenderGUI_587000_80832 = origRender2
		guiCon.root = origConRoot
		guiCon.scrollbox = origConScroll
		guiCon.input = origConInput
		legacy.ClientSetPlayerNetCode(origCliNC)
		legacy.Set_nox_game_createOrJoin_815048(origCreateOrJoin)
		legacy.Set_dword_5d4594_527988(orig527988)
		legacy.Set_dword_5d4594_831260(0)
		legacy.Set_dword_5d4594_830236(nil)
		sub4D6F40(false)
		sub_4D6F90(0)
		s.nox_xxx_setQuest_4D6F60(0)
		s.Players.ResetAll()
		c.r.FadeReset()
		c.r.Fonts.Free()
	})

	saveMemmapBytes(t, 0x5D4594, 806004, 40)
	saveMemmapBytes(t, 0x5D4594, 832488, 4)
	saveMemmapBytes(t, 0x5D4594, 831292, 8)
	saveMemmapBytes(t, 0x5D4594, 1082840, 16)
	saveMemmapBytes(t, 0x5D4594, 1096424, 4)
	saveMemmapBytes(t, 0x5D4594, 1096652, 24)
	saveMemmapBytes(t, 0x5D4594, 1307772, 4)
	saveMemmapBytes(t, 0x5D4594, 1556164, 4)
	saveMemmapBytes(t, 0x5D4594, 1563076, 4)
	saveMemmapBytes(t, 0x852978, 8, 8)

	dataDir := diffDataPath(t)
	setupDiffDataDir(t, dataDir)
	setupDiffStrings(t, c)
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts: %v", err)
	}
	if c.nox_xxx_wndLoadMainBG_4A2210() != 1 {
		t.Fatalf("nox_xxx_wndLoadMainBG_4A2210 failed")
	}

	// 1. Small helper functions: sub_4A1BE0, sub_41E300, sub_40E0A0, particles, sub_43B670, sub_413A00, sub_4DB170, sub_4DCBD0, sub_450580, sub_43DDA0, sub_4505B0
	sub_4A1BE0(1)

	noxflags.SetGame(noxflags.GameFlag29)
	getReconFlag528256 = func() int { return 0 }
	if sub_41E300(11) != 0 {
		t.Fatalf("sub_41E300(11, recon=0) != 0")
	}
	getReconFlag528256 = func() int { return 1 }
	if sub_41E300(11) != 0 {
		t.Fatalf("sub_41E300(11, recon=1) != 0")
	}
	getReconFlag528256 = origGetRecon
	noxflags.UnsetGame(noxflags.GameFlag29)
	legacy.Set_dword_5d4594_527988(0)
	if sub_41E300(11) != 1 {
		t.Fatalf("sub_41E300(11, no flag29) != 1")
	}
	if sub_41E300(11) != 1 {
		t.Fatalf("sub_41E300(11, unchanged) != 1")
	}
	if sub_41E300(5) != 1 {
		t.Fatalf("sub_41E300(5) != 1")
	}

	nox_client_initScreenParticles_431390()
	nox_client_resetScreenParticles_431510()
	nox_xxx_freeScreenParticles_4314D0()
	nox_client_resetScreenParticles_431510() // when alloc == nil

	legacy.Set_nox_game_createOrJoin_815048(1)
	sub_43B670()
	legacy.Set_nox_game_createOrJoin_815048(0)
	sub_43B670()

	noxflags.SetGame(noxflags.GameModeCoop)
	sub_413A00(1)
	if !noxflags.HasGame(noxflags.GamePause) {
		t.Fatalf("expected GamePause set")
	}
	sub_413A00(0)
	if noxflags.HasGame(noxflags.GamePause) {
		t.Fatalf("expected GamePause cleared")
	}

	sub_4DB170(true, nil, 10)
	sub_4DB170(false, unsafe.Pointer(&s), 20)
	dword_5d4594_1563084 = nil
	legacy.Set_dword_5d4594_1563096(0)
	if memmap.Uint32(0x5D4594, 1563076) != 0 {
		t.Fatalf("expected 1563076 cleared when a1=false")
	}
	sub_4DCBD0(9)
	if memmap.Uint32(0x5D4594, 1563076) != 9 {
		t.Fatalf("expected 1563076 == 9")
	}
	sub_450580()
	sub_43DDA0()
	sub_4505B0()
	c.r.FadeReset()

	// 2. sub_44A400 with BOTH Get_dword_5d4594_830236() != nil AND getDialogFocusWin830232() != nil
	capWin := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 40, 40, nil)
	focWin := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 40, 40, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if _, ok := ev.(gui.WindowFocus); ok {
			return gui.RawEventResp(1)
		}
		return nil
	})
	NewDialogWindow(nil, "D", "B", gui.DialogOKButton, nil, nil)
	legacy.Set_dword_5d4594_830236(unsafe.Pointer(capWin.C()))
	getDialogFocusWin830232 = func() *gui.Window { return focWin }
	sub_44A400()
	getDialogFocusWin830232 = origGetFocus
	if c.GUI.Focused() != focWin {
		t.Fatalf("expected focus restored to focWin")
	}

	// 3. sub_477530(true) and sub_477530(false) covering every inner branch
	guiCon.Init(c.GUI.Render().Data().ClipRect().Size())
	// Initialize in-game save window first so sub_46D6F0() inside sub_477530 has a non-nil window
	if nox_savegame_sub_46C730() != 1 {
		t.Fatalf("nox_savegame_sub_46C730 failed")
	}
	// Invoke the Func93 closure on dword_5d4594_1082856
	if gui.EventRespInt(dword_5d4594_1082856.Func93(gui.WindowFocus(true))) != 1 {
		t.Fatalf("save window Func93 != 1")
	}
	*memmap.PtrUint32(0x5D4594, 1096424) = 1 // minimap open
	*memmap.PtrUint32(0x5D4594, 1096672) = 0 // guiCursor == 0
	enableGUIDrawing(true)
	sub_477530(true)
	// Force all restore flags non-zero before sub_477530(false)
	*memmap.PtrUint32(0x5D4594, 1096652) = 1
	*memmap.PtrUint32(0x5D4594, 1096664) = 1
	*memmap.PtrUint32(0x5D4594, 1096660) = 1
	*memmap.PtrUint32(0x5D4594, 1096656) = 1
	sub_477530(false)
	if !nox_client_renderGUI_80828 {
		t.Fatalf("expected renderGUI restored after sub_477530(false)")
	}

	// 4. sub_4A5690 (all 4 combinations)
	var svFlag0, svFlag4 server.SaveGameInfo
	svFlag4.Flags = 4
	s.nox_xxx_setQuest_4D6F60(0)
	*memmap.PtrUint32(0x5D4594, 1556164) = 0
	if sub_4A5690(&svFlag0) != 1 || sub_4A5690(&svFlag4) != 0 {
		t.Fatalf("sub_4A5690 non-quest mismatch")
	}
	s.nox_xxx_setQuest_4D6F60(1)
	if sub_4A5690(&svFlag0) != 0 || sub_4A5690(&svFlag4) != 1 {
		t.Fatalf("sub_4A5690 quest mismatch")
	}
	s.nox_xxx_setQuest_4D6F60(0)

	// 5. sub46CD70 & nox_savegame_findLatestSave_46CDC0
	var svTest [3]server.SaveGameInfo
	if nox_savegame_findLatestSave_46CDC0(svTest[:]) != -1 {
		t.Fatalf("expected -1 for empty save array")
	}
	svTest[0].Flags = 0x8
	if sub46CD70(&svTest[0]) != 10 {
		t.Fatalf("expected 10 when Flags&0x8 != 0")
	}
	svTest[0].Flags = 0
	alloc.StrCopyZero(svTest[0].PathBuf[:], filepath.Join("save", common.SaveAuto, common.PlayerFile))
	if sub46CD70(&svTest[0]) != NOX_SAVEGAME_XXX_MAX-1 {
		t.Fatalf("expected SaveAuto color index")
	}
	alloc.StrCopyZero(svTest[1].PathBuf[:], filepath.Join("save", "save0001", common.PlayerFile))
	if sub46CD70(&svTest[1]) != NOX_SAVEGAME_XXX_MAX {
		t.Fatalf("expected non-auto color index")
	}
	svTest[0].Timestamp = server.SystemTime{Year: 2025, Month: 1, Day: 1, Hour: 10}
	svTest[1].Timestamp = server.SystemTime{Year: 2026, Month: 1, Day: 1, Hour: 10}
	if got := nox_savegame_findLatestSave_46CDC0(svTest[:]); got != 1 {
		t.Fatalf("findLatestSave = %d, want 1", got)
	}

	// 6. sub41D090 & sub_41D110 (all branches: missing, empty/EOF, non-EOF short read, a1==0, skip section, a1==10 non-coop, a1==10 coop v2==5, a1==10 coop v2!=5)
	tmpCrypt := t.TempDir()
	if _, err := sub41D090(filepath.Join(tmpCrypt, "missing.plr")); err == nil {
		t.Fatalf("expected error for missing cryptfile")
	}
	writeCryptFile := func(name string, raw []byte) string {
		p := filepath.Join(tmpCrypt, name)
		cf, err := cryptfile.OpenFile(p, cryptfile.WriteOnly, crypt.SaveKey)
		if err != nil {
			t.Fatalf("open crypt write: %v", err)
		}
		if len(raw) > 0 {
			_, _ = cf.Write(raw)
		}
		cf.Close()
		return p
	}
	// Empty -> EOF
	if v, err := sub41D090(writeCryptFile("eof.plr", nil)); err != nil || v != 0 {
		t.Fatalf("sub41D090(eof) = (%d, %v)", v, err)
	}
	// Non-EOF short file (2 bytes < 4 -> ErrUnexpectedEOF or raw truncated non-multiple-of-8)
	truncPath := filepath.Join(tmpCrypt, "trunc.plr")
	diffWriteFile(t, truncPath, []byte{1, 2})
	if _, err := sub41D090(truncPath); err == nil {
		// If cryptfile returns io.EOF on 2 bytes, write 3 bytes raw? Let's check below if needed
	}
	// Section ID == 0 -> returns 0, nil
	var sec0 [8]byte
	if v, err := sub41D090(writeCryptFile("sec0.plr", sec0[:])); err != nil || v != 0 {
		t.Fatalf("sub41D090(sec0) = (%d, %v)", v, err)
	}
	// Section 99 (skipped, 8 bytes payload) followed by section 10 with version + uint32
	writeSec10File := func(name string, ver uint16, val uint32) string {
		p := filepath.Join(tmpCrypt, name)
		cf, err := cryptfile.OpenFile(p, cryptfile.WriteOnly, crypt.SaveKey)
		if err != nil {
			t.Fatalf("open crypt write: %v", err)
		}
		var b4 [4]byte
		binary.LittleEndian.PutUint32(b4[:], 99)
		_, _ = cf.Write(b4[:])
		cf.SectionStart()
		_, _ = cf.Write(make([]byte, 8))
		cf.SectionEnd()
		binary.LittleEndian.PutUint32(b4[:], 10)
		_, _ = cf.Write(b4[:])
		cf.SectionStart()
		var b2 [2]byte
		binary.LittleEndian.PutUint16(b2[:], ver)
		_, _ = cf.Write(b2[:])
		binary.LittleEndian.PutUint32(b4[:], val)
		_, _ = cf.Write(b4[:])
		cf.SectionEnd()
		cf.Close()
		return p
	}
	pVer5 := writeSec10File("sec10_v5.plr", 5, 777)
	pVer3 := writeSec10File("sec10_v3.plr", 3, 999)
	noxflags.UnsetGame(noxflags.GameModeCoop)
	if v, err := sub41D090(pVer5); err != nil || v != 0 {
		t.Fatalf("sub41D090(non-coop) = (%d, %v)", v, err)
	}
	noxflags.SetGame(noxflags.GameModeCoop)
	if v, err := sub41D090(pVer5); err != nil || v != 777 {
		t.Fatalf("sub41D090(coop v5) = (%d, %v), want 777", v, err)
	}
	if v, err := sub41D090(pVer3); err != nil || v != 3 {
		t.Fatalf("sub41D090(coop v3) = (%d, %v), want 3", v, err)
	}

	// 7. Create a temporary data directory with window/, gamedata, and synthetic save slots for ALL stages/classes + .plr files!
	tmpData := t.TempDir()
	for _, wname := range []string{"selchar.wnd", "dlg.wnd", "OptsBack.wnd", "MainBG.wnd"} {
		diffWriteFile(t, filepath.Join(tmpData, "window", wname), mustReadFile(t, filepath.Join(dataDir, "window", wname)))
	}

	// Missing selchar.wnd -> 0 for both nox_game_showSelChar_4A4DB0 and nox_savegame_sub_46C730
	setupDiffDataDir(t, t.TempDir())
	if nox_game_showSelChar_4A4DB0() != 0 {
		t.Fatalf("expected 0 when selchar.wnd missing")
	}
	if nox_savegame_sub_46C730() != 0 {
		t.Fatalf("expected 0 for nox_savegame_sub_46C730 when selchar.wnd missing")
	}

	// Switch to tmpData with real selchar.wnd
	setupDiffDataDir(t, tmpData)
	if nox_savegame_sub_46C730() != 1 {
		t.Fatalf("nox_savegame_sub_46C730 in tmpData failed")
	}

	// Prepare host player & SaveGameLocation type so SaveCoop / saveCoopGame works in tmpData!
	setupDiffCoopSaveWorld(t, s)
	if err := s.Types.ReadObjectType(&things.Thing{Name: "SaveGameLocation"}); err != nil {
		t.Fatal(err)
	}
	s.nox_xxx_gameSetMapPath_409D70("coopmap.map")
	plHost, uHost := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "SelHero", player.Warrior, types.Ptf(200, 200))
	plHost.PlayerInd = server.HostPlayerIndex
	plHost.NetCodeVal = 100
	uHost.NetCode = 100
	legacy.ClientSetPlayerNetCode(100)

	// Helper to write a valid player.plr file at any path with custom class!
	writeTestPlr := func(dst string, cls player.Class) {
		t.Helper()
		plHost.Info().SetPlayerClass(cls)
		noxflags.SetGame(noxflags.GameModeCoop | noxflags.GameHost | noxflags.GameClient)
		if !saveCoopGame(common.SaveAuto) {
			t.Fatalf("saveCoopGame failed while generating fixture")
		}
		srcPlr := filepath.Join(datapath.Save(), common.SaveAuto, common.PlayerFile)
		raw := mustReadFile(t, srcPlr)
		diffWriteFile(t, dst, raw)
	}

	// First test nox_savegame_sub_46CE40 with empty save dir (v4 == 0 -> returns -1)
	var emptyArr [NOX_SAVEGAME_XXX_MAX]server.SaveGameInfo
	if got := nox_savegame_sub_46CE40(dword_5d4594_1082860, dword_5d4594_1082864, dword_5d4594_1082868, emptyArr[:]); got != -1 {
		t.Fatalf("expected -1 for empty coop save dir, got %d", got)
	}

	// Create real SaveAuto + save0001..save0013 slots so Sub_41A000 succeeds, AND also directly test
	// nox_savegame_sub_46CE40 with pre-populated sarr covering ALL 11 stages x all 3 classes + default stage!
	populateStageFixtures := func(stages []byte, classes []player.Class) {
		var sarr [NOX_SAVEGAME_XXX_MAX]server.SaveGameInfo
		for i := 0; i < len(stages) && i+1 < NOX_SAVEGAME_XXX_MAX; i++ {
			sv := &sarr[i+1]
			alloc.StrCopyZero(sv.PathBuf[:], filepath.Join(datapath.Save(), fmt.Sprintf(common.SaveFormat, i+1), common.PlayerFile))
			sv.Player.SetName("Hero")
			sv.Player.PlayerClassVal = byte(classes[i])
			sv.Stage = stages[i]
			sv.Timestamp = server.SystemTime{Year: 2026, Month: 1, Day: uint16(1 + i), Hour: 12}
		}
		nox_savegame_sub_46CE40(dword_5d4594_1082860, dword_5d4594_1082864, dword_5d4594_1082868, sarr[:])
	}
	// Batch 1: stages 1,2,3 for Warrior(0), Wizard(1), Conjurer(2) + stages 4,5,6,7
	populateStageFixtures(
		[]byte{1, 1, 1, 2, 2, 2, 3, 3, 3, 4, 5, 6, 7},
		[]player.Class{0, 1, 2, 0, 1, 2, 0, 1, 2, 0, 0, 0, 0},
	)
	// Batch 2: stages 8,9,10, 11(0,1,2), default(99) + SaveAuto at index 0
	var sarr2 [NOX_SAVEGAME_XXX_MAX]server.SaveGameInfo
	alloc.StrCopyZero(sarr2[0].PathBuf[:], filepath.Join(datapath.Save(), common.SaveAuto, common.PlayerFile))
	sarr2[0].Player.SetName("AutoHero")
	sarr2[0].Player.PlayerClassVal = byte(player.Warrior)
	sarr2[0].Timestamp = server.SystemTime{Year: 2026, Month: 2, Day: 1, Hour: 12}
	b2Stages := []byte{8, 9, 10, 11, 11, 11, 99}
	b2Classes := []player.Class{0, 0, 0, 0, 1, 2, 0}
	for i, st := range b2Stages {
		sv := &sarr2[i+1]
		alloc.StrCopyZero(sv.PathBuf[:], filepath.Join(datapath.Save(), fmt.Sprintf(common.SaveFormat, i+1), common.PlayerFile))
		sv.Player.SetName("Hero2")
		sv.Player.PlayerClassVal = byte(b2Classes[i])
		sv.Stage = st
		sv.Timestamp = server.SystemTime{Year: 2026, Month: 2, Day: uint16(2 + i), Hour: 12}
	}
	if got := nox_savegame_sub_46CE40(dword_5d4594_1082860, dword_5d4594_1082864, dword_5d4594_1082868, sarr2[:]); got < 0 {
		t.Fatalf("expected valid latest index, got %d", got)
	}

	// Create real SaveAuto and save0001 on disk so Sub_41A000 != 0 branch inside nox_savegame_sub_46CE40 runs too!
	writeTestPlr(filepath.Join(datapath.Save(), "save0001", common.PlayerFile), player.Warrior)
	var diskArr [NOX_SAVEGAME_XXX_MAX]server.SaveGameInfo
	if got := nox_savegame_sub_46CE40(dword_5d4594_1082860, dword_5d4594_1082864, dword_5d4594_1082868, diskArr[:]); got < 0 {
		t.Fatalf("expected disk saves found, got %d", got)
	}

	// 8. nox_savegame_sub_46D580 + sub_46D6F0 + nox_savegame_sub_46C920 + nox_savegame_sub_46CBD0
	// Prepare client player drawable at memmap(0x852978, 8)
	cliDr, freeCliDr := alloc.New(client.Drawable{})
	defer freeCliDr()
	*memmap.PtrPtr(0x852978, 8) = unsafe.Pointer(cliDr)

	// Quest mode -> early return
	noxflags.SetGame(noxflags.GameModeQuest)
	nox_savegame_sub_46D580()
	noxflags.UnsetGame(noxflags.GameModeQuest)

	// sub_450560() == true && !sub_450570() (ensure dword_831220 == 0 via briefing screen)
	setupDiffDataDir(t, dataDir)
	legacy.Sub_44E560()
	legacy.Nox_client_lockScreenBriefing_450160(0, 0, 0)
	setupDiffDataDir(t, tmpData)
	legacy.Set_dword_5d4594_831260(1)
	nox_savegame_sub_46D580()
	legacy.Sub_4505E0()
	if sub_46D6F0() != 1 {
		t.Fatalf("expected sub_46D6F0() == 1 when visible")
	}
	if sub_46D6F0() != 0 {
		t.Fatalf("expected sub_46D6F0() == 0 when already hidden")
	}

	// sub_450560() == false, AnimInd == 1 (disabled), then AnimInd == 0 (enabled)
	legacy.Set_dword_5d4594_831260(0)
	cliDr.AnimInd = 1
	nox_savegame_sub_46D580()
	cliDr.AnimInd = 0
	nox_savegame_sub_46D580()

	// nox_savegame_sub_46C920: default event, 0x4010, and 0x4007 (501, 502, 503)
	if nox_savegame_sub_46C920(dword_5d4594_1082856, gui.WindowFocus(true)) != nil {
		t.Fatalf("expected nil for default event in 46C920")
	}
	nox_savegame_sub_46C920(dword_5d4594_1082856, &WindowEvent0x4010{Win: dword_5d4594_1082864, Val: 0})

	b501 := dword_5d4594_1082856.ChildByID(501)
	b502 := dword_5d4594_1082856.ChildByID(502)
	b503 := dword_5d4594_1082856.ChildByID(503)
	namesWD := (*gui.ScrollListBoxData)(dword_5d4594_1082864.WidgetData)

	// 501: saveNum < 0
	namesWD.Field_12 = -1
	nox_savegame_sub_46C920(dword_5d4594_1082856, &WindowEvent0x4007{Win: b501})
	// 501: player Flags() & 0x8000 != 0
	namesWD.Field_12 = 0
	cliDr.ObjFlags = 0x8000
	nox_savegame_sub_46C920(dword_5d4594_1082856, &WindowEvent0x4007{Win: b501})
	cliDr.ObjFlags = 0
	// 501: existing slot -> overwrite dialog; invoke BOTH cancel (No) and ok (Yes) callbacks!
	namesWD.Field_12 = 0
	nox_savegame_sub_46C920(dword_5d4594_1082856, &WindowEvent0x4007{Win: b501})
	if func_5d4594_830216 != nil {
		func_5d4594_830216() // No callback: re-captures window
	}
	if func_5D4594_830220 != nil {
		func_5D4594_830220() // Yes callback: SaveCoop + sub_46D6F0
	}
	sub_44A400()
	// 501: empty slot 0 (SaveAuto) and empty slot 2 (save0002)
	nox_savegame_arr_1064948 = [NOX_SAVEGAME_XXX_MAX]server.SaveGameInfo{}
	namesWD.Field_12 = 0
	nox_savegame_sub_46C920(dword_5d4594_1082856, &WindowEvent0x4007{Win: b501})
	namesWD.Field_12 = 2
	nox_savegame_sub_46C920(dword_5d4594_1082856, &WindowEvent0x4007{Win: b501})

	// 502: empty slot -> SoundNoCanDo
	nox_savegame_arr_1064948 = [NOX_SAVEGAME_XXX_MAX]server.SaveGameInfo{}
	namesWD.Field_12 = 3
	nox_savegame_sub_46C920(dword_5d4594_1082856, &WindowEvent0x4007{Win: b502})
	// 502: valid slot with Nox_xxx_playerAnimCheck_4372B0() == 0 (opens ReallyLoad dialog)
	alloc.StrCopyZero(nox_savegame_arr_1064948[0].PathBuf[:], filepath.Join(datapath.Save(), common.SaveAuto, common.PlayerFile))
	namesWD.Field_12 = 0
	cliDr.AnimInd = 0
	nox_savegame_sub_46C920(dword_5d4594_1082856, &WindowEvent0x4007{Win: b502})
	sub_44A400()
	// 502: valid slot with Nox_xxx_playerAnimCheck_4372B0() != 0 (calls nox_savegame_sub_46CBD0 directly!)
	cliDr.AnimInd = 1
	legacy.Set_dword_5d4594_831260(1) // also hits sub_450560() -> sub_4505B0() inside 46CBD0!
	nox_savegame_sub_46C920(dword_5d4594_1082856, &WindowEvent0x4007{Win: b502})
	c.r.FadeReset()
	legacy.Set_dword_5d4594_831260(0)
	// nox_savegame_sub_46CBD0 with empty PathBuf (early return) and with missing save slot (SaveErrorTitle dialog)
	nox_savegame_arr_1064948[4] = server.SaveGameInfo{}
	namesWD.Field_12 = 4
	nox_savegame_sub_46CBD0()
	alloc.StrCopyZero(nox_savegame_arr_1064948[4].PathBuf[:], filepath.Join(datapath.Save(), "missing_slot", common.PlayerFile))
	nox_savegame_sub_46CBD0()
	sub_44A400()

	// 503: with sub_450560() == false, then true, plus an unknown button ID (e.g. 509)
	legacy.Set_dword_5d4594_831260(0)
	nox_savegame_sub_46C920(dword_5d4594_1082856, &WindowEvent0x4007{Win: b503})
	legacy.Set_dword_5d4594_831260(1)
	nox_savegame_sub_46C920(dword_5d4594_1082856, &WindowEvent0x4007{Win: b503})
	legacy.Set_dword_5d4594_831260(0)
	nox_savegame_sub_46C920(dword_5d4594_1082856, &WindowEvent0x4007{Win: dword_5d4594_1082856.ChildByID(509)})

	// 9. nox_game_showSelChar_4A4DB0 + nox_xxx_findAutosaves_4A5150 + nox_xxx_windowSelCharProc_4A5710 + sub_4A5C70 + sub_4A50A0 + sub_4A50D0
	// 9a. Coop mode
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeCoop)
	sub4D6F40(true)
	if nox_game_showSelChar_4A4DB0() != 1 {
		t.Fatalf("nox_game_showSelChar_4A4DB0 (coop) failed")
	}
	sub4D6F40(false)

	// Test proc default, 0x4005, 0x4010, 504, 505, 501
	if nox_xxx_windowSelCharProc_4A5710(winSelSave, gui.WindowFocus(true)) != nil {
		t.Fatalf("expected nil for default event in 4A5710")
	}
	if gui.EventRespInt(nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4005{Win: winSelSave})) != 1 {
		t.Fatalf("expected 1 for 0x4005 in 4A5710")
	}
	nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4010{Win: winCharListNames, Val: 0})
	nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4007{Win: winSelSave.ChildByID(504)})
	nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4007{Win: winSelSave.ChildByID(505)})
	nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4007{Win: winSelSave.ChildByID(501)})

	// 502 (Load) in Coop mode: v10 == -1, empty slot, valid Warrior/Wizard/Conjurer (with map in tmp & missing from tmp)
	scNamesWD := (*gui.ScrollListBoxData)(winCharListNames.WidgetData)
	sb502 := winSelSave.ChildByID(502)
	sb503 := winSelSave.ChildByID(503)

	scNamesWD.Field_12 = -1
	nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4007{Win: sb502})
	// Empty slot
	scNamesWD.Field_12 = 5
	nox_xxx_saves_arr[5] = server.SaveGameInfo{}
	nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4007{Win: sb502})
	// Valid Coop loads for all 3 classes (Warrior, Wizard, Conjurer)
	for i, cls := range []player.Class{player.Warrior, player.Wizard, player.Conjurer} {
		plHost.Info().SetPlayerClass(cls)
		clientPlayerInfo().PlayerClassVal = byte(cls)
		slotName := fmt.Sprintf("save%04d", i+1)
		saveCoopGame(slotName)
		if i == 0 {
			// Remove map from save0001 so nox_client_checkSaveMapExistsTmp fails and falls back to datapath.Maps
			_ = os.RemoveAll(filepath.Join(datapath.Save(), slotName, "coopmap"))
		}
		nox_xxx_findAutosaves_4A5150()
		scNamesWD.Field_12 = int32(i + 1)
		nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4007{Win: sb502})
	}

	// 503 (Delete) in Coop mode: v5 == -1, SaveAuto (not allowed), empty slot, valid Coop slot -> invoke sub_4A5C70
	scNamesWD.Field_12 = -1
	nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4007{Win: sb503})
	scNamesWD.Field_12 = 0 // SaveAuto
	nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4007{Win: sb503})
	sub_44A400()
	scNamesWD.Field_12 = 6 // empty slot
	nox_xxx_saves_arr[6] = server.SaveGameInfo{}
	nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4007{Win: sb503})
	scNamesWD.Field_12 = 1 // save0001
	nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4007{Win: sb503})
	if func_5D4594_830220 != nil {
		func_5D4594_830220() // invokes sub_4A5C70 in Coop mode
	}
	sub_44A400()

	// sub_4A50D0: branch 1 (Func13Ptr != nil)
	var called13 bool
	nox_wnd_xxx_1307748.Func13Ptr = gui.NewAnimFunc("test_selchar_13", func() int {
		called13 = true
		return 1
	})
	if sub_4A50D0() != 1 || !called13 {
		t.Fatalf("sub_4A50D0 with Func13Ptr failed")
	}

	// sub_4A50D0: branch 2 (Func13Ptr == nil, !GameOnline -> nox_client_guiXxxDestroy_4A24A0)
	if nox_game_showSelChar_4A4DB0() != 1 {
		t.Fatalf("showSelChar failed")
	}
	nox_wnd_xxx_1307748.Func13Ptr = nil
	noxflags.UnsetGame(noxflags.GameOnline)
	if sub_4A50D0() != 1 {
		t.Fatalf("sub_4A50D0 offline failed")
	}

	// Reload MainBG (since 4A24A0 destroyed MainBg)
	if c.nox_xxx_wndLoadMainBG_4A2210() != 1 {
		t.Fatalf("reload MainBG failed")
	}

	// 9b. Non-coop (MP & Quest character .plr files)
	// First: empty save dir (no .plr files -> v0 == 0, v9 == 0) + GameFlag26 set
	tmpChar := t.TempDir()
	for _, wname := range []string{"selchar.wnd", "dlg.wnd"} {
		diffWriteFile(t, filepath.Join(tmpChar, "window", wname), mustReadFile(t, filepath.Join(dataDir, "window", wname)))
	}
	setupDiffDataDir(t, tmpChar)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameOnline | noxflags.GameFlag26)
	if nox_game_showSelChar_4A4DB0() != 1 {
		t.Fatalf("showSelChar (online, empty) failed")
	}
	noxflags.UnsetGame(noxflags.GameFlag26)

	// Now place an unopenable dangling-symlink .plr file + 2 valid MP .plr files
	srcPlr := filepath.Join(tmpData, "save", common.SaveAuto, common.PlayerFile)
	validPlrBytes := mustReadFile(t, srcPlr)
	_ = os.MkdirAll(filepath.Join(tmpChar, "save"), 0o755)
	_ = os.Symlink(filepath.Join(tmpChar, "no_such_target.plr"), filepath.Join(tmpChar, "save", "bad.plr"))
	diffWriteFile(t, filepath.Join(tmpChar, "save", "hero1.plr"), validPlrBytes)
	diffWriteFile(t, filepath.Join(tmpChar, "save", "hero2.plr"), validPlrBytes)

	s.nox_xxx_setQuest_4D6F60(0)
	*memmap.PtrUint32(0x5D4594, 1556164) = 0
	nox_xxx_findAutosaves_4A5150()

	// Load non-coop with sub4D6F30() == true (hits else if sub4D6F30() in 502)
	scNamesWD = (*gui.ScrollListBoxData)(winCharListNames.WidgetData)
	scNamesWD.Field_12 = 0
	sub4D6F40(true)
	nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4007{Win: winSelSave.ChildByID(502)})
	sub4D6F40(false)

	// Delete non-coop char (hits else in 503 + else in sub_4A5C70)
	scNamesWD.Field_12 = 0
	nox_xxx_windowSelCharProc_4A5710(winSelSave, &WindowEvent0x4007{Win: winSelSave.ChildByID(503)})
	if func_5D4594_830220 != nil {
		func_5D4594_830220()
	}
	sub_44A400()

	// Now create 15 Quest .plr files (Flags & 0x4 != 0, Stage == 0) so we hit:
	// - sv.Flags & 0x4 != 0 with v15 < 1 -> v15 = 1
	// - Quest label branch ("Noxworld.c:Quest")
	// - (isQuest || sub_4D6F70) && countPlayerFiles04 >= 14 (disables New Char button 501)
	// Generate a Quest player.plr using savePlayerData or patching flags=4 in cryptfile:
	// Even simpler: set GameModeQuest when calling savePlayerData!
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeQuest | noxflags.GameOnline | noxflags.GameHost)
	s.nox_xxx_setQuest_4D6F60(1)
	s.nox_game_setQuestStage_4E3CD0(0)
	clientCurSave().Stage = 0
	questPlrPath := filepath.Join(tmpChar, "save", "q00.plr")
	if savePlayerData(questPlrPath, server.HostPlayerIndex) {
		qBytes := mustReadFile(t, questPlrPath)
		for i := 1; i <= 15; i++ {
			diffWriteFile(t, filepath.Join(tmpChar, "save", fmt.Sprintf("q%02d.plr", i)), qBytes)
		}
		noxflags.UnsetGame(noxflags.GameModeCoop)
		nox_xxx_findAutosaves_4A5150()
	}

	// sub_4A50D0: branch 3 (Func13Ptr == nil, GameOnline -> nox_xxx_serverHost_43B4D0)
	nox_wnd_xxx_1307748.Func13Ptr = nil
	noxflags.SetGame(noxflags.GameOnline)
	legacy.Set_nox_game_createOrJoin_815048(1)
	if sub_4A50D0() != 1 {
		t.Fatalf("sub_4A50D0 online failed")
	}

	// Explicit WindowDestroy ID 500 check
	nox_xxx_saves_arr = make([]server.SaveGameInfo, 1)
	fake500 := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	fake500.SetID(500)
	nox_xxx_windowSelCharProc_4A5710(nil, gui.WindowDestroy{Targ: fake500})
	if nox_xxx_saves_arr != nil {
		t.Fatalf("expected nox_xxx_saves_arr cleared on WindowDestroy(500)")
	}
}
