package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that set values of the client (of the GUI, of walls, of phonemes, and
// of inventories). The expected values are those of the original C code.

func TestClientSetters(t *testing.T) {
	s := newTestServer(t)
	var vals []cmem
	for _, m := range [][2]int{
		{527720, 4}, {528268, 4}, {741304, 32}, {754052, 4}, {816408, 4}, {831252, 1}, {832464, 4},
		{1045452, 8}, {1046544, 4}, {1049544, 141}, {1049688, 4}, {1050012, 4}, {1062536, 16},
		{1096596, 4 * 10}, {1193504, 4}, {1308168, 4}, {1316980, 4},
	} {
		vals = append(vals, cmemmap(0x5D4594, uintptr(m[0]), m[1]).restored(t))
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		for _, m := range vals {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		v := int32([]uint32{0, 1, 2, 0x80, 0xFF, r.Uint32()}[r.IntN(6)])
		var ret any
		switch r.IntN(21) {
		case 0:
			ret = ctest_sub_41D1A0(v)
		case 1:
			ret = ctest_sub_41E4B0(v)
		case 2:
			str := newCstr(t, []string{"", "wall", "fifteen chars..", "sixteen chars...", "a longer name of a wall"}[r.IntN(5)])
			ret = memOff(0x5D4594, ctest_sub_4282D0(str.ptr(0), v))
		case 3:
			ret = ctest_sub_42EB90(v)
		case 4:
			ret = ctest_sub_43E8C0(v)
		case 5:
			ret = ctest_sub_450760(int8(v))
		case 6:
			ret = ctest_sub_450AF0(v)
		case 7:
			p := newCmem(t, 4)
			p.set32(0, uint32(v))
			ret = p.addr(0) == int32(uintptr(ctest_sub_4535E0(p.ptr(0))))
		case 8:
			ret = ctest_sub_4535F0(v)
		case 9:
			ret = ctest_sub_459D50(v)
		case 10:
			ret = ctest_sub_461440(v)
		case 11:
			ret = ctest_sub_463420(v)
		case 12:
			ret = ctest_sub_467410(v)
		case 13:
			ret = ctest_sub_467420(int8(v))
		case 14:
			ret = ctest_sub_467440(v)
		case 15:
			ret = ctest_sub_467450(v)
		case 16:
			ctest_sub_460EB0(int32([]int{-1, 0, 1, 139, 140, r.IntN(140), int(r.Uint32())}[r.IntN(7)]), int8(v))
		case 17:
			ret = ctest_nox_client_setPhonemeFrame_476E00(int32(r.IntN(10)))
		case 18:
			ret = ctest_nox_xxx_setSomeFunc_48A210(v)
		case 19:
			ret = ctest_sub_4A7A70(v)
		default:
			ret = ctest_sub_4BE800(v)
		}
		res = append(res, ret)
		for _, m := range vals {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "19aff090573af76447415cfb3d719c6b95416f70", hashResults(res...))
}
