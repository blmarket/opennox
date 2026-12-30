package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server/mapgen"
	"github.com/stretchr/testify/require"
)

func TestMapGen358Progress(t *testing.T) {
	setGameFlags(t, 0)
	now, last, _ := g358Globals()
	tick, prev := cvar(now, 4).restored(t), cvar(last, 4).restored(t)
	old := PlatformTicks
	defer func() { PlatformTicks = old }()
	clock := uint64(15)
	PlatformTicks = func() uint64 { return clock }
	cmemmap(0x587000, 254948, 4).restored(t).set32(0, 15)
	// The client has already displayed this sequence, so no renderer is needed.
	cmemmap(0x5D4594, 1309668, 4).restored(t).set32(0, 0xffff)
	sequence := cmemmap(0x5D4594, 2487572, 4).restored(t)
	sequence.set32(0, 0x1ffff)
	prev.set32(0, 20)
	g358Flags()
	require.Equal(t, uint32(15), tick.u32(0))
	require.Zero(t, prev.u32(0))
	require.Equal(t, uint32(0x1ffff), sequence.u32(0))
	clock++
	g358Flags()
	require.Equal(t, uint32(16), prev.u32(0))
	require.Equal(t, uint32(0x20000), sequence.u32(0))
	setGameFlags(t, 0x200000)
	clock = 40
	g358Flags()
	require.Equal(t, uint32(16), tick.u32(0))
}

func g358Room(t *testing.T, kind uint32, w, h float32) cmem {
	r := newCmem(t, 376)
	r.set32(0, kind)
	r.set32(28, math.Float32bits(w))
	r.set32(32, math.Float32bits(h))
	r.set32(44, r.u32(28))
	r.set32(48, r.u32(32))
	return r
}

func g358Link(r cmem, side int, to cmem) {
	n := r[216+side]
	if to != nil {
		r.setPtr(88+32*side+4*int(n), to)
	}
	r[216+side]++
}

func TestMapGen358Distances(t *testing.T) {
	setGameFlags(t, 0x200000)
	head := cvar(ctestvar_dword_5d4594_2487560()).restored(t)
	far := cvar(ctestvar_dword_5d4594_2487576()).restored(t)
	maxDist := cvar(unsafe.Pointer(ctestvar_dword_5d4594_2487580_279()), 4).restored(t)
	_, _, p := g358Globals()
	sorted := cvar(p, 4).restored(t)
	// A cycle with the longer path visited first. The second path must
	// improve both the junction and its descendant.
	start, long, short, end, tail := g358Room(t, 1, 3, 4), g358Room(t, 2, 1, 10), g358Room(t, 5, 2, 1), g358Room(t, 1, 6, 8), g358Room(t, 1, 3, 4)
	g358Link(start, 0, long)
	g358Link(start, 0, nil)
	g358Link(start, 3, short)
	g358Link(long, 1, end)
	g358Link(short, 2, end)
	g358Link(end, 0, tail)
	g358Link(tail, 1, start)
	g358Dist((*nox_mapgen_room_t)(start.ptr(0)), nil, 0)
	for i, r := range []cmem{start, long, short, end, tail} {
		require.Equal(t, []float32{0, 5, 5, 7, 17}[i], ldF32(r.ptr(0), 356))
		require.Equal(t, byte(1), r[220])
	}
	unknown := g358Room(t, 99, 1, 1)
	g358Dist((*nox_mapgen_room_t)(unknown.ptr(0)), (*nox_mapgen_room_t)(unknown.ptr(0)), 7)
	require.Equal(t, float32(14), ldF32(unknown.ptr(0), 356))
	// Equal distances retain their original order.
	head.setPtr(0, end)
	end.setPtr(56, long)
	long.setPtr(56, tail)
	tail.setPtr(56, short)
	short.setPtr(56, start)
	require.Nil(t, g358Sort())
	require.True(t, ldPtr(sorted.ptr(0), 0) == start.ptr(0))
	require.True(t, ldPtr(long.ptr(0), 64) == short.ptr(0))
	require.True(t, ldPtr(short.ptr(0), 68) == long.ptr(0))
	require.True(t, g358Rank((*nox_mapgen_room_t)(start.ptr(0))) == tail.ptr(0))
	require.True(t, ldPtr(far.ptr(0), 0) == tail.ptr(0))
	require.Equal(t, float32(17), ldF32(maxDist.ptr(0), 0))
	require.Equal(t, uint32(1), tail.u32(52))
	// 12 rooms span every percentile band. The farthest hall must not be
	// selected as the exit even though it sorts last.
	rooms := make([]cmem, 12)
	for i := range rooms {
		r := g358Room(t, 1, 3, 4)
		rooms[i] = r
		if i > 0 {
			g358Link(rooms[i-1], i%4, r)
			r.setPtr(56, rooms[i-1])
		}
	}
	rooms[11].set32(0, 3)
	head.setPtr(0, rooms[11])
	g358Dist((*nox_mapgen_room_t)(rooms[0].ptr(0)), nil, 0)
	require.True(t, g358Rank((*nox_mapgen_room_t)(rooms[0].ptr(0))) == rooms[10].ptr(0))
	for i, r := range rooms {
		require.Equal(t, byte(2), r[220])
		require.Equal(t, float32(i)/10, ldF32(r.ptr(0), 360))
		require.Equal(t, []uint32{1, 2, 2, 2, 4, 4, 4, 8, 8, 8, 32, 16}[i], r.u32(364))
		if i > 0 {
			require.True(t, ldPtr(r.ptr(0), 68) == rooms[i-1].ptr(0))
		}
		if i < 11 {
			require.True(t, ldPtr(r.ptr(0), 64) == rooms[i+1].ptr(0))
		}
	}
	head.setPtr(0, unknown)
	require.True(t, g358Rank((*nox_mapgen_room_t)(unknown.ptr(0))) == unknown.ptr(0))
	require.Equal(t, uint32(32), unknown.u32(364))
}

func TestMapGen358HallGeometry(t *testing.T) {
	cvar(ctestvar_dword_5d4594_2487540()).restored(t).set32(0, 0)
	pt := newCmem(t, 8)
	for _, tc := range []struct {
		kind uint32
		x, y float32
		side int
	}{{2, 50, 50, 0}, {3, 50, 150, 0}, {4, 0, 100, 2}, {5, 100, 100, 2}} {
		r := g358Room(t, tc.kind, 100, 200)
		b := g358Room(t, 1, 200, 200)
		g358Link(r, tc.side, b)
		require.True(t, g358Point((*nox_mapgen_room_t)(r.ptr(0)), pt.ptr(0)) == r.ptr(0))
		require.Equal(t, tc.x, ldF32(pt.ptr(0), 0))
		require.Equal(t, tc.y, ldF32(pt.ptr(0), 4))
		g358Link(r, tc.side+1, b)
		g358Point((*nox_mapgen_room_t)(r.ptr(0)), pt.ptr(0))
		require.Equal(t, float32(50), ldF32(pt.ptr(0), 0))
		require.Equal(t, float32(100), ldF32(pt.ptr(0), 4))
		for _, length := range []int{1, 6} {
			theme := newCmem(t, 12)
			theme.set32(4, uint32(length))
			hall := mapGen354Node(t, g357Hall((*mapgen.Theme)(theme.ptr(0)), int(tc.kind), 1))
			origin := newCmem(t, 8)
			ctest_nox_xxx_mapGenSetRoomPos_521880((*nox_mapgen_room_t)(hall), (*float2)(origin.ptr(0)))
			axis := 0
			if tc.kind <= 3 {
				axis = 4
			}
			b.set32(36+4-axis, math.Float32bits(1))
			require.Zero(t, g358Trim((*nox_mapgen_room_t)(hall), (*nox_mapgen_room_t)(b.ptr(0))))
			b.set32(36+4-axis, 0)
			b.set32(44+axis, math.Float32bits(65))
			b.set32(36+axis, math.Float32bits(131))
			require.Equal(t, 1, g358Trim((*nox_mapgen_room_t)(hall), (*nox_mapgen_room_t)(b.ptr(0))))
			want := min(length, 4)
			require.Equal(t, uint32(want), ldU32(hall, 12+axis))
			shift := float32(0)
			if tc.kind == 2 || tc.kind == 5 {
				shift = float32(float64(length-want) * 32.526913)
			}
			require.Equal(t, shift, ldF32(hall, 20+axis))
		}
	}
	other := g358Room(t, 1, 4, 4)
	before := pt.clone()
	g358Point((*nox_mapgen_room_t)(other.ptr(0)), pt.ptr(0))
	require.Equal(t, before, pt.clone())
	require.Equal(t, 1, g358Trim((*nox_mapgen_room_t)(other.ptr(0)), nil))
}

func TestMapGen358Waypoints(t *testing.T) {
	setGameFlags(t, 0x200000)
	for _, oneway := range []uint32{0, 1} {
		s := newTestServer(t)
		defer func() {
			for _, wp := range s.WPs.All() {
				alloc.Free(wp)
			}
		}()
		theme := newCmem(t, 64)
		theme.set32(60, oneway)
		cmemmap(0x973F18, 35972, 8).restored(t).set32(4, 0)
		cvar(ctestvar_dword_5d4594_2487244()).restored(t).set32(0, 0)
		a, h, b, branch := g358Room(t, 1, 40, 40), g358Room(t, 2, 40, 160), g358Room(t, 1, 40, 40), g358Room(t, 4, 300, 40)
		cvar(ctestvar_dword_5d4594_2487560()).restored(t).setPtr(0, a)
		a.setPtr(56, h)
		h.setPtr(56, b)
		g358Link(a, 0, h)
		g358Link(h, 1, a)
		g358Link(h, 0, b)
		g358Link(h, 2, branch)
		g358Link(b, 1, h)
		require.Nil(t, g358Paths((*mapgen.Theme)(theme.ptr(0))))
		require.Equal(t, byte(1), a[352])
		require.Equal(t, byte(1), b[352])
		require.Equal(t, float32(160), ldF32(a.ptr(0), 228))
		require.Zero(t, ldF32(b.ptr(0), 228))
		require.Len(t, s.WPs.All(), 4)
		edges := func() int {
			total := 0
			for _, wp := range s.WPs.All() {
				total += int(wp.PointsCnt)
				for _, link := range wp.Points[:wp.PointsCnt] {
					require.Equal(t, byte(128), link.Ind)
					require.NotSame(t, wp, link.Waypoint)
				}
			}
			return total
		}
		require.Equal(t, 6-3*int(oneway), edges())
		a[352] = 2
		a.set32(232, b.u32(224))
		a.set32(236, b.u32(228))
		result := g358Next((*mapgen.Theme)(theme.ptr(0)))
		if oneway == 0 {
			require.Nil(t, result)
			require.Equal(t, 8, edges())
		} else {
			require.True(t, result == theme.ptr(0))
			require.Equal(t, 3, edges())
		}
	}
}

func TestMapGen358Floors(t *testing.T) {
	cmemmap(0x973F18, 35912, 4).restored(t).set32(0, 255)
	p := newCmem(t, 8)
	require.Equal(t, uintptr(1), g358Floor(p.ptr(0), 3, 4))
	require.Equal(t, uintptr(4), g358Floor(p.ptr(0), 0, 4))
	require.Zero(t, g358Floor(p.ptr(0), 3, 0))
	require.Equal(t, uintptr(1), g358Column(p.ptr(0), 3))
	require.Equal(t, uintptr(p.ptr(0)), g358Column(p.ptr(0), 0))
}
