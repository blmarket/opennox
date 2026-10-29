package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that get values of the client and of the map (walls, guides, polygons,
// teams and hosts). The expected values are those of the original C code.

func TestClientGetters(t *testing.T) {
	var vals []cmem
	for _, m := range [][2]int{{527720, 4}, {534812, 4}, {739980, 16}, {740084, 28 * 8}, {741344, 12}, {754052, 4}} {
		vals = append(vals, cmemmap(0x5D4594, uintptr(m[0]), m[1]).restored(t))
	}
	// Tables (of names of guides, and of walls) at 70500 and 71276, and a value at 60072: not
	// loaded for the tests.
	for _, m := range [][2]int{{60072, 4}, {71276, 13 * 10}} {
		vals = append(vals, cmemmap(0x587000, uintptr(m[0]), m[1]).restored(t))
	}
	head := cmemmap(0x5D4594, 599460, 12).restored(t)
	// (Names of guides: pointers of C, not random values, for the checks of cgo of the pointers.)
	guides := cmemmap(0x587000, 70500, 4*8).restored(t)
	var strs testMems
	for i := 0; i < 8; i++ {
		strs = append(strs, newCstr(t, "guide"))
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		for _, m := range vals {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		for i := 0; i < 8; i++ {
			guides.setPtr(4*i, []cmem{nil, strs[i]}[r.IntN(2)])
		}
		// The list (of teams) at 599460: empty (of the head), or of an item.
		var items testMems
		if r.IntN(2) == 0 {
			head.setPtr(0, head)
			head.setPtr(8, head)
		} else {
			it := newCmem(t, 64)
			it.set32(8, []uint32{0, r.Uint32()}[r.IntN(2)])
			head.setPtr(0, it)
			items = append(items, it)
		}
		i := int32(r.IntN(8))
		var ret any
		switch r.IntN(17) {
		case 0:
			ret = ctest_sub_41D1B0()
		case 1:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_sub_41FA40()))
		case 2:
			ret = ctest_sub_4200E0()
		case 3:
			ret = ctest_sub_420100()
		case 4:
			ret = ctest_sub_4207E0()
		case 5:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_nox_xxx_polygonGetAngle_421030(i)))
		case 6:
			ret = ctest_nox_xxx_wallGet_426A30()
		case 7:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_nox_xxx_mapGetWallSize_426A70()))
		case 8:
			ret = strs.ref(uint32(uintptr(ctest_nox_xxx_guideNameByN_427230(i))))
		case 9:
			ret = ctest_nox_xxx_guideGetDescById_4272E0(i)
		case 10:
			ret = ctest_nox_xxx_guideGetUnitSize_427460(i)
		case 11:
			ret = append(items, head).ref(uint32(uintptr(ctest_sub_425A50())))
		case 12:
			ctest_nox_xxx_wallBreakableCounterClear_429520()
		case 13:
			ctest_nox_xxx_wallSecretCounterClear_4297B0()
		case 14:
			ret = ctest_sub_42EBA0()
		case 15:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_nox_xxx_getHostInfoPtr_431770()))
		default:
			ret = ctest_nox_xxx_wall_42A6C0(uint8(r.IntN(10)), uint8(r.IntN(13)))
		}
		res = append(res, ret)
		for _, m := range vals {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "df2654d778354a21ae19d7cda1b137820ca6bdf2", hashResults(res...))
}
