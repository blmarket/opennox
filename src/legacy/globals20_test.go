package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that use the indexes of object types by their names (droppable items,
// objects of the map generator, monster definitions, carnivorous plants and toxic clouds), and
// choose quest maps at random. The expected values are those of the original C code.

// setTestTypes makes the object types of the server the ones of the names (from the index 1).
func setTestTypes(t testing.TB, s *server.Server, names ...string) {
	s.FreeObjectTypes()
	for _, n := range names {
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: n}))
	}
}

func TestDroppableItems(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Sword", "Axe", "Bow", "Gold")
	table := cmemmap(0x587000, 279432, 12*6).restored(t)
	loaded := cvar(ctestvar_dword_5d4594_2488728()).restored(t)
	names := []cmem{newCstr(t, "Axe"), newCstr(t, "gold"), newCstr(t, "Unknown"), newCstr(t, "Bow")}
	var res []any
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		for i := range table {
			table[i] = 0xEE
		}
		n := r.IntN(5)
		for i := 0; i < n; i++ {
			table.setPtr(12*i, names[r.IntN(len(names))])
			table.set32(12*i+8, uint32(r.IntN(16)))
		}
		table.set32(12*n, 0)
		loaded.set32(0, 0)
		if r.IntN(3) == 0 {
			res = append(res, uint32(uintptr(ctest_sub_53EC40())))
		}
		obj := newObject(t)
		obj.set16(4, uint16(r.IntN(6)))
		obj.set16(6, uint16(r.IntN(2)))
		if n == 0 {
			// (Not read for an empty table.)
			table.set32(4, obj.u32(4)&0xFFFF)
		}
		a1 := obj.addr(0)
		if r.IntN(8) == 0 {
			a1 = 0
		}
		if r.IntN(2) == 0 {
			res = append(res, ctest_nox_xxx_ItemIsDroppable_53EBF0((*server.Object)(intPtr(a1))))
		} else {
			res = append(res, ctest_sub_53EC80((*server.Object)(intPtr(a1)), int32(r.IntN(16))))
		}
		res = append(res, loaded.u32(0))
		for i := 0; i < n; i++ {
			res = append(res, table.u32(12*i+4))
		}
	}
	require.Equal(t, "bf83a30ff74535a8ece70611c506d98e4f55a995", hashResults(res...))
}

func TestTypesByName(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Bear", "CarnivorousPlant", "ToxicCloud", "SmallToxicCloud", "None")
	obj := cvar(ctestvar_dword_5d4594_3835388()).restored(t)
	var res []any
	for _, n := range []string{"NONE", "none", "Bear", "bear", "Unknown", ""} {
		obj.set32(0, 0xEE)
		res = append(res, ctest_nox_xxx_mapGenGetObjID_527940(newCstr(t, n).ptr(0)), obj.u32(0))
	}

	head := cvar(ctestvar_nox_monsterBin_head_2386924()).restored(t)
	for _, list := range [][]string{nil, {"Wolf"}, {"Bear", "Wolf"}, {"Wolf", "Unknown", "Bear"}, {"Unknown"}} {
		head.set32(0, 0)
		var defs []cmem
		for i := len(list) - 1; i >= 0; i-- {
			d := newOwned(248)
			copy(d, list[i])
			d.set32(240, 0xEE)
			d.set32(244, head.u32(0))
			head.setPtr(0, d)
			defs = append([]cmem{d}, defs...)
		}
		r := ctest_nox_xxx_monsterList_517520()
		res = append(res, r, head.u32(0) == 0)
		if r != 0 {
			for _, d := range defs {
				res = append(res, d.u32(240))
			}
			for head.u32(0) != 0 {
				p := unsafe.Pointer(uintptr(head.u32(0)))
				head.set32(0, cmemAt(p, 248).u32(244))
				ctestFree(p)
			}
		}
	}

	plant := cvar(ctestvar_dword_5d4594_1321208()).restored(t)
	slots := cmemmap(0x5D4594, 1321052, 32*4+8).restored(t)
	for seed := uint64(0); seed < 60; seed++ {
		r := newTestRand(seed)
		plant.set32(0, []uint32{0, 0, 2, 3}[r.IntN(4)])
		for i := range slots {
			slots[i] = 0
		}
		for i := 0; i < 4; i++ {
			if r.IntN(2) == 0 {
				slots.set32(32*i+8, 1)
			}
			slots.set32(32*i+4, uint32(r.IntN(4)))
			slots.set32(32*i+24, uint32(i))
		}
		res = append(res, ctest_sub_4C2E00(), plant.u32(0))
		ref := func(p unsafe.Pointer) uint32 { return testMems{slots}.ref(uint32(uintptr(p))) }
		p := ctest_sub_4C2D60()
		res = append(res, ref(p))
		if p != nil {
			if r.IntN(2) == 0 {
				plant.set32(0, 0)
			}
			res = append(res, ctest_sub_4C2DD0((*summonSlotRec)(p)), plant.u32(0), ref(ctest_sub_4C2D90((*summonSlotRec)(p))))
		}
	}

	clouds := cmemmap(0x5D4594, 2489468, 8).restored(t)
	danger := cvar(ctestvar_dword_5d4594_2489460()).restored(t)
	for seed := uint64(0); seed < 60; seed++ {
		r := newTestRand(seed)
		if r.IntN(3) == 0 {
			clouds.set32(0, 0)
		}
		a1, a2 := newObject(t), newObject(t)
		a1.set32(8, []uint32{0, 0x2000, 0x10000, 0x12000}[r.IntN(4)])
		a1.set16(4, uint16(1+r.IntN(5)))
		a2.set32(12, []uint32{0, 0x200, 0x400, 0x600}[r.IntN(4)])
		danger.set32(0, 7)
		res = append(res, ctest_nox_xxx_unitIsDangerous_547120((*nox_object_t)(a1.ptr(0)), (*nox_object_t)(a2.ptr(0))), danger.u32(0), clouds.u32(0), clouds.u32(4))
	}
	require.Equal(t, "61aa67290e2ac38d1fcb29661fccd10f485447e9", hashResults(res...))
}

func TestQuestMapFile(t *testing.T) {
	s := newTestServer(t)
	maps := cmemmap(0x5D4594, 1525104, 32*130).restored(t)
	cnt := cvar(ctestvar_dword_5d4594_1548476()).restored(t)
	level := cvar(ctestvar_dword_5d4594_1548480()).restored(t)
	last := cmemmap(0x587000, 191880, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		for i := range maps {
			maps[i] = uint8(r.Uint32())
		}
		n := []int{0, 1, 2, 3, 5, 8, -1}[r.IntN(7)]
		cnt.set32(0, uint32(n))
		level.set32(0, uint32(r.IntN(12)))
		last.set32(0, uint32(r.IntN(max(n, 0)+1)))
		for i := 0; i < n; i++ {
			e := maps[28+32*i:]
			e.set32(0, uint32(r.IntN(3)))
			e.set32(24, uint32(r.IntN(3)))
			e.set32(28, uint32(r.IntN(10)))
		}
		p := ctest_nox_xxx_getQuestMapFile_4D0F60()
		res = append(res, testMems{maps}.ref(uint32(uintptr(p))))
	}
	require.Equal(t, "4896d4d6c4764cf580b951981d7f8a3c570ae63e", hashResults(res...))
}
