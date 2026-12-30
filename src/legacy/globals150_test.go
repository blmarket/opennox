package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the updates of the burns of the black powders and the fragments of
// the death balls, and the removes of the monitors of the monsters. The expected values are those
// of the original C code.

// testDamages are the damages around of the test servers (of their arguments), as their objects
// as addresses.
var testDamages []any

func (s *testServer) Nox_xxx_mapDamageUnitsAround(pos types.Pointf, r1, r2 float32, dmg int, dtyp object.DamageType, who *server.Object, a7 server.Obj, damageWalls bool) {
	testDamages = append(testDamages, math.Float32bits(pos.X), math.Float32bits(pos.Y), math.Float32bits(r1),
		math.Float32bits(r2), dmg, int(dtyp), uintptr(unsafe.Pointer(who)), a7 == nil || a7.SObj() == nil, damageWalls)
}

func TestBurnsFragmentsMonitors(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	walls := false
	oldWalls := GetDoDamageWalls
	GetDoDamageWalls = func() bool { return walls }
	t.Cleanup(func() { GetDoDamageWalls = oldWalls })
	// The marks of the minimap of the players (of the indexes of the test).
	inds := []int{0, 1, 31}
	clearMarks := func() {
		for _, i := range inds {
			s.Players.ByIndRaw(ntype.PlayerInd(i)).Field4580 = nil
		}
	}
	t.Cleanup(clearMarks)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		frame := []uint32{0, 10, 100, r.Uint32()}[r.IntN(4)]
		s.SetFrame(frame)
		s.SetTickRate([]uint32{0, 1, 30, r.Uint32() & 0xFF}[r.IntN(4)])
		net.reset(t, r)
		walls = r.IntN(2) == 0
		testDamages, testDeleted = nil, nil
		// The object (of its position at 56, its created frame at 128, and its frame at 136).
		obj := newObject(t)
		obj.set32(56, r.Uint32())
		obj.set32(60, r.Uint32())
		at := func() uint32 {
			return frame - []uint32{0, 1, 2, 3, 10, 11, 59, 60, 61, r.Uint32()}[r.IntN(10)]
		}
		obj.set32(128, at())
		obj.set32(136, []uint32{obj.u32(128), frame, at()}[r.IntN(3)])
		objs := testMems{obj}
		var ret any
		switch r.IntN(3) {
		case 0:
			ctest_nox_xxx_updateBlackPowderBurn_53CCB0(obj.addr(0))
			ret = obj.u32(136)
		case 1:
			ctest_nox_xxx_updateDeathBallFragment_53D220(obj.addr(0))
		default:
			// The unit (of its player of its data at 276, of the index at 2064), and the monster
			// (of its flags at 12, and its owner), or none. (The C code reads the data of the unit
			// before its check: of none, it crashes.)
			unit, ud, pl := newObject(t), newCmem(t, 300), newCmem(t, 2068)
			unit.setPtr(748, ud)
			ud.setPtr(276, pl)
			ind := inds[r.IntN(len(inds))]
			pl.set8(2064, uint8(ind))
			mon, owner := newObject(t), newObject(t)
			// (Of small random words: of no addresses of the objects.)
			mon.set32(12, []uint32{0, 0x80, r.Uint32() & 0xFFFF}[r.IntN(3)])
			mon.set32(36, r.Uint32()&0xFFFF)
			if r.IntN(2) == 0 {
				s.ObjSetOwner((*server.Object)(owner.ptr(0)), (*server.Object)(mon.ptr(0)))
			}
			// (A mark of the monster on the minimap of the player, of its flags, or not.)
			clearMarks()
			if r.IntN(3) != 0 {
				s.Players.Nox_xxx_netMarkMinimapObject_417190(ntype.PlayerInd(ind), (*server.Object)(mon.ptr(0)), uint32(1+r.IntN(3)))
			}
			objs = testMems{unit, mon, owner, ud, pl}
			var p unsafe.Pointer
			if r.IntN(5) != 0 {
				p = mon.ptr(0)
			}
			ctest_nox_xxx_monsterRemoveMonitors_4E7B60((*nox_object_t)(unit.ptr(0)), (*nox_object_t)(p))
			var mark any = "none"
			if m := s.Players.ByIndRaw(ntype.PlayerInd(ind)).Field4580; m != nil {
				mark = m.Field0
			}
			ret = []any{mon.u32(12), objs.ref(mon.u32(508)), objs.words(), mark}
		}
		for i, v := range testDamages {
			if p, ok := v.(uintptr); ok {
				testDamages[i] = objs.ref(uint32(p))
			}
		}
		var deleted []uint32
		for _, p := range testDeleted {
			deleted = append(deleted, objs.ref(uint32(p)))
		}
		res = append(res, ret, testDamages, deleted, nl.take(), net.sent())
	}
	require.Equal(t, "b342fce143581c709d1d082bfe97376aae5a5a83", hashResults(res...))
}
