package legacy

import (
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions with globals: inventory stacks, journal values, lists of drawables,
// redraws of tiles, and the EDGE section of thing.bin. The expected values are those of the
// original C code.

func TestInventoryAndJournalValues(t *testing.T) {
	grid := cvar(ctestvar_nox_client_inventory_grid_1050020()).restored(t)
	for i := range grid {
		grid[i] = 0
	}
	d := newCmem(t, ctestDrawableSize)
	d.set32(108, 7)
	grid.setPtr(148*30, d)
	grid.set8(148*30+140, 3)
	require.Equal(t, int32(3), ctest_sub_467850(7))
	require.Equal(t, int32(0), ctest_sub_467850(8))

	quests := cvar(ctestvar_dword_5d4594_1570272()).restored(t)
	cmemmap(0x5D4594, 1570140, 132).restored(t)
	q := newCmem(t, 148)
	copy(q, "a:b")
	q.set32(136, 0x1234)
	quests.setPtr(0, q)
	require.Equal(t, int32(0x1234), ctest_sub_500750(newCstr(t, "A:B").ptr(0)))
	require.Equal(t, int32(0), ctest_sub_500750(newCstr(t, "a:c").ptr(0)))
}

func TestDrawableLists(t *testing.T) {
	arr := cvar(ctestvar_array_5D4594_1049872()).restored(t)
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		var ds testMems
		for k := 0; k < 9; k++ {
			arr.set32(4*k, 0)
		}
		for i := 0; i < 1+r.IntN(5); i++ {
			d := newCmem(t, ctestDrawableSize)
			d.set32(112, []uint32{0, 0x2000000, 0x2000000, 0xFFFFFFFF}[r.IntN(4)])
			d.set32(116, []uint32{0, 0x10, 0x40, 0x100, 0x140, 0x150}[r.IntN(6)])
			d.set32(368, 0xEE)
			d.set32(372, 0xEE)
			ds = append(ds, d)
			res = append(res, ds.ref(uint32(uintptr(ctest_sub_4623E0(d.ptr(0), int32(r.IntN(3)))))))
		}
		all := append(testMems{arr}, ds...)
		res = append(res, all.words())
	}
	require.Equal(t, "edf3124acac0c4e26e0fe3b3723e410becd477ec", hashResults(res...))
}

func TestTileCheckRedraw(t *testing.T) {
	gx := cvar(ctestvar_dword_5d4594_3798812()).restored(t)
	gy := cvar(ctestvar_dword_5d4594_3798816()).restored(t)
	defs := cvar(ctestvar_nox_tile_defs_arr()).restored(t)
	gridp := cvar(ctestvar_ptr_5D4594_2650668()).restored(t)
	for i := range defs {
		defs[i] = 0
	}
	defs.set8(60*3+58, 1)
	defs.set8(60*5+58, 3)
	defs.set8(60*6+58, 2)
	rows := newCmem(t, 4*128)
	var cells []cmem
	for i := 0; i < 128; i++ {
		row := newCmem(t, 44*128)
		rows.setPtr(4*i, row)
		cells = append(cells, row)
	}
	gridp.setPtr(0, rows)
	vp := newCmem(t, 52)
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		for _, row := range cells {
			for x := 0; x < 128; x++ {
				row.set8(44*x, 0)
			}
		}
		for k := 0; k < r.IntN(4); k++ {
			c := cells[r.IntN(128)][44*r.IntN(128):]
			c.set8(0, uint8(1+r.IntN(3)))
			c.set32(4, uint32(r.IntN(8)))
			c.set32(24, uint32(r.IntN(8)))
		}
		// (Beyond 127, the C code reads before the grid.)
		gx.set32(0, uint32(r.IntN(128)))
		gy.set32(0, uint32(r.IntN(128)))
		vp.set32(0, uint32(r.IntN(100)))
		vp.set32(4, uint32(r.IntN(100)))
		vp.set32(16, uint32(r.IntN(3000)))
		vp.set32(20, uint32(r.IntN(3000)))
		res = append(res, ctest_nox_xxx_tileCheckRedrawMB_482570((*nox_draw_viewport_t)(vp.ptr(0))))
	}
	// One tile to redraw, around the bounds of the area checked.
	set := func(x, y int, v uint8) {
		c := cells[x][44*y:]
		c.set8(0, v)
		c.set32(4, 3)
		c.set32(24, 3)
	}
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		gxv, gyv := 100+r.IntN(28), 100+r.IntN(28)
		x := []int{r.IntN(128), 127, 127 - gxv}[r.IntN(3)]
		y := []int{r.IntN(128), 127, 127 - gyv}[r.IntN(3)]
		set(x, y, uint8(1+r.IntN(2)))
		gx.set32(0, uint32(gxv))
		gy.set32(0, uint32(gyv))
		vp.set32(0, uint32(r.IntN(50)))
		vp.set32(4, uint32(r.IntN(50)))
		vp.set32(16, uint32(r.IntN(2000)))
		vp.set32(20, uint32(r.IntN(2000)))
		res = append(res, ctest_nox_xxx_tileCheckRedrawMB_482570((*nox_draw_viewport_t)(vp.ptr(0))))
		set(x, y, 0)
	}
	require.Equal(t, "83247836a2adfc8059fa896dbe7efe53df5e72d1", hashResults(res...))
}

// edgeSection is an EDGE section of thing.bin, after its name.
func edgeSection(name string, v28, v17, v19 uint8, flag uint8, refs []string, end uint32) []byte {
	var b []byte
	i32 := func(v uint32) { b = binary.LittleEndian.AppendUint32(b, v) }
	b = append(b, 0, 0, 0, 0, uint8(len(name)))
	b = append(b, name...)
	i32(0x11)
	i32(0x22)
	b = append(b, 0x33, v28, 0x44, flag)
	if flag == 1 {
		return b
	}
	b = append(b, v17, v19)
	n := 2 * int(v28) * (int(v17) + int(v19))
	for k := 0; k < n; k++ {
		if k < len(refs) {
			i32(0xFFFFFFFF)
			b = append(b, 0, uint8(len(refs[k])))
			b = append(b, refs[k]...)
		} else {
			i32(uint32(k))
		}
	}
	i32(end)
	return b
}

func TestThingReadEDGE411850(t *testing.T) {
	cnt := cvar(ctestvar_dword_5d4594_251572()).restored(t)
	edges := cmemmap(0x85B3FC, 28644, 60*4).restored(t)
	def := cmemmap(0x5D4594, 251580, 1).restored(t)
	def.set8(0, 'D')
	var res []any
	for _, c := range []struct {
		n    uint32
		data []byte
	}{
		{64, edgeSection("x", 1, 1, 1, 0, nil, 0x454E4420)},
		{63, edgeSection("y", 1, 1, 1, 0, nil, 0x454E4420)},
		{0, edgeSection("Edge", 1, 1, 1, 1, nil, 0x454E4420)},
		{1, edgeSection("EdgeName", 2, 1, 2, 0, []string{"ref", "other"}, 0x454E4420)},
		{2, edgeSection("e", 0, 3, 3, 0, nil, 0x454E4420)},
		{3, edgeSection("bad", 1, 1, 0, 0, []string{"a"}, 0x454E4421)},
		{0, edgeSection("long name of thirty chars.....", 1, 0, 1, 0, nil, 0x454E4420)},
	} {
		for i := range edges {
			edges[i] = 0xEE
		}
		cnt.set32(0, c.n)
		a2 := newCmem(t, 64)
		r, off := memfileCall(t, c.data, func(f unsafe.Pointer) int32 { return ctest_nox_thing_read_EDGE_411850((*nox_memfile)(f), a2.ptr(0)) })
		res = append(res, r, off, cnt.u32(0), edges.clone(), a2.clone())
	}
	require.Equal(t, "b92716dbd9a30d104eb047dd199e270b218c01de", hashResults(res...))
}
