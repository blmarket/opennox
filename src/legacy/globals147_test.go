package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the removes of the active teams, the allocations of the hits, and
// the shields of the players. The expected values are those of the original C code.

// testTeamsRemoved are the arguments of TeamsRemoveActive of the test servers, and testTeamsRes
// its result.
var (
	testTeamsRemoved []bool
	testTeamsRes     int
)

func (s *testServer) TeamsRemoveActive(hooks bool) int {
	testTeamsRemoved = append(testTeamsRemoved, hooks)
	return testTeamsRes
}

func TestTeamsHitsShields(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Sword", "SteelShield", "WoodenShield", "LeatherArmor", "SteelHelm")
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipArmor_415AB0()
	types := []uint16{0, uint16(s.Types.IndByID("Sword")), uint16(s.Types.IndByID("SteelShield")),
		uint16(s.Types.IndByID("WoodenShield")), uint16(s.Types.IndByID("LeatherArmor")), uint16(s.Types.IndByID("SteelHelm"))}
	cls := cvar(ctestvar_nox_alloc_hit_2491548()).restored(t)
	list := cvar(ctestvar_dword_5d4594_2491544()).restored(t)
	buckets := cmemmap(0x5D4594, 2490520, 0x400+4).restored(t)
	var res []any
	for seed := uint64(0); seed < 600; seed++ {
		r := newTestRand(seed)
		var ret any
		switch r.IntN(3) {
		case 0:
			testTeamsRemoved = nil
			testTeamsRes = []int{0, 1, int(r.Uint32())}[r.IntN(3)]
			ret = []any{ctest_sub_417CF0(), testTeamsRemoved}
		case 1:
			// The hits (of their buckets at 24) of a class, and the buckets.
			h := newTestClass(t, 28, 6)
			cls.set32(0, uint32(uintptr(h)))
			hits := classObjects(h, r.IntN(5), 28)
			for _, m := range hits {
				m.set32(24, uint32(r.IntN(256)))
			}
			h1, _ := linkList(hits, 4, -1)
			list.set32(0, h1)
			for i := range buckets {
				buckets[i] = 0xEE
			}
			ctest_nox_xxx_j_allocHitArray_511840()
			ret = []any{cls.u32(0) == uint32(uintptr(h)), buckets.clone(), list.u32(0), freeOrder(h, hits)}
		default:
			// The unit (of its player of its data at 276, of the shield at 2500), and its items (of
			// their classes at 8, flags at 16 and types at 4), or none.
			unit, ud, pl := newObject(t), newCmem(t, 300), newCmem(t, 2504)
			unit.setPtr(748, ud)
			ud.setPtr(276, pl)
			pl.set32(2500, 0xEEEEEEEE)
			var items testMems
			for i, n := 0, r.IntN(5); i < n; i++ {
				it := newObject(t)
				it.set16(4, types[r.IntN(len(types))])
				it.set32(8, []uint32{0, 0x2000000, 0x2000000, r.Uint32()}[r.IntN(4)])
				it.set32(16, []uint32{0, 0x100, 0x100, r.Uint32()}[r.IntN(4)])
				items = append(items, it)
			}
			if len(items) != 0 {
				h1, _ := linkList(items, 496, -1)
				unit.set32(504, h1)
			}
			var p unsafe.Pointer
			if r.IntN(6) != 0 {
				p = unit.ptr(0)
			}
			ctest_sub_980523((*nox_object_t)(p))
			ret = items.ref(pl.u32(2500))
		}
		res = append(res, ret)
	}
	require.Equal(t, "e0dc559ab7063114a13efe314dcf76bbffd14722", hashResults(res...))
}
