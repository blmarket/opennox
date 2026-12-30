package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the messages of the teams of the client, the slots of the spells,
// the shows and hides of the window of the spells, the inits of the sounds, the texts of windows,
// the kinds of the types of things, the cures of poisons and the weapons of the inventory. The
// expected values are those of the original C code.

// unsetC4 is the messages v (of the bytes of the lists and the queue), of the bytes 8 and 9 of the
// messages of the teams (0xC4, of 10 bytes) zeroed: the C code sends them uninitialized.
func unsetC4(v []any) []any {
	for i, x := range v {
		if b, ok := x.([]byte); ok && len(b) == 10 && b[0] == 0xC4 {
			b = append([]byte(nil), b...)
			b[8], b[9] = 0, 0
			v[i] = b
		}
	}
	return v
}

func TestTeamsSpellSlotsInventory(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	tg := newTestGUI(t)
	tg.asClient(t)
	types := testThingTypes(t, GetClient().Cli(), 3)
	cursor := cmemmap(0x5D4594, 1096672, 4).restored(t)
	pinfo := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	player := cmemmap(0x852978, 8, 4).restored(t)
	bar := cvar(ctestvar_nox_xxx_aClosewoodengat_587000_133480()).restored(t)
	last := cmemmap(0x587000, 133484, 4).restored(t)
	lastFrame := cmemmap(0x5D4594, 1049540, 4).restored(t)
	spells := cvar(ctestvar_dword_5d4594_1046864()).restored(t)
	spellsWin := cvar(ctestvar_nox_win_unk1()).restored(t)
	trade := cvar(ctestvar_dword_5d4594_1123520()).restored(t)
	grid := cvar(ctestvar_nox_client_inventory_grid_1050020()).restored(t)
	alt := cvar(ctestvar_dword_5d4594_1062480()).restored(t)
	altPrev := cvar(ctestvar_dword_5d4594_1062484()).restored(t)
	var ticks uint64
	oldTicks := interp.PlatformTicks
	interp.PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { interp.PlatformTicks = oldTicks })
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
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		tg.reset()
		setGameFlags(t, []noxflags.GameFlag{0, 1, 0x40000, 0x40001, noxflags.GameFlag(r.Uint32())}[r.IntN(5)])
		cursor.set32(0, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
		resp = []uintptr{0, 1, 0xFFFFFFFF}[r.IntN(3)]
		// Windows (of flags, styles at 44, and of the function or not).
		for i, n := 0, 1+r.IntN(3); i < n; i++ {
			var fnc gui.WindowFunc
			if r.IntN(3) != 0 {
				fnc = fnc94
			}
			win := tg.g.NewWindowRaw(nil, gui.StatusFlags([]uint32{0, 0x10, 0x8, 0x18}[r.IntN(4)]), 0, 0, 10, 10, fnc)
			cmemAt(win.C(), 48).set32(44, []uint32{0, 0x800, 0x80, 0x880, 0x20, r.Uint32()}[r.IntN(6)])
			tg.wins = append(tg.wins, win)
		}
		calls = nil
		win := func() uint32 {
			if k := r.IntN(len(tg.wins) + 1); k < len(tg.wins) {
				return uint32(uintptr(tg.wins[k].C()))
			}
			return 0
		}
		// The inventory (of drawables of types at 108, net codes at 128 and flags at 112, of the
		// values of the cells at 4, and the counts at 140).
		for i := range grid {
			grid[i] = 0
		}
		var cells []cmem
		ds := testMems{grid}
		for c := 0; c < 84; c++ {
			if r.IntN(4) != 0 {
				continue
			}
			cell := grid[148*c : 148*(c+1)]
			d := newCmem(t, ctestDrawableSize)
			d.set32(108, uint32(r.IntN(4)))
			d.set32(112, []uint32{0, 0x20000000, r.Uint32()}[r.IntN(3)])
			d.set32(128, r.Uint32())
			cell.setPtr(0, d)
			cell.set8(140, uint8(r.IntN(3)))
			cell.set32(4, uint32(r.IntN(0x10000)))
			cell.set32(136, 0xEE)
			cells = append(cells, cell)
			ds = append(ds, d)
		}
		cellAddr := func() int32 {
			if k := r.IntN(len(cells) + 1); k < len(cells) {
				return cells[k].addr(0)
			}
			return 0
		}
		var ret any
		switch r.IntN(9) {
		case 0, 1:
			// The team (of the byte at 57) of a1, of the one (at 4) of a2 (of the same, or not, and
			// of the bytes of 0x80 and more, which the C code compares as signed to unsigned).
			a1, a2 := newCmem(t, 60), newCmem(t, 8)
			a1[57] = []uint8{0, 1, 2, 0x80, 0xFF, uint8(r.Uint32())}[r.IntN(6)]
			a2[4] = a1[57]
			if r.IntN(2) == 0 {
				a2[4] = []uint8{0, 1, 2, 0x80, 0xFF, uint8(r.Uint32())}[r.IntN(6)]
			}
			p1, p2 := a1.addr(0), a2.addr(0)
			if r.IntN(6) == 0 {
				p1 = 0
			}
			if r.IntN(6) == 0 {
				p2 = 0
			}
			var v int8
			if r.IntN(2) == 0 {
				v = ctest_sub_419900(p1, (*server.ObjectTeam)(intPtr(p2)), int16(r.Uint32()))
			} else {
				v = ctest_sub_419960(p1, (*server.ObjectTeam)(intPtr(p2)), int16(r.Uint32()))
			}
			ret = v
			if p1 == 0 || p2 == 0 {
				// (Of the low byte of a1.)
				require.Equal(t, int8(p1), v)
				ret = "a1"
			}
		case 2:
			// The player of the client (of the spells, or the abilities, by its byte at 2251), the
			// drawable of the player (of its animation at 276), and the slots (of 8 bytes) of the
			// spells.
			pi := newCmem(t, 3684)
			pi[2251] = uint8(r.IntN(2))
			pinfo.set32(0, 0)
			if r.IntN(5) != 0 {
				pinfo.setPtr(0, pi)
			}
			dr := newCmem(t, 280)
			dr.set32(276, []uint32{0, 1, 2, 51, 3}[r.IntN(5)])
			player.set32(0, 0)
			if r.IntN(3) != 0 {
				player.setPtr(0, dr)
			}
			slots := newCmem(t, 40)
			for i := 0; i < 40; i += 4 {
				slots.set32(i, []uint32{0, 1, 5, r.Uint32()}[r.IntN(4)])
			}
			b := newCmem(t, 208)
			b.setPtr(204, slots)
			bar.setPtr(0, b)
			last.set32(0, 0xEE)
			lastFrame.set32(0, 0xEE)
			ctest_nox_client_invokeSpellSlot_45DA50(int32(r.IntN(5)))
			ret = []any{last.u32(0), lastFrame.u32(0)}
		case 3:
			spells.set32(0, uint32(r.IntN(3)))
			spellsWin.set32(0, win())
			trade.set32(0, uint32(r.IntN(3)))
			ret = ctest_sub_45D500(int32(r.IntN(3)))
		case 4:
			ticks = []uint64{0, 1, r.Uint64()}[r.IntN(3)]
			a := newCmem(t, 200)
			for i := range a {
				a[i] = uint8(r.Uint32())
			}
			ret = []any{ctest_sub_451920((*soundEvent)(a.ptr(0))), a.clone()}
		case 5:
			var p unsafe.Pointer
			if k := r.IntN(len(tg.wins) + 1); k < len(tg.wins) {
				p = tg.wins[k].C()
			}
			ret = uint32(uintptr(ctest_sub_46AF00(p)))
		case 6:
			for _, typ := range types {
				typ.set32(36, []uint32{0, 1, 2, 3, r.Uint32()}[r.IntN(5)])
			}
			ret = ctest_sub_4C2EF0(int32(1 + r.IntN(len(types))))
		case 7:
			ctest_nox_xxx_cliUseCurePoison_4674E0(int32(r.IntN(5)))
		default:
			alt.set32(0, uint32(cellAddr()))
			altPrev.set32(0, 0xEE)
			ret = []any{ctest_nox_xxx_clientSetAltWeapon_461550(cellAddr()), ds.ref(alt.u32(0)), altPrev.u32(0)}
		}
		// The grid (of small values, and the pointers to the drawables), and the fields of the
		// drawables (of random words, not as refs, which they could be by chance).
		var drs []any
		for c := 0; c < 84; c++ {
			cell := grid[148*c : 148*(c+1)]
			drs = append(drs, ds.ref(cell.u32(0)))
			for off := 4; off < 148; off += 4 {
				drs = append(drs, cell.u32(off))
			}
		}
		for _, d := range ds[1:] {
			drs = append(drs, d.u32(108), d.u32(112), d.u32(128))
		}
		res = append(res, ret, calls, unsetC4(nl.take()), unsetC4(net.sent()), drs, tg.state())
	}
	require.Equal(t, "24ef139dcb71006d8b57cd2af53fec84313af300", hashResults(res...))
}
