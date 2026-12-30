package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the votes of the client, the statuses of the timers of the net, and
// the searches of the names of tables. The expected values are those of the original C code.

func TestVotesTimersNames(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	tg := newTestGUI(t)
	tg.asClient(t)
	var ticks uint64
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { PlatformTicks = oldTicks })
	voteWin := cvar(ctestvar_dword_5d4594_1197320()).restored(t)
	voted := cvar(ctestvar_dword_5d4594_1197332()).restored(t)
	sent := cvar(ctestvar_dword_5d4594_1197336()).restored(t)
	timeout := cmemmap(0x5D4594, 3468, 8).restored(t)
	var resp uintptr
	var calls []any
	// fnc94 records the events of the windows, and gives resp (of none for 0).
	fnc94 := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		a1, a2 := ev.EventArgsC()
		calls = append(calls, tg.refWin(win), ev.EventCode(), uint32(a1), uint32(a2))
		if resp == 0 {
			return nil
		}
		return gui.RawEventResp(resp)
	}
	// The names (of entries of 36 bytes, sorted of any case) of a table.
	names := []string{"Alpha", "beta", "Delta", "gamma", "OMEGA", "zeta"}
	ents := newCmem(t, 36*len(names))
	for i, n := range names {
		copy(ents[36*i:], n)
	}
	keys := testMems{newCstr(t, "alpha"), newCstr(t, "BETA"), newCstr(t, "delta"), newCstr(t, "Zeta"), newCstr(t, "epsilon"), newCstr(t, ""), newCstr(t, "omega")}
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		tg.reset()
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
		calls = nil
		var ret any
		switch r.IntN(3) {
		case 0:
			// The window of the vote (of the function or not), or none.
			resp = []uintptr{0, 1, 0xFFFFFFFF}[r.IntN(3)]
			voteWin.set32(0, 0)
			if r.IntN(4) != 0 {
				var fnc gui.WindowFunc
				if r.IntN(3) != 0 {
					fnc = fnc94
				}
				win := tg.g.NewWindowRaw(nil, 0, 0, 0, 10, 10, fnc)
				tg.wins = append(tg.wins, win)
				voteWin.set32(0, uint32(uintptr(win.C())))
			}
			calls = nil
			voted.set32(0, uint32(r.IntN(3)))
			sent.set32(0, uint32(r.IntN(3)))
			ret = []any{ctest_sub_48D340(), voted.u32(0), sent.u32(0)}
		case 1:
			ticks = []uint64{0, 1, r.Uint64()}[r.IntN(3)]
			timeout.set32(0, r.Uint32())
			timeout.set32(4, r.Uint32())
			ret = ctest_nox_xxx_netTimerStatus_4D8F50(int32([]int{0, 1, 31, 255, 0x81}[r.IntN(5)]), int32(r.Uint32()))
		default:
			// The table (of its entries at 0, and their count at 4).
			tbl := newCmem(t, 8)
			tbl.setPtr(0, ents)
			tbl.set32(4, uint32(r.IntN(len(names)+1)))
			ret = int32(ctest_sub_486A10((*sortedNameTable142)(intPtr(tbl.addr(0))), keys[r.IntN(len(keys))].ptr(0)))
		}
		res = append(res, ret, calls, nl.take(), net.sent())
	}
	require.Equal(t, "528fef3a6e6f7c026899a9474a099b2728f807e1", hashResults(res...))
}
