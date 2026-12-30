package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the cancels and finds of the duration spells (of the rays of their
// casters, and of their targets), the text messages to players, and the builtins of the scripts of
// the pets of the host and the journals of players. The expected values are those of the original C
// code.

// testDurSpells sets the duration spells of the server to a list of n random ones (of 120 bytes, of
// the next at 116), of the spells sids (at 4), levels (at 8), casters (at 16), targets (at 48) and
// flags (at 88).
func testDurSpells(t testing.TB, s *server.Server, r interface {
	Uint32() uint32
	IntN(int) int
}, n int, sids []uint32, casters, targets testMems) testMems {
	var list testMems
	for i := 0; i < n; i++ {
		d := newCmem(t, 120)
		d.set32(4, sids[r.IntN(len(sids))])
		d.set32(8, uint32(r.IntN(6)))
		if r.IntN(6) != 0 {
			d.setPtr(16, casters[r.IntN(len(casters))])
		}
		if r.IntN(3) != 0 {
			d.setPtr(48, targets[r.IntN(len(targets))])
		}
		d.set32(88, []uint32{0, 1, 2, r.Uint32()}[r.IntN(4)]&^1|uint32(r.IntN(4)/3))
		if len(list) > 0 {
			list[len(list)-1].setPtr(116, d)
		}
		list = append(list, d)
	}
	s.Spells.Dur.List = nil
	if len(list) > 0 {
		s.Spells.Dur.List = (*server.DurSpell)(list[0].ptr(0))
	}
	return list
}

func TestDurSpellsRaysFind(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	s.NetSendPacketXxx = Nox_xxx_netSendPacket_4E5030
	t.Cleanup(func() { s.Spells.Dur.List = nil })
	// (Of the rays, and not; of the chain lightning of no subs.)
	sids := []uint32{24, 43, 35, 8, 22, 59, 67, 1, 7, 9, 23, 0x80000018}
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		var objs testMems
		for i := 0; i < 4; i++ {
			o := newObject(t)
			setObjServer(t, o, s)
			// (Of no casters of players: of their reports of the stats of the spells.)
			o.set32(8, []uint32{0, 2, 0x10}[r.IntN(3)])
			o.set32(36, uint32(r.IntN(0x10000)))
			o.set16(124, uint16(r.IntN(256)))
			objs = append(objs, o)
		}
		list := testDurSpells(t, s, r, r.IntN(7), sids, objs, objs)
		a1 := objs[r.IntN(len(objs))]
		var ret any
		if r.IntN(2) == 0 {
			ctest_nox_xxx_cancelAllSpells_4FEE90((*nox_object_t)(a1.ptr(0)))
		} else {
			a2 := objs[r.IntN(len(objs))].addr(0)
			if r.IntN(8) == 0 {
				a2 = 0
			}
			ret = list.ref(uint32(ctest_sub_4FF2D0(int32(sids[r.IntN(len(sids))]), a2)))
		}
		var flags []any
		for _, d := range list {
			flags = append(flags, d.u32(88))
		}
		res = append(res, ret, flags, net.sent())
	}
	require.Equal(t, "8be36d8fe9a5bea306045571719aabcd46fafd62", hashResults(res...))
}

func TestNetInformTextMsg(t *testing.T) {
	s := newTestServer(t)
	nl := newTestNetList(t, s)
	var res []any
	for seed := uint64(0); seed < 500; seed++ {
		r := newTestRand(seed)
		a3 := newCmem(t, 4)
		a3.set32(0, r.Uint32())
		a2 := int32([]int{0, 1, 2, 12, 13, 16, 17, 20, 21, 3, 11, 14, 15, 18, 19, 22, -1, r.IntN(40)}[r.IntN(18)])
		ret := ctest_nox_xxx_netInformTextMsg_4DA0F0(int32(r.IntN(32)), a2, a3.ptr(0))
		res = append(res, ret, nl.take())
	}
	require.Equal(t, "872b7bdbda44b58128304550ce91c9fa13351eac", hashResults(res...))
}

func TestScriptPetsJournals(t *testing.T) {
	s := newTestServer(t)
	vm := newTestScript(t, s)
	net := newTestNet(t)
	t.Cleanup(s.Players.ResetAll)
	names := []string{"quest", "map", "key"}
	setTestScriptStrings(t, s, names...)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		s.Players.ResetAll()
		// The players (of all, for the host of 31), of journals (of entries of 76 bytes at 3644,
		// of their names, flags at 72 and nexts at 64) and units (at 2056).
		var pis, units, entries testMems
		for i := 0; i < 32; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			pi.set32(3644, 0)
			if i < 28 && r.IntN(3) != 0 {
				continue
			}
			for j, m := 0, r.IntN(3); j < m; j++ {
				e := newCmem(t, 76)
				copy(e, names[r.IntN(3)])
				e.set16(72, uint16(r.Uint32()))
				e.set32(64, pi.u32(3644))
				pi.setPtr(3644, e)
				entries = append(entries, e)
			}
			unit := newObject(t)
			unit.set32(8, []uint32{4, 4, 4, 0}[r.IntN(4)])
			unit.set32(36, uint32(r.IntN(0x8000)))
			ud := newCmem(t, 280)
			ud.setPtr(276, pi)
			unit.setPtr(748, ud)
			if r.IntN(4) != 0 {
				pi.setPtr(2056, unit)
			}
			pis = append(pis, pi)
			units = append(units, unit)
		}
		// The objects of the script (of the units, and a pet), or none.
		pet := newObject(t)
		setObjServer(t, pet, s)
		pet.set32(8, []uint32{0, 0x400}[r.IntN(2)])
		pet.set32(36, uint32(r.IntN(0x8000)))
		vm.objs[10] = (*server.Object)(pet.ptr(0))
		for i, u := range units {
			setObjServer(t, u, s)
			vm.objs[20+i] = (*server.Object)(u.ptr(0))
		}
		obj := int32([]int{0, 10, 11, 20, 20 + r.IntN(len(units)+1)}[r.IntN(5)])
		refs := append(append(append(testMems{pet}, pis...), units...), entries...)
		var ret any
		if r.IntN(2) == 0 {
			vm.stack = append(vm.stack[:0], obj)
			ret = ctest_nox_script_BecomePet_5167D0()
		} else {
			// (Of units of players, or none: of no pets, of no data.)
			if obj == 10 {
				obj = 0
			}
			vm.stack = append(vm.stack[:0], obj, int32(r.IntN(len(names))), int32(r.Uint32()))
			ret = ctest_nox_script_JournalEdit_5155A0()
		}
		res = append(res, ret, len(vm.stack), net.sent(), net.seqs.clone(), pet.u32(12), refs.ref(pet.u32(508)))
		for _, e := range entries {
			res = append(res, e.u16(72))
		}
		for _, pi := range pis {
			res = append(res, refs.ref(pi.u32(4580)) != 0)
			pi.set32(4580, 0)
		}
	}
	vm.stack = vm.stack[:0]
	require.Equal(t, "63ae714be806a4f2e408d480c03467a730072526", hashResults(res...))
}
