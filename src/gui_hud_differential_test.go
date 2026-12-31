package opennox

import (
	"context"
	"image"
	"image/color"
	"log/slog"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/platform"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialGUIConsole(t *testing.T) {
	_, c := setupDiffServerClient(t)
	setupDiffGUIRender(t, c, 640, 480)
	setupDiffInput(t, c)
	c.ctrl.Reset()

	// Snapshot and restore global guiCon state
	origRoot := guiCon.root
	origScroll := guiCon.scrollbox
	origInput := guiCon.input
	origPass := guiCon.password
	origWants := guiCon.wantsPass
	origEnabled := guiCon.enabled
	origTranslucent := guiCon.translucent
	origStrMan := strMan
	t.Cleanup(func() {
		guiCon.root = origRoot
		guiCon.scrollbox = origScroll
		guiCon.input = origInput
		guiCon.password = origPass
		guiCon.wantsPass = origWants
		guiCon.enabled = origEnabled
		guiCon.translucent = origTranslucent
		strMan = origStrMan
	})
	saveMemmapBytes(t, 0x5D4594, 833704, 8)
	saveMemmapBytes(t, 0x5D4594, 833744, 8)

	// Load real strings and fonts so PrintOrError / console messages resolve
	setupDiffDataDir(t, diffDataPath(t))
	_ = strMan.ReadFile(datapath.Data("nox.csf"))
	noxConsole.Localize(strMan)
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts: %v", err)
	}
	t.Cleanup(c.r.Fonts.Free)

	if legacy.GetConsole() != noxConsole {
		t.Fatalf("legacy.GetConsole() mismatch")
	}

	// Init console widgets
	root := guiCon.Init(image.Pt(640, 480))
	if root == nil || guiCon.scrollbox == nil || guiCon.input == nil {
		t.Fatalf("guiCon.Init failed")
	}

	// Exercise root Func93 and all Draw branches
	if resp := root.Func93(gui.WindowFocus(true)); resp != nil {
		t.Fatalf("expected nil from console root Func93")
	}
	// Draw: translucent=true with opaque black background
	guiCon.translucent = true
	root.Flags &^= gui.StatusImage
	root.DrawData().SetBackgroundColor(color.Black)
	root.Draw()
	// Draw: translucent=false with opaque black background
	guiCon.translucent = false
	root.Draw()
	// Draw: transparent background (alpha==0)
	root.DrawData().SetBackgroundColor(color.Transparent)
	root.Draw()
	// Draw: StatusImage branch
	root.Flags |= gui.StatusImage
	root.Draw()
	root.Flags &^= gui.StatusImage
	root.DrawData().SetBackgroundColor(color.Black)

	// ReloadColors covers root, scrollbox (including scrollbar & up/down buttons), and input
	guiCon.ReloadColors()

	// Enable, Enabled, Handle, consoleLogColor, Print, Printf, PrintOrError, Clear
	guiCon.Enable(false)
	if guiCon.Enabled(context.Background(), slog.LevelError) {
		t.Fatalf("expected disabled console handler")
	}
	if err := guiCon.Handle(context.Background(), slog.NewRecord(time.Now(), slog.LevelError, "ignored", 0)); err != nil {
		t.Fatalf("Handle(disabled) err: %v", err)
	}

	guiCon.Enable(true)
	if guiCon.Enabled(context.Background(), slog.LevelInfo) {
		t.Fatalf("expected Info below min level Warn")
	}
	if !guiCon.Enabled(context.Background(), slog.LevelWarn) {
		t.Fatalf("expected Warn enabled")
	}
	if err := guiCon.Handle(context.Background(), slog.NewRecord(time.Now(), slog.LevelWarn, "warn msg", 0)); err != nil {
		t.Fatalf("Handle(Warn) err: %v", err)
	}
	if err := guiCon.Handle(context.Background(), slog.NewRecord(time.Now(), slog.LevelError, "err msg", 0)); err != nil {
		t.Fatalf("Handle(Error) err: %v", err)
	}

	// Verify all consoleLogColor cases
	colorTests := []struct {
		lvl  slog.Level
		want console.Color
	}{
		{slog.LevelDebug, console.ColorDarkGrey},
		{slog.LevelInfo, console.ColorLightGrey},
		{slog.LevelWarn, console.ColorYellow},
		{slog.LevelError, console.ColorRed},
		{slog.Level(99), console.ColorLightYellow},
	}
	for _, tc := range colorTests {
		if got := consoleLogColor(tc.lvl); got != tc.want {
			t.Fatalf("consoleLogColor(%v) = %v, want %v", tc.lvl, got, tc.want)
		}
	}

	guiCon.Printf(console.ColorWhite, "hello %d", 42)
	guiCon.PrintOrError(console.ColorWhite, "explicit")
	guiCon.PrintOrError(console.ColorRed, "")
	guiCon.Clear()

	// Visibility, Hide, Toggle, Password flow
	// Initially root has flags 0x38 (StatusHidden=0x10 is set!)
	if nox_gui_console_flagXxx_451410() != 0 {
		t.Fatalf("expected console hidden flag initially")
	}
	if nox_gui_console_Hide_4512B0() != 0 {
		t.Fatalf("expected Hide()=false when already hidden")
	}

	// Toggle open (no password)
	guiCon.ResetPass()
	guiCon.Toggle()
	if nox_gui_console_flagXxx_451410() != 1 {
		t.Fatalf("expected console shown after Toggle")
	}
	if c.GUI.Focused() != guiCon.input {
		t.Fatalf("expected input focused after Toggle")
	}
	// Toggle closed -> calls Hide() with focused == input
	guiCon.Toggle()
	if nox_gui_console_flagXxx_451410() != 0 {
		t.Fatalf("expected console hidden after second Toggle")
	}
	if c.GUI.Focused() != nil {
		t.Fatalf("expected focus cleared on Hide")
	}

	// SetPass & Toggle open with password
	guiCon.SetPass("")
	guiCon.SetPass("secret")
	guiCon.Toggle()
	if !guiCon.wantsPass {
		t.Fatalf("expected wantsPass=true when password is set")
	}

	// Helper to set console input text via event 0x401e
	setInputText := func(s string) {
		cstr, free := alloc.CString16(s)
		defer free()
		guiCon.input.Func94(gui.AsWindowEvent(0x401e, uintptr(unsafe.Pointer(cstr)), 0))
	}

	// Enter: Field_1044 != 0 early return
	wd := (*gui.EntryFieldData)(guiCon.input.WidgetData)
	wd.Field_1044 = 1
	guiCon.nox_gui_console_Enter_450FD0()
	wd.Field_1044 = 0

	// Enter: wrong password then right password
	setInputText("wrong")
	guiCon.nox_gui_console_Enter_450FD0()
	if !guiCon.wantsPass {
		t.Fatalf("expected wantsPass still true after wrong password")
	}
	setInputText("secret")
	guiCon.nox_gui_console_Enter_450FD0()
	if guiCon.wantsPass {
		t.Fatalf("expected wantsPass cleared after right password")
	}

	// Enter: empty command
	setInputText("")
	guiCon.nox_gui_console_Enter_450FD0()

	// Enter: non-empty command with EngineReplayWrite
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	setInputText("clear")
	guiCon.nox_gui_console_Enter_450FD0()
	noxflags.UnsetEngine(noxflags.EngineReplayWrite)

	// inputProc: ToggleConsole key, Esc, Enter, and fallback edit proc
	toggleKey := keybind.KeyF1
	c.ctrl.bindings = &CtrlEventBinding{
		keys:   []keybind.Key{toggleKey},
		events: []keybind.Event{keybind.EventToggleConsole},
	}
	guiCon.inputProc(guiCon.input, gui.WindowKeyPress{Key: toggleKey, Pressed: false})
	guiCon.inputProc(guiCon.input, gui.WindowKeyPress{Key: toggleKey, Pressed: true})
	guiCon.inputProc(guiCon.input, gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: false})
	guiCon.inputProc(guiCon.input, gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true})
	guiCon.inputProc(guiCon.input, gui.WindowKeyPress{Key: keybind.KeyEnter, Pressed: false})
	guiCon.inputProc(guiCon.input, gui.WindowKeyPress{Key: keybind.KeyEnter, Pressed: true})
	guiCon.inputProc(guiCon.input, gui.WindowFocus(true))

	// Console commands: clear, lock, unlock (both valid and invalid arg counts)
	if guiCon.cmdClear(context.Background(), noxConsole, []string{"extra"}) {
		t.Fatalf("cmdClear with extra args should fail")
	}
	if !guiCon.cmdClear(context.Background(), noxConsole, nil) {
		t.Fatalf("cmdClear with 0 args should succeed")
	}
	if guiCon.cmdLock(context.Background(), noxConsole, nil) {
		t.Fatalf("cmdLock with 0 args should fail")
	}
	if !guiCon.cmdLock(context.Background(), noxConsole, []string{"pw123"}) {
		t.Fatalf("cmdLock with 1 arg should succeed")
	}
	if guiCon.password != "pw123" {
		t.Fatalf("expected password pw123, got %q", guiCon.password)
	}
	if guiCon.cmdUnlock(context.Background(), noxConsole, []string{"extra"}) {
		t.Fatalf("cmdUnlock with extra args should fail")
	}
	if !guiCon.cmdUnlock(context.Background(), noxConsole, nil) {
		t.Fatalf("cmdUnlock with 0 args should succeed")
	}
	if guiCon.password != "" || guiCon.wantsPass {
		t.Fatalf("expected password cleared after unlock")
	}
}

func TestDifferentialGUIFPS(t *testing.T) {
	_, c := setupDiffServerClient(t)
	setupDiffGUIRender(t, c, 640, 480)

	origPing := noxPerfmon.ping
	t.Cleanup(func() {
		noxPerfmon.ping = origPing
		c.r.Fonts.Free()
	})

	var fps guiFPS
	// Missing GuiFps.wnd -> returns 0
	setupDiffDataDir(t, t.TempDir())
	if got := fps.initGuiFPS(c.r.NoxRender, c.GUI); got != 0 {
		t.Fatalf("initGuiFPS with missing file = %d, want 0", got)
	}

	// Real GuiFps.wnd + fonts
	setupDiffDataDir(t, diffDataPath(t))
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts: %v", err)
	}
	if got := fps.initGuiFPS(c.r.NoxRender, c.GUI); got != 1 {
		t.Fatalf("initGuiFPS = %d, want 1", got)
	}

	// Toggle show/hide
	fps.sub_470A60() // enabled=true -> ShowModal
	if fps.win.GetFlags().IsHidden() {
		t.Fatalf("expected fps window visible after sub_470A60")
	}
	fps.sub_470A60() // enabled=false -> Hide
	if !fps.win.GetFlags().IsHidden() {
		t.Fatalf("expected fps window hidden after second sub_470A60")
	}

	// Draw with all bar levels (0, 1, 2, >=3), tick update, wraparound, and all 3 ping colors
	fps.sub_470A80()
	fps.dword1090256 = 10
	fps.dword147864 = 10
	fps.dword1090268 = platformTicks() - 100
	fps.dword1090252 = 2 // next increment wraps to 0 and increments dword1090248
	fps.arr1090184[2] = 1
	fps.arr1090184[3] = 2
	fps.arr1090184[4] = 3

	for _, ping := range []time.Duration{
		100 * time.Millisecond, // green
		300 * time.Millisecond, // yellow
		600 * time.Millisecond, // red
	} {
		noxPerfmon.ping = ping
		fps.win.Draw()
	}
	if fps.dword1090260 <= 0 {
		t.Fatalf("expected positive computed FPS, got %d", fps.dword1090260)
	}
}

func TestDifferentialGUIPerfmon(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffGUIRender(t, c, 640, 480)
	s.NetList.Init()

	t.Cleanup(func() {
		s.Players.ResetAll()
		c.r.Fonts.Free()
	})
	saveMemmapBytes(t, 0x85B3FC, 120, 4)

	setupDiffDataDir(t, diffDataPath(t))
	_ = s.Strings().ReadFile(datapath.Data("nox.csf"))
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts: %v", err)
	}

	var m Perfmon
	// Disabled -> early return
	m.enabled = false
	c.DrawPerfmon(&m)
	if m.cnt != 0 {
		t.Fatalf("expected cnt unchanged when disabled")
	}

	// Set up host player (index 31) and remote muted player (index 1)
	hostPl := s.Players.NewRaw(server.HostPlayerIndex)
	hostPl.PlayerInd = server.HostPlayerIndex
	hostPl.SetName("HostPl")
	hostPl.Field3680 &^= 8

	remPl := s.Players.NewRaw(1)
	remPl.PlayerInd = 1
	remPl.SetName("MutedPl")
	remPl.Field3680 |= 8

	// Ensure NetStr host stream exists
	if _, err := s.NetStr.NewClient(&netstr.Options{BufferSize: 2048}); err != nil {
		t.Fatalf("NetStr.NewClient: %v", err)
	}

	// First draw: trigger FPS recompute, clamp cur > perfmonSz in bandwidth, ping, profClient, profServer,
	// and exercise all 3 ping color buckets & all 3 FPS color buckets.
	m.enabled = true
	m.cnt = 10
	m.nextCnt = 10
	m.prevTicks = platform.Ticks() - 100*time.Millisecond
	m.packetSizeCli = 500
	m.ping = 800 * time.Millisecond
	m.profClient = 200 * time.Millisecond
	m.profServer = 200 * time.Millisecond
	m.pingHistory[1] = 50  // green (<100)
	m.pingHistory[2] = 200 // yellow (100..349)
	m.pingHistory[3] = 400 // red (>=350)
	m.fpsHistory[1] = 5    // red (<10)
	m.fpsHistory[2] = 15   // yellow (10..19)
	m.fpsHistory[3] = 25   // green (>=20)

	c.DrawPerfmon(&m)
	if m.cnt != 11 || m.fps <= 0 {
		t.Fatalf("expected cnt=11 and positive fps, got cnt=%d fps=%d", m.cnt, m.fps)
	}

	// Second draw: unclamped values (<= perfmonSz)
	m.packetSizeCli = 10
	m.ping = 50 * time.Millisecond
	m.profClient = 10 * time.Millisecond
	m.profServer = 10 * time.Millisecond
	c.DrawPerfmon(&m)
	if m.cnt != 12 {
		t.Fatalf("expected cnt=12, got %d", m.cnt)
	}
}
