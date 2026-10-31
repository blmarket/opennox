package legacy

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
)

// Unit tests of C functions of the enumerations of the hovers of the cursor (of the drawables
// under it), the adds of the items to the entries of the trades, and the dialogs of the amounts of
// the sells of the items. The expected values are those of the original C code.

// testClient244 is a test client of the client (of its GUI, and of the 2D index of its drawables),
// of the mouse, the new drawables of the types of things, the checks of the sights of the
// drawables and the deletes of the sprites.
type testClient244 struct {
	Client
	c     *client.Client
	mouse image.Point
	newDr func(i int) *client.Drawable
	sight func(dr *client.Drawable) bool
	del   func(dr *client.Drawable) int
}

func (c *testClient244) Cli() *client.Client { return c.c }

func (c *testClient244) GetMousePos() image.Point { return c.mouse }

func (c *testClient244) Nox_new_drawable_for_thing(i int) *client.Drawable { return c.newDr(i) }

func (c *testClient244) Nox_xxx_client_4984B0_drawable(dr *client.Drawable) bool {
	return c.sight(dr)
}

func (c *testClient244) Nox_xxx_spriteDelete_45A4B0(dr *client.Drawable) int { return c.del(dr) }

// f32bits244 is the word of the float v.
func f32bits244(v float32) uint32 { return math.Float32bits(v) }

func TestHoverTradeSellDialogs(t *testing.T) {
	s := newTestServer(t)
	// The types of the server (of the glyphs, of the hovers).
	setTestTypes(t, s, "Sword", "Axe", "Glyph", "Bow")
	glyphSrv := uint32(s.Types.IndByID("Glyph"))
	require.NotZero(t, glyphSrv)
	// The modifiers (of the ids 100 to 254), of the descs of the things of the trades.
	var modNames []string
	for i := 0; i < 155; i++ {
		modNames = append(modNames, fmt.Sprintf("Mod%d", i))
	}
	descs := setTestModifiers(t, s, 0, modNames...)
	tg := newTestGUI(t)
	cl := &client.Client{GUI: tg.g, Server: s}
	// The types of the sprites of the client (of the polyps and the glyphs, of the hovers).
	testThingTypesNamed(t, cl, "Polyp", "Other", "Glyph")
	polyp := uint32(cl.Things.IndByID("Polyp"))
	glyphCli := uint32(cl.Things.IndByID("Glyph"))
	require.NotZero(t, polyp)
	require.NotZero(t, glyphCli)
	// The 2D index of the drawables of the client (of 8 by 8 cells of 128 pixels).
	const cells = 8
	t.Cleanup(func() { cl.Objs.Index2D, cl.Objs.Index2DSize = nil, 0 })
	var (
		calls  []any
		mems   testMems
		rnd    = newTestRand(0)
		newNil bool
		news   []cmem
	)
	tc := &testClient244{c: cl}
	// The new drawables (of fields of random words, of 0xEE elsewhere), or none.
	tc.newDr = func(i int) *client.Drawable {
		calls = append(calls, "new", i)
		if newNil && rnd.IntN(4) == 0 {
			return nil
		}
		d := newCmem(t, ctestDrawableSize)
		for k := range d {
			d[k] = 0xEE
		}
		d.set32(112, []uint32{0, 0x1000, 0x1000000, 0x2000000, 0x10000000, 0x13001000, rnd.Uint32() &^ 0x13001000, rnd.Uint32()}[rnd.IntN(8)])
		d.set32(120, []uint32{0, 0x40000000, rnd.Uint32()}[rnd.IntN(3)])
		news = append(news, d)
		mems = append(mems, d)
		return (*client.Drawable)(d.ptr(0))
	}
	// The checks of the sights (of the drawables, as their refs): mostly seen.
	tc.sight = func(dr *client.Drawable) bool {
		v := rnd.IntN(4) != 0
		calls = append(calls, "sight", mems.ref(uint32(uintptr(unsafe.Pointer(dr)))), v)
		return v
	}
	tc.del = func(dr *client.Drawable) int {
		calls = append(calls, "delete", mems.ref(uint32(uintptr(unsafe.Pointer(dr)))))
		return 0
	}
	oldClient := GetClient
	GetClient = func() Client { return tc }
	t.Cleanup(func() { GetClient = oldClient })
	// The conversion of the mouse to the world (of an offset).
	var off image.Point
	old473970 := Sub_473970
	Sub_473970 = func(p image.Point) image.Point {
		calls = append(calls, "473970", p.X, p.Y)
		return p.Add(off)
	}
	t.Cleanup(func() { Sub_473970 = old473970 })

	// The hovers: the caches of the types of the glyphs (of the server, at 1096632), of the
	// polyps (at 1096648) and of the glyphs of the client (at 2523876), the depth (at 1096628) and
	// the drawable of the hover, the drawable under the cursor and its depth, the sprite of the
	// player and the player.
	glyphCache := cmemmap(0x5D4594, 1096632, 4).restored(t)
	polypCache := cmemmap(0x5D4594, 1096648, 4).restored(t)
	glyphCliCache := cmemmap(0x5D4594, 2523876, 4).restored(t)
	hoverZ := cmemmap(0x5D4594, 1096628, 4).restored(t)
	hoverDr := cvar(ctestvar_dword_5d4594_1096640()).restored(t)
	under := cvar(ctestvar_nox_client_spriteUnderCursorXxx_1096644()).restored(t)
	underZ := cvar(ctestvar_dword_5d4594_1096636()).restored(t)
	player := cmemmap(0x852978, 8, 4).restored(t)
	pinfo := cvar(ctestvar_dword_8531A0_2576()).restored(t)

	// The trades: the entries (of 140 bytes, of 6 rows of 10 at 1098636).
	grid := cmemmap(0x5D4594, 1098636, 140*60).restored(t)

	// The sells: the inventory (of the items of the net codes of its cells, and of the dragged
	// item), the flag of the dialog of the sells, the dialog of the amounts (of its item, its flag
	// of shown at 1319268, its windows of the amounts, the flag and the value of the amount, its
	// functions, its type, its net code, its count and its last value, and its texts), the size of
	// the screen, and the offsets of the dialog.
	inv := cvar(ctestvar_nox_client_inventory_grid_1050020()).restored(t)
	// (The search of the items reads a cell past the grid.)
	past := cmemAt(unsafe.Add(inv.ptr(0), len(inv)), 148).restored(t)
	cur := cmemmap(0x5D4594, 1049788, 8).restored(t)
	dragged := cmemmap(0x5D4594, 1049848, 4).restored(t)
	sellOn := cvar(ctestvar_dword_5d4594_1098616()).restored(t)
	amount := cvar(ctestvar_nox_gui_itemAmount_dialog_1319228()).restored(t)
	amountItem := cvar(ctestvar_nox_gui_itemAmount_item_1319256()).restored(t)
	amountOn := cvar(ctestvar_dword_5d4594_1319268()).restored(t)
	amountWin1 := cvar(ctestvar_dword_5d4594_1319232()).restored(t)
	amountWin2 := cvar(ctestvar_dword_5d4594_1319236()).restored(t)
	amountFlag := cvar(ctestvar_dword_5d4594_1319264()).restored(t)
	amountVal := cvar(ctestvar_dword_5d4594_1319260()).restored(t)
	amountCount := cvar(ctestvar_dword_5d4594_1319248()).restored(t)
	accept := cmemmap(0x5D4594, 1319160, 4).restored(t)
	cancel := cmemmap(0x5D4594, 1319100, 4).restored(t)
	amountVals := cmemmap(0x5D4594, 1319240, 8).restored(t)
	amountLast := cmemmap(0x5D4594, 1319252, 4).restored(t)
	text1 := cmemmap(0x5D4594, 1319164, 64).restored(t)
	text2 := cmemmap(0x5D4594, 1319068, 32).restored(t)
	width := cvar(ctestvar_nox_win_width()).restored(t)
	height := cvar(ctestvar_nox_win_height()).restored(t)
	offX := cvar(ctestvar_dword_587000_183456()).restored(t)
	offY := cvar(ctestvar_dword_587000_183460()).restored(t)
	fnAccept := uint32(uintptr(ctestfn_sub_479690()))
	fnCancel := uint32(uintptr(ctestfn_sub_479680()))
	// The windows record their events (of the texts set).
	rec := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		a1, a2 := ev.EventArgsC()
		if ev.EventCode() == 16385 {
			calls = append(calls, "text", tg.refWin(win), GoWStringP(unsafe.Pointer(a1)), uint32(a2))
		} else {
			calls = append(calls, "event", tg.refWin(win), ev.EventCode())
		}
		return nil
	}
	newWin := func(r *rand.Rand, parent *gui.Window, id uint) *gui.Window {
		win := tg.g.NewWindowRaw(parent, gui.StatusFlags([]uint32{0, 0x10, 0x8}[r.IntN(3)]), r.IntN(100), r.IntN(100), 10+r.IntN(400), 10+r.IntN(400), nil)
		win.SetID(id)
		win.SetFunc94(rec)
		tg.wins = append(tg.wins, win)
		return win
	}
	// newSellItem is an item of the inventory (of its type at 108, its classes at 112 and its
	// things at 432, of 0xEE elsewhere).
	newSellItem := func(r *rand.Rand) cmem {
		d := newCmem(t, ctestDrawableSize)
		for k := range d {
			d[k] = 0xEE
		}
		d.set32(108, uint32(r.IntN(8)))
		d.set32(112, []uint32{0, 0x1000, 0x1000000, 0x10000000, 0x13001000, r.Uint32() &^ 0x13001000, r.Uint32()}[r.IntN(7)])
		for k := 432; k < 460; k++ {
			d[k] = uint8(r.Uint32())
		}
		return d
	}

	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		rnd = r
		resetTestServer(s)
		tg.reset()
		calls, news, newNil = nil, nil, false
		mems = testMems{}
		for _, d := range descs {
			mems = append(mems, d)
		}
		off = image.Point{}
		var ret any
		switch r.IntN(3) {
		case 0:
			// The world position of the mouse: of the bounds of the rectangle (of 96 around it)
			// at the bounds of the cells, or random (of the screen offset of the conversion).
			coord := func() int {
				return 128*r.IntN(cells+2) + []int{-97, -96, -95, -1, 0, 1, 95, 96, 97, 128, r.IntN(128)}[r.IntN(11)]
			}
			w := image.Pt(coord(), coord())
			if r.IntN(2) == 0 {
				off = image.Pt(r.IntN(400)-200, r.IntN(400)-200)
			}
			tc.mouse = w.Sub(off)
			cl.Objs.Index2D = make([][]*client.Drawable, cells)
			for i := range cl.Objs.Index2D {
				cl.Objs.Index2D[i] = make([]*client.Drawable, cells)
			}
			cl.Objs.Index2DSize = cells
			glyphCache.set32(0, []uint32{0, 0, glyphSrv, uint32(r.IntN(8))}[r.IntN(4)])
			polypCache.set32(0, []uint32{0, polyp, polyp, uint32(r.IntN(8))}[r.IntN(4)])
			glyphCliCache.set32(0, []uint32{0, glyphCli, glyphCli, uint32(r.IntN(8))}[r.IntN(4)])
			// The drawables, in the cells around the mouse (of their positions around it).
			clampCell := func(v int) int {
				return min(max(v, 0), cells-1)
			}
			var drs []cmem
			for i, n := 0, r.IntN(10); i < n; i++ {
				d := newCmem(t, ctestDrawableSize)
				d.set32(12, uint32(int32(w.X+r.IntN(81)-40)))
				d.set32(16, uint32(int32(w.Y+r.IntN(81)-40)))
				d.set32(44, []uint32{2, 2, 2, 3, 3, 0, 1}[r.IntN(7)])
				d.set32(48, f32bits244([]float32{0, 5, 20, 50, 50, 100, 100}[r.IntN(7)]))
				for o := 52; o <= 92; o += 4 {
					d.set32(o, f32bits244(float32(r.IntN(161)-80)))
				}
				d.set32(96, f32bits244([]float32{0, 0, 10, -10, float32(r.IntN(100))}[r.IntN(5)]))
				d.set32(100, f32bits244([]float32{0, 0, 10, -10, float32(r.IntN(100))}[r.IntN(5)]))
				d.set16(104, uint16(r.IntN(41)-20))
				d.set32(108, []uint32{polyp, glyphCli, glyphSrv, glyphCache.u32(0), uint32(r.IntN(8))}[r.IntN(5)])
				d.set32(112, []uint32{0x200, 0x200, 0x200, 0x200, 0x200, 0x2, 0x4, 0x400000, 0x80000000, 0, 0x206, r.Uint32()}[r.IntN(12)])
				d.set32(116, []uint32{0, 0, 0x4000, 0x80, r.Uint32()}[r.IntN(5)])
				d.set32(120, []uint32{0, 0, 0, 0x8000, r.Uint32() &^ 0x8000}[r.IntN(5)])
				d.set32(124, []uint32{0, 0, 0, 1, 0x200000, r.Uint32()}[r.IntN(6)])
				d.set32(128, uint32(r.IntN(4)))
				d.set32(276, []uint32{10, 0, uint32(r.IntN(20))}[r.IntN(3)])
				cx := clampCell(w.X/128 + r.IntN(5) - 2)
				cy := clampCell(w.Y/128 + r.IntN(5) - 2)
				dr := (*client.Drawable)(d.ptr(0))
				dr.Field_100 = cl.Objs.Index2D[cx][cy]
				cl.Objs.Index2D[cx][cy] = dr
				drs = append(drs, d)
				mems = append(mems, d)
			}
			// The sprite of the player: none, one of the drawables, or another one (of its buffs).
			pl := newCmem(t, ctestDrawableSize)
			pl.set32(124, []uint32{0, 0x200000, r.Uint32()}[r.IntN(3)])
			mems = append(mems, pl)
			player.set32(0, 0)
			switch r.IntN(4) {
			case 0:
				if len(drs) != 0 {
					player.setPtr(0, drs[r.IntN(len(drs))])
				}
			case 1:
				player.setPtr(0, pl)
			}
			// The player (of its byte at 2251), or none.
			info := newCmem(t, 4240)
			info.set8(2251, []uint8{0, 1, 1, 2}[r.IntN(4)])
			pinfo.set32(0, 0)
			if r.IntN(4) != 0 {
				pinfo.setPtr(0, info)
			}
			// The hovers before (of random words, or of the drawables).
			someDr := func() uint32 {
				if len(drs) != 0 && r.IntN(2) == 0 {
					return uint32(drs[r.IntN(len(drs))].addr(0))
				}
				return r.Uint32() & 0xFFFF
			}
			hoverZ.set32(0, []uint32{0, 0xFFFFFFFF, 1000, r.Uint32()}[r.IntN(4)])
			hoverDr.set32(0, someDr())
			under.set32(0, someDr())
			underZ.set32(0, []uint32{0, 0xFFFFFFFF, 1000, r.Uint32()}[r.IntN(4)])
			ctest_nox_xxx_clientEnumHover_476FA0()
			ret = []any{glyphCache.u32(0), polypCache.u32(0), glyphCliCache.u32(0), hoverZ.u32(0),
				mems.ref(hoverDr.u32(0)), mems.ref(under.u32(0)), underZ.u32(0)}
		case 1:
			// The entries of the trade (of their sprites at 0, of their types at 108 and flags at
			// 112, their counts at 4, and their items and values), some free (of a sprite left
			// in some), or none. (Of counts of -1, -2 and 0x80000000 too: the C code adds the item
			// at the index of 32 bits past them, of the count, the sprite and the first item.)
			for i := range grid {
				grid[i] = 0
			}
			mems = append(mems, grid)
			full := r.IntN(5) == 0
			for k := 0; k < 60; k++ {
				used := full || r.IntN(4) != 0
				if used {
					grid.set32(140*k+4, []uint32{1, 1, 2, 3, 10, 31, 32, 0xFFFFFFFF, 0xFFFFFFFE, 0x80000000}[r.IntN(10)])
				}
				if used || r.IntN(4) == 0 {
					d := newCmem(t, ctestDrawableSize)
					d.set32(108, uint32(r.IntN(4)))
					d.set32(112, []uint32{0, 0x4000000, 0x1000, r.Uint32() & 0xFFFF}[r.IntN(4)])
					grid.setPtr(140*k, d)
					mems = append(mems, d)
				}
				if r.IntN(3) == 0 {
					for o := 8; o < 140; o += 4 {
						grid.set32(140*k+o, r.Uint32()&0xFFFF)
					}
				}
			}
			newNil = true
			// The things (of 4 bytes): of none (0xFF), of the modifiers (of the bytes of 100 to
			// 254), of no modifier, or random.
			things := newCmem(t, 4)
			mems = append(mems, things)
			for i := range things {
				things[i] = []uint8{0xFF, 0xFF, 0xFE, 100, 101, 127, 128, 129, 200, 0, 1, 99, uint8(r.Uint32())}[r.IntN(13)]
			}
			a1 := int32([]int{0, 1, 2, 3, 7}[r.IntN(5)])
			a2 := int32([]uint32{0, 1, 0xFFFFFFFF, r.Uint32() & 0xFFFF}[r.IntN(4)])
			a3 := int32([]uint32{0, 1, 0xFFFFFFFF, r.Uint32() & 0xFFFF}[r.IntN(4)])
			a4 := int16([]uint16{0, 1, 0xFFFF, 0x7FFF, 0x8000, uint16(r.Uint32())}[r.IntN(6)])
			// (Its result is of the count of the entry, or none: of no pointer kept in the
			// frame, which the stacks of Go reject of small values.)
			v := uint32(uintptr(ctest_sub_479300(a1, a2, a3, a4, things.addr(0))))
			ret = []any{v, refWords244(mems, grid), refNews244(mems, news, true)}
		default:
			// The items of the inventory (in its cells, of up to 32 net codes), and the dragged
			// item (of its net code at 128), or none.
			for i := range inv {
				inv[i] = 0
			}
			for i := range past {
				past[i] = 0
			}
			for i := range cur {
				cur[i] = 0
			}
			mems = append(mems, inv)
			for c := 0; c < 84; c++ {
				if r.IntN(4) != 0 {
					continue
				}
				cell := inv[148*c:]
				d := newSellItem(r)
				cell.setPtr(0, d)
				n := []int{1, 1, 2, 3, 32}[r.IntN(5)]
				cell.set8(140, uint8(n))
				for k := 0; k < n; k++ {
					cell.set32(4+4*k, uint32(100+r.IntN(30)))
				}
				mems = append(mems, d)
			}
			drag := newSellItem(r)
			drag.set32(128, uint32(100+r.IntN(40)))
			mems = append(mems, drag)
			dragged.set32(0, 0)
			if r.IntN(3) != 0 {
				dragged.setPtr(0, drag)
			}
			// The dialog of the amounts (of its child of the title), or none, and its windows of
			// the amounts.
			amount.set32(0, 0)
			var dialog *gui.Window
			if r.IntN(5) != 0 {
				dialog = newWin(r, nil, 3600)
				if r.IntN(5) != 0 {
					newWin(r, dialog, 3606)
				}
				amount.set32(0, uint32(uintptr(dialog.C())))
			}
			amountWin1.set32(0, 0)
			amountWin2.set32(0, 0)
			if r.IntN(5) != 0 {
				amountWin1.set32(0, uint32(uintptr(newWin(r, dialog, 3601).C())))
			}
			if r.IntN(5) != 0 {
				amountWin2.set32(0, uint32(uintptr(newWin(r, dialog, 3602).C())))
			}
			amountOn.set32(0, uint32(r.IntN(3)))
			amountItem.set32(0, 0)
			if r.IntN(2) == 0 {
				d := newCmem(t, ctestDrawableSize)
				amountItem.setPtr(0, d)
				mems = append(mems, d)
			}
			for _, m := range []cmem{amountFlag, amountVal, amountCount, accept, cancel, amountLast} {
				m.set32(0, r.Uint32()&0xFFFF)
			}
			amountVals.set32(0, r.Uint32()&0xFFFF)
			amountVals.set32(4, r.Uint32()&0xFFFF)
			for i := range text1 {
				text1[i] = 0
			}
			for i := range text2 {
				text2[i] = 0
			}
			width.set32(0, []uint32{640, 800, 1024}[r.IntN(3)])
			height.set32(0, []uint32{480, 600, 768}[r.IntN(3)])
			offX.set32(0, []uint32{0, 10, uint32(r.IntN(100))}[r.IntN(3)])
			offY.set32(0, []uint32{0, 10, uint32(r.IntN(100))}[r.IntN(3)])
			sellOn.set32(0, []uint32{0, 0, 0, 1, 1, 2, r.Uint32()}[r.IntN(7)])
			tc.mouse = image.Pt(r.IntN(2400)-200, r.IntN(2000)-200)
			a1 := int32(100 + r.IntN(40))
			a2 := int32([]uint32{0, 1, 0xFFFFFFFF, 0x80000000, 0x7FFFFFFF, r.Uint32()}[r.IntN(6)])
			v := ctest_sub_4795E0(a1, a2)
			var pos any
			if dialog != nil {
				pos = dialog.Offs()
			}
			ret = []any{v, sellOn.u32(0), amountOn.u32(0), mems.ref(amountItem.u32(0)), amountFlag.u32(0),
				amountVal.u32(0), amountCount.u32(0), accept.u32(0) == fnAccept, accept.u32(0)&0xFFFF0000 == 0,
				cancel.u32(0) == fnCancel, cancel.u32(0)&0xFFFF0000 == 0, amountVals.u32(0), amountVals.u32(4),
				amountLast.u32(0), text1.clone(), text2.clone(), pos, mems.ref(cur.u32(0)), cur.u32(4),
				refNews244(mems, news, false)}
		}
		res = append(res, ret, calls, tg.state())
	}
	require.Equal(t, "aab2c2892c13248bcc1ad6b24efca9784584507d", hashResults(res...))
}

// refStart244 is v as a ref if it is the start of a block of the mems (as the pointers that the
// functions store are), or else v: unlike mems.ref, of no ref of a word that is in a block by
// chance (of the fill 0xEEEEEEEE, or a random word), as the blocks are at addresses that vary by
// run.
func refStart244(mems testMems, v uint32) uint32 {
	for i, m := range mems {
		if v == uint32(m.addr(0)) {
			return 0xA0000000 | uint32(i)<<16
		}
	}
	return v
}

// refWords244 are the words of m, of the pointers to the mems as refs.
func refWords244(mems testMems, m cmem) []uint32 {
	var res []uint32
	for off := 0; off+4 <= len(m); off += 4 {
		res = append(res, refStart244(mems, m.u32(off)))
	}
	return res
}

// refNews244 are the words of the new drawables, of the pointers to the descs of the modifiers
// that the adds of the trades store at 432 to 444 (for descs) as refs. Their other words are of
// the fill, or random (their classes at 112 and flags at 120, and the things of the items that
// the dialogs of the sells copy at 432): as words, as they may be in the blocks by chance.
func refNews244(mems testMems, news []cmem, descs bool) [][]uint32 {
	var res [][]uint32
	for _, d := range news {
		var ws []uint32
		for off := 0; off+4 <= len(d); off += 4 {
			v := d.u32(off)
			if descs && off >= 432 && off < 448 {
				v = refStart244(mems, v)
			}
			ws = append(ws, v)
		}
		res = append(res, ws)
	}
	return res
}
