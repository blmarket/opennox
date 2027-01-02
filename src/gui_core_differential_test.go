package opennox

import (
	"image"
	"image/color"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/funcptr"
	"github.com/opennox/opennox/v1/legacy"
)

func setupDiffStrings(t testing.TB, c *Client) {
	t.Helper()
	origStrMan := strMan
	sm := strman.New()
	_ = sm.ReadFile(datapath.Data("nox.csf"))
	strMan = sm
	_ = c.Strings().ReadFile(datapath.Data("nox.csf"))
	t.Cleanup(func() {
		strMan = origStrMan
	})
}

func setupDiffDataDir(t testing.TB, dir string) {
	t.Helper()
	origWD, err := ifs.Workdir()
	if err != nil {
		t.Fatalf("WorkDir: %v", err)
	}
	datapath.SetData(dir)
	if err := ifs.Chdir(dir); err != nil {
		t.Fatalf("Chdir(%s): %v", dir, err)
	}
	t.Cleanup(func() {
		_ = ifs.Chdir(origWD)
	})
}

func setupDiffGUIRender(t testing.TB, c *Client, w, h int) *noximage.Image16 {
	t.Helper()
	nox_xxx_loadDefColor_4A94A0()
	origSize := videoGetWindowSize()
	videoSetWindowSize(image.Pt(w, h))
	if c.r.Data() == nil {
		rd, freeRD := alloc.New(noxrender.RenderData{})
		c.r.SetData(rd)
		t.Cleanup(func() {
			c.r.SetData(nil)
			freeRD()
		})
	}
	c.r.Data().Reset()
	pix := noximage.NewImage16(image.Rect(0, 0, w, h))
	c.r.SetPixBuffer(pix)
	c.r.Data().SetClipRect(image.Rect(0, 0, w, h))
	c.r.Data().SetClipRect2(image.Rect(0, 0, w, h))
	c.r.Data().SetRect3(image.Rect(0, 0, w, h))
	t.Cleanup(func() {
		videoSetWindowSize(origSize)
		c.GUI.DestroyAll()
	})
	return pix
}

func TestDifferentialGUICursorFontsSummonWindow(t *testing.T) {
	_, c := setupDiffServerClient(t)
	setupDiffGUIRender(t, c, 640, 480)
	setupDiffInput(t, c)

	origAnimSpeed := gui.AnimSpeed
	origFlag379 := c.flag3798728
	origDrawCursor := dword_5d4594_1193672
	t.Cleanup(func() {
		gui.AnimSpeed = origAnimSpeed
		c.flag3798728 = origFlag379
		dword_5d4594_1193672 = origDrawCursor
		c.r.Fonts.Free()
	})
	saveMemmapBytes(t, 0x5D4594, 816464, 20)

	// gui_window.go: initGUIAnimSpeed, guiLoadBorderImages, nox_gui_makeAnimation
	gui.AnimSpeed = 1
	initGUIAnimSpeed(false)
	if gui.AnimSpeed != 1 {
		t.Fatalf("expected AnimSpeed=1 when fast=false, got %d", gui.AnimSpeed)
	}
	initGUIAnimSpeed(true)
	if gui.AnimSpeed != 5 {
		t.Fatalf("expected AnimSpeed=5 when fast=true, got %d", gui.AnimSpeed)
	}
	c.guiLoadBorderImages()
	wAnim := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
	anim := nox_gui_makeAnimation(wAnim, 0, 0, 0, -50, 0, 10, 0, -10)
	if anim == nil {
		t.Fatalf("expected non-nil gui.Anim")
	}
	anim.Free()

	// gui_summon.go: sub_4C26F0
	wSum := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 10, 10, 80, 60, nil)
	c.GUI.ValYYY = 0
	if got := sub_4C26F0(wSum); got != 1 {
		t.Fatalf("sub_4C26F0 = %d, want 1", got)
	}
	if c.GUI.ValYYY != 1 {
		t.Fatalf("expected ValYYY=1 after sub_4C26F0")
	}

	// gui_fonts.go: error path then success path
	setupDiffDataDir(t, t.TempDir())
	if err := c.loadGameFonts(); err == nil {
		t.Fatalf("expected error loading fonts from empty temp dir")
	}
	setupDiffDataDir(t, diffDataPath(t))
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts from nox-data failed: %v", err)
	}

	// gui_cursor.go: getCursorAnimFrame & sub_4BE710
	if err := c.r.Bag.ReadVideoBag(); err != nil {
		t.Fatalf("ReadVideoBag failed: %v", err)
	}
	t.Cleanup(func() {
		c.r.Bag.Free()
	})
	var img1, img2 *noxrender.Image
	for i := 0; i < 500 && img2 == nil; i++ {
		im := c.r.Bag.ImageByIndex(i)
		if im == nil {
			continue
		}
		if img1 == nil {
			img1 = im
		} else {
			img2 = im
		}
	}
	if img1 == nil || img2 == nil {
		t.Fatalf("expected at least two images in video.bag")
	}
	handles := []noxrender.ImageHandle{img1.C(), img2.C()}

	if got := c.getCursorAnimFrame(nil, 0); got != nil {
		t.Fatalf("expected nil frame for nil ref")
	}

	var onEndCalls int
	onEndFn := funcptr.New("test_cursor_on_end", func(ref unsafe.Pointer) {
		onEndCalls++
	})
	refAnim := &legacy.ImageRefAnim{
		OnEnd:     onEndFn,
		ImagesPtr: &handles[0],
		ImagesSz:  uint8(len(handles)),
		Field_2_1: 0,
		AnimType:  0, // OneShot
		Field_3:   uint32(c.GetInputSeq()),
	}
	ref := &legacy.ImageRef{
		RefKind:  2,
		Field_24: unsafe.Pointer(refAnim),
	}

	// OneShot frame 0 (before end)
	if got := c.getCursorAnimFrame(ref, 0); got != img1 {
		t.Fatalf("OneShot dt=0: got %v, want img1", got)
	}
	if onEndCalls != 0 {
		t.Fatalf("expected no OnEnd call before last frame")
	}
	// OneShot at/past end triggers OnEnd
	if got := c.getCursorAnimFrame(ref, 5); got != img2 {
		t.Fatalf("OneShot dt=5: got %v, want img2", got)
	}
	if onEndCalls != 1 {
		t.Fatalf("expected 1 OnEnd call, got %d", onEndCalls)
	}
	// Loop mode
	refAnim.AnimType = 2
	if got := c.getCursorAnimFrame(ref, 0); got == nil {
		t.Fatalf("Loop dt=0: expected non-nil image")
	}
	if got := c.getCursorAnimFrame(ref, 1); got == nil {
		t.Fatalf("Loop dt=1: expected non-nil image")
	}
	// Unknown AnimType -> nil
	refAnim.AnimType = 9
	if got := c.getCursorAnimFrame(ref, 0); got != nil {
		t.Fatalf("unknown AnimType: expected nil, got %v", got)
	}

	// sub_4BE710 with both flag3798728=false and true
	c.flag3798728 = false
	c.sub_4BE710(ref, image.Pt(20, 20), 0)
	c.flag3798728 = true
	dword_5d4594_1193672 = true
	c.sub_4BE710(ref, image.Pt(20, 20), 1)
}

func TestDifferentialGUIEventsParserAndWidgets(t *testing.T) {
	_, c := setupDiffServerClient(t)
	setupDiffGUIRender(t, c, 640, 480)

	origDedicated := guiIsDedicatedServer
	origGuiFlag := nox_client_gui_flag_815132
	t.Cleanup(func() {
		guiIsDedicatedServer = origDedicated
		nox_client_gui_flag_815132 = origGuiFlag
	})

	// gui_event.go: StrEventResp & eventRespStr
	if got := eventRespStr(nil); got != "" {
		t.Fatalf("eventRespStr(nil) = %q", got)
	}
	sr := &StrEventResp{Str: "hello"}
	if got := eventRespStr(sr); got != "hello" {
		t.Fatalf("eventRespStr(StrEventResp) = %q", got)
	}
	p1 := sr.EventRespC()
	p2 := sr.EventRespC()
	if p1 == 0 || p1 != p2 {
		t.Fatalf("expected stable non-zero EventRespC pointer")
	}
	if got := eventRespStr(gui.RawEventResp(p1)); got != "hello" {
		t.Fatalf("eventRespStr(RawEventResp) = %q, want hello", got)
	}

	// All 11 registered window events: round-trip AsWindowEvent + EventCode + EventArgsC
	w := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 50, 50, nil)
	wPtr := uintptr(unsafe.Pointer(w.C()))
	cstr16, freeStr := alloc.CString16("item")
	defer freeStr()
	strPtr := uintptr(unsafe.Pointer(cstr16))

	events := []struct {
		code   int
		a1, a2 uintptr
		ev     gui.WindowEvent
	}{
		{0x4000, wPtr, 11, &WindowEvent0x4000{Win: w, Val: 11}},
		{0x4005, wPtr, 12, &WindowEvent0x4005{Win: w, Val: 12}},
		{0x4007, wPtr, 13, &WindowEvent0x4007{Win: w, Val: 13}},
		{0x4009, wPtr, 14, &WindowEvent0x4009{Win: w, Val: 14}},
		{0x400c, wPtr, 15, &WindowEvent0x400c{Win: w, Val: 15}},
		{0x400d, strPtr, 16, &WindowEvent0x400d{Str: "item", Val: 16}},
		{0x4010, wPtr, 17, &WindowEvent0x4010{Win: w, Val: 17}},
		{0x4016, 3, 18, &WindowItemGetString0x4016{Ind: 3, Val2: 18}},
		{0x4017, strPtr, 4, &WindowItemSetString0x4017{Str: "item", Ind: 4}},
		{0x4018, wPtr, 19, &WindowEvent0x4018{Win: w, Val: 19}},
		{0x4019, wPtr, 20, &WindowEvent0x4019{Win: w, Val: 20}},
	}
	for _, tc := range events {
		decoded := gui.AsWindowEvent(tc.code, tc.a1, tc.a2)
		if decoded.EventCode() != tc.code {
			t.Fatalf("AsWindowEvent(0x%x) code=0x%x", tc.code, decoded.EventCode())
		}
		if tc.ev.EventCode() != tc.code {
			t.Fatalf("EventCode mismatch for 0x%x", tc.code)
		}
		r1, r2 := tc.ev.EventArgsC()
		if tc.code != 0x400d && tc.code != 0x4017 {
			if r1 != tc.a1 || r2 != tc.a2 {
				t.Fatalf("EventArgsC(0x%x) = (%x,%x), want (%x,%x)", tc.code, r1, r2, tc.a1, tc.a2)
			}
		} else {
			if r1 == 0 || r2 != tc.a2 {
				t.Fatalf("EventArgsC(0x%x) = (%x,%x)", tc.code, r1, r2)
			}
			// Call again to exercise cached cstr branch
			r1b, _ := tc.ev.EventArgsC()
			if r1b != r1 {
				t.Fatalf("expected cached cstr for 0x%x", tc.code)
			}
		}
	}

	// gui_parser.go: dedicated server panic, missing file, valid file with hook, newWindowFromString & guiParserHost
	guiIsDedicatedServer = true
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("expected panic when guiIsDedicatedServer=true")
			}
		}()
		nox_new_window_from_file("GuiFps.wnd", nil)
	}()
	guiIsDedicatedServer = false

	setupDiffDataDir(t, t.TempDir())
	if got := nox_new_window_from_file("does_not_exist.wnd", nil); got != nil {
		t.Fatalf("expected nil for missing .wnd file")
	}

	setupDiffDataDir(t, diffDataPath(t))
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts: %v", err)
	}
	t.Cleanup(c.r.Fonts.Free)
	nox_client_gui_flag_815132 = 1
	if got := nox_new_window_from_file("GuiFps.wnd", nil); got == nil {
		t.Fatalf("expected GuiFps.wnd to load")
	}
	nox_client_gui_flag_815132 = 0

	// Synthetic .wnd exercising guiParserHost.Font, Image, and NewWidget
	const wndSrc = `WINDOW
  700 0 0 200 100 USER;
  STATUS = ENABLED;
  FONT = DEFAULT;
  BACKGROUNDIMAGE = BorderCornerUL;
  CHILD
    WINDOW
      701 5 5 100 20 STATICTEXT;
      STATUS = ENABLED;
      DATA = 0 0 "hello";
    END
  END
END
`
	parsed := newWindowFromString(c.GUI, wndSrc, nil)
	if parsed == nil || parsed.ChildByID(701) == nil {
		t.Fatalf("newWindowFromString failed to parse synthetic window")
	}

	// gui_widgets.go: all widget types + unknown + sliders/checkbox/radiobutton + newRadioButton edge cases
	par := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 300, 300, nil)
	par.DrawData().SetBackgroundColor(color.Black)

	makeDraw := func() (*gui.WindowData, func()) {
		d, free := gui.NewWindowData()
		d.Style = 0
		return d, free
	}

	widgetTypes := []struct {
		typ  string
		data gui.WidgetData
	}{
		{"PUSHBUTTON", nil},
		{"RADIOBUTTON", &gui.RadioButtonData{Field0: 7}},
		{"CHECKBOX", nil},
		{"VERTSLIDER", &gui.SliderData{Min: 0, Max: 10}},
		{"HORZSLIDER", &gui.SliderData{Min: 0, Max: 10}},
		{"SCROLLLISTBOX", &gui.ScrollListBoxData{Count: 4, Line_height: 10}},
		{"ENTRYFIELD", &gui.EntryFieldData{Field_1040: 16}},
		{"STATICTEXT", &gui.StaticTextData{}},
		{"PROGRESSBAR", nil},
	}
	for _, wt := range widgetTypes {
		d, free := makeDraw()
		got := guiNewWidget(c.GUI, wt.typ, par, gui.StatusEnabled, 0, 0, 40, 20, d, wt.data)
		free()
		if got == nil {
			t.Fatalf("guiNewWidget(%q) returned nil", wt.typ)
		}
	}
	dUnk, freeUnk := makeDraw()
	if got := guiNewWidget(c.GUI, "UNKNOWN_WIDGET", par, gui.StatusEnabled, 0, 0, 40, 20, dUnk, nil); got != nil {
		t.Fatalf("expected nil for unknown widget type")
	}
	freeUnk()

	// High-level constructors
	if sl := NewHorizontalSlider(par, 801, 10, 10, 100, 16, 1, 100); sl == nil || sl.ID() != 801 {
		t.Fatalf("NewHorizontalSlider failed")
	}
	if cb := NewCheckBox(c.GUI, par, 802, 10, 30, 100, 16, "Check"); cb == nil || cb.ID() != 802 {
		t.Fatalf("NewCheckBox failed")
	}
	if rb := NewRadioButton(c.GUI, par, 803, 10, 50, 100, 16, 1, "Radio"); rb == nil || rb.ID() != 803 {
		t.Fatalf("NewRadioButton failed")
	}

	// newRadioButton edge cases:
	// 1. Style without RadioButton -> nil
	dBad, freeBad := makeDraw()
	if got := newRadioButton(c.GUI, par, gui.StatusEnabled, 0, 0, 20, 20, dBad, nil); got != nil {
		t.Fatalf("expected nil when style is not RadioButton")
	}
	freeBad()

	// 2. draw.Window == nil and data == nil -> succeeds and binds draw.Window = win
	dNilWin, freeNilWin := makeDraw()
	dNilWin.Style = gui.StyleRadioButton
	dNilWin.Window = nil
	if got := newRadioButton(c.GUI, nil, gui.StatusEnabled, 0, 0, 20, 20, dNilWin, nil); got == nil {
		t.Fatalf("expected non-nil radio button when draw.Window==nil")
	}
	freeNilWin()

	// 3. Exhaust temporary GUI allocator (576 slots) so g.NewWindowRaw returns nil
	tmpG := gui.New(c.r.NoxRender)
	defer tmpG.DestroyAll()
	for i := 0; i < 576; i++ {
		if tmpG.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil) == nil {
			t.Fatalf("allocator exhausted early at %d", i)
		}
	}
	dFull, freeFull := makeDraw()
	dFull.Style = gui.StyleRadioButton
	if got := newRadioButton(tmpG, nil, gui.StatusEnabled, 0, 0, 20, 20, dFull, nil); got != nil {
		t.Fatalf("expected nil when GUI window pool is exhausted")
	}
	freeFull()

	_ = console.ColorWhite
}
