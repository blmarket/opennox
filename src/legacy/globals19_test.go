package legacy

import (
	"math/rand/v2"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that set tiles and edges of the map (with variations at random) for
// the map generator. The expected values are those of the original C code.

// mapgenTiles is the state of the tile functions of the map generator: the edges, the rows of the
// grid, and subtiles of a free list.
type mapgenTiles struct {
	edges cmem
	defs  cmem
	table cmem
	rows  cmem
	cells []cmem
	free  cmem
	pool  cmem
}

func newMapgenTiles(t *testing.T) *mapgenTiles {
	m := &mapgenTiles{
		edges: cmemmap(0x85B3FC, 28644, 60*64).restored(t),
		defs:  cvar(ctestvar_nox_tile_defs_arr()).restored(t),
		table: cmemmap(0x587000, 282736, 4*120).restored(t),
		free:  cvar(ctestvar_dword_5d4594_588084()).restored(t),
		pool:  newCmem(t, 20*128),
	}
	grid := cvar(ctestvar_ptr_5D4594_2650668()).restored(t)
	m.rows = newCmem(t, 4*128)
	for i := 0; i < 5; i++ {
		row := newCmem(t, 44*128)
		m.rows.setPtr(4*i, row)
		m.cells = append(m.cells, row)
	}
	grid.setPtr(0, m.rows)
	return m
}

// reset sets random edges, variations of tiles, and the table of edges, and makes all the
// subtiles free.
func (m *mapgenTiles) reset(r *rand.Rand) {
	for i := 0; i < 64; i++ {
		m.edges.set8(60*i+52, uint8(2+r.IntN(4)))
		m.edges.set8(60*i+53, uint8(2+r.IntN(4)))
	}
	for i := 0; i < 176; i++ {
		m.defs.set8(60*i+52, uint8(1+r.IntN(4)))
		m.defs.set8(60*i+53, uint8(1+r.IntN(4)))
	}
	for i := 0; i < 120; i++ {
		m.table.set32(4*i, []uint32{255, 0, 1, 2, 3, 5, 7, 8}[r.IntN(8)])
	}
	for i := range m.pool {
		m.pool[i] = 0xEE
	}
	for i := 0; i < 128; i++ {
		var next cmem
		if i+1 < 128 {
			next = m.pool[20*(i+1):]
		}
		m.pool[20*i:].setPtr(16, next)
	}
	m.free.setPtr(0, m.pool)
	for _, row := range m.cells {
		for i := range row[:44*5] {
			row[i] = 0
		}
	}
}

// subtile takes a subtile of the free list, with small values.
func (m *mapgenTiles) subtile(r *rand.Rand) cmem {
	p := cmemAt(unsafe.Pointer(uintptr(m.free.u32(0))), 20)
	m.free.set32(0, p.u32(16))
	p.set32(0, uint32(r.IntN(3)))
	p.set32(4, uint32(r.IntN(3)))
	p.set32(8, uint32(r.IntN(3)))
	p.set32(12, uint32(r.IntN(4)))
	p.set32(16, 0)
	return p
}

// tile sets the tile (of 20 bytes, in a cell or not) to small values, with up to n subtiles.
func (m *mapgenTiles) tile(r *rand.Rand, t cmem, n int) {
	t.set32(0, []uint32{255, 0, 1, 2}[r.IntN(4)])
	t.set32(4, uint32(r.IntN(3)))
	t.set32(8, uint32(r.IntN(3)))
	t.set32(12, uint32(r.IntN(4)))
	t.set32(16, 0)
	last := t
	for k := 0; k < r.IntN(n+1); k++ {
		s := m.subtile(r)
		last.setPtr(16, s)
		last = s
	}
}

// words are the words of the subtiles, the cells and t, with the pointers to them as refs.
func (m *mapgenTiles) words(t cmem) []uint32 {
	mems := testMems{m.pool, t}
	for _, row := range m.cells {
		mems = append(mems, row[:44*5])
	}
	return append(mems.words(), mems.ref(m.free.u32(0)))
}

func TestEdgeVariations(t *testing.T) {
	edges := cmemmap(0x85B3FC, 28644, 60*64).restored(t)
	s := newTestServer(t)
	var res []any
	for seed := uint64(0); seed < 30; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		for i := 0; i < 8; i++ {
			edges.set8(60*i+52, uint8([]int{2, 3, 4, 5}[r.IntN(4)]))
			edges.set8(60*i+53, uint8([]int{2, 3, 4, 5}[r.IntN(4)]))
		}
		for a1 := 0; a1 < 8; a1++ {
			for a2 := int32(-1); a2 < 20; a2++ {
				res = append(res, ctest_sub_411490(int32(a1), a2), ctest_nox_xxx_mapGenEdge_543EB0(int32(a1), a2))
			}
		}
	}
	require.Equal(t, "8e2cf9267da3225492f6361ea8be23f43cc46681", hashResults(res...))
}

func TestSubtilesUpdate(t *testing.T) {
	m := newMapgenTiles(t)
	s := newTestServer(t)
	var res []any
	for seed := uint64(0); seed < 400; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		m.reset(r)
		tl := newCmem(t, 20)
		m.tile(r, tl, 3)
		if r.IntN(4) == 0 {
			res = append(res, ctest_sub_543E60((*subtileNode)(intPtr(tl.addr(0))), int32(r.IntN(12))))
		} else {
			a2 := []int32{255, 0, 1, 2}[r.IntN(4)]
			a4 := []int32{255, 0, 1, 2}[r.IntN(4)]
			if r.IntN(2) == 0 {
				a2 = int32(tl.u32(0))
			}
			res = append(res, ctest_nox_xxx_tile_543C50((*subtileNode)(tl.ptr(0)), a2, int32(r.IntN(3)), a4, int32(r.IntN(4)), int32(r.IntN(2))))
		}
		res = append(res, m.words(tl))
	}
	// Subtiles of the same tile and edge, which it merges.
	for seed := uint64(0); seed < 200; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		m.reset(r)
		tl := newCmem(t, 20)
		m.tile(r, tl, 0)
		last := tl
		for k := 0; k < 2+r.IntN(4); k++ {
			sb := m.subtile(r)
			if r.IntN(4) != 0 {
				sb.set32(0, 1)
				sb.set32(4, 1)
				sb.set32(8, 1)
			}
			last.setPtr(16, sb)
			last = sb
		}
		res = append(res, ctest_nox_xxx_tile_543C50((*subtileNode)(tl.ptr(0)), 1, 1, 1, int32(r.IntN(4)), 1), m.words(tl))
	}
	require.Equal(t, "ba59f910a503c500ce2e0de24acfc3ffb224f0f8", hashResults(res...))
}

func TestMapgenTilesSet(t *testing.T) {
	m := newMapgenTiles(t)
	flag := cmemmap(0x973F18, 35916, 4).restored(t)
	vari := cvar(ctestvar_dword_5d4594_3835348()).restored(t)
	sub := cvar(ctestvar_dword_5d4594_3835352()).restored(t)
	s := newTestServer(t)
	var res []any
	for seed := uint64(0); seed < 600; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		m.reset(r)
		for _, row := range m.cells {
			for x := 0; x < 5; x++ {
				m.tile(r, row[44*x+4:], 1)
				m.tile(r, row[44*x+24:], 1)
				row.set8(44*x, uint8(r.IntN(4)))
			}
		}
		// (The flags are on only at 1.)
		flag.set32(0, uint32(r.IntN(3)))
		vari.set32(0, uint32(r.IntN(9)))
		sub.set32(0, uint32(r.IntN(3)))
		a3 := newCmem(t, 32)
		// (Not 255: the C code reads its variations past the tiles.)
		a3.set32(0, uint32(r.IntN(3)))
		a3.set32(8, uint32(r.IntN(2)))
		a3.set32(12, uint32(r.IntN(5)))
		a3.set32(16, uint32(r.IntN(5)))
		a3.set8(20, uint8(r.IntN(3)))
		a3.set32(24, []uint32{255, 0, 1}[r.IntN(3)])
		a3.set32(28, uint32(r.IntN(4)))
		x, y := int32(r.IntN(5)), int32(r.IntN(5))
		if r.IntN(2) == 0 {
			var a3p int32
			if r.IntN(4) != 0 {
				a3p = a3.addr(0)
			}
			res = append(res, ctest_sub_51DA70(x, y, (*tilePlacement)(intPtr(a3p)), int32(r.IntN(4)), int32(r.IntN(2))))
		} else {
			if r.IntN(5) == 0 {
				x = []int32{0, 127, -1}[r.IntN(3)]
			}
			if r.IntN(5) == 0 {
				y = []int32{0, 127, -1}[r.IntN(3)]
			}
			var a5 int32
			if r.IntN(4) != 0 {
				a5 = a3.addr(0)
			}
			a4 := int32(r.IntN(3))
			if r.IntN(2) == 0 && x >= 0 && x < 5 && y >= 0 && y < 5 {
				a4 = int32(m.cells[x].u32(44*int(y) + []int{4, 24}[r.IntN(2)]))
			}
			ctest_sub_543BC0(x, y, int32(r.IntN(4)), a4, (*tilePlacement)(intPtr(a5)), int32(r.IntN(3)))
		}
		res = append(res, m.words(a3))
	}
	require.Equal(t, "9e1c87479a1fe87b0ed443ebcdbcde1a1e6f273b", hashResults(res...))
}
