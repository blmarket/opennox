package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the messages of the uses, collides, drops and closes of the clients,
// and the reports of NPCs and text messages to the players. The expected values are those of the
// original C code.

func TestClientUsesReports(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	t.Cleanup(s.Players.ResetAll)
	dragged := cmemmap(0x5D4594, 1049848, 4).restored(t)
	pinfo := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	shown := cvar(ctestvar_dword_5d4594_1098624()).restored(t)
	mode := cvar(ctestvar_dword_5d4594_1049864()).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		// (Of room for the messages: the C code kicks players for more, using a freed message.)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		// A drawable (of its net code at 128, and its flags at 112), or none.
		d := newCmem(t, 132)
		d.set32(128, []uint32{0, 1, 0x7FFF, 0x8000, uint32(r.IntN(0x8000))}[r.IntN(5)])
		d.set32(112, []uint32{0, 0x20000000, r.Uint32()}[r.IntN(3)])
		a1 := d.addr(0)
		if r.IntN(8) == 0 {
			a1 = 0
		}
		// The players (of their units at 2056, of the players at 276 of their data), or none.
		s.Players.ResetAll()
		var units testMems
		for i, n := 0, r.IntN(4); i < n; i++ {
			pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			if r.IntN(4) == 0 {
				continue
			}
			u := newObject(t)
			u.set32(8, []uint32{4, 4, 4, 0}[r.IntN(4)])
			ud := newCmem(t, 280)
			ud.setPtr(276, pl)
			u.setPtr(748, ud)
			pl.setPtr(2056, u)
			units = append(units, u)
		}
		var ret any
		switch r.IntN(7) {
		case 0:
			ret = ctest_sub_4D90E0(int32(r.IntN(32)), int8(r.Uint32()))
		case 1:
			ctest_nox_xxx_clientUse_465C70((*client.Drawable)(intPtr(a1)))
		case 2:
			// (Of the player of the client, of its flags at 3680, or none.)
			pi := newCmem(t, 3684)
			pi.set32(3680, []uint32{0, 1, 2, 4, r.Uint32()}[r.IntN(5)])
			pinfo.set32(0, 0)
			if r.IntN(4) != 0 {
				pinfo.setPtr(0, pi)
			}
			p := d.ptr(0)
			if a1 == 0 {
				p = nil
			}
			ctest_nox_xxx_clientCollideOrUse_42E810((*nox_drawable)(p))
		case 3:
			shown.set32(0, uint32(r.IntN(2)))
			mode.set32(0, []uint32{0, 6, 6, 5, 7}[r.IntN(5)])
			ret = []any{ctest_sub_478040(), mode.u32(0)}
		case 4:
			// (Of the dragged item, or none, and the position.)
			dragged.set32(0, 0)
			if r.IntN(4) != 0 {
				dragged.setPtr(0, d)
			}
			pos := newCmem(t, 8)
			pos.set32(0, r.Uint32())
			pos.set32(4, r.Uint32())
			ret = ctest_nox_xxx_clientDrop_465BE0((*int2)(pos.ptr(0)))
		case 5:
			// The NPC (of its net code at 36, the flag at 540, its colors at 2076 of its data, and its
			// inventory at 504, of the nexts at 496, of items of the flag 0x100).
			npc := testUnit(t, r)
			npc[540] = uint8(r.IntN(2))
			nd := newCmem(t, 2100)
			for i := range nd {
				nd[i] = uint8(r.Uint32())
			}
			npc.setPtr(748, nd)
			var inv testMems
			for j, m := 0, r.IntN(3); j < m; j++ {
				it := testTradeItem(t, r)
				it.set32(16, []uint32{0, 0x100, r.Uint32()}[r.IntN(3)])
				it.setPtr(492, npc)
				inv = append(inv, it)
			}
			h, _ := linkList(inv, 496, -1)
			npc.set32(504, h)
			ret = append(inv, npc).ref(uint32(uintptr(ctest_nox_xxx_netSendReportNPC_4D93A0(int32([]uint32{0, 1, 31, 255}[r.IntN(4)]), (*server.Object)(intPtr(npc.addr(0)))))))
		default:
			buf := newCmem(t, 12)
			for i := range buf {
				buf[i] = uint8(r.Uint32())
			}
			a := int32([]int{3, 4, 8, 18, 19, 21, 5, 6, 7, 9, 10, 11, 14, 0, 1, 2, 12, 13, 15, 16, 17, 20, 22}[r.IntN(23)])
			ret = []any{units.ref(uint32(ctest_nox_xxx_netInformTextMsg2_4DA180(a, buf.ptr(0)))), buf.clone()}
		}
		res = append(res, ret, nl.take(), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "2c9c519658bb6dc6d351bb243cd6cdd86942cc29", hashResults(res...))
}
