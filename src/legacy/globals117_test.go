package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the reveals of the balls and crowns on the minimaps of players, and
// the checks of the harms of units (of their teams, the players of their owners, and their
// abilities). The expected values are those of the original C code.

func TestMinimapRevealFlag(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "GameBall", "Crown")
	inds := []uint16{uint16(s.Types.ByID("Wolf").Ind2()), uint16(s.Types.ByID("GameBall").Ind2()), uint16(s.Types.ByID("Crown").Ind2())}
	// (The types of the balls and crowns, found once.)
	// (Of the bytes around them, of 0: of the checks of their words.)
	around := cmemmap(0x5D4594, 1563268, 24).restored(t)
	for i := range around {
		around[i] = 0
	}
	ball := cmemmap(0x5D4594, 1563284, 4)
	crown := cmemmap(0x5D4594, 1563272, 4)
	t.Cleanup(func() { s.Objs.List = nil })
	t.Cleanup(s.Players.ResetAll)
	var res []any
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		s.Players.ResetAll()
		// (Of none, or stale ones of their low or high bytes, found once.)
		for _, c := range []cmem{ball, crown} {
			switch r.IntN(4) {
			case 0:
				c.set32(0, 0)
			case 1:
				c.set32(0, []uint32{uint32(inds[0]), 0x01000000}[r.IntN(2)])
			}
		}
		// Objects of the server, of types, and of the flag 4 at 16 or not.
		var objs testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			o := newObject(t)
			o.set16(4, inds[r.IntN(len(inds))])
			o.set32(16, []uint32{0, 4, 4, 0xFFFFFFFB, r.Uint32()}[r.IntN(5)])
			objs = append(objs, o)
		}
		h, _ := linkList(objs, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		a1 := int32(r.IntN(4))
		ret := ctest_nox_xxx_servMinimapRevealFlag_4DE380(a1)
		pl := cmemAt(s.Players.ByIndRaw(ntype.PlayerInd(a1)).C(), 4800)
		var marks []any
		for p, i := pl.u32(4580), 0; p != 0 && i < 20; i++ {
			m := cmemAt(unsafe.Pointer(uintptr(p)), 16)
			marks = append(marks, m.u32(0), objs.ref(m.u32(4)))
			if p = m.u32(8); p == pl.u32(4580) {
				break
			}
		}
		res = append(res, objs.ref(uint32(ret)), marks, ball.u32(0), crown.u32(0))
		for _, o := range objs {
			res = append(res, o.u32(20))
			s.Players.Nox_xxx_netUnmarkMinimapObj_417300(ntype.PlayerInd(a1), (*server.Object)(o.ptr(0)), 0xFFFFFFFF)
		}
	}
	require.Equal(t, "f08909a48e002513a3feb7a80fd69aa9ee2471b3", hashResults(res...))
}

func TestUnitsCanHarm(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	t.Cleanup(s.Abils.Reset)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 2048, 512, 2560, r.Uint32() & 0xA01, 1, 0x201, 0x801}[r.IntN(8)]))
		s.Players.ResetAll()
		s.Abils.Reset()
		// The players (of their units, of the flag 2 at 16 or not; of one for the flag 2048).
		for i, n := 0, r.IntN(3); i < n || noxflags.HasGame(2048) && i < 1; i++ {
			pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			u := newObject(t)
			u.set32(8, 4)
			u.set32(16, []uint32{0, 2, r.Uint32()}[r.IntN(3)])
			ud := newCmem(t, 280)
			ud.setPtr(276, pl)
			u.setPtr(748, ud)
			pl.setPtr(2056, u)
		}
		// The units (of their teams at 48, of their owners at 508, of players or not), and the
		// ability 4 of the second, or not.
		obj := func() cmem {
			o := newObject(t)
			o.set32(8, []uint32{0, 2, 4, 6, 1, 3}[r.IntN(6)])
			o[52] = uint8(r.IntN(3))
			return o
		}
		a1, a2 := obj(), obj()
		for _, o := range []cmem{a1, a2} {
			if r.IntN(2) == 0 {
				owner := obj()
				o.setPtr(508, owner)
			}
		}
		if r.IntN(3) == 0 {
			a2.setPtr(508, a1)
		}
		if r.IntN(3) == 0 {
			d := s.Abils.GetFor((*server.Object)(a2.ptr(0)))
			d.ExecList = &server.ExecAbilityClass{Abil: server.Ability([]int{4, 4, 1, 3}[r.IntN(4)])}
		}
		p2 := a2.ptr(0)
		if r.IntN(6) == 0 {
			p2 = nil
		}
		res = append(res, ctest_sub_4E9A30((*nox_object_t)(a1.ptr(0)), (*nox_object_t)(p2)))
	}
	require.Equal(t, "ed5b6c5c9472dd0c126f802e0e24c1a98a5790bb", hashResults(res...))
}
