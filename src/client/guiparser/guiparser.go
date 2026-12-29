package guiparser

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"io"
	"strconv"
	"strings"
	"unsafe"

	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type WidgetSpec struct {
	GUI    *gui.GUI
	Type   string
	Parent *gui.Window
	Status gui.StatusFlags
	X, Y   int
	W, H   int
	Draw   *gui.WindowData
	Data   gui.WidgetData
}

type Host interface {
	Font(name string) unsafe.Pointer
	Image(name string) *noxrender.Image
	NewWidget(spec WidgetSpec) *gui.Window
}

type Config struct {
	GUI         *gui.GUI
	Strings     *strman.StringManager
	Host        Host
	DefaultFont string
}

type Parser struct {
	g           *gui.GUI
	sm          *strman.StringManager
	host        Host
	defaultFont string
	br          *bufio.Reader
	parents     []*gui.Window
	defaults    struct {
		font unsafe.Pointer
		gui.StyleDefaults
	}
	widgets struct {
		radioButton *gui.RadioButtonData
		slider      *gui.SliderData
		scrollBox   *gui.ScrollListBoxData
		entryField  *gui.EntryFieldData
		staticText  *gui.StaticTextData
	}
}

func New(cfg Config, r io.Reader) *Parser {
	defFont := cfg.DefaultFont
	if defFont == "" {
		defFont = noxfont.DefaultName
	}
	p := &Parser{
		g:           cfg.GUI,
		sm:          cfg.Strings,
		host:        cfg.Host,
		defaultFont: defFont,
		br:          bufio.NewReader(r),
	}
	p.resetDefaults()
	return p
}

func (p *Parser) parentsTop() *gui.Window {
	n := len(p.parents)
	if n == 0 {
		return nil
	}
	return p.parents[n-1]
}

func (p *Parser) parentsPop() *gui.Window {
	n := len(p.parents)
	if n == 0 {
		return nil
	}
	cur := p.parents[n-1]
	p.parents = p.parents[:n-1]
	return cur
}

func (p *Parser) parentsPush(win *gui.Window) {
	p.parents = append(p.parents, win)
}

func (p *Parser) resetDefaults() {
	p.defaults.font = nil
	p.defaults.SetColors(color.Black)
}

func (p *Parser) lookupFont(name string) unsafe.Pointer {
	if p.host == nil {
		return nil
	}
	return p.host.Font(name)
}

func (p *Parser) lookupImage(name string) *noxrender.Image {
	if p.host == nil {
		return nil
	}
	return p.host.Image(name)
}

func (p *Parser) lookupString(id, file string) string {
	if p.sm == nil {
		return id
	}
	return p.sm.GetStringInFile(strman.ID(id), file)
}

func (p *Parser) ParseRoot(fnc gui.WindowFunc) *gui.Window {
	for {
		tok := p.nextWord()
		if tok == "" {
			break
		}
		ok := true
		switch tok {
		case "ENABLEDCOLOR":
			p.defaults.EnabledColor, ok = p.parseColorField()
		case "DISABLEDCOLOR":
			p.defaults.DisabledColor, ok = p.parseColorField()
		case "BACKGROUNDCOLOR":
			p.defaults.BackgroundColor, ok = p.parseColorField()
		case "HILITECOLOR":
			p.defaults.HighlightColor, ok = p.parseColorField()
		case "SELECTEDCOLOR":
			p.defaults.SelectedColor, ok = p.parseColorField()
		case "TEXTCOLOR":
			p.defaults.TextColor, ok = p.parseColorField()
		case "FONT":
			p.defaults.font, ok = p.parseFontField()
		case "WINDOW":
			return p.parseWindowRoot(fnc)
		}
		if !ok {
			break
		}
	}
	return nil
}

func (p *Parser) parseFontField() (unsafe.Pointer, bool) {
	p.skipToken() // skip '='
	tok, _ := p.nextToken()
	fnt := p.lookupFont(tok)
	return fnt, fnt != nil
}

func (p *Parser) skipToken() {
	var s string
	fmt.Fscan(p.br, &s)
}

func (p *Parser) nextWord() string {
	var v string
	fmt.Fscan(p.br, &v)
	return v
}

func (p *Parser) nextToken() (string, error) {
	return gui.ReadNextToken(p.br)
}

func (p *Parser) parseColorField() (color.Color, bool) {
	p.skipToken() // skip '='
	tok, err := p.nextToken()
	if err != nil {
		return color.Black, false
	}
	return gui.ParseColorTransp(tok)
}

func (p *Parser) parseWindowRoot(fnc gui.WindowFunc) *gui.Window {
	draw, drawFree := gui.NewWindowData()
	defer drawFree()

	draw.Field0 = 0
	draw.SetDefaults(p.defaults.StyleDefaults)
	font := p.defaults.font
	if font == nil {
		font = p.lookupFont(p.defaultFont)
	}
	draw.SetFont(font)

	tok, _ := p.nextToken()

	var id uint
	id, tok = gui.ParseNextUintField(tok)

	var px, py int
	px, tok = gui.ParseNextIntField(tok)
	py, tok = gui.ParseNextIntField(tok)

	var w, h int
	w, tok = gui.ParseNextIntField(tok)
	h, tok = gui.ParseNextIntField(tok)

	var typ string
	typ, tok = gui.ParseNextField(tok)

	var win *gui.Window
	var data gui.WidgetData
	for {
		field := p.nextWord()
		found := false
		for _, pfnc := range parseWindowFuncs {
			if field == pfnc.name {
				p.skipToken() // skip '='
				sdata, _ := p.nextToken()
				if !pfnc.fnc(p, draw, sdata) {
					return nil
				}
				found = true
				break
			}
		}
		if found {
			continue
		}
		if field == "DATA" {
			p.skipToken() // skip '='
			sdata, _ := p.nextToken()
			d, ok := p.parseDataField(typ, sdata)
			if !ok {
				return nil
			}
			data = d
		} else if field == "END" || field == "" {
			if win != nil {
				return win
			}
			return p.parseWindowOrWidget(typ, id, draw.Status, px, py, w, h, draw, data, fnc)
		} else if field == "CHILD" {
			win = p.parseWindowOrWidget(typ, id, draw.Status, px, py, w, h, draw, data, fnc)
			if win == nil {
				return nil
			}
			if !p.parseWinFields(win) {
				return nil
			}
		} else {
			if _, err := p.nextToken(); err != nil {
				return nil
			}
		}
	}
}

func (p *Parser) parseWinFields(win *gui.Window) bool {
	p.parentsPush(win)
	for {
		tok := p.nextWord()
		if tok == "" || tok == "END" {
			break
		}
		ok := true
		switch tok {
		case "ENABLEDCOLOR":
			p.defaults.EnabledColor, ok = p.parseColorField()
		case "DISABLEDCOLOR":
			p.defaults.DisabledColor, ok = p.parseColorField()
		case "BACKGROUNDCOLOR":
			p.defaults.BackgroundColor, ok = p.parseColorField()
		case "HILITECOLOR":
			p.defaults.HighlightColor, ok = p.parseColorField()
		case "SELECTEDCOLOR":
			p.defaults.SelectedColor, ok = p.parseColorField()
		case "TEXTCOLOR":
			p.defaults.TextColor, ok = p.parseColorField()
		case "WINDOW":
			if p.parseWindowRoot(nil) == nil {
				return false
			}
		}
		if !ok {
			return false
		}
	}
	return p.parentsPop() == win
}

func (p *Parser) parseDataField(typ string, buf string) (gui.WidgetData, bool) {
	var (
		s string
		v uint
	)
	switch typ {
	case "VERTSLIDER", "HORZSLIDER":
		if p.widgets.slider == nil {
			p.widgets.slider, _ = alloc.New(gui.SliderData{})
		}
		d := p.widgets.slider
		*d = gui.SliderData{}
		v, buf = gui.ParseNextUintField(buf)
		d.Min = uint32(v)
		v, buf = gui.ParseNextUintField(buf)
		d.Max = uint32(v)
		d.Field2 = 0
		d.Field3 = 0
		return d, true
	case "SCROLLLISTBOX":
		if p.widgets.scrollBox == nil {
			p.widgets.scrollBox, _ = alloc.New(gui.ScrollListBoxData{})
		}
		d := p.widgets.scrollBox
		*d = gui.ScrollListBoxData{}
		v, buf = gui.ParseNextUintField(buf)
		d.Count = uint16(v)
		v, buf = gui.ParseNextUintField(buf)
		d.Line_height = uint16(v)
		v, buf = gui.ParseNextUintField(buf)
		d.Field_1 = uint32(v)
		v, buf = gui.ParseNextUintField(buf)
		d.Field_2 = uint32(v)
		v, buf = gui.ParseNextUintField(buf)
		d.Field_3 = uint32(v)
		v, buf = gui.ParseNextUintField(buf)
		d.Field_4 = uint32(v)
		v, buf = gui.ParseNextUintField(buf)
		d.Field_5 = uint32(v)
		return d, true
	case "ENTRYFIELD":
		if p.widgets.entryField == nil {
			p.widgets.entryField, _ = alloc.New(gui.EntryFieldData{})
		}
		d := p.widgets.entryField
		*d = gui.EntryFieldData{}
		v, buf = gui.ParseNextUintField(buf)
		d.Field_1040 = uint16(v)
		s, buf = gui.ParseNextField(buf)
		if s != "" {
			iv, _ := strconv.Atoi(s)
			d.Field_1042 = int16(iv)
		} else {
			d.Field_1042 = -1
		}
		s, buf = gui.ParseNextField(buf)
		if s != "" {
			iv, _ := strconv.Atoi(s)
			d.Field_1024 = bool2u32(iv != 0)
		} else {
			d.Field_1024 = 0
		}
		s, buf = gui.ParseNextField(buf)
		if s != "" {
			iv, _ := strconv.Atoi(s)
			d.Field_1028 = bool2u32(iv == 1)
			d.Field_1032 = bool2u32(iv == 2)
			d.Field_1036 = bool2u32(iv == 3)
		} else {
			d.Field_1028 = 0
			d.Field_1032 = 0
			d.Field_1036 = 0
		}
		return d, true
	case "STATICTEXT":
		if p.widgets.staticText == nil {
			p.widgets.staticText, _ = alloc.New(gui.StaticTextData{})
		}
		d := p.widgets.staticText
		*d = gui.StaticTextData{}
		v, buf = gui.ParseNextUintField(buf)
		d.Center = bool2u32(v != 0)
		v, buf = gui.ParseNextUintField(buf)
		d.Glow = bool2u32(v != 0)
		s, buf = gui.ParseNextField(buf)
		text := p.lookupString(s, "C:\\NoxPost\\src\\Client\\Gui\\GameWin\\psscript.c")
		d.Text = alloc.InternCString16(text)
		return d, true
	case "RADIOBUTTON":
		if p.widgets.radioButton == nil {
			p.widgets.radioButton, _ = alloc.New(gui.RadioButtonData{})
		}
		d := p.widgets.radioButton
		*d = gui.RadioButtonData{}
		v, buf = gui.ParseNextUintField(buf)
		d.Field0 = uint32(v)
		if p.widgets.staticText == nil {
			p.widgets.staticText, _ = alloc.New(gui.StaticTextData{})
		}
		d2 := p.widgets.staticText
		d2.Center = bool2u32(p.widgets.staticText.Center != 0)
		return d, true
	}
	return nil, true
}

func (p *Parser) parseWindowOrWidget(typ string, id uint, status gui.StatusFlags, px, py, w, h int, drawData *gui.WindowData, data gui.WidgetData, fnc gui.WindowFunc) *gui.Window {
	parent := p.parentsTop()
	if typ == "USER" {
		return p.g.NewUserWindow(parent, id, status, px, py, w, h, drawData, fnc)
	}
	var win *gui.Window
	if p.host != nil {
		win = p.host.NewWidget(WidgetSpec{
			GUI:    p.g,
			Type:   typ,
			Parent: parent,
			Status: status,
			X:      px,
			Y:      py,
			W:      w,
			H:      h,
			Draw:   drawData,
			Data:   data,
		})
	}
	win.SetID(id)
	if parent != nil {
		parent.Func94(gui.WindowNewChild{ID: id})
	}
	return win
}

func bool2u32(v bool) uint32 {
	if v {
		return 1
	}
	return 0
}

var winStatuses = []string{
	"ACTIVE", "TOGGLE", "DRAGABLE", "ENABLED", "HIDDEN", "ABOVE", "BELOW", "IMAGE",
	"TABSTOP", "NOINPUT", "NOFOCUS", "DESTROYED", "BORDER", "SMOOTH_TEXT", "ONE_LINE", "NO_FLUSH",
}

var winStyles = []string{
	"PUSHBUTTON", "RADIOBUTTON", "CHECKBOX", "VERTSLIDER", "HORZSLIDER", "SCROLLLISTBOX", "FADELISTBOX",
	"ENTRYFIELD", "MOUSETRACK", "ANIMATED", "TABSTOP", "STATICTEXT", "PROGRESSBAR",
}

type windowParseFunc func(*Parser, *gui.WindowData, string) bool

var parseWindowFuncs = []struct {
	name string
	fnc  windowParseFunc
}{
	{"STATUS", func(_ *Parser, draw *gui.WindowData, buf string) bool {
		draw.Status = gui.StatusFlags(flagsFromNames(buf, winStatuses))
		return true
	}},
	{"STYLE", func(_ *Parser, draw *gui.WindowData, buf string) bool {
		draw.Style = gui.StyleFlags(flagsFromNames(buf, winStyles))
		return true
	}},
	{"GROUP", func(_ *Parser, draw *gui.WindowData, buf string) bool {
		v, _ := gui.ParseNextIntField(buf)
		draw.SetGroup(v)
		return true
	}},
	{"BACKGROUNDCOLOR", makeColorParseFunc((*gui.WindowData).SetBackgroundColor)},
	{"BACKGROUNDIMAGE", makeImageParseFunc((*gui.WindowData).SetBackgroundImage)},
	{"ENABLEDCOLOR", makeColorParseFunc((*gui.WindowData).SetEnabledColor)},
	{"ENABLEDIMAGE", makeImageParseFunc((*gui.WindowData).SetEnabledImage)},
	{"DISABLEDCOLOR", makeColorParseFunc((*gui.WindowData).SetDisabledColor)},
	{"DISABLEDIMAGE", makeImageParseFunc((*gui.WindowData).SetDisabledImage)},
	{"HILITECOLOR", makeColorParseFunc((*gui.WindowData).SetHighlightColor)},
	{"HILITEIMAGE", makeImageParseFunc((*gui.WindowData).SetHighlightImage)},
	{"SELECTEDCOLOR", makeColorParseFunc((*gui.WindowData).SetSelectedColor)},
	{"SELECTEDIMAGE", makeImageParseFunc((*gui.WindowData).SetSelectedImage)},
	{"IMAGEOFFSET", func(_ *Parser, draw *gui.WindowData, buf string) bool {
		var px, py int
		px, buf = gui.ParseNextIntField(buf)
		py, buf = gui.ParseNextIntField(buf)
		draw.SetImagePoint(image.Point{X: px, Y: py})
		return true
	}},
	{"TEXTCOLOR", makeColorParseFunc((*gui.WindowData).SetTextColor)},
	{"TEXT", func(p *Parser, draw *gui.WindowData, buf string) bool {
		str := p.lookupString(buf, "psscript.c")
		draw.SetText(str)
		return true
	}},
	{"FONT", func(p *Parser, draw *gui.WindowData, buf string) bool {
		fnt := p.lookupFont(buf)
		if fnt == nil {
			return false
		}
		draw.SetFont(fnt)
		return true
	}},
	{"TOOLTIP", func(p *Parser, draw *gui.WindowData, buf string) bool {
		s := p.lookupString(buf, "psscript.c")
		draw.SetTooltip(p.sm, s)
		return true
	}},
}

func flagsFromNames(str string, values []string) int {
	str = strings.TrimSpace(str)
	if str == "NULL" {
		return 0
	}
	out := 0
	for _, v := range strings.Split(str, "+") {
		v = strings.TrimSpace(v)
		for j, v2 := range values {
			if v == v2 {
				out |= 1 << j
				break
			}
		}
	}
	return out
}

func makeColorParseFunc(field func(*gui.WindowData, color.Color)) windowParseFunc {
	return func(_ *Parser, draw *gui.WindowData, buf string) bool {
		cl, _ := gui.ParseColorTransp(buf)
		field(draw, cl)
		return true
	}
}

func makeImageParseFunc(field func(*gui.WindowData, *noxrender.Image)) windowParseFunc {
	return func(p *Parser, draw *gui.WindowData, buf string) bool {
		s, _ := gui.ParseNextField(buf)
		var val *noxrender.Image
		if s != "NULL" {
			val = p.lookupImage(s)
		}
		field(draw, val)
		return true
	}
}
