package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that send the stages of quests to players, remove players of the list
// at 1548492, remove the crowns of the map (and their respawns), and report the destroyed objects
// to the players. The expected values are those of the original C code.

func TestQuestStagesCrowns(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Crown")
	t.Cleanup(func() { s.Objs.List = nil })
	t.Cleanup(s.Players.ResetAll)
	net := newTestNet(t)
	crown := cmemmap(0x5D4594, 1523076, 4).restored(t)
	vals := cmemmap(0x5D4594, 2388656, 4).restored(t)
	stage := cmemmap(0x587000, 202028, 4).restored(t)
	names := cmemmap(0x973F18, 3806, 64).restored(t)
	head := cmemmap(0x5D4594, 1548492, 12).restored(t)
	respawns := cvar(ctestvar_nox_alloc_respawn_1568020()).restored(t)
	respawnList := cvar(ctestvar_dword_5d4594_1568024()).restored(t)
	words := []string{"", "a", "quest", "a quest of 31 characters, ....."}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		// (Of room for the messages: the C code kicks players for more, using a freed message.)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		crown.set32(0, []uint32{0, 0, 1, 2}[r.IntN(4)])
		vals.set32(0, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
		stage.set32(0, r.Uint32())
		for i := range names {
			names[i] = uint8(r.Uint32())
		}
		// (Names of quests, at 3806 and 3838: of 31 bytes at most.)
		for _, off := range []int{0, 32} {
			w := words[r.IntN(len(words))]
			copy(names[off:], w)
			names[off+len(w)] = 0
		}
		// Players, active or not.
		s.Players.ResetAll()
		for i, n := 0, r.IntN(4); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			pi.set32(2092, []uint32{0, 1, 1}[r.IntN(3)])
			pi.set32(2056, 0)
		}
		// Objects of the server (crowns, or not).
		var objs testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			o := newObject(t)
			o.set16(4, uint16(r.IntN(3)))
			objs = append(objs, o)
		}
		h, _ := linkList(objs, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		var ret any
		switch r.IntN(5) {
		case 0:
			ret = ctest_nox_game_sendQuestStage_4D6960(int32(r.IntN(4)))
		case 1:
			ret = ctest_sub_4D6880(int32(r.IntN(4)), int32(r.IntN(2)))
		case 2:
			// A list (of players, at 1548492): of the head, and items (for the C code to free).
			head.setPtr(0, head)
			head.setPtr(4, head)
			head.setPtr(8, head)
			var items testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				pi := newCmem(t, 2100)
				pi[2064] = uint8(r.IntN(4))
				it := newOwned(16)
				it.setPtr(12, pi)
				items = append(items, it)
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
			all := append(testMems{head}, items...)
			ret = all.ref(uint32(uintptr(ctest_sub_4D1250(int32(r.IntN(5))))))
			var order []any
			for p, k := head.u32(0), 0; p != uint32(head.addr(0)) && k < 8; k++ {
				order = append(order, all.ref(p))
				p = cmemAt(unsafe.Pointer(uintptr(p)), 16).u32(0)
			}
			res = append(res, order, all.ref(head.u32(4)))
		case 3:
			// Respawns (of the objects, or not), and the last of none: the C code reads the first
			// one, of a list that is not empty.
			hc := newTestClass(t, 60, 6)
			respawns.set32(0, uint32(uintptr(hc)))
			rs := classObjects(hc, 1+r.IntN(3), 60)
			for i, m := range rs {
				m.set32(4, 0)
				if i+1 < len(rs) && len(objs) > 0 && r.IntN(2) == 0 {
					m.setPtr(4, objs[r.IntN(len(objs))])
				}
			}
			h1, _ := linkList(rs, 52, 56)
			respawnList.set32(0, h1)
			testDeleted = testDeleted[:0]
			ctest_nox_xxx_mapFindCrown_4CFC30()
			var deleted []any
			for _, p := range testDeleted {
				deleted = append(deleted, objs.ref(uint32(uintptr(p))))
			}
			res = append(res, deleted, listOrder(respawnList.u32(0), rs, 52), freeOrder(hc, rs), crown.u32(0))
		default:
			o := newObject(t)
			o.set32(8, []uint32{0, 1, 2, 4, 6, 0x400}[r.IntN(6)])
			o.set32(20, r.Uint32())
			o.set32(36, r.Uint32())
			o.set32(148, []uint32{0, 1, 3, r.Uint32()}[r.IntN(4)])
			ctest_nox_xxx_netReportDestroyObject_5289D0(o.ptr(0))
		}
		res = append(res, ret, net.sent(), net.seqs.clone())
	}
	require.Equal(t, "a0cf29a83ea055847ab10658474b88e27a4f5a98", hashResults(res...))
}
