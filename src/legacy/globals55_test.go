package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that get guides of creatures (names and images), polygons, and names
// of quests, and set values of the client (of numbers of texts, and of colors). The expected
// values are those of the original C code.

func TestGuidesPolygons(t *testing.T) {
	var vals []cmem
	for _, m := range [][2]int{
		{740076, 28 * 42}, {811364, 8}, {1308188, 4}, {1308348, 4}, {1308728, 4}, {1308740, 4},
		{1316984, 16}, {371616, 4},
	} {
		vals = append(vals, cmemmap(0x5D4594, uintptr(m[0]), m[1]).restored(t))
	}
	cmemmap(0x5D4594, 1556152, 4).restored(t)
	qname := newCstr(t, "quest")
	// A table (of angles of directions) at 230056: not loaded for the tests.
	vals = append(vals, cmemmap(0x587000, 230056, 36).restored(t))
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		for _, m := range vals {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		guide := cmemmap(0x5D4594, 740076, 28*42)
		for i := 0; i < 42; i++ {
			guide.set32(28*i+4, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
		}
		// (A name of C, not a random value: the Go code can not return Go pointers to C.)
		name := cmemmap(0x5D4594, 1556152, 4)
		name.setPtr(0, []cmem{nil, qname}[r.IntN(2)])
		ind := int32([]int{-1, 0, 1, 2, 39, 40, 41, int(r.Uint32())}[r.IntN(8)])
		var ret any
		switch r.IntN(13) {
		case 0:
			// (The name at 1556152, or the settings of the server.)
			p := ctest_sub_4D70B0()
			if v := name.u32(0); v != 0 && uint32(uintptr(p)) == v {
				ret = "name"
			} else {
				ret = memOff(0x5D4594, p)
			}
		case 1:
			o := newObject(t)
			d := newCmem(t, 8)
			d.set32(0, uint32(r.IntN(3)-1))
			d.set32(4, uint32(r.IntN(3)-1))
			o.setPtr(692, d)
			ret = []any{ctest_sub_4F0490((*server.Object)(intPtr(o.addr(0)))), o.u16(124), o.u16(126)}
		case 2, 3, 4, 5:
			var str unsafe.Pointer
			if r.IntN(4) != 0 {
				str = newCstr(t, []string{"", "0", "12", "-7", "123abc", "x"}[r.IntN(6)]).ptr(0)
			}
			f := []func(unsafe.Pointer) int32{ctest_sub_4A7BA0, ctest_sub_4A7C40, ctest_sub_4A7CE0, ctest_sub_4A7D50}
			ret = f[r.IntN(4)](str)
		case 6:
			ret = ctest_sub_4BE810(int32(r.Uint32()), int32(r.Uint32()), int32(r.Uint32()), int8(r.Uint32()))
		case 7:
			a1 := int32([]int{-559023410, 0, 1, 2, 50}[r.IntN(5)])
			p := ctest_nox_xxx_polygonGetByIdx_4214A0(a1)
			if p == nil {
				ret = "nil"
			} else {
				ret = memOff(0x5D4594, p)
			}
		case 8:
			ret = ctest_nox_xxx_guiCreatureGetName_427240(ind)
		case 9:
			ret = ctest_nox_xxx_bookGetCreatureImg_427400(ind)
		case 10:
			ret = ctest_sub_427430(ind)
		default:
			p := newCmem(t, 8)
			ret = p.addr(0) == int32(uintptr(ctest_sub_435690(p.ptr(0))))
			res = append(res, p.clone())
		}
		res = append(res, ret)
		for _, m := range vals {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "68da7cd1e55738f6e306cd7887b35c0db6cd4a48", hashResults(res...))
}
