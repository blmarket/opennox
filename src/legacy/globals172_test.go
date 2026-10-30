package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Unit tests of C functions of the ends of the animations of the menus (of the classes, the
// options, the inputs and the colors), and the frees of the dialog of the amounts of items. The
// expected values are those of the original C code.

func TestAnimsDoneOutItemAmounts(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	t.Cleanup(func() { testSprites = nil })
	// The functions of Go that the C code calls, of their calls (and of the windows at the calls).
	var calls []any
	cbRet := 0
	old43B360, old431510 := Nox_xxx_cliDrawConnectedLoop_43B360, Nox_client_resetScreenParticles_431510
	old4A24A0, old43B4D0 := Nox_client_guiXxxDestroy_4A24A0, Nox_xxx_serverHost_43B4D0
	Nox_xxx_cliDrawConnectedLoop_43B360 = func() int { calls = append(calls, "43B360", tg.state()); return cbRet }
	Nox_client_resetScreenParticles_431510 = func() { calls = append(calls, "431510", tg.state()) }
	Nox_client_guiXxxDestroy_4A24A0 = func() int { calls = append(calls, "4A24A0"); return cbRet }
	Nox_xxx_serverHost_43B4D0 = func() { calls = append(calls, "43B4D0") }
	t.Cleanup(func() {
		Nox_xxx_cliDrawConnectedLoop_43B360, Nox_client_resetScreenParticles_431510 = old43B360, old431510
		Nox_client_guiXxxDestroy_4A24A0, Nox_xxx_serverHost_43B4D0 = old4A24A0, old43B4D0
	})
	// The menus: their animations, their windows, and their ends.
	type menu struct {
		anim cmem
		wins []cmem
		done func() int32
	}
	menus := []menu{
		{cvar(ctestvar_nox_wnd_xxx_1307732()).restored(t), []cmem{cvar(ctestvar_dword_5d4594_1307736()).restored(t)}, ctest_sub_4A49A0},
		{cvar(ctestvar_nox_wnd_xxx_1309740()).restored(t), []cmem{cvar(ctestvar_dword_5d4594_1309720()).restored(t)}, ctest_sub_4AB0C0},
		{cvar(ctestvar_nox_wnd_xxx_1522608()).restored(t), []cmem{cvar(ctestvar_dword_5d4594_1522604()).restored(t), cvar(ctestvar_dword_5d4594_1522612()).restored(t)}, ctest_sub_4CBBB0},
		{cvar(ctestvar_nox_wnd_xxx_1308092()).restored(t), []cmem{cvar(ctestvar_dword_5d4594_1308084()).restored(t), cvar(ctestvar_dword_5d4594_1308088()).restored(t)}, ctest_sub_4A6C90},
	}
	amount := cvar(ctestvar_nox_gui_itemAmount_dialog_1319228()).restored(t)
	amountItem := cvar(ctestvar_nox_gui_itemAmount_item_1319256()).restored(t)
	amountVals := []cmem{
		cvar(ctestvar_dword_5d4594_1319232()).restored(t),
		cvar(ctestvar_dword_5d4594_1319236()).restored(t),
		cvar(ctestvar_dword_5d4594_1319264()).restored(t),
	}
	// The function of the ends of the animations (of no results of its address, of the build).
	cb := uint32(uintptr(ctestfn_nox_xxx_cliDrawConnectedLoop_43B360()))
	draw := func(win *gui.Window, _ *gui.WindowData) int {
		calls = append(calls, "draw", tg.refWin(win))
		return 0
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		tg.g.ValXXX = r.IntN(2)
		calls, testSprites = nil, nil
		cbRet = r.IntN(3)
		setGameFlags(t, []noxflags.GameFlag{0, 0x2000, 0x2000, noxflags.GameFlag(r.Uint32())}[r.IntN(4)])
		// Windows (of flags, of their draws: not the default one, of the renderer), of children,
		// some stacked or focused.
		n := 1 + r.IntN(4)
		for i := 0; i < n; i++ {
			tg.add(nil, 0, []uint32{0, 0x10, 0x8, 0x18, 0x1, 0x20, 0x40}[r.IntN(7)])
		}
		for i := 0; i < r.IntN(4); i++ {
			tg.add(tg.wins[r.IntN(n)], 0, []uint32{0, 0x8, 0x10}[r.IntN(3)])
		}
		for _, w := range tg.wins {
			w.SetDraw(draw)
		}
		for i := 0; i < n; i++ {
			if r.IntN(3) == 0 {
				tg.wins[i].StackPush()
			}
		}
		if r.IntN(2) == 0 {
			tg.g.Focus(tg.wins[r.IntN(len(tg.wins))])
		}
		win := func() uint32 {
			if k := r.IntN(len(tg.wins) + 1); k < len(tg.wins) {
				return uint32(uintptr(tg.wins[k].C()))
			}
			return 0
		}
		var ret any
		var mems testMems
		switch k := r.IntN(6); k {
		case 0, 1, 2, 3:
			m := menus[k]
			// The animation (of its function at 52: of none for the menu of the colors only, the
			// others call it), of its previous at 44 and its next at 40 or none (of a list not the
			// one of the GUI), freed by the C code.
			p, _ := alloc.Calloc(1, 68)
			a := cmemAt(p, 68)
			prev, next := newCmem(t, 68), newCmem(t, 68)
			a.setPtr(44, prev)
			prev.setPtr(40, a)
			if r.IntN(2) == 0 {
				a.setPtr(40, next)
				next.setPtr(44, a)
			}
			if k != 3 || r.IntN(2) == 0 {
				a.set32(52, cb)
			}
			m.anim.setPtr(0, a)
			for _, w := range m.wins {
				w.set32(0, win())
			}
			mems = testMems{prev, next, a}
			v := m.done()
			ret = []any{v, mems.ref(prev.u32(40)), mems.ref(prev.u32(44)), mems.ref(next.u32(40)), mems.ref(next.u32(44)), mems.ref(m.anim.u32(0))}
		default:
			amount.set32(0, win())
			amountItem.set32(0, 0)
			if r.IntN(2) == 0 {
				d := newCmem(t, 4)
				amountItem.setPtr(0, d)
				mems = append(mems, d)
			}
			for _, v := range amountVals {
				v.set32(0, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			}
			ctest_nox_gui_itemAmount_free_4C03E0()
			ret = []any{tg.ref(amount.u32(0)), mems.ref(amountItem.u32(0)), amountVals[0].u32(0), amountVals[1].u32(0), amountVals[2].u32(0)}
		}
		// (Of the sprites as their indexes.)
		for i, x := range testSprites {
			if p, ok := x.(uint32); ok {
				testSprites[i] = mems.ref(p)
			}
		}
		res = append(res, ret, calls, testSprites, tg.state())
	}
	require.Equal(t, "57ce2dec3661d2df3d83c9b8f93305d0a3d130df", hashResults(res...))
}
