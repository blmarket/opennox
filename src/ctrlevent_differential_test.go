package opennox

import (
	"context"
	"errors"
	"image"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/cfg"
	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialCtrlEventBindingsAndConfig(t *testing.T) {
	s, c := setupDiffServerClient(t)
	origKB := keyBinding
	origPri := legacy.Nox_client_mousePriKey_430AF0()
	t.Cleanup(func() {
		keyBinding = origKB
		legacy.Sub_430AA0(origPri)
	})
	keyBinding = keybind.New(s.Strings())

	// input.go: inputInitMouse
	saveMemmapBytes(t, 0x5D4594, 1193108, 4)
	*memmap.PtrUint32(0x5D4594, 1193108) = 0
	inputInitMouse()
	if memmap.Uint32(0x5D4594, 1193108) != 1 {
		t.Fatalf("inputInitMouse did not set mouse present flag")
	}

	// Empty binding defKey / defEvent
	empty := &CtrlEventBinding{}
	if empty.defKey() != 0 || empty.defEvent() != 0 {
		t.Fatalf("empty binding defKey/defEvent = (%v, %v), want (0, 0)", empty.defKey(), empty.defEvent())
	}

	// Reset and listBindings on empty handler
	h := c.ctrl
	h.Reset()
	if got := h.listBindings(); got != nil {
		t.Fatalf("expected nil listBindings after Reset, got %v", got)
	}
	if got := h.Sub_42E8E0_go(keybind.EventJump, 1); got != "" {
		t.Fatalf("expected empty Sub_42E8E0_go on empty handler, got %q", got)
	}
	if h.hasDefBinding(keybind.EventJump, keybind.KeySpace) {
		t.Fatalf("expected hasDefBinding false on empty handler")
	}

	// Parse lines: blank, comment '-', comment '#', invalid (no '='), MousePickup valid & invalid, key+event combos
	if got := nox_client_parseConfigHotkeysLine_42CF50("\n  # comment\n  - dash\n  badline_no_eq\n"); got != 0 {
		t.Fatalf("expected 0 for comment/invalid lines, got %d", got)
	}
	if got := nox_client_parseConfigHotkeysLine_42CF50("MousePickup = Right"); got != 1 {
		t.Fatalf("expected 1 for MousePickup=Right, got %d", got)
	}
	if legacy.Nox_client_mousePriKey_430AF0() != 1 {
		t.Fatalf("expected mousePriKey 1 (Right), got %d", legacy.Nox_client_mousePriKey_430AF0())
	}
	if got := nox_client_parseConfigHotkeysLine_42CF50("MousePickup = UnknownBtn"); got != 1 {
		t.Fatalf("expected 1 for MousePickup=UnknownBtn, got %d", got)
	}
	if legacy.Nox_client_mousePriKey_430AF0() != 0 {
		t.Fatalf("expected mousePriKey 0 fallback, got %d", legacy.Nox_client_mousePriKey_430AF0())
	}

	// Add multiple bindings (including multi-key and invalid key for writeConfigHotkeys skip)
	if got := nox_client_parseConfigHotkeysLine_42CF50("SPACE = Jump"); got != 1 {
		t.Fatalf("parse SPACE = Jump failed")
	}
	if got := nox_client_parseConfigHotkeysLine_42CF50("W + LSHIFT = MoveForward + Action"); got != 1 {
		t.Fatalf("parse W + LSHIFT failed")
	}
	// Inject a binding with an invalid key (0) alongside a valid key so writeConfigHotkeys hits !k.IsValid()
	h.addBinding(&CtrlEventBinding{
		keys:   []keybind.Key{0, keybind.KeyJ},
		events: []keybind.Event{keybind.EventJump},
	})

	if !h.hasDefBinding(keybind.EventJump, keybind.KeySpace) {
		t.Fatalf("expected hasDefBinding(Jump, Space) true")
	}
	if h.hasDefBinding(keybind.EventJump, keybind.KeyA) {
		t.Fatalf("expected hasDefBinding(Jump, A) false")
	}
	// Sub_42E8E0_go: ind=1 hits newest binding (defKey=0 invalid), ind=2 hits SPACE binding
	if got := h.Sub_42E8E0_go(keybind.EventJump, 2); got == "" {
		t.Fatalf("expected non-empty title for 2nd Jump binding")
	}

	// Round-trip via writeConfigHotkeys
	sect := new(cfg.Section)
	writeConfigHotkeys(sect)
	if v, ok := sect.Get("MousePickup"); !ok || v != "Left" {
		t.Fatalf("MousePickup = (%q, %v), want (Left, true)", v, ok)
	}
	if len(h.listBindings()) != 3 {
		t.Fatalf("expected 3 bindings, got %d", len(h.listBindings()))
	}
}

func TestDifferentialCtrlEventActionsAndBuffers(t *testing.T) {
	s, c := setupDiffServerClient(t)
	s.NetList.Init()

	origPix := noxPixBuffer.img
	origWinSz := videoGetWindowSize()
	origPlayerClass := clientPlayerInfo().PlayerClass()
	origCurPlayer := legacy.Get_dword_8531A0_2576()
	origSprite476F80 := legacy.Get_dword_5d4594_1096640()
	origSpriteCursor := legacy.Get_nox_client_spriteUnderCursorXxx_1096644()
	origItemDlg := ctrlItemAmountDialog
	origOrderCreature := ctrlOrderCreature
	origServerOptsLoad := ctrlServerOptsLoad
	origBrief := legacy.Get_dword_5d4594_831260()
	origRenderGUI := nox_client_renderGUI_80828
	origRenderGUI2 := nox_xxx_xxxRenderGUI_587000_80832
	origAllowEmotes := allowEmotionsInSolo
	origCapture := screenshotCapture
	origCurDialog := nox_gui_curDialog_830224
	origDlgYes := func_5D4594_830220
	origDlgNo := func_5d4594_830216
	origGuiCon := guiCon
	origRankMode := legacy.Get_dword_5d4594_1090120()
	origSave80 := dword_5d4594_1563080
	origSave84 := dword_5d4594_1563084
	origSave88 := dword_5d4594_1563088
	origSave92 := dword_5d4594_1563092
	t.Cleanup(func() {
		guiCon = origGuiCon
		legacy.Set_dword_5d4594_1090120(origRankMode)
		dword_5d4594_1563080 = origSave80
		dword_5d4594_1563084 = origSave84
		dword_5d4594_1563088 = origSave88
		dword_5d4594_1563092 = origSave92
		noxPixBuffer.img = origPix
		videoSetWindowSize(origWinSz)
		clientPlayerInfo().PlayerClassVal = byte(origPlayerClass)
		legacy.Set_dword_8531A0_2576(origCurPlayer)
		legacy.Set_dword_5d4594_1096640(origSprite476F80)
		legacy.Set_nox_client_spriteUnderCursorXxx_1096644(origSpriteCursor)
		ctrlItemAmountDialog = origItemDlg
		ctrlOrderCreature = origOrderCreature
		ctrlServerOptsLoad = origServerOptsLoad
		legacy.Set_dword_5d4594_831260(origBrief)
		nox_client_renderGUI_80828 = origRenderGUI
		nox_xxx_xxxRenderGUI_587000_80832 = origRenderGUI2
		allowEmotionsInSolo = origAllowEmotes
		screenshotCapture = origCapture
		nox_gui_curDialog_830224 = origCurDialog
		func_5D4594_830220 = origDlgYes
		func_5d4594_830216 = origDlgNo
		s.Players.ResetAll()
		inputClearKeyTimeouts()
	})

	saveMemmapBytes(t, 0x852978, 8, 8)
	saveMemmapBytes(t, 0x5D4594, 1047916, 4)
	saveMemmapBytes(t, 0x5D4594, 1096596, 8*4)
	saveMemmapBytes(t, 0x5D4594, 1096672, 4)
	saveMemmapBytes(t, 0x5D4594, 1563068, 4)
	saveMemmapBytes(t, 0x5D4594, 754052, 4)

	noxPixBuffer.img = noximage.NewImage16(image.Rect(0, 0, 640, 480))
	c.r.SetPixBuffer(noxPixBuffer.img)
	videoSetWindowSize(image.Pt(640, 480))
	c.Viewport().Screen = image.Rect(0, 0, 640, 480)
	c.Viewport().Size = image.Pt(640, 480)
	guiCon.root = c.GUI.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
	guiCon.input = c.GUI.NewWindowRaw(guiCon.root, 0, 0, 0, 100, 20, nil)
	guiCon.scrollbox = c.GUI.NewWindowRaw(guiCon.root, 0, 0, 0, 100, 80, nil)
	ssDone := make(chan struct{}, 8)
	screenshotCapture = func(ctx context.Context) (image.Image, error) {
		ssDone <- struct{}{}
		return nil, errors.New("test screenshot stub")
	}
	t.Cleanup(func() {
		// Wait briefly for any in-flight screenshot stub goroutine to finish logging before noxClient is restored.
		time.Sleep(10 * time.Millisecond)
	})

	// Setup client player drawable (for nox_ctrlevent_action_42E780) and current player
	plDr, freePlDr := alloc.New(client.Drawable{})
	t.Cleanup(freePlDr)
	*memmap.PtrPtr(0x852978, 8) = unsafe.Pointer(plDr)

	curPl := s.Players.ResetInd(ntype.PlayerInd(server.HostPlayerIndex))
	curPl.Active = 1
	curPl.Field3680 = 0
	legacy.Set_dword_8531A0_2576(curPl)

	// Setup latency compensation cases in nox_ctrlevent_add_ticks_42E630
	sst := getServerSettings()
	origLatA := *(*uint32)(unsafe.Pointer(&sst.LatencyCompensationA66))
	origLatB := *(*uint32)(unsafe.Pointer(&sst.LatencyCompensationB70))
	t.Cleanup(func() {
		*(*uint32)(unsafe.Pointer(&sst.LatencyCompensationA66)) = origLatA
		*(*uint32)(unsafe.Pointer(&sst.LatencyCompensationB70)) = origLatB
	})
	for _, tc := range []struct {
		mode uint32
		valB uint32
	}{
		{0, 0},
		{1, 0},
		{2, 0},
		{3, 42},
	} {
		*(*uint32)(unsafe.Pointer(&sst.LatencyCompensationA66)) = tc.mode
		*(*uint32)(unsafe.Pointer(&sst.LatencyCompensationB70)) = tc.valB
		got := nox_ctrlevent_add_ticks_42E630()
		if tc.mode == 3 && got != 42 {
			t.Fatalf("latency mode 3 = %d, want 42", got)
		}
		if tc.mode == 0 && got != 0 {
			t.Fatalf("latency mode 0 = %d, want 0", got)
		}
	}
	*(*uint32)(unsafe.Pointer(&sst.LatencyCompensationA66)) = 0

	// Test orientation with sprite == nil and sprite != nil, and angles >= 256 and < 256
	h := c.ctrl
	h.Reset()
	noxflags.ResetGame()
	legacy.Set_dword_5d4594_1096640(nil)
	h.nox_xxx_clientControl_42D6B0_orientation(image.Pt(640, 240)) // rad=0 -> ang=256 -> wraps to 0
	if h.playerDir != 0 {
		t.Fatalf("orientation east = %d, want 0", h.playerDir)
	}
	h.nox_xxx_clientControl_42D6B0_orientation(image.Pt(0, 239)) // rad ~ -pi -> ang ~ 128 (<256)
	spDr, freeSpDr := alloc.New(client.Drawable{})
	t.Cleanup(freeSpDr)
	spDr.PosVec = image.Pt(100, 100)
	legacy.Set_dword_5d4594_1096640(spDr)
	h.nox_xxx_clientControl_42D6B0_orientation(image.Pt(400, 300))
	legacy.Set_dword_5d4594_1096640(nil)

	// Test clientAcceptTradeOrDrop: nil dialog, hidden dialog, visible dialog with child 3606
	ctrlItemAmountDialog = origItemDlg
	clientAcceptTradeOrDrop() // default (nil)
	dlg := c.GUI.NewWindowRaw(nil, gui.StatusHidden, 0, 0, 100, 100, nil)
	child := c.GUI.NewWindowRaw(dlg, 0, 0, 0, 20, 20, nil)
	child.SetID(3606)
	ctrlItemAmountDialog = func() *gui.Window { return dlg }
	clientAcceptTradeOrDrop() // hidden
	dlg.Flags &^= gui.StatusHidden
	clientAcceptTradeOrDrop() // visible

	// Test nox_xxx_clientControl_42D6B0_A across EVERY keybind.Event case!
	clientPlayerInfo().PlayerClassVal = byte(player.Wizard)
	*memmap.PtrUint32(0x5D4594, 1047916) = 0 // nox_xxx_guiSpellTest_45D9C0() == false
	*memmap.PtrUint32(0x5D4594, 1096672) = 0 // nox_xxx_guiCursor_477600() == 0
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameOnline | noxflags.GameModeCoop)
	noxflags.UnsetEngine(noxflags.EnginePause)
	s.SetFrame(500)
	inputClearKeyTimeouts()

	// Cursor sprite for Shop / Talk / Use
	cursorDr, freeCursorDr := alloc.New(client.Drawable{})
	t.Cleanup(freeCursorDr)
	cursorDr.Flags70Val = 0x10
	legacy.Set_nox_client_spriteUnderCursorXxx_1096644(cursorDr)

	// Action with CursorShop, CursorTalk, CursorUse, CursorSelect (default)
	for _, ct := range []gui.Cursor{gui.CursorShop, gui.CursorTalk, gui.CursorUse, gui.CursorSelect} {
		h.Reset()
		c.Nox_client_setCursorType(ct)
		h.nox_xxx_clientControl_42D6B0_A(&CtrlEventBinding{events: []keybind.Event{keybind.EventAction}})
	}
	legacy.Set_nox_client_spriteUnderCursorXxx_1096644(nil)

	// All remaining events in nox_xxx_clientControl_42D6B0_A
	allEvents := []keybind.Event{
		keybind.EventMoveForward,
		keybind.EventMoveBackward,
		keybind.EventMoveLeft,
		keybind.EventMoveRight,
		keybind.EventJump,
		keybind.EventToggleInventory,
		keybind.EventChat,
		keybind.EventTeamChat,
		keybind.EventToggleBook,
		keybind.EventToggleConsole,
		keybind.EventIncreaseWindowSize,
		keybind.EventDecreaseWindowSize,
		keybind.EventIncreaseGamma,
		keybind.EventDecreaseGamma,
		keybind.EventToggleMap,
		keybind.EventCastQueued,
		keybind.EventPhonemeUN,
		keybind.EventPhonemeZO,
		keybind.EventPhonemeET,
		keybind.EventPhonemeCHA,
		keybind.EventPhonemeIN,
		keybind.EventPhonemeKA,
		keybind.EventPhonemeDO,
		keybind.EventPhonemeRO,
		keybind.EventSpellEnd,
		keybind.EventCastRecent,
		keybind.EventInvokeSlot1,
		keybind.EventInvokeSlot2,
		keybind.EventInvokeSlot3,
		keybind.EventInvokeSlot4,
		keybind.EventInvokeSlot5,
		keybind.EventSpellSet1,
		keybind.EventMapZoomIn,
		keybind.EventMapZoomOut,
		keybind.EventSwapWeapons,
		keybind.EventQuickHealth,
		keybind.EventQuickMana,
		keybind.EventQuickCurePoison,
		keybind.EventNextSpellSet,
		keybind.EventPreviousSpellSet,
		keybind.EventSelectSpellSet,
		keybind.EventPlaceTrapBomber,
		keybind.EventTrapDrop,
		keybind.EventTrapBomber1,
		keybind.EventQuit,
		keybind.EventToggleQuitMenu,
		keybind.EventToggleServerMenu,
		keybind.EventTaunt,
		keybind.EventLaugh,
		keybind.EventPoint,
		keybind.EventInvertSpellTarget,
		keybind.EventToggleRank,
		keybind.EventToggleNetstat,
		keybind.EventToggleGUI,
		keybind.EventAutoSave,
		keybind.EventAutoLoad,
		keybind.EventScreenShot,
		keybind.EventCreaturesBanish,
		keybind.EventCreaturesGuard,
		keybind.EventCreaturesEscort,
		keybind.EventCreaturesHunt,
		keybind.EventAcceptItemsBatch,
	}
	var creatureOrders [][2]int
	ctrlOrderCreature = func(a1, a2 int) {
		creatureOrders = append(creatureOrders, [2]int{a1, a2})
	}
	h.Reset()
	h.flags754064 = 0x1 | 0x8 // exercise both flag bits in MoveForward/Backward/Left/Right
	h.nox_xxx_clientControl_42D6B0_A(&CtrlEventBinding{events: allEvents})
	if len(creatureOrders) != 4 {
		t.Fatalf("expected 4 creature orders, got %v", creatureOrders)
	}

	// Test nox_xxx_clientControl_42D6B0 top-level (host+online with flags754064&4 and non-host)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameOnline)
	h.Reset()
	h.flags754064 = 4
	h.nox_xxx_clientControl_42D6B0(image.Pt(320, 240), nil)

	noxflags.ResetGame()
	h.Reset()
	h.nox_xxx_clientControl_42D6B0(image.Pt(320, 240), nil)

	// Test nox_xxx_clientControl_42D6B0_B across EVERY player.CtrlCode case!
	runB := func(codes ...player.CtrlCode) {
		h.Reset()
		for _, code := range codes {
			h.nox_ctrlevent_action_42E670(code, 0)
		}
		h.nox_xxx_clientControl_42D6B0_B()
	}

	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameOnline | noxflags.GameModeCoop)
	noxflags.UnsetEngine(noxflags.EngineNoRendering)

	// Inactive entry skipped + host wrap-around (indA < indB)
	noxflags.SetGame(noxflags.GameHost)
	h.Reset()
	h.indB = ctrlEventCap - 2
	h.indA = 1
	h.bufA[ctrlEventCap-2] = noxCtrlEvent{PlayerCtrl: server.PlayerCtrl{Code: player.CCJump, Active: false}}
	h.bufA[ctrlEventCap-1] = noxCtrlEvent{PlayerCtrl: server.PlayerCtrl{Code: player.CCScreenShot, Active: true}}
	h.bufA[0] = noxCtrlEvent{PlayerCtrl: server.PlayerCtrl{Code: player.CCJump, Active: false}}
	h.nox_xxx_clientControl_42D6B0_B()

	serverOptsCalls := 0
	ctrlServerOptsLoad = func() { serverOptsCalls++ }
	legacy.Set_dword_5d4594_1090120(2)
	noxflags.UnsetGame(noxflags.GameHost)
	runB(
		player.CCSpellGestureUp,
		player.CCSpellGestureDown,
		player.CCSpellGestureLeft,
		player.CCSpellGestureRight,
		player.CCSpellGestureUpperRight,
		player.CCSpellGestureUpperLeft,
		player.CCSpellGestureLowerRight,
		player.CCSpellGestureLowerLeft,
		player.CCChat,
		player.CCTeamChat,
		player.CCReadSpellbook,
		player.CCToggleConsole,
		player.CCIncreaseWindowSize,
		player.CCDecreaseWindowSize,
		player.CCIncreaseGamma,
		player.CCDecreaseGamma,
		player.CCQuit,
		player.CCReadMap,
		player.CCInventory,
		player.CCCastSpell1,
		player.CCMapZoomIn,
		player.CCMapZoomOut,
		player.CCNextWeapon,
		player.CCQuickHealthPotion,
		player.CCQuickManaPotion,
		player.CCQuickCurePoisonPotion,
		player.CCNextSpellSet,
		player.CCPreviousSpellSet,
		player.CCSelectSpellSet,
		player.CCBuildTrap,
		player.CCServerOptions,
		player.CCLaugh,
		player.CCTaunt,
		player.CCPoint,
		player.CCInvertSpellTarget,
		player.CCToggleRank,
		player.CCToggleNetstat,
		player.CCToggleGUI,
		player.CCScreenShot,
	)

	// CCQuitMenu: both sub_450560() == false and true (with Quest mode so nox_savegame_sub_46D580 returns safely)
	legacy.Set_dword_5d4594_831260(0)
	runB(player.CCQuitMenu)
	legacy.Set_dword_5d4594_831260(1)
	noxflags.SetGame(noxflags.GameModeQuest)
	runB(player.CCQuitMenu)
	noxflags.UnsetGame(noxflags.GameModeQuest)
	legacy.Set_dword_5d4594_831260(0)

	// Exercise the missing-save path without reading or overwriting a real autosave.
	defer datapath.SetData(datapath.Data())
	datapath.SetData(t.TempDir())

	// CCAutoSave & CCAutoLoad: both 4DCCB0 == 0 and 4DCCB0 != 0
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeCoop)
	curPl.PlayerUnit = nil
	runB(player.CCAutoSave, player.CCAutoLoad) // 4DCCB0() == 0 -> SoundPermanentFizzle

	// Make 4DCCB0() != 0: active player 31 with unit + PlayerUpdateData, frame >= 30, lastSaveFrame = 0
	u31 := diffNewServerObj(s)
	ud31, freeUD31 := alloc.New(server.PlayerUpdateData{})
	t.Cleanup(freeUD31)
	u31.UpdateData = unsafe.Pointer(ud31)
	curPl.PlayerUnit = u31
	s.SetFrame(100)
	*memmap.PtrUint32(0x5D4594, 1563068) = 0
	// Prepare a fake current dialog window so NewDialogWindow skips loading .wnd files and stores callbacks!
	fakeDlg := c.GUI.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
	nox_gui_curDialog_830224 = fakeDlg
	func_5D4594_830220 = nil
	func_5d4594_830216 = nil
	runB(player.CCAutoLoad)
	if func_5D4594_830220 == nil || func_5d4594_830216 == nil {
		t.Fatalf("expected CCAutoLoad dialog callbacks to be registered")
	}
	// Invoke both No and Yes callbacks!
	func_5d4594_830216()
	func_5D4594_830220()
	// Now run CCAutoSave (resetting lastSaveFrame first since clientLoadCoopGame updates it)
	*memmap.PtrUint32(0x5D4594, 1563068) = 0
	runB(player.CCAutoSave)

	// Test nox_xxx_clientControl_42D6B0_C (both Host and non-Host, matching pauseable codes & empty prev)
	// Non-Host: first call (indC == 0), second call (indC > 0 with matching CanPauseMode code CCJump / CCInventory)
	noxflags.ResetGame()
	h.Reset()
	h.nox_ctrlevent_action_42E670(player.CCInventory, 0) // CanPauseMode == true
	h.nox_ctrlevent_action_42E670(player.CCMoveForward, 1)
	h.nox_xxx_clientControl_42D6B0_C() // indC == 0 -> copies to bufB
	h.nox_xxx_clientControl_42D6B0_C() // indC > 0 -> marks CCInventory Active=false
	if h.bufA[0].Active {
		t.Fatalf("expected duplicate CanPauseMode code to be marked inactive")
	}

	// Host: indD != indB, empty indC, then non-empty indC matching CanPauseMode code
	noxflags.SetGame(noxflags.GameHost)
	h.Reset()
	h.nox_ctrlevent_action_42E670(player.CCInventory, 0)
	h.nox_xxx_clientControl_42D6B0_C() // v23 <= 0 -> continue
	h.indB = h.indA                    // advance indB so indD != indB on next call
	h.nox_ctrlevent_action_42E670(player.CCInventory, 0)
	h.nox_xxx_clientControl_42D6B0_C() // copies prev to bufB, matches CCInventory -> Active=false

	// Test nox_ctrlevent_action_42E670 capacity guards & duplicate CanPauseMode check
	noxflags.ResetGame()
	h.Reset()
	h.indA = ctrlEventCap
	h.nox_ctrlevent_action_42E670(player.CCJump, 0) // full in non-host -> return

	noxflags.SetGame(noxflags.GameHost)
	h.Reset()
	h.indB = 5
	h.indA = 4
	h.nox_ctrlevent_action_42E670(player.CCJump, 0) // indA+1 == indB -> return

	h.Reset()
	h.nox_ctrlevent_action_42E670(player.CCInventory, 0)
	h.nox_ctrlevent_action_42E670(player.CCInventory, 0) // duplicate CanPauseMode -> return
	if h.indA != 1 {
		t.Fatalf("expected duplicate CanPauseMode in host mode to be ignored, indA=%d", h.indA)
	}

	// Test writeToNetBuffer: Host (inactive skip, data size 0 and >0, future tick break) and non-Host (inactive skip, data size 0 and >0)
	noxflags.SetGame(noxflags.GameHost)
	h.Reset()
	now := uint32(platformTicks())
	h.bufA[0] = noxCtrlEvent{tick: now, PlayerCtrl: server.PlayerCtrl{Code: player.CCJump, Active: false}}
	h.bufA[1] = noxCtrlEvent{tick: now, PlayerCtrl: server.PlayerCtrl{Code: player.CCOrientation, Data: 0x12, Active: true}}
	h.bufA[2] = noxCtrlEvent{tick: now + 10000, PlayerCtrl: server.PlayerCtrl{Code: player.CCJump, Active: true}}
	h.indB = 0
	h.indA = 3
	h.writeToNetBuffer()
	if len(h.netBuf) == 0 || h.netBuf[0] != byte(player.CCOrientation) {
		t.Fatalf("host writeToNetBuffer unexpected: %x", h.netBuf)
	}

	noxflags.ResetGame()
	h.Reset()
	h.bufA[0] = noxCtrlEvent{PlayerCtrl: server.PlayerCtrl{Code: player.CCJump, Active: false}}
	h.bufA[1] = noxCtrlEvent{PlayerCtrl: server.PlayerCtrl{Code: player.CCOrientation, Data: 0x34, Active: true}}
	h.indA = 2
	h.writeToNetBuffer()
	if len(h.netBuf) == 0 || h.netBuf[0] != byte(player.CCOrientation) {
		t.Fatalf("client writeToNetBuffer unexpected: %x", h.netBuf)
	}
	// Drain the 2 screenshot stub calls spawned by CCScreenShot
	for i := 0; i < 2; i++ {
		select {
		case <-ssDone:
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for screenshot goroutine %d", i)
		}
	}
}
