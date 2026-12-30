package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of objects (their players, owners, pixies, and flags of players), and
// of tables of names and values. The expected values are those of the original C code.

func TestObjectOwners(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(func() { s.Objs.List = nil })
	setTestTypes(t, s, "Wolf", "Pixie")
	pixie := cmemmap(0x5D4594, 1567728, 4).restored(t)
	// Tables (of names, or ids, and values) at 205224, 207108 and 207796: not loaded for the
	// tests.
	names := []string{"Alpha", "Beta", "Gamma", "Delta", "Alpha"}
	table := cmemmap(0x587000, 205224, 8*(len(names)+1)).restored(t)
	tables := []cmem{cmemmap(0x587000, 207108, 12*6).restored(t), cmemmap(0x587000, 207796, 12*6).restored(t)}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		pixie.set32(0, []uint32{0, 0, 1, 2}[r.IntN(4)])
		for i := range table {
			table[i] = 0
		}
		n := r.IntN(len(names) + 1)
		for i := 0; i < n; i++ {
			table.setPtr(8*i, newCstr(t, names[i]))
			table.set32(8*i+4, []uint32{0, r.Uint32()}[r.IntN(2)])
		}
		// (The end, of no name, of a value or not.)
		table.set32(8*n+4, []uint32{0, r.Uint32()}[r.IntN(2)])
		for _, tb := range tables {
			for i := range tb {
				tb[i] = 0
			}
			for i, n := 0, r.IntN(6); i < n; i++ {
				tb.set32(12*i, uint32([]int{0, 1, 9, 27, 34, 41, r.IntN(80)}[r.IntN(7)]))
				tb.set32(12*i+4, []uint32{0, 1, 0x1000000, r.Uint32()}[r.IntN(4)])
				tb.set32(12*i+8, r.Uint32())
			}
		}
		obj := func() cmem {
			o := testUnit(t, r)
			if r.IntN(4) == 0 {
				// (Not a unit, of other flags.)
				o.set32(8, []uint32{1, r.Uint32() &^ 4}[r.IntN(2)])
			}
			o.set32(4, uint32(r.IntN(3)))
			o.set32(52, r.Uint32())
			o.set32(140, r.Uint32())
			o.set32(144, r.Uint32())
			return o
		}
		// Objects of the server, and owners (at 508).
		var objs testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			objs = append(objs, obj())
		}
		h, _ := linkList(objs, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		o, o2 := obj(), obj()
		for p, n := o2, r.IntN(4); n > 0; n-- {
			owner := obj()
			p.setPtr(508, owner)
			p = owner
			objs = append(objs, owner)
		}
		// A name of the table, or not.
		name := names[r.IntN(len(names))]
		if r.IntN(4) == 0 {
			name = "Unknown"
		}
		pname := newCmem(t, 4)
		pname.setPtr(0, newCstr(t, name))
		refs := append(testMems{o, o2, cmemAt(unsafe.Pointer(uintptr(o.u32(748))), 400)}, objs...)
		var ret any
		switch r.IntN(8) {
		case 0:
			ret = ctest_sub_4E80C0(int8([]int{0, 1, 5, 31, 32, -1}[r.IntN(6)]))
		case 1:
			p := o.ptr(0)
			if r.IntN(8) == 0 {
				p = nil
			}
			ret = refs.ref(uint32(ctest_sub_4E81D0((*nox_object_t)(p))))
		case 2:
			p, p2 := o.ptr(0), o2.ptr(0)
			switch r.IntN(8) {
			case 0:
				p = nil
			case 1:
				p2 = nil
			case 2:
				p2 = p
			}
			ctest_sub_4E7540((*nox_object_t)(p), (*nox_object_t)(p2))
		case 3:
			a2 := o2.addr(0)
			if r.IntN(8) == 0 {
				a2 = 0
			}
			ret = refs.ref(uint32(ctest_sub_4EB9B0((*server.Object)(intPtr(o.addr(0))), a2)))
		case 4:
			ret = ctest_sub_4F2530(int32([]int{0, 1, 9, 27, 34, 41, r.IntN(80)}[r.IntN(7)]))
		case 5:
			ret = ctest_sub_4F24E0(int32([]int{0, 1, 9, 27, 34, 41, r.IntN(80)}[r.IntN(7)]))
		case 6:
			p := pname.ptr(0)
			if r.IntN(8) == 0 {
				p = nil
			}
			ret = ctest_sub_4ECC00(p)
		default:
			init := newCmem(t, 8)
			init.setPtr(4, pname)
			o.setPtr(692, init)
			o.set32(8, []uint32{0, 0x10000000, r.Uint32()}[r.IntN(3)])
			ret = ctest_sub_4ECBD0((*server.Object)(intPtr(o.addr(0))))
		}
		res = append(res, ret, pixie.u32(0))
		// (A pointer to one of the blocks, or the value: random values can be in the blocks.)
		exact := func(v uint32) any {
			for i, m := range refs {
				if v == uint32(m.addr(0)) {
					return []int{i}
				}
			}
			return v
		}
		for _, m := range refs {
			// (Of the values of the objects and data, but pointers.)
			res = append(res, exact(m.u32(0)))
			for _, off := range []int{4, 16, 52, 140, 144} {
				res = append(res, m.u32(off))
			}
		}
		for _, m := range []cmem{o, o2} {
			pi := cmemAt(unsafe.Pointer(uintptr(cmemAt(unsafe.Pointer(uintptr(m.u32(748))), 400).u32(276))), 4000)
			res = append(res, pi.u32(3600), pi.u32(3604), pi.u32(3608))
		}
	}
	require.Equal(t, "d2899eea6f9f88a78070df46306f8b1a1529a9ef", hashResults(res...))
}
