package gui

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/alloc/handles"
)

func TestMain(m *testing.M) {
	handles.Init()
	code := m.Run()
	handles.Release()
	os.Exit(code)
}

type testRenderEnv struct {
	g      *GUI
	r      *noxrender.NoxRender
	pix    *noximage.Image16
	font   unsafe.Pointer
	images []*noxrender.Image
}

func makeRawType2Pixdata(w, h int, col noxcolor.Color16) []byte {
	buf := make([]byte, 17+w*h*2)
	binary.LittleEndian.PutUint32(buf[0:4], uint32(w))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(h))
	binary.LittleEndian.PutUint32(buf[8:12], 0)
	binary.LittleEndian.PutUint32(buf[12:16], 0)
	buf[16] = 0
	c16 := col.Color16()
	for i := 0; i < w*h; i++ {
		binary.LittleEndian.PutUint16(buf[17+i*2:17+i*2+2], c16)
	}
	return buf
}

func writeSyntheticBag(t *testing.T, dir string, imgPixdata [][]byte) {
	t.Helper()
	var bagBuf bytes.Buffer
	for _, d := range imgPixdata {
		bagBuf.Write(d)
	}

	var idxBuf bytes.Buffer
	// Header: uncompressed magic 0xFAEDBCEA, size, segCnt=1, psz1, hdr2, cnt2.
	_ = binary.Write(&idxBuf, binary.LittleEndian, uint32(0xFAEDBCEA))
	_ = binary.Write(&idxBuf, binary.LittleEndian, uint32(bagBuf.Len()))
	_ = binary.Write(&idxBuf, binary.LittleEndian, uint32(1))
	_ = binary.Write(&idxBuf, binary.LittleEndian, uint32(0))
	_ = binary.Write(&idxBuf, binary.LittleEndian, uint32(0))
	_ = binary.Write(&idxBuf, binary.LittleEndian, uint32(len(imgPixdata)))

	// Segment 0: 4 skipped bytes, size, count.
	_ = binary.Write(&idxBuf, binary.LittleEndian, uint32(0))
	_ = binary.Write(&idxBuf, binary.LittleEndian, uint32(bagBuf.Len()))
	_ = binary.Write(&idxBuf, binary.LittleEndian, int32(len(imgPixdata)))

	for i, d := range imgPixdata {
		name := []byte{byte('a' + i), '.', 'p', 'c', 'x', 0}
		idxBuf.WriteByte(byte(len(name)))
		idxBuf.Write(name)
		idxBuf.WriteByte(2) // type 2: direct 16-bit copy without override lookup
		_ = binary.Write(&idxBuf, binary.LittleEndian, uint32(len(d)))
		_ = binary.Write(&idxBuf, binary.LittleEndian, uint32(0))
	}

	require.NoError(t, os.WriteFile(filepath.Join(dir, "video.bag"), bagBuf.Bytes(), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "video.idx"), idxBuf.Bytes(), 0600))
}

func newTestRenderEnv(t *testing.T, w, h int) *testRenderEnv {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{noxfont.DefaultFile, noxfont.LargeFile, noxfont.NumbersFile, noxfont.SmallFile} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name+".ttf"), goregular.TTF, 0600))
	}

	colors := []noxcolor.Color16{
		noxcolor.RGB5551Color(200, 40, 40),
		noxcolor.RGB5551Color(40, 200, 40),
		noxcolor.RGB5551Color(40, 40, 200),
		noxcolor.RGB5551Color(200, 200, 40),
		noxcolor.RGB5551Color(200, 40, 200),
		noxcolor.RGB5551Color(40, 200, 200),
		noxcolor.RGB5551Color(180, 180, 180),
		noxcolor.RGB5551Color(120, 80, 220),
	}
	pixList := make([][]byte, len(colors))
	for i, c := range colors {
		pixList[i] = makeRawType2Pixdata(4, 4, c)
	}
	writeSyntheticBag(t, dir, pixList)

	origData := datapath.Data()
	origWD, err := os.Getwd()
	require.NoError(t, err)
	datapath.SetData(dir)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() {
		_ = os.Chdir(origWD)
		datapath.SetData(origData)
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := noxrender.NewRender(logger, nil)
	rd, freeRD := noxrender.NewRenderData()
	rd.SetClip(true)
	// Leave 1px bottom margin for nox_client_drawImg_bbb_4C7860's pos.Y+1 offset.
	rd.SetClipRect(image.Rect(0, 0, w, h-1))
	r.SetData(rd)
	pix := noximage.NewImage16(image.Rect(0, 0, w, h))
	r.SetPixBuffer(pix)

	require.NoError(t, r.Fonts.Load(0))
	require.NoError(t, r.Bag.ReadVideoBag())

	g := New(r)
	t.Cleanup(func() {
		g.DestroyAll()
		r.Bag.Free()
		r.Fonts.Free()
		freeRD()
	})

	imgs := make([]*noxrender.Image, len(colors))
	for i := range colors {
		imgs[i] = r.Bag.ImageByIndex(i)
	}
	g.SetBorders(Borders{
		CornerUL:        imgs[0],
		CornerUR:        imgs[1],
		CornerLL:        imgs[2],
		CornerLR:        imgs[3],
		Horizontal:      imgs[4],
		HorizontalShort: imgs[5],
		Vertical:        imgs[6],
		VerticalShort:   imgs[7],
	})

	return &testRenderEnv{
		g:      g,
		r:      r,
		pix:    pix,
		font:   r.Fonts.FontPtrByName(noxfont.DefaultName),
		images: imgs,
	}
}

func countNonZeroPixels(pix *noximage.Image16) int {
	n := 0
	for _, v := range pix.Pix {
		if v != 0 {
			n++
		}
	}
	return n
}

func clearPix(pix *noximage.Image16) {
	clear(pix.Pix)
}

type mockSeatInput struct {
	onInput []func(ev seat.InputEvent)
}

func (m *mockSeatInput) InputTick()                                         {}
func (m *mockSeatInput) ReplaceInputs(cfg seat.InputConfig) seat.InputConfig { return cfg }
func (m *mockSeatInput) OnInput(fnc func(ev seat.InputEvent))               { m.onInput = append(m.onInput, fnc) }
func (m *mockSeatInput) SetTextInput(bool)                                  {}
func (m *mockSeatInput) emit(ev seat.InputEvent) {
	for _, f := range m.onInput {
		f(ev)
	}
}

type errByteReader struct {
	data []byte
	pos  int
	err  error
}

func (r *errByteReader) ReadByte() (byte, error) {
	if r.pos < len(r.data) {
		b := r.data[r.pos]
		r.pos++
		return b, nil
	}
	return 0, r.err
}

func TestDifferentialDefaultsDialogStatusStyle(t *testing.T) {
	// defaults.go
	var def StyleDefaults
	col := noxcolor.RGB5551Color(10, 20, 30)
	def.SetColors(col)
	require.Equal(t, col, def.EnabledColor)
	require.Equal(t, col, def.DisabledColor)
	require.Equal(t, col, def.BackgroundColor)
	require.Equal(t, col, def.HighlightColor)
	require.Equal(t, col, def.SelectedColor)
	require.Equal(t, col, def.TextColor)

	// dialog.go
	df := DialogOKButton | DialogHelpButton
	require.True(t, df.Has(DialogOKButton))
	require.True(t, df.Has(DialogHelpButton))
	require.False(t, df.Has(DialogCancelButton))

	// status.go
	var sf StatusFlags
	require.True(t, sf.HasNone(StatusEnabled|StatusHidden))
	sf.Set(StatusEnabled | StatusHidden | StatusFlags(1<<20))
	require.True(t, sf.Has(StatusEnabled))
	require.False(t, sf.HasNone(StatusEnabled))
	require.True(t, sf.IsEnabled())
	require.True(t, sf.IsHidden())
	require.Equal(t, []StatusFlags{StatusEnabled, StatusHidden, StatusFlags(1 << 20)}, sf.Split())
	require.Equal(t, "Enabled | Hidden | 0x100000", sf.String())
	require.Equal(t, "", StatusFlags(0).String())

	// style.go
	var st StyleFlags
	allStyles := []struct {
		flag StyleFlags
		pred func(StyleFlags) bool
	}{
		{StylePushButton, StyleFlags.IsPushButton},
		{StyleRadioButton, StyleFlags.IsRadioButton},
		{StyleCheckBox, StyleFlags.IsCheckBox},
		{StyleVertSlider, StyleFlags.IsVertSlider},
		{StyleHorizSlider, StyleFlags.IsHorizSlider},
		{StyleScrollListBox, StyleFlags.IsScrollListBox},
		{StyleEntryField, StyleFlags.IsEntryField},
		{StyleStaticText, StyleFlags.IsStaticText},
		{StyleProgressBar, StyleFlags.IsProgressBar},
		{StyleUserWindow, StyleFlags.IsUserWindow},
	}
	for _, tc := range allStyles {
		require.False(t, st.Has(tc.flag))
		require.False(t, tc.pred(st))
		st.Set(tc.flag)
		require.True(t, st.Has(tc.flag))
		require.True(t, tc.pred(st))
	}
}

func TestDifferentialParse(t *testing.T) {
	// ReadNextToken: leading whitespace, internal whitespace normalized, semicolon delimiter, EOF with/without token.
	br := bytes.NewBufferString("  \t\nalpha\t\tbeta ;  gamma")
	tok, err := ReadNextToken(br)
	require.NoError(t, err)
	require.Equal(t, "alpha  beta ", tok)

	tok, err = ReadNextToken(br)
	require.NoError(t, err)
	require.Equal(t, "gamma", tok)

	tok, err = ReadNextToken(br)
	require.Equal(t, io.EOF, err)
	require.Equal(t, "", tok)

	// Non-EOF read error returns partial token + error.
	boom := errors.New("read failed")
	tok, err = ReadNextToken(&errByteReader{data: []byte("abc"), err: boom})
	require.Equal(t, boom, err)
	require.Equal(t, "abc", tok)

	// ParseNextField, ParseNextUintField, ParseNextIntField.
	v, rest := ParseNextField(" \tfoo bar baz")
	require.Equal(t, "foo", v)
	require.Equal(t, "bar baz", rest)

	v, rest = ParseNextField("  single")
	require.Equal(t, "single", v)
	require.Equal(t, "", rest)

	u, rest := ParseNextUintField("  42 -7")
	require.Equal(t, uint(42), u)
	iv, rest := ParseNextIntField(rest)
	require.Equal(t, -7, iv)
	require.Equal(t, "", rest)

	// ParseColor & ParseColorTransp.
	r, g, b := ParseColor("12 34 56")
	require.Equal(t, []int{12, 34, 56}, []int{r, g, b})

	c, ok := ParseColorTransp("TRANSPARENT")
	require.True(t, ok)
	require.Equal(t, color.Transparent, c)

	c, ok = ParseColorTransp("10 20 30")
	require.True(t, ok)
	require.Equal(t, color.NRGBA{R: 10, G: 20, B: 30, A: 0xff}, c)
}

func TestDifferentialState(t *testing.T) {
	const (
		stTest1 StateID = 9001
		stTest2 StateID = 9002
		stTest3 StateID = 9003
	)
	t.Cleanup(func() {
		delete(stateByID, stTest1)
		delete(stateByID, stTest2)
		delete(stateByID, stTest3)
	})

	require.Panics(t, func() { RegisterState(0, "bad", func() bool { return true }) })
	require.Panics(t, func() { RegisterState(stTest1, "nilfn", nil) })

	called := 0
	RegisterState(stTest1, "TestOne", func() bool {
		called++
		return false
	})
	require.Panics(t, func() { RegisterState(stTest1, "dup", func() bool { return true }) })
	RegisterState(stTest2, "", func() bool { return true })

	require.Equal(t, "<none>", StateNone.String())
	require.Equal(t, "TestOne", stTest1.String())
	require.Equal(t, "gui.StateID(9002)", stTest2.String())
	require.Equal(t, "gui.StateID(9003)", stTest3.String())

	var st State
	require.Equal(t, StateNone, st.Current())
	st.Pop() // empty pop is a no-op
	require.Equal(t, StateNone, st.Current())
	require.True(t, st.Switch()) // StateNone has no handler -> true

	require.True(t, st.Push(stTest1))
	require.False(t, st.Push(stTest1)) // duplicate push ignored
	require.Equal(t, stTest1, st.Current())
	require.False(t, st.Switch())
	require.Equal(t, 1, called)

	require.True(t, st.Push(stTest2))
	require.True(t, st.Push(stTest3))
	require.True(t, st.Switch()) // unregistered state -> true
	st.PopUntil(stTest1)
	require.Equal(t, stTest1, st.Current())
	st.Pop()
	require.Equal(t, StateNone, st.Current())
}

func TestDifferentialEvents(t *testing.T) {
	// EventResp helpers
	require.False(t, EventRespBool(nil))
	require.True(t, EventRespBool(RawEventResp(1)))
	require.False(t, EventRespBool(RawEventResp(0)))
	require.Equal(t, 0, EventRespInt(nil))
	require.Equal(t, 42, EventRespInt(RawEventResp(42)))
	require.Nil(t, EventRespPtr(nil))
	var dummy int
	ptr := unsafe.Pointer(&dummy)
	require.Equal(t, ptr, EventRespPtr(RawEventResp(ptr)))

	// Built-in event round-trips & validation panics.
	wi := WindowInit{}
	require.Equal(t, 1, wi.EventCode())
	a1, a2 := wi.EventArgsC()
	require.Equal(t, WindowInit{}, AsWindowEvent(wi.EventCode(), a1, a2))
	require.Panics(t, func() { AsWindowEvent(1, 1, 0) })
	require.Panics(t, func() { AsWindowEvent(1, 0, 1) })

	wd := WindowDestroy{Targ: nil}
	require.Equal(t, 2, wd.EventCode())
	a1, a2 = wd.EventArgsC()
	require.Equal(t, WindowDestroy{}, AsWindowEvent(wd.EventCode(), a1, a2))
	require.Panics(t, func() { AsWindowEvent(2, 1, 0) })
	require.Panics(t, func() { AsWindowEvent(2, 0, 1) })

	kp1 := WindowKeyPress{Key: keybind.KeyEnter, Pressed: true}
	a1, a2 = kp1.EventArgsC()
	require.Equal(t, kp1, AsWindowEvent(kp1.EventCode(), a1, a2))
	kp2 := WindowKeyPress{Key: keybind.KeySpace, Pressed: false}
	a1, a2 = kp2.EventArgsC()
	require.Equal(t, kp2, AsWindowEvent(kp2.EventCode(), a1, a2))

	nc := WindowNewChild{ID: 77}
	a1, a2 = nc.EventArgsC()
	require.Equal(t, nc, AsWindowEvent(nc.EventCode(), a1, a2))
	require.Panics(t, func() { AsWindowEvent(nc.EventCode(), 77, 1) })

	f1 := WindowFocus(true)
	a1, a2 = f1.EventArgsC()
	require.Equal(t, f1, AsWindowEvent(f1.EventCode(), a1, a2))
	f0 := WindowFocus(false)
	a1, a2 = f0.EventArgsC()
	require.Equal(t, f0, AsWindowEvent(f0.EventCode(), a1, a2))
	require.Panics(t, func() { AsWindowEvent(f0.EventCode(), 0, 1) })

	ms := &WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN, Pos: image.Pt(123, 456)}
	a1, a2 = ms.EventArgsC()
	require.Equal(t, ms, AsWindowEvent(ms.EventCode(), a1, a2))
	require.Panics(t, func() { AsWindowEvent(int(input.NOX_MOUSE_LEFT_DOWN), a1, 1) })

	mu := &WindowMouseUnk{Event: 17, Pos: image.Pt(11, 22)}
	a1, a2 = mu.EventArgsC()
	require.Equal(t, mu, AsWindowEvent(mu.EventCode(), a1, a2))
	mu18 := &WindowMouseUnk{Event: 18, Pos: image.Pt(33, 44)}
	a1, a2 = mu18.EventArgsC()
	require.Equal(t, mu18, AsWindowEvent(mu18.EventCode(), a1, a2))

	re := &RawEvent{Event: 9999, Arg1: 10, Arg2: 20}
	a1, a2 = re.EventArgsC()
	require.Equal(t, re, AsWindowEvent(re.EventCode(), a1, a2))

	// RegisterWindowEvent duplicate panic and unregister cleanup.
	customEv := &RawEvent{Event: 0x7777}
	t.Cleanup(func() { delete(winEventTypes, 0x7777) })
	RegisterWindowEvent(customEv, func(a1, a2 uintptr) WindowEvent {
		return &RawEvent{Event: 0x7777, Arg1: a1 + 1, Arg2: a2}
	})
	require.Panics(t, func() {
		RegisterWindowEvent(customEv, func(a1, a2 uintptr) WindowEvent { return nil })
	})
	got := AsWindowEvent(0x7777, 5, 6)
	require.Equal(t, &RawEvent{Event: 0x7777, Arg1: 6, Arg2: 6}, got)
	RegisterWindowEvent(customEv, nil)
}

func TestDifferentialAnim(t *testing.T) {
	origSpeed := AnimSpeed
	origState := animGlobalState
	origList := animList
	origMainBg := MainBg
	t.Cleanup(func() {
		for animList != nil {
			animList.Free()
		}
		AnimSpeed = origSpeed
		animGlobalState = origState
		animList = origList
		MainBg = origMainBg
	})
	animList = nil
	AnimSpeed = 1

	require.Panics(t, func() { NewAnimFunc("nil", nil) })

	g := New(nil)
	t.Cleanup(g.DestroyAll)

	bgFocused := 0
	MainBg = g.NewWindowRaw(nil, StatusEnabled, 0, 0, 10, 10, func(win *Window, ev WindowEvent) WindowEventResp {
		if f, ok := ev.(WindowFocus); ok && bool(f) {
			bgFocused++
			return RawEventResp(1)
		}
		return nil
	})

	// Nil receiver guards.
	var nilAnim *Anim
	nilAnim.Free()
	require.Equal(t, AnimState(-1), nilAnim.State())
	require.Nil(t, nilAnim.Window())

	// Positive dpIn, negative dpOut (and vice versa on second anim) so all 4 direction branches run.
	w1 := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 20, 20, nil)
	a1 := NewAnim(w1, image.Pt(10, 20), image.Pt(0, 0), image.Pt(6, 12), image.Pt(-6, -12))
	a1.StateID = 101
	require.Equal(t, image.Pt(0, 0), w1.Offs())
	require.Equal(t, AnimIn, AnimGlobalState())
	require.Equal(t, 0, a1.Func12())
	require.Equal(t, 0, a1.Func13())

	f12Calls, f13Calls, doneInCalls, doneOutCalls := 0, 0, 0, 0
	a1.Func12Ptr = NewAnimFunc("f12", func() int { f12Calls++; return 12 })
	a1.Func13Ptr = NewAnimFunc("f13", func() int { f13Calls++; return 13 })
	a1.FncDoneInPtr = NewAnimFunc("doneIn", func() int { doneInCalls++; return 1 })
	a1.FncDoneOutPtr = NewAnimFunc("doneOut", func() int { doneOutCalls++; return 1 })
	require.Equal(t, 12, a1.Func12())
	require.Equal(t, 13, a1.Func13())
	require.Equal(t, 1, f12Calls)
	require.Equal(t, 1, f13Calls)

	// Second anim with negative dpIn and positive dpOut; also populates animList.prev.
	w2 := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 20, 20, nil)
	a2 := NewAnim(w2, image.Pt(0, 0), image.Pt(10, 20), image.Pt(-6, -12), image.Pt(6, 12))
	a2.StateID = 102

	// Third idle anim to exercise list middle/head/tail Free and AnimTick skip branch.
	w3 := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 10, 10, nil)
	a3 := NewAnim(w3, image.Pt(0, 0), image.Pt(0, 0), image.Pt(1, 1), image.Pt(1, 1))
	a3.StateID = 103
	a3.SetState(AnimInDone)

	require.Equal(t, a1, FindAnimForStateID(101))
	require.Equal(t, a2, FindAnimForStateID(102))
	require.Nil(t, FindAnimForStateID(999))

	// Tick 1: partial progress (not maxed yet for either a1 or a2).
	AnimTick()
	require.Equal(t, image.Pt(6, 12), w1.Offs())
	require.Equal(t, AnimIn, a1.State())
	require.Equal(t, image.Pt(4, 8), w2.Offs())
	require.Equal(t, AnimIn, a2.State())

	// Tick 2: both complete AnimIn.
	AnimTick()
	require.Equal(t, image.Pt(10, 20), w1.Offs())
	require.Equal(t, AnimInDone, a1.State())
	require.Equal(t, image.Pt(0, 0), w2.Offs())
	require.Equal(t, AnimInDone, a2.State())
	require.Equal(t, AnimInDone, AnimGlobalState())
	require.Equal(t, 1, doneInCalls)
	require.GreaterOrEqual(t, bgFocused, 1)

	// Switch both to AnimOut and tick twice.
	a1.SetState(AnimOut)
	a2.SetState(AnimOut)
	SetAnimGlobalState(AnimOut)
	AnimTick()
	require.Equal(t, image.Pt(4, 8), w1.Offs())
	require.Equal(t, AnimOut, a1.State())
	require.Equal(t, image.Pt(6, 12), w2.Offs())
	require.Equal(t, AnimOut, a2.State())

	AnimTick()
	require.Equal(t, image.Pt(0, 0), w1.Offs())
	require.Equal(t, AnimOutDone, a1.State())
	require.Equal(t, image.Pt(10, 20), w2.Offs())
	require.Equal(t, AnimOutDone, a2.State())
	require.Equal(t, AnimOutDone, AnimGlobalState())
	require.Equal(t, 1, doneOutCalls)

	// Free middle (a2), head (a3), tail (a1).
	a2.Free()
	a3.Free()
	a1.Free()
	require.Nil(t, animList)
}

func TestDifferentialWindowAndGUI(t *testing.T) {
	env := newTestRenderEnv(t, 160, 160)
	g := env.g
	require.Equal(t, env.r, g.Render())

	// Nil / dead Window guards and GUI lookup panics.
	var nilWin *Window
	require.Nil(t, nilWin.GUI())
	require.Nil(t, nilWin.ext())
	require.Equal(t, uint(0), nilWin.ID())
	require.Equal(t, -2, nilWin.SetID(1))
	require.Equal(t, StatusFlags(0), nilWin.GetFlags())
	require.Equal(t, image.Point{}, nilWin.Offs())
	require.Equal(t, image.Point{}, nilWin.End())
	require.Equal(t, image.Point{}, nilWin.Size())
	require.Equal(t, -2, nilWin.CopyDrawData(nil))
	require.Nil(t, nilWin.Next())
	require.Nil(t, nilWin.Prev())
	require.Nil(t, nilWin.Parent())
	require.Equal(t, -2, nilWin.SetParent(nil))
	require.Nil(t, nilWin.Field100())
	nilWin.Show()
	nilWin.ToggleHidden()
	nilWin.SetHidden(true)
	nilWin.Hide()
	require.Equal(t, image.Point{}, nilWin.GlobalPos())
	require.False(t, nilWin.IsChild(nilWin))
	require.Nil(t, nilWin.ChildByID(1))
	require.Nil(t, nilWin.ChildByPos(image.Pt(0, 0)))
	nilWin.SetFunc93(nil)
	nilWin.SetFunc94(nil)
	nilWin.SetDraw(nil)
	nilWin.SetTooltipFunc(nil)
	nilWin.SetAllFuncs(nil, nil, nil)
	nilWin.SetPos(image.Pt(1, 2))
	require.Nil(t, nilWin.Func93(WindowInit{}))
	require.Nil(t, nilWin.Func94(WindowInit{}))
	nilWin.Draw()
	nilWin.TooltipFunc(0)
	nilWin.Focus()
	require.False(t, nilWin.Capture(true))
	require.Equal(t, -2, nilWin.ShowModal())
	require.Equal(t, -2, nilWin.StackPush())
	require.Equal(t, -2, nilWin.StackPop())
	nilWin.Destroy()
	require.False(t, nilWin.drawRecursive())

	// Nil GUI focus, nil stackPush/Pop/showModal/setParent/capture, nil WindowData.gui().
	var nilGUI *GUI
	nilGUI.Focus(nil)
	require.Equal(t, -2, g.stackPush(nil))
	require.Equal(t, -2, g.stackPop(nil))
	require.Equal(t, -2, g.showModal(nil))
	require.Equal(t, -2, g.setParent(nil, nil))
	require.False(t, g.capture(nil))
	var nilData *WindowData
	require.Nil(t, nilData.gui())
	orphanData, freeOrphanData := NewWindowData()
	defer freeOrphanData()
	require.Nil(t, orphanData.gui())

	// Unassociated alive & deallocated window panics in win.GUI().
	aliveOrphan := &Window{id: 5}
	require.Panics(t, func() { aliveOrphan.GUI() })
	deadOrphan := &Window{Flags: StatusDestroyed}
	require.Panics(t, func() { deadOrphan.GUI() })

	// WrapFuncC / WrapDrawFuncC nil and non-nil.
	require.Nil(t, WrapFuncC(nil))
	require.Nil(t, WrapDrawFuncC(nil))
	procCB := NewWindowProcFunc("test_proc", func(win *Window, ev uint32, a1, a2 uintptr) uintptr {
		if ev == 100 {
			return 0
		}
		return uintptr(ev) + a1 + a2
	})
	wrappedProc := WrapFuncC(procCB)
	require.Nil(t, wrappedProc(nil, &RawEvent{Event: 100}))
	require.Equal(t, RawEventResp(108), wrappedProc(nil, &RawEvent{Event: 101, Arg1: 3, Arg2: 4}))

	drawCB := NewWindowDrawFunc("test_draw", func(win *Window, draw *WindowData) int { return 7 })
	require.Equal(t, 7, WrapDrawFuncC(drawCB)(nil, nil))

	// Create top-level windows across layers: below, middle, above.
	var initCount, newChildCount int
	parentDraw, freeParentDraw := NewWindowData()
	defer freeParentDraw()
	parentDraw.SetBackgroundColor(noxcolor.RGB5551Color(20, 40, 60))

	wBelow := g.NewUserWindow(nil, 10, StatusEnabled|StatusBelow, 10, 10, 40, 40, parentDraw, func(win *Window, ev WindowEvent) WindowEventResp {
		switch e := ev.(type) {
		case WindowInit:
			initCount++
		case WindowNewChild:
			newChildCount++
			require.Equal(t, uint(11), e.ID)
		case WindowFocus:
			if bool(e) {
				return RawEventResp(1)
			}
		}
		return nil
	})
	require.Equal(t, 1, initCount)
	require.Equal(t, -3, wBelow.CopyDrawData(nil))
	require.True(t, wBelow.DrawData().Style.IsUserWindow())
	require.Equal(t, g, wBelow.DrawData().gui()) // extData lookup when Window == nil

	// Exercise default nil callbacks installed by SetFunc93(nil) / SetFunc94(nil).
	wMid := g.NewWindowRaw(nil, StatusEnabled|StatusImage, 20, 20, 30, 30, nil)
	wMid.SetID(20)
	require.Nil(t, wMid.Func93(WindowInit{}))
	require.Nil(t, wMid.Func94(WindowInit{}))

	wAbove := g.NewWindowRaw(nil, StatusEnabled|StatusAbove, 30, 30, 20, 20, nil)
	wAbove.SetID(30)
	require.Equal(t, wAbove, g.Last())

	// WindowData accessors, colors, images, font, tooltip, defaults.
	wd := wMid.DrawData()
	wd.Window = wMid
	require.Equal(t, g, wd.gui())
	require.NotNil(t, wd.C())
	wd.Field0Set(0x2, true)
	require.Equal(t, uint32(0x2), wd.Field0)
	wd.Field0Set(0x2, false)
	require.Equal(t, uint32(0), wd.Field0)
	wd.SetGroup(9)
	require.Equal(t, 9, wd.Group())
	wd.SetText("hello")
	require.Equal(t, "hello", wd.Text())
	wd.SetTooltip(nil, "short tip")
	require.Equal(t, "short tip", wd.Tooltip())
	longTip := string(bytes.Repeat([]byte{'x'}, 80))
	sm := strman.New()
	wd.SetTooltip(sm, longTip)
	require.Equal(t, string(bytes.Repeat([]byte{'x'}, 63)), wd.Tooltip())

	var defs StyleDefaults
	defs.SetColors(noxcolor.RGB5551Color(100, 110, 120))
	wd.SetDefaults(defs)
	require.Equal(t, noxcolor.RGB5551Color(100, 110, 120).Color32(), wd.EnabledColor().Color32())
	require.Equal(t, noxcolor.RGB5551Color(100, 110, 120).Color32(), wd.DisabledColor().Color32())
	require.Equal(t, noxcolor.RGB5551Color(100, 110, 120).Color32(), wd.HighlightColor().Color32())
	require.Equal(t, noxcolor.RGB5551Color(100, 110, 120).Color32(), wd.SelectedColor().Color32())
	require.Equal(t, noxcolor.RGB5551Color(100, 110, 120).Color32(), wd.BackgroundColor().Color32())
	require.Equal(t, noxcolor.RGB5551Color(100, 110, 120).Color32(), wd.TextColor().Color32())

	wd.SetBackgroundImage(env.images[0])
	wd.SetEnabledImage(env.images[1])
	wd.SetDisabledImage(env.images[2])
	wd.SetHighlightImage(env.images[3])
	wd.SetSelectedImage(env.images[4])
	require.Equal(t, env.images[0], wd.BackgroundImage())
	require.Equal(t, env.images[1], wd.EnabledImage())
	require.Equal(t, env.images[2], wd.DisabledImage())
	require.Equal(t, env.images[3], wd.HighlightImage())
	require.Equal(t, env.images[4], wd.SelectedImage())

	wd.SetFont(env.font)
	require.Equal(t, env.font, wd.FontC())
	require.NotNil(t, wd.Font())
	wd.SetImagePoint(image.Pt(2, 3))
	require.Equal(t, image.Pt(2, 3), wd.ImagePoint())

	// Draw all 3 layers (including drawDefault both image Highlight/Bg and non-image).
	clearPix(env.pix)
	g.Draw()
	require.Greater(t, countNonZeroPixels(env.pix), 0)
	wd.Field0Set(0x2, true)
	g.Draw() // highlight image branch in drawDefault
	wd.Field0Set(0x2, false)

	// Children, GlobalPos, IsChild, ChildByID, ChildByPos, SetParent, unlink cases.
	childDraw, freeChildDraw := NewWindowData()
	defer freeChildDraw()
	c1 := g.NewUserWindow(wBelow, 11, StatusEnabled, 5, 5, 20, 20, childDraw, nil)
	require.Equal(t, 1, newChildCount)
	c2 := g.NewWindowRaw(wBelow, StatusEnabled, 6, 6, 15, 15, nil)
	c2.SetID(12)
	c3 := g.NewWindowRaw(wBelow, StatusEnabled|StatusHidden, 6, 6, 15, 15, nil)
	c3.SetID(13)
	grand := g.NewWindowRaw(c2, StatusEnabled, 2, 2, 5, 5, nil)
	grand.SetID(14)

	require.Equal(t, image.Pt(18, 18), grand.GlobalPos())
	require.True(t, wBelow.IsChild(grand))
	require.False(t, wMid.IsChild(grand))
	require.True(t, wBelow.PointIn(image.Pt(15, 15)))
	require.False(t, wBelow.PointIn(image.Pt(99, 99)))
	require.Equal(t, grand, g.ChildByID(14))
	require.Nil(t, g.ChildByID(9999))
	require.Equal(t, grand, wBelow.ChildByPos(image.Pt(20, 20)))
	require.Equal(t, wBelow, wBelow.ChildByPos(image.Pt(100, 100)))
	require.True(t, wBelow.drawRecursive()) // draws parent + nested children recursively

	// fixCoords with negative dimensions (off > end).
	negWin := g.NewWindowRaw(nil, StatusEnabled, 50, 60, -10, -20, nil)
	require.Equal(t, image.Pt(40, 40), negWin.Offs())
	require.Equal(t, image.Pt(50, 60), negWin.End())
	negWin.setParent(nil) // nil parent guard

	// SetParent: child->top, top->child, child->different parent, unlink middle/oldest/newest/only.
	require.Equal(t, 0, c2.SetParent(nil))    // middle child unlinked & moved to top
	require.Equal(t, 0, c2.SetParent(wAbove)) // top removed & added as only child of wAbove
	require.Equal(t, 0, c2.SetParent(nil))    // only child unlinked
	require.Equal(t, 0, c3.SetParent(nil))    // newest child (Field100Ptr) unlinked
	require.Equal(t, 0, c1.SetParent(nil))    // remaining child unlinked

	// Hide / Show / ToggleHidden / SetHidden + ValXXX flag.
	g.ValXXX = 2
	wAbove.Hide()
	require.True(t, wAbove.GetFlags().IsHidden())
	require.Equal(t, 1, g.ValXXX)
	wAbove.ToggleHidden()
	require.False(t, wAbove.GetFlags().IsHidden())
	wAbove.SetHidden(true)
	require.True(t, wAbove.GetFlags().IsHidden())
	wAbove.SetHidden(false)
	require.False(t, wAbove.GetFlags().IsHidden())

	// ShowModal: top-level succeeds, child returns -3.
	require.Equal(t, 0, wBelow.ShowModal())
	require.Equal(t, wBelow, g.Last())
	require.Equal(t, -3, grand.ShowModal())

	// Focus, NoFocus, loss of focus, fallback to nil when unaccepted.
	noFocusWin := g.NewWindowRaw(nil, StatusEnabled|StatusNoFocus, 0, 0, 10, 10, nil)
	wBelow.Focus()
	require.Equal(t, wBelow, g.Focused())
	noFocusWin.Focus()
	require.Equal(t, wBelow, g.Focused()) // ignored due to StatusNoFocus
	wMid.Focus()                          // wMid returns nil for WindowFocus(true)
	require.Nil(t, g.Focused())

	// Capture / uncapture.
	require.True(t, wBelow.Capture(true))
	require.Equal(t, wBelow, g.Captured())
	require.False(t, wMid.Capture(true)) // already captured
	wMid.Capture(false)                  // wrong window does not clear
	require.Equal(t, wBelow, g.Captured())
	require.True(t, wBelow.Capture(false))
	require.Nil(t, g.Captured())

	// StackPush / StackPop / StackHead.
	require.Nil(t, g.StackHead())
	require.Equal(t, -1, wBelow.StackPop())
	require.Equal(t, -3, grand.StackPush()) // non-root window
	require.Equal(t, 0, wBelow.StackPush())
	require.Equal(t, wBelow, g.StackHead())
	require.Equal(t, -1, wMid.StackPop()) // not head
	require.Equal(t, 0, wBelow.StackPop())
	require.Nil(t, g.StackHead())

	// ProcessKeys & processKey.
	ms := &mockSeatInput{}
	inp := input.New(slog.New(slog.NewTextHandler(io.Discard, nil)), ms, false, 0)
	// No focus -> ignored.
	g.processKey(inp, keybind.KeyA)

	var handledKeys []keybind.Key
	keyPar := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 10, 10, func(win *Window, ev WindowEvent) WindowEventResp {
		if f, ok := ev.(WindowFocus); ok && bool(f) {
			return RawEventResp(1)
		}
		return nil
	})
	keyPar.SetFunc93(func(win *Window, ev WindowEvent) WindowEventResp {
		if kp, ok := ev.(WindowKeyPress); ok {
			handledKeys = append(handledKeys, kp.Key)
			if kp.Key == keybind.KeyA {
				return RawEventResp(1)
			}
		}
		return nil
	})
	keyPar.Focus()
	require.Equal(t, keyPar, g.Focused())

	g.processKey(inp, 0) // key == 0 guard
	ms.emit(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: true})
	ms.emit(&seat.KeyboardEvent{Key: keybind.KeyB, Pressed: true})
	inp.Tick()
	g.ProcessKeys(inp)
	require.Contains(t, handledKeys, keybind.KeyA)
	require.Contains(t, handledKeys, keybind.KeyB)
	require.True(t, inp.GetKeyFlag(keybind.KeyA))
	require.False(t, inp.GetKeyFlag(keybind.KeyB))
	// Second pass hits inp.GetKeyFlag(key) == true for KeyA.
	g.processKey(inp, keybind.KeyA)

	// Fallback C-style function pointers on Window (Func93, dispatch94, Draw, TooltipFunc).
	cWin := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 10, 10, nil)
	cExt := cWin.ext()
	cExt.Func93 = nil
	cExt.Func94 = nil
	cExt.Draw = nil
	require.Nil(t, cWin.Func93(WindowInit{}))
	require.Nil(t, cWin.Func94(WindowInit{}))
	cWin.Draw()
	cWin.TooltipFunc(123)

	var drawCalled, tipCalled int
	cWin.field93 = procCB
	cWin.field94 = procCB
	cWin.drawFunc = NewWindowDrawFunc("c_draw", func(win *Window, draw *WindowData) int {
		drawCalled++
		return 1
	})
	cWin.SetTooltipFunc(NewWindowTooltipFunc("c_tip", func(win *Window, draw *WindowData, a1 uintptr) {
		tipCalled++
		require.Equal(t, uintptr(77), a1)
	}))
	require.Nil(t, cWin.Func93(&RawEvent{Event: 100}))
	require.Equal(t, RawEventResp(105), cWin.Func93(&RawEvent{Event: 101, Arg1: 2, Arg2: 2}))
	require.Nil(t, cWin.Func94(&RawEvent{Event: 100}))
	require.Equal(t, RawEventResp(106), cWin.Func94(&RawEvent{Event: 101, Arg1: 2, Arg2: 3}))
	cWin.Draw()
	cWin.TooltipFunc(77)
	require.Equal(t, 1, drawCalled)
	require.Equal(t, 1, tipCalled)

	// Destroy entry field while focused, plus captured/stack/ActiveXXX/WinYYY/children cleanup.
	entryFocusLost := 0
	var entryData EntryFieldData
	entryWin := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 50, 20, func(win *Window, ev WindowEvent) WindowEventResp {
		if f, ok := ev.(WindowFocus); ok {
			if bool(f) {
				return RawEventResp(1)
			}
			entryFocusLost++
		}
		return nil
	})
	entryWin.DrawData().Style = StyleEntryField
	entryWin.WidgetData = entryData.CWidgetData()
	_ = g.NewWindowRaw(entryWin, StatusEnabled, 0, 0, 5, 5, nil) // child destroyed recursively
	entryWin.Focus()
	require.True(t, entryWin.Capture(true))
	require.Equal(t, 0, entryWin.StackPush())
	g.ActiveXXX = entryWin
	g.WinYYY = entryWin
	require.False(t, g.GameexCheck())

	g.destroyWindow(nil) // nil/dead guard
	entryWin.Destroy()
	require.Equal(t, 1, entryFocusLost)
	require.Nil(t, g.Focused())
	require.Nil(t, g.Captured())
	require.Nil(t, g.StackHead())
	require.Nil(t, g.ActiveXXX)
	require.Nil(t, g.WinYYY)
	require.False(t, g.GameexCheck()) // g.free != nil

	// Re-attach dangling refs onto freed window to exercise defensive cleanup in FreeDestroyed.
	g.captured = entryWin
	g.focused = entryWin
	g.stack = &windowRef{Win: entryWin}
	g.ActiveXXX = entryWin
	g.WinYYY = entryWin
	g.FreeDestroyed()
	require.Nil(t, g.captured)
	require.Nil(t, g.focused)
	require.Nil(t, g.stack)
	require.Nil(t, g.ActiveXXX)
	require.Nil(t, g.WinYYY)
	require.True(t, g.GameexCheck())
}

func TestDifferentialBordersAndDrawWindowBorder(t *testing.T) {
	env := newTestRenderEnv(t, 200, 200)
	g := env.g

	// PushButton border (wide/tall so Horizontal, HorizontalShort x2, Vertical, VerticalShort x2 all execute).
	wBtn := g.NewWindowRaw(nil, StatusEnabled|StatusBorder, 20, 20, 55, 55, nil)
	wBtn.DrawData().Style = StylePushButton
	clearPix(env.pix)
	require.True(t, wBtn.drawRecursive())
	require.Greater(t, countNonZeroPixels(env.pix), 0)

	// Small border so loop and short-fill branches are skipped.
	wSmall := g.NewWindowRaw(nil, StatusEnabled|StatusBorder, 20, 20, 20, 20, nil)
	wSmall.DrawData().Style = StyleUserWindow
	require.True(t, wSmall.drawRecursive())

	// CheckBox border is a no-op early return.
	wChk := g.NewWindowRaw(nil, StatusEnabled|StatusBorder, 20, 20, 40, 40, nil)
	wChk.DrawData().Style = StyleCheckBox
	require.True(t, wChk.drawRecursive())

	// No style bits -> loop completes without drawing border.
	wNone := g.NewWindowRaw(nil, StatusEnabled|StatusBorder, 20, 20, 40, 40, nil)
	wNone.DrawData().Style = 0
	require.True(t, wNone.drawRecursive())

	// ScrollListBox border (with Field_3 != 0 and non-empty text, and with Field_3 == 0).
	scrollBar := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 12, 12, nil)
	_ = g.NewWindowRaw(scrollBar, StatusEnabled, 0, 0, 12, 12, nil) // Field100
	lbData := &ScrollListBoxData{
		Field_3: 1,
		Field_9: scrollBar.C(),
	}
	wList := g.NewWindowRaw(nil, StatusEnabled|StatusBorder, 30, 30, 80, 60, nil)
	wList.DrawData().Style = StyleScrollListBox
	wList.DrawData().SetText("List Title")
	wList.WidgetData = lbData.CWidgetData()
	require.Equal(t, unsafe.Pointer(lbData), lbData.CWidgetData())
	require.True(t, wList.drawRecursive())

	// EntryField border (with text + Field_1042 clamping width).
	efData := &EntryFieldData{Field_1042: 30}
	wEntry := g.NewWindowRaw(nil, StatusEnabled|StatusBorder, 30, 30, 100, 30, nil)
	wEntry.DrawData().Style = StyleEntryField
	wEntry.DrawData().SetFont(env.font)
	wEntry.DrawData().SetText("Name:")
	wEntry.WidgetData = efData.CWidgetData()
	require.Equal(t, unsafe.Pointer(efData), efData.CWidgetData())
	require.True(t, wEntry.drawRecursive())

	// RadioButtonData / SliderData CWidgetData coverage.
	rb := &RadioButtonData{Field0: 1}
	require.Equal(t, unsafe.Pointer(rb), rb.CWidgetData())
	sl := &SliderData{Min: 0, Max: 100}
	require.Equal(t, unsafe.Pointer(sl), sl.CWidgetData())

	// Hidden window skipped by drawRecursive.
	wBtn.Hide()
	require.True(t, wBtn.drawRecursive())

	// Exhausted allocator causes NewWindowRaw / NewButtonRaw / NewCheckBoxRaw to return nil cleanly.
	gFull := New(env.r)
	gFull.alloc = alloc.NewClassT("Window", Window{}, 1)
	t.Cleanup(func() {
		gFull.DestroyAll()
		gFull.alloc.Free()
	})
	require.NotNil(t, gFull.NewWindowRaw(nil, StatusEnabled, 0, 0, 10, 10, nil))
	d, freeD := NewWindowData()
	defer freeD()
	require.Nil(t, gFull.NewWindowRaw(nil, StatusEnabled, 0, 0, 10, 10, nil))
	require.Nil(t, NewButtonRaw(gFull, nil, StatusEnabled, 0, 0, 10, 10, d))
	require.Nil(t, NewCheckBoxRaw(gFull, nil, StatusEnabled, 0, 0, 10, 10, d))
}
