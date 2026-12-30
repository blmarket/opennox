package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions that set the equip flags of the items of NPCs (of the tables of weapons
// and armor), and mark them. The expected values are those of the original C code.

func TestNPCItemEquipFlags(t *testing.T) {
	s := newTestServer(t)
	names := []string{"Wolf", "Bow", "Longsword", "LeatherArmor", "ChainTunic"}
	setTestTypes(t, s, names...)
	// (The tables of the weapons and armor, of the types of the host.)
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipWeapon_4157C0()
	s.Nox_xxx_equipArmor_415AB0()
	var inds []uint16
	for _, n := range names {
		inds = append(inds, uint16(s.Types.ByID(n).Ind2()))
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		// An NPC (of its equips at 2056 and 2060 of its data), of the classes of the marks.
		a1, ud := newTestMonster(t)
		a1.set32(8, []uint32{0, 2, 0x400000, 0x20000000, 4, r.Uint32()}[r.IntN(6)])
		a1.set32(148, r.Uint32())
		a1.set32(152, r.Uint32()&^1)
		for k := 0; k < 32; k++ {
			a1.set32(560+4*k, r.Uint32())
		}
		ud.set32(2056, r.Uint32())
		ud.set32(2060, r.Uint32())
		// An item, of a type of the tables or not, of the classes of weapons (0x1001000) or not.
		item := newObject(t)
		item.set16(4, inds[r.IntN(len(inds))])
		item.set32(8, []uint32{0, 0x1000, 0x1000000, 0x2000000, 0x1001000, r.Uint32()}[r.IntN(6)])
		ret := ctest_nox_xxx_npcSetItemEquipFlags_4E4B20(a1.addr(0), (*nox_object_t)(item.ptr(0)), int32([]int{0, 1, 1, 2}[r.IntN(4)]))
		res = append(res, testMems{a1}.ref(uint32(uintptr(ret))), a1.u32(152), a1[560:692].clone(), ud.u32(2056), ud.u32(2060))
	}
	require.Equal(t, "dd055113f5a49255ffcdb387ab514d8572910d93", hashResults(res...))
}
