package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the copies of the texts of the strings, and the checksums of the
// items. The expected values are those of the original C code.

func TestTextsChecksums(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Sword", "Bow", "Rock")
	types := []uint16{uint16(s.Types.IndByID("Sword")), uint16(s.Types.IndByID("Bow")), uint16(s.Types.IndByID("Rock"))}
	t.Cleanup(func() {
		for _, ind := range types {
			s.Types.ByInd(int(ind)).InitDataSize = 0
		}
	})
	count := cmemmap(0x5D4594, 741308, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		var ret any
		switch r.IntN(2) {
		case 0:
			// The text (at 636, of memory the C code frees, or none), and the string (of a3 pairs of
			// bytes).
			a1 := newCmem(t, 640)
			if r.IntN(2) == 0 {
				old := newOwned(8)
				a1.setPtr(636, old)
			}
			// (Of the count of the minimum of 32 bits too: twice it is 0 (of no copy), and its
			// calloc fails.)
			a3 := []int{0, 1, 2, 5, 100, r.IntN(300), math.MinInt32}[r.IntN(7)]
			n := max(0, 2*a3)
			str := newCmem(t, n+1)
			for i := 0; i < n; i++ {
				str[i] = uint8(r.Uint32())
			}
			count.set32(0, r.Uint32())
			v := ctest_sub_428540((*textBufRec179)(intPtr(a1.addr(0))), str.ptr(0), int32(a3))
			p := unsafe.Pointer(uintptr(a1.u32(636)))
			// (Of the copy, which the test frees.)
			ret = []any{v, count.u32(0), p != nil, cmemAt(p, n).clone()}
			ctestFree(p)
		default:
			// The item (of its net code at 36, its type, its health at 556 (of its value at 0), its
			// init data at 692 (of the size of its type), and its name at 0), or none.
			item := newObject(t)
			item.set32(36, []uint32{0, 1, 0xFFFF, r.Uint32()}[r.IntN(4)])
			typ := types[r.IntN(len(types))]
			item.set16(4, typ)
			s.Types.ByInd(int(typ)).InitDataSize = uintptr([]int{0, 0, 1, 3, 4, 7, 8, 20}[r.IntN(8)])
			if r.IntN(4) != 0 {
				hp := newCmem(t, 4)
				hp.set32(0, r.Uint32())
				item.setPtr(556, hp)
			}
			if r.IntN(4) != 0 {
				data := newCmem(t, 24)
				for i := range data {
					data[i] = uint8(r.Uint32())
				}
				item.setPtr(692, data)
			}
			if r.IntN(4) != 0 {
				name := newCmem(t, 12)
				for i, n := 0, []int{0, 1, 3, 4, 5, 8, 11}[r.IntN(7)]; i < n; i++ {
					name[i] = uint8('a' + r.IntN(26))
				}
				item.setPtr(0, name)
			}
			p := item.ptr(0)
			if r.IntN(8) == 0 {
				p = nil
			}
			ret = ctest_sub_56FB60((*nox_object_t)(p))
		}
		res = append(res, ret)
	}
	require.Equal(t, "ee43967e8fc55b08f0bd4cc072fec883dd0fc771", hashResults(res...))
}
