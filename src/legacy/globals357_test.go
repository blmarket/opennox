package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

func TestMapGen357Books(t *testing.T) {
	ts, tp := mapGen356Setup(t)
	s := ts.s
	s.Objs.Init(16)
	defer s.Objs.FreeObjects()
	s.Types.Free()
	defer s.Types.Free()
	theme := newCmem(t, 1116)
	book := func(name string) unsafe.Pointer {
		return g357Book((*mapgen.Theme)(theme.ptr(0)), newCstr(t, name).ptr(0))
	}
	require.Nil(t, book("*"))
	theme.set32(1096, 2)
	theme.set32(548, 3)
	theme.set32(552, 0x1234)
	require.Nil(t, book("*"))
	require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "SpellBook", OnXfer: &things.ProcFunc{Name: "SpellRewardXfer"}}))
	typ := s.Types.ByID("SpellBook")
	typ.UseDataSize = 4
	typ.UseData.Ptr = newCmem(t, 4).ptr(0)
	defer func() { typ.UseData.Ptr = nil }()
	before := s.Objs.Alive
	require.Nil(t, book("not_a_spell"))
	require.Equal(t, before, s.Objs.Alive)
	draws := 0
	tp.rand = func() int { draws++; return 0x7fff }
	for _, tc := range []struct {
		name string
		id   byte
	}{{"*", 0x34}, {"fireball", byte(g352MapGenSpellIdByName("fireball"))}} {
		p := book(tc.name)
		require.NotNil(t, p)
		require.NotZero(t, tc.id)
		require.Equal(t, tc.id, *(*byte)(ldPtr(p, 736)))
		s.Objs.FreeObject((*server.Object)(p))
	}
	require.Equal(t, 1, draws)
	require.Equal(t, before, s.Objs.Alive)
}

func TestMapGen357Halls(t *testing.T) {
	theme := newCmem(t, 12)
	theme.set32(4, 9)
	for _, tc := range []struct{ kind, width, w, h int }{{2, -1, 1, 9}, {3, 4, 4, 9}, {4, 0, 9, 1}, {5, 3, 9, 3}, {1, 3, 0, 0}} {
		p := mapGen354Node(t, g357Hall((*mapgen.Theme)(theme.ptr(0)), tc.kind, tc.width))
		require.Equal(t, uint32(tc.kind), ldU32(p, 0))
		require.Equal(t, uint32(tc.w), ldU32(p, 12))
		require.Equal(t, uint32(tc.h), ldU32(p, 16))
		require.Equal(t, float32(float64(tc.w)*32.526913), ldF32(p, 28))
		require.Equal(t, float32(float64(tc.h)*32.526913), ldF32(p, 32))
	}
}

func TestMapGen357Points(t *testing.T) {
	cmemmap(0x581450, 10432, 8).restored(t)
	*memmap.PtrFloat64(0x581450, 10432) = 0.5
	room, pt := newCmem(t, 376), newCmem(t, 8)
	add := func(x, y float32) int {
		pt.set32(0, math.Float32bits(x))
		pt.set32(4, math.Float32bits(y))
		return g357Point((*nox_mapgen_room_t)(room.ptr(0)), pt.ptr(0))
	}
	require.Equal(t, 1, add(1, 2))
	require.Equal(t, 2, add(1, 2.5))
	require.Equal(t, 1, add(1.25, 2.75))
	require.Equal(t, byte(2), room[352])
	for i := 3; i <= 16; i++ {
		require.Equal(t, i, add(float32(i), -1))
		require.Equal(t, float32(i), ldF32(room.ptr(0), 224+(i-1)*8))
		require.Equal(t, float32(-1), ldF32(room.ptr(0), 228+(i-1)*8))
	}
	before := room.clone()
	require.Equal(t, 16, add(99, 99))
	require.Equal(t, 16, add(1, 2))
	require.Equal(t, before, room.clone())
}
