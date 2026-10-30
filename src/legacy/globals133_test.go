package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the calls of the windows of the options, the inventory and the
// spells, the hides of the windows of the dialogs and the chats, and the commands of the console of
// the debugs of the net, the ranks, the reentries and the sequences. The expected values are those
// of the original C code.

func TestWindowCallsCommands(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	opts := cvar(ctestvar_dword_5d4594_1045516()).restored(t)
	slots := cmemmap(0x5D4594, 1090060, 40).restored(t)
	invMode := cmemmap(0x5D4594, 1049868, 1).restored(t)
	inv1 := cvar(ctestvar_dword_5d4594_1062516()).restored(t)
	inv := cvar(ctestvar_dword_5d4594_1062508()).restored(t)
	plOpts := cvar(ctestvar_dword_5d4594_1045684()).restored(t)
	head := cmemmap(0x5D4594, 1045652, 12).restored(t)
	dlg := cvar(ctestvar_dword_5d4594_826028()).restored(t)
	dlg2 := cvar(ctestvar_dword_5d4594_826032()).restored(t)
	chat := cvar(ctestvar_dword_5d4594_1064856()).restored(t)
	chat2 := cvar(ctestvar_dword_5d4594_1064860()).restored(t)
	chatMode := cvar(ctestvar_dword_5d4594_1064868()).restored(t)
	reenter := cmemmap(0x5D4594, 3508, 4).restored(t)
	seqs := cmemmap(0x5D4594, 1197340, 12).restored(t)
	netDebug := noxflags.EngineFlag(1 << 15)
	oldDebug, oldRank := noxflags.HasEngine(netDebug), noxflags.HasGame(0x2000)
	t.Cleanup(func() {
		noxflags.UnsetEngine(netDebug)
		if oldDebug {
			noxflags.SetEngine(netDebug)
		}
		noxflags.UnsetGame(0x2000)
		if oldRank {
			noxflags.SetGame(0x2000)
		}
		tg.g.ValYYY = 0
	})
	var calls []any
	old4703F0 := Sub_4703F0
	Sub_4703F0 = func() { calls = append(calls, "4703F0") }
	t.Cleanup(func() { Sub_4703F0 = old4703F0 })
	// ref is the window (of its index), or the text, of the address p, or p.
	var text cmem
	ref := func(p uint32) any {
		if text != nil && p == uint32(text.addr(0)) {
			return "text"
		}
		return tg.ref(p)
	}
	var resp uintptr
	// fnc94 records the events of the windows, and gives resp (of none for 0).
	fnc94 := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		a1, a2 := ev.EventArgsC()
		calls = append(calls, tg.refWin(win), ev.EventCode(), ref(uint32(a1)), ref(uint32(a2)))
		if resp == 0 {
			return nil
		}
		return gui.RawEventResp(resp)
	}
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		tg.g.ValXXX = r.IntN(2)
		tg.g.ValYYY = r.IntN(2)
		resp = []uintptr{0, 1, 0xFFFFFFFF}[r.IntN(3)]
		// Windows (of flags, and of the function or not), of children (of the ids).
		n := 1 + r.IntN(4)
		for i := 0; i < n; i++ {
			var fnc gui.WindowFunc
			if r.IntN(3) != 0 {
				fnc = fnc94
			}
			win := tg.g.NewWindowRaw(nil, gui.StatusFlags([]uint32{0, 0x10, 0x10, 0x8, 0x18, 0x1, 0x4, 0xE, 0x1E}[r.IntN(9)]), 0, 0, 10, 10, fnc)
			tg.wins = append(tg.wins, win)
		}
		for i := 0; i < r.IntN(4); i++ {
			var fnc gui.WindowFunc
			if r.IntN(3) != 0 {
				fnc = fnc94
			}
			win := tg.g.NewWindowRaw(tg.wins[r.IntN(n)], gui.StatusFlags([]uint32{0, 0x10, 0x8}[r.IntN(3)]), 0, 0, 10, 10, fnc)
			win.SetID([]uint{10200, 10501, 10200, 10501, 10502}[r.IntN(5)])
			tg.wins = append(tg.wins, win)
		}
		if r.IntN(2) == 0 {
			tg.g.Focus(tg.wins[r.IntN(len(tg.wins))])
		}
		// Of the calls after the inits of the windows.
		calls = nil
		text = nil
		win := func() uint32 {
			if k := r.IntN(len(tg.wins) + 1); k < len(tg.wins) {
				return uint32(uintptr(tg.wins[k].C()))
			}
			return 0
		}
		someWin := func() uint32 { return uint32(uintptr(tg.wins[r.IntN(len(tg.wins))].C())) }
		var ret any
		switch r.IntN(11) {
		case 0:
			opts.set32(0, win())
			text = newCmem(t, 4)
			ret = ctest_sub_455920(text.ptr(0))
		case 1:
			for i := 0; i < 40; i += 4 {
				slots.set32(i, win())
			}
			ret = ctest_sub_46DB80()
		case 2:
			invMode[0] = uint8(r.IntN(4))
			inv1.set32(0, uint32(r.IntN(3)))
			inv.set32(0, win())
			if w := tg.win(inv.u32(0)); w != nil {
				// The data of the widget (at 32), of its value at 4.
				d := newCmem(t, 8)
				d.set32(4, r.Uint32())
				w.WidgetData = d.ptr(0)
			}
			ret = []any{ctest_sub_467CA0(), inv1.u32(0)}
		case 3:
			plOpts.set32(0, win())
			// A list of the options of the players (at 1045652, of items of values at 60, for the
			// C code to free).
			head.setPtr(0, head)
			head.setPtr(4, head)
			head.setPtr(8, head)
			var items testMems
			for i, m := 0, r.IntN(4); i < m; i++ {
				it := newOwned(72)
				it.set32(60, uint32(r.IntN(4)))
				items = append(items, it)
			}
			for i, it := range items {
				it.setPtr(0, head)
				if i+1 < len(items) {
					it.setPtr(0, items[i+1])
				}
				it.setPtr(4, head)
				if i > 0 {
					it.setPtr(4, items[i-1])
				}
				it.setPtr(8, head)
			}
			if len(items) > 0 {
				head.setPtr(0, items[0])
				head.setPtr(4, items[len(items)-1])
			}
			ret = ctest_sub_456DF0(int32(r.IntN(4)))
			// (The items left, freed.)
			all := append(testMems{head}, items...)
			var left []any
			for p := head.u32(0); p != uint32(head.addr(0)); {
				left = append(left, all.ref(p))
				it := cmemAt(unsafe.Pointer(uintptr(p)), 72)
				p = it.u32(0)
				ctestFree(it.ptr(0))
			}
			ret = []any{ret, left}
			copy(head, make([]byte, 12))
		case 4:
			// (The second, of its flags, for the first shown.)
			dlg.set32(0, win())
			dlg2.set32(0, someWin())
			ret = ctest_sub_446780()
		case 5:
			chat.set32(0, win())
			chat2.set32(0, someWin())
			chatMode.set32(0, uint32(r.IntN(3)))
			ret = []any{ctest_sub_46A6A0(), chatMode.u32(0)}
		default:
			// The flags, the tokens (of their count), and the list of the sequences (at 1197340),
			// of none or one.
			noxflags.UnsetEngine(netDebug)
			if r.IntN(2) == 0 {
				noxflags.SetEngine(netDebug)
			}
			noxflags.UnsetGame(0x2000)
			if r.IntN(2) == 0 {
				noxflags.SetGame(0x2000)
			}
			reenter.set32(0, r.Uint32())
			seqs.setPtr(0, seqs)
			seqs.setPtr(4, seqs)
			seqs.setPtr(8, seqs)
			if r.IntN(2) == 0 {
				it := newCmem(t, 12)
				it.setPtr(0, seqs)
				it.setPtr(4, seqs)
				it.setPtr(8, seqs)
				seqs.setPtr(0, it)
				seqs.setPtr(4, it)
			}
			cnt := int32([]int{0, 1, 2, 3, -1}[r.IntN(5)])
			tok := newCmem(t, 8)
			var v int32
			switch r.IntN(5) {
			case 0:
				v = ctest_nox_cmd_set_net_debug(int32(r.IntN(3)), cnt, tok.ptr(0))
			case 1:
				v = ctest_nox_cmd_unset_net_debug(int32(r.IntN(3)), cnt, tok.ptr(0))
			case 2:
				v = ctest_nox_cmd_show_rank(int32(r.IntN(3)), cnt, tok.ptr(0))
			case 3:
				v = ctest_nox_cmd_reenter(int32(r.IntN(3)), cnt, tok.ptr(0))
			default:
				v = ctest_nox_cmd_show_seq(int32(r.IntN(3)), cnt, tok.ptr(0))
			}
			ret = []any{v, noxflags.HasEngine(netDebug), noxflags.HasGame(0x2000), reenter.u32(0)}
		}
		res = append(res, ret, calls, tg.state(), tg.g.ValYYY)
	}
	require.Equal(t, "3ce44bbdd206b0580407860af024737c7f153d02", hashResults(res...))
}
