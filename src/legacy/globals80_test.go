package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that init the colors of players, of books and of the client. The
// expected values are those of the original C code.

func TestColorsOfPlayersBooks(t *testing.T) {
	s := newTestServer(t)
	white := cvar(ctestvar_nox_color_white_2523948()).restored(t)
	book := cmemmap(0x5D4594, 1046880, 8).restored(t)
	colors := []cmem{
		cmemmap(0x5D4594, 1321532, 8).restored(t), cmemmap(0x5D4594, 1321796, 4).restored(t),
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		white.set32(0, r.Uint32())
		for _, m := range append([]cmem{book}, colors...) {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		// Players (of their colors, at 2253).
		s.Players.ResetAll()
		var pls []cmem
		for i, n := 0, r.IntN(5); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			for k := 2253; k < 2316; k++ {
				pi[k] = uint8(r.Uint32())
			}
			pls = append(pls, pi)
		}
		var ret any
		switch r.IntN(4) {
		case 0:
			if len(pls) != 0 {
				ctest_nox_xxx_playerInitColors_461460((*nox_playerInfo)(pls[r.IntN(len(pls))].ptr(0)))
			}
		case 1:
			ret = ctest_sub_461520() == nil
		case 2:
			ret = ctest_nox_xxx_bookSetColor_45AC40()
		default:
			ret = ctest_nox_xxx_colorInit_4C4FD0()
		}
		var pcolors []any
		for _, pi := range pls {
			pcolors = append(pcolors, pi[2292:2316].clone())
		}
		res = append(res, ret, pcolors, book.clone(), colors[0].clone(), colors[1].clone())
	}
	require.Equal(t, "68a4dee61683e2e238f42423c2114b032ba6e329", hashResults(res...))
}
