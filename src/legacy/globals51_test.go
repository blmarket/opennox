package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that get and set values of the client (of the GUI: quests, spells,
// cursors, colors and rectangles). The expected values are those of the original C code.

func TestGUIGetters(t *testing.T) {
	var vals []cmem
	for _, m := range [][2]int{
		{831252, 1}, {832468, 4}, {1045452, 8}, {1045488, 20}, {1045696, 4}, {1046544, 4}, {1047928, 4},
		{1048140, 1}, {1049688, 4}, {1049868, 1}, {1062536, 1}, {1064848, 4}, {1087256, 56 * 10},
		{1096520, 4}, {1096672, 4}, {1098380, 16}, {1193128, 1}, {1303504, 1},
	} {
		vals = append(vals, cmemmap(0x5D4594, uintptr(m[0]), m[1]).restored(t))
	}
	// Tables (of 10, of 8 bytes) at 128968 and 145584: not loaded for the tests.
	for _, off := range []uintptr{128968, 145584} {
		vals = append(vals, cmemmap(0x587000, off, 8*10).restored(t))
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		for _, m := range vals {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		// (A state of 0 to 3, at 1049868.)
		cmemmap(0x5D4594, 1049868, 1)[0] = []uint8{0, 1, 2, 3, uint8(r.Uint32())}[r.IntN(5)]
		// (A rectangle, at 1098380, of small values.)
		rect := cmemmap(0x5D4594, 1098380, 16)
		for i := 0; i < 16; i += 4 {
			rect.set32(i, uint32(r.IntN(9)-4))
		}
		var ret any
		switch r.IntN(25) {
		case 0:
			ret = ctest_sub_450750()
		case 1:
			ctest_nox_gui_setQuestStage_450B00(int32(r.Uint32()))
		case 2:
			ret = ctest_nox_gui_getQuestStage_450B10()
		case 3:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_sub_453600()))
		case 4:
			ret = ctest_sub_453610()
		case 5:
			src := newCmem(t, 20)
			for i := range src {
				src[i] = uint8(r.Uint32())
			}
			ctest_sub_453F70(src.ptr(0))
		case 6:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_sub_453F90()))
		case 7:
			o := newCmem(t, 64)
			o[56] = uint8(r.Uint32())
			ret = ctest_sub_457120((*server.Team)(intPtr(o.addr(0))))
		case 8:
			ctest_sub_4573B0()
		case 9:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_sub_459870()))
		case 10:
			ret = ctest_sub_459D60()
		case 11:
			ret = ctest_sub_4604E0()
		case 12:
			ret = ctest_nox_xxx_guiSpell_460650()
		case 13:
			ret = ctest_sub_461450()
		case 14:
			ret = ctest_sub_467430()
		case 15:
			ret = ctest_sub_467C80()
		case 16:
			ret = memOff(0x587000, unsafe.Pointer(ctest_nox_xxx_getAmbientColor_469BB0()))
		case 17:
			ret = ctest_sub_469FA0()
		case 18:
			ctest_nox_xxx____setargv_11_473920()
		case 19:
			ret = ctest_sub_46FEB0(uint8(r.IntN(10)))
		case 20:
			ret = ctest_nox_xxx_guiCursor_477600()
		case 21:
			p := newCmem(t, 8)
			p.set32(0, uint32(r.IntN(11)-5))
			p.set32(4, uint32(r.IntN(11)-5))
			ret = ctest_sub_479880((*int2)(p.ptr(0)))
		case 22:
			ret = ctest_sub_47DBC0()
		case 23:
			ctest_sub_49BBB0()
		default:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_sub_4A7EF0()))
		}
		res = append(res, ret)
		for _, m := range vals {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "cbee3f657b945dd72e50b179c48755fbc0577cc8", hashResults(res...))
}
