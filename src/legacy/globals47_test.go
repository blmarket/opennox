package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the kinds of monsters (mimics, plants, zombies, magic missiles), and
// of the names of actions of monsters. The expected values are those of the original C code.

func TestMonsterKinds(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Mimic", "CarnivorousPlant", "Zombie", "VileZombie")
	ids := cmemmap(0x5D4594, 2488524, 16).restored(t)
	missile := cmemmap(0x5D4594, 2489156, 4).restored(t)
	// The table (of names) at 261768: not loaded for the tests.
	// (With the words before and after it, of names too.)
	names := cmemmap(0x587000, 261768-4, 4*74).restored(t)
	var strs testMems
	for i := 0; i < 74; i++ {
		strs = append(strs, newCstr(t, "action"))
		names.setPtr(4*i, strs[i])
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		for i := 0; i < len(ids); i += 4 {
			ids.set32(i, []uint32{0, 0, 1, 2, 3, 4, 5, 0x1000000}[r.IntN(8)])
		}
		missile.set32(0, r.Uint32())
		o := newObject(t)
		o.set32(4, uint32(r.IntN(7)))
		o.set32(8, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
		o.set32(12, []uint32{0, 2, r.Uint32()}[r.IntN(3)])
		ud := newCmem(t, 600)
		ud.set32(4, uint32(r.IntN(3)))
		ud.set32(516, r.Uint32())
		ud.set32(520, []uint32{0, 1, 0x1000000, r.Uint32()}[r.IntN(4)])
		o.setPtr(748, ud)
		var ret any
		switch r.IntN(6) {
		case 0:
			ret = ctest_nox_xxx_unitIsMimic_534840((*server.Object)(intPtr(o.addr(0))))
		case 1:
			ret = ctest_nox_xxx_unitIsPlant_534A10((*server.Object)(intPtr(o.addr(0))))
		case 2:
			ret = ctest_nox_xxx_unitIsZombie_534A40((*server.Object)(intPtr(o.addr(0))))
		case 3:
			a2 := int32(r.IntN(3))
			ret = selfOr(ctest_nox_xxx_unitIsMagicMissile_540B60(o.addr(0), a2), o.addr(0))
		case 4:
			ret = strs.ref(uint32(uintptr(unsafe.Pointer(ctest_sub_534650(int32([]int{-1, 0, 1, 71, 72, r.IntN(100)}[r.IntN(6)]))))))
		default:
			ret = refsOf(ud).ref(uint32(ctest_sub_532880((*server.Object)(intPtr(o.addr(0))))))
		}
		res = append(res, ret, ids.clone(), missile.u32(0), ud.u32(520))
	}
	require.Equal(t, "b954c010fe9003147fe9dae9dd4cd71171bd2337", hashResults(res...))
}

// refsOf are the blocks, as testMems.
func refsOf(ms ...cmem) testMems { return testMems(ms) }
