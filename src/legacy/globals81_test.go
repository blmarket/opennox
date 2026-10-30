package legacy

import (
	"math/rand/v2"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the items of the inventory (in its grid, or dragged), the sounds of
// tables, the modes of the client, and the fields of packets. The expected values are those of the
// original C code.

func TestInventoryItemsFieldsModes(t *testing.T) {
	grid := cvar(ctestvar_nox_client_inventory_grid_1050020()).restored(t)
	// (The words past the grid, of other globals: the search of the items reads a cell past it, of
	// a count at 140 and up to 255 net codes.)
	past := cmemAt(unsafe.Add(grid.ptr(0), len(grid)), 1024).restored(t)
	cur := cmemmap(0x5D4594, 1049788, 8).restored(t)
	dragged := cmemmap(0x5D4594, 1049848, 4).restored(t)
	arr := cvar(ctestvar_nox_windows_arr_1093036()).restored(t)
	// A table (of pointers and flags, of 16 bytes) at 58132: not loaded for the tests.
	table := cmemmap(0x587000, 58132, 16*4).restored(t)
	mode := cmemmap(0x5D4594, 1090132, 2).restored(t)
	name := cmemmap(0x5D4594, 741688, 16).restored(t)
	// (Drawables of random words only in the fields of the items: random words of pointers could be
	// in the blocks.)
	newTestItem := func(r *rand.Rand) cmem {
		d := newCmem(t, ctestDrawableSize)
		for i := range d {
			d[i] = 0xEE
		}
		for _, off := range []int{128, 140, 292, 296, 448, 452} {
			d.set32(off, r.Uint32())
		}
		return d
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		for i := range grid {
			grid[i] = 0
		}
		// Items (of drawables of net codes at 128) in the grid.
		var ds testMems
		for c := 0; c < 84; c++ {
			if r.IntN(3) != 0 {
				continue
			}
			cell := grid[148*c:]
			d := newTestItem(r)
			cell.setPtr(0, d)
			cell.set32(132, []uint32{0, 1, 1, 2}[r.IntN(4)])
			n := 1 + r.IntN(3)
			cell.set8(140, uint8(n))
			for k := 0; k < n; k++ {
				cell.set32(4+4*k, uint32(100+r.IntN(20)))
			}
			ds = append(ds, d)
		}
		// A dragged item (of a net code at 128), or none.
		drag := newTestItem(r)
		drag.set32(128, uint32(100+r.IntN(30)))
		dragged.set32(0, 0)
		if r.IntN(3) != 0 {
			dragged.setPtr(0, drag)
		}
		ds = append(ds, drag)
		for i := range past {
			past[i] = 0xEE
		}
		for i := 0; i < 7; i++ {
			arr.set32(20*i, 0)
			arr.set32(20*i+4, 0xEE)
			arr.set32(20*i+8, 0xEE)
		}
		for i := range table {
			table[i] = uint8(r.Uint32())
		}
		ptrs := testMems{newCmem(t, 48), newCmem(t, 48)}
		for i := 0; i < 4; i++ {
			if k := r.IntN(3); k < 2 {
				table.setPtr(16*i, ptrs[k])
			} else {
				table.set32(16*i, 0)
			}
		}
		for _, p := range ptrs {
			for i := range p {
				p[i] = uint8(r.Uint32())
			}
		}
		mode.set16(0, uint16(r.Uint32()))
		w := []string{"", "a", "Pkt", "id of a packet"}[r.IntN(4)]
		copy(name, w)
		name[len(w)] = 0
		cur.set32(0, 0x77)
		cur.set32(4, 0x88)
		a1 := int32(100 + r.IntN(30))
		if r.IntN(3) == 0 {
			// (Of the dragged item.)
			drag.set32(128, uint32(a1))
		}
		all := append(testMems{grid}, ds...)
		// (Of no random words of the addresses of the blocks, by chance: of their refs in the
		// words of the blocks.)
		for _, d := range ds {
			nonAddr(all, d, 128, 140, 292, 296, 448, 452)
		}
		var ret any
		switch r.IntN(7) {
		case 0:
			ret = all.ref(uint32(ctest_sub_4676D0(a1)))
		case 1:
			ret = ctest_sub_467700(a1)
		case 2:
			// (Its result is the low word of the drawable of the cell found, or else of the dragged item
			// (or none), or a3: of an odd one, unlike the words of pointers.)
			a2, a3 := int16(r.Uint32()), int16(r.Uint32())|1
			v := ctest_sub_4675E0(a1, a2, a3)
			if cell := cur.u32(0); cell != 0x77 {
				ret = v == int16(cmemAt(unsafe.Pointer(uintptr(cell)), 4).u32(0))
			} else {
				ret = []any{v == int16(dragged.u32(0)), v == a3}
			}
		case 3:
			if r.IntN(8) == 0 {
				a1 = 0
			}
			v := ctest_sub_467930(a1, int32(r.IntN(100)), int32(r.IntN(100)))
			ret = all.ref(uint32(uintptr(unsafe.Pointer(v))))
		case 4:
			ret = ctest_sub_41DA10(int32(r.IntN(4)))
		case 5:
			ret = ctest_sub_470650(int8([]int{0, 1, 2, 3, 4, 5, -1}[r.IntN(7)]), int16(r.Uint32()))
		default:
			// A field (of data for the C code to free).
			f := newCmem(t, 16)
			for i := range f {
				f[i] = uint8(r.Uint32())
			}
			f.setPtr(8, nil)
			if r.IntN(4) != 0 {
				f.setPtr(8, newOwned(8))
			}
			ret = []any{ctest_sub_42C770(f.ptr(0)), f.clone()}
		}
		res = append(res, ret, all.ref(cur.u32(0)), cur.u32(4), startWords(all), ptrs[0].clone(), ptrs[1].clone())
		res = append(res, arr.u32(5*20+4), arr.u32(5*20+8), arr.u32(6*20+4), arr.u32(6*20+8), mode.clone())
		for i := 0; i < 4; i++ {
			res = append(res, ptrs.ref(table.u32(16*i)), table[16*i+4:16*i+16].clone())
		}
	}
	require.Equal(t, "84e1b886c6ca29dd8160122c4f1529eb78cee449", hashResults(res...))
}
