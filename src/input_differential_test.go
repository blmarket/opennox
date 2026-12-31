package opennox

import (
	"image"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/funcptr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type diffSeatInput struct{}

func (diffSeatInput) InputTick()                                             {}
func (diffSeatInput) ReplaceInputs(seat.InputConfig) seat.InputConfig        { return seat.InputConfig{} }
func (diffSeatInput) OnInput(func(ev seat.InputEvent))                       {}
func (diffSeatInput) SetTextInput(bool)                                      {}

func setupDiffInput(t *testing.T, c *Client) {
	t.Helper()
	c.Inp = input.New(diffQuietLogger(), diffSeatInput{}, false, 1)
	c.Inp.NextEventSeq() // advance inputSeq from 0 to 1 so first button event gets non-zero seq
}

func TestDifferentialInputHelpersAndConfigMenus(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffInput(t, c)
	s.NetList.Init()

	origKB := keyBinding
	origInDraw := c.inDraw1
	origCurPl := legacy.Get_dword_8531A0_2576()
	t.Cleanup(func() {
		keyBinding = origKB
		c.inDraw1 = origInDraw
		legacy.Set_dword_8531A0_2576(origCurPl)
		inputClearKeyTimeouts()
		s.Players.ResetAll()
	})
	keyBinding = keybind.New(s.Strings())
	saveMemmapBytes(t, 0x5D4594, 1047916, 4)
	saveMemmapBytes(t, 0x5D4594, 1096672, 4)
	saveMemmapBytes(t, 0x5D4594, 1193108, 4)

	// Timeouts & legacy timeout helpers
	inputClearKeyTimeouts()
	s.SetFrame(50)
	if !sub_416120(5) {
		t.Fatalf("expected sub_416120(5) true initially")
	}
	sub_416150(5, 50)
	if sub_416120(5) {
		t.Fatalf("expected sub_416120(5) false when ts == frame")
	}
	sub_416150(5, 0)
	if !sub_416120(5) {
		t.Fatalf("expected sub_416120(5) true after ts=0 delete")
	}
	sub_416150(6, 50)
	sub_416170(6)
	if !sub_416120(6) {
		t.Fatalf("expected sub_416120(6) true after sub_416170 delete")
	}

	inputSetKeyTimeoutLegacy(7)
	if inputKeyCheckTimeoutLegacy(7, 10) {
		t.Fatalf("expected legacy timeout check false immediately")
	}
	s.SetFrame(65)
	if !inputKeyCheckTimeoutLegacy(7, 10) {
		t.Fatalf("expected legacy timeout check true after dt")
	}

	inputSetKeyTimeout(keybind.EventJump)
	if inputKeyCheckTimeout(keybind.EventJump, 10) {
		t.Fatalf("expected new timeout check false immediately")
	}
	s.SetFrame(80)
	if !inputKeyCheckTimeout(keybind.EventJump, 10) {
		t.Fatalf("expected new timeout check true after dt")
	}

	// Memmap helpers: nox_xxx_guiSpellTest_45D9C0 & nox_xxx_guiCursor_477600
	*memmap.PtrUint32(0x5D4594, 1047916) = 1
	if !nox_xxx_guiSpellTest_45D9C0() {
		t.Fatalf("expected guiSpellTest true")
	}
	*memmap.PtrUint32(0x5D4594, 1096672) = 3
	if nox_xxx_guiCursor_477600() != 3 {
		t.Fatalf("expected guiCursor 3")
	}

	// Mouse pos, reset, freeKeyboard, initInput
	c.Inp.SetMouseBounds(image.Rect(0, 0, 640, 480))
	nox_client_setMousePos_430B10(123, 234)
	if got := c.Inp.GetMousePos(); got != image.Pt(123, 234) {
		t.Fatalf("mouse pos = %v, want (123,234)", got)
	}
	nox_input_reset_430140(0)
	c.inDraw1 = true
	nox_xxx_freeKeyboard_430210()
	if c.inDraw1 {
		t.Fatalf("expected inDraw1 false after freeKeyboard")
	}
	if err := nox_xxx_initInput_430190(); err != nil {
		t.Fatalf("nox_xxx_initInput_430190: %v", err)
	}

	// Keybind title & event lookup
	spaceTitle := keybind.KeySpace.Title(c.Strings())
	if got := nox_xxx_keybind_nameByTitle_42E960(spaceTitle); got != keybind.KeySpace {
		t.Fatalf("nameByTitle(%q) = %v, want KeySpace", spaceTitle, got)
	}
	ev := keyBinding.EventByCode(keybind.EventJump)
	if got := nox_xxx_bindevent_bindNameByTitle_42EA40(ev.Title); got == nil || got.Event != keybind.EventJump {
		t.Fatalf("bindNameByTitle(%q) = %v", ev.Title, got)
	}

	// sub_4C3B70, sub_4CBBF0, sub_4C3CB0, sub_4CBF40 (with 0, 1, and 2 distinct keys per event)
	tmpDir := t.TempDir()
	datapath.SetData(tmpDir)
	diffWriteFile(t, filepath.Join(tmpDir, "default.cfg"), []byte("SPACE = Jump\nJ = Jump\n"))
	sub_4C3CB0()
	sub_4CBF40()
	// Also test directly with 2 distinct bindings
	c.ctrl.Reset()
	c.ctrl.addBinding(&CtrlEventBinding{keys: []keybind.Key{keybind.KeySpace}, events: []keybind.Event{keybind.EventJump}})
	c.ctrl.addBinding(&CtrlEventBinding{keys: []keybind.Key{keybind.KeyJ}, events: []keybind.Event{keybind.EventJump}})
	sub_4C3B70()
	sub_4CBBF0()

	// nox_client_processInput_4308A0: idle > 2700 ticks in online non-quest mode (client and host)
	for i := 0; i < 2705; i++ {
		c.Inp.Tick()
	}
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameOnline)
	c.nox_client_processInput_4308A0() // !GameHost

	noxflags.SetGame(noxflags.GameHost)
	pl := s.Players.ResetInd(ntype.PlayerInd(server.HostPlayerIndex))
	pl.Active = 1
	legacy.Set_dword_8531A0_2576(pl)
	c.nox_client_processInput_4308A0() // GameHost with curPlayer != nil
}

func TestDifferentialInput42D220AndChords(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffInput(t, c)
	s.NetList.Init()

	origWinSz := videoGetWindowSize()
	origCurPl := legacy.Get_dword_8531A0_2576()
	origPlayerClass := clientPlayerInfo().PlayerClass()
	t.Cleanup(func() {
		videoSetWindowSize(origWinSz)
		legacy.Set_dword_8531A0_2576(origCurPl)
		clientPlayerInfo().PlayerClassVal = byte(origPlayerClass)
		c.GUI.Focus(nil)
		s.Players.ResetAll()
	})
	saveMemmapBytes(t, 0x5D4594, 747844, 4)

	videoSetWindowSize(image.Pt(640, 480))
	pl := s.Players.ResetInd(ntype.PlayerInd(server.HostPlayerIndex))
	pl.Active = 1
	legacy.Set_dword_8531A0_2576(pl)

	// Press KeyA and KeyB; keep KeyC released; set mouse left down; set joystick bitmask
	c.Inp.InputEvent(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: true})
	c.Inp.InputEvent(&seat.KeyboardEvent{Key: keybind.KeyB, Pressed: true})
	c.Inp.Tick()
	c.Inp.SetMouseState(seat.MouseButtonLeft, input.NOX_MOUSE_LEFT_DOWN)
	c.Inp.SetMouseState(seat.MouseButtonRight, 0)

	h := c.ctrl
	h.Reset()
	// Focused GUI window -> keyboard bindings break early
	focusWin := c.GUI.NewWindowRaw(nil, 0, 0, 0, 50, 50, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return gui.RawEventResp(1)
	})
	c.GUI.Focus(focusWin)
	h.addBinding(&CtrlEventBinding{keys: []keybind.Key{keybind.KeyA}, events: []keybind.Event{keybind.EventJump}})
	if got := h.nox_xxx_input_42D220_A(c.Inp); got != nil {
		t.Fatalf("expected nil binding when GUI has focus")
	}
	c.GUI.Focus(nil)

	// Test keyboard released, mouse blocked/allowed, joystick blocked/allowed, and chord disambiguation
	// Joystick key: keybind.KeyJoyBase (0x20000) -> bit (1 << 0) = 1
	joyKey := keybind.Key(0x20000)
	h.Reset()
	h.flags750956 = true // blocks joystick
	h.addBinding(&CtrlEventBinding{keys: []keybind.Key{joyKey}, events: []keybind.Event{keybind.EventJump}})
	if got := h.nox_xxx_input_42D220_A(c.Inp); got != nil {
		t.Fatalf("expected joystick binding blocked when flags750956=true")
	}

	h.Reset()
	h.flags750956 = false
	*memmap.PtrUint32(0x5D4594, 747844) = 1 // bit 0 set -> joyKey passes
	// Add bindings (note: addBinding prepends, 42D220_A reverses again):
	// 1. Released keyboard key -> breaks on IsReleased
	h.addBinding(&CtrlEventBinding{keys: []keybind.Key{keybind.KeyC}, events: []keybind.Event{keybind.EventJump}})
	// 2. Mouse right (state=0) -> breaks on MouseAction == true
	h.addBinding(&CtrlEventBinding{keys: []keybind.Key{keybind.Key(0x10002)}, events: []keybind.Event{keybind.EventAction}})
	// 3. Mouse left (state=DOWN) -> passes MouseAction == false
	h.addBinding(&CtrlEventBinding{keys: []keybind.Key{keybind.Key(0x10000)}, events: []keybind.Event{keybind.EventAction}})
	// 4. Joystick active -> passes
	h.addBinding(&CtrlEventBinding{keys: []keybind.Key{joyKey}, events: []keybind.Event{keybind.EventToggleMap}})
	// 5. Chord disambiguation: [KeyA] (1 key), [KeyA, KeyB] (2 keys), [KeyA] (1 key)
	// Ensures both len(it1) < len(it2) -> it1.flag22=false AND len(it1) >= len(it2) -> it2.flag22=false AND !it1.flag22 skip!
	bShort1 := &CtrlEventBinding{keys: []keybind.Key{keybind.KeyA}, events: []keybind.Event{keybind.EventJump}}
	bChord := &CtrlEventBinding{keys: []keybind.Key{keybind.KeyA, keybind.KeyB}, events: []keybind.Event{keybind.EventMoveForward}}
	bShort2 := &CtrlEventBinding{keys: []keybind.Key{keybind.KeyA}, events: []keybind.Event{keybind.EventToggleGUI}}
	h.addBinding(bShort2)
	h.addBinding(bChord)
	h.addBinding(bShort1)

	s.SetFrame(42)
	h.nox_xxx_input_42D220(c.Inp)
	if !bChord.flag22 || bShort1.flag22 || bShort2.flag22 {
		t.Fatalf("chord disambiguation failed: bChord=%v bShort1=%v bShort2=%v", bChord.flag22, bShort1.flag22, bShort2.flag22)
	}
	if bChord.frame != 42 {
		t.Fatalf("expected bChord.frame == 42, got %d", bChord.frame)
	}
}

func TestDifferentialInputCursorUpdateSprites(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffInput(t, c)
	s.NetList.Init()

	origPlayState := gameGetPlayState()
	origCurPl := legacy.Get_dword_8531A0_2576()
	origSpriteCursor := legacy.Get_nox_client_spriteUnderCursorXxx_1096644()
	origInvMode := inputCursorInvMode
	origShopMode := inputCursorShopMode
	origHoverWin := inputCursorHoverWin
	origDrag := c.dragndropItem
	origPri := legacy.Nox_client_mousePriKey_430AF0()
	t.Cleanup(func() {
		gameSetPlayState(origPlayState)
		legacy.Set_dword_8531A0_2576(origCurPl)
		legacy.Set_nox_client_spriteUnderCursorXxx_1096644(origSpriteCursor)
		inputCursorInvMode = origInvMode
		inputCursorShopMode = origShopMode
		inputCursorHoverWin = origHoverWin
		c.dragndropItem = origDrag
		legacy.Sub_430AA0(origPri)
		s.Players.ResetAll()
		c.GUI.DestroyAll()
	})

	saveMemmapBytes(t, 0x852978, 8, 8)
	saveMemmapBytes(t, 0x5D4594, 1064940, 4)
	saveMemmapBytes(t, 0x5D4594, 1064944, 4)
	saveMemmapBytes(t, 0x5D4594, 1096672, 4)
	saveMemmapBytes(t, 0x587000, 136384, 32)

	states := []int{0, 0, 0, 0}

	// Early return 1: playState != 3
	gameSetPlayState(0)
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	gameSetPlayState(3)

	// Early return 2: memmap 1064940 != 0
	*memmap.PtrUint32(0x5D4594, 1064940) = 1
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	*memmap.PtrUint32(0x5D4594, 1064940) = 0

	// Early return 3: playerAnimCheck != 0 (ptr at 0x852978+8 is nil)
	*memmap.PtrPtr(0x852978, 8) = nil
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)

	// Set non-nil player drawable with field at offset 276 == 0 -> playerAnimCheck == 0
	plDr, freePlDr := alloc.New(client.Drawable{})
	t.Cleanup(freePlDr)
	*memmap.PtrPtr(0x852978, 8) = unsafe.Pointer(plDr)

	// Early return 4: game pause flag
	noxflags.SetGame(noxflags.GamePause)
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	noxflags.UnsetGame(noxflags.GamePause)

	// Early return 5: guiCursor != 0
	*memmap.PtrUint32(0x5D4594, 1096672) = 1
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	*memmap.PtrUint32(0x5D4594, 1096672) = 0

	// Early return 6: clientIsObserver != 0
	pl := s.Players.ResetInd(ntype.PlayerInd(server.HostPlayerIndex))
	pl.Active = 1
	pl.Field3680 = 1
	legacy.Set_dword_8531A0_2576(pl)
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	pl.Field3680 = 0

	// Inv mode 5 (Identify) & 6 (Repair)
	inputCursorInvMode = func() int { return 5 }
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	if c.Nox_client_getCursorType() != gui.CursorIdentify {
		t.Fatalf("expected CursorIdentify, got %v", c.Nox_client_getCursorType())
	}
	inputCursorInvMode = func() int { return 6 }
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	if c.Nox_client_getCursorType() != gui.CursorRepair {
		t.Fatalf("expected CursorRepair, got %v", c.Nox_client_getCursorType())
	}
	inputCursorInvMode = origInvMode // restore default (0)

	// sprite == nil with shop mode 2 (Buy), 3 (Sell), and default (0)
	legacy.Set_nox_client_spriteUnderCursorXxx_1096644(nil)
	inputCursorShopMode = func() int { return 2 }
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	if c.Nox_client_getCursorType() != gui.CursorBuy {
		t.Fatalf("expected CursorBuy, got %v", c.Nox_client_getCursorType())
	}
	inputCursorShopMode = func() int { return 3 }
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	if c.Nox_client_getCursorType() != gui.CursorSell {
		t.Fatalf("expected CursorSell, got %v", c.Nox_client_getCursorType())
	}
	inputCursorShopMode = origShopMode
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)

	// Prepare sprite and viewport
	dr, freeDr := alloc.New(client.Drawable{})
	t.Cleanup(freeDr)
	legacy.Set_nox_client_spriteUnderCursorXxx_1096644(dr)
	c.Viewport().World.Max = image.Pt(100, 100)
	dr.PosVec = image.Pt(110, 110) // dist^2 = 200 < 75*75

	// Setup rect50 (136384) and rect52 (136400) for v47 == v46
	r50 := unsafe.Slice((*int32)(memmap.PtrOff(0x587000, 136384)), 4)
	r50[0], r50[1], r50[2], r50[3] = 10, 10, 30, 30
	r52 := unsafe.Slice((*int32)(memmap.PtrOff(0x587000, 136400)), 4)
	r52[0], r52[1], r52[2], r52[3] = 40, 40, 60, 60

	// Branch 1 GUI window loop:
	// - hidden top window (skipped)
	// - hover window v46 with mpos in rect50, in rect52, and outside both (returns early because Nox_xxx_wnd_46C2A0 == 0 != 1)
	// - child window with hidden parent (Nox_xxx_wnd_46C2A0 == 1 -> breaks)
	c.Inp.SetMouseBounds(image.Rect(0, 0, 640, 480))
	c.GUI.DestroyAll()
	wHover := c.GUI.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
	_ = c.GUI.NewWindowRaw(nil, gui.StatusHidden, 0, 0, 100, 100, nil) // hidden window skipped
	inputCursorHoverWin = func() *gui.Window { return wHover }

	// 1a. mpos outside rect50 & rect52 -> hits Nox_xxx_wnd_46C2A0(wHover) != 1 -> return
	dr.ObjClass = 0x80000000
	c.ChangeMousePos(image.Pt(80, 80), true)
	c.Nox_client_setCursorType(gui.CursorMoveArrow)
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	if c.Nox_client_getCursorType() != gui.CursorMoveArrow {
		t.Fatalf("expected early return under non-rect window")
	}

	// 1b. mpos in rect50 -> v63=true, break -> item pickup with tooltip + Coop -> CursorPickup + click pickup!
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeCoop)
	legacy.Sub_430AA0(0)
	c.ChangeMousePos(image.Pt(20, 20), true)
	states[0] = legacy.Nox_xxx_cursor_430B00()
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	if c.Nox_client_getCursorType() != gui.CursorPickup || states[0] != 0 {
		t.Fatalf("expected CursorPickup and states[0]==0, got cursor=%v state=%d", c.Nox_client_getCursorType(), states[0])
	}

	// 1c. mpos in rect52 -> v63=true, break -> item far (>= 75*75) -> CursorPickupFar
	dr.PosVec = image.Pt(300, 300)
	c.ChangeMousePos(image.Pt(50, 50), true)
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	if c.Nox_client_getCursorType() != gui.CursorPickupFar {
		t.Fatalf("expected CursorPickupFar, got %v", c.Nox_client_getCursorType())
	}

	// 1d. Close item, non-Coop/non-Quest + Sub_57B450 == 0 -> CursorCaution
	// Sub_57B450 returns 0 when player is Warrior (0) and item is a spellbook/wand/etc., or Glyph type!
	// Even simpler: set sprite TypeIDVal to Glyph (after caching Glyph=1) or Class=0x80000000 & SubClass & Warrior
	// Let's set memmap Glyph type ID at 0x5D4594+2523880 = 999 and dr.TypeIDVal = 999 so Sub_57B450 returns 0!
	saveMemmapBytes(t, 0x5D4594, 2523880, 4)
	*memmap.PtrUint32(0x5D4594, 2523880) = 999
	dr.TypeIDVal = 999
	dr.PosVec = image.Pt(110, 110)
	noxflags.ResetGame()
	c.ChangeMousePos(image.Pt(20, 20), true)
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	if c.Nox_client_getCursorType() != gui.CursorCaution {
		t.Fatalf("expected CursorCaution, got %v", c.Nox_client_getCursorType())
	}
	dr.TypeIDVal = 0

	// 1e. Top-level window with hidden parent -> Nox_xxx_wnd_46C2A0 == 1 -> breaks out of loop!
	// Also test Talk and Shop NPC cursors!
	c.GUI.DestroyAll()
	inputCursorHoverWin = origHoverWin
	hidPar := c.GUI.NewWindowRaw(nil, gui.StatusHidden, 0, 0, 100, 100, nil)
	topWin := c.GUI.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
	// Keep topWin in the root list while giving it a hidden parent so Nox_xxx_wnd_46C2A0(topWin) == 1
	parField := (*unsafe.Pointer)(unsafe.Add(topWin.C(), 396))
	*parField = hidPar.C()
	t.Cleanup(func() { *parField = nil })
	c.ChangeMousePos(image.Pt(20, 20), true)

	// Talk NPC: Class = 2, Flags70 = 0x10
	dr.ObjClass = 2
	dr.ObjSubClass = 0
	dr.Flags70Val = 0x10
	dr.PosVec = image.Pt(110, 110)
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	if c.Nox_client_getCursorType() != gui.CursorTalk {
		t.Fatalf("expected CursorTalk, got %v", c.Nox_client_getCursorType())
	}

	// Shop NPC: Class = 2, SubClass = 8, Flags70 = 0
	dr.ObjSubClass = 8
	dr.Flags70Val = 0
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	if c.Nox_client_getCursorType() != gui.CursorShop {
		t.Fatalf("expected CursorShop, got %v", c.Nox_client_getCursorType())
	}
	*parField = nil

	// Branch 2 (else): usable chest/door -> mimic == 0 lookup + CursorUse
	c.GUI.DestroyAll()
	*memmap.PtrUint32(0x5D4594, 1064944) = 0
	dr.ObjClass = 0x400000
	dr.ObjSubClass = 0x80
	dr.Flags70Val = 0
	dr.ObjFlags = 0x1000000
	dr.PosVec = image.Pt(110, 110)
	c.nox_xxx_cursorUpdate_46B740_sprites(false, states)
	if c.Nox_client_getCursorType() != gui.CursorUse {
		t.Fatalf("expected CursorUse, got %v", c.Nox_client_getCursorType())
	}
}

func TestDifferentialInputCursorUpdateGUI(t *testing.T) {
	_, c := setupDiffServerClient(t)
	setupDiffInput(t, c)

	origWinSz := videoGetWindowSize()
	origPlayState := gameGetPlayState()
	origGuiFlag := nox_client_gui_flag_815132
	t.Cleanup(func() {
		videoSetWindowSize(origWinSz)
		gameSetPlayState(origPlayState)
		nox_client_gui_flag_815132 = origGuiFlag
		c.GUI.WinYYY = nil
		c.GUI.ActiveXXX = nil
		c.GUI.Focus(nil)
		c.GUI.DestroyAll()
	})
	saveMemmapBytes(t, 0x5D4594, 1096672, 4)

	gameSetPlayState(0) // keep sprites pass fast
	videoSetWindowSize(image.Pt(200, 200))
	c.Inp.SetWinSize(image.Rect(0, 0, 200, 200))
	c.Inp.SetDrawWinSize(image.Pt(200, 200))
	c.Inp.SetMouseBounds(image.Rect(0, 0, 200, 200))

	// 1. nox_client_gui_flag_815132 != 0 -> CursorSelect vs 0 -> CursorMoveArrow
	nox_client_gui_flag_815132 = 1
	c.nox_xxx_cursorUpdate_46B740()
	if c.Nox_client_getCursorType() != gui.CursorSelect {
		t.Fatalf("expected CursorSelect when gui_flag != 0")
	}
	nox_client_gui_flag_815132 = 0
	c.nox_xxx_cursorUpdate_46B740()
	if c.Nox_client_getCursorType() != gui.CursorMoveArrow {
		t.Fatalf("expected CursorMoveArrow when gui_flag == 0")
	}

	// 2. Captured() != nil branch
	capCalls := 0
	childCalls := 0
	capWin := c.GUI.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
	capWin.SetFunc93(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		capCalls++
		return gui.RawEventResp(1)
	})
	capChild := c.GUI.NewWindowRaw(capWin, 0, 10, 10, 40, 40, nil)
	capChild.SetFunc93(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		childCalls++
		if ms, ok := ev.(*gui.WindowMouseState); ok && ms.State == input.NOX_MOUSE_RIGHT_DOWN {
			return gui.RawEventResp(1)
		}
		return nil
	})
	capWin.Capture(true)

	// 2a. Destroyed captured window -> child == nil -> continue
	capWin.Flags |= gui.StatusDestroyed
	c.Inp.SetMouseState(seat.MouseButtonLeft, input.NOX_MOUSE_LEFT_DOWN)
	c.nox_xxx_cursorUpdate_46B740()
	capWin.Flags &^= gui.StatusDestroyed

	// 2b. mpos inside capChild, left pressed with state==0 -> NOX_MOUSE_LEFT_PRESSED; right down handled by child; middle down bubbles to capWin
	capUnclaim := c.GUI.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
	capUnclaimChild := c.GUI.NewWindowRaw(capUnclaim, 0, 10, 10, 40, 40, nil)
	c.GUI.ActiveXXX = capChild
	c.Inp.InputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	c.Inp.Tick()
	if !c.Inp.IsMousePressed(seat.MouseButtonLeft) {
		t.Fatalf("expected IsMousePressed(Left) true after MouseButtonEvent")
	}
	c.ChangeMousePos(image.Pt(20, 20), true)
	c.Inp.SetMouseState(seat.MouseButtonLeft, 0)
	c.Inp.SetMouseState(seat.MouseButtonRight, input.NOX_MOUSE_RIGHT_DOWN)
	c.Inp.SetMouseState(seat.MouseButtonMiddle, input.NOX_MOUSE_MIDDLE_DOWN)
	c.nox_xxx_cursorUpdate_46B740()
	if childCalls == 0 || capCalls == 0 {
		t.Fatalf("expected capChild and capWin Func93 called: child=%d cap=%d", childCalls, capCalls)
	}
	capWin.Capture(false)

	capUnclaim.Capture(true)
	c.GUI.ActiveXXX = capUnclaimChild
	c.ChangeMousePos(image.Pt(150, 150), true) // leaves capUnclaimChild while captured -> hits IsChild leave event (18)
	c.Inp.SetMouseState(seat.MouseButtonLeft, 0)
	c.Inp.SetMouseState(seat.MouseButtonRight, input.NOX_MOUSE_RIGHT_DOWN)
	c.nox_xxx_cursorUpdate_46B740()
	c.ChangeMousePos(image.Pt(20, 20), true)
	c.Inp.SetMouseState(seat.MouseButtonRight, input.NOX_MOUSE_RIGHT_DOWN)
	c.nox_xxx_cursorUpdate_46B740()
	capUnclaim.Capture(false)
	c.Inp.InputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
	c.Inp.Tick()

	// 3. WinYYY != nil branch (movable dragging with parent clamping & screen clamping, DRAG_END, UP, default)
	dragPar := c.GUI.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
	dragWin := c.GUI.NewWindowRaw(dragPar, 4, 20, 20, 40, 40, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return gui.RawEventResp(1)
	})
	c.GUI.WinYYY = dragWin

	// 3a. Drag with positive dp exceeding parent size -> clamps dp.X = psz.X - end.X, dp.Y = psz.Y - end.Y
	c.Inp.InputEvent(&seat.MouseMoveEvent{Relative: true, Rel: types.Pointf{X: 200, Y: 200}})
	c.Inp.Tick()
	c.Inp.SetMouseState(seat.MouseButtonLeft, input.NOX_MOUSE_LEFT_PRESSED)
	c.nox_xxx_cursorUpdate_46B740()

	// 3b. Drag with negative dp below 0 -> clamps dp.X = -off.X, dp.Y = -off.Y
	c.Inp.InputEvent(&seat.MouseMoveEvent{Relative: true, Rel: types.Pointf{X: -200, Y: -200}})
	c.Inp.Tick()
	c.Inp.SetMouseState(seat.MouseButtonLeft, 0)
	c.nox_xxx_cursorUpdate_46B740()

	// 3c. Top-level movable window (par == nil) clamping off < 0 and end > vsz
	dragTop := c.GUI.NewWindowRaw(nil, 4, 10, 10, 50, 50, nil)
	c.GUI.WinYYY = dragTop
	// Move from (100,100) to (0,0) so GetMouseRel() == (-100,-100) -> off.X < 0 && off.Y < 0
	c.Inp.InputEvent(&seat.MouseMoveEvent{Relative: false, Pos: image.Pt(100, 100)})
	c.Inp.Tick()
	c.Inp.InputEvent(&seat.MouseMoveEvent{Relative: false, Pos: image.Pt(0, 0)})
	c.Inp.Tick()
	c.Inp.SetMouseState(seat.MouseButtonLeft, 0)
	c.nox_xxx_cursorUpdate_46B740()

	// Move from (0,0) to (199,199) so GetMouseRel() == (+199,+199) -> end.X > vsz.X && end.Y > vsz.Y
	c.Inp.InputEvent(&seat.MouseMoveEvent{Relative: false, Pos: image.Pt(199, 199)})
	c.Inp.Tick()
	c.Inp.SetMouseState(seat.MouseButtonLeft, 0)
	c.nox_xxx_cursorUpdate_46B740()

	// 3d. DRAG_END with mpos inside (ChildByPos != nil) and destroyed movable window (ChildByPos == nil && Flags.Has(4))
	dragTop.SetPos(image.Pt(10, 10))
	c.GUI.WinYYY = dragTop
	c.ChangeMousePos(image.Pt(20, 20), true)
	c.Inp.SetMouseState(seat.MouseButtonLeft, input.NOX_MOUSE_LEFT_DRAG_END)
	c.nox_xxx_cursorUpdate_46B740()

	dragDead := c.GUI.NewWindowRaw(nil, 4, 10, 10, 50, 50, nil)
	dragDead.Flags |= gui.StatusDestroyed
	c.GUI.WinYYY = dragDead
	c.ChangeMousePos(image.Pt(180, 180), true)
	c.Inp.SetMouseState(seat.MouseButtonLeft, input.NOX_MOUSE_LEFT_DRAG_END)
	c.nox_xxx_cursorUpdate_46B740()
	dragDead.Flags &^= gui.StatusDestroyed

	// 3e. NOX_MOUSE_LEFT_UP
	c.GUI.WinYYY = dragTop
	c.Inp.SetMouseState(seat.MouseButtonLeft, input.NOX_MOUSE_LEFT_UP)
	c.nox_xxx_cursorUpdate_46B740()
	if c.GUI.WinYYY != nil {
		t.Fatalf("expected WinYYY cleared after NOX_MOUSE_LEFT_UP")
	}

	// 3f. default mouse state on WinYYY
	c.GUI.WinYYY = dragTop
	c.Inp.SetMouseState(seat.MouseButtonLeft, input.NOX_MOUSE_LEFT_DOWN)
	c.nox_xxx_cursorUpdate_46B740()
	c.GUI.WinYYY = nil

	// 4. Normal branch: StackHead != nil (both v23 == nil and v23 != nil, plus v1.Flags.Has(0x200), plus hidden parent -> Nox_xxx_wnd_46C2A0 != 0)
	c.GUI.DestroyAll()
	c.GUI.ActiveXXX = nil
	stackWin := c.GUI.NewWindowRaw(nil, 0x200, 10, 10, 50, 50, nil)
	stackWin.StackPush()
	// mpos outside stackWin -> v23 == nil -> LABEL_113; also trigger GetDistSlow() -> v63=true!
	c.ChangeMousePos(image.Pt(150, 150), true)
	for i := 0; i < 12; i++ {
		c.Inp.Tick()
	}
	c.nox_xxx_cursorUpdate_46B740()
	// mpos inside stackWin (has flag 0x200) -> v1 becomes nil
	c.ChangeMousePos(image.Pt(20, 20), true)
	c.nox_xxx_cursorUpdate_46B740()
	stackWin.StackPop()

	// Hidden window on stack: v0 == nil && Nox_xxx_wnd_46C2A0(v1) != 0 -> v0 = v1
	hidStackPar := c.GUI.NewWindowRaw(nil, gui.StatusHidden, 0, 0, 100, 100, nil)
	hidStackWin := c.GUI.NewWindowRaw(nil, 0, 10, 10, 50, 50, nil)
	hidStackWin.SetParent(hidStackPar)
	hidStackWin.StackPush()
	c.ChangeMousePos(image.Pt(20, 20), true)
	for i := 0; i < 12; i++ {
		c.Inp.Tick()
	}
	c.nox_xxx_cursorUpdate_46B740()
	hidStackWin.StackPop()

	// 5. Normal branch layers 1 (0x20), 2 (!0x70), 3 (0x40), tooltips (func & string), and LABEL_99 mouse dispatch (direct, parent, unhandled)
	c.GUI.DestroyAll()
	c.GUI.ActiveXXX = nil
	tooltipCalled := 0
	ttFn := funcptr.New("diff_test_tooltip", gui.WindowTooltipFn(func(w *gui.Window, d *gui.WindowData, pos uintptr) {
		tooltipCalled++
	}))

	// Layer 1 (0x20):
	// - 0x20|8 window with tooltip func, ChildByPos != nil (goto LABEL_99)
	// - hidden 0x20|0x10 window added AFTER l1Win so c.GUI.Last() visits and skips it!
	l1Win := c.GUI.NewWindowRaw(nil, 0x20|8, 10, 10, 50, 50, nil)
	l1Win.SetFunc93(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if ms, ok := ev.(*gui.WindowMouseState); ok && ms.State == input.NOX_MOUSE_LEFT_DOWN {
			return gui.RawEventResp(1)
		}
		return nil
	})
	l1Win.SetTooltipFunc(ttFn)
	_ = c.GUI.NewWindowRaw(nil, 0x20|0x10, 0, 0, 100, 100, nil)
	c.ChangeMousePos(image.Pt(20, 20), true)
	for i := 0; i < 12; i++ {
		c.Inp.Tick()
	}
	c.Inp.SetMouseState(seat.MouseButtonLeft, input.NOX_MOUSE_LEFT_DOWN)
	c.nox_xxx_cursorUpdate_46B740()
	if tooltipCalled == 0 || c.GUI.WinYYY != l1Win {
		t.Fatalf("Layer 1 failed: tooltipCalled=%d WinYYY=%v", tooltipCalled, c.GUI.WinYYY)
	}
	c.GUI.WinYYY = nil

	// Layer 1 with Flags.Has(8) and StatusDestroyed -> at (0,0) PointIn is true, ChildByPos returns nil -> break!
	// Then Layer 2 finds l2Par (with tooltip!) at (0,0), parent handles LEFT_DOWN, child does NOT handle, right click unhandled!
	c.GUI.DestroyAll()
	l1Dead := c.GUI.NewWindowRaw(nil, 0x20|8, 0, 0, 50, 50, nil)
	l1Dead.Flags |= gui.StatusDestroyed
	l2Par := c.GUI.NewWindowRaw(nil, 8, 0, 0, 50, 50, nil)
	l2Par.SetFunc93(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if ms, ok := ev.(*gui.WindowMouseState); ok && ms.State == input.NOX_MOUSE_LEFT_DOWN {
			return gui.RawEventResp(1)
		}
		return nil
	})
	l2Par.DrawData().SetTooltip(c.Strings(), "tip2")
	l2Child := c.GUI.NewWindowRaw(l2Par, 8, 0, 0, 50, 50, nil)
	l2Child.DrawData().SetTooltip(c.Strings(), "tip2child")
	l2Child.SetFunc93(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return nil
	})
	c.ChangeMousePos(image.Pt(0, 0), true)
	for i := 0; i < 12; i++ {
		c.Inp.Tick()
	}
	c.Inp.SetMouseState(seat.MouseButtonLeft, input.NOX_MOUSE_LEFT_DOWN)
	c.Inp.SetMouseState(seat.MouseButtonRight, input.NOX_MOUSE_RIGHT_DOWN)
	c.nox_xxx_cursorUpdate_46B740()
	l1Dead.Flags &^= gui.StatusDestroyed
	if c.GUI.WinYYY != l2Par {
		t.Fatalf("Layer 2 parent bubbling failed: WinYYY=%v", c.GUI.WinYYY)
	}
	c.GUI.WinYYY = nil

	// Layer 2 break (StatusDestroyed -> at (0,0) PointIn true, ChildByPos == nil -> break!) -> falls through to Layer 3 (0x40)!
	c.GUI.DestroyAll()
	l2Dead := c.GUI.NewWindowRaw(nil, 8, 0, 0, 50, 50, nil)
	l2Dead.Flags |= gui.StatusDestroyed
	l3Win := c.GUI.NewWindowRaw(nil, 0x40|8, 0, 0, 50, 50, nil)
	l3Win.DrawData().SetTooltip(c.Strings(), "tip3")
	_ = c.GUI.NewWindowRaw(nil, 0x40|0x10, 0, 0, 50, 50, nil) // added after l3Win so visited and skipped in layer 3
	c.ChangeMousePos(image.Pt(0, 0), true)
	for i := 0; i < 12; i++ {
		c.Inp.Tick()
	}
	c.nox_xxx_cursorUpdate_46B740()
	l2Dead.Flags &^= gui.StatusDestroyed

	// Layer 3 with tooltip found inside Layer 3 itself (no earlier layer tooltip)
	c.GUI.DestroyAll()
	_ = c.GUI.NewWindowRaw(nil, 0x40|0x10, 10, 10, 50, 50, nil)
	l3Only := c.GUI.NewWindowRaw(nil, 0x40|8, 10, 10, 50, 50, nil)
	l3Only.DrawData().SetTooltip(c.Strings(), "tip3only")
	c.ChangeMousePos(image.Pt(20, 20), true)
	for i := 0; i < 12; i++ {
		c.Inp.Tick()
	}
	c.nox_xxx_cursorUpdate_46B740()

	// Also move mouse off l3Only so ActiveXXX != nil triggers leave event (18) without capture
	c.ChangeMousePos(image.Pt(180, 180), true)
	c.nox_xxx_cursorUpdate_46B740()
}
