package legacy

import (
	"image"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMapGen362TileEdges(t *testing.T) {
	s := mapGen359Setup(t).s
	m := newMapgenTiles(t)
	table := cmemmap(0x587000, 255052, 64).restored(t)
	for i := 0; i < 16; i++ {
		table.set32(4*i, 255)
	}
	cvar(ctestvar_dword_5d4594_251560()).restored(t).set32(0, 0)
	// Tile halves around the even and odd grid vertices, in mask bit order.
	for i, tiles := range [2][4][3]int{
		{{1, 2, 4}, {2, 2, 4}, {2, 1, 24}, {2, 2, 24}},
		{{1, 1, 24}, {2, 1, 24}, {1, 1, 4}, {1, 2, 4}},
	} {
		at := image.Pt(4-i, 4-i)
		for mask := 0; mask < 16; mask++ {
			for _, w := range s.Walls.All() {
				s.Walls.DeleteAtGrid(w.GridPos())
			}
			for _, row := range m.cells {
				for y := 0; y < 5; y++ {
					row.set32(44*y+4, 255)
					row.set32(44*y+24, 255)
				}
			}
			for bit, tile := range tiles {
				if mask&(1<<bit) != 0 {
					m.cells[tile[0]].set32(tile[1]*44+tile[2], 1)
				}
			}
			dir := mask % 11
			table.set32(4*mask, uint32(dir))
			require.Equal(t, 10, g362Grid(5, 5))
			w := s.Walls.GetWallAtGrid(at)
			require.NotNil(t, w, "vertex %v mask %d", at, mask)
			require.Equal(t, byte(dir), w.Dir0)
			wantVar := byte(0)
			if dir < 2 {
				wantVar = byte(at.X % 3)
			}
			require.Equal(t, wantVar, w.Field2)
			table.set32(4*mask, 255)
		}
	}
	// Ordinary walls in the 5x5 region are removed. Authored walls survive.
	at := image.Pt(4, 4)
	w := s.Walls.CreateAtGrid(at)
	w.Flags4 = 128
	w.Dir0 = 9
	table.set32(60, 1)
	g362Grid(5, 5)
	require.Equal(t, byte(9), w.Dir0)
	w.Flags4 = 0
	w.Data = newCmem(t, 16).ptr(0)
	table.set32(60, 255)
	g362Grid(5, 5)
	require.Nil(t, s.Walls.GetWallAtGrid(at))
	// The odd vertex just outside the cleared square can retain an
	// existing wall of another tile type.
	odd := s.Walls.CreateAtGrid(image.Pt(3, 3))
	odd.Dir0 = 8
	odd.Tile1 = 1
	odd.Field2 = 4
	table.set32(60, 7)
	g362Grid(5, 5)
	require.Equal(t, byte(7), odd.Dir0)
	require.Zero(t, odd.Field2)
	odd.Tile1 = 0
	table.set32(60, 1)
	g362Grid(5, 5)
	require.Equal(t, byte(7), odd.Dir0)
	require.Equal(t, 6, g362Grid(0, 0))
	require.Equal(t, 262, g362Grid(257, 257))
}

func TestMapGen362World(t *testing.T) {
	s := mapGen359Setup(t).s
	newMapgenTiles(t)
	table := cmemmap(0x587000, 255052, 64).restored(t)
	for i := 0; i < 16; i++ {
		table.set32(4*i, 255)
	}
	p := newCmem(t, 8)
	for _, at := range []image.Point{{2, 4}, {4, 2}, {8, 8}, {2, 2}} {
		s.Walls.CreateAtGrid(at)
	}
	require.Equal(t, 1, g362World(p.ptr(0)))
	require.Len(t, s.Walls.All(), 4)
	p.set32(0, math.Float32bits(115))
	p.set32(4, math.Float32bits(115))
	require.Equal(t, 1, g362World(p.ptr(0)))
	require.Len(t, s.Walls.All(), 1)
	require.NotNil(t, s.Walls.GetWallAtGrid(image.Pt(2, 2)))
}
