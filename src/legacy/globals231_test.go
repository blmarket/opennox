package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the frees of the audio sample caches (of their sample entries and
// data chunks put back into their free lists), of the item sets of the map generation and of the
// tables of the images of the draws of things, and of the frees of the lists of the servers of WOL
// and of the options and the players of the options of the server (of their windows). The
// expected values are those of the original C code.

// linkTestList links the items (by their words 0 and 4, of the nexts and the previouses) in the
// list of the head (of its word 8 of itself), in their order.
func linkTestList(head cmem, items testMems) {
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
	}
	if len(items) > 0 {
		head.setPtr(0, items[0])
		head.setPtr(4, items[len(items)-1])
	}
}

func TestFreesCachesSetsDrawsLists(t *testing.T) {
	tg := newTestGUI(t)
	opts := cmemmap(0x5D4594, 1045652, 12).restored(t)
	players := cmemmap(0x5D4594, 1045668, 12).restored(t)
	optsWin := cvar(ctestvar_dword_5d4594_1045684()).restored(t)
	servers := cvar(ctestvar_nox_gui_wol_servers_list()).restored(t)
	serversInit := cmemmap(0x5D4594, 1305808, 4).restored(t)
	// A pointer that free rejects (odd, into memory of the tests), for the pointers that the C code
	// does not free: of an abort of the tests if it does.
	pad := newCmem(t, 64)
	bad := uint32(pad.addr(33))
	// The words of an item (of the refs of the mems, of its window at 28 as its index, if any).
	itemWords := func(it cmem, mems testMems, win int) []any {
		var res []any
		for off := 0; off+4 <= len(it); off += 4 {
			if off == win {
				res = append(res, tg.ref(it.u32(off)))
			} else {
				res = append(res, mems.ref(it.u32(off)))
			}
		}
		return res
	}
	// The items left in the list of the head (by their words 0, up to the head or a pointer not of
	// the items), of their words, freed after (the C code frees the others).
	left := func(head cmem, items, mems testMems, win int) []any {
		var res []any
		for p, k := head.u32(0), 0; p != uint32(head.addr(0)) && k <= len(items); k++ {
			var it cmem
			for _, m := range items {
				if uint32(m.addr(0)) == p {
					it = m
				}
			}
			res = append(res, mems.ref(p))
			if it == nil {
				break
			}
			res = append(res, itemWords(it, mems, win))
			p = it.u32(0)
			ctestFree(it.ptr(0))
		}
		return res
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		// Windows (of flags, of children), some stacked or focused, for the windows of the lists.
		n := 1 + r.IntN(4)
		for i := 0; i < n; i++ {
			tg.add(nil, 0, []uint32{0, 0x10, 0x8, 0x18, 0x1, 0x20}[r.IntN(6)])
		}
		for i := 0; i < r.IntN(4); i++ {
			tg.add(tg.wins[r.IntN(n)], 0, []uint32{0, 0x8, 0x10}[r.IntN(3)])
		}
		for i := 0; i < n; i++ {
			if r.IntN(3) == 0 {
				tg.wins[i].StackPush()
			}
		}
		if r.IntN(2) == 0 {
			tg.g.Focus(tg.wins[r.IntN(len(tg.wins))])
		}
		win := func() uint32 {
			if k := r.IntN(len(tg.wins) + 2); k < len(tg.wins) {
				return uint32(uintptr(tg.wins[k].C()))
			}
			return 0
		}
		small := func() uint32 {
			return []uint32{0, 1, 0xFFFF, r.Uint32() & 0xFFFF}[r.IntN(4)]
		}
		var ret any
		switch r.IntN(5) {
		case 0:
			// The item set (of memory the C code frees), of its counts of the lists (of none, of
			// negative ones too) and its lists (of memory the C code frees, of none or of bad
			// pointers for the counts of 0), and its next (at 152, of none or not, of the count 0
			// past the lists).
			set := newOwned(156)
			for k := 0; k < 120; k++ {
				set[k] = uint8(r.Uint32())
			}
			var cnts []uint32
			for i := 0; i < 4; i++ {
				cnt := []uint32{0, 0, 1, 2, 7, 0xFFFFFFFF, 0x80000000, r.Uint32()}[r.IntN(8)]
				set.set32(136+4*i, cnt)
				if cnt != 0 {
					set.setPtr(120+4*i, newOwned(60*(1+r.IntN(4))))
				} else {
					set.set32(120+4*i, []uint32{0, bad}[r.IntN(2)])
				}
				cnts = append(cnts, cnt)
			}
			set.set32(152, []uint32{0, bad, small() | 1}[r.IntN(3)])
			ctest_nox_xxx_mapGenFreeStr_51F1F0(set.ptr(0))
			ret = cnts
		case 1:
			// The table (at 4 of a block of the tests): its pointers of the images (of memory the
			// C code frees, or none) at 0 to 12 and 20 to 32, and bad pointers (or none) before it,
			// at 16 and past it.
			d := newCmem(t, 48)
			slots := []int{0, 4, 8, 12, 20, 24, 28, 32}
			blocks := make([]cmem, len(slots))
			for k, off := range slots {
				if r.IntN(4) == 0 {
					continue
				}
				blocks[k] = newOwned([]int{4, 16, 60, 1 + r.IntN(200)}[r.IntN(4)])
				d.setPtr(4+off, blocks[k])
			}
			for _, off := range []int{-4, 16, 36, 40} {
				d.set32(4+off, []uint32{bad, bad, 0}[r.IntN(3)])
			}
			p := ctest_nox_xxx_draw_44C780(d.addr(4))
			// The slot of the pointer of the result (freed), -1 for none.
			slot := -2
			if p == nil {
				slot = -1
			}
			var set []bool
			for k, b := range blocks {
				set = append(set, b != nil)
				if b != nil && b.ptr(0) == p {
					slot = k
				}
			}
			ret = []any{slot, set}
		case 2:
			// The cache (of memory the C code frees), of its free lists of the chunks (at 4) and of
			// the entries (at 8) of memory the C code frees, or none, and another cache (of the
			// tests, of free lists of the tests) for the entries of the caches of none.
			cache := newOwned(28)
			freed := testMems{cache}
			var f4, f8 cmem
			if r.IntN(4) != 0 {
				f4 = newOwned(4)
				f4.set32(0, 0xF4)
				freed = append(freed, f4)
			}
			if r.IntN(4) != 0 {
				f8 = newOwned(4)
				f8.set32(0, 0xF8)
				freed = append(freed, f8)
			}
			cache.set32(0, small())
			cache.setPtr(4, f4)
			cache.setPtr(8, f8)
			cache.set32(24, small())
			ctest_nox_common_list_clear_425760(cache.ptr(12))
			other, o4, o8 := newCmem(t, 28), newCmem(t, 4), newCmem(t, 4)
			other.setPtr(4, o4)
			other.setPtr(8, o8)
			o4.set32(0, 0xE4)
			o8.set32(0, 0xE8)
			live := testMems{other, o4, o8}
			// The entries (after a word of their free lists), in the list of the cache (most of
			// them) or not, of their words at 8 (of themselves for the ends of the walks of the
			// list), their counts at 12 and their caches at 52 (of the cache, of free lists of
			// the kinds of them, or the other one), and their data chunks (after a word too, of
			// their words at 8 of themselves for the ends of the walks of the chunks).
			for i, ne := 0, r.IntN(5); i < ne; i++ {
				e := newCmem(t, 88)
				e.set32(4+8, uint32(i+1))
				if r.IntN(6) == 0 {
					e.set32(4+8, uint32(e.addr(4)))
				}
				e.set32(4+12, uint32(r.IntN(2)))
				ctest_nox_common_list_clear_425760(e.ptr(4 + 32))
				live = append(live, e)
				nc := r.IntN(3)
				for j := 0; j < nc; j++ {
					c := newCmem(t, 28)
					c.set32(4+8, uint32(j+1))
					if r.IntN(8) == 0 {
						c.set32(4+8, uint32(c.addr(4)))
					}
					c.set32(4+20, 0xEE)
					ctest_sub_425900(e.ptr(4+32), c.ptr(4))
					live = append(live, c)
				}
				e.setPtr(4+52, other)
				if f8 != nil && (f4 != nil || nc == 0) && r.IntN(3) != 0 {
					e.setPtr(4+52, cache)
				}
				if r.IntN(5) != 0 {
					ctest_sub_425900(cache.ptr(12), e.ptr(4))
				} else {
					ctest_nox_common_list_clear_425760(e.ptr(4))
				}
			}
			ctest_sub_4BD3C0(cache.ptr(0))
			// The words of the memory of the tests (of the refs of the memory freed too).
			all := append(freed, live...)
			var words []uint32
			for _, m := range live {
				for off := 0; off+4 <= len(m); off += 4 {
					words = append(words, all.ref(m.u32(off)))
				}
			}
			ret = []any{len(freed), words}
		case 3:
			// The servers of WOL: the init flag (at 1305808) of their list, and the list (of
			// items of 172 bytes of memory the C code frees, of their words at 8 of the head, of
			// none, of small values or of themselves for the ends of the walks, and their windows
			// at 28), or of none (of the head of zeros); of the init flag of 0, of items of the
			// tests or of random words (the C code clears the list first).
			flag := []uint32{0, 0, 1, 1, 1, 2, r.Uint32()}[r.IntN(7)]
			serversInit.set32(0, flag)
			var items testMems
			k := r.IntN(6)
			for i, ni := 0, r.IntN(4); i < ni && k != 0; i++ {
				var it cmem
				if flag != 0 {
					it = newOwned(172)
				} else {
					it = newCmem(t, 172)
				}
				for off := 12; off < 172; off += 4 {
					it.set32(off, small())
				}
				it.set32(8, []uint32{uint32(servers.addr(0)), 0, small(), uint32(it.addr(0))}[[]int{0, 1, 2, 0, 1, 2, 3}[r.IntN(7)]])
				it.set32(28, win())
				items = append(items, it)
			}
			linkTestList(servers, items)
			if k == 0 {
				for off := 0; off < 12; off += 4 {
					servers.set32(off, []uint32{0, small()}[bool2int(flag == 0)])
				}
			}
			a1 := []int32{0, 1, 1, -1, r.Int32()}[r.IntN(5)]
			p := ctest_sub_49FFA0(a1)
			mems := append(testMems{servers}, items...)
			ret = []any{a1, flag, mems.ref(uint32(uintptr(p))), mems.ref(servers.u32(0)), mems.ref(servers.u32(4)), mems.ref(servers.u32(8)), serversInit.u32(0)}
			if flag != 0 {
				ret = append(ret.([]any), left(servers, items, mems, 28))
			} else {
				for _, it := range items {
					ret = append(ret.([]any), itemWords(it, mems, 28))
				}
			}
		default:
			// The options of the players: their window (at 1045684), and the lists of the options
			// (at 1045652) and of the players (at 1045668), of items of memory the C code frees (of
			// their words at 8 of none, of the heads, of small values or of themselves for the ends
			// of the walks), or of none (of the heads of zeros).
			optsWin.set32(0, win())
			var lists [2]testMems
			for h, head := range []cmem{opts, players} {
				k := r.IntN(6)
				for i, ni := 0, r.IntN(4); i < ni && k != 0; i++ {
					it := newOwned(72)
					for off := 12; off < 72; off += 4 {
						it.set32(off, small())
					}
					it.set32(8, []uint32{0, uint32(head.addr(0)), small(), uint32(it.addr(0))}[[]int{0, 1, 2, 0, 1, 2, 3}[r.IntN(7)]])
					lists[h] = append(lists[h], it)
				}
				linkTestList(head, lists[h])
				if k == 0 {
					copy(head, make([]byte, 12))
				}
			}
			a1 := []int32{0, 1, 1, -1, r.Int32()}[r.IntN(5)]
			p := ctest_sub_456D60(a1)
			mems := append(append(testMems{opts, players}, lists[0]...), lists[1]...)
			ret = []any{a1, mems.ref(uint32(uintptr(p))), tg.ref(optsWin.u32(0))}
			for h, head := range []cmem{opts, players} {
				ret = append(ret.([]any), mems.ref(head.u32(0)), mems.ref(head.u32(4)), mems.ref(head.u32(8)), left(head, lists[h], mems, -1))
			}
		}
		res = append(res, ret, tg.state())
	}
	require.Equal(t, "016d4cd7131f968df9f8958a3f9c58d7a0c60d04", hashResults(res...))
}
