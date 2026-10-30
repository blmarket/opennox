package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the tables of the kinds of objects (of 12 bytes, and of lists of
// ids). The expected values are those of the original C code.

func TestKindTables(t *testing.T) {
	// A table (of ids, flags and others, of 12 bytes) at 207796, and a table of lists (of a word
	// and ids, to 0) at 207032: not loaded for the tests.
	kinds := cmemmap(0x587000, 207796, 12*9).restored(t)
	lists := cmemmap(0x587000, 207032, 4*7).restored(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		ids := func() uint32 { return uint32(1 + r.IntN(12)) }
		for i := range kinds {
			kinds[i] = 0xEE
		}
		n := r.IntN(9)
		for i := 0; i < n; i++ {
			kinds.set32(12*i, ids())
			kinds.set32(12*i+4, []uint32{0, 1, 0x01000000, r.Uint32()}[r.IntN(4)])
		}
		kinds.set32(12*n, 0)
		var mems testMems
		m := r.IntN(7)
		for i := 0; i < m; i++ {
			l := newCmem(t, 4*6)
			l.set32(0, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			k := r.IntN(5)
			for j := 0; j < k; j++ {
				l.set32(4+4*j, ids())
			}
			l.set32(4+4*k, 0)
			lists.setPtr(4*i, l)
			mems = append(mems, l)
		}
		lists.set32(4*m, 0)
		res = append(res, ctest_sub_4F2EF0(int32(ids())))
	}
	require.Equal(t, "b2596d72ee7587814267be287fb0b0f7f729ddfd", hashResults(res...))
}
