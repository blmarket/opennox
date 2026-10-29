package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
)

// Unit tests of C functions that show, hide and check windows, of a GUI with no renderer. The
// expected values are those of the original C code.

// testGUI is a GUI (with no renderer) for the tests of windows, with its windows.
type testGUI struct {
	g    *gui.GUI
	wins []*gui.Window
}

// newTestGUI makes a GUI, whose windows it destroys at the end of the test.
func newTestGUI(t testing.TB) *testGUI {
	tg := &testGUI{g: gui.New(nil)}
	t.Cleanup(tg.reset)
	return tg
}

// reset destroys and frees all the windows, out of the stack (even the destroyed ones, which
// stay in it but at its head).
func (tg *testGUI) reset() {
	for w := tg.g.StackHead(); w != nil; w = tg.g.StackHead() {
		f := w.Flags
		w.Flags &^= gui.StatusDestroyed
		w.StackPop()
		w.Flags = f
	}
	tg.g.DestroyAll()
	tg.wins = nil
}

// add adds a window (of the parent, if any) of the id and the flags, as an address.
func (tg *testGUI) add(parent *gui.Window, id uint, flags uint32) uint32 {
	win := tg.g.NewWindowRaw(parent, gui.StatusFlags(flags), 0, 0, 10, 10, nil)
	win.SetID(id)
	tg.wins = append(tg.wins, win)
	return uint32(uintptr(win.C()))
}

// ref is the index of the window of the address p, or p.
func (tg *testGUI) ref(p uint32) any {
	for i, w := range tg.wins {
		if uint32(uintptr(w.C())) == p {
			return i
		}
	}
	return p
}

func (tg *testGUI) refWin(w *gui.Window) any {
	if w == nil {
		return -1
	}
	return tg.ref(uint32(uintptr(w.C())))
}

// state are the flags of the windows, the order of the windows (from the last), and the captured,
// stacked and focused windows.
func (tg *testGUI) state() []any {
	var res []any
	for _, w := range tg.wins {
		res = append(res, uint32(w.Flags))
	}
	for w := tg.g.Last(); w != nil; w = w.Prev() {
		res = append(res, tg.refWin(w))
	}
	return append(res, tg.refWin(tg.g.Captured()), tg.refWin(tg.g.StackHead()), tg.refWin(tg.g.Focused()), tg.g.ValXXX)
}

func TestWindowsShowHide(t *testing.T) {
	tg := newTestGUI(t)
	wins := []cmem{
		cvar(ctestvar_dword_5d4594_825744()).restored(t),
		cvar(ctestvar_dword_5d4594_1193712()).restored(t),
		cvar(ctestvar_dword_5d4594_1321216()).restored(t),
		cvar(ctestvar_dword_5d4594_1321228()).restored(t),
		cvar(ctestvar_dword_5d4594_1090048()).restored(t),
		cvar(ctestvar_nox_win_unk5()).restored(t),
		cvar(ctestvar_dword_5d4594_1090276()).restored(t),
		cvar(ctestvar_dword_5d4594_1197312()).restored(t),
		cvar(ctestvar_dword_5d4594_1046492()).restored(t),
		cvar(ctestvar_dword_5d4594_1320940()).restored(t),
		cvar(ctestvar_dword_5d4594_1045604()).restored(t),
		cvar(ctestvar_dword_5d4594_1045636()).restored(t),
		cvar(ctestvar_dword_5d4594_1309756()).restored(t),
		cvar(ctestvar_dword_5d4594_1309820()).restored(t),
	}
	vals := []cmem{
		cvar(ctestvar_dword_5d4594_1090120()).restored(t),
		cvar(ctestvar_dword_5d4594_1320964()).restored(t),
		cvar(ctestvar_dword_5d4594_1045640()).restored(t),
		cmemmap(0x5D4594, 1045608, 4).restored(t),
		cmemmap(0x5D4594, 1093176, 4).restored(t),
	}
	arr := cvar(ctestvar_nox_windows_arr_1093036()).restored(t)
	tubes := cvar(ctestvar_dword_5d4594_1096252()).restored(t)
	cnt := cmemmap(0x5D4594, 1045628, 1).restored(t)
	var res []any
	for seed := uint64(0); seed < 600; seed++ {
		r := newTestRand(seed)
		tg.reset()
		tg.g.ValXXX = r.IntN(2)
		n := 1 + r.IntN(4)
		for i := 0; i < n; i++ {
			tg.add(nil, []uint{0, 0, 8811, 8812}[r.IntN(4)], []uint32{0, 0x10, 0x10, 0x8, 0x18, 0x1}[r.IntN(6)])
		}
		for i := 0; i < n; i++ {
			if r.IntN(3) == 0 {
				tg.wins[i].StackPush()
			}
		}
		// Children of a window, for the ones by their ids.
		for i := 0; i < r.IntN(5); i++ {
			tg.add(tg.wins[r.IntN(n)], uint(8810+r.IntN(6)), []uint32{0, 0x20, 0x21}[r.IntN(3)])
		}
		win := func() uint32 {
			if k := r.IntN(n + 2); k < len(tg.wins) {
				return uint32(uintptr(tg.wins[k].C()))
			}
			return 0
		}
		for _, v := range wins {
			v.set32(0, win())
		}
		for i := 0; i < 7; i++ {
			arr.set32(20*i, win())
			arr.set32(20*i+4, 0xEE)
			arr.set32(20*i+8, 0xEE)
		}
		for _, v := range vals {
			v.set32(0, uint32(r.IntN(3)))
		}
		tubes.set32(0, 0xEE)
		cnt.set8(0, uint8(r.IntN(5)))
		a := int32(r.IntN(3))
		var ret any
		switch k := r.IntN(18); k {
		case 0:
			ret = ctest_nox_xxx_guiChatShowHide_445730(a)
		case 1:
			ret = ctest_nox_xxx_showObserverWindow_48CA70(a)
		case 2:
			ret = ctest_sub_4C3460(a)
		case 3:
			ret = ctest_sub_4C4280()
		case 4:
			ret = ctest_sub_470580()
		case 5:
			ctest_sub_470D70()
		case 6:
			ctest_nox_window_set_visible_unk5(a)
		case 7:
			ret = ctest_sub_4721A0(a)
		case 8:
			ret = ctest_sub_48CAD0()
		case 9:
			ret = ctest_sub_459D80(a)
		case 10:
			ret = ctest_nox_xxx_showP2PTradeWnd_4C12D0()
		case 11:
			ret = ctest_sub_455A00(a)
		case 12:
			ret = ctest_sub_455F10(a)
		case 13:
			ret = ctest_sub_4AB4A0(a)
		case 14:
			ret = ctest_sub_4AE3D0()
		case 15:
			ret = ctest_sub_455E70(uint8(r.IntN(7)))
		case 16:
			ctest_nox_xxx_cliShowHideTubes_470AA0(a)
		default:
			ret = ctest_sub_470D90(int32(r.IntN(100)), int32(r.IntN(100)))
		}
		res = append(res, ret, tg.state(), tubes.u32(0))
		for i := 0; i < 7; i++ {
			res = append(res, arr.u32(20*i+4), arr.u32(20*i+8))
		}
	}
	require.Equal(t, "a6f5662fe000b8be90a9f6f474d9c50ed886ed8d", hashResults(res...))
}
