package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the messages of the trades, talks, abilities, spells and closes of
// the clients, the reports of the latencies to all the players, and the starts of the duration
// spells of rays. The expected values are those of the original C code.

func TestClientTradesTalksSpells(t *testing.T) {
	s := newTestServer(t)
	nl := newTestNetList(t, s)
	tg := newTestGUI(t)
	quit := cvar(ctestvar_nox_wnd_quitMenu_825760()).restored(t)
	trade := cvar(ctestvar_dword_5d4594_1123520()).restored(t)
	shown := cvar(ctestvar_dword_5d4594_1098624()).restored(t)
	pinfo := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	win := cvar(ctestvar_dword_5d4594_1123524()).restored(t)
	cursor := cmemmap(0x5D4594, 1096672, 4).restored(t)
	mode := cmemmap(0x5D4594, 1123516, 1).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		// The quit menu (shown, or not, of the flag 0x10), or none.
		quit.set32(0, 0)
		if r.IntN(3) != 0 {
			quit.set32(0, tg.add(nil, 0, []uint32{0, 0x10, 0x8, 0x18}[r.IntN(4)]))
		}
		// The player of the client (of its flags at 3680), or none.
		pi := newCmem(t, 3684)
		pi.set32(3680, []uint32{0, 1, 2, 4, r.Uint32()}[r.IntN(5)])
		pinfo.set32(0, 0)
		if r.IntN(4) != 0 {
			pinfo.setPtr(0, pi)
		}
		cursor.set32(0, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
		// A drawable (of its net code at 128, and its flags at 112), or none.
		d := newCmem(t, 132)
		d.set32(128, []uint32{0, 1, 0x7FFF, 0x8000, r.Uint32()}[r.IntN(5)])
		d.set32(112, []uint32{0, 0x20000000, r.Uint32()}[r.IntN(3)])
		p := d.ptr(0)
		if r.IntN(8) == 0 {
			p = nil
		}
		var ret any
		switch r.IntN(5) {
		case 0:
			trade.set32(0, uint32(r.IntN(3)))
			ctest_nox_xxx_clientTrade_42E850((*nox_drawable)(p))
		case 1:
			shown.set32(0, uint32(r.IntN(3)))
			ctest_nox_xxx_clientTalk_42E7B0((*nox_drawable)(p))
		case 2:
			ret = ctest_nox_xxx_clientSendAbil_45DAF0(int32([]uint32{0, 1, 5, 255, 256, r.Uint32()}[r.IntN(6)]))
		case 3:
			// The spells (of 5 words, of the first of none, or not), of their count.
			sp := newCmem(t, 20)
			for i := range sp {
				sp[i] = uint8(r.Uint32())
			}
			if r.IntN(4) == 0 {
				sp.set32(0, 0)
			}
			a2 := int32([]int{-1, 0, 1, 2, 3, 4, 5, 6, int(r.Uint32())}[r.IntN(9)])
			ret = ctest_nox_xxx_clientSendSpell_45DB20(sp.ptr(0), a2, int8(r.Uint32()))
		default:
			// The window (shown, or not), or none, and the mode.
			win.set32(0, 0)
			if r.IntN(4) != 0 {
				win.set32(0, tg.add(nil, 0, []uint32{0, 0x10, 0x8, 0x18}[r.IntN(4)]))
			}
			mode[0] = uint8(r.IntN(3))
			ret = []any{ctest_sub_479950(), mode[0]}
		}
		res = append(res, ret, nl.take())
	}
	require.Equal(t, "e116144a09b85b3adacefa505dbceaaa28d87265", hashResults(res...))
}

func TestLatenciesRaySpells(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	s.NetSendPacketXxx = Nox_xxx_netSendPacket_4E5030
	t.Cleanup(s.Players.ResetAll)
	pings := map[int]int{}
	oldPing := Sub_554240
	Sub_554240 = func(a1 ntype.PlayerInd) int { return pings[int(a1)] }
	t.Cleanup(func() { Sub_554240 = oldPing })
	last := cvar(ctestvar_dword_5d4594_1548700()).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		// (Of room for the messages.)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		// The players (of their indices, of the host 31 for the last), of their pings.
		s.Players.ResetAll()
		clear(pings)
		var pls testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			if i == n-1 && r.IntN(3) == 0 {
				pl.set8(2064, 31)
			}
			pings[int(pl[2064])] = []int{0, 0, 1, 50, int(r.Uint32())}[r.IntN(5)]
			pls = append(pls, pl)
		}
		if r.IntN(2) == 0 {
			// The last reported player, or none.
			last.set32(0, 0)
			if len(pls) > 0 && r.IntN(4) != 0 {
				last.setPtr(0, pls[r.IntN(len(pls))])
			}
			ret := ctest_nox_xxx_netReportAllLatency_4D3050()
			res = append(res, pls.ref(uint32(uintptr(unsafe.Pointer(ret)))), pls.ref(last.u32(0)), nl.take())
			continue
		}
		// The objects (of classes, net codes at 36, extents at 40, and the bytes at 124).
		var objs testMems
		for i := 0; i < 3; i++ {
			o := newObject(t)
			setObjServer(t, o, s)
			o.set32(8, []uint32{0, 2, 0x400, 0x2000, 1}[r.IntN(5)])
			o.set32(36, uint32(r.IntN(0x9000)))
			o.set32(40, uint32(r.IntN(0x9000)))
			o.set16(124, uint16(r.IntN(256)))
			objs = append(objs, o)
		}
		// The spell (of its sid at 4, level at 8, caster at 16, target at 48, and the subs at 108,
		// of the nexts at 116, of the chains).
		sids := []uint32{7, 9, 0x16, 0x18, 0x23, 0x2B, 0x3B, 0, 8, 0x80000007}
		var spells testMems
		var mk func(depth int) cmem
		mk = func(depth int) cmem {
			d := newCmem(t, 120)
			d.set32(4, sids[r.IntN(len(sids))])
			if depth > 1 && d.u32(4) == 0x2B {
				d.set32(4, 7)
			}
			d.set32(8, r.Uint32())
			if r.IntN(6) != 0 || d.u32(4) == 0x3B {
				d.setPtr(16, objs[r.IntN(len(objs))])
			}
			if r.IntN(3) != 0 {
				d.setPtr(48, objs[r.IntN(len(objs))])
			}
			if d.u32(4) == 0x2B {
				var subs testMems
				for j, m := 0, r.IntN(4); j < m; j++ {
					subs = append(subs, mk(depth+1))
				}
				h, _ := linkList(subs, 116, -1)
				d.set32(108, h)
			}
			spells = append(spells, d)
			return d
		}
		a1 := mk(0)
		ret := ctest_nox_xxx_netStartDurationRaySpell_4FF130(a1.addr(0))
		res = append(res, append(spells, objs...).ref(uint32(uintptr(unsafe.Pointer(ret)))))
		// The marks of the players (of rings of 16 bytes: of the flags, objects, nexts and prevs).
		for _, pl := range pls {
			var marks []any
			for p, i := pl.u32(4580), 0; p != 0 && i < 20; i++ {
				m := cmemAt(unsafe.Pointer(uintptr(p)), 16)
				marks = append(marks, m.u32(0), objs.ref(m.u32(4)))
				if p = m.u32(8); p == pl.u32(4580) {
					break
				}
			}
			res = append(res, marks)
		}
		res = append(res, net.sent(), net.seqs.clone())
		// (The marks, freed.)
		for _, o := range objs {
			for i := 0; i < 32; i++ {
				s.Players.Nox_xxx_netUnmarkMinimapObj_417300(ntype.PlayerInd(i), (*server.Object)(o.ptr(0)), 0xFFFFFFFF)
			}
		}
	}
	require.Equal(t, "1d5199a022335f0ab4e9287d797c6c8b45999af3", hashResults(res...))
}
