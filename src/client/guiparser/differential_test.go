package guiparser

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noxfont"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestDifferentialDefaultsAndRootProperties(t *testing.T) {
	// Empty DefaultFont falls back to noxfont.DefaultName; nil host & strings handled safely.
	g := gui.New(nil)
	pEmpty := New(Config{GUI: g}, strings.NewReader(""))
	if pEmpty.defaultFont != noxfont.DefaultName {
		t.Fatalf("defaultFont = %q, want %q", pEmpty.defaultFont, noxfont.DefaultName)
	}
	if pEmpty.parentsTop() != nil || pEmpty.parentsPop() != nil {
		t.Fatalf("expected nil from empty parent stack")
	}
	if pEmpty.lookupFont("any") != nil {
		t.Fatalf("expected nil font with nil host")
	}
	if pEmpty.lookupImage("any") != nil {
		t.Fatalf("expected nil image with nil host")
	}
	if got := pEmpty.lookupString("rawID", "file.c"); got != "rawID" {
		t.Fatalf("lookupString with nil sm = %q, want %q", got, "rawID")
	}
	if win := pEmpty.ParseRoot(nil); win != nil {
		t.Fatalf("ParseRoot on empty reader = %v, want nil", win)
	}

	// Non-USER widget with nil host returns nil window safely.
	pNilHost := New(Config{GUI: g}, strings.NewReader(`
WINDOW
  10 0 0 20 20 PUSHBUTTON;
END
`))
	if win := pNilHost.ParseRoot(nil); win != nil {
		t.Fatalf("expected nil window when host is nil for non-USER widget, got %v", win)
	}

	// Top-level truncated color field hits parseColorField EOF error path and aborts ParseRoot.
	pTruncColor := New(Config{GUI: g}, strings.NewReader("ENABLEDCOLOR ="))
	if win := pTruncColor.ParseRoot(nil); win != nil {
		t.Fatalf("expected nil on truncated ENABLEDCOLOR, got %v", win)
	}

	// Prepare fonts, images, and strings for full property coverage.
	var defFontVal, altFontVal int
	host := &fakeHost{
		fonts: map[string]unsafe.Pointer{
			noxfont.DefaultName: unsafe.Pointer(&defFontVal),
			"alt":               unsafe.Pointer(&altFontVal),
		},
		images: map[string]*noxrender.Image{},
	}
	sm := testStrings(t, map[string]string{
		"psscript.c:WinTitle": "TitleText",
		"psscript.c:WinTip":   "TipText",
	})

	// All top-level defaults + unknown top-level keyword + all window fields + unknown window field.
	src := `
IGNORED_TOP_TOKEN
ENABLEDCOLOR = 1 2 3;
DISABLEDCOLOR = 4 5 6;
BACKGROUNDCOLOR = 7 8 9;
HILITECOLOR = 10 11 12;
SELECTEDCOLOR = 13 14 15;
TEXTCOLOR = 16 17 18;
FONT = default;
WINDOW
  42 11 22 333 444 USER;
  STATUS = ENABLED+BORDER+UNKNOWNFLAG;
  STYLE = PUSHBUTTON+TABSTOP;
  GROUP = 9;
  BACKGROUNDCOLOR = 20 30 40;
  BACKGROUNDIMAGE = BgImg;
  ENABLEDCOLOR = 21 31 41;
  ENABLEDIMAGE = EnImg;
  DISABLEDCOLOR = 22 32 42;
  DISABLEDIMAGE = DisImg;
  HILITECOLOR = 23 33 43;
  HILITEIMAGE = HiImg;
  SELECTEDCOLOR = 24 34 44;
  SELECTEDIMAGE = SelImg;
  IMAGEOFFSET = 5 7;
  TEXTCOLOR = 25 35 45;
  TEXT = WinTitle;
  FONT = alt;
  TOOLTIP = WinTip;
  CUSTOMFIELD = ignored_val;
END
`
	p := New(Config{
		GUI:         g,
		Strings:     sm,
		Host:        host,
		DefaultFont: noxfont.DefaultName,
	}, strings.NewReader(src))
	win := p.ParseRoot(nil)
	if win == nil {
		t.Fatalf("ParseRoot returned nil")
	}
	if win.ID() != 42 || win.Offs() != image.Pt(11, 22) || win.Size() != image.Pt(333, 444) {
		t.Fatalf("unexpected geometry: id=%d offs=%v size=%v", win.ID(), win.Offs(), win.Size())
	}
	dd := win.DrawData()
	if dd.Status != (gui.StatusEnabled | gui.StatusBorder) {
		t.Fatalf("status = %v", dd.Status)
	}
	if dd.Style&(gui.StylePushButton|gui.StyleTabStop) != (gui.StylePushButton | gui.StyleTabStop) {
		t.Fatalf("style = %v, want PushButton|TabStop set", dd.Style)
	}
	if dd.Group() != 9 {
		t.Fatalf("group = %d, want 9", dd.Group())
	}
	if dd.FontPtr != unsafe.Pointer(&altFontVal) {
		t.Fatalf("font = %p, want %p", dd.FontPtr, &altFontVal)
	}
	if dd.BackgroundColor() != noxcolor.RGB5551Color(20, 30, 40) {
		t.Fatalf("bg color mismatch: %v", dd.BackgroundColor())
	}
	if dd.EnabledColor() != noxcolor.RGB5551Color(21, 31, 41) {
		t.Fatalf("enabled color mismatch: %v", dd.EnabledColor())
	}
	if dd.DisabledColor() != noxcolor.RGB5551Color(22, 32, 42) {
		t.Fatalf("disabled color mismatch: %v", dd.DisabledColor())
	}
	if dd.HighlightColor() != noxcolor.RGB5551Color(23, 33, 43) {
		t.Fatalf("highlight color mismatch: %v", dd.HighlightColor())
	}
	if dd.SelectedColor() != noxcolor.RGB5551Color(24, 34, 44) {
		t.Fatalf("selected color mismatch: %v", dd.SelectedColor())
	}
	if dd.TextColor() != noxcolor.RGB5551Color(25, 35, 45) {
		t.Fatalf("text color mismatch: %v", dd.TextColor())
	}
	if dd.ImgPtVal != image.Pt(5, 7) {
		t.Fatalf("image offset = %v, want (5,7)", dd.ImgPtVal)
	}
	if dd.Text() != "TitleText" || dd.Tooltip() != "TipText" {
		t.Fatalf("text=%q tooltip=%q", dd.Text(), dd.Tooltip())
	}
	if len(host.imageCalls) != 5 {
		t.Fatalf("imageCalls = %v, want 5 lookups", host.imageCalls)
	}

	// Default colors inherited when not overridden on WINDOW; NULL status/image handled.
	pDefaults := New(Config{GUI: g, Host: host}, strings.NewReader(`
ENABLEDCOLOR = 100 100 100;
WINDOW
  43 0 0 10 10 USER;
  STATUS = NULL;
  BACKGROUNDIMAGE = NULL;
END
`))
	winDef := pDefaults.ParseRoot(nil)
	if winDef == nil {
		t.Fatalf("expected non-nil window")
	}
	if winDef.DrawData().FontPtr != unsafe.Pointer(&defFontVal) {
		t.Fatalf("expected fallback default font")
	}
	if winDef.DrawData().EnabledColor() != noxcolor.RGB5551Color(100, 100, 100) {
		t.Fatalf("expected inherited enabled color, got %v", winDef.DrawData().EnabledColor())
	}

	// Unknown window field followed immediately by EOF returns nil.
	pBadUnknown := New(Config{GUI: g, Host: host}, strings.NewReader(`
WINDOW
  44 0 0 10 10 USER;
  UNKNOWNFIELD
`))
	if win := pBadUnknown.ParseRoot(nil); win != nil {
		t.Fatalf("expected nil on EOF after unknown field, got %v", win)
	}

	// Missing font in WINDOW returns nil.
	pBadWinFont := New(Config{GUI: g, Host: host}, strings.NewReader(`
WINDOW
  45 0 0 10 10 USER;
  FONT = nonexistent;
END
`))
	if win := pBadWinFont.ParseRoot(nil); win != nil {
		t.Fatalf("expected nil on missing window font, got %v", win)
	}

	// Missing font at root returns nil.
	pBadRootFont := New(Config{GUI: g, Host: host}, strings.NewReader(`
FONT = nonexistent;
WINDOW
  46 0 0 10 10 USER;
END
`))
	if win := pBadRootFont.ParseRoot(nil); win != nil {
		t.Fatalf("expected nil on missing root font, got %v", win)
	}

	// Verify resetDefaults resets colors to black.
	p.resetDefaults()
	if p.defaults.font != nil || p.defaults.TextColor != color.Black {
		t.Fatalf("resetDefaults failed: font=%v textColor=%v", p.defaults.font, p.defaults.TextColor)
	}
}

func TestDifferentialChildrenAndWidgetData(t *testing.T) {
	var defFontVal int
	host := &fakeHost{
		fonts: map[string]unsafe.Pointer{
			noxfont.DefaultName: unsafe.Pointer(&defFontVal),
		},
		images:  map[string]*noxrender.Image{},
		failTyp: map[string]bool{"FAILWIDGET": true},
	}
	sm := testStrings(t, map[string]string{
		"psscript.c:LblA": "Label A",
		"psscript.c:LblB": "Label B",
	})

	// RADIOBUTTON appears BEFORE STATICTEXT so staticText==nil branch inside RADIOBUTTON is hit,
	// then STATICTEXT is parsed twice, RADIOBUTTON a second time, sliders twice, scrollbox twice,
	// entryfield with all variants, and PUSHBUTTON with DATA (default case returning nil).
	src := `
WINDOW
  200 0 0 500 500 USER;
  CHILD
    ENABLEDCOLOR = 10 11 12;
    DISABLEDCOLOR = 20 21 22;
    BACKGROUNDCOLOR = 30 31 32;
    HILITECOLOR = 40 41 42;
    SELECTEDCOLOR = 50 51 52;
    TEXTCOLOR = 60 61 62;
    WINDOW
      201 0 0 20 20 RADIOBUTTON;
      DATA = 3;
    END
    WINDOW
      202 0 20 80 20 STATICTEXT;
      DATA = 1 0 LblA;
    END
    WINDOW
      203 0 40 80 20 STATICTEXT;
      DATA = 0 1 LblB;
    END
    WINDOW
      204 0 60 20 20 RADIOBUTTON;
      DATA = 5;
    END
    WINDOW
      205 0 80 20 80 VERTSLIDER;
      DATA = 1 10;
    END
    WINDOW
      206 20 80 80 20 HORZSLIDER;
      DATA = 2 20;
    END
    WINDOW
      207 0 160 100 50 SCROLLLISTBOX;
      DATA = 4 12 10 20 30 40 50;
    END
    WINDOW
      208 100 160 100 50 SCROLLLISTBOX;
      DATA = 6 14 11 21 31 41 51;
    END
    WINDOW
      209 0 220 100 20 ENTRYFIELD;
      DATA = 16;
    END
    WINDOW
      210 0 240 100 20 ENTRYFIELD;
      DATA = 32 8 1 1;
    END
    WINDOW
      211 0 260 100 20 ENTRYFIELD;
      DATA = 64 12 0 2;
    END
    WINDOW
      212 0 280 100 20 ENTRYFIELD;
      DATA = 128 24 1 3;
    END
    WINDOW
      213 0 300 60 20 PUSHBUTTON;
      DATA = ignored;
    END
  END
END
`
	g := gui.New(nil)
	var childIDs []uint
	p := New(Config{GUI: g, Strings: sm, Host: host}, strings.NewReader(src))
	root := p.ParseRoot(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if nc, ok := ev.(gui.WindowNewChild); ok {
			childIDs = append(childIDs, nc.ID)
		}
		return nil
	})
	if root == nil {
		t.Fatalf("ParseRoot returned nil")
	}
	if len(host.widgets) != 13 || len(childIDs) != 13 {
		t.Fatalf("widgets=%d childIDs=%d, want 13", len(host.widgets), len(childIDs))
	}
	// Verify child inherited colors from CHILD block.
	first := host.widgets[0]
	if first.draw.EnabledColor() != noxcolor.RGB5551Color(10, 11, 12) ||
		first.draw.DisabledColor() != noxcolor.RGB5551Color(20, 21, 22) ||
		first.draw.BackgroundColor() != noxcolor.RGB5551Color(30, 31, 32) ||
		first.draw.HighlightColor() != noxcolor.RGB5551Color(40, 41, 42) ||
		first.draw.SelectedColor() != noxcolor.RGB5551Color(50, 51, 52) ||
		first.draw.TextColor() != noxcolor.RGB5551Color(60, 61, 62) {
		t.Fatalf("CHILD color overrides were not inherited")
	}
	// Verify widget data values.
	if first.radio == nil || first.radio.Field0 != 3 {
		t.Fatalf("radio 0: %+v", first.radio)
	}
	if w := host.widgets[1]; w.static == nil || w.static.Center != 1 || w.static.Glow != 0 || alloc.GoString16(w.static.Text) != "Label A" {
		t.Fatalf("static 1: %+v", w.static)
	}
	if w := host.widgets[2]; w.static == nil || w.static.Center != 0 || w.static.Glow != 1 || alloc.GoString16(w.static.Text) != "Label B" {
		t.Fatalf("static 2: %+v", w.static)
	}
	if w := host.widgets[3]; w.radio == nil || w.radio.Field0 != 5 {
		t.Fatalf("radio 3: %+v", w.radio)
	}
	if w := host.widgets[4]; w.slider == nil || w.slider.Min != 1 || w.slider.Max != 10 {
		t.Fatalf("vertslider: %+v", w.slider)
	}
	if w := host.widgets[5]; w.slider == nil || w.slider.Min != 2 || w.slider.Max != 20 {
		t.Fatalf("horzslider: %+v", w.slider)
	}
	if w := host.widgets[6]; w.scroll == nil || w.scroll.Count != 4 || w.scroll.Line_height != 12 || w.scroll.Field_1 != 10 || w.scroll.Field_5 != 50 {
		t.Fatalf("scroll 0: %+v", w.scroll)
	}
	if w := host.widgets[7]; w.scroll == nil || w.scroll.Count != 6 || w.scroll.Line_height != 14 || w.scroll.Field_5 != 51 {
		t.Fatalf("scroll 1: %+v", w.scroll)
	}
	if ef := host.widgets[8].entry; ef == nil || ef.Field_1040 != 16 || ef.Field_1042 != -1 || ef.Field_1024 != 0 || ef.Field_1028 != 0 || ef.Field_1032 != 0 || ef.Field_1036 != 0 {
		t.Fatalf("entry 0: %+v", ef)
	}
	if ef := host.widgets[9].entry; ef == nil || ef.Field_1040 != 32 || ef.Field_1042 != 8 || ef.Field_1024 != 1 || ef.Field_1028 != 1 || ef.Field_1032 != 0 || ef.Field_1036 != 0 {
		t.Fatalf("entry 1: %+v", ef)
	}
	if ef := host.widgets[10].entry; ef == nil || ef.Field_1040 != 64 || ef.Field_1042 != 12 || ef.Field_1024 != 0 || ef.Field_1028 != 0 || ef.Field_1032 != 1 || ef.Field_1036 != 0 {
		t.Fatalf("entry 2: %+v", ef)
	}
	if ef := host.widgets[11].entry; ef == nil || ef.Field_1040 != 128 || ef.Field_1042 != 24 || ef.Field_1024 != 1 || ef.Field_1028 != 0 || ef.Field_1032 != 0 || ef.Field_1036 != 1 {
		t.Fatalf("entry 3: %+v", ef)
	}
	if w := host.widgets[12]; w.typ != "PUSHBUTTON" || w.hasData {
		t.Fatalf("pushbutton should have nil data, got %+v", w)
	}

	// CHILD when root widget creation returns nil aborts immediately.
	pFailParent := New(Config{GUI: g, Host: host}, strings.NewReader(`
WINDOW
  300 0 0 10 10 FAILWIDGET;
  CHILD
    WINDOW
      301 0 0 5 5 USER;
    END
  END
END
`))
	if win := pFailParent.ParseRoot(nil); win != nil {
		t.Fatalf("expected nil when parent widget fails before CHILD, got %v", win)
	}

	// CHILD when a child window fails returns nil.
	pFailChild := New(Config{GUI: g, Host: host}, strings.NewReader(`
WINDOW
  302 0 0 10 10 USER;
  CHILD
    WINDOW
      303 0 0 5 5 FAILWIDGET;
    END
  END
END
`))
	if win := pFailChild.ParseRoot(nil); win != nil {
		t.Fatalf("expected nil when child window fails, got %v", win)
	}

	// Separate parser where STATICTEXT appears first (exercises staticText == nil allocation inside STATICTEXT).
	pStaticFirst := New(Config{GUI: g, Strings: sm, Host: host}, strings.NewReader(`
WINDOW
  305 0 0 80 20 STATICTEXT;
  DATA = 1 1 LblA;
END
`))
	if win := pStaticFirst.ParseRoot(nil); win == nil {
		t.Fatalf("expected non-nil STATICTEXT window")
	}

	// CHILD when a color field inside CHILD fails returns nil.
	pFailChildColor := New(Config{GUI: g, Host: host}, strings.NewReader(`
WINDOW
  304 0 0 10 10 USER;
  CHILD
    TEXTCOLOR =
`))
	if win := pFailChildColor.ParseRoot(nil); win != nil {
		t.Fatalf("expected nil when CHILD color field fails, got %v", win)
	}
}
