package opennox

import (
	"io"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/noxfont"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/guiparser"
	"github.com/opennox/opennox/v1/client/noxrender"
)

var guiIsDedicatedServer = isDedicatedServer

func nox_new_window_from_file(name string, fnc gui.WindowFunc) *gui.Window {
	if guiIsDedicatedServer {
		panic("server should not load GUI")
	}
	win := newWindowFromFile(noxClient.GUI, name, fnc)
	if win != nil {
		guiParseHook(name, win)
	}
	return win
}

func newWindowFromFile(g *gui.GUI, name string, fnc gui.WindowFunc) *gui.Window {
	guiLog.Debug("load", "name", name)
	path := filepath.Join("window", name)

	f, err := ifs.Open(path)
	if err != nil {
		guiLog.Error("cannot load file", "path", path, "err", err)
		return nil
	}
	defer f.Close()

	return newWindowFromReader(g, f, fnc)
}

func newWindowFromString(g *gui.GUI, src string, fnc gui.WindowFunc) *gui.Window {
	return newWindowFromReader(g, strings.NewReader(src), fnc)
}

type guiParserHost struct{}

func (guiParserHost) Font(name string) unsafe.Pointer {
	return noxClient.r.Fonts.FontPtrByName(name)
}

func (guiParserHost) Image(name string) *noxrender.Image {
	return nox_xxx_gLoadImg(name)
}

func (guiParserHost) NewWidget(spec guiparser.WidgetSpec) *gui.Window {
	return guiNewWidget(spec.GUI, spec.Type, spec.Parent, spec.Status, spec.X, spec.Y, spec.W, spec.H, spec.Draw, spec.Data)
}

func newWindowFromReader(g *gui.GUI, r io.Reader, fnc gui.WindowFunc) *gui.Window {
	defFont := noxfont.DefaultName
	if nox_client_gui_flag_815132 != 0 {
		defFont = noxfont.LargeName
	}
	return guiparser.New(guiparser.Config{
		GUI:         g,
		Strings:     strMan,
		Host:        guiParserHost{},
		DefaultFont: defFont,
	}, r).ParseRoot(fnc)
}
