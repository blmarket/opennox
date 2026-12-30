package legacy

import (
	"image"
	"testing"

	"github.com/opennox/opennox/v1/server/mapgen"
	"github.com/stretchr/testify/require"
)

func room361(t *testing.T, kind, w, h int) cmem {
	r := g358Room(t, uint32(kind), float32(float64(w)*32.526913), float32(float64(h)*32.526913))
	r.set32(12, uint32(w))
	r.set32(16, uint32(h))
	r.set32(364, 2)
	return r
}

func TestMapGen361Assignment(t *testing.T) {
	mapGen356Setup(t)
	head := cvar(ctestvar_dword_5d4594_2487560()).restored(t)
	head.set32(0, 0)
	theme := newCmem(t, 160)
	run := func() int { return g361Assign((*mapgen.Theme)(theme.ptr(0))) }
	require.Equal(t, 1, run())
	decor := func() cmem {
		d := newCmem(t, 224)
		d[64], d[65], d[67] = 2, 1, 1
		d.set32(72, 10)
		d.set32(76, 3)
		d.set32(80, 7)
		return d
	}
	for _, off := range []int{88, 120} {
		clear(theme)
		head.set32(0, 0)
		must, optional := decor(), decor()
		optional[65], optional[67] = 0, 0
		must.setPtr(220, optional)
		theme.setPtr(off, must)
		theme.set32(off+12, 20)
		require.Zero(t, run())
		kind := 1
		if off == 120 {
			kind = 4
		}
		a, b := room361(t, kind, 4, 4), room361(t, kind, 7, 3)
		head.setPtr(0, a)
		a.setPtr(56, b)
		must[66] = 1
		require.Zero(t, run())
		must[66] = 0
		must[64] = 4
		require.Zero(t, run())
		must[64] = 2
		must.set32(76, 8)
		require.Zero(t, run())
		must.set32(76, 5)
		require.Equal(t, 1, run())
		require.True(t, ldPtr(a.ptr(0), 372) == optional.ptr(0))
		require.True(t, ldPtr(b.ptr(0), 372) == must.ptr(0))
		require.Equal(t, byte(1), must[68])
		require.Equal(t, byte(1), must[66])
		require.Equal(t, uint32(10), theme.u32(off+12))
		require.True(t, ldPtr(theme.ptr(0), off) == optional.ptr(0))
		require.Equal(t, 1, run())
		clear(theme)
		a.set32(372, 0)
		require.Zero(t, run())
	}
}

func TestMapGen361FloorBounds(t *testing.T) {
	cmemmap(0x973F18, 35912, 4).restored(t)
	style := newCmem(t, 128)
	copy(style[60:], "NONE")
	for kind := 0; kind <= 5; kind++ {
		for a := 0; a <= 2; a++ {
			for b := 0; b <= 2; b++ {
				r := room361(t, kind, 9, 7)
				if a > 0 {
					g358Link(r, 2, room361(t, a, 2, 2))
					g358Link(r, 0, room361(t, a, 2, 2))
				}
				if b > 0 {
					g358Link(r, 3, room361(t, b, 2, 2))
					g358Link(r, 1, room361(t, b, 2, 2))
				}
				want := 7
				switch kind {
				case 0:
					want = 0
				case 4:
					want = 9 - []int{1, 1, 0}[a] + []int{0, -1, 1}[b]
				case 5:
					want = 9 - []int{1, 1, 0}[b] + []int{0, -1, 1}[a]
				}
				require.Equal(t, want, g361Floor((*nox_mapgen_room_t)(r.ptr(0)), (*nox_mapgen_wallFloor_t)(style.ptr(0))))
			}
		}
	}
}

func TestMapGen361FloorTiles(t *testing.T) {
	_, tp := mapGen356Setup(t)
	draws := 0
	tp.rand = func() int { draws++; return 0 }
	m := newMapgenTiles(t)
	for i := len(m.cells); i < 128; i++ {
		row := newCmem(t, 44*128)
		m.rows.setPtr(4*i, row)
		m.cells = append(m.cells, row)
	}
	clear(m.defs)
	copy(m.defs[60:], "Mosaic")
	m.defs[112], m.defs[113] = 1, 1
	clear(cmemmap(0x973F18, 35912, 8).restored(t))
	cvar(ctestvar_dword_5d4594_3835352()).restored(t).set32(0, 0)
	cvar(ctestvar_dword_5d4594_3835364()).restored(t).set32(0, 0)
	cvar(ctestvar_dword_5d4594_2489436()).restored(t)
	cvar(ctestvar_dword_5d4594_3835356()).restored(t)
	style, item := newCmem(t, 128), newCmem(t, 128)
	style.setPtr(120, item)
	copy(style[60:], "NONE")
	copy(item[4:], "NONE")
	copy(item[64:], "Mosaic")
	for _, tc := range []struct{ kind, w, h, count, draws int }{
		{0, 5, 4, 20, 0}, {1, 7, 5, 23, 0}, {1, 7, 4, 18, 0}, {1, 1, 1, 1, 0},
		{2, 2, 4, 0, 0}, {2, 3, 3, 5, 0}, {2, 6, 6, 20, 8}, {2, 3, 5, 6, 4}, {2, 5, 3, 6, 4},
	} {
		for _, row := range m.cells {
			clear(row)
		}
		draws = 0
		item.set32(0, uint32(tc.kind))
		r := room361(t, 1, tc.w+2, tc.h+2)
		require.Equal(t, tc.w-2, g361Floor((*nox_mapgen_room_t)(r.ptr(0)), (*nox_mapgen_wallFloor_t)(style.ptr(0))), tc)
		require.Equal(t, tc.draws, draws, tc)
		total := 0
		for _, row := range m.cells {
			for j := 0; j < 128; j++ {
				for _, off := range []int{4, 24} {
					if row.u32(44*j+off) == 1 {
						total++
					}
				}
			}
		}
		require.Equal(t, tc.count, total, tc)
	}
}

func TestMapGen361Corners(t *testing.T) {
	s := mapGen359Setup(t).s
	origin := newCmem(t, 8)
	for mask, want := range []int{-1, -1, -1, 1, -1, 10, 9, 6, -1, 7, 8, 4, 0, 3, 5, 2} {
		for bit, pt := range []image.Point{{127, 127}, {129, 129}, {127, 129}, {129, 127}} {
			if mask&(1<<bit) != 0 {
				s.Walls.CreateAtGrid(pt)
			} else {
				s.Walls.DeleteAtGrid(pt)
			}
		}
		got := g361Corner(origin.ptr(0))
		if want < 0 {
			require.Equal(t, mask-3, got)
			continue
		}
		require.Equal(t, 1, got, mask)
		w := s.Walls.GetWallAtGrid(image.Pt(128, 128))
		require.NotNil(t, w)
		require.Equal(t, byte(want), w.Dir0, mask)
	}
	for _, vertical := range []bool{false, true} {
		require.Equal(t, uintptr(origin.ptr(0)), g361Remove((*float2)(origin.ptr(0)), 0, vertical))
		require.Equal(t, 1, g359Line(origin.ptr(0), 3, vertical))
		require.Equal(t, uintptr(1), g361Remove((*float2)(origin.ptr(0)), 3, vertical))
		require.Zero(t, g361Remove((*float2)(origin.ptr(0)), 3, vertical))
	}
}

func TestMapGen361Connections(t *testing.T) {
	ts := mapGen359Setup(t)
	d := newCmem(t, 224)
	copy(d[100:], "Gate")
	copy(d[160:], "Gate")
	for side := 0; side < 4; side++ {
		for _, n := range []int{1, 2, 3, 6} {
			r, other := room361(t, 1, 5, 5), room361(t, 2, n, n)
			r.setPtr(372, d)
			g358Link(r, side, other)
			g361Join((*nox_mapgen_room_t)(r.ptr(0)), (*nox_mapgen_room_t)(other.ptr(0)), side)
			box := mapGen354Node(t, ldPtr(r.ptr(0), 368))
			ox, oy, w, h := 0, 0, min(5, n), 1
			if side == 1 {
				oy = 4
			}
			if side >= 2 {
				w, h = h, w
			}
			if side == 2 {
				ox = 4
			}
			for i, x := range []int{ox, oy, ox + w, oy + h} {
				require.InDelta(t, float64(x)*32.526913, ldF32(box, 4+i*4), 0.0001)
			}
			before := len(ts.placed)
			g361Doors((*nox_mapgen_room_t)(r.ptr(0)))
			require.Equal(t, min(n-1, 2), len(ts.placed)-before)
		}
	}
	r := room361(t, 1, 4, 3)
	require.Equal(t, 7, g361Join((*nox_mapgen_room_t)(r.ptr(0)), nil, 7))
}

func TestMapGen361Perimeter(t *testing.T) {
	ts := mapGen359Setup(t)
	old := Sub_526CA0
	defer func() { Sub_526CA0 = old }()
	calls := 0
	Sub_526CA0 = func(name string) int { require.Equal(t, "Brick", name); calls++; return 1 }
	cmemmap(0x973F18, 35912, 4).restored(t)
	style, d, r := newCmem(t, 128), newCmem(t, 224), room361(t, 1, 5, 4)
	copy(style, "Brick")
	copy(style[60:], "NONE")
	d.setPtr(84, style)
	d.set32(88, 1)
	r.setPtr(372, d)
	r.set32(52, 2)
	g361Draw((*nox_mapgen_room_t)(r.ptr(0)))
	require.Zero(t, calls)
	r.set32(52, 0)
	g358Link(r, 0, room361(t, 2, 3, 4))
	g361Draw((*nox_mapgen_room_t)(r.ptr(0)))
	require.Equal(t, 1, calls)
	mapGen354Node(t, ldPtr(r.ptr(0), 368))
	for x := 0; x <= 5; x++ {
		for y := 0; y <= 4; y++ {
			w := ts.s.Walls.GetWallAtGrid(image.Pt(128+x+y, 128+y-x))
			want := (x == 0 || y == 0 || x == 5 || y == 4) && !(y == 0 && (x == 1 || x == 2))
			require.Equal(t, want, w != nil, "(%d,%d)", x, y)
		}
	}
}
