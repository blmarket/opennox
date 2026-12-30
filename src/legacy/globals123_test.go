package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the replenishes of the charges of items, the removes of the items of
// shops, and the adds of the entries of journals. The expected values are those of the original C
// code.

func TestReplenShopsJournals(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	t.Cleanup(s.Players.ResetAll)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		var ret any
		switch r.IntN(3) {
		case 0:
			// The modifier (of its period at 108, of no 0: the C code divides by it), and the item
			// (of the class 0x1000, of its charges at 108 and 109 of its data at 736, and its holder
			// at 492, of a player or not), or none.
			a1 := newCmem(t, 112)
			a1.set32(108, []uint32{1, 1, 2, 3, 30, r.Uint32() | 1}[r.IntN(6)])
			a2 := newObject(t)
			a2.set32(8, []uint32{0x1000, 0x1000, 0, r.Uint32()}[r.IntN(4)])
			a2.set32(36, uint32(r.IntN(0x8000)))
			data := newCmem(t, 112)
			data[108] = uint8([]int{0, 1, 5, 9, 10, 254, 255, r.IntN(256)}[r.IntN(8)])
			data[109] = uint8([]int{0, 1, 5, 10, 255, r.IntN(256)}[r.IntN(6)])
			a2.setPtr(736, data)
			if r.IntN(4) != 0 {
				h := newObject(t)
				h.set32(8, []uint32{4, 4, 0, 2, 1}[r.IntN(5)])
				pi := newCmem(t, 2068)
				pi[2064] = uint8(r.IntN(32))
				ud := newCmem(t, 280)
				ud.setPtr(276, pi)
				h.setPtr(748, ud)
				a2.setPtr(492, h)
			}
			p2 := a2.ptr(0)
			if r.IntN(8) == 0 {
				p2 = nil
			}
			ctest_nox_xxx_attribContinualReplen_4E02C0((*server.ModifierEff)(intPtr(a1.addr(0))), p2)
			ret = data[108:110].clone()
		case 1:
			// The trade (of its players at 8 and 12, the first of a player or not), of the shop (of
			// its count at 0, of items of 28 bytes at 4, of their types at 0, counts at 4, kinds at 8
			// and modifiers at 12) of the other, and the item (of its type and modifiers).
			ts := newCmem(t, 64)
			p1, p2 := newObject(t), newObject(t)
			p1.set32(8, []uint32{0, 4, 4, 1}[r.IntN(4)])
			ts.setPtr(8, p1)
			ts.setPtr(12, p2)
			// (Of bytes before it, of the writes of no entries found.)
			buf := newCmem(t, 32+4+28*6)
			shop := buf[32:]
			shop[0] = uint8(r.IntN(6))
			it := newObject(t)
			it.set16(4, uint16(r.IntN(3)))
			it.set32(8, []uint32{0, 0x1000, r.Uint32() &^ 0x100}[r.IntN(3)])
			mods := newCmem(t, 16)
			for i := 0; i < 4; i++ {
				mods.set32(4*i, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			}
			it.setPtr(692, mods)
			for i := 0; i < 6; i++ {
				e := cmem(shop[4+28*i:])
				e.set32(0, uint32(r.IntN(3)))
				e[4] = uint8([]int{0, 1, 1, 2, 5}[r.IntN(5)])
				for k := 5; k < 28; k++ {
					e[k] = uint8(r.Uint32())
				}
				for k := 0; k < 4; k++ {
					e.set32(12+4*k, uint32(r.IntN(2)))
				}
				// (Of the modifiers of the item, mostly.)
				if r.IntN(4) != 0 {
					copy(e[12:28], mods)
				}
			}
			if p1.u32(8)&4 != 0 {
				p2.setPtr(692, shop)
			} else {
				p1.setPtr(692, shop)
			}
			a1 := it.addr(0)
			if r.IntN(8) == 0 {
				a1 = 0
			}
			pts := ts.ptr(0)
			if r.IntN(8) == 0 {
				pts = nil
			}
			ctest_sub_510320((*server.Object)(intPtr(a1)), (*server.TradeSession)(pts))
			ret = buf.clone()
		default:
			// The journal (of entries of 76 bytes at 3644) of a player, and an entry (of up to 63
			// bytes, or more).
			pi := newCmem(t, 4800)
			var entries testMems
			for j, m := 0, r.IntN(3); j < m; j++ {
				e := newCmem(t, 76)
				e.set32(64, pi.u32(3644))
				if p := pi.u32(3644); p != 0 {
					cmemAt(unsafe.Pointer(uintptr(p)), 76).setPtr(68, e)
				}
				pi.setPtr(3644, e)
				entries = append(entries, e)
			}
			name := newCmem(t, 80)
			for i := range name {
				name[i] = uint8(1 + r.IntN(255))
			}
			name[[]int{0, 1, 10, 62, 63, 64, 70}[r.IntN(7)]] = 0
			p := ctest_nox_xxx_journalEntryAdd_427490((*nox_playerInfo)(pi.ptr(0)), name.ptr(0), int16(r.Uint32()))
			e := cmemAt(p, 76)
			ret = []any{pi.u32(3644) == uint32(uintptr(p)), e.clone()[:64], e.u16(72), entries.ref(e.u32(64)), e.u32(68)}
			for _, o := range entries {
				res = append(res, o.u32(68) == uint32(uintptr(p)))
			}
			ctestFree(p)
		}
		res = append(res, ret, net.sent(), net.seqs.clone())
	}
	require.Equal(t, "7755db9883840c4e4079abc805d2e3b665d363eb", hashResults(res...))
}
