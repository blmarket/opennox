package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that set the types of scorches (of a table of names), remove the
// protections of keys, and set the statuses of animations. The expected values are those of the
// original C code.

func TestScorchesProtectionsAnims(t *testing.T) {
	s := newTestServer(t)
	// A table (of names and types, of 8 bytes) at 276824: not loaded for the tests.
	table := cmemmap(0x587000, 276824, 24).restored(t)
	inited := cmemmap(0x5D4594, 2488636, 4).restored(t)
	head := cvar(ctestvar_dword_5d4594_2516344()).restored(t)
	tail := cvar(ctestvar_dword_5d4594_2516352()).restored(t)
	sum := cvar(ctestvar_dword_5d4594_2516328()).restored(t)
	key := cvar(ctestvar_dword_5d4594_2516348()).restored(t)
	cnt := cmemmap(0x587000, 311204, 2).restored(t)
	names := []string{"Wolf", "Scorch", "SmallScorch", "LargeScorch"}
	var strs testMems
	for _, n := range append(names, "Unknown") {
		strs = append(strs, newCstr(t, n))
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setTestTypes(t, s, names[:1+r.IntN(len(names))]...)
		for i := range table {
			table[i] = uint8(r.Uint32())
		}
		for i := 0; i < 3; i++ {
			table.setPtr(8*i, strs[r.IntN(len(strs))])
		}
		inited.set32(0, r.Uint32())
		var ret any
		switch r.IntN(3) {
		case 0:
			ret = ctest_nox_xxx_scorchInit_537BD0()
		case 1:
			// Protections (of keys, for the C code to free), and a key to remove (or not).
			n := r.IntN(4)
			ps := make([]cmem, n)
			for i := range ps {
				ps[i] = newOwned(16)
				ps[i].set32(0, uint32(r.IntN(4)))
				ps[i].set32(4, r.Uint32())
			}
			for i := range ps {
				if i > 0 {
					ps[i].setPtr(12, ps[i-1])
				}
				if i+1 < n {
					ps[i].setPtr(8, ps[i+1])
				}
			}
			head.set32(0, 0)
			tail.set32(0, 0)
			if n > 0 {
				head.setPtr(0, ps[0])
				tail.setPtr(0, ps[n-1])
			}
			sum.set32(0, r.Uint32())
			key.set32(0, uint32(r.IntN(2)))
			cnt.set16(0, uint16(10+n))
			a1 := newCmem(t, 4)
			a1.set32(0, uint32(r.IntN(4)))
			ret = []any{ctest_sub_56F4F0(a1.ptr(0)), a1.u32(0), sum.u32(0), cnt.u16(0)}
			// (The protections left, freed.)
			live := make([]bool, n)
			for i := range live {
				live[i] = true
			}
			for i := range ps {
				if !contains(protectionsAll(head), uint32(ps[i].addr(0))) {
					live[i] = false
				}
			}
			ret = append(ret.([]any), protections(head, ps, live))
			for i := range ps {
				if live[i] {
					ctestFree(ps[i].ptr(0))
				}
			}
			head.set32(0, 0)
			tail.set32(0, 0)
		default:
			// (Of the classes that the Go code of the statuses marks without the server, of the
			// objects of the tests.)
			o := newObject(t)
			o.set32(8, []uint32{4, 0x400000, 0x20000000}[r.IntN(3)])
			o.set32(20, []uint32{0, 1, 2, r.Uint32()}[r.IntN(4)])
			ctest_nox_xxx_createFnAnim_54CA50((*nox_object_t)(intPtr(o.addr(0))))
			ret = o.clone()
		}
		// (The types of the table, but its names.)
		res = append(res, ret, table.u32(4), table.u32(12), table.u32(20), inited.clone())
	}
	require.Equal(t, "dd2cecaf76e43766572098107c225f817ef5dd23", hashResults(res...))
}
