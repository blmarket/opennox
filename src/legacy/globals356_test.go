package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/server/mapgen"
	"github.com/stretchr/testify/require"
)

type prefabServer356 struct {
	testServer
	clears int
}

func (s *prefabServer356) Nox_xxx_free503F40() { s.clears++ }

func mapGen356Setup(t *testing.T) (*prefabServer356, *testPlatform) {
	s := newTestServer(t)
	ts := &prefabServer356{testServer: testServer{s: s}}
	old := GetServer
	GetServer = func() Server { return ts }
	tp := &testPlatform{Platform: platform.Get(), rand: func() int { return 0 }}
	platform.Set(tp)
	t.Cleanup(func() { GetServer = old; platform.Set(tp.Platform) })
	cvar(ctestvar_dword_5d4594_1599480()).restored(t).set32(0, 0)
	cvar(ctestvar_dword_5d4594_3835396()).restored(t).set32(0, 0)
	cvar(ctestvar_dword_5d4594_1599476()).restored(t).set32(0, 0)
	cvar(ctestvar_dword_5d4594_1599540()).restored(t).set32(0, 0)
	return ts, tp
}

func TestMapGen356Prefab(t *testing.T) {
	ts, tp := mapGen356Setup(t)
	// A missing file isolates the placement logic from loading a real map.
	cvar(ctestvar_dword_5d4594_1599480()).set32(0, ^uint32(0))
	cvar(ctestvar_dword_5d4594_1599588()).restored(t).setPtr(0, newCstr(t, t.TempDir()+"/missing.map"))
	cvar(ctestvar_nox_file_8()).restored(t).set32(0, 0)
	cvar(g356State()).restored(t)
	cmemmap(0x5D4594, 1599572, 4).restored(t)
	index, name := newCmem(t, 76), newCmem(t, 64)
	cvar(ctestvar_dword_5d4594_1599576()).restored(t).setPtr(0, index)
	cvar(ctestvar_dword_5d4594_1599596()).restored(t).set32(0, 1)
	cvar(ctestvar_dword_5d4594_2487672()).restored(t).setPtr(0, name)
	index.set32(64, math.Float32bits(33))
	index.set32(68, math.Float32bits(66))
	theme, item, room := newCmem(t, 1116), newCmem(t, 100), newCmem(t, 376)
	for i, x := range []float32{10, 20, 210, 270} {
		room.set32(36+4*i, math.Float32bits(x))
	}
	place := func() int {
		return g356Place((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_room_t)(room.ptr(0)), (*nox_mapgen_decorItem_t)(item.ptr(0)))
	}
	calls := 0
	tp.rand = func() int { calls++; return 0x7fff }
	require.Zero(t, place())
	room.set32(12, 5)
	require.Zero(t, place())
	require.Zero(t, calls)
	room.set32(16, 8)
	// At the maximum random draw the bottom extends beyond the room.
	room.set32(48, math.Float32bits(250))
	require.Zero(t, place())
	require.Zero(t, ts.clears)
	room.set32(48, math.Float32bits(300))
	require.Zero(t, room.u32(368))
	for _, tc := range []struct {
		flags uint32
		x, y  float32
	}{
		{0, 10 + 4*32.526913, 20 + 6*32.526913}, {1, 10 + 4*32.526913, 20}, {2, 10 + 4*32.526913, 234},
		{4, 177, 20 + 6*32.526913}, {8, 10, 20 + 6*32.526913}, {15, 177, 20}, {31, 10 + 2*32.526913, 20 + 3*32.526913},
	} {
		name.set32(60, tc.flags)
		calls = 0
		require.Equal(t, 1, place())
		require.Equal(t, 2, calls)
		obj := mapGen354Node(t, ldPtr(room.ptr(0), 368))
		require.Equal(t, uint32(1), ldU32(obj, 0))
		for i, x := range []float32{tc.x, tc.y, tc.x + 33, tc.y + 66} {
			require.Equal(t, x, ldF32(obj, 4+4*i))
		}
		require.Zero(t, ldU32(obj, 20))
		require.Nil(t, ldPtr(obj, 24))
		clears := ts.clears
		require.Positive(t, clears)
		require.Zero(t, place())
		require.Equal(t, clears, ts.clears)
		require.True(t, obj == ldPtr(room.ptr(0), 368))
		room.set32(368, 0)
	}
	// A centered prefab succeeds once. All three retries overlap for the second.
	cvar(ctestvar_dword_5d4594_2487676()).restored(t).set32(0, 1)
	copy(name, "Center")
	copy(item[4:], "Center")
	item.set32(0, 1)
	item.set32(68, 2)
	item.set32(72, 2)
	calls = 0
	require.Zero(t, g354Place((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_room_t)(room.ptr(0)), (*nox_mapgen_decorItem_t)(item.ptr(0))))
	require.Equal(t, 9, calls)
	require.NotZero(t, room.u32(368))
	item.set32(0, 2)
	require.Zero(t, g354Place((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_room_t)(room.ptr(0)), (*nox_mapgen_decorItem_t)(item.ptr(0))))
	require.Zero(t, room.u32(368))
}

func TestMapGen356Contents(t *testing.T) {
	ts, tp := mapGen356Setup(t)
	s := ts.s
	s.Objs.Init(64)
	defer s.Objs.FreeObjects()
	s.Types.Free()
	for _, name := range []string{"Gem", "Ring", "Box"} {
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: name}))
	}
	id := func(name string) uint16 { return uint16(s.Types.IndByID(name)) }
	theme, head, a, b := newCmem(t, 1116), newCmem(t, 4), newCmem(t, 748), newCmem(t, 748)
	cvar(ctestvar_dword_5d4594_1599540()).setPtr(0, head)
	head.setPtr(0, a)
	a.setPtr(444, b)
	a.set16(4, 42)
	b.set16(4, 43)
	first, second := newCmem(t, 12), newCmem(t, 12)
	first.set32(0, 44)
	first.setPtr(8, second)
	second.set32(0, 42)
	run := func() {
		require.Zero(t, g356Each((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_foreach_t)(first.ptr(0))))
	}
	draws := 0
	tp.rand = func() int { draws++; return 0x7fff }
	run()
	require.Zero(t, draws)
	low, high := newCmem(t, 2060), newCmem(t, 2060)
	second.setPtr(4, low)
	low.set32(0, 20)
	low.setPtr(2056, high)
	high.set32(0, 79)
	run()
	require.Equal(t, 1, draws)
	require.Zero(t, a.u32(504))
	high.set32(0, 80)
	for i, kind := range []uint32{99, 0, 3, 4, 5} {
		high.set32(4+64*i, kind)
		copy(high[8+64*i:], []string{"", "Gem", "Ring", "Box", "*"}[i])
	}
	high.set32(2052, 5)
	run()
	require.Equal(t, 2, draws)
	require.Zero(t, b.u32(504))
	var prev unsafe.Pointer
	p := ldPtr(a.ptr(0), 504)
	for _, name := range []string{"Box", "Ring", "Gem"} {
		require.NotNil(t, p)
		require.Equal(t, id(name), ldU16(p, 4))
		require.True(t, ldPtr(p, 492) == a.ptr(0))
		require.True(t, ldPtr(p, 500) == prev)
		prev, p = p, ldPtr(p, 496)
	}
	require.Nil(t, p)
	one, two := newCmem(t, 156), newCmem(t, 156)
	one.setPtr(152, two)
	copy(one, "one")
	copy(one[60:], "Ring")
	copy(two, "two")
	copy(two[60:], "Gem")
	item := func(name string) unsafe.Pointer {
		return g356Item(newCstr(t, name).ptr(0), (*nox_mapgen_itemSet_t)(one.ptr(0)), 2)
	}
	require.Equal(t, id("Gem"), ldU16(item("*"), 4))
	require.Equal(t, id("Ring"), ldU16(item("ONE"), 4))
	require.Equal(t, id("Box"), ldU16(item("Box"), 4))
	chance := cmemmap(0x587000, 254688, 16).restored(t)
	for i, name := range []string{"None", "missing", "ignored", "NONE"} {
		one.setPtr(120+4*i, newCstr(t, name))
		one.set32(136+4*i, 1)
		chance.set32(4*i, 100)
	}
	chance.set32(8, 99)
	draws = 0
	require.Equal(t, id("Ring"), ldU16(item("one"), 4))
	require.Equal(t, 7, draws)
}
