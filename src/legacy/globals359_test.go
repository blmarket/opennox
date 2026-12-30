package legacy

import (
	"image"
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

type mapServer359 struct {
	*prefabServer356
	t      *testing.T
	placed []*server.Object
}

func (s *mapServer359) CreateObjectAt(obj, owner server.Obj, pt types.Pointf) {
	o := obj.SObj()
	require.Nil(s.t, owner)
	require.Equal(s.t, pt.X, ldF32(o.CObj(), 56))
	require.Equal(s.t, pt.Y, ldF32(o.CObj(), 60))
	require.NotZero(s.t, ldU32(o.CObj(), 16)&0x1000000)
	require.Equal(s.t, uint32(42+len(s.placed)), ldU32(o.CObj(), 40))
	s.placed = append(s.placed, o)
	// Supply orientation data normally provided by the object's update type.
	switch o.TypeInd {
	case uint16(s.s.Types.IndByID("Gate")):
		stU32(o.CObj(), 8, 0x80)
	case uint16(s.s.Types.IndByID("Creature")):
		// The original reads the class word as a float before testing bit 1.
		stU32(o.CObj(), 8, 0x40000002)
	default:
		return
	}
	o.UpdateData = newCmem(s.t, 400).ptr(0)
	stU32(o.UpdateData, 376, 0xdeadbeef)
}

func mapGen359Setup(t *testing.T) *mapServer359 {
	base, _ := mapGen356Setup(t)
	ts := &mapServer359{prefabServer356: base, t: t}
	GetServer = func() Server { return ts }
	s := ts.s
	s.Objs.Init(64)
	t.Cleanup(s.Objs.FreeObjects)
	s.Types.Free()
	t.Cleanup(s.Types.Free)
	for _, th := range []things.Thing{{Name: "Gate", OnXfer: &things.ProcFunc{Name: "DoorXfer"}}, {Name: "Creature"}, {Name: "Gem"}, {Name: "SpellBook"}} {
		require.NoError(t, s.Types.ReadObjectType(&th))
	}
	cvar(g359Sequence()).restored(t).set32(0, 42)
	cvar(ctestvar_dword_5d4594_3835388()).restored(t).set32(0, 0)
	require.NotZero(t, s.Walls.Init())
	t.Cleanup(s.Walls.Free)
	field := reflect.ValueOf(&s.Walls).Elem().FieldByName("defsCnt")
	*(*int)(unsafe.Pointer(field.UnsafeAddr())) = 1
	def := s.Walls.DefByInd(0)
	def.Field749 = 3
	for i := range def.Variations12272[0] {
		def.Variations12272[0][i] = 3
	}
	clear(cmemmap(0x973F18, 35948, 12).restored(t))
	cvar(ctestvar_dword_5d4594_3835368()).restored(t).set32(0, 0)
	cvar(g359Variation()).restored(t).set32(0, 0)
	return ts
}

func TestMapGen359Walls(t *testing.T) {
	s := mapGen359Setup(t).s
	p, out := newCmem(t, 8), newCmem(t, 4)
	require.Zero(t, g359Lookup((*float2)(p.ptr(0)), out.ptr(0)))
	require.Zero(t, g359Lookup((*float2)(p.ptr(0)), nil))
	require.Zero(t, g359Delete((*float2)(p.ptr(0))))
	require.Zero(t, g359Wall(nil))
	p.set32(0, math.Float32bits(16))
	require.Zero(t, g359Wall(p.ptr(0)))
	require.Zero(t, g359Lookup((*float2)(p.ptr(0)), out.ptr(0)))
	require.Zero(t, g359Delete((*float2)(p.ptr(0))))
	p.set32(0, 0)
	tile := cmemmap(0x973F18, 35948, 12)
	tile.set32(0, 255)
	require.Equal(t, 1, g359Wall(p.ptr(0)))
	require.Nil(t, s.Walls.GetWallAtGrid(image.Pt(128, 128)))
	tile.set32(0, 0)
	tile.set32(4, 2)
	tile.set32(8, 1)
	require.Equal(t, 1, g359Wall(p.ptr(0)))
	require.Equal(t, 1, g359Lookup((*float2)(p.ptr(0)), out.ptr(0)))
	w := s.Walls.GetWallAtGrid(image.Pt(128, 128))
	require.NotNil(t, w)
	require.True(t, w.C() == ldPtr(out.ptr(0), 0))
	require.Equal(t, byte(2), w.Dir0)
	require.Equal(t, byte(1), w.Field2)
	require.Equal(t, byte(128), byte(w.Flags4))
	tile.set32(8, 3)
	require.Equal(t, 1, g359Wall(p.ptr(0)))
	require.Zero(t, w.Field2)
	cmemmap(0x587000, 71276+13+2, 1).restored(t)[0] = 4
	cvar(ctestvar_dword_5d4594_3835368()).set32(0, 1)
	cvar(g359Variation()).set32(0, 1)
	tile.set32(4, 1)
	require.Equal(t, 1, g359Wall(p.ptr(0)))
	require.Equal(t, byte(4), w.Dir0)
	require.Equal(t, byte(2), w.Field2)
	cvar(ctestvar_dword_5d4594_251560()).restored(t).set32(0, 0)
	w.Data = newCmem(t, 16).ptr(0)
	require.Equal(t, 1, g359Delete((*float2)(p.ptr(0))))
	require.Nil(t, s.Walls.GetWallAtGrid(image.Pt(128, 128)))
	require.Equal(t, -1, g359Line(p.ptr(0), -1, false))
	require.Equal(t, 1, g359Line(p.ptr(0), 0, true))
	require.Equal(t, 1, g359Line(p.ptr(0), 3, false))
	require.Equal(t, 1, g359Line(p.ptr(0), 3, true))
	for i := 1; i <= 2; i++ {
		for _, sign := range []int{-1, 1} {
			wall := s.Walls.GetWallAtGrid(image.Pt(128+i, 128+sign*i))
			require.NotNil(t, wall)
			require.Equal(t, byte((128+i)%3), wall.Field2)
		}
	}
}

func TestMapGen359Doors(t *testing.T) {
	ts := mapGen359Setup(t)
	r, d, p := newCmem(t, 376), newCmem(t, 224), newCmem(t, 8)
	r.setPtr(372, d)
	for mode := 0; mode < 4; mode++ {
		require.Zero(t, g359Door((*nox_mapgen_room_t)(r.ptr(0)), (*float2)(p.ptr(0)), 4, mode))
	}
	copy(d[100:], "Gate")
	copy(d[160:], "Gate")
	for mode, dirs := range [][]uint32{{8}, {8, 24}, {16}, {16, 0}} {
		start := len(ts.placed)
		require.Equal(t, 1, g359Door((*nox_mapgen_room_t)(r.ptr(0)), (*float2)(p.ptr(0)), 4, mode))
		require.Len(t, ts.placed, start+len(dirs))
		for i, dir := range dirs {
			o := ts.placed[start+i]
			for _, off := range []int{4, 8, 12} {
				require.Equal(t, dir, ldU32(o.UpdateData, off))
			}
			for _, off := range []int{56, 60} {
				require.Zero(t, int(ldF32(o.CObj(), off))%23)
			}
		}
		sign := -1
		if mode >= 2 {
			sign = 1
		}
		for i := 0; i <= 4; i++ {
			wall := ts.s.Walls.GetWallAtGrid(image.Pt(128+i, 128+sign*i))
			if i >= 2 && i < 2+len(dirs) {
				require.Nil(t, wall)
			} else {
				require.NotNil(t, wall)
			}
		}
	}
}

func TestMapGen359Objects(t *testing.T) {
	ts := mapGen359Setup(t)
	r := g358Room(t, 1, 80, 40)
	item, theme := newCmem(t, 100), newCmem(t, 1116)
	require.Nil(t, g359Spawn(nil))
	require.Nil(t, g359Move(nil, (*float2)(r.ptr(36))))
	require.True(t, g359Move(item.ptr(0), nil) == item.ptr(0))
	item.set32(68, 1)
	item.set32(72, 1)
	place := func(kind uint32, name string) uintptr {
		item.set32(0, kind)
		clear(item[4:64])
		copy(item[4:], name)
		return g354Place((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_room_t)(r.ptr(0)), (*nox_mapgen_decorItem_t)(item.ptr(0)))
	}
	require.Equal(t, uintptr(99), place(99, ""))
	require.Zero(t, place(0, "None"))
	require.Empty(t, ts.placed)
	require.Zero(t, place(0, "Creature"))
	require.Len(t, ts.placed, 1)
	require.NotEqual(t, uint32(0xdeadbeef), ldU32(ts.placed[0].UpdateData, 376))
	require.Nil(t, g359Spawn(nil))
	require.Zero(t, place(2, ""))
	require.Zero(t, place(3, "Unknown"))
	for _, kind := range []uint32{3, 4} {
		addr := place(kind, "Gem")
		require.NotZero(t, addr)
		require.Equal(t, addr, uintptr(ts.placed[len(ts.placed)-1].CObj()))
	}
	theme.set32(1096, 1)
	theme.set32(548, 3)
	require.NotZero(t, place(5, "*"))
	require.Len(t, ts.placed, 4)
	cvar(ctestvar_dword_5d4594_2487676()).restored(t).set32(0, 0)
	require.Equal(t, uintptr(0xffffffff), place(1, "Missing"))
}
