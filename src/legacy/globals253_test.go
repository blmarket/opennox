package legacy

import (
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/audio/ail"
	"github.com/opennox/opennox/v1/client/audio/dialog"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/interp"
)

// Unit tests of C functions of the closes of the shop, the frees of all the channels of the audio,
// and the draws of the particles of the screen of the books, the cancels of the effects of the
// summons and the points of the plasma. The expected values are those of the original C code.

// testClient253 is a test client (of a client of the server and the GUI of the test, of the types
// of things of the test, and of a viewport of C memory) of its loads of the sprites and its deletes
// of the sprites and of the static sprites.
type testClient253 struct {
	Client
	c      *client.Client
	vp     *noxrender.Viewport
	load   func(thingInd int, pos image.Point) *client.Drawable
	del    func(dr *client.Drawable)
	static func(dr *client.Drawable)
}

func (c *testClient253) Cli() *client.Client { return c.c }

func (c *testClient253) Viewport() *noxrender.Viewport { return c.vp }

func (c *testClient253) Nox_xxx_spriteLoadAdd_45A360_drawable(thingInd int, pos image.Point) *client.Drawable {
	return c.load(thingInd, pos)
}

func (c *testClient253) Nox_xxx_spriteDelete_45A4B0(dr *client.Drawable) int {
	c.del(dr)
	return 7
}

func (c *testClient253) Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr *client.Drawable) {
	c.static(dr)
}

func TestShopCloseChannelFreesFxDraws(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	cl := &client.Client{GUI: tg.g, Server: s}
	// (Of the free of the types of things at the end of the test.)
	testThingTypesNamed(t, cl)
	// The heads of the lists 3 and 4 of the drawables of the client (of the sprites added), and of
	// the list 1 (of the drawables of the cancels of the summons).
	objs := reflect.ValueOf(&cl.Objs).Elem()
	head := func(name string) **client.Drawable {
		return (**client.Drawable)(unsafe.Pointer(objs.FieldByName(name).UnsafeAddr()))
	}
	heads := []**client.Drawable{head("list3"), head("List4"), &cl.Objs.List1}
	t.Cleanup(func() {
		for _, h := range heads {
			*h = nil
		}
	})
	names := []string{"SummonEffect", "BlueSpark", "CyanSpark", "Spark", "OtherA", "OtherB"}

	// The globals of the shop: its window (dword_5d4594_1098576), its flags (1098624 and 1098628),
	// its strings (1098596 and 1098600), the string of its dialogs (1098604, of the memory map
	// around 1098608 too), its flag of the sells (1098616), the grid of the sprites of its scrolls
	// (of 6 rows of 10 cells of 140 bytes at 1098636, and the words around it) and its scroll.
	shopWin := cvar(ctestvar_dword_5d4594_1098576()).restored(t)
	shopVars := []cmem{
		cvar(ctestvar_dword_5d4594_1098624()).restored(t),
		cvar(ctestvar_dword_5d4594_1098628()).restored(t),
		cvar(ctestvar_dword_5d4594_1098596()).restored(t),
		cvar(ctestvar_dword_5d4594_1098600()).restored(t),
		cvar(ctestvar_dword_5d4594_1098604()).restored(t),
		cvar(ctestvar_dword_5d4594_1098616()).restored(t),
	}
	shopMem := cmemmap(0x5D4594, 1098600, 32).restored(t)
	grid := cmemmap(0x5D4594, 1098632, 8400+8).restored(t)
	scroll := cvar(ctestvar_dword_5d4594_1107036()).restored(t)
	// The dialogs (new ones, of each seed, of their state in Go memory).
	var (
		enabled, state, flag, fallback, inited, w830860 uint32
		drv                                             ail.Driver
		tgs                                             [4]interp.TimerGroup
	)
	sm := strman.New()
	oldDialogs := Dialogs
	t.Cleanup(func() { Dialogs = oldDialogs })
	newDialog := func() *dialog.Dialog {
		return dialog.NewDialog("dialog", &enabled, &state, &flag, &fallback, &inited, &drv, &w830860,
			func() *strman.StringManager { return sm }, &tgs[0], &tgs[1], &tgs[2], &tgs[3],
			func() string { return "" }, nil, nil, nil, nil, func(uint32) {}, func() uint32 { return 0 })
	}
	// The audio (at dword_587000_155144: of its list of the channels at 12, and its lock count at
	// 24), and the callbacks of the tests (of the batch 226), as their ids.
	audio := cvar(ctestvar_dword_587000_155144()).restored(t)
	t.Cleanup(func() { ctest226Reset([20]int32{}, 0, 0, 0) })
	funcs := make(map[uint32]uint32)
	cbs := make([]uint32, 20)
	for i := range cbs {
		cbs[i] = uint32(uintptr(ctest226Callback(i)))
		funcs[cbs[i]] = 0xC0000000 | uint32(i)
	}
	// The particles of the screen: their class, their list (of its head and its tail), and the
	// colors of their kinds (from 806004 to 806040), and their draw (of no value of its address, of
	// the build).
	particles := cvar(ctestvar_nox_alloc_screenParticles_806044()).restored(t)
	partHead := cvar(ctestvar_nox_screenParticles_head()).restored(t)
	partTail := cvar(ctestvar_dword_5d4594_806052()).restored(t)
	colors := cmemmap(0x5D4594, 806004, 40).restored(t)
	partDraw := uint32(uintptr(ctestfn_nox_client_screenParticleDraw_489700()))
	// The types of the sprites of the summons (at 1313744) and of their sparks (in
	// dword_5d4594_1313740).
	summonType := cmemmap(0x5D4594, 1313744, 4).restored(t)
	blueType := cvar(ctestvar_dword_5d4594_1313740()).restored(t)
	// The points of the plasma (of 3 rows of 30 points of 28 bytes at 1313884, and the memory
	// around them, of the type of its sparks at 1316416), and the index of the next point.
	plasma := cmemmap(0x5D4594, 1313800, 1316420-1313800).restored(t)
	plasmaIdx := cvar(ctestvar_dword_5d4594_1316412()).restored(t)

	var (
		rnd   = newTestRand(0)
		calls []any
		mems  testMems
		next  int
		snap  func() any
	)
	// The blocks of the tests: the sprites loaded (of 60), the drawables of the list 1 (of 6), the
	// viewport, and the points of the plasma.
	var blocks, drs []cmem
	for i := 0; i < 60; i++ {
		b := newCmem(t, ctestDrawableSize)
		blocks = append(blocks, b)
		mems = append(mems, b)
	}
	for i := 0; i < 6; i++ {
		b := newCmem(t, ctestDrawableSize)
		drs = append(drs, b)
		mems = append(mems, b)
	}
	vp := newCmem(t, int(unsafe.Sizeof(noxrender.Viewport{})))
	pt1, pt2, row := newCmem(t, 8), newCmem(t, 8), newCmem(t, 4)
	mems = append(mems, vp, pt1, pt2, row)
	nmems := len(mems)
	ref := func(v uint32) uint32 {
		if id, ok := funcs[v]; ok {
			return id
		}
		return mems.ref(v)
	}
	// The loads of the sprites (of the next block, of the last one again past them, or none), and
	// the deletes (of the state at their calls, of the case).
	tc := &testClient253{c: cl, vp: (*noxrender.Viewport)(vp.ptr(0))}
	tc.load = func(thingInd int, pos image.Point) *client.Drawable {
		calls = append(calls, "load", thingInd, pos.X, pos.Y)
		if rnd.IntN(5) == 0 {
			calls = append(calls, -1)
			return nil
		}
		if next >= len(blocks) {
			calls = append(calls, -2)
			return (*client.Drawable)(blocks[len(blocks)-1].ptr(0))
		}
		calls = append(calls, next)
		next++
		return (*client.Drawable)(blocks[next-1].ptr(0))
	}
	tc.del = func(dr *client.Drawable) {
		calls = append(calls, "delete", mems.ref(uint32(uintptr(unsafe.Pointer(dr)))), next, snap())
	}
	tc.static = func(dr *client.Drawable) {
		calls = append(calls, "static", mems.ref(uint32(uintptr(unsafe.Pointer(dr)))), next, snap())
	}
	oldClient := GetClient
	GetClient = func() Client { return tc }
	t.Cleanup(func() { GetClient = oldClient })
	// sparks are the fields of the sprites loaded (of their sparks).
	sparks := func() []any {
		var res []any
		for _, b := range blocks[:next] {
			res = append(res, b.u32(432), b.u32(436), b.u32(440), b.u32(444), b.u32(448), b[296], b[299], b.u16(104))
		}
		return res
	}
	coord := func() uint32 {
		return []uint32{0, 1, 0xFFFFFFFF, 0x7FFFFFFF, 0x80000000, 0xFFFF, 0x10000, uint32(rnd.IntN(6000)),
			uint32(int32(rnd.IntN(200)) - 100), rnd.Uint32()}[rnd.IntN(10)]
	}

	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd = newTestRand(seed)
		tg.reset()
		resetTestServer(s)
		s.Rand.Other.Reset(int(seed))
		s.SetFrame([]uint32{0, 1, 3, 4, 5, 7, 8, 12, 0xFFFFFFFF, 0xFFFFFFFB, 0x7FFFFFFF, uint32(rnd.IntN(10000)), rnd.Uint32()}[rnd.IntN(13)])
		calls, next = calls[:0], 0
		mems = mems[:nmems]
		snap = func() any { return nil }
		for _, h := range heads {
			*h = nil
		}
		// The types of things (of all the names, of all but one, or of a random part of them, in
		// a random order).
		nm := append([]string(nil), names...)
		switch rnd.IntN(4) {
		case 0:
			i := rnd.IntN(len(nm))
			nm = append(nm[:i:i], nm[i+1:]...)
		case 1:
			var part []string
			for _, name := range nm {
				if rnd.IntN(3) != 0 {
					part = append(part, name)
				}
			}
			nm = part
		}
		rnd.Shuffle(len(nm), func(i, j int) { nm[i], nm[j] = nm[j], nm[i] })
		setThingTypes247(t, cl, nm)
		// The drawables of the list 1, the viewport and the points (of random words).
		for _, b := range append(append([]cmem(nil), drs...), vp, pt1, pt2, row) {
			for off := 0; off+4 <= len(b); off += 4 {
				b.set32(off, rnd.Uint32())
			}
		}
		k := rnd.IntN(5)
		var ret any
		switch k {
		case 0:
			// The close of the shop: the windows (of flags, of children, some stacked or focused),
			// the window of the shop (of one of them, or none), the cells of the grid (of none, of
			// a block, or of a small word: of 4096 and up, the Go runtime rejecting pointers of
			// small ints in the frames of the stacks it copies, of the deletes of the sprites), the
			// scroll, the dialog (of a file to play or none), and the globals of the shop (of
			// random words). The deletes of the sprites record the state of the dialog, the windows
			// and the globals at their calls.
			n := 1 + rnd.IntN(3)
			for i := 0; i < n; i++ {
				tg.add(nil, 0, []uint32{0, 0x10, 0x8, 0x18, 0x1, 0x20}[rnd.IntN(6)])
			}
			for i := rnd.IntN(4); i > 0; i-- {
				tg.add(tg.wins[rnd.IntN(len(tg.wins))], 0, []uint32{0, 0x8, 0x10}[rnd.IntN(3)])
			}
			for i := 0; i < n; i++ {
				if rnd.IntN(3) == 0 {
					tg.wins[i].StackPush()
				}
			}
			if rnd.IntN(2) == 0 {
				tg.g.Focus(tg.wins[rnd.IntN(len(tg.wins))])
			}
			shopWin.set32(0, 0)
			if i := rnd.IntN(len(tg.wins) + 1); i < len(tg.wins) {
				shopWin.set32(0, uint32(uintptr(tg.wins[i].C())))
			}
			for i := range grid {
				grid[i] = uint8(rnd.Uint32())
			}
			for c := 0; c < 60; c++ {
				off := 4 + 140*c
				switch rnd.IntN(4) {
				case 0:
					grid.set32(off, 0)
				case 1:
					grid.setPtr(off, blocks[rnd.IntN(len(blocks))])
				default:
					grid.set32(off, rnd.Uint32()&0xFFFF|0x1000)
				}
			}
			scroll.set32(0, rnd.Uint32())
			enabled = 1
			d := newDialog()
			Dialogs = d
			if rnd.IntN(2) == 0 {
				d.PlayFile("shop.wav", rnd.IntN(101))
			}
			for _, v := range shopVars {
				v.set32(0, []uint32{0, 1, 2, 4, rnd.Uint32()}[rnd.IntN(5)])
			}
			for i := 0; i < len(shopMem); i += 4 {
				shopMem.set32(i, rnd.Uint32())
			}
			vars := func() []any {
				out := []any{tg.ref(shopWin.u32(0))}
				for _, v := range shopVars {
					out = append(out, v.u32(0))
				}
				return append(out, shopMem.clone())
			}
			snap = func() any { return []any{d.FileToRead(), tg.state(), vars()} }
			v := ctest_sub_478F80()
			ret = []any{v, d.FileToRead(), tg.state(), vars(), hashResults(grid.clone()), scroll.u32(0)}
		case 1:
			// The frees of all the channels of the audio (of up to 4, of memory the C code frees) of
			// its list (at 12), of its lock count (at 24, of the sign): of their removals of the
			// list (of the lock count) and their frees (of no voices), of their drivers (at 20, of
			// two, of blocks of 128 bytes at 16, of their definitions at 12, of their functions at
			// 32: of the callbacks, which log the channels, and poke their drivers or indexes; and
			// of their counts at 16) and their indexes (at 24, of the slots of the drivers in
			// their blocks: -10 to 21, but -3, of the definition).
			head := newCmem(t, 28)
			drvs := []cmem{newCmem(t, 128), newCmem(t, 128)}
			defs := []cmem{newCmem(t, 40), newCmem(t, 40)}
			mems = append(mems, head, drvs[0], drvs[1], defs[0], defs[1])
			for _, m := range []cmem{head, drvs[0], drvs[1], defs[0], defs[1]} {
				for off := 0; off+4 <= len(m); off += 4 {
					m.set32(off, rnd.Uint32())
				}
			}
			for i, d := range drvs {
				d.setPtr(16+12, defs[i])
				if rnd.IntN(4) == 0 {
					d.setPtr(16+12, defs[0])
				}
				d.set32(16+16, []uint32{0, 0, 1, 2, 3, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF, rnd.Uint32()}[rnd.IntN(9)])
			}
			for _, d := range defs {
				d.set32(32, cbs[rnd.IntN(20)])
			}
			idx := func() uint32 {
				return uint32([]int32{0, 1, 2, 15, 21, -1, -2, -4, -10, int32(rnd.IntN(22))}[rnd.IntN(10)])
			}
			ctest_nox_common_list_clear_425760((*nox_list_item_t)(head.ptr(12)))
			var chs []cmem
			for i := rnd.IntN(5); i > 0; i-- {
				ch := newOwned(312)
				for off := 0; off+4 <= len(ch); off += 4 {
					ch.set32(off, rnd.Uint32())
				}
				ch.set32(20, uint32(drvs[rnd.IntN(2)].addr(16)))
				ch.set32(24, idx())
				ctest_nox_common_list_clear_425760((*nox_list_item_t)(ch.ptr(200)))
				chs = append(chs, ch)
				mems = append(mems, ch)
			}
			for i := len(chs) - 1; i >= 0; i-- {
				ctest_sub_425900(head.ptr(12), chs[i].ptr(0))
			}
			head.set32(24, []uint32{0, 0, 1, 2, 0x7FFFFFFF, 0x80000000, 0x80000001, 0xFFFFFFFF, 0xFFFFFFFE, 0xFFFFFFFD,
				uint32(rnd.IntN(10)), rnd.Uint32()}[rnd.IntN(12)])
			audio.setPtr(0, head)
			var rets [20]int32
			for i := range rets {
				rets[i] = int32(rnd.Uint32())
			}
			var off, val uint32
			switch rnd.IntN(4) {
			case 0:
				off, val = 20, uint32(drvs[rnd.IntN(2)].addr(16))
			case 1:
				off, val = 24, idx()
			}
			ctest226Reset(rets, 28, off, val)
			v := ctest_sub_4875F0()
			// The logs of the callbacks (of the words of the channels: of their links at 0 and 4
			// and their drivers as refs), and the words of the audio (of its list at 12 as refs)
			// and of the drivers (of their definitions as refs): the other words are of random
			// values, which may be of the addresses of the blocks.
			n, log := ctest226Log()
			lg := []any{n}
			for _, l := range log {
				w := []uint32{l[0], ref(l[1])}
				for j := 2; j < 9; j++ {
					if v := l[j]; j == 2 || j == 3 || j == 7 {
						w = append(w, ref(v))
					} else {
						w = append(w, v)
					}
				}
				lg = append(lg, w)
			}
			var words []uint32
			for i, m := range []cmem{head, drvs[0], drvs[1]} {
				for off := 0; off+4 <= len(m); off += 4 {
					if v := m.u32(off); i == 0 && off >= 12 && off <= 20 || i > 0 && off == 28 {
						words = append(words, ref(v))
					} else {
						words = append(words, v)
					}
				}
			}
			ret = []any{len(chs), v, head.u32(24), words, lg}
		case 2:
			// The particles of the screen of the books: of a class (of few objects, of their reuses
			// from the tail of the list, or of enough of them for all, or of none), of the kinds
			// (of 0 to 4, or others), of the positions, the ranges (of none of -1: the random
			// numbers of the server divide by 0 of a range of 0), the axes and the directions.
			partHead.set32(0, 0)
			partTail.set32(0, 0)
			particles.set32(0, 0)
			if rnd.IntN(8) != 0 {
				h := newTestClass(t, 52, []int{1, 2, 7, 99, 100, 101, 120}[rnd.IntN(7)])
				particles.set32(0, uint32(uintptr(h)))
			}
			for i := 0; i < len(colors); i += 4 {
				colors.set32(i, rnd.Uint32())
			}
			rng := func() int32 {
				return []int32{0, 1, 2, 135, 166, 271, -2, 0x7FFFFFFF, -0x80000000, int32(rnd.IntN(300)), int32(rnd.Uint32() | 1<<31)}[rnd.IntN(11)]
			}
			a1 := []int32{0, 1, 2, 3, 4, -1, 5, int32(rnd.Uint32())}[rnd.IntN(8)]
			a6 := []int32{1, 2, 2, 0, 3, int32(rnd.Uint32())}[rnd.IntN(6)]
			a7 := []int32{1, 2, 2, 0, -1, int32(rnd.Uint32())}[rnd.IntN(6)]
			a2, a3, a4, a5 := int32(coord()), int32(coord()), rng(), rng()
			v := ctest_nox_xxx_draw_499E70(a1, a2, a3, a4, a5, a6, a7)
			var ps []any
			last := uint32(0)
			for p := partHead.u32(0); p != 0 && len(ps) < 400; {
				m := cmemAt(unsafe.Pointer(uintptr(p)), 52)
				w := []any{m.u32(0) == partDraw}
				for off := 4; off <= 40; off += 4 {
					w = append(w, m.u32(off))
				}
				ps = append(ps, w)
				last = p
				p = m.u32(44)
			}
			ret = []any{a1, a6, a7, v, len(ps), ps, partTail.u32(0) == last}
		case 3:
			// The cancel of the summon a1 (of the sign: none of the negative ones match, of the
			// promotions of the C code): the types of the summons and of their sparks (to load
			// them, of the types, or random ones), and the drawables of the list 1 (of up to 6, by
			// 368: of their types at 108, of the type of the summons or not, their summons at 438,
			// of a1 or not, their positions at 12 and their sprites at 432, of a block, of the
			// drawables, of none or of small words).
			summonInd := uint32(cl.Things.IndByID("SummonEffect"))
			blueInd := uint32(cl.Things.IndByID("BlueSpark"))
			summonType.set32(0, []uint32{0, 0, summonInd, blueInd, uint32(rnd.IntN(8)), rnd.Uint32()}[rnd.IntN(6)])
			blueType.set32(0, []uint32{0, 0, blueInd, summonInd, uint32(rnd.IntN(8)), rnd.Uint32()}[rnd.IntN(6)])
			want := summonType.u32(0)
			if want == 0 {
				want = summonInd
			}
			a1 := []int16{0, 1, 2, -1, 0x7FFF, -0x8000, int16(rnd.IntN(10)), int16(rnd.Uint32())}[rnd.IntN(8)]
			n := rnd.IntN(7)
			for i, d := range drs {
				d.set32(368, 0)
				if i+1 < n {
					d.setPtr(368, drs[i+1])
				}
				d.set32(108, []uint32{want, want, want, summonInd, blueInd, uint32(rnd.IntN(8)), rnd.Uint32()}[rnd.IntN(7)])
				d.set16(438, []uint16{uint16(a1), uint16(a1), uint16(a1) + 1, uint16(a1) - 1, uint16(a1) & 0x7FFF,
					uint16(rnd.IntN(10)), uint16(rnd.Uint32())}[rnd.IntN(7)])
				d.set32(12, coord())
				d.set32(16, coord())
				switch rnd.IntN(4) {
				case 0:
					d.set32(432, 0)
				case 1:
					d.setPtr(432, blocks[rnd.IntN(len(blocks))])
				case 2:
					d.setPtr(432, drs[rnd.IntN(len(drs))])
				default:
					d.set32(432, rnd.Uint32()&0xFFFF|0x1000)
				}
			}
			if n > 0 {
				cl.Objs.List1 = (*client.Drawable)(drs[0].ptr(0))
			}
			snap = func() any { return []any{summonType.u32(0), blueType.u32(0)} }
			ctest_sub_4B7EE0(a1)
			ret = []any{a1, n, summonType.u32(0), blueType.u32(0), sparks()}
		default:
			// The point of the plasma: the points a1 and a2, the row a3 (of the points stored in
			// the table, at the index from dword_5d4594_1316412: of the bounds of the table and
			// past them by one), the type of the sparks (to load, of the type, or random), the
			// viewport (of random words), and the frame of the sparks (of the bit 4).
			for i := 0; i < len(plasma); i += 4 {
				plasma.set32(i, rnd.Uint32())
			}
			cyanInd := uint32(cl.Things.IndByID("CyanSpark"))
			plasma.set32(1316416-1313800, []uint32{0, 0, cyanInd, uint32(rnd.IntN(8)), rnd.Uint32()}[rnd.IntN(5)])
			v3 := []int32{0, 1, 2, 2, -1, 3, int32(rnd.IntN(3))}[rnd.IntN(7)]
			total := []int32{0, 1, 28, 29, 30, 59, 60, 88, 89, -1, int32(rnd.IntN(90))}[rnd.IntN(11)]
			plasmaIdx.set32(0, uint32(total-30*v3))
			row.set32(0, uint32(v3))
			for i := 0; i < 2; i++ {
				pt1.set32(4*i, coord())
				pt2.set32(4*i, coord())
			}
			before := plasma.clone()
			v := ctest_sub_4BA8B0((*int2)(pt1.ptr(0)), (*int2)(pt2.ptr(0)), row.ptr(0))
			var diffs []any
			for i := 0; i < len(plasma); i += 4 {
				if w := plasma.u32(i); w != cmem(before).u32(i) {
					diffs = append(diffs, i, w)
				}
			}
			ret = []any{v3, total, v, diffs, plasmaIdx.u32(0), sparks()}
		}
		res = append(res, k, ret, append([]any(nil), calls...), s.Rand.Other.Int(0, 1<<30))
	}
	require.Equal(t, "f200278599a55b37647155f6e486457e21ad49a0", hashResults(res...))
}
