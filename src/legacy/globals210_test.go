package legacy

import (
	"image"
	"image/color"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/image/font"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the sets of the functions of the radio buttons and the scroll boxes,
// and of their draws (of no images, and of images for the radio buttons). The expected values are
// those of the original C code.

// testFace210 is a font of the tests, of its index.
type testFace210 struct {
	font.Face
	i int
}

// fontIndex210 is the index of the font of the tests, or -1 for another one (or none).
func fontIndex210(fnt font.Face) int {
	if f, ok := fnt.(*testFace210); ok {
		return f.i
	}
	return -1
}

// testRender210 is a renderer of the test client that records its draws (of rectangles, borders,
// images of its bag as their indexes, and strings of their text colors), its smoothings of the
// texts, its heights of fonts and its sizes of strings (of the fonts of its set as their indexes:
// of the heights heights[0] for none and heights[1+i] for the font i, and of the size of the test).
type testRender210 struct {
	Render2
	calls   *[]any
	data    *noxrender.RenderData
	bag     *noxrender.RenderSprites
	imgs    []*noxrender.Image
	fonts   *noxrender.RenderFonts
	heights []int
	size    image.Point
}

func (r *testRender210) Data() *noxrender.RenderData { return r.data }

func (r *testRender210) GetBag() *noxrender.RenderSprites { return r.bag }

func (r *testRender210) GetFonts() *noxrender.RenderFonts { return r.fonts }

func (r *testRender210) SetTextSmooting(enabled bool) {
	*r.calls = append(*r.calls, "smooth", enabled)
}

func (r *testRender210) DrawRectFilledOpaque(x, y, w, h int, cl color.Color) {
	*r.calls = append(*r.calls, "rect", x, y, w, h, cl)
}

func (r *testRender210) DrawBorder(x, y, w, h int, cl color.Color) {
	*r.calls = append(*r.calls, "border", x, y, w, h, cl)
}

func (r *testRender210) DrawImageAt(img *noxrender.Image, pos image.Point) {
	ind := -1
	for i, m := range r.imgs {
		if m == img {
			ind = i
		}
	}
	*r.calls = append(*r.calls, "image", ind, pos)
}

func (r *testRender210) FontHeight(fnt font.Face) int {
	i := fontIndex210(fnt)
	*r.calls = append(*r.calls, "font", i)
	return r.heights[i+1]
}

func (r *testRender210) GetStringSizeWrapped(fnt font.Face, s string, maxW int) image.Point {
	*r.calls = append(*r.calls, "size", fontIndex210(fnt), s, maxW)
	return r.size
}

func (r *testRender210) DrawStringWrapped(fnt font.Face, s string, rect image.Rectangle) int {
	*r.calls = append(*r.calls, "string", fontIndex210(fnt), s, rect, r.data.TextColor())
	return 0
}

// testClient210 is a test client of the renderer.
type testClient210 struct {
	*testClient
	r *testRender210
}

func (c *testClient210) R2() Render2 { return c.r }

func TestRadioButtonsScrollBoxes(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	r := &testRender210{calls: &calls, bag: &noxrender.RenderSprites{}, fonts: &noxrender.RenderFonts{}}
	// The images (of handles of C memory, in the bag of the renderer), and no handle.
	byHandle := map[noxrender.ImageHandle]*noxrender.Image{}
	var handles []uint32
	for i := 0; i < 3; i++ {
		h := newCmem(t, 4)
		img := noxrender.NewRawImage(0, nil)
		byHandle[noxrender.ImageHandle(h.ptr(0))] = img
		r.imgs = append(r.imgs, img)
		handles = append(handles, uint32(h.addr(0)))
	}
	handles = append(handles, 0)
	f := reflect.ValueOf(r.bag).Elem().FieldByName("byHandle")
	*(*map[noxrender.ImageHandle]*noxrender.Image)(unsafe.Pointer(f.UnsafeAddr())) = byHandle
	// The fonts (of handles of C memory, in the set of fonts of the renderer), a handle of no font
	// and no handle.
	ff := reflect.ValueOf(r.fonts).Elem().FieldByName("byPtr")
	byPtr := reflect.MakeMap(ff.Type())
	var fonts []uint32
	for i := 0; i < 3; i++ {
		h := newCmem(t, 4)
		e := reflect.New(ff.Type().Elem().Elem())
		e.Elem().FieldByName("Font").Set(reflect.ValueOf(&testFace210{i: i}))
		byPtr.SetMapIndex(reflect.ValueOf(h.ptr(0)), e)
		fonts = append(fonts, uint32(h.addr(0)))
	}
	fonts = append(fonts, uint32(newCmem(t, 4).addr(0)), 0)
	reflect.NewAt(ff.Type(), unsafe.Pointer(ff.UnsafeAddr())).Elem().Set(byPtr)
	rc := &testClient210{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The data of the widgets of the windows (of its first word), and a draw data out of the
	// windows.
	wdata := newCmem(t, 4)
	extra := newCmem(t, 332)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		tg.reset()
		calls = calls[:0]
		coord := func() uint32 {
			return []uint32{0, 1, 7, 10, 0xFFFFFFFF, 0xFFFFFFF9, 0x80000000, 0x7FFFFFFF, uint32(rnd.IntN(2000)) - 1000, rnd.Uint32()}[rnd.IntN(10)]
		}
		// The colors (of none as 0x80000000, of the same low bits as none, or not).
		col := func() uint32 {
			return []uint32{0x80000000, 0x80000000, 0, 0x80010000, 0x7FFFFFFF, rnd.Uint32() & 0xFFFF, rnd.Uint32()}[rnd.IntN(7)]
		}
		// The colors of the draws and of the texts (of previous ones), the heights of the fonts and
		// the size of the strings (signed, of odd values too).
		r.data = &noxrender.RenderData{}
		r.data.SetColor2(noxcolor.RGBA5551(rnd.Uint32()))
		r.data.SetTextColor(noxcolor.RGBA5551(rnd.Uint32()))
		small := func() int {
			return int([]int32{0, 1, -1, 7, -7, 16, 33, int32(rnd.IntN(200)) - 100, int32(rnd.Uint32())}[rnd.IntN(9)])
		}
		r.heights = []int{small(), small(), small(), small()}
		r.size = image.Point{X: small(), Y: small()}
		// The window (of a parent or not, of their offsets at 16), its flags at 4 (of none of the
		// flag of the destroyed windows 0x800), its size at 8, its offsets, and its data of the
		// widget at 32 (of its first word).
		var parent *gui.Window
		if rnd.IntN(2) == 0 {
			tg.add(nil, 1, 0)
			parent = tg.wins[0]
			pm := cmemAt(parent.C(), 404)
			pm.set32(16, coord())
			pm.set32(20, coord())
		}
		tg.add(parent, 2, 0)
		win := tg.wins[len(tg.wins)-1]
		w := cmemAt(win.C(), 404)
		w.set32(4, []uint32{0, 8, 0x80, 0x88, 0x2000, 0x2008, 0x2080, 0x2088, 0x100, 0x7F, 0x8000, 0x1708, 0xFFFFF7FF, rnd.Uint32() &^ 0x800}[rnd.IntN(14)])
		for _, off := range []int{8, 12, 16, 20} {
			w.set32(off, coord())
		}
		wdata.set32(0, []uint32{0, 0, 1, 0x80000000, 0x100, rnd.Uint32()}[rnd.IntN(6)])
		w.setPtr(32, wdata)
		// (Of a child, for the moves of the procs of the scroll boxes.)
		tg.add(win, 3, 0)
		child := cmemAt(tg.wins[len(tg.wins)-1].C(), 404)
		// The draw datas (of the window at 36, and out of it): their flags at 0, their colors (at
		// 20 to 52, and of the text at 68), their images (at 24 to 56), their point of the images
		// at 60, their texts at 72 (of up to 5 chars) and their fonts at 200.
		fill := func(d cmem) {
			d.set32(0, []uint32{0, 2, 4, 6, 1, 0xF9, rnd.Uint32()}[rnd.IntN(7)])
			for _, off := range []int{20, 28, 36, 44, 52, 68} {
				d.set32(off, col())
			}
			for _, off := range []int{24, 32, 40, 48, 56} {
				d.set32(off, handles[rnd.IntN(len(handles))])
			}
			d.set32(60, coord())
			d.set32(64, coord())
			for i := 0; i < 64; i++ {
				d.set16(72+2*i, 0)
			}
			n := rnd.IntN(6)
			for i := 0; i < n; i++ {
				d.set16(72+2*i, uint16('a'+rnd.IntN(26)))
			}
			d.set32(200, fonts[rnd.IntN(len(fonts))])
		}
		own := w[36:368]
		fill(own)
		fill(extra)
		// The functions of the window after their sets: its draw (of the default one as a panic, of
		// the renderer of none of the GUI), its tooltip function at 384 (of a mark before), and its
		// proc of the events 5, 21 (of the key 28, of the procs of the radio buttons only) and 6 (of
		// a point: of the moves of the child, and of the flags at 36).
		w.set32(384, 0x1234)
		funcs := func() []any {
			func() {
				defer func() {
					if recover() != nil {
						calls = append(calls, "default")
					}
				}()
				win.Draw()
			}()
			out := []any{w.u32(384), win.Func93(&gui.RawEvent{Event: 5}), win.Func93(&gui.RawEvent{Event: 21, Arg1: 28})}
			out = append(out, win.Func93(&gui.RawEvent{Event: 6, Arg1: uintptr(coord())}))
			return append(out, child[16:32].clone(), w.u32(36))
		}
		var ret any
		switch op := rnd.IntN(6); op {
		case 0, 1, 2:
			// The draws, of the draw data of the window or out of it.
			d := own
			if rnd.IntN(2) == 0 {
				d = extra
			}
			draws := []func(int32, int32) int32{
				ctest_nox_xxx_wndRadioButtonDrawNoImg_4A8820,
				ctest_nox_xxx_wndRadioButtonDraw_4A8A20,
				ctest_nox_xxx_wndScrollBoxDraw_4B5540,
			}
			ret = draws[op](w.addr(0), d.addr(0))
		case 3:
			v := ctest_nox_xxx_wndRadioButtonSetAllFn_4A87E0(w.addr(0))
			ret = []any{v, funcs()}
		default:
			// (Of no window too.)
			if rnd.IntN(8) == 0 {
				ret = ctest_nox_xxx_wndScrollBoxSetAllFn_4B5500(0)
				break
			}
			v := ctest_nox_xxx_wndScrollBoxSetAllFn_4B5500(w.addr(0))
			ret = []any{v, funcs()}
		}
		// (Of the flags and the tooltip of the window restored, for its destruction.)
		w.set32(4, 0)
		w.set32(384, 0)
		res = append(res, ret, append([]any(nil), calls...), r.data.Color2(), r.data.TextColor())
	}
	require.Equal(t, "02709c33b20d7c6a6cc8b00c91f2394e0e1dcf7e", hashResults(res...))
}
