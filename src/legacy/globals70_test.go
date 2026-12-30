package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that remove the entries of journals (by names, or flags), free the
// teams of players, count the players (playing, or not ready), unset the spells and abilities of
// players, and report the targets of traps. The expected values are those of the original C code.

func TestJournalsTeamsCounts(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	net := newTestNet(t)
	render := noxflags.HasEngine(noxflags.EngineNoRendering)
	t.Cleanup(func() {
		if render {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
		}
	})
	teams := cmemmap(0x5D4594, 599460, 12).restored(t)
	words := []string{"", "a", "quest", "Quest", "a longer entry of a journal"}
	var strs testMems
	for _, w := range words {
		strs = append(strs, newCstr(t, w))
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		// (Of room for the messages.)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
		if r.IntN(2) == 0 {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
		}
		// Players (of ids), of units or not, and of values at 4792 and 312 (of the data).
		s.Players.ResetAll()
		var pis []cmem
		for i, n := 0, r.IntN(10); i < n; i++ {
			// (Active, for the next new player to be another.)
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			pi.set32(2092, 1)
			pi.set8(2064, []uint8{uint8(i), uint8(i), 31}[r.IntN(3)])
			pi.set32(4792, []uint32{0, 1, 1, 1}[r.IntN(4)])
			// (And the byte before it.)
			pi.set8(4791, uint8(r.Uint32()))
			pi.set32(2056, 0)
			if r.IntN(4) != 0 {
				unit := newObject(t)
				unit.set32(8, 4)
				ud := newCmem(t, 600)
				ud.setPtr(276, pi)
				ud.set32(312, []uint32{0, 1}[r.IntN(2)])
				// (And the byte before it.)
				ud.set8(311, uint8(r.Uint32()))
				unit.setPtr(748, ud)
				pi.setPtr(2056, unit)
			}
			pis = append(pis, pi)
		}
		for _, pi := range pis {
			pi.set32(2092, []uint32{0, 1, 1}[r.IntN(3)])
		}
		var ret any
		switch r.IntN(6) {
		case 0, 1:
			// A journal (at 3644) of entries (of names, flags at 72, and nexts at 64 and
			// previous at 68), for the C code to free.
			pi := newCmem(t, 3700)
			var ents testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				e := newOwned(76)
				w := words[r.IntN(len(words))]
				copy(e, w)
				e.set16(72, uint16([]int{0, 1, 2, 3, r.IntN(0x10000)}[r.IntN(5)]))
				ents = append(ents, e)
			}
			for i, e := range ents {
				if i+1 < len(ents) {
					e.setPtr(64, ents[i+1])
				}
				if i > 0 {
					e.setPtr(68, ents[i-1])
				}
			}
			if len(ents) > 0 {
				pi.setPtr(3644, ents[0])
			}
			var freed []bool
			if r.IntN(2) == 0 {
				ret = ctest_nox_xxx_journalEntryRemove_427590((*nox_playerInfo)(pi.ptr(0)), strs[r.IntN(len(strs))].ptr(0))
			} else {
				unit := newObject(t)
				ud := newCmem(t, 300)
				ud.setPtr(276, pi)
				unit.setPtr(748, ud)
				ret = ctest_sub_4277B0((*nox_object_t)(unit.ptr(0)), uint16(r.IntN(4)))
			}
			// (The entries left, from the first, and their previous; the C code frees the others.)
			var left []any
			for p, k := pi.u32(3644), 0; p != 0 && k < 8; k++ {
				e := cmemAt(unsafe.Pointer(uintptr(p)), 76)
				left = append(left, exactRef(ents, p), exactRef(ents, e.u32(68)))
				p = e.u32(64)
			}
			for _, e := range ents {
				in := false
				for _, p := range left {
					if ref, ok := p.([]int); ok && ents[ref[0]].addr(0) == e.addr(0) {
						in = true
					}
				}
				freed = append(freed, !in)
				if in {
					ctestFree(e.ptr(0))
				}
			}
			ret = []any{ret, left, freed}
		case 2:
			// Teams (of the list at 599460) of members, for the C code to free.
			list := func(head cmem, items testMems) {
				head.setPtr(0, head)
				head.setPtr(4, head)
				head.setPtr(8, head)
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
			}
			var ts testMems
			for i, n := 0, r.IntN(3); i < n; i++ {
				tm := newOwned(52)
				var ms testMems
				for k, m := 0, r.IntN(3); k < m; k++ {
					ms = append(ms, newOwned(16))
				}
				list(cmemAt(tm.ptr(40), 12), ms)
				ts = append(ts, tm)
			}
			list(teams, ts)
			ctest_sub_4259F0()
			ret = []any{exactRef(testMems{teams}, teams.u32(0)), exactRef(testMems{teams}, teams.u32(4))}
			copy(teams, make([]byte, 12))
		case 3:
			// (Of all the players active and ready, of their indices, more often: the players
			// next are of the indices.)
			if r.IntN(2) == 0 {
				for i, pi := range pis {
					pi.set32(2092, 1)
					pi.set32(4792, []uint32{1, 1, 1, 0}[r.IntN(4)])
					pi.set8(2064, uint8(i))
				}
			}
			if r.IntN(2) == 0 {
				ret = ctest_sub_4E4100()
			} else {
				ret = ctest_sub_4E9010()
			}
		case 4:
			// (Of a player of an id, or not, and of its spells at 2324 and abilities at 2972.)
			id := 100 + r.IntN(11)
			a3 := []uint32{0, 1, 2, 0x10, r.Uint32()}[r.IntN(5)]
			a1 := int8([]int{84, 85, 0}[r.IntN(3)])
			for _, pi := range pis {
				pi.set32(0, r.Uint32())
				pi.set32(4, r.Uint32())
				// (Of the 27 weapons and 26 armors, of 24 bytes: of a3, or not.)
				vs := []uint32{0, 1, 2, 0x10, a3}
				if r.IntN(2) == 0 {
					vs = []uint32{a3 + 1, a3 + 2}
				}
				for k := 0; k < 27+26+1; k++ {
					pi.set32(2324+24*k, vs[r.IntN(len(vs))])
				}
				// (Or of a3 only at the last weapon or armor, or the ones past them.)
				if r.IntN(2) == 0 {
					for k := 0; k < 27+26+1; k++ {
						pi.set32(2324+24*k, a3+1)
					}
					last := []int{51, 52, 53}
					if a1 == 84 {
						last = []int{25, 26, 27}
					}
					pi.set32(2324+24*last[r.IntN(3)], a3)
				}
			}
			p := ctest_sub_417B80(a1, int32(id), int32(a3))
			var vals []any
			for _, pi := range pis {
				vals = append(vals, pi.u32(0), pi.u32(4))
				for k := 0; k < 27+26+1; k++ {
					vals = append(vals, pi.u32(2324+24*k))
				}
				if p == pi.ptr(0) {
					vals = append(vals, "ret")
				}
			}
			ret = []any{p == nil, vals}
		default:
			// A trap (of an owner at 16, of a player or not, and a target at 48, a unit or not, of a
			// net code and extent, and random bytes around its class and type).
			tr := newCmem(t, 64)
			ind := -1
			if len(pis) > 0 && r.IntN(4) != 0 {
				o := newObject(t)
				o.set32(8, []uint32{0, 1, 4, 5}[r.IntN(4)])
				ud := newCmem(t, 300)
				pi := pis[r.IntN(len(pis))]
				ud.setPtr(276, pi)
				o.setPtr(748, ud)
				tr.setPtr(16, o)
				ind = int(pi[2064])
			}
			var tg cmem
			if r.IntN(4) != 0 {
				tg = newObject(t)
				tg.set32(4, r.Uint32())
				tg.set32(8, []uint32{0, 1, 2, 3, 4, 5, 0x400}[r.IntN(7)])
				tg.set32(20, r.Uint32())
				tg.set32(36, uint32(r.IntN(0x8000)))
				tg.set32(40, uint32(r.IntN(0x100)))
				tr.setPtr(48, tg)
			}
			// (A mark of the minimap of the player of the owner, of the target, of flags.)
			var mark cmem
			var markFree func()
			var pl cmem
			if ind >= 0 && tg != nil && r.IntN(2) == 0 {
				pl = cmemAt(s.Players.ByIndRaw(ntype.PlayerInd(ind)).C(), 4800)
				b, free := alloc.Make([]byte{}, 16)
				mark, markFree = cmem(b), free
				mark.set32(0, []uint32{1, 2, 3}[r.IntN(3)])
				mark.setPtr(4, tg)
				mark.setPtr(8, mark)
				mark.setPtr(12, mark)
				pl.setPtr(4580, mark)
			}
			v := ctest_sub_530270((*server.DurSpell)(intPtr(tr.addr(0))))
			ret = []any{v == 0}
			if tg != nil {
				ret = append(ret.([]any), tg.u32(20))
			}
			// (The mark, freed by the Go code, or its flags.)
			if mark != nil {
				if pl.u32(4580) == 0 {
					ret = append(ret.([]any), "freed")
				} else {
					ret = append(ret.([]any), mark.u32(0))
					pl.set32(4580, 0)
					markFree()
				}
			}
		}
		res = append(res, ret, net.sent(), net.seqs.clone())
	}
	require.Equal(t, "7b2f4a9cad0ab78ee29f149ef1152b3bb2e51a33", hashResults(res...))
}
