package guiparser

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type capturedWidget struct {
	typ     string
	parent  *gui.Window
	status  gui.StatusFlags
	x, y    int
	w, h    int
	draw    gui.WindowData
	slider  *gui.SliderData
	scroll  *gui.ScrollListBoxData
	entry   *gui.EntryFieldData
	static  *gui.StaticTextData
	radio   *gui.RadioButtonData
	hasData bool
}

type fakeHost struct {
	fonts      map[string]unsafe.Pointer
	images     map[string]*noxrender.Image
	imageCalls []string
	widgets    []capturedWidget
	failTyp    map[string]bool
}

func (h *fakeHost) Font(name string) unsafe.Pointer {
	return h.fonts[name]
}

func (h *fakeHost) Image(name string) *noxrender.Image {
	h.imageCalls = append(h.imageCalls, name)
	return h.images[name]
}

func (h *fakeHost) NewWidget(spec WidgetSpec) *gui.Window {
	if h.failTyp[spec.Type] {
		return nil
	}
	cw := capturedWidget{
		typ:     spec.Type,
		parent:  spec.Parent,
		status:  spec.Status,
		x:       spec.X,
		y:       spec.Y,
		w:       spec.W,
		h:       spec.H,
		draw:    *spec.Draw,
		hasData: spec.Data != nil,
	}
	switch d := spec.Data.(type) {
	case *gui.SliderData:
		cp := *d
		cw.slider = &cp
	case *gui.ScrollListBoxData:
		cp := *d
		cw.scroll = &cp
	case *gui.EntryFieldData:
		cp := *d
		cw.entry = &cp
	case *gui.StaticTextData:
		cp := *d
		cw.static = &cp
	case *gui.RadioButtonData:
		cp := *d
		cw.radio = &cp
	}
	h.widgets = append(h.widgets, cw)
	win := spec.GUI.NewWindowRaw(spec.Parent, spec.Status, spec.X, spec.Y, spec.W, spec.H, nil)
	win.CopyDrawData(spec.Draw)
	return win
}

func testStrings(t *testing.T, entries map[string]string) *strman.StringManager {
	t.Helper()
	type jsonFile struct {
		Lang    int            `json:"lang"`
		Entries []strman.Entry `json:"entries"`
	}
	var jf jsonFile
	for k, v := range entries {
		jf.Entries = append(jf.Entries, strman.Entry{
			ID:   strman.ID(k),
			Vals: []strman.Variant{{Str: v}},
		})
	}
	data, err := json.Marshal(jf)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "strings.json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	sm := strman.New()
	if err := sm.ReadJSON(path); err != nil {
		t.Fatalf("strman.ReadJSON failed: %v", err)
	}
	return sm
}

func TestParseNestedWindowsDefaultsAndLocalizedText(t *testing.T) {
	var defFontVal, largeFontVal int

	host := &fakeHost{
		fonts: map[string]unsafe.Pointer{
			noxfont.DefaultName: unsafe.Pointer(&defFontVal),
			noxfont.LargeName:   unsafe.Pointer(&largeFontVal),
		},
		images: map[string]*noxrender.Image{},
	}
	sm := testStrings(t, map[string]string{
		"psscript.c:MenuTitle":      "Main Menu",
		"psscript.c:MenuTip":        "Choose an option",
		"MainMenu.wnd:StaticLabel":  "Welcome",
	})

	src := `
BACKGROUNDCOLOR = 10 20 30;
TEXTCOLOR = 240 200 100;
FONT = large;
WINDOW
  100 10 20 300 200 USER;
  STATUS = ENABLED+BORDER;
  STYLE = TABSTOP;
  GROUP = 3;
  BACKGROUNDIMAGE = PanelBg;
  IMAGEOFFSET = 4 8;
  TEXT = MenuTitle;
  TOOLTIP = MenuTip;
  CHILD
    TEXTCOLOR = 100 110 120;
    WINDOW
      101 5 6 80 24 STATICTEXT;
      STATUS = ENABLED+NOINPUT;
      DATA = 1 1 MainMenu.wnd:StaticLabel;
    END
    WINDOW
      102 10 40 120 20 HORZSLIDER;
      STATUS = ENABLED;
      DATA = 5 95;
    END
    WINDOW
      103 10 70 150 22 ENTRYFIELD;
      STATUS = ENABLED;
      DATA = 32 16 1 2;
    END
    WINDOW
      104 10 100 20 20 RADIOBUTTON;
      STATUS = ENABLED+TOGGLE;
      DATA = 7;
    END
    WINDOW
      105 10 130 120 60 SCROLLLISTBOX;
      STATUS = ENABLED;
      DATA = 8 14 1 2 3 4 5;
    END
  END
END
`
	var childNotified []uint
	g := gui.New(nil)
	p := New(Config{
		GUI:         g,
		Strings:     sm,
		Host:        host,
		DefaultFont: noxfont.DefaultName,
	}, strings.NewReader(src))

	root := p.ParseRoot(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if nc, ok := ev.(gui.WindowNewChild); ok {
			childNotified = append(childNotified, nc.ID)
		}
		return nil
	})
	if root == nil {
		t.Fatalf("ParseRoot returned nil")
	}
	if root.ID() != 100 {
		t.Fatalf("root.ID() = %d, want 100", root.ID())
	}
	if root.Offs() != image.Pt(10, 20) || root.Size() != image.Pt(300, 200) {
		t.Fatalf("root bounds = off %v size %v", root.Offs(), root.Size())
	}
	dd := root.DrawData()
	if dd.FontPtr != unsafe.Pointer(&largeFontVal) {
		t.Fatalf("root font = %p, want %p", dd.FontPtr, &largeFontVal)
	}
	if dd.Group() != 3 {
		t.Fatalf("root group = %d, want 3", dd.Group())
	}
	if dd.ImgPtVal != image.Pt(4, 8) {
		t.Fatalf("root image offset = %v, want (4,8)", dd.ImgPtVal)
	}
	if dd.Text() != "Main Menu" {
		t.Fatalf("root text = %q, want %q", dd.Text(), "Main Menu")
	}
	if dd.Tooltip() != "Choose an option" {
		t.Fatalf("root tooltip = %q, want %q", dd.Tooltip(), "Choose an option")
	}
	if dd.BackgroundColor() != noxcolor.RGB5551Color(10, 20, 30) {
		t.Fatalf("root bg color = %v", dd.BackgroundColor())
	}
	if dd.Status != (gui.StatusEnabled | gui.StatusBorder) {
		t.Fatalf("root status = %v", dd.Status)
	}
	if len(host.imageCalls) != 1 || host.imageCalls[0] != "PanelBg" {
		t.Fatalf("image lookups = %v, want [PanelBg]", host.imageCalls)
	}

	if len(host.widgets) != 5 {
		t.Fatalf("created %d widgets, want 5", len(host.widgets))
	}
	if len(childNotified) != 5 {
		t.Fatalf("child notifications = %v, want 5 entries", childNotified)
	}

	// Child 0: STATICTEXT inherits updated TEXTCOLOR = 100 110 120 and localized text.
	st := host.widgets[0]
	if st.typ != "STATICTEXT" || st.parent != root || st.static == nil {
		t.Fatalf("static widget mismatch: %+v", st)
	}
	if st.draw.TextColor() != noxcolor.RGB5551Color(100, 110, 120) {
		t.Fatalf("child text color = %v, want inherited 100,110,120", st.draw.TextColor())
	}
	if st.static.Center != 1 || st.static.Glow != 1 || alloc.GoString16(st.static.Text) != "Welcome" {
		t.Fatalf("static data = %+v (text=%q)", st.static, alloc.GoString16(st.static.Text))
	}

	// Child 1: HORZSLIDER
	sl := host.widgets[1]
	if sl.slider == nil || sl.slider.Min != 5 || sl.slider.Max != 95 {
		t.Fatalf("slider data = %+v", sl.slider)
	}

	// Child 2: ENTRYFIELD
	ef := host.widgets[2]
	if ef.entry == nil || ef.entry.Field_1040 != 32 || ef.entry.Field_1042 != 16 || ef.entry.Field_1024 != 1 || ef.entry.Field_1032 != 1 || ef.entry.Field_1028 != 0 || ef.entry.Field_1036 != 0 {
		t.Fatalf("entryfield data = %+v", ef.entry)
	}

	// Child 3: RADIOBUTTON
	rb := host.widgets[3]
	if rb.radio == nil || rb.radio.Field0 != 7 {
		t.Fatalf("radio data = %+v", rb.radio)
	}

	// Child 4: SCROLLLISTBOX
	lb := host.widgets[4]
	if lb.scroll == nil || lb.scroll.Count != 8 || lb.scroll.Line_height != 14 || lb.scroll.Field_5 != 5 {
		t.Fatalf("scrollbox data = %+v", lb.scroll)
	}
}

func TestParseMissingAssetsAndMalformedFields(t *testing.T) {
	var defFontVal int
	host := &fakeHost{
		fonts: map[string]unsafe.Pointer{
			noxfont.DefaultName: unsafe.Pointer(&defFontVal),
		},
		images:  map[string]*noxrender.Image{},
		failTyp: map[string]bool{"UNKNOWNWIDGET": true},
	}

	// Missing top-level font aborts parsing and returns nil.
	g := gui.New(nil)
	p := New(Config{GUI: g, Host: host}, strings.NewReader(`
FONT = missingfont;
WINDOW
  1 0 0 10 10 USER;
END
`))
	if win := p.ParseRoot(nil); win != nil {
		t.Fatalf("expected nil on missing top-level font, got %v", win)
	}

	// Missing font inside WINDOW also aborts and returns nil.
	p2 := New(Config{GUI: g, Host: host}, strings.NewReader(`
WINDOW
  2 0 0 10 10 USER;
  FONT = missingfont;
END
`))
	if win := p2.ParseRoot(nil); win != nil {
		t.Fatalf("expected nil on missing window font, got %v", win)
	}

	// Missing image asset leaves image handle nil without failing the window;
	// omitted ENTRYFIELD optional args default Field_1042 to -1 and flags to 0.
	p3 := New(Config{GUI: g, Host: host}, strings.NewReader(`
WINDOW
  3 0 0 100 50 ENTRYFIELD;
  STATUS = NULL;
  BACKGROUNDIMAGE = MissingImg;
  ENABLEDIMAGE = NULL;
  DATA = 16;
END
`))
	win3 := p3.ParseRoot(nil)
	if win3 == nil {
		t.Fatalf("expected window even with missing image asset")
	}
	if win3.DrawData().FontPtr != unsafe.Pointer(&defFontVal) {
		t.Fatalf("expected fallback default font")
	}
	if len(host.imageCalls) != 1 || host.imageCalls[0] != "MissingImg" {
		t.Fatalf("image lookups = %v, want [MissingImg] (NULL must not be looked up)", host.imageCalls)
	}
	if len(host.widgets) != 1 || host.widgets[0].entry == nil {
		t.Fatalf("expected captured entry widget")
	}
	ef := host.widgets[0].entry
	if ef.Field_1040 != 16 || ef.Field_1042 != -1 || ef.Field_1024 != 0 || ef.Field_1028 != 0 || ef.Field_1032 != 0 || ef.Field_1036 != 0 {
		t.Fatalf("unexpected default entryfield data: %+v", ef)
	}

	// Failing child widget aborts parent CHILD block and returns nil.
	p4 := New(Config{GUI: g, Host: host}, strings.NewReader(`
WINDOW
  4 0 0 100 100 USER;
  CHILD
    WINDOW
      5 0 0 10 10 UNKNOWNWIDGET;
    END
  END
END
`))
	if win := p4.ParseRoot(nil); win != nil {
		t.Fatalf("expected nil when child widget creation fails, got %v", win)
	}
}
