package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the sets of the functions of the horizontal sliders, of their draws
// (of no images, and of images), and of the draw of the dialog of the amounts of items. The
// expected values are those of the original C code.

// testRender221 is a renderer of the test client that records its draws (of the renderer of
// globals210_test.go), and its draws of rectangles of alpha.
type testRender221 struct {
	*testRender210
}

func (r *testRender221) DrawRectFilledAlpha(x, y, w, h int) {
	*r.calls = append(*r.calls, "alpha", x, y, w, h)
}

// testClient221 is a test client of the renderer.
type testClient221 struct {
	*testClient
	r *testRender221
}

func (c *testClient221) R2() Render2 { return c.r }

func TestSlidersItemAmountDraws(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	r := &testRender221{&testRender210{calls: &calls, bag: &noxrender.RenderSprites{}}}
	// The images (of handles of C memory, in the bag of the renderer), and no handle.
	byHandle := map[noxrender.ImageHandle]*noxrender.Image{}
	var handles []uint32
	for i := 0; i < 4; i++ {
		h := newCmem(t, 4)
		img := noxrender.NewRawImage(0, nil)
		byHandle[noxrender.ImageHandle(h.ptr(0))] = img
		r.imgs = append(r.imgs, img)
		handles = append(handles, uint32(h.addr(0)))
	}
	handles = append(handles, 0)
	f := reflect.ValueOf(r.bag).Elem().FieldByName("byHandle")
	*(*map[noxrender.ImageHandle]*noxrender.Image)(unsafe.Pointer(f.UnsafeAddr())) = byHandle
	rc := &testClient221{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The dialog of the amounts of items, its item (of its draw at 300, the callback of the tests),
	// its flag of the tag (at 1319264), its images (of 8, at 1319196), its viewport (at 1319108),
	// the offsets of the item (at 183456 of 0x587000), and the size of the screen.
	dialog := cvar(ctestvar_nox_gui_itemAmount_dialog_1319228()).restored(t)
	item := cvar(ctestvar_nox_gui_itemAmount_item_1319256()).restored(t)
	tag := cvar(ctestvar_dword_5d4594_1319264()).restored(t)
	images := cmemmap(0x5D4594, 1319196, 32).restored(t)
	vp := cmemmap(0x5D4594, 1319108, 4)
	offX := cvar(ctestvar_dword_587000_183456()).restored(t)
	offY := cvar(ctestvar_dword_587000_183460()).restored(t)
	width := cvar(ctestvar_nox_win_width()).restored(t)
	height := cvar(ctestvar_nox_win_height()).restored(t)
	it := newCmem(t, 304)
	// The data of the widgets of the windows (of its first word), and a draw data out of the
	// windows.
	wdata := newCmem(t, 4)
	extra := newCmem(t, 332)
	ctestCallbackArgs()
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		tg.reset()
		calls = calls[:0]
		coord := func() uint32 {
			return []uint32{0, 1, 2, 3, 7, 10, 0xFFFFFFFF, 0xFFFFFFFE, 0xFFFFFFF9, 0x80000000, 0x80000001, 0x7FFFFFFF, uint32(rnd.IntN(2000)) - 1000, rnd.Uint32() & 0xFFFF, rnd.Uint32()}[rnd.IntN(15)]
		}
		// The colors (of none as 0x80000000, of the same low bits as none, or not).
		col := func() uint32 {
			return []uint32{0x80000000, 0x80000000, 0, 0x80010000, 0x7FFFFFFF, 0x80000001, rnd.Uint32() & 0xFFFF, rnd.Uint32()}[rnd.IntN(8)]
		}
		// The color of the draws (of a previous one).
		r.data = &noxrender.RenderData{}
		r.data.SetColor2(noxcolor.RGBA5551(rnd.Uint32()))
		r.data.SetTextColor(noxcolor.RGBA5551(rnd.Uint32()))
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
		w.set32(4, []uint32{0, 8, 0x80, 0x88, 0x7F, 0xF7, 0x100, 0x108, 0x8000, 0x1708, 0xFFFFF7FF, 0xFFFFF777, rnd.Uint32() &^ 0x800}[rnd.IntN(13)])
		for _, off := range []int{8, 12, 16, 20} {
			w.set32(off, coord())
		}
		wdata.set32(0, rnd.Uint32())
		w.setPtr(32, wdata)
		// (Of a child, for the moves of the procs of the sliders.)
		tg.add(win, 3, 0)
		child := cmemAt(tg.wins[len(tg.wins)-1].C(), 404)
		// The draw datas (of the window at 36, and out of it): their flags at 0, their colors (at
		// 20 to 52) and their images (at 24 to 56).
		fill := func(d cmem) {
			d.set32(0, []uint32{0, 2, 4, 6, 1, 0xFD, 0xFFFFFFFF, rnd.Uint32()}[rnd.IntN(8)])
			for _, off := range []int{20, 28, 36, 44, 52, 68} {
				d.set32(off, col())
			}
			for _, off := range []int{24, 32, 40, 48, 56} {
				d.set32(off, handles[rnd.IntN(len(handles))])
			}
		}
		own := w[36:368]
		fill(own)
		fill(extra)
		var ret any
		switch op := rnd.IntN(8); op {
		case 0, 1, 2, 3:
			// The draws, of the draw data of the window or out of it.
			d := own
			if rnd.IntN(2) == 0 {
				d = extra
			}
			if op < 2 {
				ret = ctest_sub_4B51E0(w.addr(0), (*gui.WindowData)(intPtr(d.addr(0))))
			} else {
				ret = ctest_sub_4B52C0(w.addr(0), (*gui.WindowData)(intPtr(d.addr(0))))
			}
		case 4, 5:
			// The sets of the functions (of no window too), and the functions of the window after
			// them: its draw (of the default one as a panic, of the renderer of none of the GUI),
			// its tooltip function at 384 (of a mark before), and its proc of the events 5, 21 (of
			// the key 28) and 6 (of a point: of the moves of the child).
			if rnd.IntN(8) == 0 {
				ret = ctest_sub_4B51A0(0)
				break
			}
			w.set32(384, 0x1234)
			v := ctest_sub_4B51A0(w.addr(0))
			func() {
				defer func() {
					if recover() != nil {
						calls = append(calls, "default")
					}
				}()
				win.Draw()
			}()
			out := []any{v, w.u32(384), win.Func93(&gui.RawEvent{Event: 5}), win.Func93(&gui.RawEvent{Event: 21, Arg1: 28})}
			out = append(out, win.Func93(&gui.RawEvent{Event: 6, Arg1: uintptr(coord())}))
			ret = append(out, child[16:32].clone())
		default:
			// The dialog (of the children of the ids 3602 to 3605, of random parents among them, and
			// of their flags at 36, after some windows of their ids), its window of the offsets
			// (the dialog, another window, or none), the flag of the tag, the images, the offsets
			// of the item, its words and the size of the screen.
			for i := 0; i < rnd.IntN(3); i++ {
				tg.add(nil, uint(3602+rnd.IntN(4)), 0)
			}
			tg.add(nil, uint(3600+rnd.IntN(2)), 0)
			root := tg.wins[len(tg.wins)-1]
			kids := []*gui.Window{root}
			for _, k := range rnd.Perm(5) {
				par := root
				if rnd.IntN(3) == 0 {
					par = kids[rnd.IntN(len(kids))]
				}
				tg.add(par, uint(3602+k), 0)
				kids = append(kids, tg.wins[len(tg.wins)-1])
			}
			for _, k := range tg.wins {
				m := cmemAt(k.C(), 404)
				m.set32(36, []uint32{0, 4, 0xFFFFFFFB, 0xFFFFFFFF, uint32(rnd.IntN(8)), rnd.Uint32()}[rnd.IntN(6)])
				m.set32(16, coord())
				m.set32(20, coord())
			}
			dialog.set32(0, uint32(uintptr(root.C())))
			a1 := []int32{int32(uintptr(root.C())), w.addr(0), int32(uintptr(kids[1+rnd.IntN(5)].C())), 0}[rnd.IntN(4)]
			tag.set32(0, []uint32{0, 1, 0x80000000, rnd.Uint32()}[rnd.IntN(4)])
			for i := 0; i < 8; i++ {
				images.set32(4*i, handles[rnd.IntN(len(handles))])
			}
			offX.set32(0, coord())
			offY.set32(0, coord())
			width.set32(0, coord())
			height.set32(0, coord())
			for off := 0; off < 300; off += 4 {
				it.set32(off, rnd.Uint32())
			}
			it.set32(300, uint32(uintptr(ctestDrawCallback())))
			item.setPtr(0, it)
			v := ctest_sub_4C0030((*nox_window)(intPtr(a1)))
			c1, c2 := ctestCallbackArgs()
			ret = []any{v, it[:300].clone(), c1 == vp.addr(0), c2 == it.addr(0)}
		}
		// (Of the flags and the tooltip of the window restored, for its destruction.)
		w.set32(4, 0)
		w.set32(384, 0)
		res = append(res, ret, append([]any(nil), calls...), r.data.Color2())
	}
	require.Equal(t, "3d14a9315b6bd2fb0e6f886b9d4b9e791e7f112b", hashResults(res...))
}
