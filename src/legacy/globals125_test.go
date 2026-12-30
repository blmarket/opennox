package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the frees of the spawns of monsters (of the deletes of the glyphs of
// their inventories, for the flag 0x2000 at 12). The expected values are those of the original C
// code.

func TestMonsterSpawnGlyphsFree(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Glyph", "Sword")
	inds := []uint16{uint16(s.Types.ByID("Wolf").Ind2()), uint16(s.Types.ByID("Glyph").Ind2()), uint16(s.Types.ByID("Sword").Ind2())}
	// (The type of the glyphs, found once.)
	// (Of the bytes before it, of 0: of the checks of its word.)
	before := cmemmap(0x5D4594, 2386356, 4).restored(t)
	before.set32(0, 0)
	glyph := cmemmap(0x5D4594, 2386360, 4).restored(t)
	cls := cvar(ctestvar_nox_alloc_spawn_2386216()).restored(t)
	spawns := cvar(ctestvar_dword_5d4594_2386212()).restored(t)
	t.Cleanup(func() { testDeleted = nil })
	var res []any
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		testDeleted = testDeleted[:0]
		switch r.IntN(3) {
		case 0:
			glyph.set32(0, 0)
		case 1:
			// (Of a stale one, of its low or high bytes.)
			glyph.set32(0, []uint32{uint32(inds[0]), 0x01000000}[r.IntN(2)])
		}
		// The spawns (of 12 bytes, of the nexts at 4 and 8).
		h := newTestClass(t, 12, 4)
		cls.set32(0, uint32(uintptr(h)))
		objs := classObjects(h, 3, 12)
		h1, _ := linkList(objs, 4, 8)
		spawns.set32(0, h1)
		// The monster (of the class 2, of the flag 0x2000 at 12, of its spawn at 2196 and owner at
		// 2192 of its data), of its inventory (at 504, of the nexts at 496) of types.
		// (Of a byte past the spawn, of the checks of its word.)
		a1, ud := newObject(t), newCmem(t, 2204)
		ud[2200] = uint8(r.IntN(2))
		a1.set32(8, []uint32{2, 2, 0, r.Uint32()}[r.IntN(4)])
		a1.set32(12, []uint32{0x2000, 0x2000, 0, r.Uint32()}[r.IntN(4)])
		a1.setPtr(748, ud)
		other, ud2 := newObject(t), newCmem(t, 100)
		other.setPtr(748, ud2)
		ud2.set8(86, 5)
		if r.IntN(2) == 0 {
			ud.setPtr(2192, other)
		}
		if r.IntN(3) != 0 {
			ud.setPtr(2196, objs[r.IntN(len(objs))])
		}
		var inv testMems
		for i, n := 0, r.IntN(4); i < n; i++ {
			it := newObject(t)
			it.set16(4, inds[r.IntN(len(inds))])
			inv = append(inv, it)
		}
		hi, _ := linkList(inv, 496, -1)
		a1.set32(504, hi)
		ctest_sub_50E210((*nox_object_t)(a1.ptr(0)))
		var deleted []any
		for _, p := range testDeleted {
			deleted = append(deleted, inv.ref(uint32(p)))
		}
		res = append(res, deleted, ud.u32(2192) != 0, ud.u32(2196) != 0, ud2[86], listOrder(spawns.u32(0), objs, 4), freeOrder(h, objs), glyph.u32(0))
	}
	require.Equal(t, "d591b4c24099da10e19e5cc805e3eda73e4aedd4", hashResults(res...))
}
