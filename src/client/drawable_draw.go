package client

import (
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/funcptr"
)

type DrawFn = func(vp *noxrender.Viewport, dr *Drawable) int
type DrawFunc = funcptr.Callback[DrawFn]

func NewDrawFunc(name string, fn DrawFn) *DrawFunc {
	if fn == nil {
		panic("nil draw callback: " + name)
	}
	return funcptr.New(name, fn)
}

type ClientUpdateFn = func(vp *noxrender.Viewport, dr *Drawable) int
type ClientUpdateFunc = funcptr.Callback[ClientUpdateFn]

func NewClientUpdateFunc(name string, fn ClientUpdateFn) *ClientUpdateFunc {
	if fn == nil {
		panic("nil client update callback: " + name)
	}
	return funcptr.New(name, fn)
}

func init() {
	RegisterThingParse("DRAW", parseThingDraw)

	RegisterDraw("NoDraw", nil, 0, nil)
}

type thingsDraw struct {
	Name  string
	Draw  *DrawFunc
	Kind  int
	Parse ThingFieldFunc
}

var drawFuncs = make(map[string]*thingsDraw)

func RegisterDraw(name string, draw *DrawFunc, kind int, parse ThingFieldFunc) {
	if _, ok := drawFuncs[name]; ok {
		panic("already registered")
	}
	drawFuncs[name] = &thingsDraw{Name: name, Draw: draw, Kind: kind, Parse: parse}
}

func DrawableDataKind(fnc *DrawFunc) int {
	if fnc == nil {
		return 0
	}
	for _, v := range drawFuncs {
		if v.Draw == fnc {
			return v.Kind
		}
	}
	return 0
}

func parseThingDraw(obj *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
	name, _ := f.ReadString8()
	// TODO: After cleanup: Figure out if this value has any significance to the data in the file, or if the file was
	_ = f.ReadU64Align()
	item := drawFuncs[name]
	if item == nil {
		thingsLog.Printf("unsupported draw function: %q", name)
		return nil
	}
	if item.Parse != nil {
		if err := item.Parse(obj, f, str, buf); err != nil {
			thingsLog.Printf("failed to parse draw %q: %s", name, err)
		}
	}
	obj.DrawFunc = item.Draw
	return nil
}
