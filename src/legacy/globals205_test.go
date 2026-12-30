package legacy

import (
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the layouts of the lists of the objects and the spells of the
// options of the servers, the draws of their windows, and the load of the dialog of yes or no. The
// expected values are those of the original C code.

// testFace205 is a font of the tests, of its index.
type testFace205 struct {
	font.Face
	i int
}

// testRender205 is a renderer of the test client that records its draws of rectangles and images
// (of the images of its bag, as their indexes) and its heights of fonts (of the fonts of its set, as
// their indexes, of the heights of the fonts: heights[0] for none, heights[1+i] for the font i).
type testRender205 struct {
	Render2
	calls   *[]any
	bag     *noxrender.RenderSprites
	imgs    []*noxrender.Image
	fonts   *noxrender.RenderFonts
	heights []int
}

func (r *testRender205) DrawRectFilledAlpha(x, y, w, h int) {
	*r.calls = append(*r.calls, "rect", x, y, w, h)
}

func (r *testRender205) DrawImageAt(img *noxrender.Image, pos image.Point) {
	ind := -1
	for i, m := range r.imgs {
		if m == img {
			ind = i
		}
	}
	*r.calls = append(*r.calls, "image", ind, pos)
}

func (r *testRender205) GetBag() *noxrender.RenderSprites { return r.bag }

func (r *testRender205) GetFonts() *noxrender.RenderFonts { return r.fonts }

func (r *testRender205) FontHeight(fnt font.Face) int {
	i := -1
	if f, ok := fnt.(*testFace205); ok {
		i = f.i
	}
	*r.calls = append(*r.calls, "font", i)
	return r.heights[i+1]
}

// testClient205 is a test client of the renderer.
type testClient205 struct {
	*testClient
	r *testRender205
}

func (c *testClient205) R2() Render2 { return c.r }

func TestServOptsListsLayoutsDrawsYesNo(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	r := &testRender205{calls: &calls, bag: &noxrender.RenderSprites{}, fonts: &noxrender.RenderFonts{}}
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
		e.Elem().FieldByName("Font").Set(reflect.ValueOf(&testFace205{i: i}))
		byPtr.SetMapIndex(reflect.ValueOf(h.ptr(0)), e)
		fonts = append(fonts, uint32(h.addr(0)))
	}
	fonts = append(fonts, uint32(newCmem(t, 4).addr(0)), 0)
	reflect.NewAt(ff.Type(), unsafe.Pointer(ff.UnsafeAddr())).Elem().Set(byPtr)
	rc := &testClient205{testClient: GetClient().(*testClient), r: r}
	oldClient, oldFile := GetClient, Nox_new_window_from_file
	GetClient = func() Client { return rc }
	// The window of the files (of none, or of the test).
	var winFile *gui.Window
	Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
		calls = append(calls, "file", name, fnc != nil)
		return winFile
	}
	t.Cleanup(func() { GetClient, Nox_new_window_from_file = oldClient, oldFile })
	// The windows of the lists of the objects (at 1045464) and of their window (at 1045468), of the
	// lists of the spells (at 1045480 and 1045508) and of their window (at 1045484), of the dialog
	// of yes or no (at 1321224), and the size of the screen.
	g := func(p unsafe.Pointer, n int) cmem { return cvar(p, n).restored(t) }
	objList, objWin := g(ctestvar_dword_5d4594_1045464()), g(ctestvar_dword_5d4594_1045468())
	spellList, spellList2, spellWin := g(ctestvar_dword_5d4594_1045480()), g(ctestvar_dword_5d4594_1045508()), g(ctestvar_dword_5d4594_1045484())
	yesNo := g(ctestvar_dword_5d4594_1321224())
	width, height := g(ctestvar_nox_win_width()), g(ctestvar_nox_win_height())
	// The function of the windows of the tests (of their events of the size), of its calls.
	fnc94 := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		a1, a2 := ev.EventArgsC()
		calls = append(calls, "94", tg.refWin(win), ev.EventCode(), uint32(a1), uint32(a2))
		return nil
	}
	// The words of the windows (of their sizes, offsets and ends at 8 to 31).
	sizes := func() []any {
		var res []any
		for _, w := range tg.wins {
			res = append(res, cmemAt(w.C(), 404)[8:32].clone())
		}
		return res
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		tg.reset()
		calls, winFile = nil, nil
		r.heights = r.heights[:0]
		for i := 0; i < 4; i++ {
			r.heights = append(r.heights, []int{0, 1, 7, 10, 16, -1, -2, 0x7FFFFFFF, -0x80000000, rnd.IntN(40), int(int32(rnd.Uint32()))}[rnd.IntN(11)])
		}
		coord := func() uint32 {
			return []uint32{0, 1, 10, 0xFFFFFFFF, 0x80000000, 0x7FFFFFFF, rnd.Uint32() & 0xFFFF, rnd.Uint32()}[rnd.IntN(8)]
		}
		// newWin adds a window of the id (of the parent, if any) of random flags, of the function
		// of the test, of random sizes, offsets and ends, and of a font.
		newWin := func(parent *gui.Window, id uint) *gui.Window {
			tg.add(parent, id, []uint32{0, 0x8, 0x10, 0x80, 0x88}[rnd.IntN(5)])
			w := tg.wins[len(tg.wins)-1]
			w.SetFunc94(fnc94)
			m := cmemAt(w.C(), 404)
			for off := 8; off < 32; off += 4 {
				m.set32(off, coord())
			}
			m.set32(236, fonts[rnd.IntN(len(fonts))])
			return w
		}
		// newTree adds a window of the id, of the children of all the ids (of random parents among
		// them, and some of them twice), after some windows (of ids among them too).
		newTree := func(id uint, ids ...uint) *gui.Window {
			for i := 0; i < rnd.IntN(3); i++ {
				newWin(nil, ids[rnd.IntN(len(ids))])
			}
			root := newWin(nil, id)
			kids := []*gui.Window{root}
			for _, k := range rnd.Perm(len(ids)) {
				n := 1
				if rnd.IntN(8) == 0 {
					n = 2
				}
				for j := 0; j < n; j++ {
					par := root
					if rnd.IntN(3) == 0 {
						par = kids[rnd.IntN(len(kids))]
					}
					kids = append(kids, newWin(par, ids[k]))
				}
			}
			return root
		}
		// list is a window of a list: a new one (top level, or of the tree of the window), or a
		// window of the tree.
		list := func(root *gui.Window, id uint) *gui.Window {
			switch rnd.IntN(3) {
			case 0:
				return newWin(nil, id)
			case 1:
				return newWin(root, id)
			default:
				return tg.wins[rnd.IntN(len(tg.wins))]
			}
		}
		var ret any
		switch rnd.IntN(4) {
		case 0:
			// The window of the lists of the objects (of the children of the ids 1520 to 1533) and
			// its list.
			var ids []uint
			for id := uint(1520); id < 1534; id++ {
				ids = append(ids, id)
			}
			root := newTree(uint([]int{0, 1, 1510, 1519, 1534}[rnd.IntN(5)]), ids...)
			objWin.set32(0, uint32(uintptr(root.C())))
			objList.set32(0, uint32(uintptr(list(root, 1510).C())))
			v := ctest_sub_4532E0()
			ret = []any{tg.ref(uint32(uintptr(v))), tg.ref(objList.u32(0)), tg.ref(objWin.u32(0))}
		case 1:
			// The window of the lists of the spells (of the children of the ids 1120 to 1133) and
			// its lists.
			var ids []uint
			for id := uint(1120); id < 1134; id++ {
				ids = append(ids, id)
			}
			root := newTree(uint([]int{0, 1, 1110, 1119, 1134}[rnd.IntN(5)]), ids...)
			spellWin.set32(0, uint32(uintptr(root.C())))
			spellList.set32(0, uint32(uintptr(list(root, 1110).C())))
			spellList2.set32(0, uint32(uintptr(list(root, 1112).C())))
			v := ctest_sub_453B00()
			ret = []any{tg.ref(uint32(uintptr(v))), tg.ref(spellList.u32(0)), tg.ref(spellList2.u32(0)), tg.ref(spellWin.u32(0))}
		case 2:
			// The window (of a parent or not, of its flags at 4) and the draw data (of the window,
			// or not; of its color at 20 and its image at 24).
			var parent *gui.Window
			if rnd.IntN(2) == 0 {
				parent = newWin(nil, 1)
			}
			w := newWin(parent, 2)
			m := cmemAt(w.C(), 404)
			flags := m.u32(4)
			m.set32(4, []uint32{0, 0x80, 0x7F, 0xFF, 0x100, 0x180, rnd.Uint32()}[rnd.IntN(7)])
			data := m[36:]
			if rnd.IntN(4) == 0 {
				data = newCmem(t, 28)
			}
			data.set32(20, []uint32{0x80000000, 0x80000000, 0, 0x7FFFFFFF, 0x80000001, 0x7FFFFFFF, rnd.Uint32()}[rnd.IntN(7)])
			data.set32(24, handles[rnd.IntN(len(handles))])
			var v int32
			if rnd.IntN(2) == 0 {
				v = ctest_sub_453350(int32(m.addr(0)), (*gui.WindowData)(intPtr(data.addr(0))))
			} else {
				v = ctest_sub_453B80(int32(m.addr(0)), (*gui.WindowData)(intPtr(data.addr(0))))
			}
			m.set32(4, flags)
			ret = v
		default:
			// The window of the file (of none, or of random flags, sizes and positions; among other
			// windows or not), the dialog of before, and the size of the screen.
			yesNo.set32(0, rnd.Uint32())
			if rnd.IntN(4) == 0 {
				newWin(nil, 1)
			}
			if rnd.IntN(4) != 0 {
				winFile = newWin(nil, uint(rnd.IntN(3)))
			}
			if rnd.IntN(4) == 0 {
				newWin(nil, 1)
			}
			dim := func(mid int32) uint32 {
				return uint32([]int32{0, 1, mid, mid + 1, mid - 1, mid + 2, 2 * mid, 640, 800, 1024, -1, 0x7FFFFFFF, -0x80000000, int32(rnd.IntN(4000)) - 2000, int32(rnd.Uint32())}[rnd.IntN(15)])
			}
			width.set32(0, dim(320))
			height.set32(0, dim(240))
			v := ctest_sub_4C3500()
			ret = []any{v == 0, tg.ref(uint32(v)), yesNo.u32(0) == 0, tg.ref(yesNo.u32(0))}
		}
		res = append(res, ret, calls, sizes(), tg.state())
	}
	require.Equal(t, "18c8b59afda6945e0e27dd84eeeba156bc89d70d", hashResults(res...))
}
