package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/interp"
)

// Unit tests of C functions of the timers of the volumes and pans of sounds, the hides of the
// children of windows by their ids, and the shows and hides of windows (of the cursor and the
// capture). The expected values are those of the original C code.

// Nox_client_setCursorType sets the cursor of the client.
func (c *testClient) Nox_client_setCursorType(v gui.Cursor) { c.c.Nox_client_setCursorType(v) }

func TestSoundTimersWindows(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	var ticks uint64
	oldTicks := interp.PlatformTicks
	interp.PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { interp.PlatformTicks = oldTicks })
	modal := cvar(ctestvar_dword_5d4594_1045636()).restored(t)
	ok := cvar(ctestvar_dword_5d4594_1045640()).restored(t)
	inv := cvar(ctestvar_dword_5d4594_1062476()).restored(t)
	capt := cvar(ctestvar_dword_5d4594_1062456()).restored(t)
	mode := cvar(ctestvar_dword_5d4594_1049864()).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		tg.g.ValXXX = r.IntN(2)
		GetClient().Cli().Cursor = 0
		ticks = []uint64{0, 1, 500, 2000, r.Uint64()}[r.IntN(5)]
		// Windows (of flags), of children (of ids).
		n := 1 + r.IntN(3)
		for i := 0; i < n; i++ {
			tg.add(nil, []uint{0, 8811, 8812}[r.IntN(3)], []uint32{0, 0x10, 0x10, 0x8, 0x18, 0x1}[r.IntN(6)])
		}
		for i := 0; i < r.IntN(6); i++ {
			tg.add(tg.wins[r.IntN(n)], uint(8810+r.IntN(6)), []uint32{0, 0x10, 0x20, 0x21}[r.IntN(3)])
		}
		winP := func() unsafe.Pointer {
			if k := r.IntN(len(tg.wins) + 1); k < len(tg.wins) {
				return tg.wins[k].C()
			}
			return nil
		}
		win := func() uint32 { return uint32(uintptr(winP())) }
		var ret any
		switch r.IntN(7) {
		case 0, 1, 2, 3:
			// The sound (of its timers at 184 and 248, and its type at 36, of the volume at 20).
			a1 := newCmem(t, 280)
			for i := 184; i < 280; i += 4 {
				a1.set32(i, []uint32{0, 0, 1, 2, 3, 0x4000 << 16, r.Uint32()}[r.IntN(7)])
			}
			b := newCmem(t, 24)
			b.set32(20, []uint32{0, 0x10000, 0xFFFF0000, r.Uint32()}[r.IntN(4)])
			a1.setPtr(36, b)
			a2 := int32([]int{-60, -50, -1, 0, 1, 50, 99, 100, 101, int(r.Uint32())}[r.IntN(10)])
			var v any
			switch r.IntN(4) {
			case 0:
				v = ctest_sub_452F50((*soundInstance)(intPtr(int32(a1.addr(0)))), a2)
			case 1:
				v = ctest_sub_452F80((*soundInstance)(intPtr(int32(a1.addr(0)))), a2) == nil
			case 2:
				v = ctest_sub_452FE0((*soundInstance)(intPtr(int32(a1.addr(0)))), a2)
			default:
				v = ctest_sub_452EE0((*soundInstance)(intPtr(int32(a1.addr(0)))), a2)
			}
			ret = []any{v, a1[184:].clone()}
		case 4:
			p := winP()
			a2 := int32(8809 + r.IntN(8))
			a3 := a2 + int32(r.IntN(4)) - 1
			ctest_sub_46ACE0((*nox_window)(p), a2, a3, int32([]int{0, 1, 2}[r.IntN(3)]))
		case 5:
			modal.set32(0, win())
			ok.set32(0, uint32(r.IntN(3)))
			ret = []any{ctest_sub_456050(), ok.u32(0)}
		default:
			inv.set32(0, win())
			capt.set32(0, win())
			mode.set32(0, uint32(r.IntN(8)))
			ret = []any{ctest_sub_465CA0(), mode.u32(0), int(GetClient().Cli().Cursor)}
		}
		res = append(res, ret, tg.state())
	}
	require.Equal(t, "65bcf20a27cef3602299b31415262bb0e7276314", hashResults(res...))
}
