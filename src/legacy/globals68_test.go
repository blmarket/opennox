package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that delete the glyphs of traps, get the directions of confused
// players, find the objects tracked by players, check the moves and subtract the stamina of
// players, remove the users (allowed and banned) of lists, and follow the players by cameras. The
// expected values are those of the original C code.

func TestStaminaMovesUsers(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	net := newTestNet(t)
	var follows [][2]unsafe.Pointer
	oldFollow := Nox_xxx_playerCameraFollow_4E6060
	Nox_xxx_playerCameraFollow_4E6060 = func(a, b *server.Object) {
		follows = append(follows, [2]unsafe.Pointer{unsafe.Pointer(a), unsafe.Pointer(b)})
	}
	t.Cleanup(func() { Nox_xxx_playerCameraFollow_4E6060 = oldFollow })
	// (The lists of the allowed and banned users.)
	lists := []cmem{cmemmap(0x5D4594, 371364, 12).restored(t), cmemmap(0x5D4594, 371500, 12).restored(t)}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		s.SetFrame(r.Uint32())
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 4096, r.Uint32()}[r.IntN(3)]))
		testDeleted = testDeleted[:0]
		follows = follows[:0]
		s.Players.ResetAll()
		// An object, of a player (of its data at 748, and info) or a monster, or not, and of buffs.
		o := newObject(t)
		o.set32(8, []uint32{0, 2, 4, 6, r.Uint32()}[r.IntN(5)])
		o.set32(16, []uint32{0, 0x20, r.Uint32()}[r.IntN(3)])
		o.set32(36, r.Uint32())
		// (Of directions of 0 to 255, and others: of all the sums, of -1 and 256.)
		o.set16(126, []uint16{uint16(r.IntN(256)), uint16(r.IntN(80)), uint16(r.Uint32())}[r.IntN(3)])
		o.set32(340, []uint32{0, 1 << 3, 1 << 5, 1 << 25, r.Uint32()}[r.IntN(5)])
		for i := 408; i < 440; i++ {
			o[i] = uint8(r.IntN(4))
		}
		ud := newCmem(t, 1200)
		for i := range ud {
			ud[i] = uint8(r.Uint32())
		}
		pi := cmemAt(s.Players.NewRaw(100).C(), 4800)
		pi.set8(2064, uint8([]int{0, 1, 31}[r.IntN(3)]))
		ud.setPtr(276, pi)
		ud.set8(88, uint8([]int{0, 1, 2}[r.IntN(3)]))
		ud.set32(104, 0)
		var w, wd cmem
		if r.IntN(2) == 0 {
			w = newObject(t)
			w.set32(8, []uint32{0, 0x1000000, r.Uint32()}[r.IntN(3)])
			w.set32(12, []uint32{0, 1, 8, 0x200000, 0x200008, r.Uint32()}[r.IntN(6)])
			wd = newCmem(t, 100)
			wd.set32(96, r.Uint32())
			w.setPtr(736, wd)
			ud.setPtr(104, w)
		}
		ud.set32(280, []uint32{0, 1}[r.IntN(2)])
		o.setPtr(748, ud)
		var ret any
		switch r.IntN(8) {
		case 0:
			// (A trap of a glyph at 76, or not, and of an owner at 16, of random words around.)
			tr := newCmem(t, 84)
			for i := range tr {
				tr[i] = uint8(r.Uint32())
			}
			tr.set32(16, 0)
			tr.set32(76, 0)
			g := newObject(t)
			if r.IntN(2) == 0 {
				tr.setPtr(76, g)
			}
			if r.IntN(4) != 0 {
				tr.setPtr(16, o)
			}
			all := testMems{o, g, ud}
			if w != nil {
				all = append(all, w, wd)
			}
			v := ctest_sub_52F1D0(tr.addr(0))
			var deleted []any
			for _, p := range testDeleted {
				deleted = append(deleted, exactRef(all, uint32(uintptr(p))))
			}
			ret = []any{exactRef(all, uint32(v)), deleted}
			if wd != nil {
				res = append(res, wd.u32(96))
			}
		case 1:
			// (Of the directions of all the sums, of -60 to 60 of sways.)
			var dirs []int32
			for v := -64; v < 320; v++ {
				o.set16(126, uint16(v))
				dirs = append(dirs, ctest_nox_xxx_playerConfusedGetDirection_4F7A40((*nox_object_t)(o.ptr(0))))
			}
			ret = dirs
		case 2:
			// The tracked objects (of a list of items, of objects at 4 and nexts at 8, ending in
			// the first or none) of a player.
			ind := []int{-1, 0, 1, 31, 32}[r.IntN(5)]
			var items testMems
			if ind >= 0 && ind < 32 {
				p := cmemAt(s.Players.ByIndRaw(ntype.PlayerInd(ind)).C(), 4800)
				for i, n := 0, r.IntN(4); i < n; i++ {
					items = append(items, newCmem(t, 12))
				}
				end := uint32([]int{0, 1}[r.IntN(2)])
				p.set32(4580, 0)
				for i, it := range items {
					it.set32(4, r.Uint32())
					if r.IntN(2) == 0 {
						it.setPtr(4, o)
					}
					if i+1 < len(items) {
						it.setPtr(8, items[i+1])
					} else if end == 1 {
						it.setPtr(8, items[0])
					} else {
						it.set32(8, 0)
					}
				}
				if len(items) > 0 {
					p.setPtr(4580, items[0])
				}
			}
			var a2 unsafe.Pointer
			if r.IntN(8) != 0 {
				a2 = o.ptr(0)
			}
			ret = ctest_nox_xxx_playerMapTracksObj_4173D0(int32(ind), (*nox_object_t)(a2))
		case 3:
			// (Of a weapon, of the flags 0x1000000 and 8, more often.)
			if r.IntN(2) == 0 {
				ud.set8(88, 1)
			}
			if w := ud.u32(104); w != 0 && r.IntN(2) == 0 {
				cmemAt(unsafe.Pointer(uintptr(w)), 16).set32(8, 0x1000000)
			}
			ret = ctest_nox_xxx_playerCanMove_4F9BC0((*nox_object_t)(o.ptr(0)))
		case 4:
			ud.set8(91, uint8(r.IntN(8)))
			ud.set8(1128, uint8(r.IntN(8)))
			ret = ctest_nox_xxx_playerSubStamina_4F7D30((*nox_object_t)(o.ptr(0)), int32(r.IntN(8)))
		case 5, 6:
			// A list of users (of the head, and items for the C code to free).
			head := lists[r.IntN(2)]
			head.setPtr(0, head)
			head.setPtr(4, head)
			head.setPtr(8, head)
			var items testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				items = append(items, newOwned(16))
			}
			for i, it := range items {
				it.setPtr(0, head)
				if i+1 < len(items) {
					it.setPtr(0, items[i+1])
				}
				it.setPtr(4, head)
				if i > 0 {
					it.setPtr(4, items[i-1])
				}
				it.setPtr(8, head)
			}
			if len(items) > 0 {
				head.setPtr(0, items[0])
				head.setPtr(4, items[len(items)-1])
			}
			k := int32(r.IntN(5))
			if head.addr(0) == lists[0].addr(0) {
				ret = ctest_sub_416860(k) == 0
			} else {
				ctest_sub_416820(k)
			}
			// (The items left in the list, and the ones freed.)
			all := append(testMems{head}, items...)
			var order []any
			for p, n := head.u32(0), 0; p != uint32(head.addr(0)) && n < 8; n++ {
				order = append(order, all.ref(p))
				p = cmemAt(unsafe.Pointer(uintptr(p)), 16).u32(0)
			}
			res = append(res, order, all.ref(head.u32(4)))
			// (Of the items left: the C code frees the one removed.)
			for _, it := range items {
				for _, p := range order {
					if p == all.ref(uint32(it.addr(0))) {
						ctestFree(it.ptr(0))
					}
				}
			}
			copy(head, make([]byte, 12))
		default:
			// An object, of an owner at 520 (of a chain of owners at 508, to a player or not).
			// (Of random words around the owner.)
			a := newObject(t)
			a.set32(516, r.Uint32())
			a.set32(524, r.Uint32())
			var chain testMems
			for i, n := 0, r.IntN(3); i < n; i++ {
				c := newObject(t)
				c.set32(8, []uint32{0, 1, 2, 4}[r.IntN(4)])
				c.set32(16, []uint32{0, 1, 0x20}[r.IntN(3)])
				cd := newCmem(t, 300)
				cpi := newCmem(t, 3700)
				cpi.set32(3680, []uint32{0, 1}[r.IntN(2)])
				cd.setPtr(276, cpi)
				c.setPtr(748, cd)
				chain = append(chain, c)
			}
			for i := 0; i+1 < len(chain); i++ {
				chain[i].setPtr(508, chain[i+1])
			}
			if len(chain) > 0 {
				a.setPtr(520, chain[0])
			}
			var p unsafe.Pointer
			if r.IntN(8) != 0 {
				p = a.ptr(0)
			}
			ret = ctest_sub_4F9E10((*nox_object_t)(p))
			all := append(testMems{a}, chain...)
			for _, f := range follows {
				res = append(res, exactRef(all, uint32(uintptr(f[0]))), exactRef(all, uint32(uintptr(f[1]))))
			}
		}
		// (The data, but its pointers at 104 and 276.)
		res = append(res, ret, ud.clone()[:104], ud.clone()[108:276], ud.clone()[280:], net.sent(), net.seqs.clone())
	}
	require.Equal(t, "48584463cd4859acaf2f65bf35183d18c020ecb7", hashResults(res...))
}
