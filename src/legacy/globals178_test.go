package legacy

import (
	"image"
	"testing"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the masks of the disabled spells, the flags of the CTF (their
// window and tooltips), the tooltips of the balls, and the init of the dialog of the amounts of
// items. The expected values are those of the original C code.

// testRender178 is a renderer of the test client that records its draws of rectangles and images
// (of no bag: of the images as none).
type testRender178 struct {
	Render2
	calls *[]any
	bag   *noxrender.RenderSprites
}

func (r *testRender178) DrawRectFilledAlpha(x, y, w, h int) {
	*r.calls = append(*r.calls, "rect", x, y, w, h)
}

func (r *testRender178) DrawImageAt(img *noxrender.Image, pos image.Point) {
	*r.calls = append(*r.calls, "image", img == nil, pos)
}

func (r *testRender178) GetBag() *noxrender.RenderSprites { return r.bag }

// testClient178 is a test client of the renderer.
type testClient178 struct {
	*testClient
	r *testRender178
}

func (c *testClient178) R2() Render2 { return c.r }

func TestSpellMasksCtfBallsAmountInit(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	GetClient().Cli().Server = s
	// The functions of Go that the C code calls, of their calls.
	var calls []any
	rc := &testClient178{testClient: GetClient().(*testClient), r: &testRender178{calls: &calls, bag: &noxrender.RenderSprites{}}}
	oldClient, oldFile, oldImg := GetClient, Nox_new_window_from_file, Nox_xxx_gLoadImg
	GetClient = func() Client { return rc }
	// The window of the files (of none, or of the test).
	var winFile *gui.Window
	Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
		calls = append(calls, "file", name, fnc != nil)
		return winFile
	}
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "load", name)
		return nil
	}
	t.Cleanup(func() { GetClient, Nox_new_window_from_file, Nox_xxx_gLoadImg = oldClient, oldFile, oldImg })
	// The spells of the indexes 1 to 137.
	var ids []spell.ID
	for id := spell.ID(1); id <= 137; id++ {
		ids = append(ids, id)
	}
	defs := setTestSpells(t, s, ids...)
	t.Cleanup(func() { s.Spells.AllowAll = false })
	// The window of the flags of the CTF, its flag as modal (at 1045608), their states (at 1045612,
	// of 1045611 + 0 to 255 set), the image of their borders (at 1045632), the window of the ball
	// and its state (at 1045644).
	ctf := cvar(ctestvar_dword_5d4594_1045604()).restored(t)
	ctfMem := cmemmap(0x5D4594, 1045608, 260).restored(t)
	ball := cvar(ctestvar_dword_5d4594_1045636()).restored(t)
	// The dialog of the amounts of items, its item, its fields, its rectangles and images (at
	// 1319108 to 1319228), and the sizes of the screen.
	dialog := cvar(ctestvar_nox_gui_itemAmount_dialog_1319228()).restored(t)
	item := cvar(ctestvar_nox_gui_itemAmount_item_1319256()).restored(t)
	amountVals := []cmem{
		cvar(ctestvar_dword_5d4594_1319232()).restored(t),
		cvar(ctestvar_dword_5d4594_1319236()).restored(t),
		cvar(ctestvar_dword_5d4594_1319264()).restored(t),
	}
	amountMem := cmemmap(0x5D4594, 1319108, 120).restored(t)
	width := cvar(ctestvar_nox_win_width()).restored(t)
	height := cvar(ctestvar_nox_win_height()).restored(t)
	nullsub := uint32(uintptr(ctestfn_nullsub_22()))
	// The draws and the functions of the windows of the tests, of their calls.
	draw := func(win *gui.Window, _ *gui.WindowData) int {
		calls = append(calls, "draw", tg.refWin(win))
		return 0
	}
	fnc93 := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		calls = append(calls, "93", tg.refWin(win), ev.EventCode())
		return gui.RawEventResp(7)
	}
	tips := func() []any {
		var res []any
		for _, w := range tg.wins {
			res = append(res, w.DrawData().Tooltip())
		}
		return res
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		tg.g.ValXXX = r.IntN(2)
		calls, winFile = nil, nil
		// newWin adds a window of the id (of the parent, if any) of random flags (and its field 0
		// at 36), of the draw and the function of the test, of a tooltip.
		newWin := func(parent *gui.Window, id uint) *gui.Window {
			tg.add(parent, id, []uint32{0, 0x8, 0x20, 0x28, 0x10, 0x30, 0x1}[r.IntN(7)])
			w := tg.wins[len(tg.wins)-1]
			w.SetDraw(draw)
			w.SetFunc93(fnc93)
			w.DrawData().SetTooltip(nil, "tip")
			cmemAt(w.C(), 40).set32(36, uint32(r.IntN(8)))
			return w
		}
		// newTree adds a window of the id, of the children of the ids (some of them, of random
		// parents among them), after some windows (of ids among them too).
		newTree := func(id uint, some bool, ids ...uint) *gui.Window {
			for i := 0; i < r.IntN(3); i++ {
				newWin(nil, ids[r.IntN(len(ids))])
			}
			root := newWin(nil, id)
			kids := []*gui.Window{root}
			for _, k := range r.Perm(len(ids)) {
				if some && r.IntN(4) == 0 {
					continue
				}
				par := root
				if r.IntN(3) == 0 {
					par = kids[r.IntN(len(kids))]
				}
				kids = append(kids, newWin(par, ids[k]))
			}
			return root
		}
		// fillCtf sets the bytes of the flags of the CTF to random values, of the flag as modal of
		// none or not.
		fillCtf := func() {
			for i := range ctfMem {
				ctfMem[i] = uint8(r.Uint32())
			}
			if r.IntN(3) == 0 {
				ctfMem.set32(0, 0)
			}
		}
		var ret any
		switch r.IntN(5) {
		case 0:
			// The spells (valid, enabled, of the flags of the classes, of the densities of the
			// seed), and the masks (of words of random values, and one after them).
			pv, pe := r.IntN(5), r.IntN(5)
			s.Spells.AllowAll = r.IntN(4) == 0
			for _, id := range ids {
				d := defs[id]
				d.Valid = r.IntN(4) < pv
				d.Enabled = r.IntN(4) < pe
				d.Def.Flags = things.SpellFlags([]uint32{0, 0x1000000, 0x2000000, 0x4000000, 0x7000000, 0x8000000, 0x80000, r.Uint32()}[r.IntN(8)])
			}
			a1 := newCmem(t, 24)
			for i := 0; i < 6; i++ {
				a1.set32(4*i, r.Uint32())
			}
			v := ctest_sub_454040(a1.ptr(0))
			ret = []any{testMems{a1}.ref(uint32(v)), a1.clone()}
		case 1:
			// The window of the flags (of the children of the ids 8811 to 8826, of some), or
			// none, and the flag and its state.
			fillCtf()
			ctf.set32(0, 0)
			if r.IntN(8) != 0 {
				var ids []uint
				for id := uint(8809); id <= 8828; id++ {
					ids = append(ids, id)
				}
				ctf.set32(0, uint32(uintptr(newTree(uint(r.IntN(3)), true, ids...).C())))
			}
			a1 := uint8([]int{1, 2, 3, 8, 15, 16, 0, 17, 18, r.IntN(256)}[r.IntN(10)])
			if r.IntN(2) == 0 {
				a1 = uint8(1 + r.IntN(16))
			}
			a2 := int8([]int{0, 1, 2, 0, 1, 2, 3, -1, -2, int(r.Uint32())}[r.IntN(10)])
			ctest_sub_455D80(a1, a2)
			ret = []any{ctfMem.clone(), tips()}
		case 2:
			// The window of the ball (of its image at 60), and its state.
			fillCtf()
			w := newTree(uint(r.IntN(3)), true, 1, 2)
			ball.set32(0, uint32(uintptr(w.C())))
			win := cmemAt(w.C(), 64)
			win.set32(60, r.Uint32())
			a1 := uint8([]int{0, 1, 2, 3, 4, 5, 0, 1, 2, 4, 255, r.IntN(256)}[r.IntN(12)])
			ctest_sub_456140(a1)
			ret = []any{ctfMem.clone(), win.u32(60), tips()}
		case 3:
			// The window of the flags (or a value), or none and the window of the file (of none, or
			// of the children of the ids 8811 to 8826).
			fillCtf()
			ctf.set32(0, 0)
			if r.IntN(4) == 0 {
				ctf.set32(0, []uint32{1, r.Uint32() | 1}[r.IntN(2)])
			}
			if r.IntN(4) != 0 {
				var ids []uint
				for id := uint(8811); id <= 8826; id++ {
					ids = append(ids, id)
				}
				winFile = newTree(uint(r.IntN(3)), false, ids...)
			}
			v := ctest_sub_455C30()
			ret = []any{v, tg.ref(ctf.u32(0)), ctfMem.clone(), tips()}
		default:
			// The window of the file (of none, or of the children of the ids 3601 to 3607, of
			// some of 3601, 3606 and 3607), the item (of its draw at 300), and the sizes.
			for i := range amountMem {
				amountMem[i] = uint8(r.Uint32())
			}
			for _, v := range amountVals {
				v.set32(0, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			}
			_ = r.Uint32()
			dialog.set32(0, 0)
			width.set32(0, uint32(r.IntN(2000)))
			height.set32(0, uint32(r.IntN(2000)))
			it := newCmem(t, 304)
			it.set32(300, nullsub)
			item.setPtr(0, it)
			if r.IntN(4) != 0 {
				winFile = newTree(uint(r.IntN(3)), false, 3602, 3603, 3604, 3605)
				for _, id := range []uint{3601, 3606, 3607} {
					if r.IntN(4) != 0 {
						newWin(winFile, id)
					}
				}
			}
			v := ctest_nox_gui_itemAmount_init_4BFEF0()
			ret = []any{v, tg.ref(dialog.u32(0)), tg.ref(amountVals[0].u32(0)), tg.ref(amountVals[1].u32(0)), amountVals[2].u32(0), amountMem.clone()}
		}
		res = append(res, ret, calls, tg.state())
		// The functions (of the events 6 and 3) and the draws of the windows (of the default one
		// as a panic, of the renderer of none of the GUI).
		calls = nil
		for _, w := range tg.wins {
			calls = append(calls, w.Func93(&gui.RawEvent{Event: 6}), w.Func93(&gui.RawEvent{Event: 3}))
			func() {
				defer func() {
					if recover() != nil {
						calls = append(calls, "default", tg.refWin(w))
					}
				}()
				w.Draw()
			}()
		}
		res = append(res, calls)
	}
	require.Equal(t, "2d82fe5ac9f3b186cc0811486a5b5c093d48985b", hashResults(res...))
}
