package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
)

// Unit tests of C functions of the dialogs of the shell of the Nox world: of the attempts of the
// connections, of the kicks and the timeouts of the clients, and of the errors of the connections.
// The expected values are those of the original C code.

func TestNoxWorldDialogs(t *testing.T) {
	newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	world := cvar(ctestvar_nox_wol_wnd_world_814980()).restored(t)
	w815000 := cvar(ctestvar_dword_5d4594_815000()).restored(t)
	kicked := cvar(ctestvar_dword_5d4594_815096()).restored(t)
	timeout := cvar(ctestvar_dword_5d4594_815100()).restored(t)
	connErr := cvar(ctestvar_nox_client_connError_814552()).restored(t)
	v815044 := cvar(ctestvar_dword_5d4594_815044()).restored(t)

	var calls []any
	// state are the values at the calls of the dialogs: the head of the stack of the windows, the
	// flags of the kicks and the timeouts, the error of the connection and the flag at 815044.
	state := func() []any {
		return []any{tg.refWin(tg.g.StackHead()), kicked.u32(0), timeout.u32(0), connErr.u32(0), v815044.u32(0)}
	}
	// The results of the dialogs, and the error that sub_449E00 sets (if not negative).
	var ret44A4A0, ret449E00, ret449E30, ret4A24C0 int
	setErr := -1
	old449A10, old44A4A0, old449E00, old449E30 := Nox_xxx_dialogMsgBoxCreate_449A10, Sub_44A4A0, Sub_449E00, Sub_449E30
	old449EA0, old44A360, old4A24C0 := Sub_449EA0, Sub_44A360, Sub_4A24C0
	t.Cleanup(func() {
		Nox_xxx_dialogMsgBoxCreate_449A10, Sub_44A4A0, Sub_449E00, Sub_449E30 = old449A10, old44A4A0, old449E00, old449E30
		Sub_449EA0, Sub_44A360, Sub_4A24C0 = old449EA0, old44A360, old4A24C0
	})
	Nox_xxx_dialogMsgBoxCreate_449A10 = func(win *gui.Window, title, text string, a4 gui.DialogFlags, a5, a6 func()) {
		calls = append(calls, "box", tg.refWin(win), title, text, uint32(a4), a5 == nil, a6 == nil, state())
	}
	Sub_44A4A0 = func() int {
		calls = append(calls, "44A4A0", state())
		return ret44A4A0
	}
	Sub_449E00 = func(a1 string) int {
		calls = append(calls, "449E00", a1, state())
		if setErr >= 0 {
			connErr.set32(0, uint32(setErr))
		}
		return ret449E00
	}
	Sub_449E30 = func(a1 string) int {
		calls = append(calls, "449E30", a1, state())
		return ret449E30
	}
	Sub_449EA0 = func(a1 gui.DialogFlags) {
		calls = append(calls, "449EA0", uint32(a1), state())
	}
	Sub_44A360 = func(a1 int) {
		calls = append(calls, "44A360", a1, state())
	}
	Sub_4A24C0 = func(a1 int) int {
		calls = append(calls, "4A24C0", a1, state())
		return ret4A24C0
	}
	// The names of the strings of the 14 errors of the connections at 87416 (of C strings, unset
	// in the tests), with the words before and after them.
	names := cmemmap(0x587000, 87412, 4*16).restored(t)
	for i := 0; i < 16; i++ {
		n := newCmem(t, 4)
		n[0], n[1], n[2] = 'E', uint8('a'+i), uint8('A'+i)
		names.setPtr(4*i, n)
	}
	// errs are the errors of the connections.
	errs := []int{0, 1, 2, 7, 8, 9, 10, 11, 12, 13}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		calls = nil
		// The window of the world (or none), and the window at 815000 (or none, of the world or
		// not, on the stack or not, under another window or not).
		world.set32(0, 0)
		if r.IntN(4) != 0 {
			world.set32(0, tg.add(nil, 10000, 0))
		}
		w815000.set32(0, 0)
		if r.IntN(4) != 0 {
			var parent *gui.Window
			if p := world.u32(0); p != 0 && r.IntN(3) == 0 {
				parent = tg.win(p)
			}
			w := tg.add(parent, 10033, 0)
			w815000.set32(0, w)
			if r.IntN(3) != 0 {
				tg.win(w).StackPush()
			}
		}
		if r.IntN(3) == 0 {
			tg.win(tg.add(nil, 1, 0)).StackPush()
		}
		kicked.set32(0, []uint32{0, 1, 2, r.Uint32()}[r.IntN(4)])
		timeout.set32(0, []uint32{0, 1, 2, r.Uint32()}[r.IntN(4)])
		v815044.set32(0, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
		connErr.set32(0, uint32(errs[r.IntN(len(errs))]))
		setErr = -1
		if r.IntN(3) == 0 {
			setErr = errs[r.IntN(len(errs))]
		}
		ret44A4A0 = []int{0, 0, 1, -1, 2, 0x100, 0x10000, int(int32(r.Uint32()))}[r.IntN(8)]
		ret449E00 = int(int32(r.Uint32()))
		ret449E30 = int(int32(r.Uint32()))
		ret4A24C0 = []int{0, 1, -1, 0x100, int(int32(r.Uint32()))}[r.IntN(5)]
		var ret any
		switch r.IntN(4) {
		case 0:
			ret = ctest_sub_43B630() == nil
		case 1:
			ctest_sub_43B6E0()
		case 2:
			ctest_sub_43B750()
		default:
			ret = ctest_sub_438BD0()
		}
		res = append(res, ret, calls, state())
	}
	require.Equal(t, "188d463e857c23f53da7b5140f0b9b13ab472be2", hashResults(res...))
}
