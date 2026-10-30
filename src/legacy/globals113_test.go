package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the deaths of monsters (of their sounds, script callbacks and the
// callbacks of their defs), and of the summons cast by units. The expected values are those of the
// original C code.

func TestMobGenericDeath(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	vm := newTestScript(t, s)
	// (The callback: of the value of its argument, at 1567712.)
	last := cmemmap(0x5D4594, 1567712, 4).restored(t)
	fn := ctestfn_sub_4E79B0()
	var res []any
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		last.set32(0, 0xEE)
		// A monster (of the class 2, or not), of its sound set (at 488 of its data, of the sound at
		// 60), its callback at 1264, and its def at 484 (of the callback at 228).
		a1 := newObject(t)
		setObjServer(t, a1, s)
		a1.set32(8, []uint32{2, 2, 0, 4, 0xFFFFFFFD}[r.IntN(5)])
		ud := newCmem(t, 1300)
		a1.setPtr(748, ud)
		set := newCmem(t, 64)
		set.set32(60, []uint32{0, 1, 100, 300, uint32(r.IntN(1000))}[r.IntN(5)])
		if r.IntN(4) != 0 {
			ud.setPtr(488, set)
		}
		def := newCmem(t, 232)
		if r.IntN(3) != 0 {
			def.set32(228, uint32(uintptr(fn)))
		}
		ud.setPtr(484, def)
		mems := testMems{a1, ud, set, def}
		ret := mems.ref(uint32(ctest_nox_xxx_mobGenericDeath_544C40(a1.addr(0))))
		res = append(res, ret, mems.ref(last.u32(0)), snd.take(mems), vm.refs(mems))
	}
	require.Equal(t, "e323ea40e51261e0e74e4ca2e2bcec6ffd8d841d", hashResults(res...))
}

func TestCastSummons(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(func() { s.Spells.Dur.List = nil })
	sids := []uint32{1, 74, 75, 90, 114, 115, 0x8000004B}
	var res []any
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		var objs testMems
		for i := 0; i < 3; i++ {
			objs = append(objs, newObject(t))
		}
		// The list (of 120 bytes, of the next at 116), of its spells (at 4) and casters (at 16).
		var list testMems
		for i, n := 0, r.IntN(6); i < n; i++ {
			d := newCmem(t, 120)
			d.set32(4, sids[r.IntN(len(sids))])
			if r.IntN(6) != 0 {
				d.setPtr(16, objs[r.IntN(len(objs))])
			}
			if len(list) > 0 {
				list[len(list)-1].setPtr(116, d)
			}
			list = append(list, d)
		}
		s.Spells.Dur.List = nil
		if len(list) > 0 {
			s.Spells.Dur.List = (*server.DurSpell)(list[0].ptr(0))
		}
		res = append(res, ctest_sub_540D40(objs[r.IntN(len(objs))].addr(0)))
	}
	require.Equal(t, "d9bd646a6b663920556b2fdf2c4e211506dc83c0", hashResults(res...))
}
