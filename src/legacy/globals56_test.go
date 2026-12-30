package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of tables of the client (of 32 entries of ids, at 1200916), and that
// set and clear values of the client (of inventories, of colors, of animations, and of windows).
// The expected values are those of the original C code.

func TestClientTables(t *testing.T) {
	var vals []cmem
	for _, m := range [][2]int{
		{1200916, 16 * 33}, {1049544, 140}, {1090128, 7}, {1062580, 8}, {1096456, 8},
		{1193372, 4 * 4}, {1193388, 44 * 4},
	} {
		vals = append(vals, cmemmap(0x5D4594, uintptr(m[0]), m[1]).restored(t))
	}
	// Colors at 142296: not loaded for the tests.
	vals = append(vals, cmemmap(0x587000, 142296, 12).restored(t))
	table := vals[0]
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		for _, m := range vals {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		// (Ids of 0 to 3, of entries in use, at 12, or not; and of the word past the table.)
		for i := 0; i < 33; i++ {
			table.set32(16*i, uint32(r.IntN(4)))
			table.set32(16*i+12, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
		}
		id := int32(r.IntN(5))
		var ret any
		switch r.IntN(10) {
		case 0:
			p := ctest_sub_495020(id)
			if p == nil {
				ret = "nil"
			} else {
				ret = memOff(0x5D4594, p)
			}
		case 1:
			ret = ctest_sub_4950C0(id)
		case 2:
			ret = ctest_sub_4950F0(id, int8(r.Uint32()))
		case 3:
			ret = ctest_sub_495150(id, int16(r.Uint32()))
		case 4:
			ret = ctest_sub_45DB90()
		case 5:
			c := newCmem(t, 12)
			for i := range c {
				c[i] = uint8(r.Uint32())
			}
			ret = ctest_sub_469B90((*rgb56)(c.ptr(0)))
		case 6:
			ret = ctest_sub_470680()
		case 7:
			ret = ctest_sub_4673F0(int32(r.Uint32()), int32(r.Uint32()))
		case 8:
			ret = ctest_sub_473960()
		default:
			src := newCmem(t, 44)
			for i := range src {
				src[i] = uint8(r.Uint32())
			}
			ret = ctest_sub_489FF0(int32(r.IntN(4)), int32(r.Uint32()), src.ptr(0))
		}
		res = append(res, ret)
		for _, m := range vals {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "9aefb0347f4a5920f17f539237eace77d6f47169", hashResults(res...))
}
