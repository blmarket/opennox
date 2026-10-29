package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that destroy, capture and release windows, of a GUI with no renderer.
// The expected values are those of the original C code.

func TestWindowsDestroy(t *testing.T) {
	tg := newTestGUI(t)
	wins := []cmem{
		cvar(ctestvar_dword_5d4594_825744()).restored(t),
		cvar(ctestvar_nox_wnd_quitMenu_825760()).restored(t),
		cvar(ctestvar_dword_5d4594_1303452()).restored(t),
		cvar(ctestvar_dword_5d4594_1321216()).restored(t),
		cvar(ctestvar_dword_5d4594_1309820()).restored(t),
		cvar(ctestvar_dword_5d4594_1123524()).restored(t),
		cvar(ctestvar_dword_5d4594_1320940()).restored(t),
		cvar(ctestvar_dword_5d4594_1307716()).restored(t),
		cvar(ctestvar_dword_5d4594_1309748()).restored(t),
		cvar(ctestvar_dword_5d4594_1309756()).restored(t),
		cvar(ctestvar_dword_5d4594_1045604()).restored(t),
		cvar(ctestvar_dword_5d4594_1045636()).restored(t),
		cvar(ctestvar_dword_5d4594_1045516()).restored(t),
		cvar(ctestvar_dword_5d4594_1049532()).restored(t),
		cvar(ctestvar_dword_5d4594_1064856()).restored(t),
		cvar(ctestvar_dword_5d4594_1321228()).restored(t),
		cvar(ctestvar_dword_5d4594_1321232()).restored(t),
		cvar(ctestvar_dword_5d4594_1197312()).restored(t),
	}
	vals := []cmem{
		cvar(ctestvar_dword_5d4594_1123520()).restored(t),
		cvar(ctestvar_dword_5d4594_1320964()).restored(t),
		cmemmap(0x5D4594, 1045608, 4).restored(t),
		cvar(ctestvar_dword_5d4594_1045640()).restored(t),
		cmemmap(0x5D4594, 1047928, 4).restored(t),
		cvar(ctestvar_dword_5d4594_1047932()).restored(t),
		cvar(ctestvar_dword_5d4594_1064860()).restored(t),
		cvar(ctestvar_dword_5d4594_1064864()).restored(t),
		cvar(ctestvar_dword_5d4594_1064868()).restored(t),
		cmemmap(0x5D4594, 1064872, 4).restored(t),
		cvar(ctestvar_dword_5d4594_1321236()).restored(t),
		cvar(ctestvar_dword_5d4594_1321240()).restored(t),
		cvar(ctestvar_dword_5d4594_1321244()).restored(t),
		cvar(ctestvar_dword_5d4594_1321248()).restored(t),
		cvar(ctestvar_dword_5d4594_1197316()).restored(t),
		cvar(ctestvar_dword_5d4594_1197320()).restored(t),
		cvar(ctestvar_dword_5d4594_1197324()).restored(t),
		cvar(ctestvar_dword_5d4594_1197328()).restored(t),
		cvar(ctestvar_dword_5d4594_1197332()).restored(t),
		cvar(ctestvar_dword_5d4594_1197336()).restored(t),
	}
	var res []any
	for seed := uint64(0); seed < 600; seed++ {
		r := newTestRand(seed)
		tg.reset()
		n := 1 + r.IntN(4)
		for i := 0; i < n; i++ {
			tg.add(nil, 0, []uint32{0, 0x10, 0x1}[r.IntN(3)])
		}
		for i := 0; i < n; i++ {
			if r.IntN(3) == 0 {
				tg.wins[i].StackPush()
			}
		}
		for i := 0; i < r.IntN(3); i++ {
			tg.add(tg.wins[r.IntN(n)], 0, 0)
		}
		if r.IntN(2) == 0 {
			tg.wins[r.IntN(len(tg.wins))].Capture(true)
		}
		win := func() uint32 {
			if k := r.IntN(len(tg.wins) + 1); k < len(tg.wins) {
				return uint32(uintptr(tg.wins[k].C()))
			}
			return 0
		}
		for _, v := range wins {
			v.set32(0, win())
		}
		for _, v := range vals {
			v.set32(0, []uint32{0, 1, 0xEE}[r.IntN(3)])
		}
		var ret int32
		switch r.IntN(16) {
		case 0:
			ret = ctest_nox_xxx_quitDialogNo_445B30()
		case 1:
			ret = ctest_sub_445770()
		case 2:
			ret = ctest_sub_49B490()
		case 3:
			ret = ctest_sub_4C34A0()
		case 4:
			ret = ctest_sub_4AE3B0()
		case 5:
			ret = ctest_sub_479D10()
		case 6:
			ret = ctest_nox_xxx_closeP2PTradeWnd_4C12A0()
		case 7:
			ret = ctest_sub_4A2890()
		case 8:
			ret = ctest_sub_4AB470()
		case 9:
			ret = ctest_sub_455EE0()
		case 10:
			ret = ctest_sub_456240()
		case 11:
			ret = ctest_sub_4557D0(int32(r.IntN(3)))
		case 12:
			// (Some or none to release.)
			for _, v := range []cmem{wins[13], vals[4], vals[5]} {
				if r.IntN(2) == 0 {
					v.set32(0, 0)
				}
			}
			ret = ctest_sub_460660()
		case 13:
			ret = ctest_sub_46A860()
		case 14:
			ret = ctest_sub_4C4220()
		default:
			ret = ctest_sub_48D450()
		}
		res = append(res, tg.ref(uint32(ret)), tg.state())
		for _, v := range append(append([]cmem{}, wins...), vals...) {
			res = append(res, tg.ref(v.u32(0)))
		}
	}
	require.Equal(t, "603d58c7c86d0c7a3e5fb89c65a815c547b80905", hashResults(res...))
}
