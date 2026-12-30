package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that set the tiles of the corners of the grids of the map generator
// (by their sides), and use objects by their functions of uses. The expected values are those of
// the original C code.

func TestMapgenTilesCorners(t *testing.T) {
	m := newMapgenTiles(t)
	flag := cmemmap(0x973F18, 35916, 4).restored(t)
	vari := cvar(ctestvar_dword_5d4594_3835348()).restored(t)
	sub := cvar(ctestvar_dword_5d4594_3835352()).restored(t)
	s := newTestServer(t)
	// (And the rows 125 and 126 of the grid, of the corners of its end.)
	rows := append(testMems{}, m.cells...)
	for _, x := range []int{125, 126} {
		row := newCmem(t, 44*128)
		m.rows.setPtr(4*x, row)
		rows = append(rows, row)
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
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
		flag.set32(0, uint32(r.IntN(3)))
		vari.set32(0, uint32(r.IntN(9)))
		sub.set32(0, uint32(r.IntN(3)))
		a5 := newCmem(t, 32)
		// (Not 255: the C code reads its variations past the tiles.)
		a5.set32(0, uint32(r.IntN(3)))
		a5.set32(8, uint32(r.IntN(2)))
		a5.set32(12, uint32(r.IntN(5)))
		a5.set32(16, uint32(r.IntN(5)))
		a5.set8(20, uint8(r.IntN(3)))
		a5.set32(24, []uint32{255, 0, 1}[r.IntN(3)])
		a5.set32(28, uint32(r.IntN(4)))
		var a5p int32
		if r.IntN(4) != 0 {
			a5p = a5.addr(0)
		}
		// A cell (of the rows 1 to 4 of the grid of the tests, and its neighbors), or of the ends.
		x, y := int32(2+r.IntN(3)), int32(2+r.IntN(4))
		if r.IntN(6) == 0 {
			x = []int32{-1, 0, 1, 126, 127, 128}[r.IntN(6)]
		}
		if r.IntN(6) == 0 {
			y = []int32{-1, 0, 1, 125, 126, 127, 128}[r.IntN(7)]
		}
		// (Of the sides of the corner, by 46.)
		a3, a4 := int32(r.IntN(48)), int32(r.IntN(48))
		if r.IntN(3) == 0 {
			a4 = 46 - a3 + int32(r.IntN(3)) - 1
		}
		res = append(res, ctest_sub_51D9C0(x, y, a3, a4, (*tilePlacement)(intPtr(a5p))), m.words(a5))
		// (Of the cells of the ends of the rows, of their pointers to the tiles as refs.)
		refs := testMems{m.pool, a5}
		for _, row := range rows {
			for off := 44 * 120; off < len(row); off += 4 {
				res = append(res, refs.ref(row.u32(off)))
			}
		}
		for _, row := range rows[5:] {
			for i := range row {
				row[i] = 0
			}
		}
	}
	require.Equal(t, "44799af6991912d180aafb9405d8ae81ee50fae9", hashResults(res...))
}

var testUseSameTeamFunc = server.NewUse("nox_xxx_unitsHaveSameTeam_4EC520", func(a1, a2 *server.Object) bool {
	return nox_xxx_unitsHaveSameTeam_4EC520(asObjectC(a1), asObjectC(a2)) != 0
})

func TestUseByNetCode(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	// (The function of the uses, at 732: of the teams of the objects.)
	fn := testUseSameTeamFunc
	var res []any
	for seed := uint64(0); seed < 600; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		a1, a2 := newObject(t), newObject(t)
		// (Of players, of their data at 748 and 276, or others: the Go code of the checks reads
		// their players, and their bits of the checks.)
		a1.set32(8, []uint32{0, 1, 2, 0x400, 4, 4}[r.IntN(6)])
		if a1.u32(8) == 4 {
			s.Players.ResetAll()
			ud := newCmem(t, 280)
			ud.setPtr(276, cmemAt(s.Players.NewRaw(100+r.IntN(3)).C(), 4800))
			a1.setPtr(748, ud)
			if r.IntN(2) == 0 {
				s.Players.SetXxx((*server.Object)(a1.ptr(0)), 1)
			}
		}
		for k := 0; k < 8; k++ {
			a1[48+k] = uint8(r.IntN(3))
			a2[48+k] = uint8(r.IntN(3))
		}
		(*server.Object)(a2.ptr(0)).Use = []*server.UseFunc{nil, fn, fn}[r.IntN(3)]
		var p int32
		if r.IntN(6) != 0 {
			p = a2.addr(0)
		}
		res = append(res, ctest_nox_xxx_useByNetCode_53F8E0(a1.addr(0), p))
		if a1.u32(8) == 4 {
			s.Players.SetXxx((*server.Object)(a1.ptr(0)), 0)
		}
	}
	require.Equal(t, "10be39cdc75ecaa8384591678312d6e73a28f6ff", hashResults(res...))
}
