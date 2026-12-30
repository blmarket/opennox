package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the collides of monsters and their generators (of their script
// callbacks), and the messages of the respawns of players. The expected values are those of the
// original C code.

func TestCollideMonsterScripts(t *testing.T) {
	s := newTestServer(t)
	vm := newTestScript(t, s)
	var res []any
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		// A monster (of its callbacks at 1272 and 72 of its data), and the object of the collide
		// (of the class of players, or not), or none.
		a1 := newObject(t)
		ud := newCmem(t, 1300)
		a1.setPtr(748, ud)
		a2 := newObject(t)
		a2.set32(8, []uint32{0, 4, 2, 0xFFFFFFFB, r.Uint32()}[r.IntN(5)])
		p2 := a2.ptr(0)
		if r.IntN(6) == 0 {
			p2 = nil
		}
		mems := testMems{a1, ud, a2}
		var ret any
		if r.IntN(2) == 0 {
			ret = mems.ref(uint32(uintptr(ctest_nox_xxx_collideMonsterEventProc_4E83B0(a1.addr(0), (*server.Object)(p2)))))
		} else {
			ctest_nox_xxx_collideMonsterGen_4EBE10(a1.addr(0), int32(uintptr(p2)))
		}
		res = append(res, ret, vm.refs(mems))
	}
	require.Equal(t, "03f68225b047c61bc7b1251ffb1527c9128bc620", hashResults(res...))
}

func TestNetSendPlayerRespawn(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	// (The types of the bits of the flags, in the tables of the weapons and armor of the host.)
	names := []string{"StreetShirt", "StreetPants", "StreetSneakers", "StaffWooden", "WizardRobe", "Sword", "Longsword", "WoodenShield"}
	setTestTypes(t, s, names...)
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipWeapon_4157C0()
	s.Nox_xxx_equipArmor_415AB0()
	var res []any
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		for _, n := range names {
			s.Types.ByID(n).SetAllowed(r.IntN(2) == 0)
		}
		// A unit (of its net code at 36).
		u := newObject(t)
		u.set32(36, []uint32{0, 7, 0x8000, r.Uint32()}[r.IntN(4)])
		ret := ctest_nox_xxx_netSendPlayerRespawn_4EFC30((*server.Object)(intPtr(u.addr(0))), int8(r.Uint32()))
		res = append(res, ret, net.sent(), net.seqs.clone())
	}
	require.Equal(t, "8c1434b83bad4ef50a9b0bf1609f414e82ff2402", hashResults(res...))
}
