package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that allocate and free (with the C heap) mapgen buffers and rooms, the
// tile grid, tile images, monster definitions, and lists of maps and walls. The expected values
// are those of the original C code.

func TestMapgenBuffers(t *testing.T) {
	buf := cvar(ctestvar_dword_5d4594_2487556()).restored(t)
	buf2 := cvar(ctestvar_dword_5d4594_2487672()).restored(t)
	buf3 := cvar(ctestvar_dword_5d4594_1193360()).restored(t)
	grid := cvar(ctestvar_dword_5d4594_2487532()).restored(t)
	cnt := cvar(ctestvar_dword_5d4594_2487540()).restored(t)

	buf.set32(0, 0x1234)
	require.Equal(t, int32(1), ctest_nox_xxx_mapgenAllocBuffer_5213E0())
	require.NotEqual(t, uint32(0x1234), buf.u32(0))
	require.NotZero(t, buf.u32(0))
	b := cmemAt(unsafe.Pointer(uintptr(buf.u32(0))), 0x2000)
	require.Equal(t, make([]byte, 0x2000), []byte(b))
	p := buf.u32(0)
	ctest_nox_xxx_mapgenFreeBuffer_521400()
	require.Equal(t, p, buf.u32(0))

	m := newOwned(16)
	buf2.setPtr(0, m)
	ctest_sub_526A90()
	require.Equal(t, uint32(m.addr(0)), buf2.u32(0))

	for _, own := range []bool{false, true} {
		m = nil
		if own {
			m = newOwned(16)
		}
		buf3.setPtr(0, m)
		require.Equal(t, int32(1), ctest_sub_4896E0())
		require.Equal(t, m == nil, buf3.u32(0) == 0)
	}

	for _, n := range []int32{-1, 0, 1, 4} {
		rows := newOwned(4 * 4)
		for i := 0; i < int(n); i++ {
			rows.setPtr(4*i, newOwned(8))
		}
		grid.setPtr(0, rows)
		cnt.set32(0, uint32(n))
		ctest_sub_520F80()
		require.Equal(t, uint32(rows.addr(0)), grid.u32(0))
		require.Equal(t, uint32(n), cnt.u32(0))
	}
}

func TestTileGridAlloc(t *testing.T) {
	grid := cvar(ctestvar_ptr_5D4594_2650668()).restored(t)
	grid.set32(0, 0x1234)
	require.Equal(t, int32(1), ctest_nox_xxx_tileAlloc_410F60_init())
	require.NotEqual(t, uint32(0x1234), grid.u32(0))
	rows := cmemAt(unsafe.Pointer(uintptr(grid.u32(0))), 4*128)
	seen := make(map[uint32]bool)
	for i := 0; i < 128; i++ {
		p := rows.u32(4 * i)
		require.NotZero(t, p)
		require.False(t, seen[p])
		seen[p] = true
		row := cmemAt(unsafe.Pointer(uintptr(p)), 44*128)
		require.Equal(t, make([]byte, 44*128), []byte(row))
	}
	// Some rows are freed by the C code before, which nox_xxx_tileFree_410FC0_free skips.
	for _, i := range []int{0, 5, 127} {
		ctestFree(unsafe.Pointer(uintptr(rows.u32(4 * i))))
		rows.set32(4*i, 0)
	}
	before := rows.clone()
	ctest_nox_xxx_tileFree_410FC0_free()
	require.Equal(t, before, rows.clone())
	ctestFree(rows.ptr(0))
}

func TestFreeTileDefs(t *testing.T) {
	cnt := cvar(ctestvar_nox_tile_def_cnt()).restored(t)
	defs := cvar(ctestvar_nox_tile_defs_arr()).restored(t)
	var res []any
	for _, n := range []int{0, 1, 3, 176} {
		for i := range defs {
			defs[i] = 0xEE
		}
		for i := 0; i < 176; i++ {
			switch {
			case i >= n:
				defs.set32(60*i+32, 0x1234)
			case i%3 == 1:
				defs.set32(60*i+32, 0)
			default:
				defs.setPtr(60*i+32, newOwned(8))
			}
		}
		cnt.set32(0, uint32(n))
		res = append(res, ctest_nox_free_tile_defs(), cnt.u32(0), defs.clone())
	}
	require.Equal(t, "174fc759e4832567a062e5ffe501c81e02c2eb82", hashResults(res...))
}

func TestMonsterListFree(t *testing.T) {
	head := cvar(ctestvar_nox_monsterBin_head_2386924()).restored(t)
	for _, n := range []int{0, 1, 3} {
		head.set32(0, 0)
		for i := 0; i < n; i++ {
			m := newOwned(248)
			m.set32(244, head.u32(0))
			head.setPtr(0, m)
		}
		require.Nil(t, ctest_nox_xxx_monsterListFree_5174F0())
		require.Zero(t, head.u32(0))
	}
}

// newMapgenRoom is a room (in C memory, for the C code to free) with n objects.
func newMapgenRoom(n int) cmem {
	r := newOwned(ctestRoomSize)
	for i := 0; i < n; i++ {
		o := newOwned(28)
		o.set32(24, r.u32(368))
		r.setPtr(368, o)
	}
	return r
}

func TestMapgenFreeRooms(t *testing.T) {
	head := cvar(ctestvar_dword_5d4594_2487560()).restored(t)
	for _, n := range []int{0, 1, 4} {
		head.set32(0, 0)
		for i := 0; i < n; i++ {
			r := newMapgenRoom(i % 3)
			r.set32(56, head.u32(0))
			head.setPtr(0, r)
		}
		require.Nil(t, ctest_nox_xxx_mapGenFreeTopRoom_521A40())
		require.Zero(t, head.u32(0))
	}
	for n := 0; n < 3; n++ {
		ctest_sub_521A10(newMapgenRoom(n).ptr(0))
	}
}

// listOfOwned makes the list at head of n items (in C memory, for the C code to free).
func listOfOwned(head cmem, n int) []uint32 {
	ctest_nox_common_list_clear_425760(head.ptr(0))
	var items []uint32
	for i := 0; i < n; i++ {
		it := newOwned(16)
		it.set32(12, uint32(i))
		ctest_sub_425900(head.ptr(0), it.ptr(0))
		items = append(items, uint32(it.addr(0)))
	}
	return items
}

func TestMapListFree(t *testing.T) {
	head := cvar(ctestvar_nox_common_maplist()).restored(t)
	for _, n := range []int{0, 1, 3} {
		listOfOwned(head, n)
		ctest_nox_common_maplist_free_4D0970()
		a := uint32(head.addr(0))
		require.Equal(t, []uint32{a, a, a}, []uint32{head.u32(0), head.u32(4), head.u32(8)})
	}
}

func TestWallListFree(t *testing.T) {
	head := cmemmap(0x5D4594, 1599676, 12).restored(t)
	flag := cvar(ctestvar_dword_5d4594_1599688()).restored(t)
	for _, n := range []int{0, 1, 3} {
		listOfOwned(head, n)
		a := uint32(head.addr(0))
		flag.set32(0, 0)
		require.Nil(t, ctest_sub_509CB0())
		items := testListItems(head)
		require.Equal(t, n, len(items))
		flag.set32(0, 7)
		p := uint32(uintptr(ctest_sub_509CB0()))
		if n == 0 {
			require.Zero(t, p)
		} else {
			require.Equal(t, items[0], p)
		}
		require.Equal(t, []uint32{a, a, a}, []uint32{head.u32(0), head.u32(4), head.u32(8)})
		require.Equal(t, uint32(7), flag.u32(0))
	}
}

// testListItems are the items of the list at head, from its first one.
func testListItems(head cmem) []uint32 {
	var res []uint32
	for p := head.u32(0); p != uint32(head.addr(0)); p = cmemAt(unsafe.Pointer(uintptr(p)), 4).u32(0) {
		res = append(res, p)
	}
	return res
}
