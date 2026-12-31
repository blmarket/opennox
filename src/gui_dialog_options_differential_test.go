package opennox

import (
	"image"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxfont"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialGUIDialogAndNPCDialog(t *testing.T) {
	_, c := setupDiffServerClient(t)
	setupDiffGUIRender(t, c, 640, 480)
	setupDiffInput(t, c)

	origRenderGUI := nox_client_renderGUI_80828
	t.Cleanup(func() {
		sub_44A400()
		nox_client_renderGUI_80828 = origRenderGUI
		c.r.Fonts.Free()
	})
	saveMemmapBytes(t, 0x5D4594, 830240, 4)
	saveMemmapBytes(t, 0x587000, 153436, 4)
	saveMemmapBytes(t, 0x5D4594, 1123528, 4)
	saveMemmapBytes(t, 0x5D4594, 1115312, 8)

	// No active dialog initially
	if sub_44A4A0() != 0 || sub44A4A0() {
		t.Fatalf("expected no active dialog initially")
	}
	if sub_44A4E0() != 0 {
		t.Fatalf("sub_44A4E0 with no dialog should return 0")
	}
	sub_44A4B0() // nil dialog safe no-op

	// Missing dlg.wnd -> early return
	setupDiffDataDir(t, t.TempDir())
	NewDialogWindow(nil, "T", "Body", gui.DialogOKButton, nil, nil)
	if sub44A4A0() {
		t.Fatalf("expected no dialog when dlg.wnd is missing")
	}

	// Real nox-data with fonts and strings
	setupDiffDataDir(t, diffDataPath(t))
	_ = strMan.ReadFile(datapath.Data("nox.csf"))
	_ = c.Strings().ReadFile(datapath.Data("nox.csf"))
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts: %v", err)
	}

	// Set up a captured parent window to exercise prev capture release/restore
	par := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 200, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return nil
	})
	par.Capture(true)

	allBtnFlags := gui.DialogOKButton | gui.DialogCancelButton | gui.DialogDisconnectButton |
		gui.DialogHelpButton | gui.DialogYesButton | gui.DialogNoButton |
		gui.DialogTextEntry1 | gui.DialogTextEntry2 | gui.DialogLockMouse

	var okCount, cancelCount int
	NewDialogWindow(par, "Title1", "Text1", allBtnFlags, func() { okCount++ }, func() { cancelCount++ })
	if sub_44A4A0() != 1 || !sub44A4A0() {
		t.Fatalf("expected dialog active")
	}

	// Re-opening while active invokes previous cancel callback and updates flags/title/text
	NewDialogWindow(par, "Title2", "Text2", gui.DialogOKButton|gui.DialogCancelButton|gui.DialogFlag6, func() { okCount++ }, func() { cancelCount++ })
	if cancelCount != 1 {
		t.Fatalf("expected previous cancel callback invoked, got %d", cancelCount)
	}

	// sub_44A360 (large & default fonts) and sub_44A4B0
	sub_44A360(1)
	sub_44A360(0)
	sub_44A4B0()

	// sub_449E60 / sub449E60 for both entry1 (a1>=0) and entry2 (a1<0)
	_ = sub_449E60(1)
	_ = sub_449E60(-1)

	// sub449EA0 toggling back and forth & nox_gui_dialogUnsetFlags_830224 with all flags
	sub449EA0(allBtnFlags)
	nox_gui_dialogUnsetFlags_830224(allBtnFlags)
	sub449EA0(gui.DialogOKButton | gui.DialogCancelButton | gui.DialogYesButton | gui.DialogNoButton | gui.DialogHelpButton | gui.DialogDisconnectButton)

	// sub_449BE0: default, KeyEsc, KeySpace, other key
	dia := nox_gui_curDialog_830224
	if resp := sub_449BE0(dia, gui.WindowFocus(true)); resp != nil {
		t.Fatalf("expected nil for non-keypress in sub_449BE0")
	}
	if resp := sub_449BE0(dia, gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true}); gui.EventRespInt(resp) != 1 {
		t.Fatalf("expected 1 for KeyEsc in sub_449BE0")
	}
	sub_449BE0(dia, gui.WindowKeyPress{Key: keybind.KeySpace, Pressed: true})
	sub_449BE0(dia, gui.WindowKeyPress{Key: keybind.KeyA, Pressed: true})

	// sub_449C30: KeyEnter with OK enabled & visible (without flag 0x20 so dialog stays open)
	*memmap.PtrUint32(0x5D4594, 830240) &^= 0x20
	e1 := dia.ChildByID(guiDialogTextEntry1ID)
	sub_449C30(e1, gui.WindowKeyPress{Key: keybind.KeyEnter, Pressed: true})
	sub_449C30(e1, gui.WindowFocus(true))

	// nox_xxx_windowDlgProc_449CA0: default, WindowFocus, Help, OK/Cancel without 0x20, then with 0x20
	if resp := nox_xxx_windowDlgProc_449CA0(dia, gui.WindowDestroy{}); resp != nil {
		t.Fatalf("expected nil for default event")
	}
	if resp := nox_xxx_windowDlgProc_449CA0(dia, gui.WindowFocus(true)); gui.EventRespInt(resp) != 1 {
		t.Fatalf("expected 1 for WindowFocus")
	}
	nox_xxx_windowDlgProc_449CA0(dia, &WindowEvent0x4007{Win: dia.ChildByID(guiDialogHelpID)})
	// Cancel without 0x20 (stays open)
	nox_xxx_windowDlgProc_449CA0(dia, &WindowEvent0x4007{Win: dia.ChildByID(guiDialogNoID)})
	// OK with 0x20 (closes dialog)
	*memmap.PtrUint32(0x5D4594, 830240) |= 0x20
	nox_xxx_windowDlgProc_449CA0(dia, &WindowEvent0x4007{Win: dia.ChildByID(guiDialogYesID)})
	if sub44A4A0() {
		t.Fatalf("expected dialog closed after Yes with 0x20")
	}

	// Open again and close via sub_44A4E0 (Cancel with 0x20)
	NewDialogWindow(par, "T3", "Body3", gui.DialogCancelButton|gui.DialogFlag6, nil, func() { cancelCount++ })
	if sub_44A4E0() != 1 {
		t.Fatalf("sub_44A4E0 should return 1 when dialog is open")
	}
	if sub44A4A0() {
		t.Fatalf("expected dialog closed after sub_44A4E0")
	}

	// Open again and trigger Disconnect button (4009)
	winNewDialogID(par, "Wolchat.c:PleaseWait", "GUIDlg.c")
	nox_xxx_windowDlgProc_449CA0(nox_gui_curDialog_830224, &WindowEvent0x4007{Win: nox_gui_curDialog_830224.ChildByID(guiDialogDisconnectID)})
	if sub44A4A0() {
		t.Fatalf("expected dialog closed after Disconnect")
	}

	// Cover g.Render().FontHeight(nil) > 10 branch in NewDialogWindow by loading large.fnt as default.fnt
	tmpFontDir := t.TempDir()
	dataDir := diffDataPath(t)
	largeFnt := mustReadFile(t, filepath.Join(dataDir, "large.fnt"))
	fnts, _ := filepath.Glob(filepath.Join(dataDir, "*.fnt"))
	for _, src := range fnts {
		diffWriteFile(t, filepath.Join(tmpFontDir, filepath.Base(src)), mustReadFile(t, src))
	}
	diffWriteFile(t, filepath.Join(tmpFontDir, "default.fnt"), largeFnt)
	diffWriteFile(t, filepath.Join(tmpFontDir, "window", "dlg.wnd"), mustReadFile(t, filepath.Join(dataDir, "window", "dlg.wnd")))
	c.r.Fonts.Free()
	setupDiffDataDir(t, tmpFontDir)
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts(large as default): %v", err)
	}
	if c.r.FontHeight(nil) <= 10 {
		t.Fatalf("expected FontHeight(nil) > 10 with large.fnt as default, got %d", c.r.FontHeight(nil))
	}
	NewDialogWindow(nil, "BigTitle", "BigBody", gui.DialogOKButton, nil, nil)
	sub_44A400()
	// Restore normal fonts and nox-data
	c.r.Fonts.Free()
	setupDiffDataDir(t, dataDir)
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("reload normal fonts: %v", err)
	}

	// NPC dialog: load Dialog.wnd via legacy.Sub_4799A0()
	if legacy.Sub_4799A0() == 0 {
		t.Fatalf("legacy.Sub_4799A0 failed to load Dialog.wnd")
	}
	nox_client_renderGUI_80828 = true
	guiOpenNPCDialogID("NPC1", sound.SoundShellClick, "Wolchat.c:PleaseWait", "", server.DialogFlags(0x1|0x2))
	guiCloseNPCDialog()
	if !nox_client_renderGUI_80828 {
		t.Fatalf("expected renderGUI restored on guiCloseNPCDialog")
	}

	// guiOpenNPCDialog with flags=0 and rich wrapping text cases:
	// 1. Multi-line text with \r\n, normal word wrapping, and unbreakable long word (v6==0 break loopX)
	guiOpenNPCDialog("NPC2", sound.SoundShellClick,
		"Short line\r\nThis is a much longer sentence with many spaces that definitely needs to wrap across multiple lines in the NPC dialog box.\nSupercalifragilisticexpialidociousSupercalifragilisticexpialidociousSupercalifragilisticexpialidocious",
		"", 0)

	// 2. Narrow window edge cases for guiNPCDialogSetText:
	//    - single space " " exceeding winW -> hits line 444 (if v6 == 0)
	//    - two spaces "  " exceeding winW -> iter 1 trims to " ", iter 2 hits line 431 (if v7 == 0)
	//    - exceeding max lines (*int16(wd)) -> hits line 453 break
	root := legacy.Get_dword_5d4594_1123524()
	w3901 := root.ChildByID(3901)
	origSize := w3901.SizeVal
	w3901.SizeVal.X = 11 // winW = 1, smaller than a single space width
	guiNPCDialogSetText(" ")
	guiNPCDialogSetText("  ")
	w3901.SizeVal = origSize

	// Exceed max line count in WidgetData
	origCap := *(*int16)(w3901.WidgetData)
	*(*int16)(w3901.WidgetData) = 1
	guiNPCDialogSetText("line1\nline2\nline3")
	*(*int16)(w3901.WidgetData) = origCap
	guiCloseNPCDialog()
}

func TestDifferentialGUIOptionsAndVideoAdv(t *testing.T) {
	_, c := setupDiffServerClient(t)
	setupDiffGUIRender(t, c, 640, 480)
	setupDiffInput(t, c)

	origHighRes := guiOptionsHighRes
	origOptsRes := guiOptionsRes
	origOptsBack := guiOptsBack
	origTex1 := nox_client_texturedFloors_154956
	origTex2 := nox_client_texturedFloors2_154960
	origUnlock := legacyUnlockSurface
	origRender := nox_client_renderGUI_80828
	origRender2 := nox_xxx_xxxRenderGUI_587000_80832
	origKB := keyBinding
	t.Cleanup(func() {
		guiOptionsHighRes = origHighRes
		guiOptionsRes = origOptsRes
		guiOptsBack = origOptsBack
		nox_client_texturedFloors_154956 = origTex1
		nox_client_texturedFloors2_154960 = origTex2
		legacyUnlockSurface = origUnlock
		nox_client_renderGUI_80828 = origRender
		nox_xxx_xxxRenderGUI_587000_80832 = origRender2
		keyBinding = origKB
		c.r.Fonts.Free()
	})
	keyBinding = keybind.New(c.Strings())

	// Trigger init() onConfigRead callback in gui_options.go
	for _, fn := range onConfigRead {
		fn()
	}

	setupDiffDataDir(t, diffDataPath(t))
	_ = strMan.ReadFile(datapath.Data("nox.csf"))
	_ = c.Strings().ReadFile(datapath.Data("nox.csf"))
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts: %v", err)
	}

	// getResolutionOptions both high-res and standard
	guiOptionsHighRes = true
	hiOpts := getResolutionOptions()
	if len(hiOpts) == 0 {
		t.Fatalf("expected non-empty high-res options")
	}
	guiOptionsHighRes = false
	loOpts := getResolutionOptions()
	if len(loOpts) == 0 {
		t.Fatalf("expected non-empty standard options")
	}

	// Load Options.wnd via nox_new_window_from_file -> exercises guiParseHook("options.wnd") -> guiEnhanceOptions
	// Use noxHighRes = false first so empty image.Point{} entries hit continue in both guiEnhanceOptions and nox_video_setMenuOptions
	optsWin := nox_new_window_from_file("Options.wnd", nil)
	if optsWin == nil {
		t.Fatalf("failed to load Options.wnd")
	}
	c.videoSetGameMode(image.Pt(640, 480))
	nox_video_setMenuOptions(optsWin)
	c.videoSetGameMode(image.Pt(1234, 567)) // non-matching mode iterates all options including empty ones
	nox_video_setMenuOptions(optsWin)

	// Load inputcfg.wnd -> exercises guiParseHook("inputcfg.wnd") -> guiEnhanceInputCfg
	if icWin := nox_new_window_from_file("inputcfg.wnd", nil); icWin == nil {
		t.Fatalf("failed to load inputcfg.wnd")
	}

	// nox_gui_menu_proc_ext: in-range and out-of-range
	guiOptionsHighRes = true
	if got := nox_gui_menu_proc_ext(guiIDMenuExt); got != 1 {
		t.Fatalf("nox_gui_menu_proc_ext(in-range) = %d, want 1", got)
	}
	if guiOptionsRes != hiOpts[0] {
		t.Fatalf("guiOptionsRes = %v, want %v", guiOptionsRes, hiOpts[0])
	}
	if got := nox_gui_menu_proc_ext(9999); got != 1 {
		t.Fatalf("nox_gui_menu_proc_ext(out-of-range) = %d, want 1", got)
	}

	// OptsBack helpers: sub_4A1A40, guiSetBackButtonText, sub_4AAA10
	if !sub_4A1A60() {
		t.Fatalf("sub_4A1A60 failed to load OptsBack.wnd")
	}
	sub_4A1A40(1)
	guiSetBackButtonText("OptsBack.wnd:Back")

	// Open legacy options screen, click button 341 (InputCfg) so sub_4AAA10 transitions into sub_4CB880
	// and initializes dword_5d4594_1522616..1522628 for sub_4CBE70; also init in-game input cfg via Sub_4C3500.
	if legacy.Get_nox_game_showOptions_4AA6B0().Func()() == 0 {
		t.Fatalf("showOptions_4AA6B0 failed")
	}
	optRoot := legacy.Get_dword_5d4594_1309720()
	if b341 := optRoot.ChildByID(341); b341 != nil {
		optRoot.Func94(&WindowEvent0x4007{Win: b341})
	}
	if got := sub_4AAA10(); got != 1 {
		t.Fatalf("sub_4AAA10 = %d, want 1", got)
	}
	_ = legacy.Sub_4C3500()

	// sub_4C3A90 and sub_4CBE70: a2==23, a2!=16391, and a2==16391 with IDs 931, 932, 933, 971, 972, 973, other
	tmpCfg := t.TempDir()
	diffWriteFile(t, filepath.Join(tmpCfg, "default.cfg"), []byte("SPACE = Jump\n"))
	diffWriteFile(t, filepath.Join(tmpCfg, "nox.cfg"), []byte("SPACE = Jump\n"))
	setupDiffDataDir(t, tmpCfg)

	for _, fn := range []func(int, int, unsafe.Pointer, int) int{sub_4C3A90, sub_4CBE70} {
		if got := fn(0, 23, nil, 0); got != 1 {
			t.Fatalf("a2==23 returned %d, want 1", got)
		}
		if got := fn(0, 999, nil, 0); got != 0 {
			t.Fatalf("a2==999 returned %d, want 0", got)
		}
		for _, id := range []uint{931, 932, 933, 971, 972, 973, 999} {
			bw := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
			bw.SetID(id)
			if got := fn(0, 16391, unsafe.Pointer(bw.C()), 0); got != 0 {
				t.Fatalf("id=%d returned %d, want 0", id, got)
			}
		}
	}

	// gui_video_adv.go: NewGUIAdvOptsOn, GUIAdvVideoOptsLoad, proc events
	setupDiffDataDir(t, diffDataPath(t))
	var parentEvents int
	advPar := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		parentEvents++
		return nil
	})
	// Add a temporary default-only option so opt.Def branch in nox_client_advVideoOptsLoad is also covered
	c.guiAdv.Init(c)
	c.guiAdv.noxVideoAdvList = append(c.guiAdv.noxVideoAdvList, &videoOpt{
		ID:   2090,
		Text: "DefaultOnly",
		Def:  true,
	})
	c.guiAdv.noxVideoAdvOpts[2090] = c.guiAdv.noxVideoAdvList[len(c.guiAdv.noxVideoAdvList)-1]

	c.NewGUIAdvOptsOn(advPar)
	c.GUIAdvVideoOptsLoad()

	advRoot := c.guiAdv.nox_win_advVideoOpts_1522600
	if advRoot == nil {
		t.Fatalf("expected advVideoOpts window")
	}

	// Default event -> nil
	if resp := advRoot.Func94(gui.WindowFocus(true)); resp != nil {
		t.Fatalf("expected nil for WindowFocus")
	}
	// Hover event 0x4005 -> 1
	if resp := advRoot.Func94(&WindowEvent0x4005{Win: advRoot}); gui.EventRespInt(resp) != 1 {
		t.Fatalf("expected 1 for 0x4005")
	}

	// Click events 0x4007 for every branch:
	// 2010 (always enabled), 2033 (textured floors), 2099 (detect best + parent notify),
	// 2051 (Toggle func), 2012 (EngineFlag), 2020 (Bool + Sub_49B3C0), 2040 (Bool + renderGUI sync),
	// 2016 (CFlag), 9999 (unknown ID)
	noxflags.UnsetEngine(noxflags.EngineSoftShadowEdge)
	clickIDs := []uint{2010, 2033, 2099, 2051, 2012, 2020, 2040, 2016, 9999}
	for _, id := range clickIDs {
		btn := advRoot.ChildByID(id)
		if btn == nil {
			btn = c.GUI.NewWindowRaw(advRoot, gui.StatusEnabled, 0, 0, 10, 10, nil)
			btn.SetID(id)
		}
		advRoot.Func94(&WindowEvent0x4007{Win: btn})
	}
	if parentEvents == 0 {
		t.Fatalf("expected 2099 click to notify parent window")
	}
	if !legacyUnlockSurface {
		t.Fatalf("expected 2010 to keep legacyUnlockSurface=true")
	}
	_ = noxfont.LargeName
}
