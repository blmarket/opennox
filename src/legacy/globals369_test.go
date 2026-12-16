package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

func setup369(t *testing.T) (*server.Server, cmem, cmem, cmem) {
	s, p, args := setup367(t)
	cvar(meteor369(), 4).restored(t).set32(0, 0)
	clear(cmemmap(0x5D4594, 2487736, 80).restored(t))
	cmemmap(0x5D4594, 2487700, 4).restored(t)
	for _, name := range []string{"SmallFist", "MediumFist", "LargeFist", "Meteor", "MeteorShower", "ToxicCloud", "ArachnaphobiaFocus", "SmallFlameCleanse", "MediumFlameCleanse", "FlameCleanse", "LargeFlameCleanse", "SmallBlueFlameCleanse", "MediumBlueFlameCleanse", "BlueFlameCleanse", "LargeBlueFlameCleanse"} {
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: name}))
		switch name {
		case "SmallFist", "MediumFist", "LargeFist", "Meteor", "MeteorShower", "ToxicCloud":
			typ := s.Types.ByID(name)
			data, _ := alloc.New(uint32(0))
			typ.UpdateDataSize = 4
			typ.UpdateData = unsafe.Pointer(data)
		}
	}
	caster := cmemAt(s.NewObjectByTypeID("Wolf").CObj(), 768)
	args.setf32(4, 512)
	args.setf32(8, 514)
	return s, p, caster, args
}

func TestSpells369Placement(t *testing.T) {
	s, p, c, a := setup369(t)
	c.setPtr(516, newObject(t))
	for i, tc := range []struct {
		name, typ     string
		level, amount int
		speed         float32
	}{
		{"fist", "SmallFist", 1, 12, -7}, {"fist", "MediumFist", 2, 24, -7}, {"fist", "LargeFist", 5, 60, -7}, {"meteor", "Meteor", 2, 42, -11}, {"shower", "MeteorShower", 1, 21, 0}, {"cloud", "ToxicCloud", 1, 75, 0}, {"arachna", "ArachnaphobiaFocus", 1, 0, 0},
	} {
		if i == 1 {
			setGameFlags(t, 2048)
		}
		require.Equal(t, 1, cast369(tc.name, 0, c.addr(0), p.addr(0), a.ptr(0), tc.level))
		require.Len(t, testCreatedAt, (i+1)*4)
		obj := u32Ptr(testCreatedAt[4*i].(uint32))
		require.Equal(t, uint16(s.Types.IndByID(tc.typ)), ldU16(obj, 4))
		owner := c.addr(0)
		if tc.name == "fist" {
			owner = p.addr(0)
			require.NotZero(t, ldU32(obj, 16)&0x800000)
			require.Equal(t, float32(9), ldF32(obj, 116))
		}
		require.Equal(t, []any{uint32(owner), math.Float32bits(512), math.Float32bits(514)}, testCreatedAt[4*i+1:4*i+4])
		if tc.amount != 0 {
			data := ldPtr(obj, 748)
			defer alloc.FreePtr(data)
			require.Equal(t, uint32(tc.amount), ldU32(data, 0))
		}
		if tc.speed != 0 {
			require.Equal(t, float32(255), ldF32(obj, 104))
			require.Equal(t, tc.speed, ldF32(obj, 108))
			require.NotZero(t, ldU32(obj, 20)&32)
		}
	}
}

func TestSpells369Rejected(t *testing.T) {
	s, p, c, a := setup369(t)
	p.set32(8, 4)
	cmemAt(ldPtr(p.ptr(0), 748), 2400).setPtr(276, newCmem(t, 4800))
	p.setf32(56, -500)
	for _, name := range []string{"fist", "meteor", "shower", "cloud", "arachna"} {
		require.Zero(t, cast369(name, 0, c.addr(0), p.addr(0), a.ptr(0), 1))
	}
	p.setf32(56, 500)
	item := newObject(t)
	c.setPtr(516, item)
	for _, tc := range []struct{ name, typ string }{{"fist", "LargeFist"}, {"meteor", "Meteor"}, {"blue", "FlameCleanse"}} {
		item.set16(4, uint16(s.Types.IndByID(tc.typ)))
		require.Zero(t, cast369(tc.name, c.addr(0), c.addr(0), p.addr(0), a.ptr(0), 1))
	}
	require.Empty(t, testCreatedAt)
}

func TestSpells369Cleanse(t *testing.T) {
	for _, mode := range []string{"flame", "blue", "blocked"} {
		t.Run(mode, func(t *testing.T) {
			s, p, c, _ := setup369(t)
			prev := testDeleted
			testDeleted = nil
			defer func() { testDeleted = prev }()
			dir := cmemmap(0x587000, 194136, 2048).restored(t)
			for i := 0; i < 256; i++ {
				dir.setf32(8*i, 1)
				dir.setf32(8*i+4, 0)
			}
			p.setf32(176, 6)
			c.setPtr(516, newObject(t))
			blocked := mode == "blocked"
			if blocked {
				p.setf32(56, -500)
				mode = "flame"
			}
			if mode == "blue" {
				setGameFlags(t, 2048)
			}
			require.Equal(t, 1, cast369(mode, c.addr(0), c.addr(0), p.addr(0), nil, 1))
			if blocked {
				require.Len(t, testDeleted, 48)
				require.Empty(t, testCreatedAt)
				return
			}
			require.Empty(t, testDeleted)
			n := len(testCreatedAt) / 4
			if mode == "flame" {
				require.Equal(t, 48, n)
			} else {
				require.Positive(t, n)
				require.Less(t, n, 48)
			}
			for i := 0; i < n; i++ {
				obj := u32Ptr(testCreatedAt[i*4].(uint32))
				require.Equal(t, math.Float32bits(510), testCreatedAt[i*4+2])
				require.Equal(t, float32(4), ldF32(obj, 80))
				require.Equal(t, ldU16(obj, 124), ldU16(obj, 126))
				require.GreaterOrEqual(t, ldU32(obj, 136), uint32(190))
				require.LessOrEqual(t, ldU32(obj, 136), uint32(280))
				require.Equal(t, float32(500), ldF32(obj, 156))
				require.NotZero(t, ldU32(obj, 744))
				require.NotZero(t, ldU32(obj, 8)&0x40000000)
				if mode == "blue" {
					require.Equal(t, uint16(s.Types.IndByID("SmallBlueFlameCleanse")), ldU16(obj, 4))
				}
			}
			require.NotNil(t, s.Objs.UpdatableList)
		})
	}
}

func TestSpells369Heal(t *testing.T) {
	s, p, c, a := setup369(t)
	require.Zero(t, cast369("heal", 0, 0, 0, a.ptr(0), 0))
	h := cmemAt(ldPtr(p.ptr(0), 556), 32)
	h.set16(4, 200)
	a.setPtr(0, p)
	s.Players.Mult.Warrior.Health = 2
	s.Players.Mult.Wizard.Health = 1.5
	s.Players.Mult.Conjurer.Health = 1.2
	require.Equal(t, 1, cast369("heal", 0, 0, 0, a.ptr(0), 0))
	require.Equal(t, uint16(10), h.u16(0))
	c.set32(8, 4)
	d, pl := newCmem(t, 320), newCmem(t, 4800)
	c.setPtr(748, d)
	d.setPtr(276, pl)
	for i, want := range []uint16{20, 15, 12, 10} {
		pl[2251] = byte(i)
		h.set16(0, 0)
		require.Equal(t, 1, cast369("heal", 0, c.addr(0), 0, a.ptr(0), 1))
		require.Equal(t, want, h.u16(0))
	}
	h.set16(0, 200)
	require.Equal(t, 1, cast369("heal", p.addr(0), p.addr(0), 0, a.ptr(0), 1))
	require.Equal(t, uint16(200), h.u16(0))
}

func TestSpells369Quake(t *testing.T) {
	s, p, c, _ := setup369(t)
	p.setPtr(508, c)
	c.set32(8, 4)
	require.Equal(t, int(int16(c.addr(0))), damage369(p.addr(0), p.addr(0)))
	target := s.NewObjectByTypeID("Wolf")
	m := cmemAt(target.CObj(), 768)
	data, hp := newCmem(t, 20), newCmem(t, 16)
	m.setPtr(748, data)
	m.setPtr(556, hp)
	m.set32(716, quakeAddr369())
	m.set32(16, 0x4000)
	require.Equal(t, 0x4000, damage369(m.addr(0), p.addr(0)))
	m.set32(16, uint32(object.FlagActive))
	require.Zero(t, damage369(m.addr(0), p.addr(0)))
	hp.set16(0, 100)
	m.setf32(56, 550)
	m.setf32(60, 500)
	m.set32(172, 1)
	target.NewPos = target.Pos()
	s.Map.AddObjectToIndex(target)
	require.Equal(t, 1, cast369("quake", 0, 0, p.addr(0), nil, 2))
	require.Equal(t, uint32(1), data.u32(0))
	require.Equal(t, uint32(c.addr(0)), data.u32(4))
	require.Equal(t, uint32(p.addr(0)), data.u32(8))
	require.Equal(t, uint32(50), data.u32(12))
	require.Equal(t, uint32(11), data.u32(16))
	require.Equal(t, 77, damage369(m.addr(0), p.addr(0)))
}
