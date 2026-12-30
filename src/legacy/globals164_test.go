package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
)

// Unit tests of C functions of the objects in the rooms of the maps generated, the texts of the
// ranks, and the names of the modes of the games and the modifiers. The expected values are those
// of the original C code.

func TestRoomsRanksNames(t *testing.T) {
	newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	// The table of the modifiers (of 20 bytes, of their keys at 0 and names at 12), and the names
	// of the ranks (at 145676) and their texts (at 1084056).
	mods := cmemmap(0x587000, 27332, 20*6).restored(t)
	rankNames := cmemmap(0x587000, 145676, 12).restored(t)
	rankTexts := cmemmap(0x5D4594, 1084056, 12).restored(t)
	// The names (of C strings).
	var names testMems
	for i := 0; i < 6; i++ {
		n := newCmem(t, 4)
		n[0], n[1] = 'N', uint8('0'+i)
		names = append(names, n)
	}
	var calls []any
	// fnc94 records the events of the windows (of the texts of strings, as the strings).
	fnc94 := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		a1, a2 := ev.EventArgsC()
		var v any = uint32(a1)
		if a1 >= 0x10000 {
			v = GoWStringP(unsafe.Pointer(a1))
		}
		calls = append(calls, tg.refWin(win), ev.EventCode(), v, uint32(a2))
		return nil
	}
	// floats are the values of the rooms and their objects, of their limits (of halves).
	floats := func(r interface{ IntN(int) int }, base float32) float32 {
		return base + []float32{-1, -0.5, -0.25, 0, 0.25, 0.5, 0.75, 1, 100, -100}[r.IntN(10)]
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		calls = nil
		var ret any
		switch r.IntN(5) {
		case 0:
			// The room (of its rect at 36), and the object (of its min at 4 and max at 12).
			room, obj := newCmem(t, 200), newCmem(t, 24)
			for i := 0; i < 4; i++ {
				v := []float32{0, 1, 23.5, -7, 1e8, 8388608, 16777216, float32(math.NaN())}[r.IntN(8)]
				room.set32(36+4*i, math.Float32bits(v))
			}
			for i, k := range []int{0, 1, 2, 3} {
				base := math.Float32frombits(room.u32(36 + 4*k))
				obj.set32([]int{4, 8, 12, 16}[i], math.Float32bits(floats(r, base)))
			}
			ret = ctest_sub_521EB0((*nox_mapgen_room_t)(room.ptr(0)), (*nox_mapgen_roomObj_t)(obj.ptr(0)))
		case 1:
			// The window (of its function, or none), and the text, or none.
			var win int32
			if r.IntN(4) != 0 {
				w := tg.g.NewWindowRaw(nil, 0, 0, 0, 10, 10, fnc94)
				tg.wins = append(tg.wins, w)
				win = int32(uintptr(w.C()))
			}
			a3 := []int32{0, 0, 1, int32(r.IntN(0x10000))}[r.IntN(4)]
			// (Of the calls after the inits of the windows.)
			calls = nil
			ret = uintptr(ctest_sub_46DC60((*nox_window)(intPtr(win)), uint8(r.Uint32()), a3))
		case 2:
			for i := 0; i < 3; i++ {
				rankNames.setPtr(4*i, names[r.IntN(len(names))])
			}
			for i := range rankTexts {
				rankTexts[i] = 0
			}
			p := ctest_sub_46F030()
			var texts []any
			for i := 0; i < 3; i++ {
				texts = append(texts, GoWStringP(unsafe.Pointer(uintptr(rankTexts.u32(4*i)))))
			}
			ret = []any{uint32(uintptr(p)) == rankTexts.u32(8), texts}
		case 3:
			a1 := int16([]uint32{0, 0x1000, 0x20, 0x400, 0x10, 0x40, 0x80, 0x1020, 0x30, 0x50, 0xC0, 0xFFFF, r.Uint32()}[r.IntN(13)])
			ret = GoWStringP(ctest_nox_gui_wol_gameModeString_43BCB0(a1))
		default:
			for i := 0; i < 6; i++ {
				mods.set8(20*i, []uint8{0, 1, 2, 4, 8, 0x10, 0x20, 0x80, uint8(r.Uint32())}[r.IntN(9)])
				mods.setPtr(20*i+12, names[r.IntN(len(names))])
			}
			a1 := int8([]uint8{0, 1, 2, 4, 8, 0x10, 0x20, 0x40, 0x80, uint8(r.Uint32())}[r.IntN(10)])
			ret = "none"
			if p := ctest_sub_413480(a1); p != nil {
				ret = GoWStringP(p)
			}
		}
		res = append(res, ret, calls)
	}
	require.Equal(t, "840bfb18b641531c8bd571a19886673a34623603", hashResults(res...))
}
