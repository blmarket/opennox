package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Unit tests of C functions of the removes of the items of the inventory of the client (of their
// unequips), the resets of the briefing, the creations of the buttons of the inventory, the sets
// of the drawables of the meters of the ammo, and the placements of the chat bubbles. The expected
// values are those of the original C code.

// testRender256 is a renderer of the test client of its heights of the fonts (of its calls).
type testRender256 struct {
	Render2
	calls  *[]any
	fonts  *noxrender.RenderFonts
	height int
}

func (r *testRender256) GetFonts() *noxrender.RenderFonts { return r.fonts }

func (r *testRender256) FontHeight(fnt font.Face) int {
	*r.calls = append(*r.calls, "font", fnt != nil)
	return r.height
}

// testClient256 is a test client (of a client of the server and the GUI of the test, of the types
// of things of the test), of the renderer, and of its deletes of the sprites.
type testClient256 struct {
	Client
	c   *client.Client
	r   *testRender256
	del func(dr *client.Drawable)
}

func (c *testClient256) Cli() *client.Client { return c.c }

func (c *testClient256) R2() Render2 { return c.r }

func (c *testClient256) Nox_xxx_spriteDelete_45A4B0(dr *client.Drawable) int {
	c.del(dr)
	return 7
}

func TestClientUnequipsBriefingButtonsMetersBubbles(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	tg := newTestGUI(t)
	// The types of the weapons of the server (of the host: of the table of the weapons, of their
	// bits; of the quivers of the bit 2, the bows and the crossbows of the bits 4 and 8, of others,
	// and of none for the type 0 and the indexes past them).
	setGameFlags(t, noxflags.GameHost)
	weapons := []string{"Quiver", "Bow", "CrossBow", "FanChakram", "Sword", "Flag"}
	setTestTypes(t, s, weapons...)
	t.Cleanup(s.FreeObjectTypes)
	s.Nox_xxx_equipWeapon_4157C0()
	wtypes := []uint32{0}
	for _, n := range weapons {
		wtypes = append(wtypes, uint32(s.Types.IndByID(n)))
	}
	wtypes = append(wtypes, wtypes[1], wtypes[2], wtypes[3])
	// The client (of the types of things of the client, of 4, at the indexes 1 to 4), the renderer
	// (of the heights of the fonts) and the deletes of the sprites.
	cl := &client.Client{GUI: tg.g, Server: s}
	things := testThingTypes(t, cl, 4)
	var (
		calls []any
		mems  testMems
		snap  func() any
	)
	rc := &testClient256{c: cl, r: &testRender256{calls: &calls, fonts: &noxrender.RenderFonts{}}}
	rc.del = func(dr *client.Drawable) {
		calls = append(calls, "delete", mems.ref(uint32(uintptr(unsafe.Pointer(dr)))), snap())
	}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// wref is the index of the window of the address p, none for 0, or p.
	wref := func(p uint32) any {
		if p == 0 {
			return "none"
		}
		return tg.ref(p)
	}
	// The creations of the buttons (recorded: of their parents, flags, positions, sizes and draw
	// datas, of their windows at 16 as references), of new windows of the test, or none. They may
	// change the draw datas after their records (scribble: as the creations of the buttons of the
	// game set the window at 16 for none), which the next creations clear.
	var (
		created  func() *gui.Window
		scribble func(d cmem)
	)
	oldNew := NewButtonOrCheckbox
	NewButtonOrCheckbox = func(parent *gui.Window, status gui.StatusFlags, px, py, w, h int, draw *gui.WindowData) *gui.Window {
		d := cmemAt(draw.C(), 332)
		data := d.clone()
		copy(data[16:20], []byte{0, 0, 0, 0})
		calls = append(calls, "new", tg.refWin(parent), uint32(status), px, py, w, h, wref(d.u32(16)), data)
		if scribble != nil {
			scribble(d)
		}
		return created()
	}
	t.Cleanup(func() { NewButtonOrCheckbox = oldNew })
	tooltip := uint32(uintptr(ctestfn_sub_466E20()))

	// The globals of the inventory: its lists (at array_5D4594_1049872, of the drawables by 368 and
	// 372), its grid (of 84 cells of 148 bytes), the cell (at 1049788) and the index in its stack
	// (at 1049792) of the last item found, the windows (of nox_windows_arr_1093036, of 7, of 20
	// bytes), the drawable of the weapon (dword_5d4594_1062492), the cell of the secondary weapon
	// (dword_5d4594_1062480) and the values of the last ones (1062484 and 1062496).
	lists := cvar(ctestvar_array_5D4594_1049872()).restored(t)
	grid := cvar(ctestvar_nox_client_inventory_grid_1050020()).restored(t)
	cur := cmemmap(0x5D4594, 1049788, 8).restored(t)
	arr := cvar(ctestvar_nox_windows_arr_1093036()).restored(t)
	weapon := cvar(ctestvar_dword_5d4594_1062492()).restored(t)
	alt := cvar(ctestvar_dword_5d4594_1062480()).restored(t)
	altPrev := cvar(ctestvar_dword_5d4594_1062484()).restored(t)
	lastID := cvar(ctestvar_dword_5d4594_1062496()).restored(t)
	// The globals of the briefing: its window (dword_5d4594_831236), its other window (831232),
	// its values (831260 and 832484) and its sprites (of 12, from 832492 to 832536, in the order of
	// their deletes).
	briefWin := cvar(ctestvar_dword_5d4594_831236()).restored(t)
	briefVars := []cmem{
		cvar(ctestvar_nox_wnd_briefing_831232()).restored(t),
		cvar(ctestvar_dword_5d4594_831260()).restored(t),
		cvar(ctestvar_dword_5d4594_832484()).restored(t),
	}
	sprites := []cmem{
		cvar(ctestvar_dword_5d4594_832504()).restored(t),
		cvar(ctestvar_dword_5d4594_832492()).restored(t),
		cvar(ctestvar_dword_5d4594_832500()).restored(t),
		cvar(ctestvar_dword_5d4594_832496()).restored(t),
		cvar(ctestvar_dword_5d4594_832508()).restored(t),
		cvar(ctestvar_dword_5d4594_832512()).restored(t),
		cvar(ctestvar_dword_5d4594_832516()).restored(t),
		cvar(ctestvar_dword_5d4594_832520()).restored(t),
		cvar(ctestvar_dword_5d4594_832524()).restored(t),
		cvar(ctestvar_dword_5d4594_832528()).restored(t),
		cvar(ctestvar_dword_5d4594_832532()).restored(t),
		cvar(ctestvar_dword_5d4594_832536()).restored(t),
	}
	// The globals of the buttons of the inventory: their images (1049976, 1049992, 1049996 and
	// 1049972) and the buttons (1062528, 1062524 and 1062532).
	images := []cmem{
		cvar(ctestvar_dword_5d4594_1049976()).restored(t),
		cvar(ctestvar_dword_5d4594_1049992()).restored(t),
		cvar(ctestvar_dword_5d4594_1049996()).restored(t),
		cmemmap(0x5D4594, 1049972, 4).restored(t),
	}
	buttons := []cmem{
		cvar(ctestvar_dword_5d4594_1062528()).restored(t),
		cvar(ctestvar_dword_5d4594_1062524()).restored(t),
		cmemmap(0x5D4594, 1062532, 4).restored(t),
	}
	// The globals of the meters: the types of the ammo (1096276, 1096272, 1096268, 1096284 and
	// 1096280), the counts (of 16 bits at 1091384, 1090848 and 1090312), and the drawable of the
	// meter (at 1090316) with its pointer (at 1090296) and its type (at 1090308).
	ammo := []cmem{
		cvar(ctestvar_dword_5d4594_1096276()).restored(t),
		cvar(ctestvar_dword_5d4594_1096272()).restored(t),
		cmemmap(0x5D4594, 1096268, 4).restored(t),
		cvar(ctestvar_dword_5d4594_1096284()).restored(t),
		cvar(ctestvar_dword_5d4594_1096280()).restored(t),
	}
	counts := []cmem{
		cmemmap(0x5D4594, 1091384, 2).restored(t),
		cmemmap(0x5D4594, 1090848, 2).restored(t),
	}
	meter := cmemmap(0x5D4594, 1090296, 20+ctestDrawableSize).restored(t)
	meterDr := uint32(uintptr(memmap.PtrOff(0x5D4594, 1090316)))
	drawDefault := uint32(uintptr(unsafe.Pointer(client.ThingDrawDefault)))

	// The drawables of the tests (of 10), and the chat bubbles and the results of their placements.
	var drs []cmem
	for i := 0; i < 10; i++ {
		d := newCmem(t, ctestDrawableSize)
		drs = append(drs, d)
		mems = append(mems, d)
	}
	b2, b3, out := newCmem(t, 692), newCmem(t, 692), newCmem(t, 8)
	mems = append(mems, b2, b3, out, grid)
	ids := []uint32{0x5EAD0001, 0x5EAD0002, 0x5EAD0003, 0x5EAD0004}

	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		tg.reset()
		calls = calls[:0]
		snap = func() any { return nil }
		scribble = nil
		for _, d := range drs {
			for off := 0; off+4 <= len(d); off += 4 {
				d.set32(off, r.Uint32())
			}
		}
		// (Of a drawable, a small word of 4096 and up, the Go runtime rejecting pointers of small
		// ints in the frames of the stacks it copies, of the deletes of the sprites, or none.)
		sprite := func() uint32 {
			switch r.IntN(4) {
			case 0:
				return 0
			case 1:
				return r.Uint32()&0xFFFF | 0x1000
			default:
				return uint32(drs[r.IntN(len(drs))].addr(0))
			}
		}
		var ret any
		switch r.IntN(5) {
		case 0:
			// The placements of the chat bubbles: the direction (of the 8 bits, of none, of others),
			// the heights of the font (of 2 per its result), the positions and the sizes of the
			// bubbles (at 648, 652, 672 and 676), and the results (of words of the test, or of the
			// fields of the bubbles, of the order of the reads and writes).
			a1 := []int8{1, 2, 4, 8, 0x10, 0x20, 0x40, -0x80, 0, 3, 0x11, -1, int8(r.Uint32())}[r.IntN(13)]
			rc.r.height = []int{0, 1, 5, 8, 10, 16, 0x7F, -1, -8, r.IntN(41) - 20}[r.IntN(10)]
			for _, b := range []cmem{b2, b3} {
				for off := 0; off+4 <= len(b); off += 4 {
					b.set32(off, r.Uint32())
				}
				for _, off := range []int{648, 652, 672, 676} {
					b.set32(off, []uint32{0, 1, 10, 100, 0xFFFFFFFF, 0x7FFFFFFF, 0x80000000, uint32(r.IntN(800)), r.Uint32()}[r.IntN(9)])
				}
			}
			out.set32(0, r.Uint32())
			out.set32(4, r.Uint32())
			fields := []unsafe.Pointer{out.ptr(0), out.ptr(4), b2.ptr(648), b2.ptr(652), b2.ptr(672), b2.ptr(676), b3.ptr(648), b3.ptr(652), b3.ptr(672), b3.ptr(676)}
			a4, a5 := out.ptr(0), out.ptr(4)
			if r.IntN(4) == 0 {
				a4 = fields[r.IntN(len(fields))]
			}
			if r.IntN(4) == 0 {
				a5 = fields[r.IntN(len(fields))]
			}
			v := uint32(uintptr(ctest_sub_48E6A0(a1, (*nox_chat_bubble_t)(b2.ptr(0)), (*nox_chat_bubble_t)(b3.ptr(0)), a4, a5)))
			var w []uint32
			for _, b := range []cmem{b2, b3} {
				for _, off := range []int{648, 652, 672, 676} {
					w = append(w, b.u32(off))
				}
			}
			ret = []any{mems.ref(v), out.u32(0), out.u32(4), w}
		case 1:
			// The resets of the briefing: the windows (of flags, of children), its window (of one
			// of them, or none), its values (random) and its sprites. The deletes of the sprites
			// record the state of the globals at their calls.
			n := 1 + r.IntN(3)
			for i := 0; i < n; i++ {
				tg.add(nil, 0, []uint32{0, 0x10, 0x8, 0x18}[r.IntN(4)])
			}
			for i := r.IntN(3); i > 0; i-- {
				tg.add(tg.wins[r.IntN(len(tg.wins))], 0, 0)
			}
			briefWin.set32(0, 0)
			if i := r.IntN(len(tg.wins) + 1); i < len(tg.wins) {
				briefWin.set32(0, uint32(uintptr(tg.wins[i].C())))
			}
			for _, v := range briefVars {
				v.set32(0, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			}
			for _, v := range sprites {
				v.set32(0, sprite())
			}
			vars := func() []any {
				out := []any{wref(briefWin.u32(0))}
				for _, v := range briefVars {
					out = append(out, v.u32(0))
				}
				for _, v := range sprites {
					out = append(out, mems.ref(v.u32(0)))
				}
				return out
			}
			snap = func() any { return vars() }
			v := ctest_sub_4505E0()
			ret = []any{v, vars(), tg.state()}
		case 2:
			// The creations of the buttons of the inventory: the parent (of a window or none, of
			// another window before), the images (random), the buttons (random before), and the
			// creations (of new windows, or none: of the returns at the first, the second or the
			// third one).
			tg.add(nil, 0, 0)
			tg.add(nil, 0, 0)
			parent := int32(0)
			if r.IntN(4) != 0 {
				parent = int32(uintptr(tg.wins[1].C()))
			}
			for _, v := range images {
				v.set32(0, r.Uint32())
			}
			for _, v := range buttons {
				v.set32(0, r.Uint32())
			}
			fail := []int{0, 1, 2, 3, 3, 3}[r.IntN(6)]
			if r.IntN(2) == 0 {
				scribble = func(d cmem) {
					for off := 0; off+4 <= len(d); off += 4 {
						d.set32(off, r.Uint32())
					}
				}
			}
			k := 0
			created = func() *gui.Window {
				k++
				if k-1 == fail {
					return nil
				}
				tg.add(nil, 0, 0)
				return tg.wins[len(tg.wins)-1]
			}
			v := ctest_sub_466C40(parent)
			var ws []any
			for _, w := range tg.wins {
				ws = append(ws, w.ID(), uint32(uintptr(unsafe.Pointer(w.TooltipFuncPtr))) == tooltip, w.TooltipFuncPtr == nil)
			}
			var bs []any
			for _, b := range buttons {
				bs = append(bs, wref(b.u32(0)))
			}
			ret = []any{v, ws, bs, tg.state()}
		case 3:
			// The sets of the drawables of the meters: the types of the things (of their flags at
			// 120 of the drawables: of the bits 0x40000000 and 0x80000000, or small, the results of
			// the sets being the flags of the bit 0x40000000, as pointers), the inventory (of drawables of the types at 108: of the types
			// of things, of none, past them, or random; of the counts at 140), the types of the
			// ammo (of the same ones), and the drawable of the meter (random).
			for i := range things {
				cl.Things.TypeByInd(i + 1).ObjFlags = object.Flags([]uint32{0, 0x40000000, 0x80000000, 0xC0000000, r.Uint32() & 0xFFFF}[r.IntN(5)])
			}
			typ := func() uint32 {
				return []uint32{0, 1, 2, 3, 4, 5, 6, r.Uint32()}[r.IntN(8)]
			}
			for i := range grid {
				grid[i] = 0
			}
			for c := 0; c < 84; c++ {
				if r.IntN(3) != 0 {
					continue
				}
				cell := grid[148*c : 148*(c+1)]
				d := drs[r.IntN(len(drs))]
				d.set32(108, typ())
				cell.setPtr(0, d)
				cell.set8(140, []uint8{0, 1, 2, 3, 0xFF, uint8(r.Uint32())}[r.IntN(6)])
			}
			for _, v := range ammo {
				v.set32(0, typ())
			}
			for _, v := range counts {
				v.set16(0, uint16(r.Uint32()))
			}
			for off := 0; off+4 <= len(meter); off += 4 {
				meter.set32(off, r.Uint32())
			}
			v := uint32(uintptr(ctest_sub_472310()))
			var cs []any
			for _, c := range counts {
				cs = append(cs, c.u16(0))
			}
			// (Of the pointer to the drawable, and of its draw function at 300 of the default one of
			// the types: of the addresses of the build, as marks.)
			m := cmem(meter.clone())
			if m.u32(0) == meterDr {
				m.set32(0, 0xDDDDDDDD)
			}
			if m.u32(20+300) == drawDefault {
				m.set32(20+300, 0xDFDFDFDF)
			}
			ret = []any{v, cs, []byte(m)}
		default:
			// The removes of the items of the inventory: the lists (of 0 to 3 drawables each, of
			// their ids at 128 (of few ones, of duplicates), their flags at 112 (of the bit 0x1000
			// or not), their types at 108 (of the weapons, none, or others)), the windows (of the
			// bars 5 and 6, of flags, or none), the grid (of cells of drawables of the weapons, of
			// the ids of their stacks (of the ids, or of the net codes, below 0x8000, of the equips
			// and the reports of the secondary weapons), of the counts at 140), the item (of an id
			// or not: of none of the ids in the cell past the grid, which the finds of the items
			// read), the weapon (of the drawable of the item, of another one, or none), and the cell
			// of the secondary weapon (of the grid or none).
			tg.g.ValXXX = r.IntN(2)
			for i := 0; i < 3; i++ {
				tg.add(nil, 0, []uint32{0, 0x10, 0x10, 0x8, 0x18}[r.IntN(5)])
			}
			win := func() uint32 {
				if k := r.IntN(4); k < len(tg.wins) {
					return uint32(uintptr(tg.wins[k].C()))
				}
				return 0
			}
			for i := 0; i < 7; i++ {
				arr.set32(20*i, win())
			}
			id := func() uint32 {
				return []uint32{ids[0], ids[1], ids[2], ids[3], r.Uint32()}[r.IntN(5)]
			}
			for _, d := range drs {
				d.set32(368, 0)
				d.set32(372, 0)
				d.set32(128, []uint32{id(), uint32(r.IntN(0x8000)), 0x8000, r.Uint32()}[r.IntN(4)])
				d.set32(112, []uint32{0, 0x1000, 0x20000000, 0x400000, r.Uint32()}[r.IntN(5)])
				d.set32(108, []uint32{wtypes[r.IntN(len(wtypes))], wtypes[r.IntN(len(wtypes))], uint32(r.IntN(100)), r.Uint32()}[r.IntN(4)])
			}
			next := 0
			for k := 0; k < 9; k++ {
				lists.set32(4*k, 0)
				var prev cmem
				for i := r.IntN(4); i > 0 && next < len(drs); i-- {
					d := drs[next]
					next++
					d.set32(128, id())
					if prev == nil {
						lists.setPtr(4*k, d)
					} else {
						prev.setPtr(368, d)
						d.setPtr(372, prev)
					}
					prev = d
				}
			}
			for i := range grid {
				grid[i] = 0
			}
			var cells []cmem
			for c := 0; c < 84; c++ {
				if r.IntN(4) != 0 {
					continue
				}
				cell := grid[148*c : 148*(c+1)]
				cell.setPtr(0, drs[r.IntN(len(drs))])
				n := []int{1, 1, 2, 3, 0}[r.IntN(5)]
				cell.set8(140, uint8(n))
				for k := 0; k < 4; k++ {
					cell.set32(4+4*k, []uint32{id(), id(), uint32(r.IntN(0x8000))}[r.IntN(3)])
				}
				cell.set32(132, 0xEE)
				cell.set32(136, 0xEE)
				cells = append(cells, cell)
			}
			a1 := int32(id())
			// The drawable that the remove takes (of the first of the id in the lists).
			var first uint32
			for k := 0; k < 9 && first == 0; k++ {
				for p := lists.u32(4 * k); p != 0; p = cmemAt(unsafe.Pointer(uintptr(p)), ctestDrawableSize).u32(368) {
					if cmemAt(unsafe.Pointer(uintptr(p)), ctestDrawableSize).u32(128) == uint32(a1) {
						first = p
						break
					}
				}
			}
			weapon.set32(0, []uint32{first, first, 0, uint32(drs[r.IntN(len(drs))].addr(0))}[r.IntN(4)])
			// (Of a bow or a crossbow for the drawable of the remove, of a quiver for the item of
			// the cell of the secondary weapon, and of a cell of no items, which the resets of the
			// cells of the secondary weapons (sub_4619F0) leave, more often.)
			if first != 0 && r.IntN(3) == 0 {
				cmemAt(unsafe.Pointer(uintptr(first)), ctestDrawableSize).set32(108, wtypes[2+r.IntN(2)])
			}
			alt.set32(0, 0)
			if len(cells) > 0 && r.IntN(3) != 0 {
				c := cells[r.IntN(len(cells))]
				alt.set32(0, uint32(c.addr(0)))
				if r.IntN(2) == 0 {
					cmemAt(unsafe.Pointer(uintptr(c.u32(0))), ctestDrawableSize).set32(108, wtypes[1])
				}
				if r.IntN(3) == 0 {
					c.set8(140, 0)
				}
			}
			altPrev.set32(0, r.Uint32())
			lastID.set32(0, r.Uint32())
			cur.set32(0, 0x77)
			cur.set32(4, 0x88)
			v := ctest_sub_4624D0(a1)
			var ls []any
			for k := 0; k < 9; k++ {
				ls = append(ls, mems.ref(lists.u32(4*k)))
			}
			for _, d := range drs {
				ls = append(ls, mems.ref(d.u32(368)), mems.ref(d.u32(372)), d.u32(128))
			}
			var gs []any
			for c := 0; c < 84; c++ {
				cell := grid[148*c : 148*(c+1)]
				gs = append(gs, mems.ref(cell.u32(0)), cell.u32(4), cell.u32(132), cell.u32(136), cell[140])
			}
			ret = []any{v, ls, gs, mems.ref(weapon.u32(0)), mems.ref(alt.u32(0)), altPrev.u32(0), lastID.u32(0),
				mems.ref(cur.u32(0)), cur.u32(4), unsetC4(nl.take()), unsetC4(net.sent()), tg.state()}
		}
		res = append(res, ret, append([]any(nil), calls...))
	}
	require.Equal(t, "dc25dfaa9ed9cfc3d6ce63057534c50aeb1ef215", hashResults(res...))
}
