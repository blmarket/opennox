package legacy

import (
	"math/rand/v2"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
)

// Unit tests of C functions that hide, focus and destroy windows, and set flags and values of the
// children of windows (by their ids), of a GUI with no renderer. The expected values are those of
// the original C code.

// testClient is a client (of a GUI only) for GetClient.
type testClient struct {
	Client
	c *client.Client
}

func (c *testClient) Cli() *client.Client { return c.c }

// asClient makes the GUI the one of GetClient, until the end of the test.
func (tg *testGUI) asClient(t testing.TB) {
	old := GetClient
	c := &testClient{c: &client.Client{GUI: tg.g}}
	GetClient = func() Client { return c }
	t.Cleanup(func() { GetClient = old })
}

// focusable is a window function that takes the focus.
func focusable(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if f, ok := ev.(gui.WindowFocus); ok && bool(f) {
		return gui.RawEventResp(1)
	}
	return nil
}

// addTree adds a window (with random flags, focusable or not), with children of some of the ids
// (with random flags and values at 36), as an address.
func (tg *testGUI) addTree(r *rand.Rand, ids ...uint) uint32 {
	var fnc gui.WindowFunc
	if r.IntN(2) == 0 {
		fnc = focusable
	}
	root := tg.g.NewWindowRaw(nil, gui.StatusFlags([]uint32{0, 0x10, 0x8, 0x18}[r.IntN(4)]), 0, 0, 10, 10, fnc)
	tg.wins = append(tg.wins, root)
	for _, id := range ids {
		if r.IntN(4) == 0 {
			continue
		}
		tg.add(root, id, []uint32{0, 0x10, 0x8}[r.IntN(3)])
		w := tg.wins[len(tg.wins)-1]
		cmemAt(w.C(), 40).set32(36, uint32(r.IntN(8)))
	}
	return uint32(uintptr(root.C()))
}

// win is the window of the address p.
func (tg *testGUI) win(p uint32) *gui.Window {
	for _, w := range tg.wins {
		if uint32(uintptr(w.C())) == p {
			return w
		}
	}
	return nil
}

// words are the words of the windows, with the pointers to them as refs.
func (tg *testGUI) words() []uint32 {
	var mems testMems
	for _, w := range tg.wins {
		mems = append(mems, cmemAt(w.C(), int(unsafe.Sizeof(gui.Window{}))))
	}
	return mems.words()
}

func TestWindowsFocusChildren(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	g := func(p unsafe.Pointer, n int) cmem { return cvar(p, n).restored(t) }
	w1303452 := g(ctestvar_dword_5d4594_1303452())
	w1319060 := g(ctestvar_dword_5d4594_1319060())
	w1316972 := g(ctestvar_dword_5d4594_1316972())
	w1316708 := g(ctestvar_dword_5d4594_1316708())
	v1316712 := g(ctestvar_dword_5d4594_1316712())
	w1046504 := g(ctestvar_dword_5d4594_1046504())
	w1046516 := g(ctestvar_dword_5d4594_1046516())
	w1046520 := g(ctestvar_dword_5d4594_1046520())
	w1046492 := g(ctestvar_dword_5d4594_1046492())
	w1308088 := g(ctestvar_dword_5d4594_1308088())
	id1307792 := g(ctestvar_dword_5d4594_1307792())
	quit := g(ctestvar_nox_wnd_quitMenu_825760())
	black := g(ctestvar_nox_color_black_2650656())
	orange := g(ctestvar_nox_color_orange_2614256())
	w1193384 := g(ctestvar_dword_5d4594_1193384())
	w1308084 := g(ctestvar_dword_5d4594_1308084())
	m1307788 := cmemmap(0x5D4594, 1307788, 4).restored(t)
	colors := cmemmap(0x5D4594, 1307796, 96*2).restored(t)
	wins460 := []cmem{
		g(ctestvar_dword_5d4594_1049500()), g(ctestvar_dword_5d4594_1049504()), g(ctestvar_dword_5d4594_1049508()),
		g(ctestvar_dword_5d4594_1049512()), g(ctestvar_dword_5d4594_1049516()), g(ctestvar_dword_5d4594_1049520()),
		g(ctestvar_dword_5d4594_1049532()), cmemmap(0x5D4594, 1047928, 4).restored(t), g(ctestvar_dword_5d4594_1047932()),
	}
	slots := cmemmap(0x5D4594, 1048148, 1049684-1048148).restored(t)
	var res []any
	for seed := uint64(0); seed < 800; seed++ {
		r := newTestRand(seed)
		tg.reset()
		for i := 0; i < r.IntN(3); i++ {
			tg.addTree(r)
		}
		if len(tg.wins) > 0 && r.IntN(2) == 0 {
			tg.g.Focus(tg.wins[r.IntN(len(tg.wins))])
		}
		var ret any
		switch r.IntN(11) {
		case 0:
			w1303452.set32(0, tg.addTree(r, 1))
			ret = ctest_sub_49B6B0()
		case 1:
			w1319060.set32(0, tg.addTree(r)*uint32(r.IntN(2)))
			ret = ctest_sub_4BFC70()
		case 2:
			w1316972.set32(0, tg.addTree(r)*uint32(r.IntN(2)))
			ret = []any{tg.ref(uint32(ctest_sub_4BE610())), tg.ref(w1316972.u32(0))}
		case 3:
			w1316708.set32(0, tg.addTree(r)*uint32(r.IntN(2)))
			v1316712.set32(0, 0xEE)
			ret = []any{tg.ref(uint32(ctest_sub_4BDF30())), tg.ref(w1316708.u32(0))}
			res = append(res, v1316712.u32(0))
		case 4:
			w1046504.set32(0, tg.addTree(r, 10152, 10141))
			w1046516.set32(0, tg.addTree(r)*uint32(r.IntN(2)))
			w1046520.set32(0, tg.addTree(r)*uint32(r.IntN(2)))
			w1046492.set32(0, tg.addTree(r, 10122, 10183)*uint32(r.IntN(4)/3^1))
			ret = ctest_sub_457F30(int32(r.IntN(3)))
		case 5:
			w1308088.set32(0, tg.addTree(r, 761, 762, 790, 792))
			id1307792.set32(0, []uint32{761, 762, 790, 792, 5}[r.IntN(5)])
			if r.IntN(2) == 0 {
				tg.win(w1308088.u32(0)).StackPush()
			}
			m1307788.set32(0, 0xEEEE0000|uint32(r.IntN(100)))
			ret = tg.ref(uint32(uintptr(ctest_sub_4A72D0(uint16([]int{0, 5, 31, 32, 0x1234}[r.IntN(5)])))))
		case 6:
			w1308088.set32(0, tg.addTree(r, 761, 762, 790, 792))
			m1307788.set32(0, 0xEE)
			ret = tg.ref(uint32(uintptr(ctest_sub_4A7530(uint16(r.IntN(0x10000))))))
			res = append(res, m1307788.u32(0))
		case 7:
			quit.set32(0, tg.addTree(r, 9001, 9003, 9006)*uint32(r.IntN(4)/3^1))
			black.set32(0, 0x1111)
			orange.set32(0, 0x2222)
			ret = tg.ref(uint32(uintptr(ctest_sub_445FF0())))
		case 8:
			// (Its children 10028 and 10015 are there.)
			root := tg.addTree(r, 10031, 10016, 10017)
			for _, id := range []uint{10028, 10015} {
				tg.add(tg.win(root), id, 0)
				cmemAt(tg.wins[len(tg.wins)-1].C(), 40).set32(36, uint32(r.IntN(8)))
			}
			w1193384.set32(0, root)
			ctest_sub_489DC0()
		case 9:
			root := tg.addTree(r, 3, 4, 5, 6)
			ctest_sub_46AD20((*nox_window)(unsafe.Pointer(uintptr(root*uint32(r.IntN(4)/3^1)))), int32(2+r.IntN(3)), int32(3+r.IntN(4)), int32(r.IntN(2)))
		default:
			root := tg.addTree(r, 50, 60, 70)
			w1308084.set32(0, root)
			a1 := tg.addTree(r)
			a2 := int32(r.IntN(2))
			id := []uint32{60, 61}[r.IntN(2)]
			if a2 == 1 {
				// (Its child of the id + 10 is there, for when it finds the color.)
				id = []uint32{60, 40}[r.IntN(2)]
				tg.add(tg.win(root), uint(id+10), 0)
			}
			cmemAt(unsafe.Pointer(uintptr(a1)), 4).set32(0, id)
			for i := range colors {
				colors[i] = uint8(r.IntN(4))
			}
			a3 := newCmem(t, 3)
			for i := range a3 {
				a3[i] = uint8(r.IntN(4))
			}
			// (Past the colors, a ref to them: the address of the memory map is the one of the build.)
			p := uint32(uintptr(ctest_sub_4A61E0(unsafe.Pointer(uintptr(a1)), a2, a3.ptr(0))))
			if v := (testMems{cmemmap(0x5D4594, 1307796, 96*2+4)}).ref(p); v != p {
				ret = v
			} else {
				ret = tg.ref(p)
			}
		}
		if r.IntN(5) == 0 {
			// The windows of sub_460D50, at random.
			win := func() uint32 {
				if k := r.IntN(len(tg.wins) + 1); k < len(tg.wins) {
					return uint32(uintptr(tg.wins[k].C()))
				}
				return 0
			}
			for _, v := range wins460 {
				v.set32(0, win())
			}
			for off := 0; off < len(slots); off += 4 {
				slots.set32(off, 0)
			}
			for i := 0; i < 8; i++ {
				slots.set32(4*r.IntN(len(slots)/4), win())
			}
			ret = []any{ret, tg.ref(uint32(ctest_sub_460D50()))}
			for _, v := range wins460 {
				res = append(res, tg.ref(v.u32(0)))
			}
			for off := 0; off < len(slots); off += 4 {
				if v := slots.u32(off); v != 0 {
					res = append(res, off, tg.ref(v))
				}
			}
		}
		res = append(res, ret, tg.state(), tg.words())
	}
	require.Equal(t, "83d72073f722e496941615c4ba0770222fd65b78", hashResults(res...))
}
