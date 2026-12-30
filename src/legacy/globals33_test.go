package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the units of players (to count them, and open the doors of the
// quest), and of the items of shops. The expected values are those of the original C code.

func TestPlayerUnitsCount(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	since := cvar(ctestvar_dword_5d4594_1556136()).restored(t)
	t.Cleanup(s.Players.ResetAll)
	doors := s.Doors.Sub_4D72C0()
	t.Cleanup(func() { s.Doors.Sub_4D72B0(doors) })
	render := noxflags.HasEngine(noxflags.EngineNoRendering)
	t.Cleanup(func() {
		if render {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
		}
	})
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
		if r.IntN(2) == 0 {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
		}
		net.reset(t, r)
		s.SetFrame(r.Uint32())
		since.set32(0, []uint32{0, uint32(s.Frame()) - 9000, uint32(s.Frame()) - 8999, 1, r.Uint32()}[r.IntN(5)])
		s.Doors.Sub_4D72B0(r.IntN(2) == 0)
		// Players, of units (of the players) or none.
		s.Players.ResetAll()
		for i, n := 0, r.IntN(6); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			if r.IntN(4) == 0 {
				// (The index of the observer.)
				pi.set8(2064, 31)
			}
			pi.set32(4792, []uint32{0, 1, 1, 2}[r.IntN(4)])
			unit := newObject(t)
			unit.set32(8, []uint32{4, 4, 4, 0}[r.IntN(4)])
			ud := newCmem(t, 320)
			for i := range ud {
				ud[i] = uint8(r.Uint32())
			}
			ud.setPtr(276, pi)
			ud.set32(308, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			unit.setPtr(748, ud)
			if r.IntN(4) != 0 {
				pi.setPtr(2056, unit)
			}
		}
		var ret any
		if r.IntN(2) == 0 {
			ret = ctest_nox_xxx_player_4E3CE0()
		} else {
			ret = ctest_sub_4D71F0()
		}
		res = append(res, ret, since.u32(0), s.Doors.Sub_4D72C0(), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "021b12e2736a981f218aee4b3346da342ae5ef5f", hashResults(res...))
}

// startWords are the 32-bit words of the blocks, with the pointers to their starts as refs: random
// words can be in the blocks.
func startWords(s testMems) []uint32 {
	var res []uint32
	for _, m := range s {
		for off := 0; off+4 <= len(m); off += 4 {
			v := m.u32(off)
			for i, b := range s {
				if v == uint32(b.addr(0)) {
					v = 0xA0000000 | uint32(i)<<16
					break
				}
			}
			res = append(res, v)
		}
	}
	return res
}

// nonAddr flips the low bits of the words of m at the offs that are of the starts of the blocks of
// s, by chance: of no refs of them in startWords, for random words.
func nonAddr(s testMems, m cmem, offs ...int) {
	for _, off := range offs {
		for _, b := range s {
			if m.u32(off) == uint32(b.addr(0)) {
				m.set32(off, m.u32(off)^1)
			}
		}
	}
}

func TestShopItemRemove(t *testing.T) {
	s := newTestServer(t)
	setGameFlags(t, 0)
	net := newTestNet(t)
	cls := cvar(ctestvar_nox_alloc_tradeItems_2386496()).restored(t)
	var res []any
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		n := r.IntN(5)
		h := newTestClass(t, 16, max(n+r.IntN(2), 1))
		cls.set32(0, uint32(uintptr(h)))
		items := classObjects(h, n, 16)
		var objs testMems
		for _, it := range items {
			obj := newObject(t)
			obj.set32(36, r.Uint32())
			objs = append(objs, obj)
			it.setPtr(0, obj)
			it.set32(4, r.Uint32())
		}
		h1, _ := linkList(items, 8, 12)
		ts := newCmem(t, 64)
		ts.set32(20, h1)
		p1, p2 := testUnit(t, r), testUnit(t, r)
		if r.IntN(4) == 0 {
			// (Of random flags, of a player or not.)
			p1.set32(8, r.Uint32())
		}
		ts.setPtr(8, p1)
		ts.setPtr(12, p2)
		item := newObject(t).addr(0)
		if len(objs) > 0 && r.IntN(4) != 0 {
			item = objs[r.IntN(len(objs))].addr(0)
		}
		for i := range items {
			all := append(append(testMems{}, items...), objs...)
			nonAddr(all, objs[i], 36)
			nonAddr(all, items[i], 4)
		}
		ret := ctest_sub_50E7A0((*server.TradeSession)(ts.ptr(0)), (*server.Object)(intPtr(item)))
		// (The items, and their objects, by their references: of their starts only, for the random
		// words.)
		all := append(append(testMems{}, items...), objs...)
		res = append(res, ret, items.ref(ts.u32(20)), listOrder(ts.u32(20), items, 8), startWords(all), freeOrder(h, items), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "4808fd9b741dd70aded9c50c1c839ea7ff6fb300", hashResults(res...))
}
