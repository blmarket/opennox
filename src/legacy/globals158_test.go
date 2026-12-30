package legacy

import (
	"image"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the slots of the bottles, the clicks of the windows, and the sizes of
// the windows. The expected values are those of the original C code.

// testMouse is the position of the mouse of the test client.
var testMouse image.Point

func (c *testClient) GetMousePos() image.Point { return testMouse }

func TestBottlesClicksSizes(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	tg := newTestGUI(t)
	tg.asClient(t)
	cursor := cmemmap(0x5D4594, 1096672, 4).restored(t)
	grid := cvar(ctestvar_nox_client_inventory_grid_1050020()).restored(t)
	// The types of the bottles of the slots (of 536 bytes at 1090308).
	slots := cmemmap(0x5D4594, 1090308, 536*4).restored(t)
	var resp uintptr
	var calls []any
	fnc := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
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
		setGameFlags(t, []noxflags.GameFlag{0, 0, 0x40000, noxflags.GameFlag(r.Uint32())}[r.IntN(4)])
		cursor.set32(0, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
		resp = []uintptr{0, 1, 0xFFFFFFFF}[r.IntN(3)]
		testMouse = image.Pt(r.IntN(2000)-100, r.IntN(2000)-100)
		// The window (of its function, or none; of its id at 32).
		var f gui.WindowFunc
		if r.IntN(3) != 0 {
			f = fnc
		}
		win := tg.g.NewWindowRaw(nil, 0, r.IntN(100), r.IntN(100), 10+r.IntN(100), 10+r.IntN(100), f)
		tg.wins = append(tg.wins, win)
		if r.IntN(3) != 0 {
			// (And its function 93, of its events.)
			win.SetFunc93(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				a1, a2 := ev.EventArgsC()
				calls = append(calls, "93", tg.refWin(win), ev.EventCode(), uint32(a1), uint32(a2))
				return nil
			})
		}
		w := cmemAt(win.C(), 48)
		w.set32(32, uint32(r.IntN(4)))
		calls = nil
		var ret any
		switch r.IntN(3) {
		case 0:
			// The inventory (of drawables of types at 108 and net codes at 128, of the values of the
			// cells at 4), as of TestTeamsSpellSlotsInventory, and the slots.
			for i := range grid {
				grid[i] = 0
			}
			ds := testMems{grid}
			for c := 0; c < 84; c++ {
				if r.IntN(4) != 0 {
					continue
				}
				cell := grid[148*c : 148*(c+1)]
				d := newCmem(t, ctestDrawableSize)
				d.set32(108, uint32(r.IntN(4)))
				d.set32(128, r.Uint32()&0xFFFF)
				cell.setPtr(0, d)
				cell.set8(140, uint8(r.IntN(3)))
				cell.set32(4, uint32(r.IntN(0x10000)))
				ds = append(ds, d)
			}
			for i := 0; i < 4; i++ {
				slots.set32(536*i, uint32(r.IntN(4)))
			}
			a2 := int32([]int{5, 5, 8, 12, 16, 0, 4, r.IntN(30)}[r.IntN(8)])
			v := ctest_nox_xxx_guiBottleSlotProc_471B90((*bottleSlotWin158)(intPtr(w.addr(0))), a2)
			var codes []uint32
			for _, d := range ds[1:] {
				codes = append(codes, d.u32(128))
			}
			ret = []any{v, codes}
		case 1:
			a2 := int32([]int{21, 21, 20, r.IntN(30)}[r.IntN(4)])
			a3 := int32([]int{1, 57, 57, 0, r.IntN(100)}[r.IntN(5)])
			ret = ctest_sub_4AB340((*nox_window)(intPtr(w.addr(0))), a2, a3, int32(r.Uint32()))
		default:
			p := w.ptr(0)
			if r.IntN(8) == 0 {
				p = nil
			}
			a2, a3 := int32(r.IntN(2000)-1000), int32(r.IntN(2000)-1000)
			ret = []any{ctest_sub_46AB20((*nox_window)(p), a2, a3), w[8:32].clone()}
		}
		res = append(res, ret, calls, tg.state(), nl.take(), net.sent())
	}
	require.Equal(t, "c61333219ce5ea9043c303fe7ed8e53c7d005dac", hashResults(res...))
}
