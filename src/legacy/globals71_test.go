package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that find the items of shops, find the objects of script ids, set the
// pending owners, and delete the objects of maps (but the ones of players). The expected values
// are those of the original C code.

func TestShopsScriptsOwnersDeletes(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(func() {
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.MissileList = nil
	})
	t.Cleanup(s.Players.ResetAll)
	pending := cvar(ctestvar_nox_alloc_pendingOwn_2386916()).restored(t)
	pendingList := cvar(ctestvar_dword_5d4594_2386920()).restored(t)
	vals := []cmem{cmemmap(0x5D4594, 1565596, 4).restored(t), cmemmap(0x5D4594, 1565592, 4).restored(t)}
	names := []string{"Wolf", "Moonglow", "Pixie", "Sword"}
	var strs testMems
	for _, n := range append(names, "Unknown", "") {
		strs = append(strs, newCstr(t, n))
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		s.SetTickRate(uint32([]int{1, 30}[r.IntN(2)]))
		// (Of two types at least, of the names of the shops.)
		setTestTypes(t, s, names[:2+r.IntN(len(names)-1)]...)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 2048, 0x2000, r.Uint32()}[r.IntN(4)]))
		testDeleted = testDeleted[:0]
		for _, m := range vals {
			m.set32(0, []uint32{0, 0, 2, r.Uint32()}[r.IntN(4)])
		}
		// Objects (of types, classes, flags, script ids, and holders, owners and inventories), of
		// the lists of the server.
		obj := func() cmem {
			o := newObject(t)
			o.set16(4, uint16(r.IntN(len(names)+1)))
			o.set32(8, []uint32{0, 1, 2, 4, 0x400, r.Uint32() &^ 6}[r.IntN(6)])
			o.set32(12, []uint32{0, 0x100, r.Uint32()}[r.IntN(3)])
			o.set32(16, []uint32{0, 0x20, r.Uint32()}[r.IntN(3)])
			o.set32(44, uint32(r.IntN(6)))
			return o
		}
		lists := make([]testMems, 3)
		var all testMems
		for k := range lists {
			for i, n := 0, r.IntN(4); i < n; i++ {
				o := obj()
				lists[k] = append(lists[k], o)
				all = append(all, o)
			}
		}
		// (Inventories of the objects of the server, of the nexts at 496.)
		for _, o := range lists[0] {
			var inv testMems
			for i, n := 0, r.IntN(3); i < n; i++ {
				it := obj()
				inv = append(inv, it)
				all = append(all, it)
			}
			for i := 0; i+1 < len(inv); i++ {
				inv[i].setPtr(496, inv[i+1])
			}
			if len(inv) > 0 {
				o.setPtr(504, inv[0])
			}
		}
		// (Holders at 492, and owners at 508, of players or not.)
		var others testMems
		for _, o := range all {
			if r.IntN(3) == 0 {
				h := obj()
				h.set32(8, []uint32{0, 1, 4}[r.IntN(3)])
				o.setPtr(492, h)
				others = append(others, h)
			}
			if r.IntN(3) == 0 {
				w := obj()
				w.set32(8, []uint32{0, 1, 4}[r.IntN(3)])
				o.setPtr(508, w)
				others = append(others, w)
			}
		}
		everything := append(append(testMems{}, all...), others...)
		heads := make([]*server.Object, 3)
		for k, l := range lists {
			h, _ := linkList(l, ctestObjectNext, -1)
			heads[k] = (*server.Object)(unsafe.Pointer(uintptr(h)))
		}
		s.Objs.List, s.Objs.Pending, s.Objs.MissileList = heads[0], heads[1], heads[2]
		var ret any
		switch r.IntN(5) {
		case 0, 1:
			// A shop (of a player, at 8 or 12, and of items of 28 bytes, at 692), and an item.
			ts := newCmem(t, 64)
			p1, p2 := newObject(t), newObject(t)
			p1.set32(8, []uint32{0, 1, 4, 0x400}[r.IntN(4)])
			p1.set32(4, r.Uint32())
			ts.setPtr(8, p1)
			ts.setPtr(12, p2)
			shop := newCmem(t, 4+28*4)
			n := r.IntN(5)
			shop[0] = uint8(n)
			it := obj()
			it.set32(8, []uint32{0, 0x1000, 0x100, 0x1100, r.Uint32()}[r.IntN(5)])
			it.set32(12, []uint32{0, 1, 4, 2}[r.IntN(4)])
			mods := newCmem(t, 16)
			for i := 0; i < 4; i++ {
				mods.set32(4*i, uint32(r.IntN(2)))
			}
			it.setPtr(692, mods)
			data := newCmem(t, 4)
			data[0] = uint8(r.IntN(3))
			if it.u32(12)&5 != 0 {
				it.setPtr(736, data)
			} else {
				it.setPtr(736, strs[r.IntN(len(strs))])
			}
			for i := 0; i < 4; i++ {
				e := shop[4+28*i:]
				cmem(e).set32(0, uint32(it.u16(4))+uint32([]int{0, 0, 1}[r.IntN(3)]))
				// (Of types, of names of the C code to compare.)
				cmem(e).set32(8, uint32(1+r.IntN(2)))
				for k := 0; k < 4; k++ {
					cmem(e).set32(12+4*k, uint32(r.IntN(2)))
				}
			}
			// (The second player of another shop, of none.)
			other := newCmem(t, 4)
			p1.setPtr(692, shop)
			p2.setPtr(692, other)
			if r.IntN(2) == 0 {
				p1.setPtr(692, other)
				p2.setPtr(692, shop)
			}
			if r.IntN(2) == 0 {
				var a1 int32
				if r.IntN(8) != 0 {
					a1 = it.addr(0)
				}
				ret = ctest_nox_xxx_getSomeShopData_5103A0((*server.TradeSession)(ts.ptr(0)), (*server.Object)(intPtr(a1)))
			} else {
				var a1, a2 int32
				if r.IntN(8) != 0 {
					a1 = it.addr(0)
				}
				if r.IntN(8) != 0 {
					a2 = shop.addr(4 + 28*r.IntN(4))
				}
				ret = ctest_sub_5103F0((*server.Object)(intPtr(a1)), (*shopItemRec)(intPtr(a2)))
			}
		case 2:
			ret = exactRef(everything, uint32(uintptr(ctest_sub_4ECF10(int32(r.IntN(6))))))
		case 3:
			// Pending owners (of script ids of objects and owners), for the class to free.
			// (Of no units, and no owners: the Go code of the owners is of the server.)
			for _, o := range all {
				o.set32(8, o.u32(8)&^6)
				o.set32(508, 0)
			}
			h := newTestClass(t, 12, 8)
			pending.set32(0, uint32(uintptr(h)))
			items := classObjects(h, r.IntN(4), 12)
			for _, it := range items {
				it.set32(0, uint32(r.IntN(6)))
				it.set32(4, uint32(r.IntN(6)))
			}
			h1, _ := linkList(items, 8, -1)
			pendingList.set32(0, h1)
			ctest_sub_516FC0()
			ret = []any{pendingList.u32(0), freeOrder(h, items)}
		default:
			// (Of random words around the holders and owners of the objects of the server.)
			for _, o := range lists[0] {
				o.set32(488, r.Uint32())
				o.set32(496, r.Uint32())
				o.set32(512, r.Uint32())
			}
			// (Of missiles of pixies of players, more often.)
			for _, o := range lists[2] {
				if r.IntN(2) == 0 {
					o.set32(8, 1)
					o.set16(4, 3)
					w := obj()
					w.set32(8, 4)
					o.setPtr(508, w)
					everything = append(everything, w)
				}
			}
			ctest_sub_4E5BF0(int32([]int{0, 1, 1, 2}[r.IntN(4)]))
		}
		var deleted []any
		for _, p := range testDeleted {
			deleted = append(deleted, exactRef(everything, uint32(uintptr(p))))
		}
		res = append(res, ret, deleted, vals[0].clone(), vals[1].clone())
		for _, o := range all {
			res = append(res, exactRef(everything, o.u32(508)), exactRef(everything, o.u32(512)), exactRef(everything, o.u32(516)))
		}
	}
	require.Equal(t, "53359dd215a2c2f704753bb5d605aeb83583ef88", hashResults(res...))
}
