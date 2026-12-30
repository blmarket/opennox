package legacy

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// testForces are the forces applied of the test servers (of their objects, vectors and forces).
var testForces []any

func (s *testServer) ApplyForce(obj *server.Object, vec types.Pointf, force float64) {
	testForces = append(testForces, uintptr(unsafe.Pointer(obj)), math.Float32bits(vec.X), math.Float32bits(vec.Y), force)
}

// Unit tests of C functions of the unsets of the statuses of the players, the first items of the
// lists of the table, and the winks of the balls. The expected values are those of the original C
// code.

func TestStatusesListsWinks(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	t.Cleanup(s.Players.ResetAll)
	setTestTypes(t, s, "GameBall", "Rock")
	f, ok := reflect.TypeOf(server.Object{}).FieldByName("serverHandle")
	require.True(t, ok)
	handle := int(f.Offset)
	typs := []uint16{uint16(s.Types.IndByID("GameBall")), uint16(s.Types.IndByID("Rock"))}
	oldPlay := noxflags.GetGamePlay()
	noxflags.UnsetGamePlay(oldPlay)
	t.Cleanup(func() {
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(oldPlay)
	})
	var ticks uint64
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { PlatformTicks = oldTicks })
	var calls []any
	old4E8290 := Sub_4E8290
	Sub_4E8290 = func(a1 byte, a2 uint16) int { calls = append(calls, "4E8290", a1, a2); return 0 }
	t.Cleanup(func() { Sub_4E8290 = old4E8290 })
	// (The objects of the sounds, of the cases.)
	var objs testMems
	oldTrace := s.Audio.Trace
	s.Audio.Trace = func(id sound.ID, obj *server.Object, pos *types.Pointf, kind int, code uint32) {
		calls = append(calls, "aud", int(id), objs.ref(uint32(uintptr(unsafe.Pointer(obj)))), pos == nil, kind, code)
	}
	t.Cleanup(func() { s.Audio.Trace = oldTrace })
	timeout := cmemmap(0x5D4594, 3468, 8).restored(t)
	modes := cmemmap(0x587000, 4704, 4*6).restored(t)
	mins := cmemmap(0x5D4594, 3500, 6).restored(t)
	limit := cmemmap(0x587000, 4660, 4).restored(t)
	ball := cmemmap(0x5D4594, 1568872, 4).restored(t)
	// The table of the lists (of 120 bytes, of 10 lists of 12 bytes).
	lists := cmemmap(0x5D4594, 839892, 120*4).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		calls, testForces, objs = nil, nil, nil
		var ret any
		switch r.IntN(3) {
		case 0:
			ticks = []uint64{0, 1000, r.Uint64()}[r.IntN(3)]
			timeout.set32(0, r.Uint32())
			timeout.set32(4, r.Uint32())
			for i := 0; i < 6; i++ {
				modes.set32(4*i, []uint32{0x10, 0x20, 0x40, 0x400, 0x1000, r.Uint32() & 0x17F0}[r.IntN(6)])
			}
			for i := range mins {
				mins[i] = []uint8{0, 0, 1, uint8(r.Uint32())}[r.IntN(4)]
			}
			limit.set32(0, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, 1, 1, 0x81, 0x11, 0x21, 0x401, r.Uint32()}[r.IntN(9)]))
			// The players (of their units at 2056, or none, and their flags at 3680).
			s.Players.ResetAll()
			var pls testMems
			for i, n := 0, 1+r.IntN(3); i < n; i++ {
				pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				pl.set32(2056, []uint32{0, 1}[r.IntN(2)])
				pl.set32(3680, []uint32{0, 1, 0x21, 0x423, r.Uint32()}[r.IntN(5)])
				pl.set16(2060, uint16(r.Uint32()))
				pls = append(pls, pl)
			}
			pl := pls[r.IntN(len(pls))]
			a2 := int32([]uint32{1, 1, 0x423, 0x400, 0x20, 0x2, 0x100, 8, 4, 1059, r.Uint32()}[r.IntN(11)])
			// (Of the class of the messages full, or not: of the reports failed.)
			if r.IntN(5) == 0 {
				for c := alloc.AsClass(unsafe.Pointer(uintptr(net.cls.u32(0)))); c.NewObject() != nil; {
				}
			}
			v := ctest_nox_xxx_playerUnsetStatus_417530((*nox_playerInfo)(pl.ptr(0)), a2)
			ret = []any{v, pl.u32(3680), timeout.u32(0), timeout.u32(4), limit.u32(0)}
		case 1:
			// The lists (empty, of none, or of items: of their heads, or not), of their items (at 112
			// of their blocks).
			for i := range lists {
				lists[i] = 0
			}
			var items testMems
			// (Of few items: of the rows found by their strides.)
			for k := 0; k < 40; k++ {
				head := lists[12*k:]
				switch r.IntN(48) {
				case 0, 4:
					head.set32(0, 0)
				case 1:
					// (Of a head of a list: its own field 2.)
					it := newCmem(t, 128)
					it.setPtr(112, it[112:])
					it.setPtr(120, it[112:])
					head.setPtr(0, it[112:])
					items = append(items, it)
				case 2, 3:
					it := newCmem(t, 128)
					it.set32(120, r.Uint32()&0xFFFF)
					head.setPtr(0, it[112:])
					items = append(items, it)
				default:
					head.setPtr(0, head)
					head.setPtr(4, head)
					head.setPtr(8, head)
				}
			}
			a1 := int32([]int{-1, 0, 1, 2, 3, 4}[r.IntN(6)])
			p := ctest_sub_4521A0(a1)
			ret = items.ref(uint32(uintptr(p)))
		default:
			ball.set32(0, []uint32{0, 0, uint32(typs[0]), uint32(typs[1]), r.Uint32() & 0xFFFF}[r.IntN(5)])
			// The owner (of its position at 56), and its objects (of their types, flags at 16 and
			// fields at 520).
			owner := newObject(t)
			setObjServer(t, owner, s)
			owner.set32(56, r.Uint32())
			owner.set32(60, r.Uint32())
			objs = testMems{owner}
			for i, n := 0, r.IntN(4); i < n; i++ {
				o := newObject(t)
				setObjServer(t, o, s)
				o.set16(4, typs[r.IntN(len(typs))])
				o.set32(16, r.Uint32())
				o.set32(520, r.Uint32()&0xFFFF)
				s.ObjSetOwner((*server.Object)(owner.ptr(0)), (*server.Object)(o.ptr(0)))
				objs = append(objs, o)
			}
			v := ctest_nox_xxx_checkWinkFlags_4F7DF0((*nox_object_t)(owner.ptr(0)))
			// (Of no handles of the servers: of the order of the tests.)
			for _, o := range objs {
				o.set32(handle, 0)
			}
			ret = []any{v, ball.u32(0), objs.words()}
			for i, v := range testForces {
				if p, ok := v.(uintptr); ok {
					testForces[i] = objs.ref(uint32(p))
				}
			}
		}
		res = append(res, ret, calls, testForces, net.sent())
	}
	require.Equal(t, "713d494a0fb7c0a90a795aa25ad92f97cd30734d", hashResults(res...))
}
