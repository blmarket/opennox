package legacy

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Unit tests of C functions of the draws of the windows of the world (of their images and the
// static texts of their children), of the slot of the secondary weapon of the inventory, of the
// icon of the observer mode, and of the icons of the pages of the book. The expected values are
// those of the original C code.

// testRender234 is a renderer of the test client that records its draws of images (of its bag, as
// their indexes) and of strings (plain or styled, of the fonts of its set as their indexes, and of
// their text colors).
type testRender234 struct {
	Render2
	calls *[]any
	data  *noxrender.RenderData
	bag   *noxrender.RenderSprites
	imgs  []*noxrender.Image
	fonts *noxrender.RenderFonts
}

func (r *testRender234) Data() *noxrender.RenderData { return r.data }

func (r *testRender234) GetBag() *noxrender.RenderSprites { return r.bag }

func (r *testRender234) GetFonts() *noxrender.RenderFonts { return r.fonts }

func (r *testRender234) DrawImageAt(img *noxrender.Image, pos image.Point) {
	ind := -1
	for i, m := range r.imgs {
		if m == img {
			ind = i
		}
	}
	*r.calls = append(*r.calls, "image", ind, pos)
}

func (r *testRender234) DrawString(fnt font.Face, s string, pos image.Point) int {
	*r.calls = append(*r.calls, "string", fontIndex210(fnt), s, pos, r.data.TextColor())
	return 7
}

func (r *testRender234) DrawStringStyle(fnt font.Face, s string, pos image.Point) int {
	*r.calls = append(*r.calls, "style", fontIndex210(fnt), s, pos, r.data.TextColor())
	return 9
}

// testCtrl234 is a handler of the control events that records the names of the keys it gives (of
// the string of the test).
type testCtrl234 struct {
	calls *[]any
	str   string
}

func (c *testCtrl234) Reset() {}

func (c *testCtrl234) Sub_42E8E0_go(key keybind.Event, a2 int) string {
	*c.calls = append(*c.calls, "key", int(key), a2)
	return c.str
}

// testClient234 is a test client (of a client of the server, for the strings of the tooltips) of
// the renderer and the handler of the control events.
type testClient234 struct {
	Client
	c    *client.Client
	r    *testRender234
	ctrl *testCtrl234
}

func (c *testClient234) Cli() *client.Client { return c.c }

func (c *testClient234) R2() Render2 { return c.r }

func (c *testClient234) GetCtrlEvent() CtrlEventHandler { return c.ctrl }

func TestWorldInventoryObserverBookDraws(t *testing.T) {
	s := newTestServer(t)
	sm := s.Strings()
	path := filepath.Join(t.TempDir(), "strings.json")
	setGameFlags(t, 0)
	var calls []any
	r := &testRender234{calls: &calls, bag: &noxrender.RenderSprites{}, fonts: &noxrender.RenderFonts{}}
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
	rc := &testClient234{c: &client.Client{Server: s}, r: r, ctrl: ctrl}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The icons of the spells and of the abilities (of the images, or none, of the choice of the
	// seed), of their indexes recorded.
	icon := 0
	oldIcon, oldAbil := Nox_xxx_spellIcon_424A90, Nox_xxx_spellGetAbilityIcon_425310
	Nox_xxx_spellIcon_424A90 = func(ind int) unsafe.Pointer {
		calls = append(calls, "icon", ind)
		return unsafe.Pointer(uintptr(handles[icon]))
	}
	Nox_xxx_spellGetAbilityIcon_425310 = func(abil, ic int) noxrender.ImageHandle {
		calls = append(calls, "abil", abil, ic)
		return noxrender.ImageHandle(unsafe.Pointer(uintptr(handles[icon])))
	}
	t.Cleanup(func() { Nox_xxx_spellIcon_424A90, Nox_xxx_spellGetAbilityIcon_425310 = oldIcon, oldAbil })
	// The globals: the white color, the mode of the inventory (1049864), the cell of the secondary
	// weapon (1062480), the font of the inventory (1063636), the player (dword_8531A0_2576), the
	// window of the observer (1193712), the page of the book (1046868), its player (1047516), its
	// index (1046932) and its spells (at 1046960, of 8).
	white := cvar(ctestvar_nox_color_white_2523948()).restored(t)
	mode := cvar(ctestvar_dword_5d4594_1049864()).restored(t)
	alt := cvar(ctestvar_dword_5d4594_1062480()).restored(t)
	invFont := cvar(ctestvar_dword_5d4594_1063636()).restored(t)
	pinfo := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	obsWin := cvar(ctestvar_dword_5d4594_1193712()).restored(t)
	page := cvar(ctestvar_dword_5d4594_1046868()).restored(t)
	bookPl := cvar(ctestvar_dword_5d4594_1047516()).restored(t)
	bookInd := cvar(ctestvar_dword_5d4594_1046932()).restored(t)
	spells := cmemmap(0x5D4594, 1046960, 4*8).restored(t)
	vpAddr := int32(uintptr(memmap.PtrOff(0x5D4594, 1049732)))
	// The blocks of the tests: the window, its parent, the children (of the window of the world),
	// the window of the observer, the drawable and the cell of the secondary weapon, the player of
	// the book, the data of the widgets of the children and their strings.
	win := newCmem(t, 404)
	parent := newCmem(t, 404)
	var children []cmem
	var wdata []cmem
	var wstrs []cmem
	for i := 0; i < 4; i++ {
		children = append(children, newCmem(t, 404))
		wdata = append(wdata, newCmem(t, 4))
		wstrs = append(wstrs, newCmem(t, 2*8))
	}
	obs := newCmem(t, 404)
	dr := newCmem(t, 512)
	cell := newCmem(t, 4)
	player := newCmem(t, 4236)
	mems := testMems{win, parent, children[0], children[1], children[2], children[3], obs, dr, cell}
	// drWords are the words of the drawable, of its draw function as a mark.
	drWords := func() []uint32 {
		var out []uint32
		for off := 0; off < 512; off += 4 {
			v := dr.u32(off)
			if off == 300 {
				v = uint32(bool2int(v == uint32(uintptr(ctestDrawCallback()))))
			}
			out = append(out, v)
		}
		return out
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		calls = calls[:0]
		ctestCallbackArgs()
		r.data = &noxrender.RenderData{}
		r.data.SetTextColor(noxcolor.RGBA5551(rnd.Uint32()))
		white.set32(0, rnd.Uint32())
		coord := func() uint32 {
			return []uint32{0, 1, 7, 0xFFFFFFFF, 0xFFFFFFF9, 0x80000000, 0x7FFFFFFF, uint32(rnd.IntN(2000)) - 1000, rnd.Uint32()}[rnd.IntN(9)]
		}
		// The window (of random words, of a parent or not, of their offsets at 16 and 20).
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
		var ret any
		switch rnd.IntN(4) {
		case 0:
			// The flags of the draw data (at 36, of 2 and 4), its images (at 60 and 76, of the
			// images or none) and its point of the images (at 96 and 100).
			win.set32(36, []uint32{0, 2, 4, 6, 1, 8, 0xF9, rnd.Uint32()}[rnd.IntN(8)])
			win.set32(60, handles[rnd.IntN(len(handles))])
			win.set32(76, handles[rnd.IntN(len(handles))])
			win.set32(96, coord())
			win.set32(100, coord())
			// The children (of 0 to 4, of the first at 400 and the next ones at 388): their flags
			// (at 4, of the hidden ones of 0x10), their styles (at 44, of the static texts of
			// 2048), their offsets (at 16 and 20), their fonts (at 236) and the data of their
			// widgets (at 32, of their strings; of none for the windows of no strings drawn).
			n := rnd.IntN(5)
			prev := win
			off := 400
			for i := 0; i < n; i++ {
				c := children[i]
				for o := 0; o < 404; o += 4 {
					c.set32(o, rnd.Uint32())
				}
				c.set32(4, []uint32{0, 0, 0x10, 0x20, 0x30, 0x8, 0xFFFFFFEF, 0xFFFFFFFF, rnd.Uint32()}[rnd.IntN(9)])
				c.set32(44, []uint32{2048, 2048, 2048, 0, 2049, 0x10800, 0x7FF, 0x1000, rnd.Uint32()}[rnd.IntN(9)])
				c.set32(16, coord())
				c.set32(20, coord())
				c.set32(236, fonts[rnd.IntN(len(fonts))])
				for k := 0; k < 8; k++ {
					wstrs[i].set16(2*k, 0)
				}
				for k, m := 0, rnd.IntN(8); k < m; k++ {
					wstrs[i].set16(2*k, uint16('a'+rnd.IntN(26)))
				}
				wdata[i].setPtr(0, wstrs[i])
				c.setPtr(32, wdata[i])
				if c.u32(4)&0x10 != 0 || c.u32(44) != 2048 {
					if rnd.IntN(2) == 0 {
						c.set32(32, 0)
					}
				}
				prev.setPtr(off, c)
				prev, off = c, 388
			}
			prev.set32(off, 0)
			a2 := int32(rnd.Uint32())
			ret = ctest_sub_438E30((*nox_window)(win.ptr(0)), a2)
		case 1:
			// The mode of the inventory (of 5 for none), the size of the window (at 8 and 12), the
			// cell of the secondary weapon (of none, of no drawable, or of the drawable of the
			// test, of its draw function at 300), the font, and the name of the key.
			mode.set32(0, []uint32{5, 5, 0, 1, 4, 6, 0x105, 0xFFFFFFFF, rnd.Uint32()}[rnd.IntN(9)])
			win.set32(8, coord())
			win.set32(12, coord())
			win.set32(16, coord())
			win.set32(20, coord())
			for off := 0; off < 512; off += 4 {
				dr.set32(off, rnd.Uint32())
			}
			dr.set32(300, uint32(uintptr(ctestDrawCallback())))
			switch rnd.IntN(4) {
			case 0:
				alt.set32(0, 0)
			case 1:
				cell.set32(0, 0)
				alt.setPtr(0, cell)
			default:
				cell.setPtr(0, dr)
				alt.setPtr(0, cell)
			}
			invFont.set32(0, fonts[rnd.IntN(len(fonts))])
			ctrl.str = []string{"", "K", "Space", "Ctrl+Alt", string(rune('a' + rnd.IntN(26)))}[rnd.IntN(5)]
			v := ctest_sub_4625D0((*nox_window)(win.ptr(0)))
			a, b := ctestCallbackArgs()
			ret = []any{v, mode.u32(0), a == vpAddr, a == 0, mems.ref(uint32(b)), drWords(),
				mems.ref(alt.u32(0)), mems.ref(cell.u32(0))}
		case 2:
			// The point of the images (at 96 and 100) and the image (at 60), the player (of none,
			// or of any), the window of the observer (of random words, of its tooltip at 240),
			// and the strings (of the entry of the observer mode in the file of the C code, of
			// any case, of no values, of texts of up to 64 chars and more, or of another file).
			win.set32(60, handles[rnd.IntN(len(handles))])
			win.set32(96, coord())
			win.set32(100, coord())
			pinfo.set32(0, []uint32{0, 0, 1, 0x100, 0x80000000, rnd.Uint32()}[rnd.IntN(6)])
			for off := 0; off < 404; off += 4 {
				obs.set32(off, rnd.Uint32())
			}
			obsWin.setPtr(0, obs)
			var ents []strman.Entry
			name := []string{"guiobs.c:observermode", "GUIOBS.C:ObserverMode", "Guiobs.c:OBSERVERMODE",
				"other.c:observermode", "observermode", "guiobs.c:observermodes"}[rnd.IntN(6)]
			switch rnd.IntN(4) {
			case 0:
			case 1:
				ents = append(ents, strman.Entry{ID: strman.ID(name)})
			default:
				n := []int{0, 1, 5, 62, 63, 64, 65, 100, rnd.IntN(130)}[rnd.IntN(9)]
				ents = append(ents, strman.Entry{ID: strman.ID(name), Vals: []strman.Variant{{Str: strings.Repeat("o", n)}}})
			}
			if rnd.IntN(2) == 0 {
				ents = append(ents, strman.Entry{ID: "gamewin.c:TooltipTooLong", Vals: []strman.Variant{{Str: "long"}}})
			}
			data, err := json.Marshal(map[string]any{"entries": ents})
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(path, data, 0o644))
			require.NoError(t, sm.ReadJSON(path))
			v := ctest_sub_48C9F0((*nox_window)(win.ptr(0)))
			ret = []any{v, pinfo.u32(0), mems.ref(obsWin.u32(0)), obs.clone()}
		default:
			// The page of the book (of 0, 1 or others), its player (of random words, of none for
			// the pages of none of its reads; of its class at 2251 and its flag at 4232), the
			// game flags (of 0x2000 and 0x1000), its index (of 0 to 7) and its spells, and the
			// icon of the choice.
			page.set32(0, []uint32{0, 0, 0, 1, 1, 1, 1, 2, 3, 0x101, 0xFFFFFFFF, rnd.Uint32()}[rnd.IntN(12)])
			for off := 0; off < 4236; off += 4 {
				player.set32(off, rnd.Uint32())
			}
			player.set8(2251, []uint8{0, 0, 2, 2, 2, 1, 3, 0x82, uint8(rnd.Uint32())}[rnd.IntN(9)])
			player.set32(4232, []uint32{0, 0, 1, 0x100, 0x80000000, rnd.Uint32()}[rnd.IntN(6)])
			bookPl.setPtr(0, player)
			if p := page.u32(0); p != 0 && p != 1 && rnd.IntN(2) == 0 {
				bookPl.set32(0, 0)
			}
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x2000, 0x2000, 0x1000, 0x3000, 0x2001, 0x1001, 0xFFFFDFFF, 0xFFFFEFFF, rnd.Uint32()}[rnd.IntN(10)]))
			k := uint32(rnd.IntN(8))
			bookInd.set32(0, k)
			for off := 0; off < 32; off += 4 {
				spells.set32(off, []uint32{0, 1, 5, 74, 0xFFFFFFB6, 0xFFFFFFFF, 0x80000000, uint32(rnd.IntN(200)), rnd.Uint32()}[rnd.IntN(9)])
			}
			win.set32(16, coord())
			win.set32(20, coord())
			icon = rnd.IntN(len(handles))
			v := ctest_nox_xxx_bookDrawIconFn_45CB30((*nox_window)(win.ptr(0)))
			ret = []any{v, page.u32(0), bookPl.u32(0) != 0, bookInd.u32(0), spells.clone(), uint32(noxflags.GetGame())}
		}
		res = append(res, ret, append([]any(nil), calls...), r.data.TextColor(), white.u32(0))
	}
	require.Equal(t, "377e500ea9038fef70c68496a532cf14c1080d2b", hashResults(res...))
}
