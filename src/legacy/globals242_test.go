package legacy

import (
	"encoding/json"
	"image"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the draws of the windows of the options of the servers, of the
// lists of the players of the options of the servers, of the inventory, and of the instructions of
// the repairs of the shops. The expected values are those of the original C code.

// testRender242 is a renderer of the test client that records its draws (of the renderer of
// globals234_test.go), its draws of rectangles of alpha, and its draws of wrapped strings (of the
// fonts of its set as their indexes, and of their text colors), of the result of the test.
type testRender242 struct {
	*testRender234
	wrap int
}

func (r *testRender242) DrawRectFilledAlpha(x, y, w, h int) {
	*r.calls = append(*r.calls, "alpha", x, y, w, h)
}

func (r *testRender242) DrawStringWrapped(fnt font.Face, s string, rect image.Rectangle) int {
	*r.calls = append(*r.calls, "wrap", fontIndex210(fnt), s, rect, r.data.TextColor())
	return r.wrap
}

// testClient242 is a test client (of the GUI and the server of the tests) of the renderer and the
// handler of the control events.
type testClient242 struct {
	*testClient
	r    *testRender242
	ctrl *testCtrl234
}

func (c *testClient242) R2() Render2 { return c.r }

func (c *testClient242) GetCtrlEvent() CtrlEventHandler { return c.ctrl }

func TestServOptsPlayersInventoryRepairDraws(t *testing.T) {
	s := newTestServer(t)
	sm := s.Strings()
	path := filepath.Join(t.TempDir(), "strings.json")
	setGameFlags(t, 0)
	tg := newTestGUI(t)
	var calls []any
	r := &testRender242{testRender234: &testRender234{calls: &calls, bag: &noxrender.RenderSprites{}, fonts: &noxrender.RenderFonts{}}}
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
	ctrl := &testCtrl234{calls: &calls}
	rc := &testClient242{testClient: &testClient{c: &client.Client{GUI: tg.g, Server: s}}, r: r, ctrl: ctrl}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The globals: the white color, the font of the inventory (1063636), its flag of the image
	// (1049868), the windows of the options of the servers (1045540, 1045544, 1045548 and
	// 1045596), of the lists of the players (1045684, 1045688 and 1045692), of the shop (1098576),
	// the image of the repairs (1098456) and their string (1098600), the net code of the player,
	// the cache of the net codes (of its used entries at 200) and its flag of the init, and the
	// settings of the games (of 4 of 58 bytes at 371380, and their index at 371688).
	g := func(p unsafe.Pointer, n int) cmem { return cvar(p, n).restored(t) }
	white := g(ctestvar_nox_color_white_2523948())
	invFont := g(ctestvar_dword_5d4594_1063636())
	invImg := cmemmap(0x5D4594, 1049868, 4).restored(t)
	optWins := []cmem{g(ctestvar_dword_5d4594_1045540()), g(ctestvar_dword_5d4594_1045544()), g(ctestvar_dword_5d4594_1045548()), g(ctestvar_dword_5d4594_1045596())}
	plWin, plWin2, plWin3 := g(ctestvar_dword_5d4594_1045684()), g(ctestvar_dword_5d4594_1045688()), g(ctestvar_dword_5d4594_1045692())
	shopWin, repImg, repStr := g(ctestvar_dword_5d4594_1098576()), g(ctestvar_dword_5d4594_1098456()), g(ctestvar_dword_5d4594_1098600())
	code := g(ctestvar_nox_player_netCode_85319C())
	cache := g(ctestvar_nox_server_netCodeCache())
	need := g(ctestvar_nox_server_needInitNetCodeCache())
	t.Cleanup(func() { s.Objs.List = nil })
	settings := cmemmap(0x5D4594, 371380, 58*4).restored(t)
	setInd := cmemmap(0x5D4594, 371688, 4).restored(t)
	// The blocks of the tests: the window drawn, its parent, its draw data, the point of the shop,
	// the string of the repairs, the words (of 16) of the results of the windows, and the object of
	// the server.
	win := newCmem(t, 404)
	parent := newCmem(t, 404)
	data := newCmem(t, 64)
	pt := newCmem(t, 8)
	str := newCmem(t, 2*16)
	var words []cmem
	for i := 0; i < 16; i++ {
		words = append(words, newCmem(t, 4))
	}
	obj := newObject(t)
	mems := testMems{win, parent, data, pt, str, obj}
	// The function of the windows of the tests records its calls, and returns: for the windows of
	// the mode 1, their words; of the mode 2, their words or none; else random values (or none).
	var rnd *rand.Rand
	mode := map[*gui.Window]int{}
	word := map[*gui.Window]cmem{}
	fnc94 := func(w *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		a1, a2 := ev.EventArgsC()
		calls = append(calls, "94", tg.refWin(w), ev.EventCode(), uint32(a1), uint32(a2))
		switch mode[w] {
		case 1:
			return gui.RawEventResp(uintptr(word[w].ptr(0)))
		case 2:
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
	// state are the flags of the windows of the tests.
	state := func() []any {
		var res []any
		for _, w := range tg.wins {
			res = append(res, uint32(w.Flags))
		}
		return res
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		tg.reset()
		rnd = newTestRand(seed)
		calls = calls[:0]
		clear(mode)
		clear(word)
		r.data = &noxrender.RenderData{}
		r.data.SetTextColor(noxcolor.RGBA5551(rnd.Uint32()))
		r.wrap = []int{0, 1, 7, -1, 0x7FFFFFFF, -0x80000000, rnd.IntN(100)}[rnd.IntN(7)]
		white.set32(0, rnd.Uint32())
		coord := func() uint32 {
			return []uint32{0, 1, 7, 0xFFFFFFFF, 0xFFFFFFF9, 0x80000000, 0x7FFFFFFF, uint32(rnd.IntN(2000)) - 1000, rnd.Uint32()}[rnd.IntN(9)]
		}
		flags := func() uint32 {
			return []uint32{0, 8, 8, 0x10, 0x18, 0x80, 0x88, 0x28, 0xF7, 0xFF, rnd.Uint32() & 0xF7FF}[rnd.IntN(11)]
		}
		// newWin adds a window (of the parent, if any) of the id, of random flags (but the one of
		// the destroyed windows), sizes, offsets and ends, of the function of the test (of the
		// mode) and a word (of random bits).
		newWin := func(parent *gui.Window, id uint, m int) *gui.Window {
			tg.add(parent, id, flags())
			w := tg.wins[len(tg.wins)-1]
			w.SetFunc94(fnc94)
			c := cmemAt(w.C(), 404)
			for off := 8; off < 32; off += 4 {
				c.set32(off, coord())
			}
			mode[w] = m
			wd := words[(len(tg.wins)-1)%len(words)]
			wd.set32(0, []uint32{0, 0, 1, 0x10000, 0xFFFF, rnd.Uint32()}[rnd.IntN(6)])
			word[w] = wd
			return w
		}
		// pick is a window of the tests, or a new one of no id.
		pick := func() *gui.Window {
			if len(tg.wins) == 0 || rnd.IntN(4) == 0 {
				var par *gui.Window
				if len(tg.wins) > 0 && rnd.IntN(2) == 0 {
					par = tg.wins[rnd.IntN(len(tg.wins))]
				}
				return newWin(par, 0, 0)
			}
			return tg.wins[rnd.IntN(len(tg.wins))]
		}
		ptrOf := func(w *gui.Window) uint32 {
			if w == nil {
				return 0
			}
			return uint32(uintptr(w.C()))
		}
		// The window drawn (of random words, of a parent or not, of none of the windows of the
		// tests), its flags (at 4, of the images of 0x80), its size (at 8 and 12), its offsets (at
		// 16 and 20), and its draw data (of its color at 20, of the transparent 0x80000000 or not,
		// and its image at 24).
		for _, b := range []cmem{win, parent} {
			for off := 0; off < 404; off += 4 {
				b.set32(off, rnd.Uint32())
			}
			b.set32(396, 0)
			b.set32(400, 0)
		}
		if rnd.IntN(2) == 0 {
			win.setPtr(396, parent)
		}
		win.set32(4, []uint32{0, 0x80, 0x7F, 0xFF, 0x8, 0x88, rnd.Uint32()}[rnd.IntN(7)])
		for off := 8; off < 24; off += 4 {
			win.set32(off, coord())
		}
		for off := 0; off < 64; off += 4 {
			data.set32(off, rnd.Uint32())
		}
		data.set32(20, []uint32{0x80000000, 0x80000000, 0, 0x7FFFFFFF, 0x80000001, rnd.Uint32()}[rnd.IntN(6)])
		data.set32(24, handles[rnd.IntN(len(handles))])
		var ret any
		switch rnd.IntN(4) {
		case 0:
			// The windows of the options of the servers: the first one (of the flag 8 or not, of a
			// child or not, giving its word, of a first char of 0 or not, or none), the second and
			// the third ones (of any, the first one too; of none for the second one of a first one
			// hidden), and the fourth one (of none or not, giving random values).
			w0 := newWin(nil, 0, 2)
			if rnd.IntN(2) == 0 {
				newWin(w0, 0, 0)
			}
			wins := []*gui.Window{w0, pick(), pick(), pick()}
			for mode[wins[3]] == 2 {
				wins[3] = pick()
			}
			for i := 1; i < 3; i++ {
				if rnd.IntN(4) == 0 {
					wins[i] = w0
				}
			}
			if uint32(w0.Flags)&8 == 0 && rnd.IntN(4) == 0 {
				wins[1] = nil
			}
			if rnd.IntN(4) == 0 {
				wins[3] = nil
			}
			for i, w := range wins {
				optWins[i].set32(0, ptrOf(w))
			}
			v := ctest_sub_454A90(win.addr(0), (*gui.WindowData)(intPtr(data.addr(0))))
			ret = []any{v, state()}
		case 1:
			// The window of the lists of the players (of some windows before it, of none for the
			// players of no lists of the server options), of the children of the ids 10501 (of
			// their words, of one at least for a list), 10502 (of random values) and 10503 (or not),
			// and others; its windows at 1045688 and 1045692 (of any, or none); the game flags (of
			// the host, of 0x8000 and of 128, of the setting of the flag 0x80 at 53), the net code,
			// the flag of the init of the cache (of the cache zeroed: of no entries), and the
			// object of the server (of none, or, for an init of the cache, of the net code of the
			// player or not, of the flag 0x20 at 16 or not).
			gf := []uint32{0, 1, 1, 1, 0x8001, 0x8000, 0x81, 0x80, 0x8081, 0x101, rnd.Uint32()}[rnd.IntN(11)]
			setGameFlags(t, noxflags.GameFlag(gf))
			k := uint32(rnd.IntN(4))
			setInd.set32(0, k)
			settings.set8(int(58*k+53), []uint8{0, 0x7F, 0x80, 0xFF, uint8(rnd.Uint32())}[rnd.IntN(5)])
			lists := gf&1 != 0 && gf&0x8000 == 0 && !(gf&0x80 != 0 && int8(settings[58*k+53]) < 0)
			code.set32(0, []uint32{0, 1, 0xFFFFFFFF, rnd.Uint32()}[rnd.IntN(4)])
			need.set32(0, uint32(rnd.IntN(2)))
			for i := range cache {
				cache[i] = 0
			}
			s.Objs.List = nil
			if need.u32(0) != 0 && rnd.IntN(3) != 0 {
				for i := range obj {
					obj[i] = 0
				}
				obj.set32(16, []uint32{0, 0, 0x20, 0x10}[rnd.IntN(4)])
				obj.set32(36, code.u32(0)+[]uint32{0, 0, 0, 1, 0x10000}[rnd.IntN(5)])
				s.Objs.List = (*server.Object)(obj.ptr(0))
			}
			ids := []uint{10501, 10502, 10503, 10507, 10509, 10500, 0}
			for i := 0; i < rnd.IntN(3); i++ {
				id := ids[rnd.IntN(len(ids))]
				newWin(nil, id, bool2int(id == 10501))
			}
			var root *gui.Window
			if !lists && rnd.IntN(5) == 0 {
				if rnd.IntN(2) == 0 {
					root = newWin(nil, 10500, 0)
				}
			} else {
				id := ids[rnd.IntN(len(ids))]
				root = newWin(nil, id, bool2int(id == 10501))
				kids := []*gui.Window{root}
				if lists {
					kids = append(kids, newWin(root, 10501, 1))
				}
				for i, n := 0, rnd.IntN(7); i < n; i++ {
					id := ids[rnd.IntN(len(ids))]
					par := root
					if rnd.IntN(3) == 0 {
						par = kids[rnd.IntN(len(kids))]
					}
					kids = append(kids, newWin(par, id, bool2int(id == 10501)))
				}
			}
			plWin.set32(0, ptrOf(root))
			for _, m := range []cmem{plWin2, plWin3} {
				var w *gui.Window
				if rnd.IntN(4) != 0 {
					w = pick()
				}
				m.set32(0, ptrOf(w))
			}
			v := ctest_sub_456640(win.addr(0), (*gui.WindowData)(intPtr(data.addr(0))))
			// (Of the object of the first used entry of the cache, if any.)
			var used any = cache.u32(200) != 0
			if cache.u32(200) != 0 {
				used = mems.ref(cmemAt(unsafe.Pointer(uintptr(cache.u32(200))), 4).u32(0))
			}
			s.Objs.List = nil
			ret = []any{v, state(), need.u32(0), used, uint32(noxflags.GetGame())}
		case 2:
			// The flag of the images of the inventory (at 1049868, of the image at 76 or at 60),
			// the images, the font and the name of the key.
			invImg.set32(0, []uint32{0, 0, 1, 0x80, 0xFF, 0x100, rnd.Uint32()}[rnd.IntN(7)])
			win.set32(60, handles[rnd.IntN(len(handles))])
			win.set32(76, handles[rnd.IntN(len(handles))])
			invFont.set32(0, fonts[rnd.IntN(len(fonts))])
			ctrl.str = []string{"", "K", "Space", "Ctrl+Alt", string(rune('a' + rnd.IntN(26)))}[rnd.IntN(5)]
			v := ctest_nox_xxx_inventoryDrawProc_466580((*nox_window)(win.ptr(0)))
			ret = []any{v, invImg.u32(0)}
		default:
			// The point of the shop, the window of the shop (of the child of the id 3806: itself,
			// one of its children, or one of the windows before it), the image of the repairs, its
			// string (of none, or of the test), and the strings (of the entry of the repairs in the
			// file of the C code, of any case, of no values, of texts of any lengths, or of another
			// file).
			pt.set32(0, coord())
			pt.set32(4, coord())
			for i := 0; i < 8; i++ {
				str.set16(2*i, 0)
			}
			for i, n := 0, rnd.IntN(8); i < n; i++ {
				str.set16(2*i, uint16('a'+rnd.IntN(26)))
			}
			for i := 0; i < rnd.IntN(3); i++ {
				newWin(nil, []uint{0, 3805, 3807}[rnd.IntN(3)], 0)
			}
			var root *gui.Window
			switch rnd.IntN(4) {
			case 0:
				root = newWin(nil, 3806, 0)
			case 1:
				newWin(nil, 3806, 0)
				root = newWin(nil, 3800, 0)
			default:
				root = newWin(nil, 3800, 0)
				kids := []*gui.Window{root}
				for i, n := 0, rnd.IntN(4); i < n; i++ {
					kids = append(kids, newWin(kids[rnd.IntN(len(kids))], []uint{0, 3805, 3807}[rnd.IntN(3)], 0))
				}
				newWin(kids[rnd.IntN(len(kids))], 3806, 0)
			}
			shopWin.set32(0, ptrOf(root))
			repImg.set32(0, handles[rnd.IntN(len(handles))])
			repStr.set32(0, 0)
			if rnd.IntN(3) == 0 {
				repStr.setPtr(0, str)
			}
			var ents []strman.Entry
			name := []string{"guishop.c:RepairInstructions", "GUISHOP.C:repairinstructions", "GuiShop.c:REPAIRINSTRUCTIONS",
				"other.c:RepairInstructions", "RepairInstructions", "guishop.c:RepairInstruction"}[rnd.IntN(6)]
			switch rnd.IntN(4) {
			case 0:
			case 1:
				ents = append(ents, strman.Entry{ID: strman.ID(name)})
			default:
				n := []int{0, 1, 5, 62, 63, 64, 65, 100, rnd.IntN(130)}[rnd.IntN(9)]
				ents = append(ents, strman.Entry{ID: strman.ID(name), Vals: []strman.Variant{{Str: strings.Repeat("r", n)}}})
			}
			if rnd.IntN(2) == 0 {
				ents = append(ents, strman.Entry{ID: "guishop.c:Other", Vals: []strman.Variant{{Str: "other"}}})
			}
			b, err := json.Marshal(map[string]any{"entries": ents})
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(path, b, 0o644))
			require.NoError(t, sm.ReadJSON(path))
			v := ctest_sub_478BC0(pt.ptr(0))
			var s any = mems.ref(repStr.u32(0))
			if repStr.u32(0) != uint32(str.addr(0)) {
				s = GoWString((*wchar2_t)(unsafe.Pointer(uintptr(repStr.u32(0)))))
			}
			ret = []any{uint32(uintptr(v)), s, pt.clone()}
		}
		res = append(res, ret, append([]any(nil), calls...), r.data.TextColor(), white.u32(0))
	}
	require.Equal(t, "e9609c098e60065253bf09471f5bb7de64d2dfb8", hashResults(res...))
}
