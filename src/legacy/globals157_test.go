package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the adds of the respawns, and the monsters of the save games of the
// host. The expected values are those of the original C code.

func TestRespawnsHostMonsters(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	t.Cleanup(func() { s.Objs.List = nil })
	t.Cleanup(s.Players.ResetAll)
	setTestTypes(t, s, "Sword", "Quiver", "FanChakram", "Bow", "SaveGameLocation", "Wolf")
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipWeapon_4157C0()
	var types []uint16
	for _, n := range []string{"Sword", "Quiver", "FanChakram", "Bow", "SaveGameLocation", "Wolf"} {
		types = append(types, uint16(s.Types.IndByID(n)))
	}
	allow := cvar(ctestvar_nox_xxx_respawnAllow_587000_205200()).restored(t)
	respawns := cvar(ctestvar_nox_alloc_respawn_1568020()).restored(t)
	respawnList := cvar(ctestvar_dword_5d4594_1568024()).restored(t)
	saveLoc := cmemmap(0x5D4594, 1563124, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		testDeleted = nil
		var ret any
		if r.IntN(2) == 0 {
			// The class of the respawns (of 60 bytes, full or not), the list of them, and the
			// object (of its type at 4, class at 8, position at 56, direction at 124, modifiers at
			// 692, and data at 736).
			allow.set32(0, []uint32{0, 1, 1}[r.IntN(3)])
			h := newTestClass(t, 60, 4)
			if r.IntN(3) == 0 {
				// (A full class.)
				classObjects(h, 4, 60)
			}
			respawns.set32(0, uint32(uintptr(h)))
			old := newCmem(t, 60)
			respawnList.set32(0, 0)
			if r.IntN(2) == 0 {
				respawnList.setPtr(0, old)
			}
			obj, mods, data := newObject(t), newCmem(t, 20), newCmem(t, 4)
			obj.set16(4, types[r.IntN(len(types))])
			obj.set32(8, []uint32{0, 0x1000, 0x1000000, 0x2000000, 0x1001000, r.Uint32() & 0xFFFF}[r.IntN(6)])
			obj.set32(56, r.Uint32()&0xFFFF)
			obj.set32(60, r.Uint32()&0xFFFF)
			obj.set16(124, uint16(r.Uint32()))
			for i := range mods {
				mods[i] = uint8(r.Uint32())
			}
			data[0], data[1] = uint8(r.Uint32()), uint8(r.Uint32())
			obj.setPtr(692, mods)
			obj.setPtr(736, data)
			mems := testMems{obj, old, mods, data}
			// (Its result is the old head of the list, of a respawn added: the new head.)
			before := respawnList.u32(0)
			p := ctest_nox_xxx_respawnAdd_4EC5E0((*nox_object_t)(obj.ptr(0)))
			var rs any = "none"
			if head := respawnList.u32(0); head != before {
				mems = append(mems, cmemAt(unsafe.Pointer(uintptr(head)), 60))
				rs = mems.words()
			}
			ret = []any{mems.ref(uint32(uintptr(p))), mems.ref(respawnList.u32(0)), rs, mems.ref(old.u32(56))}
		} else {
			// The player of the index 31 (of its unit, or none, or not), and the objects of the
			// server (of their types at 4), of the slaves of the save game location (of their
			// classes at 8, flags at 1440 of their data, and flags at 12).
			s.Players.ResetAll()
			s.Players.ByIndRaw(31).Field4580 = nil
			n := []int{0, 32, 32}[r.IntN(3)]
			var pi cmem
			for i := 0; i < n; i++ {
				pi = cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			}
			var unit cmem
			if n == 32 {
				pi.set32(2056, 0)
				if r.IntN(4) != 0 {
					unit = newObject(t)
					setObjServer(t, unit, s)
					unit.set32(8, 4)
					pi.setPtr(2056, unit)
				}
			}
			saveLoc.set32(0, []uint32{0, uint32(types[4]), 1}[r.IntN(3)])
			var objs testMems
			var slaves testMems
			for i, k := 0, r.IntN(4); i < k; i++ {
				o := newObject(t)
				setObjServer(t, o, s)
				o.set16(4, types[[]int{0, 4, 4, 5}[r.IntN(4)]])
				o.set32(44, r.Uint32()&0xFFFF)
				objs = append(objs, o)
			}
			for _, o := range objs {
				for j, k := 0, r.IntN(3); j < k; j++ {
					sl, ud := newObject(t), newCmem(t, 1500)
					setObjServer(t, sl, s)
					sl.set32(8, []uint32{0, 2, 2, 4}[r.IntN(4)])
					sl.set32(12, []uint32{0, 0x80, r.Uint32() & 0xFFFF}[r.IntN(3)])
					sl.set32(36, r.Uint32()&0xFFFF)
					ud.set8(1440, []uint8{0, 0x80, uint8(r.Uint32())}[r.IntN(3)])
					sl.setPtr(748, ud)
					s.ObjSetOwner((*server.Object)(o.ptr(0)), (*server.Object)(sl.ptr(0)))
					slaves = append(slaves, sl)
				}
			}
			h, _ := linkList(objs, ctestObjectNext, -1)
			s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
			ctest_nox_xxx_monstersAllBelongToHost_4DB6A0()
			all := append(testMems{}, objs...)
			all = append(all, slaves...)
			if unit != nil {
				all = append(all, unit)
			}
			var owners []any
			for _, sl := range slaves {
				owners = append(owners, all.ref(sl.u32(508)), sl.u32(12))
			}
			var locs []any
			for _, o := range objs {
				locs = append(locs, o.u32(44))
			}
			var deleted []uint32
			for _, p := range testDeleted {
				deleted = append(deleted, all.ref(uint32(p)))
			}
			// (The marks of the minimap of the player of the index 31, of their flags.)
			var marks []any
			if m0 := s.Players.ByIndRaw(31).Field4580; m0 != nil {
				for m := m0; ; {
					marks = append(marks, all.ref(uint32(uintptr(unsafe.Pointer(m.Field4)))), m.Field0)
					if m = m.Field8; m == nil || m == m0 {
						break
					}
				}
			}
			s.Players.ByIndRaw(31).Field4580 = nil
			ret = []any{saveLoc.u32(0) == uint32(types[4]), owners, locs, deleted, marks}
		}
		res = append(res, ret, nl.take(), net.sent())
	}
	require.Equal(t, "a634887e7d1394a7481df27b1426aff05db5171a", hashResults(res...))
}
