package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the sides of the walls and the drawables to the player, and the
// entries of the grids of the types. The expected values are those of the original C code.

func TestSidesGrids(t *testing.T) {
	player := cmemmap(0x852978, 8, 4).restored(t)
	// The table of the directions (of 8 bytes: of their offsets at 0 and 4), of the 8 first.
	dirs := cmemmap(0x587000, 196184, 8*8).restored(t)
	grids := []cmem{cmemmap(0x5D4594, 1319284, 140*4).restored(t), cmemmap(0x5D4594, 1320308, 140*4).restored(t)}
	coord := func(r interface{ IntN(int) int }) uint32 {
		return uint32([]int{0, 11, 22, 23, 100, 1000, -5, r.IntN(4000) - 1000}[r.IntN(8)])
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// The drawable of the player (of its position at 12 and 16), or none.
		pd := newCmem(t, ctestDrawableSize)
		pd.set32(12, coord(r))
		pd.set32(16, coord(r))
		player.set32(0, 0)
		if r.IntN(5) != 0 {
			player.setPtr(0, pd)
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			// The wall (of its kind at 0, and its place at 5 and 6).
			w := newCmem(t, 8)
			w[0] = []uint8{0, 1, 2, 3, 4, 5, 0xB, 0xC, uint8(r.Uint32())}[r.IntN(9)]
			w[5], w[6] = uint8(r.IntN(256)), uint8(r.IntN(256))
			if r.IntN(2) == 0 {
				// (Of the player near the wall: of the edges of the sides.)
				near := []int{0, 1, 10, 11, 12, 21, 22, 23}
				pd.set32(12, uint32(23*int(w[5])+near[r.IntN(len(near))]))
				pd.set32(16, uint32(23*int(w[6])+near[r.IntN(len(near))]))
			}
			ret = ctest_sub_476080((*server.Wall)(w.ptr(0)))
		case 1:
			for i := 0; i < 8; i++ {
				dirs.set32(8*i, uint32([]int{0, 1, -1, 5, -5, r.IntN(100) - 50}[r.IntN(6)]))
				dirs.set32(8*i+4, uint32([]int{0, 1, -1, 5, -5, r.IntN(100) - 50}[r.IntN(6)]))
			}
			// The drawable (of its position at 12 and 16, and its direction at 299).
			d := newCmem(t, ctestDrawableSize)
			d.set32(12, coord(r))
			d.set32(16, coord(r))
			d[299] = uint8(r.IntN(8))
			ret = ctest_sub_4761B0((*nox_drawable)(d.ptr(0)))
		default:
			// The entries of a grid (of 2 by 2, of 140 bytes: of their sprites at 0, of their types
			// at 108 and flags at 112), some free, or none.
			k := r.IntN(2)
			g := grids[k]
			for i := range g {
				g[i] = 0
			}
			for e := 0; e < 4; e++ {
				if r.IntN(4) != 0 {
					d := newCmem(t, ctestDrawableSize)
					d.set32(108, uint32(r.IntN(4)))
					d.set32(112, []uint32{0, 0x1000, 0x1000000, 0x10000000, r.Uint32() & 0xFFFF}[r.IntN(5)])
					g.setPtr(140*e, d)
				}
			}
			a1 := int32([]int{0, 1, 2, 3, 7}[r.IntN(5)])
			var p unsafe.Pointer
			if k == 0 {
				p = ctest_sub_4C1910(a1)
			} else {
				p = ctest_sub_4C19C0(a1)
			}
			// (Of the entry as its offset, or none.)
			ret = "none"
			if p != nil {
				ret = uint32(uintptr(p)) - uint32(g.addr(0))
			}
		}
		res = append(res, ret)
	}
	require.Equal(t, "8f96eb727bc074af5b239ef997e0581a44e83529", hashResults(res...))
}
