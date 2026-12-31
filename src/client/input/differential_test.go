package input

import (
	"image"
	"io"
	"log/slog"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"
)

type mockSeatInput struct {
	onInput   []func(ev seat.InputEvent)
	ticks     int
	textInput []bool
	cfg       seat.InputConfig
}

func (m *mockSeatInput) InputTick() {
	m.ticks++
}

func (m *mockSeatInput) ReplaceInputs(cfg seat.InputConfig) seat.InputConfig {
	prev := m.cfg
	m.cfg = cfg
	return prev
}

func (m *mockSeatInput) OnInput(fnc func(ev seat.InputEvent)) {
	m.onInput = append(m.onInput, fnc)
}

func (m *mockSeatInput) SetTextInput(enable bool) {
	m.textInput = append(m.textInput, enable)
}

func (m *mockSeatInput) emit(ev seat.InputEvent) {
	for _, f := range m.onInput {
		f(ev)
	}
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func TestDifferentialWindowAndClamp(t *testing.T) {
	var w window
	w.init(image.Pt(640, 480))
	require.Equal(t, image.Rect(0, 0, 640, 480), w.view)
	require.Equal(t, image.Pt(640, 480), w.draw)
	require.Equal(t, types.Pointf{X: 1, Y: 1}, w.scale)

	// Zero-dimension guards are no-ops.
	w.SetWinSize(image.Rect(0, 0, 0, 480))
	w.SetWinSize(image.Rect(0, 0, 640, 0))
	require.Equal(t, image.Rect(0, 0, 640, 480), w.view)

	w.SetDrawWinSize(image.Pt(0, 480))
	w.SetDrawWinSize(image.Pt(640, 0))
	require.Equal(t, image.Pt(640, 480), w.draw)

	// Non-zero updates recompute scale.
	w.SetWinSize(image.Rect(10, 20, 330, 260)) // 320x240
	w.SetDrawWinSize(image.Pt(640, 480))
	require.Equal(t, types.Pointf{X: 2, Y: 2}, w.scale)
	require.Equal(t, image.Pt(20, 40), w.toDrawSpace(image.Pt(20, 40)))
	require.Equal(t, image.Pt(0, 0), w.toDrawSpace(image.Pt(0, 0)))
	require.Equal(t, image.Pt(640, 480), w.toDrawSpace(image.Pt(1000, 1000)))

	// Direct clamp and clampf coverage for all 4 edges + in-bounds.
	r := image.Rect(10, 20, 100, 200)
	require.Equal(t, image.Pt(10, 20), clamp(r, image.Pt(0, 0)))
	require.Equal(t, image.Pt(100, 200), clamp(r, image.Pt(150, 250)))
	require.Equal(t, image.Pt(50, 60), clamp(r, image.Pt(50, 60)))

	require.Equal(t, types.Pointf{X: 10, Y: 20}, clampf(r, types.Pointf{X: -5, Y: -10}))
	require.Equal(t, types.Pointf{X: 100, Y: 200}, clampf(r, types.Pointf{X: 200, Y: 300}))
	require.Equal(t, types.Pointf{X: 50, Y: 60}, clampf(r, types.Pointf{X: 50, Y: 60}))
}

func TestDifferentialHandlerWindowTextAndKeyboard(t *testing.T) {
	inp := &mockSeatInput{}
	h := New(newTestLogger(), inp, false, 0)

	var quitCalled, fullScreenCalled int
	var gotStrings []string
	var gotKeys []keybind.Key

	h.OnQuit(func() { quitCalled++ })
	h.OnToggleFullScreen(func() { fullScreenCalled++ })
	h.OnInputString(func(s string) { gotStrings = append(gotStrings, s) })
	h.OnKeyPress(func(k keybind.Key) { gotKeys = append(gotKeys, k) })

	// Text input toggle & IME edit buffer.
	h.SetTextInput(true)
	h.SetTextInput(false)
	require.Equal(t, []bool{true, false}, inp.textInput)

	inp.emit(&seat.TextEditEvent{Text: "ime"})
	require.Equal(t, "ime", h.GetTextEditBuf())
	inp.emit(&seat.TextInputEvent{Text: "hello"})
	require.Equal(t, "", h.GetTextEditBuf())
	require.Equal(t, []string{"hello"}, gotStrings)

	// Window events.
	inp.emit(seat.WindowFocused)
	inp.emit(seat.WindowUnfocused)
	inp.emit(seat.WindowClosed)
	require.Equal(t, 1, quitCalled)

	// Initial sequence checks.
	require.Equal(t, uint(0), h.CurrentSeq())
	require.Equal(t, 0, h.SeqDelay())

	// Press Left Alt, tick so KeyModAlt() becomes true, then press Alt+Enter (fullscreen) and Alt+Tab (sets field2).
	inp.emit(&seat.KeyboardEvent{Key: keybind.KeyLAlt, Pressed: true})
	h.Tick()
	require.True(t, h.IsPressed(keybind.KeyLAlt))
	require.True(t, h.KeyModAlt())
	require.False(t, h.KeyModCtrl())
	require.False(t, h.KeyModShift())
	require.Equal(t, []keybind.Key{keybind.KeyLAlt}, h.KeyboardKeys())
	require.Equal(t, []keybind.Key{keybind.KeyLAlt}, gotKeys)

	// Alt+Enter triggers fullscreen without queueing a key event.
	inp.emit(&seat.KeyboardEvent{Key: keybind.KeyEnter, Pressed: true})
	require.Equal(t, 1, fullScreenCalled)

	// Alt+Tab sets field2=true on Tab.
	inp.emit(&seat.KeyboardEvent{Key: keybind.KeyTab, Pressed: true})
	h.Tick()
	require.True(t, h.GetKeyFlag(keybind.KeyTab))
	require.True(t, h.IsReleased(keybind.KeyTab)) // field2 makes IsReleased true even when state==2

	// Release LAlt and Tab.
	inp.emit(&seat.KeyboardEvent{Key: keybind.KeyLAlt, Pressed: false})
	inp.emit(&seat.KeyboardEvent{Key: keybind.KeyTab, Pressed: false})
	h.Tick()
	require.False(t, h.KeyModAlt())
	require.True(t, h.IsReleased(keybind.KeyLAlt))

	// Hold KeyA for >10 ticks to trigger key repeat in sub_4307D0 (both with empty buffer and non-empty buffer).
	inp.emit(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: true})
	h.Tick()
	require.True(t, h.IsPressed(keybind.KeyA))
	for i := 0; i < 11; i++ {
		h.Tick()
	}
	// Repeat should have fired for KeyA.
	require.Contains(t, h.KeyboardKeys(), keybind.KeyA)

	// Now push KeyB while KeyA is still eligible for repeat so sub_4307D0 iterates past li=0 (li > 0).
	for i := 0; i < 12; i++ {
		h.Tick()
	}
	inp.emit(&seat.KeyboardEvent{Key: keybind.KeyB, Pressed: true})
	h.Tick()
	require.Contains(t, h.KeyboardKeys(), keybind.KeyB)
	require.Contains(t, h.KeyboardKeys(), keybind.KeyA)

	// Manual SetKeyFlag & Reset.
	h.SetKeyFlag(keybind.KeyC, true)
	require.True(t, h.GetKeyFlag(keybind.KeyC))
	h.Reset()
	require.False(t, h.GetKeyFlag(keybind.KeyC))
	require.False(t, h.IsPressed(keybind.KeyA))

	// SeqDelay after a tick with no events.
	h.Tick()
	require.Greater(t, h.SeqDelay(), 0)

	// Overflow keyboard queue (>256 events) on chk=true handler to cover dropped-event warning and h.chk branches.
	inpChk := &mockSeatInput{}
	hChk := New(newTestLogger(), inpChk, true, 0)
	for i := 0; i < keyboardEventBuf+5; i++ {
		inpChk.emit(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: true})
	}
	hChk.Tick()
	require.True(t, hChk.GetKeyFlag(keybind.KeyA))

	// Closed keyboardEventQueue branch in nextKeyEvent.
	close(hChk.k.keyboardEventQueue)
	require.Nil(t, hChk.k.nextKeyEvent())
}

func TestDifferentialMouseHandler(t *testing.T) {
	// Stringers including default cases.
	require.Equal(t, "None", MouseButton(-1).String())
	require.Equal(t, "Left", NOX_MOUSE_LEFT.String())
	require.Equal(t, "Right", NOX_MOUSE_RIGHT.String())
	require.Equal(t, "Middle", NOX_MOUSE_MIDDLE.String())
	require.Equal(t, "MouseButton(99)", MouseButton(99).String())

	require.Equal(t, "Down", NOX_MOUSE_DOWN.String())
	require.Equal(t, "DragEnd", NOX_MOUSE_DRAG_END.String())
	require.Equal(t, "Up", NOX_MOUSE_UP.String())
	require.Equal(t, "Pressed", NOX_MOUSE_PRESSED.String())
	require.Equal(t, "MouseState(99)", MouseState(99).String())

	require.Equal(t, MouseButton(-1), toMouseBtn(seat.MouseButton(99)))

	// MouseStateCode round-trip (ToMouseState / Split).
	for _, btn := range []MouseButton{-1, NOX_MOUSE_LEFT, NOX_MOUSE_RIGHT, NOX_MOUSE_MIDDLE} {
		for _, st := range []MouseState{NOX_MOUSE_DOWN, NOX_MOUSE_DRAG_END, NOX_MOUSE_UP, NOX_MOUSE_PRESSED} {
			code := ToMouseState(btn, st)
			gotBtn, gotSt := code.Split()
			require.Equal(t, btn, gotBtn)
			require.Equal(t, st, gotSt)
		}
	}

	inp := &mockSeatInput{}
	h := New(newTestLogger(), inp, false, 0)

	// Sensitivity and bounds.
	require.Equal(t, float32(1.0), h.GetSensitivity())
	h.SetSensitivity(0)
	require.Equal(t, float32(1.0), h.GetSensitivity())
	h.SetSensitivity(-2)
	require.Equal(t, float32(1.0), h.GetSensitivity())
	h.SetSensitivity(2.5)
	require.Equal(t, float32(2.5), h.GetSensitivity())

	h.SetWinSize(image.Rect(0, 0, 640, 480))
	h.SetDrawWinSize(image.Pt(640, 480))
	h.SetMouseBounds(image.Rect(10, 20, 600, 400))
	// Setting identical bounds again exercises the bounds == r branch.
	h.SetMouseBounds(image.Rect(10, 20, 600, 400))

	// ChangeMousePos absolute and relative + all 4 clamps.
	h.ChangeMousePos(image.Pt(-50, -50), true)
	require.Equal(t, image.Pt(10, 20), h.GetMousePos())
	h.ChangeMousePos(image.Pt(999, 999), true)
	require.Equal(t, image.Pt(600, 400), h.GetMousePos())
	h.ChangeMousePos(image.Pt(-100, -100), false)
	require.Equal(t, image.Pt(500, 300), h.GetMousePos())

	// Mouse move (absolute and relative).
	inp.emit(&seat.MouseMoveEvent{Relative: false, Pos: image.Pt(100, 100)})
	inp.emit(&seat.MouseMoveEvent{Relative: true, Rel: types.Pointf{X: 4, Y: 2}})
	h.Tick()
	require.Equal(t, image.Pt(110, 105), h.GetMousePos())
	require.Equal(t, image.Pt(110, 105), h.GetMouseRel())
	require.False(t, h.GetDistSlow())

	// Stay still for 10 ticks to set distSlow = true, then move >= 2px to reset it.
	for i := 0; i < 10; i++ {
		h.Tick()
	}
	require.True(t, h.GetDistSlow())
	inp.emit(&seat.MouseMoveEvent{Relative: false, Pos: image.Pt(200, 200)})
	h.Tick()
	require.False(t, h.GetDistSlow())

	// Mouse wheel positive (19), negative (20), zero (0), and OnMouseWheel callback.
	var wheelEvents []int
	h.OnMouseWheel(func(dv int) { wheelEvents = append(wheelEvents, dv) })

	inp.emit(&seat.MouseWheelEvent{Wheel: 3})
	h.Tick()
	require.Equal(t, 19, h.GetMouseWheel())
	require.Equal(t, []int{3}, wheelEvents)
	require.False(t, h.MouseAction(keybind.KeyMouseWheelUp, 0))
	require.True(t, h.MouseAction(keybind.KeyMouseWheelDown, 0))

	inp.emit(&seat.MouseWheelEvent{Wheel: -2})
	h.Tick()
	require.Equal(t, 20, h.GetMouseWheel())
	require.True(t, h.MouseAction(keybind.KeyMouseWheelUp, 0))
	require.False(t, h.MouseAction(keybind.KeyMouseWheelDown, 0))

	h.SetMouseWheel(0)
	require.Equal(t, 0, h.GetMouseWheel())

	// Mouse buttons: Left, Right, Middle press -> hold (PRESSED) -> release (UP / DRAG_END).
	// Unknown mouse button panics.
	require.Panics(t, func() {
		inp.emit(&seat.MouseButtonEvent{Button: seat.MouseButton(99), Pressed: true})
	})

	// Left click quick release -> UP.
	inp.emit(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	h.Tick()
	require.True(t, h.IsMousePressed(seat.MouseButtonLeft))
	require.Equal(t, NOX_MOUSE_LEFT_DOWN, h.GetMouseState(seat.MouseButtonLeft))
	require.False(t, h.MouseAction(keybind.KeyLeftMouse, 1))

	// Hold without new events -> PRESSED via nox_client_mouseBtnState_430230.
	h.Tick()
	require.Equal(t, NOX_MOUSE_LEFT_PRESSED, h.GetMouseState(seat.MouseButtonLeft))
	require.True(t, h.MouseAction(keybind.KeyLeftMouse, 1))
	require.False(t, h.MouseAction(keybind.KeyLeftMouse, 0))

	// Duplicate pressed event while already pressed -> early return (cur.pressed == ev.pressed).
	inp.emit(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	h.Tick()

	// Release quickly at same pos -> UP.
	inp.emit(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
	h.Tick()
	require.False(t, h.IsMousePressed(seat.MouseButtonLeft))
	require.Equal(t, NOX_MOUSE_LEFT_UP, h.GetMouseState(seat.MouseButtonLeft))
	require.True(t, h.MouseAction(keybind.KeyLeftMouse, 0))

	// Right button: press, move far away, release -> DRAG_END.
	inp.emit(&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true})
	h.Tick()
	require.Equal(t, NOX_MOUSE_RIGHT_DOWN, h.GetMouseState(seat.MouseButtonRight))
	require.False(t, h.MouseAction(keybind.KeyRightMouse, 1))
	h.Tick()
	require.Equal(t, NOX_MOUSE_RIGHT_PRESSED, h.GetMouseState(seat.MouseButtonRight))
	require.True(t, h.MouseAction(keybind.KeyRightMouse, 1))
	require.False(t, h.MouseAction(keybind.KeyRightMouse, 0))
	inp.emit(&seat.MouseMoveEvent{Relative: false, Pos: image.Pt(350, 350)})
	inp.emit(&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: false})
	h.Tick()
	require.Equal(t, NOX_MOUSE_RIGHT_DRAG_END, h.GetMouseState(seat.MouseButtonRight))
	require.True(t, h.MouseAction(keybind.KeyRightMouse, 0))

	// Middle button: press, hold, release after >= 15 seqs -> DRAG_END.
	inp.emit(&seat.MouseButtonEvent{Button: seat.MouseButtonMiddle, Pressed: true})
	h.Tick()
	require.Equal(t, NOX_MOUSE_MIDDLE_DOWN, h.GetMouseState(seat.MouseButtonMiddle))
	require.False(t, h.MouseAction(keybind.KeyMiddleMouse, 1))
	for i := 0; i < 16; i++ {
		h.Tick()
	}
	require.Equal(t, NOX_MOUSE_MIDDLE_PRESSED, h.GetMouseState(seat.MouseButtonMiddle))
	require.True(t, h.MouseAction(keybind.KeyMiddleMouse, 1))
	require.False(t, h.MouseAction(keybind.KeyMiddleMouse, 0))
	inp.emit(&seat.MouseButtonEvent{Button: seat.MouseButtonMiddle, Pressed: false})
	h.Tick()
	require.Equal(t, NOX_MOUSE_MIDDLE_DRAG_END, h.GetMouseState(seat.MouseButtonMiddle))
	require.True(t, h.MouseAction(keybind.KeyMiddleMouse, 0))

	// MouseAction for non-mouse key returns false.
	require.False(t, h.MouseAction(keybind.KeyA, 0))

	// SetMouseState directly.
	h.SetMouseState(seat.MouseButtonLeft, NOX_MOUSE_LEFT_DOWN)
	require.Equal(t, NOX_MOUSE_LEFT_DOWN, h.GetMouseState(seat.MouseButtonLeft))

	// Re-entrant readMouseBuffer guard (h.reading == true) and a2 == false path.
	h.m.reading = true
	require.False(t, h.m.nox_client_readMouseBuffer_4306A0(h.CurrentSeq(), false))
	h.m.reading = false
	h.m.nox_client_processMouseEvents_4302A0(h.CurrentSeq(), 0, false)

	// Overflow mouse queue (>256 events) to hit pushEvent drop branch.
	dropped := false
	for i := 0; i < mouseEventBufChan+5; i++ {
		if !h.m.pushEvent(noxMouseEvent{Type: noxMouseEventMotion, Pos: image.Pt(100, 100)}) {
			dropped = true
		}
	}
	require.True(t, dropped)
	h.Tick()

	// Closed queue branch in nextMouseEvent.
	close(h.m.queue)
	require.Nil(t, h.m.nextMouseEvent())
}

func TestDifferentialTextMapping(t *testing.T) {
	inp := &mockSeatInput{}
	h := New(newTestLogger(), inp, false, 0)

	// Test all language codes.
	for _, lang := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 99} {
		h.SetLanguage(lang)
	}

	// Lang 1 has modKey = 0xb8 and 2-byte ext "\xac " on key 0x5.
	h.SetLanguage(1)
	require.Equal(t, uint16(0x123), h.KeyToWChar(keybind.Key(0x123)))
	require.Equal(t, uint16(0), h.KeyToWChar(keybind.KeyLShift))
	require.Equal(t, uint16(0), h.KeyToWChar(keybind.KeyRShift))
	require.Equal(t, uint16(0), h.KeyToWChar(keybind.Key(0xb8)))

	// Plain lower case & empty string (unmapped key).
	require.Equal(t, uint16('a'), h.KeyToWChar(keybind.KeyA))
	require.Equal(t, uint16(0), h.KeyToWChar(keybind.Key(0x01)))

	// Caps lock toggle: press KeyCaps -> flips capsState, second call with flag set -> no flip.
	require.False(t, h.capsState)
	inp.emit(&seat.KeyboardEvent{Key: keybind.KeyCaps, Pressed: true})
	h.Tick()
	require.Equal(t, uint16(0), h.KeyToWChar(keybind.KeyCaps))
	require.True(t, h.capsState)
	require.True(t, h.GetKeyFlag(keybind.KeyCaps))
	// Calling again while flag is true doesn't toggle.
	require.Equal(t, uint16(0), h.KeyToWChar(keybind.KeyCaps))
	require.True(t, h.capsState)

	// With capsState=true, alpha key returns upper; digit returns lower.
	require.Equal(t, uint16('A'), h.KeyToWChar(keybind.KeyA))
	require.Equal(t, uint16('1'), h.KeyToWChar(keybind.Key(0x02)))

	// Caps + Alt -> noxInputMapLangX upper.
	inp.emit(&seat.KeyboardEvent{Key: keybind.KeyLAlt, Pressed: true})
	h.Tick()
	require.Equal(t, uint16(0xd4), h.KeyToWChar(keybind.KeyA)) // 0x1e upper in LangX = \xd4

	// Turn off capsState by releasing KeyCaps (which clears flag) then pressing again? Actually just test Alt without shift/caps:
	h.capsState = false
	require.Equal(t, uint16(0xf4), h.KeyToWChar(keybind.KeyA)) // 0x1e lower in LangX = \xf4
	inp.emit(&seat.KeyboardEvent{Key: keybind.KeyLAlt, Pressed: false})
	h.Tick()

	// Shift without Alt -> upper.
	inp.emit(&seat.KeyboardEvent{Key: keybind.KeyLShift, Pressed: true})
	h.Tick()
	require.Equal(t, uint16('A'), h.KeyToWChar(keybind.KeyA))
	inp.emit(&seat.KeyboardEvent{Key: keybind.KeyLShift, Pressed: false})
	h.Tick()

	// modKey (0xb8) pressed -> ext mapping (including 2-byte str2u16 "\xac ").
	inp.emit(&seat.KeyboardEvent{Key: keybind.Key(0xb8), Pressed: true})
	h.Tick()
	require.Equal(t, uint16(0xac)|uint16(' ')<<8, h.KeyToWChar(keybind.Key(0x05)))
	require.Equal(t, uint16(0xa6), h.KeyToWChar(keybind.Key(0x29)))
	inp.emit(&seat.KeyboardEvent{Key: keybind.Key(0xb8), Pressed: false})
	h.Tick()

	// iswalpha edge cases.
	require.False(t, iswalpha(192))
	require.False(t, iswalpha(220))
	require.False(t, iswalpha(170))
	require.False(t, iswalpha(181))
	require.False(t, iswalpha(186))
	require.True(t, iswalpha('a'))
	require.False(t, iswalpha('1'))
}
