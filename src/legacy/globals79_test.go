package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that free the spawns of monsters (but of zombies), and mark enemies.
// The expected values are those of the original C code.

func TestSpawnsOfMonstersEnemies(t *testing.T) {
	s := newTestServer(t)
	cls := cvar(ctestvar_nox_alloc_spawn_2386216()).restored(t)
	spawns := cvar(ctestvar_dword_5d4594_2386212()).restored(t)
	zombies := cmemmap(0x5D4594, 2488532, 8).restored(t)
	enemy := cvar(ctestvar_dword_5d4594_1599708()).restored(t)
	names := []string{"Wolf", "Zombie", "VileZombie"}
	var res []any
	for seed := uint64(0); seed < 600; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setTestTypes(t, s, names...)
		zombies.set32(0, 0)
		zombies.set32(4, 0)
		var ret any
		switch r.IntN(2) {
		case 0:
			// A monster (of a type of zombies, or not), of a spawn and an owner (or not), or none.
			h := newTestClass(t, 12, 4)
			cls.set32(0, uint32(uintptr(h)))
			objs := classObjects(h, 3, 12)
			h1, _ := linkList(objs, 4, 8)
			spawns.set32(0, h1)
			a1, ud := newObject(t), newCmem(t, 2200)
			a1.set16(4, uint16(r.IntN(len(names)+1)))
			a1.setPtr(748, ud)
			other, ud2 := newObject(t), newCmem(t, 100)
			other.setPtr(748, ud2)
			ud2.set8(86, 5)
			if r.IntN(2) == 0 {
				ud.setPtr(2192, other)
			}
			if k := r.IntN(4); k != 0 {
				ud.setPtr(2196, objs[k-1])
			}
			if r.IntN(8) == 0 {
				ctest_sub_50E1E0(nil)
			} else {
				ctest_sub_50E1E0((*server.Object)(intPtr(a1.addr(0))))
			}
			refs := append(testMems{other}, objs...)
			ret = []any{refs.ref(ud.u32(2192)), refs.ref(ud.u32(2196)), ud2[86], listOrder(spawns.u32(0), objs, 4), freeOrder(h, objs)}
		default:
			// Objects (of monsters, or not) that are enemies (or not), and a mark (or not).
			a1, a2 := newObject(t), newObject(t)
			// (Of a generator of monsters to a player, an enemy.)
			a1.set32(8, []uint32{0, 2, 2, 0x20000}[r.IntN(4)])
			a2.set32(8, []uint32{0, 2, 2, 4}[r.IntN(4)])
			for _, o := range []cmem{a1, a2} {
				o.setPtr(748, newCmem(t, 2200))
			}
			enemy.set32(0, []uint32{0, 1, 2, r.Uint32()}[r.IntN(4)])
			ctest_sub_50CAC0((*nox_object_t)(intPtr(a1.addr(0))), (*nox_object_t)(intPtr(a2.addr(0))))
			ret = enemy.u32(0)
		}
		res = append(res, ret, zombies.clone())
	}
	require.Equal(t, "77052c6a5deeb0df4774cad66983764f03cc3dcf", hashResults(res...))
}
