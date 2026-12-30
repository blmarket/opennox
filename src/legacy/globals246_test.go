package legacy

import (
	"image"
	"image/color"
	"math/rand/v2"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the clips of the columns of the draws, of the draws of the images
// of the progress bars and of the windows of the lists of the rules, of the inits of the tables of
// the colors of the draws of the magic and of the tails of the arrows, and of the hides of the
// window of the options of the servers. The expected values are those of the original C code.

// testRender246 is a renderer of the test client that records its draws of images (of the
// renderer of globals234_test.go, and of the clip of the drawing data then) and of opaque
// rectangles (of their colors).
type testRender246 struct {
	*testRender234
	clip func() any
}

func (r *testRender246) DrawImageAt(img *noxrender.Image, pos image.Point) {
	r.testRender234.DrawImageAt(img, pos)
	*r.calls = append(*r.calls, r.clip())
}

func (r *testRender246) DrawRectFilledOpaque(x, y, w, h int, cl color.Color) {
	*r.calls = append(*r.calls, "rect", x, y, w, h, cl)
}

// testClient246 is a test client (of the GUI of the tests) of the renderer.
type testClient246 struct {
	*testClient
	r *testRender246
}

func (c *testClient246) R2() Render2 { return c.r }

func TestClipColumnsBarsRulesColorsOptsHide(t *testing.T) {
	setGameFlags(t, 0)
	tg := newTestGUI(t)
	var calls []any
	r := &testRender246{testRender234: &testRender234{calls: &calls, bag: &noxrender.RenderSprites{}, fonts: &noxrender.RenderFonts{}}}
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
	rc := &testClient246{testClient: &testClient{c: &client.Client{GUI: tg.g}}, r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	g := func(p unsafe.Pointer, n int) cmem { return cvar(p, n).restored(t) }
	// The drawing data (of its flag at 0 and its rectangles at 4 to 52: the clip, the rect2 and the
	// rect3), its saved copy (at 1305732) and the flag of the save; the renderer records its
	// rectangles at its draws of images.
	curd := g(ctestvar_nox_draw_curDrawData_3799572())
	saved := g(ctestvar_dword_5d4594_1305748())
	copied := cmemmap(0x5D4594, 1305732, 44).restored(t)
	rd := newCmem(t, 1056)
	curd.setPtr(0, rd)
	r.clip = func() any { return rd[:52].clone() }
	// The tables of the colors (at 1312500 to 1313524), and the words next to them.
	colors := cmemmap(0x5D4594, 1312496, 1313528-1312496).restored(t)
	// The windows of the lists of the rules (at 1523028 to 1523048: the list, the entry, the button
	// and the three others).
	rules := []cmem{
		g(ctestvar_dword_5d4594_1523028()), g(ctestvar_dword_5d4594_1523032()), g(ctestvar_dword_5d4594_1523036()),
		g(ctestvar_dword_5d4594_1523040()), g(ctestvar_dword_5d4594_1523044()), g(ctestvar_dword_5d4594_1523048()),
	}
	// The window of the options of the servers (at 1046492), its other windows and values (at
	// 1045684, 1316972, 1046532, 1045516, 1046528, 1309812 and 1046536, the second and the sixth of
	// windows), the lists of the options and of the players of the options (at 1045652 and
	// 1045668), of the options of the hides (at 1045956), and the flag at 129656 of 0x587000.
	optsWin := g(ctestvar_dword_5d4594_1046492())
	others := []cmem{
		g(ctestvar_dword_5d4594_1045684()), g(ctestvar_dword_5d4594_1316972()), g(ctestvar_dword_5d4594_1046532()),
		g(ctestvar_dword_5d4594_1045516()), g(ctestvar_dword_5d4594_1046528()), g(ctestvar_dword_5d4594_1309812()),
		g(ctestvar_dword_5d4594_1046536()),
	}
	heads := []cmem{
		cmemmap(0x5D4594, 1045652, 12).restored(t), cmemmap(0x5D4594, 1045668, 12).restored(t),
		cmemmap(0x5D4594, 1045956, 12).restored(t),
	}
	flag := g(ctestvar_dword_587000_129656())
	// The blocks of the tests: the window drawn, its parent, its draw data and the words (of 16) of
	// the results of the windows.
	win := newCmem(t, 404)
	parent := newCmem(t, 404)
	data := newCmem(t, 64)
	var words []cmem
	for i := 0; i < 16; i++ {
		words = append(words, newCmem(t, 4))
	}
	// left are the items left in the list of the head (by their words 0, up to the head or a
	// pointer not of the items), of their words, freed after (the C code frees the others).
	left := func(head cmem, items, mems testMems) []any {
		var res []any
		for p, k := head.u32(0), 0; p != uint32(head.addr(0)) && k <= len(items); k++ {
			var it cmem
			for _, m := range items {
				if uint32(m.addr(0)) == p {
					it = m
				}
			}
			res = append(res, mems.ref(p))
			if it == nil {
				break
			}
			for off := 0; off < len(it); off += 4 {
				res = append(res, mems.ref(it.u32(off)))
			}
			p = it.u32(0)
			ctestFree(it.ptr(0))
		}
		return res
	}
	// The function of the windows of the tests records its events, and the windows of the focus
	// take it (or not, of the choice of the test), of their flags then; for the other events it
	// returns, for the windows of the mode 1, their words or none; else random values (or none).
	var rnd *rand.Rand
	mode := map[*gui.Window]int{}
	word := map[*gui.Window]cmem{}
	focusable := map[*gui.Window]bool{}
	fnc94 := func(w *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if f, ok := ev.(gui.WindowFocus); ok {
			calls = append(calls, "focus", tg.refWin(w), bool(f), uint32(w.Flags))
			if focusable[w] {
				return gui.RawEventResp(1)
			}
			return nil
		}
		a1, a2 := ev.EventArgsC()
		calls = append(calls, "94", tg.refWin(w), ev.EventCode(), uint32(a1), uint32(a2))
		if mode[w] == 1 {
			if rnd.IntN(3) == 0 {
				return nil
			}
			return gui.RawEventResp(uintptr(word[w].ptr(0)))
		}
		v := []uint32{0, 0, 1, 2, 0x7FFFFFFF, 0xFFFFFFFF, 0xFFFFFFFE, 0x80000000, rnd.Uint32()}[rnd.IntN(9)]
		if v == 0 && rnd.IntN(2) == 0 {
			return nil
		}
		return gui.RawEventResp(uintptr(v))
	}
	ptrOf := func(w *gui.Window) uint32 {
		if w == nil {
			return 0
		}
		return uint32(uintptr(w.C()))
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		tg.reset()
		rnd = newTestRand(seed)
		calls = calls[:0]
		clear(mode)
		clear(word)
		clear(focusable)
		r.data = &noxrender.RenderData{}
		r.data.SetColor2(noxcolor.RGBA5551(rnd.Uint32()))
		coord := func() uint32 {
			return []uint32{0, 1, 7, 0xFFFFFFFF, 0xFFFFFFF9, 0x80000000, 0x7FFFFFFF, 0x7FFFFFF0,
				uint32(rnd.IntN(1000) - 100), uint32(rnd.IntN(1000) - 100), rnd.Uint32()}[rnd.IntN(11)]
		}
		flags := func() uint32 {
			return []uint32{0, 8, 8, 0x10, 0x18, 0x80, 0x88, 0x28, 0xF7, 0xFF, rnd.Uint32() & 0xF3FF}[rnd.IntN(11)]
		}
		// newWin adds a window (of the parent, if any) of the id, of random flags (but the ones of
		// the destroyed windows and of the windows of no focus), of the function of the test (of
		// the mode, of the focus taken or not) and a word (of random bits).
		newWin := func(parent *gui.Window, id uint, m int) *gui.Window {
			tg.add(parent, id, flags())
			w := tg.wins[len(tg.wins)-1]
			w.SetFunc94(fnc94)
			mode[w] = m
			focusable[w] = rnd.IntN(3) != 0
			wd := words[(len(tg.wins)-1)%len(words)]
			wd.set32(0, []uint32{0, 0, 1, 0x10000, 0xFFFF, rnd.Uint32()}[rnd.IntN(6)])
			word[w] = wd
			return w
		}
		// The drawing data (of random words, of its rect3 of a rectangle in some), its saved copy
		// (of random words) and the flag of the save (or not).
		for off := 0; off < 64; off += 4 {
			rd.set32(off, []uint32{0xEEEEEEEE, rnd.Uint32(), coord(), uint32(rnd.IntN(700) - 50)}[rnd.IntN(4)])
		}
		if rnd.IntN(4) != 0 {
			x0, y0 := rnd.IntN(700)-100, rnd.IntN(700)-100
			rd.set32(36, uint32(x0))
			rd.set32(40, uint32(y0))
			rd.set32(44, uint32(x0+rnd.IntN(400)-20))
			rd.set32(48, uint32(y0+rnd.IntN(400)-20))
		}
		for off := 0; off < 44; off += 4 {
			copied.set32(off, []uint32{rnd.Uint32(), uint32(rnd.IntN(700) - 50)}[rnd.IntN(2)])
		}
		saved.set32(0, []uint32{0, 0, 1, 2}[rnd.IntN(4)])
		// The window drawn (of random words, of a parent or not, of none of the windows of the
		// tests), its flags (at 4, of the images of 0x80), its size (at 8 and 12), its offsets (at
		// 16 and 20), its value (at 32, of the progress bars), and its draw data (of its color at
		// 20, of the transparent 0x80000000 or not, and its image at 24).
		for _, b := range []cmem{win, parent} {
			for off := 0; off < 404; off += 4 {
				b.set32(off, rnd.Uint32())
			}
			b.set32(396, 0)
			b.set32(400, 0)
			b.set32(16, []uint32{coord(), uint32(rnd.IntN(300) - 50)}[rnd.IntN(2)])
			b.set32(20, []uint32{coord(), uint32(rnd.IntN(300) - 50)}[rnd.IntN(2)])
		}
		if rnd.IntN(2) == 0 {
			win.setPtr(396, parent)
		}
		win.set32(4, []uint32{0, 0x80, 0x7F, 0xFF, 0x8, 0x88, rnd.Uint32()}[rnd.IntN(7)])
		win.set32(8, []uint32{0, 1, 7, 10, 100, 0xFFFFFFFF, 0x80000000, uint32(rnd.IntN(700)), rnd.Uint32()}[rnd.IntN(9)])
		win.set32(12, []uint32{0, 1, 0xFFFFFFFF, uint32(rnd.IntN(700) - 50), rnd.Uint32()}[rnd.IntN(5)])
		win.set32(32, []uint32{0, 1, 50, 99, 100, 101, 0xFFFFFFFF, 0x80000000, uint32(rnd.IntN(150)), rnd.Uint32()}[rnd.IntN(10)])
		for off := 0; off < 64; off += 4 {
			data.set32(off, rnd.Uint32())
		}
		data.set32(20, []uint32{0x80000000, 0x80000000, 0, 0x7FFFFFFF, 0x80000001, rnd.Uint32()}[rnd.IntN(6)])
		data.set32(24, handles[rnd.IntN(len(handles))])
		var ret any
		switch op := rnd.IntN(10); {
		case op == 0:
			// The clips of the columns: of the columns of the tests, out of the clip or in it (of
			// its ends too).
			x1, x2 := coord(), coord()
			if rnd.IntN(2) == 0 {
				x1 = rd.u32(4) + uint32(rnd.IntN(5)-2)
			}
			if rnd.IntN(2) == 0 {
				x2 = rd.u32(12) + uint32(rnd.IntN(5)-2)
			}
			if rnd.IntN(3) == 0 {
				x1, x2 = uint32(rnd.IntN(900)-100), uint32(rnd.IntN(900)-100)
			}
			ret = []any{x1, x2, uintptr(ctest_sub_49F780(int32(x1), int32(x2)))}
		case op <= 2:
			// The draws of the images of the progress bars.
			ret = ctest_sub_4CB1A0(win.ptr(0), (*gui.WindowData)(intPtr(data.addr(0))))
		case op <= 5:
			// The draws of the windows of the lists of the rules: the list (of random values, or
			// none), the entry (of the id 10171, of its words or none, or none), the button (of
			// none for a focus not of the id 10171 only), the three others (of any, the same ones
			// too, of their children), the focus (of the windows of the id 10171 too, or none) and
			// the game flags (of 0x4000 and 0x8000).
			gf := []uint32{0, 0, 0x4000, 0x8000, 0xC000, 1, 0x3FFF, 0xFFFF3FFF, rnd.Uint32()}[rnd.IntN(9)]
			setGameFlags(t, noxflags.GameFlag(gf))
			var list, entry *gui.Window
			if rnd.IntN(4) != 0 {
				list = newWin(nil, 10170, 0)
			}
			if rnd.IntN(5) != 0 {
				entry = newWin(nil, []uint{10171, 10171, 10171, 10170, 0}[rnd.IntN(5)], 1)
			}
			for i, n := 0, 1+rnd.IntN(5); i < n; i++ {
				var par *gui.Window
				if len(tg.wins) > 0 && rnd.IntN(3) == 0 {
					par = tg.wins[rnd.IntN(len(tg.wins))]
				}
				newWin(par, []uint{0, 10171, 10172, 10173, 10174}[rnd.IntN(5)], 0)
			}
			pick := func() *gui.Window {
				return tg.wins[rnd.IntN(len(tg.wins))]
			}
			if rnd.IntN(4) != 0 {
				tg.g.Focus(pick())
			}
			button := pick()
			if fw := tg.g.Focused(); (fw == nil || fw.ID() != 10171) && rnd.IntN(4) == 0 {
				button = nil
			}
			wins := []*gui.Window{list, entry, button, pick(), pick(), pick()}
			for i, w := range wins {
				rules[i].set32(0, ptrOf(w))
			}
			calls = calls[:0]
			ret = ctest_sub_4CEED0(win.addr(0), (*gui.WindowData)(intPtr(data.addr(0))))
		case op == 6:
			// The tables of the colors (of random words before).
			for off := 0; off < len(colors); off += 4 {
				colors.set32(off, rnd.Uint32())
			}
			ret = []any{ctest_sub_4B5CD0(), colors.clone()}
		default:
			// The hides of the window of the options of the servers: the windows (of trees of
			// them, stacked or not, of the focus or not), the window of the options (of any, or
			// none), its windows at 1316972 and 1309812 (of any, or none) and its other values
			// (random), the lists (of items of memory the C code frees, of their words at 8 of
			// none, of the heads, of small values or of themselves for the ends of the walks, or of
			// none: of the heads of zeros), the flag at 129656 and the choice a1 of the frees of
			// the lists of the options of the hides.
			for i, n := 0, 1+rnd.IntN(3); i < n; i++ {
				root := newWin(nil, uint(i), 0)
				for k, m := 0, rnd.IntN(4); k < m; k++ {
					par := root
					if rnd.IntN(3) == 0 {
						par = tg.wins[len(tg.wins)-1]
					}
					newWin(par, uint(10+k), 0)
				}
			}
			for _, w := range tg.wins {
				if rnd.IntN(4) == 0 {
					w.StackPush()
				}
			}
			if rnd.IntN(4) != 0 {
				tg.g.Focus(tg.wins[rnd.IntN(len(tg.wins))])
			}
			anyWin := func() uint32 {
				if rnd.IntN(4) == 0 {
					return 0
				}
				return ptrOf(tg.wins[rnd.IntN(len(tg.wins))])
			}
			optsWin.set32(0, anyWin())
			for i, m := range others {
				if i == 1 || i == 5 {
					m.set32(0, anyWin())
				} else {
					m.set32(0, []uint32{0, 1, 0xFFFFFFFF, rnd.Uint32() & 0xFFFF}[rnd.IntN(4)])
				}
			}
			small := func() uint32 {
				return []uint32{0, 1, 0xFFFF, rnd.Uint32() & 0xFFFF}[rnd.IntN(4)]
			}
			var lists [3]testMems
			for h, head := range heads {
				k := rnd.IntN(6)
				for i, ni := 0, rnd.IntN(4); i < ni && k != 0; i++ {
					it := newOwned(24)
					for off := 12; off < 24; off += 4 {
						it.set32(off, small())
					}
					it.set32(8, []uint32{0, uint32(head.addr(0)), small(), uint32(it.addr(0))}[[]int{0, 1, 2, 0, 1, 2, 3}[rnd.IntN(7)]])
					lists[h] = append(lists[h], it)
				}
				linkTestList(head, lists[h])
				if k == 0 {
					copy(head, make([]byte, 12))
				}
			}
			flag.set32(0, []uint32{0, 0, 2, 0xFFFFFFFF, rnd.Uint32()}[rnd.IntN(5)])
			a1 := []int32{0, 0, 1, -1, rnd.Int32()}[rnd.IntN(5)]
			calls = calls[:0]
			ctest_nox_xxx_guiServerOptionsHide_4597E0(a1)
			mems := append(append(append(testMems{heads[0], heads[1], heads[2]}, lists[0]...), lists[1]...), lists[2]...)
			out := []any{a1, tg.ref(optsWin.u32(0)), flag.u32(0)}
			for _, m := range others {
				out = append(out, tg.ref(m.u32(0)))
			}
			for h, head := range heads {
				out = append(out, mems.ref(head.u32(0)), mems.ref(head.u32(4)), mems.ref(head.u32(8)), left(head, lists[h], mems))
				copy(head, make([]byte, 12))
			}
			ret = out
		}
		res = append(res, ret, append([]any(nil), calls...), tg.state(), rd[:52].clone(), copied.clone(), saved.u32(0))
	}
	require.Equal(t, "f4861e9e6a6d7b38222e56fd3019dd9cb660b0c1", hashResults(res...))
}
