package legacy

import (
	"math"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

func TestSpells368Fireball(t *testing.T) {
	s, p, _ := setup367(t)
	s.Types.ByID("Wolf").Speed = 5
	names := cmemmap(0x587000, 258868, 8).restored(t)
	names.setPtr(0, newCstr(t, "missing"))
	names.setPtr(4, newCstr(t, "Wolf"))
	dir := cmemmap(0x587000, 194144, 8).restored(t)
	dir.setf32(0, 0.6)
	dir.setf32(4, 0.8)
	p.set16(124, 1)
	p.setf32(176, 10)
	p.setf32(80, 1)
	p.setf32(84, -1)
	require.Equal(t, 1, fireball368(p.addr(0), 1))
	require.Empty(t, testCreatedAt)
	for i, x := range []float32{500, -500} {
		p.setf32(56, x)
		require.Equal(t, 1, fireball368(p.addr(0), 2))
		obj := u32Ptr(testCreatedAt[i*4].(uint32))
		require.Equal(t, math.Float32bits([]float32{513, -500}[i]), testCreatedAt[4*i+2])
		require.Equal(t, math.Float32bits([]float32{515, 500}[i]), testCreatedAt[4*i+3])
		require.Equal(t, float32(10), ldF32(obj, 544))
		require.Equal(t, float32(7), ldF32(obj, 80))
		require.Equal(t, float32(7), ldF32(obj, 84))
		require.Equal(t, uint32(0x10001), ldU32(obj, 124))
	}
}

func TestSpells368Markers(t *testing.T) {
	s, p, _ := setup367(t)
	ud := cmemAt(ldPtr(p.ptr(0), 748), 2400)
	old := Nox_xxx_unitMove_4E7010
	defer func() { Nox_xxx_unitMove_4E7010 = old }()
	var moved *server.Object
	var dest types.Pointf
	Nox_xxx_unitMove_4E7010 = func(o *server.Object, pos types.Pointf) { moved, dest = o, pos }
	require.Equal(t, 1, mark368(p.addr(0), 0, 0))
	p.set32(8, 4)
	require.Equal(t, 1, mark368(p.addr(0), 0, 0))
	require.Zero(t, ud[156])
	for _, name := range []string{"TeleportGlyph1", "TeleportGlyph2", "TeleportGlyph3", "TeleportGlyph4"} {
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: name}))
	}
	glyph := s.NewObjectByTypeID("Glyph")
	glyph.PosVec = types.Ptf(111, 222)
	for i, id := range []int{0, 47, 0, 49} {
		require.Equal(t, 1, mark368(p.addr(0), int32(uintptr(glyph.CObj())), id))
		require.Equal(t, math.Float32bits(111), testCreatedAt[4*i+2])
		require.Equal(t, byte(3), ud[156+i])
		stU32(ldPtr(ud.ptr(0), 116+4*i), 136, []uint32{9, 4, 4, 6}[i])
	}
	require.Equal(t, 1, mark368(p.addr(0), 0, 0))
	require.Equal(t, ud.u32(120), uint32(uintptr(moved.CObj())))
	require.Equal(t, types.Ptf(500, 500), dest)
	require.Equal(t, uint32(100), ldU32(moved.CObj(), 136))
	require.Equal(t, 1, mark368(p.addr(0), int32(uintptr(glyph.CObj())), 49))
	require.Equal(t, ud.u32(128), uint32(uintptr(moved.CObj())))
	require.Equal(t, glyph.Pos(), dest)
	for i := 0; i < 4; i++ {
		stU32(ldPtr(ud.ptr(0), 116+4*i), 136, 100)
	}
	require.Equal(t, 1, mark368(p.addr(0), 0, 0))
	require.Equal(t, ud.u32(116), uint32(uintptr(moved.CObj())))
	require.Zero(t, mark368(p.addr(0), 0, 50))
}

func TestSpells368Detonate(t *testing.T) {
	s, p, _ := setup367(t)
	old := Nox_xxx_dieGlyph_54DF30
	defer func() { Nox_xxx_dieGlyph_54DF30 = old }()
	var selected *server.Object
	Nox_xxx_dieGlyph_54DF30 = func(o *server.Object) { selected = o }
	require.Zero(t, detonate368(p.addr(0)))
	player := (*server.Object)(p.ptr(0))
	near, far, other := s.NewObjectByTypeID("Glyph"), s.NewObjectByTypeID("Glyph"), s.NewObjectByTypeID("Glyph")
	near.PosVec = types.Ptf(505, 500)
	far.PosVec = types.Ptf(500, 530)
	other.PosVec = player.Pos()
	s.Objs.List = other
	other.ObjNext = far
	far.ObjNext = near
	near.ObjNext = player
	require.Zero(t, detonate368(p.addr(0)))
	near.ObjOwner = player
	far.ObjOwner = player
	require.Equal(t, 1, detonate368(p.addr(0)))
	require.Same(t, near, selected)
}

func TestSpells368Lock(t *testing.T) {
	s, p, _ := setup367(t)
	cvar(door368(), 4).restored(t)
	cmemmap(0x5D4594, 2487704, 4).restored(t)
	cmemmap(0x5D4594, 2487716, 4).restored(t)
	clear(cmemmap(0x587000, 196184, 8).restored(t))
	require.Zero(t, lock368(p.addr(0)))
	add := func(x, y float32, kind uint32) cmem {
		o := s.NewObjectByTypeID("Wolf")
		m := cmemAt(o.CObj(), 768)
		m.set32(8, kind)
		m.set32(16, uint32(object.FlagActive))
		m.setPtr(748, newCmem(t, 64))
		m.set32(172, 2)
		m.setf32(176, 1)
		o.PosVec = types.Ptf(x, y)
		o.NewPos = o.Pos()
		s.Map.AddObjectToIndex(o)
		return m
	}
	add(501, 500, 2)
	add(620, 620, 128)
	require.Zero(t, lock368(p.addr(0)))
	far := add(550, 500, 128)
	near := add(501, 510, 128)
	near.setPtr(508, far)
	require.Zero(t, lock368(p.addr(0)))
	near.set32(508, 0)
	require.Equal(t, 1, lock368(p.addr(0)))
	require.Equal(t, uint32(p.addr(0)), near.u32(508))
	require.Equal(t, uint32(1900), near.u32(136))
	require.Zero(t, far.u32(508))
	s.SetFrame(110)
	require.Equal(t, 1, lock368(p.addr(0)))
	require.Equal(t, uint32(1910), near.u32(136))
}
