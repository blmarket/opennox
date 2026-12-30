package legacy

import (
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/image/font"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Unit tests of C functions of the draws of the shields, of the strings of shadows, of the traps of
// the quickbar, and of the slot of the equipment. The expected values are those of the original C
// code.

// testRender208 is a renderer of the test client (of testRender201) that records its strings (of
// their text colors), of no fonts.
type testRender208 struct {
	*testRender201
}

func (r *testRender208) GetFonts() *noxrender.RenderFonts { return nil }

func (r *testRender208) DrawString(fnt font.Face, str string, pos image.Point) int {
	*r.calls = append(*r.calls, "string", fnt == nil, str, pos, r.data.TextColor())
	return 1000*len(str) + pos.X
}

// testClient208 is a test client of the renderer.
type testClient208 struct {
	*testClient
	r *testRender208
}

func (c *testClient208) R2() Render2 { return c.r }

func TestShieldsStringsQuickbarEquipDraws(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	r := &testRender208{&testRender201{calls: &calls, bag: &noxrender.RenderSprites{}}}
	// The blocks of the tests (of the drawables, the viewports and the windows), and the images (of
	// the handles of some of them, in the bag of the renderer).
	var blocks testMems
	for i := 0; i < 12; i++ {
		b := newCmem(t, 512)
		b.set32(300, uint32(uintptr(ctestDrawCallback())))
		blocks = append(blocks, b)
	}
	byHandle := map[noxrender.ImageHandle]*noxrender.Image{}
	handles := []uint32{0}
	for i := 0; i < 3; i++ {
		img := noxrender.NewRawImage(0, nil)
		byHandle[noxrender.ImageHandle(blocks[i].ptr(0))] = img
		r.imgs = append(r.imgs, img)
		handles = append(handles, uint32(blocks[i].addr(0)))
	}
	f := reflect.ValueOf(r.bag).Elem().FieldByName("byHandle")
	*(*map[noxrender.ImageHandle]*noxrender.Image)(unsafe.Pointer(f.UnsafeAddr())) = byHandle
	rc := &testClient208{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The shields (of 8 drawables, at 1217468) and their offsets (at 161776 of 0x587000), the
	// offsets of the shadows of the strings (of 4, at 184520 of 0x587000), the counter and the
	// trap of the quickbar (at 1049700), its window (at 1049508) and the window of its buttons (at
	// 1049524), the window of the spells (nox_win_unk1), and the drawables of the equipment (at
	// 1049872, of the type of the bows at 1063640), its image (at 1050000) and its flags.
	shields := cmemmap(0x5D4594, 1217468, 4*8).restored(t)
	shieldOffs := cmemmap(0x587000, 161776, 8*8).restored(t)
	shadows := cmemmap(0x587000, 184520, 8*4).restored(t)
	trap := cmemmap(0x5D4594, 1049700, 8).restored(t)
	trapWin := cvar(ctestvar_dword_5d4594_1049508()).restored(t)
	buttons := cvar(ctestvar_dword_5d4594_1049524()).restored(t)
	spells := cvar(ctestvar_nox_win_unk1()).restored(t)
	equip := cvar(ctestvar_array_5D4594_1049872()).restored(t)
	bow := cmemmap(0x5D4594, 1063640, 4).restored(t)
	equipImg := cmemmap(0x5D4594, 1050000, 4).restored(t)
	flag1 := cvar(ctestvar_dword_5d4594_1062496()).restored(t)
	flag2 := cvar(ctestvar_dword_5d4594_1062492()).restored(t)
	str := newCmem(t, 16)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		tg.reset()
		calls = calls[:0]
		ctestCallbackArgs()
		r.data = &noxrender.RenderData{}
		r.data.SetTextColor(noxcolor.RGBA5551(rnd.Uint32()))
		coord := func() uint32 {
			return []uint32{0, 1, 0xFFFFFFFF, 0x80000000, 0x7FFFFFFF, uint32(rnd.IntN(2000)) - 1000, rnd.Uint32()}[rnd.IntN(7)]
		}
		for _, b := range blocks {
			for _, off := range []int{12, 16, 36, 60, 76} {
				b.set32(off, coord())
			}
		}
		var ret any
		switch rnd.IntN(4) {
		case 0:
			// The drawable (of its point at 12, its height at 104, signed, and its shield at 297),
			// the shields (of the blocks) and their offsets, and the viewport.
			dr := blocks[3]
			dr.set16(104, uint16(coord()))
			k := rnd.IntN(8)
			dr.set8(297, uint8(k))
			for i := 0; i < 8; i++ {
				shields.setPtr(4*i, blocks[4+i%8])
				shieldOffs.set32(8*i, coord())
				shieldOffs.set32(8*i+4, coord())
			}
			v := ctest_nox_xxx_drawShield_499810((*nox_draw_viewport_t)(blocks[11].ptr(0)), (*nox_drawable)(dr.ptr(0)))
			a1, a2 := ctestCallbackArgs()
			var pts []any
			for i := 4; i < 12; i++ {
				pts = append(pts, blocks[i].u32(12), blocks[i].u32(16))
			}
			ret = []any{v, blocks.ref(uint32(a1)), blocks.ref(uint32(a2)), pts}
		case 1:
			// The offsets of the shadows, the colors, and the string (of up to 7 chars).
			for i := range shadows {
				shadows[i] = 0
			}
			for i := 0; i < 8; i++ {
				shadows.set32(4*i, []uint32{0, 1, 0xFFFFFFFF, 2, coord()}[rnd.IntN(5)])
			}
			for i := range str {
				str[i] = 0
			}
			n := rnd.IntN(8)
			for i := 0; i < n; i++ {
				str.set16(2*i, uint16('a'+rnd.IntN(26)))
			}
			v := ctest_sub_4C2A00(int32(coord()), int32(coord()), int32(rnd.Uint32()), int32(rnd.Uint32()), str.ptr(0))
			ret = []any{v}
		case 2:
			// The window of the trap (of its trap at 368, its images at 60 and 76, and its point
			// of the images at 96, of a parent or not), the counter (signed) and the trap of the
			// quickbar, its window (of its images at 60 and 76), the window of its buttons (of its
			// flags at 36, or none), and the window of the spells (of its flags at 4, or none).
			var parent uint32
			if rnd.IntN(2) == 0 {
				parent = tg.add(nil, 1, 0)
				pm := cmemAt(tg.wins[0].C(), 404)
				pm.set32(16, coord())
				pm.set32(20, coord())
			}
			tg.add(tg.win(parent), 2, 0)
			w := cmemAt(tg.wins[len(tg.wins)-1].C(), 404)
			for _, off := range []int{16, 20, 96, 100} {
				w.set32(off, coord())
			}
			w.set32(368, []uint32{0, 1, 2, 3, 4, 0xFFFFFFFF, 0x80000000}[rnd.IntN(7)])
			w.set32(60, handles[rnd.IntN(len(handles))])
			w.set32(76, handles[rnd.IntN(len(handles))])
			trap.set32(0, []uint32{0, 1, 2, 3, 0xFFFFFFFF, 0x80000000, uint32(rnd.IntN(10))}[rnd.IntN(7)])
			trap.set32(4, []uint32{0, 1, 2, 3, 4, 0xFFFFFFFF, 0x80000000}[rnd.IntN(7)])
			trapWin.setPtr(0, blocks[4])
			buttons.set32(0, 0)
			if rnd.IntN(4) != 0 {
				buttons.setPtr(0, blocks[5])
			}
			spells.set32(0, 0)
			if rnd.IntN(4) != 0 {
				spells.setPtr(0, blocks[6])
				blocks[6].set32(4, []uint32{0, 0x10, 0x20, 0xFFFFFFEF, rnd.Uint32()}[rnd.IntN(5)])
			}
			v := ctest_nox_xxx_quickbarTrapUpDownDraw_45F6F0(w.ptr(0))
			ret = []any{v, trap.u32(0), trap.u32(4), blocks[4].u32(60), blocks[4].u32(76), blocks[5].u32(36), blocks[6].u32(4)}
		default:
			// The window (of its parent at 396, of a parent or not, of their offsets at 16), the
			// drawable of the equipment (at 7 of 1049872, of none at 8, or none), its image, and its
			// flags.
			var parent uint32
			if rnd.IntN(2) == 0 {
				parent = tg.add(nil, 1, 0)
				pm := cmemAt(tg.wins[0].C(), 404)
				pm.set32(16, coord())
				pm.set32(20, coord())
			}
			tg.add(tg.win(parent), 2, 0)
			w := cmemAt(tg.wins[len(tg.wins)-1].C(), 404)
			w.set32(16, coord())
			w.set32(20, coord())
			a1 := blocks[10]
			a1.setPtr(396, w)
			bow.set32(0, 0x12345)
			equip.set32(4*8, 0)
			equip.set32(4*7, 0)
			if rnd.IntN(2) == 0 {
				equip.setPtr(4*7, blocks[7])
			}
			equipImg.set32(0, handles[rnd.IntN(len(handles))])
			flag1.set32(0, []uint32{0, 0, 1, 0x100}[rnd.IntN(4)])
			flag2.set32(0, []uint32{0, 0, 1, 0x10000}[rnd.IntN(4)])
			v := ctest_sub_465D50_draw((*gui.Window)(intPtr(int32(a1.addr(0)))))
			c1, c2 := ctestCallbackArgs()
			ret = []any{v, uint32(c1) == uint32(uintptr(memmap.PtrOff(0x5D4594, 1049732))), blocks.ref(uint32(c2)), blocks[7].u32(12), blocks[7].u32(16)}
		}
		res = append(res, ret, append([]any(nil), calls...), r.data.TextColor())
	}
	require.Equal(t, "4b9edb404e610aa97f0098b6cc540ece4da2ebaa", hashResults(res...))
}
