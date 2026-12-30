package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of tables of names (of actions, kinds of maps, damages and modes of
// games), and of objects (their owners and slaves, ids of extents, flags of players, and enemies
// of players). The expected values are those of the original C code.

// exactRef is the index of the block of the address v (of its start), or v: random values can be
// in the blocks.
func exactRef(ms testMems, v uint32) any {
	for i, m := range ms {
		if v == uint32(m.addr(0)) {
			return []int{i}
		}
	}
	return v
}

func TestNamesObjects(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Polyp")
	t.Cleanup(func() { s.Objs.List = nil })
	// Tables of names (of 72 actions, of 6 kinds of maps, of 18 damages, of 7 modes): not loaded
	// for the tests.
	actions := cmemmap(0x587000, 261768, 4*72).restored(t)
	kinds := cmemmap(0x587000, 191832, 8*6).restored(t)
	damages := cmemmap(0x587000, 200728, 4*18).restored(t)
	// (And the entry past the modes.)
	modes := cmemmap(0x587000, 312208, 8*8).restored(t)
	extent := cmemmap(0x5D4594, 2487944, 4).restored(t)
	words := []string{"Idle", "Wait", "MOVE", "move", "Attack", "Fire", "x"}
	var strs testMems
	for _, w := range words {
		strs = append(strs, newCstr(t, w))
	}
	name := func(r interface{ IntN(int) int }) cmem { return strs[r.IntN(len(strs))] }
	// (A name of none of the tables.)
	unknown := newCstr(t, "Unknown")
	special := newCstr(t, "Special")
	lookup := func(r interface{ IntN(int) int }) cmem {
		switch r.IntN(4) {
		case 0:
			return unknown
		case 1:
			return special
		}
		return name(r)
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		setGameFlags(t, []noxflags.GameFlag{0, 1, 4096}[r.IntN(3)])
		for i := 0; i < 72; i++ {
			actions.setPtr(4*i, name(r))
		}
		// (A name of one of the actions only, of an index of the ends of the tables.)
		actions.setPtr(4*[]int{0, 37, 38, 39, 70, 71, r.IntN(72)}[r.IntN(7)], special)
		for i := 0; i < 6; i++ {
			kinds.setPtr(8*i, name(r))
			kinds.set32(8*i+4, r.Uint32())
		}
		for i := 0; i < 18; i++ {
			damages.setPtr(4*i, name(r))
		}
		for i := 0; i < 8; i++ {
			modes.setPtr(8*i, name(r))
			modes.set32(8*i+4, []uint32{0x10, 0x11, 0x20, 0x400, 0x1000, r.Uint32()}[r.IntN(6)])
		}
		extent.set32(0, r.Uint32())
		// Objects of the server, of extents and flags.
		obj := func() cmem {
			o := newObject(t)
			o.set16(4, uint16(r.IntN(3)))
			o.set32(8, []uint32{0, 2, 4, 0x400, 0x20400006, r.Uint32() &^ 4}[r.IntN(6)])
			o.set32(16, []uint32{0, 0x20, 0x8000, r.Uint32()}[r.IntN(4)])
			o.set32(36, uint32(r.IntN(4)))
			o.set32(40, uint32(r.IntN(4)))
			o.set32(136, r.Uint32())
			o.set32(148, r.Uint32())
			o.set32(152, r.Uint32())
			o.set8(52, uint8(r.IntN(3)))
			o.setPtr(748, newCmem(t, 2200))
			return o
		}
		var objs testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			objs = append(objs, obj())
		}
		h, _ := linkList(objs, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		a, b := obj(), obj()
		all := append(testMems{a, b}, objs...)
		var ret any
		switch r.IntN(13) {
		case 0:
			ret = ctest_nox_xxx_actionNByNameMB_5345F0(lookup(r).ptr(0))
		case 1:
			ret = ctest_nox_xxx_actionByName_534670(lookup(r).ptr(0))
		case 2:
			ret = ctest_sub_4D0C80(lookup(r).ptr(0))
		case 3:
			ret = ctest_nox_xxx_parseDamageTypeByName_4E0A00(lookup(r).ptr(0))
		case 4:
			ret = strs.ref(uint32(uintptr(ctest_sub_57A1B0(int16([]uint32{0x10, 0x11, 0x20, 0x400, 0x1000, 0x17F0, r.Uint32()}[r.IntN(7)])))))
		case 5:
			ret = ctest_sub_57AE30(lookup(r).ptr(0))
		case 6:
			// (Data of a monster, of an id at 1200.)
			ud := newCmem(t, 1204)
			ud.set32(1200, []uint32{a.u32(36), r.Uint32()}[r.IntN(2)])
			ret = all.ref(uint32(ctest_sub_532040(a.addr(0), (*server.MonsterUpdateData)(intPtr(ud.addr(0))))))
		case 7:
			// (Of no units: the Go code marks the updates of units, of the server of objects.)
			for _, o := range all {
				o.set32(8, o.u32(8)&^6)
			}
			// (An owner of a player, or not: the owners are not marked.)
			b.set32(8, []uint32{0, 1, 4, 0x404}[r.IntN(4)])
			// (Of other words around the owner: of the fillers, of no Go memory, as the Go code
			// stores over them, of write barriers that see their old values.)
			a.set32(504, uint32(ctestFillers[r.IntN(2)]))
			a.set32(512, uint32(ctestFillers[r.IntN(2)]))
			// (An owner of a, or not.)
			if r.IntN(3) == 0 {
				s.ObjSetOwner((*server.Object)(b.ptr(0)), (*server.Object)(a.ptr(0)))
			}
			var a2 int32
			if r.IntN(4) != 0 {
				a2 = b.addr(0)
			}
			ctest_sub_4EA2C0(a.addr(0), a2)
		case 8:
			for _, o := range all {
				o.set32(8, o.u32(8)&^6)
			}
			// Slaves of a, and an owner of a, or not.
			for i, n := 0, r.IntN(3); i < n && i < len(objs); i++ {
				s.ObjSetOwner((*server.Object)(a.ptr(0)), (*server.Object)(objs[i].ptr(0)))
			}
			if r.IntN(2) == 0 {
				s.ObjSetOwner((*server.Object)(b.ptr(0)), (*server.Object)(a.ptr(0)))
			}
			p := a.ptr(0)
			if r.IntN(8) == 0 {
				p = nil
			}
			ctest_nox_xxx_unitTransferSlaves_4EC4B0((*nox_object_t)(p))
		case 9:
			ret = all.ref(uint32(ctest_nox_xxx_netGetUnitByExtent_4ED020(int32(r.IntN(4)))))
		case 10:
			ret = all.ref(uint32(ctest_sub_4DE4D0(int8(r.IntN(32)))))
		case 11:
			ud := cmemAt(unsafe.Pointer(uintptr(a.u32(748))), 2200)
			ud.set32(288, 0)
			if r.IntN(4) != 0 {
				// (A target of no player: the C code reads its player.)
				b.set32(8, []uint32{0, 2, 0x400}[r.IntN(3)])
				ud.setPtr(288, b)
			}
			var p int32
			if r.IntN(8) != 0 {
				p = a.addr(0)
			}
			ret = ctest_nox_xxx_playerAimsAtEnemy_4F9DC0(p)
		default:
			// A list (of players, at 1548492): of the head, and items of players.
			head := cmemmap(0x5D4594, 1548492, 12)
			old := head.clone()
			head.setPtr(0, head)
			head.setPtr(8, head)
			var items testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				pi := newCmem(t, 2100)
				pi[2064] = uint8(r.IntN(4))
				it := newCmem(t, 16)
				it.setPtr(12, pi)
				items = append(items, it)
			}
			// (Of the nexts at 0, and of the head at 8: the item that is its own is the head.)
			for i, it := range items {
				it.setPtr(0, head)
				if i+1 < len(items) {
					it.setPtr(0, items[i+1])
				}
				it.setPtr(8, head)
			}
			if len(items) > 0 {
				head.setPtr(0, items[0])
			}
			ret = ctest_sub_4D12A0(int32(r.IntN(5)))
			copy(head, old)
		}
		res = append(res, ret, extent.u32(0))
		for _, o := range all {
			res = append(res, o.u32(136), o.u32(148), o.u32(152))
			for _, off := range []int{508, 512, 516} {
				res = append(res, exactRef(all, o.u32(off)))
			}
		}
	}
	require.Equal(t, "d602d9c766d456f07eb607af76a12bfe10d72bf7", hashResults(res...))
}
