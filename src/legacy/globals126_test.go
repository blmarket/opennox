package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the exits of shops (of the sessions of their players, their end
// messages, and the sessions kept for the flag 4096, or freed). The expected values are those of
// the original C code.

func TestShopExit(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	objs := newServerObjs(t, s, 80)
	setTestTypes(t, s, "Sword", "Gold")
	sessionsCls := cvar(ctestvar_nox_alloc_tradeSession_2386492()).restored(t)
	itemsCls := cvar(ctestvar_nox_alloc_tradeItems_2386496()).restored(t)
	head := cvar(ctestvar_dword_5d4594_2386500()).restored(t)
	shops := cmemmap(0x5D4594, 2386364, 0x80+8).restored(t)
	// (The freeze of the players, of the unfreezes of the C code of no flag.)
	frozen := cmemmap(0x5D4594, 1567712, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 4096, r.Uint32()}[r.IntN(3)]))
		// The sessions (of 64 bytes, of their items, gold objects and offers, and of the nexts at
		// 56 and 60), as of the frees of sessions of the tests of sub_510000.
		sh := newTestClass(t, 64, 4)
		ih := newTestClass(t, 16, 24)
		sessionsCls.set32(0, uint32(uintptr(sh)))
		itemsCls.set32(0, uint32(uintptr(ih)))
		sessions := classObjects(sh, 1+r.IntN(3), 64)
		var items testMems
		itemList := func(n int) uint32 {
			l := classObjects(ih, n, 16)
			for _, it := range l {
				it.set32(0, objs.add("Sword"))
				it.set32(4, uint32(r.IntN(100)))
			}
			items = append(items, l...)
			h, _ := linkList(l, 8, 12)
			return h
		}
		for _, se := range sessions {
			se.set32(0, uint32(r.IntN(3)))
			se.set32(4, uint32(r.IntN(100)))
			se.set32(16, uint32(r.IntN(2)))
			se.set32(20, itemList(r.IntN(3)))
			se.set32(32, itemList(r.IntN(2)))
			se.set32(36, itemList(r.IntN(2)))
			se.set32(48, objs.add("Sword"))
			se.set32(52, objs.add("Sword"))
		}
		h, _ := linkList(sessions, 56, 60)
		head.set32(0, h)
		for i := range shops {
			shops[i] = 0xEE
		}
		a1 := sessions[r.IntN(len(sessions))]
		frozen.set32(0, uint32(r.IntN(2)))
		// The players (of units, of the players of their infos at 276, of their sessions at 280,
		// frozen or not: of the flag 2 at 16, of the monsters dead, of no pops of their actions), or
		// not.
		var units testMems
		for _, off := range []int{8, 12} {
			u := newObject(t)
			u.set32(8, []uint32{4, 4, 0, 2, 1}[r.IntN(5)])
			u.set32(36, uint32(r.IntN(0x8000)))
			u.set32(16, []uint32{0, 2, 2}[r.IntN(3)])
			if u.u32(8)&2 != 0 {
				u.set32(16, u.u32(16)|0x8000)
			}
			ud := newCmem(t, 284)
			pi := newCmem(t, 2068)
			pi[2064] = uint8(r.IntN(32))
			ud.setPtr(276, pi)
			if r.IntN(2) == 0 {
				ud.setPtr(280, a1)
			}
			u.setPtr(748, ud)
			a1.setPtr(off, u)
			units = append(units, u, ud)
		}
		alive := s.Objs.Alive
		mems := append(append(append(testMems{}, sessions...), items...), units...)
		ctest_nox_xxx_shopExit_50F4C0((*server.TradeSession)(a1.ptr(0)))
		refs := append(append(testMems{}, mems...), objs.mems()...)
		var sh2 []any
		for i := 0; i < 34; i++ {
			sh2 = append(sh2, refs.ref(shops.u32(4*i)))
		}
		res = append(res, sh2, refs.ref(head.u32(0)), s.Objs.Alive-alive, units[1].u32(280) != 0, units[3].u32(280) != 0, units[0].u32(16), units[2].u32(16), frozen.u32(0))
		res = append(res, freeOrder(sh, sessions), freeOrder(ih, items), objs.dead(), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "d2302f75f961d936b580feebd3aed1fc50483896", hashResults(res...))
}
