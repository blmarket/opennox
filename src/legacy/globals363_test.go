package legacy

import (
	"fmt"
	"math"
	"testing"

	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/server/mapgen"
	"github.com/stretchr/testify/require"
)

func setup363(t *testing.T) (cmem, *testPlatform) {
	ts, tp := mapGen356Setup(t)
	ts.s.Types.Free()
	t.Cleanup(ts.s.Types.Free)
	for _, name := range []string{"ExitNorthMarker", "ExitSouthMarker", "ExitEastMarker", "ExitWestMarker"} {
		require.NoError(t, ts.s.Types.ReadObjectType(&things.Thing{Name: name}))
	}
	for _, p := range g363Vars() {
		cvar(p, 4).restored(t).set32(0, 0)
	}
	clear(cmemmap(0x5D4594, 2487588, 84).restored(t))
	cmemmap(0x5D4594, 2491608, 16).restored(t)
	cvar(ctestvar_dword_5d4594_2487540()).restored(t).set32(0, 0)
	cvar(ctestvar_dword_5d4594_2487560()).restored(t).set32(0, 0)
	t.Cleanup(func() { ctest_nox_xxx_mapGenFreeTopRoom_521A40() })
	cvar(ctestvar_dword_5d4594_1599588()).restored(t).setPtr(0, newCstr(t, t.TempDir()+"/missing.map"))
	cvar(ctestvar_nox_file_8()).restored(t).set32(0, 0)
	cvar(g356State()).restored(t)
	cmemmap(0x5D4594, 1599572, 4).restored(t)
	index := newCmem(t, 76)
	copy(index, "Square")
	index.set32(64, math.Float32bits(65))
	index.set32(68, math.Float32bits(65))
	cvar(ctestvar_dword_5d4594_1599576()).restored(t).setPtr(0, index)
	cvar(ctestvar_dword_5d4594_1599596()).restored(t).set32(0, 1)
	theme := newCmem(t, 1116)
	theme.set32(64, math.Float32bits(1000))
	theme.set32(12, 2)
	require.Equal(t, 1, g363Start((*mapgen.Theme)(theme.ptr(0))))
	return theme, tp
}

func TestMapGen363Layout(t *testing.T) {
	theme, tp := setup363(t)
	coords := cmemmap(0x5D4594, 2487612, 40)
	order := cmemmap(0x5D4594, 2487588, 24)
	const a = 500
	for _, tc := range []struct {
		count, roll, draws int
		want               []float32
	}{
		{1, 0, 2, []float32{-a, -a}},
		{2, 0, 4, []float32{-a, -a, -a, a}},
		{2, 32767, 4, []float32{-a, a, a, a}},
		{3, 0, 4, []float32{-a, -a, a, -a, 0, a}},
		{3, 10000, 4, []float32{-a, a, a, a, 0, -a}},
		{3, 20000, 4, []float32{a, -a, a, a, -a, 0}},
		{3, 30000, 4, []float32{-a, -a, -a, a, a, 0}},
		{4, 0, 4, []float32{-a, -a, a, -a, -a, a, a, a}},
		{8, 0, 5, []float32{-a, -a, a, -a, -a, a, a, a, 0, 0}},
	} {
		calls := 0
		tp.rand = func() int { calls++; return tc.roll }
		theme.set32(84, uint32(tc.count))
		require.Equal(t, 1, g363Start((*mapgen.Theme)(theme.ptr(0))))
		require.Equal(t, tc.draws, calls)
		require.Zero(t, order.u32(20))
		n := min(tc.count, 5)
		require.Equal(t, uint32(n), ldU32(g363Vars()[4], 0))
		for i, x := range tc.want {
			require.InDelta(t, x, ldF32(coords.ptr(0), 4*i), 0.001, tc)
		}
		for i := 0; i < n; i++ {
			expect := i
			if n == 3 && tc.roll >= 16384 {
				if i > 0 {
					expect = 3 - i
				}
			} else if (n == 2 && tc.roll > 0 || n > 2 && n%2 != 0) && i < 2 {
				expect = 1 - i
			}
			require.Equal(t, uint32(expect), order.u32(4*i), tc)
		}
	}
}

func TestMapGen363Nearest(t *testing.T) {
	f := newCmem(t, 160)
	head := cvar(ctestvar_dword_5d4594_2487560()).restored(t)
	head.set32(0, 0)
	require.Nil(t, g363Nearest((*nox_mapgen_prefab_t)(f.ptr(0)), 0))
	for side, dir := range [][2]int{{0, -1}, {0, 1}, {1, 0}, {-1, 0}} {
		head.set32(0, 0)
		byDistance := make(map[int]cmem)
		for _, d := range []int{12, 2, 1, 9, 5, 6, 7, 8, 4, 10, 3, -1, 0} {
			r := room361(t, 1, 2, 2)
			r.set32(4, uint32(dir[0]*d-1))
			r.set32(8, uint32(dir[1]*d-1))
			if d == 1 {
				r.set32(0, 2)
			}
			r.set32(56, head.u32(0))
			head.setPtr(0, r)
			byDistance[d] = r
		}
		p := g363Nearest((*nox_mapgen_prefab_t)(f.ptr(0)), side)
		for i := 2; i <= 7; i++ {
			require.True(t, p == byDistance[i].ptr(0), "side %d distance %d", side, i)
			p = ldPtr(p, 72)
		}
		require.Nil(t, p)
	}
}

func TestMapGen363Markers(t *testing.T) {
	theme, _ := setup363(t)
	origin := cmemmap(0x5D4594, 1599508, 8).restored(t)
	origin.set32(0, 2957)
	origin.set32(4, 2956)
	ids := cmemmap(0x5D4594, 2487660, 12)
	marker := []uint32{ldU32(g363Vars()[5], 0), ids.u32(0), ids.u32(4), ids.u32(8), 999}
	first := newCmem(t, 12)
	cvar(ctestvar_dword_5d4594_1599540()).setPtr(0, first)
	for _, tc := range []struct {
		sides []int
		ok    int
	}{{[]int{0, 1}, 1}, {[]int{2, 3}, 1}, {[]int{0, 2}, 0}, {[]int{0, 1, 3}, 0}, {[]int{4}, 1}} {
		f := newCmem(t, 160)
		copy(f, "sQuArE")
		first.set32(0, 0)
		for _, side := range tc.sides {
			for k := 1; k <= 2; k++ {
				obj := newObject(t)
				obj.set16(4, uint16(marker[side]))
				obj.set32(56, math.Float32bits(2957))
				obj.set32(60, math.Float32bits(float32(2956+46*k)))
				obj.set32(444, first.u32(0))
				first.setPtr(0, obj)
			}
		}
		require.Equal(t, tc.ok, g363Read((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_prefab_t)(f.ptr(0))))
		require.Equal(t, float32(65), ldF32(f.ptr(0), 60))
		for _, side := range tc.sides {
			if side == 4 {
				require.Zero(t, f.u32(144))
				continue
			}
			off := 80 + 16*side
			wantX := int32(-1)
			if side < 2 {
				wantX = -2
			}
			require.Equal(t, wantX, int32(f.u32(off)))
			require.Equal(t, uint32(1), f.u32(off+4))
			require.Equal(t, uint32(2), f.u32(off+8))
			require.Equal(t, uint32(1), f.u32(off+12))
			require.Equal(t, uint32(2), f.u32(144))
		}
	}
}

func TestMapGen363Placement(t *testing.T) {
	for _, required := range []int{0, 1, 6} {
		t.Run(fmt.Sprintf("required_%d", required), func(t *testing.T) {
			theme, _ := setup363(t)
			var list []cmem
			for i := 0; i < 6; i++ {
				f := newCmem(t, 160)
				copy(f, "Square")
				if i < required {
					f.set32(72, 1)
				}
				f.set32(156, theme.u32(80))
				theme.setPtr(80, f)
				list = append(list, f)
			}
			theme.set32(84, 6)
			require.Equal(t, bool2int(required < 6), g363Start((*mapgen.Theme)(theme.ptr(0))))
			count := 0
			for i, f := range list {
				if f.u32(76) != 0 {
					count++
					require.NotZero(t, f.u32(148))
				} else {
					require.Equal(t, int(bool2int(required == 1)), i)
				}
			}
			require.Equal(t, 5, count)
			require.Equal(t, 1, g363Finish((*mapgen.Theme)(theme.ptr(0))))
			cvar(ctestvar_dword_5d4594_1599480()).set32(0, ^uint32(0))
			require.Equal(t, 1, g363Place((*mapgen.Theme)(theme.ptr(0))))
		})
	}
}

func TestMapGen363Rejected(t *testing.T) {
	theme, _ := setup363(t)
	f := newCmem(t, 160)
	theme.setPtr(80, f)
	theme.set32(84, 1)
	require.Zero(t, g363Start((*mapgen.Theme)(theme.ptr(0))))
	require.Equal(t, ^uint32(0), f.u32(68))
	copy(f, "Square")
	theme.set32(64, math.Float32bits(1))
	require.Zero(t, g363Start((*mapgen.Theme)(theme.ptr(0))))
	require.Zero(t, f.u32(148))
}

func TestMapGen363Connect(t *testing.T) {
	for _, width := range []int{0, 1, 4} {
		t.Run(fmt.Sprintf("width_%d", width), func(t *testing.T) {
			theme, tp := setup363(t)
			tp.rand = func() int { return 16384 }
			theme.set32(84, 1)
			f := newCmem(t, 160)
			copy(f, "Square")
			f.set32(144, 1)
			f.set32(88, 1)
			f.set32(92, 1)
			theme.setPtr(80, f)
			require.Equal(t, 1, g363Start((*mapgen.Theme)(theme.ptr(0))))
			old := ldPtr(f.ptr(0), 148)
			require.Equal(t, uint32(6), ldU32(old, 12))
			require.Equal(t, ldU32(old, 4)+2, f.u32(80))
			require.Equal(t, ldU32(old, 8)+2, f.u32(84))
			if width != 0 {
				target := g354Room(width, width)
				stU32(target, 4, f.u32(80)-uint32(width/2))
				stU32(target, 8, f.u32(84)-10)
				g354Add((*nox_mapgen_room_t)(target))
				if width == 1 {
					f.set32(88, 3)
				}
			}
			require.Equal(t, bool2int(width == 4), g363Finish((*mapgen.Theme)(theme.ptr(0))))
			final := ldPtr(f.ptr(0), 148)
			require.Equal(t, uint32(2), ldU32(final, 12))
			require.NotZero(t, ldU32(final, 52)&2)
			if width == 4 {
				require.NotZero(t, ldU32(final, 88))
			}
		})
	}
}

func TestMapGen363RemoveMarkers(t *testing.T) {
	setup363(t)
	s := GetServer().S()
	s.Objs.Init(16)
	defer s.Objs.FreeObjects()
	obj := s.Objs.NewObject(s.Types.ByID("ExitNorthMarker"))
	node := newOwned(12)
	node.set32(0, uint32(uintptr(obj.CObj())))
	head := cvar(ctestvar_dword_5d4594_1599540())
	head.setPtr(0, node)
	MapGen().RemoveExitMarkers()
	require.Zero(t, head.u32(0))
}
