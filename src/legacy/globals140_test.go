package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the orders of the bytes of the fields of packets, the free entries
// of the trades, and the colors of the options of the players. The expected values are those of
// the original C code.

func TestPacketFieldsTradesColors(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	grid := cmemmap(0x5D4594, 1098636, 140*60).restored(t)
	plOpts := cvar(ctestvar_dword_5d4594_1045684()).restored(t)
	opts := cmemmap(0x5D4594, 1045652, 12).restored(t)
	players := cmemmap(0x5D4594, 1045668, 12).restored(t)
	// The table of the colors (of pointers to them) at 132: not loaded for the tests.
	colors := cmemmap(0x85B3FC, 132, 4*5).restored(t)
	vals := testMems{newCmem(t, 4), newCmem(t, 4), newCmem(t, 4), newCmem(t, 4), newCmem(t, 4)}
	for i, v := range vals {
		v.set32(0, uint32(0x100*(i+1)))
		colors.setPtr(4*i, v)
	}
	// link links the items (of 72 bytes) of the list of the head h.
	link := func(h cmem, items testMems) {
		h.setPtr(0, h)
		h.setPtr(4, h)
		h.setPtr(8, h)
		for i, it := range items {
			it.setPtr(0, h)
			if i+1 < len(items) {
				it.setPtr(0, items[i+1])
			}
			it.setPtr(4, h)
			if i > 0 {
				it.setPtr(4, items[i-1])
			}
			it.setPtr(8, h)
		}
		if len(items) > 0 {
			h.setPtr(0, items[0])
			h.setPtr(4, items[len(items)-1])
		}
	}
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		var ret any
		switch r.IntN(4) {
		case 0, 1:
			// The field (of its type at 4, of the order of the host or the net, its size at 6, and
			// its data at 8).
			f := newCmem(t, 12)
			f.set16(4, []uint16{0, 2, 3, 4, 5, 6, 7, 20, 0x200, 0x300, 0x400, 0x500, 0x600, 0x1400, uint16(r.Uint32())}[r.IntN(15)])
			f.set16(6, uint16(r.Uint32()))
			d := newCmem(t, 4)
			d.set32(0, r.Uint32())
			f.setPtr(8, d)
			if r.IntN(2) == 0 {
				ret = ctest_sub_42CC70((*nox_packet_field_t)(f.ptr(0)))
			} else {
				ret = ctest_sub_42CCE0((*nox_packet_field_t)(f.ptr(0)))
			}
			ret = []any{ret, f[4:8].clone(), d.clone()}
		case 2:
			// The entries of the trade (of their sprites, at 0, and their counts at 4), some free, or
			// none.
			for i := range grid {
				grid[i] = 0
			}
			full := r.IntN(4) == 0
			for k := 0; k < 60; k++ {
				if full || r.IntN(8) != 0 {
					grid.set32(140*k+4, uint32(1+r.IntN(3)))
				}
			}
			// (Of the entry as its offset, or none.)
			ret = "none"
			if p := ctest_sub_479430(); p != nil {
				ret = uint32(uintptr(p)) - uint32(grid.addr(0))
			}
		default:
			// The window of the options of the players (of its child 10501, of its widget at 32, of
			// the entries of 524 bytes at 24), or none, the options (of their values at 60), and
			// the players (of their values at 60 and colors at 64).
			ents := newCmem(t, 524*4)
			widget := newCmem(t, 28)
			widget.setPtr(24, ents)
			plOpts.set32(0, 0)
			if r.IntN(5) != 0 {
				root := tg.add(nil, 0, 0)
				tg.add(tg.wins[0], 10501, 0)
				tg.wins[1].WidgetData = widget.ptr(0)
				plOpts.set32(0, root)
			}
			var items, pls testMems
			for i, n := 0, r.IntN(5); i < n; i++ {
				it := newCmem(t, 72)
				it.set32(60, uint32(r.IntN(4)))
				items = append(items, it)
			}
			link(opts, items)
			for i, n := 0, r.IntN(4); i < n; i++ {
				it := newCmem(t, 72)
				it.set32(60, uint32(r.IntN(4)))
				it[64] = uint8(r.IntN(5))
				pls = append(pls, it)
			}
			link(players, pls)
			v := ctest_sub_4571A0(int32(r.IntN(4)), int32(r.IntN(4)))
			// (Its result is of the window, the index of the option, or the entry.)
			ret = []any{append(testMems{ents}, vals...).ref(uint32(v)), testMems{ents}.words()}
			copy(opts, make([]byte, 12))
			copy(players, make([]byte, 12))
		}
		res = append(res, ret)
	}
	require.Equal(t, "31cfbae3af68c7436194dcf492de3de0434f88ab", hashResults(res...))
}
