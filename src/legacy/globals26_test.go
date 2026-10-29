package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that queue important messages to players, and check the rates of
// them (kicking players over them). The expected values are those of the original C code.

func TestImportantMsgsSend(t *testing.T) {
	s := newTestServer(t)
	setGameFlags(t, 0)
	cls := cmemmap(0x5D4594, 1565508, 4).restored(t)
	head := cvar(ctestvar_dword_5d4594_1565512()).restored(t)
	tail := cvar(ctestvar_dword_5d4594_1565516()).restored(t)
	mask := cvar(ctestvar_dword_5d4594_2649712()).restored(t)
	cnt := cvar(ctestvar_dword_5d4594_1565520()).restored(t)
	seqs := cmemmap(0x5D4594, 1565524, 0x40).restored(t)
	rates := cmemmap(0x5D4594, 1565124, 12*32).restored(t)
	rate := cmemmap(0x587000, 4728, 4).restored(t)
	t.Cleanup(s.Players.ResetAll)
	var res []any
	for seed := uint64(0); seed < 800; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(uint32(r.IntN(20)))
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame([]noxflags.GameFlag{0, 1, 2048, 2049}[r.IntN(4)])
		// Players of some of the 32 indexes.
		s.Players.ResetAll()
		var players []*server.Player
		for i := 0; i < 32; i++ {
			players = append(players, s.Players.NewRaw(100+i))
		}
		for i, p := range players {
			if i >= 4 && i != 31 || r.IntN(3) == 0 {
				p.Active = 0
			}
		}
		n := r.IntN(5)
		var h unsafe.Pointer
		if r.IntN(4) != 0 {
			h = newTestClass(t, 416, max(n+r.IntN(2), 1))
		}
		cls.set32(0, uint32(uintptr(h)))
		var msgs testMems
		if h != nil {
			msgs = classObjects(h, n, 416)
		}
		for _, m := range msgs {
			m.set32(0, []uint32{0, 3, 7, 19, 999999999, 0xFFFFFFFF}[r.IntN(6)])
			m.set32(168, r.Uint32()&0x8000000F)
			m.set32(176, r.Uint32()&0x8000000F)
			// (Not 32 to 127: the C code counts them past its 32 players.)
			m.set8(250, []uint8{0xFF, 0, 1, 2, 3, 31, 0x80, 0x81, 0x83}[r.IntN(9)])
		}
		h1, t1 := linkList(msgs, 408, 412)
		if r.IntN(5) == 0 {
			// (A full class, of no messages.)
			h1, t1 = 0, 0
		}
		head.set32(0, h1)
		tail.set32(0, t1)
		mask.set32(0, r.Uint32()&0x8000000F)
		cnt.set32(0, 0xEE)
		for i := range seqs {
			seqs[i] = uint8(r.IntN(3))
		}
		for i := 0; i < 32; i++ {
			e := rates[12*i:]
			e.set32(0, []uint32{0, 1, 2, 2}[r.IntN(4)]|[]uint32{0, 1, 2, 4, 5, 5, 6}[r.IntN(7)]<<8|uint32(r.IntN(4))<<16)
			e.set32(4, uint32(r.IntN(4)))
			e.set32(8, []uint32{0xFFFFFFFF, 0, 1, 2, 3}[r.IntN(5)])
		}
		rate.set32(0, uint32(1+r.IntN(3)))
		op := r.IntN(7)
		oldest := false
		for p := head.u32(0); p != 0; p = cmemAt(unsafe.Pointer(uintptr(p)), 416).u32(408) {
			oldest = oldest || cmemAt(unsafe.Pointer(uintptr(p)), 4).u32(0) < 999999999
		}
		if op <= 3 && oldest {
			// (No players to kick: the C code removes its oldest message after the kick, which can
			// remove it first.)
			s.Players.ResetAll()
		}
		var ret any
		switch op {
		case 0, 1, 2:
			data := newCmem(t, 160)
			for i := range data {
				data[i] = uint8(r.IntN(256))
			}
			// (Not 32 to 127: the C code counts them past its 32 players.)
			a1 := int32([]uint32{255, 0, 1, 2, 3, 31, 0x80, 0x81, 0x83}[r.IntN(9)])
			size := int32([]int{0, 1, 5, 150, 151}[r.IntN(5)])
			a4, a5 := int32(r.IntN(100)), int32(r.IntN(3))
			switch op {
			case 0:
				ret = ctest_nox_xxx_netSendPacket_4E5030(a1, data.ptr(0), size, a4, a5, int8(r.IntN(2)))
			case 1:
				ret = ctest_nox_xxx_netSendPacket1_4E5390(a1, data.addr(0), size, a4, a5)
			default:
				ret = ctest_nox_xxx_netSendPacket0_4E5420(a1, data.ptr(0), size, a4, a5)
			}
		case 3:
			ret = ctest_nox_xxx_importantCheckRate_4E52B0()
		case 4:
			ret = ctest_nox_xxx_importantCheckRate2_4E5670(uint8(r.IntN(4)))
		case 5:
			ret = ctest_nox_xxx_playerKickDueToRate_4E5360(int32(r.IntN(5))) != nil
		default:
			ret = ctest_nox_xxx_rateGet_40A6C0()
		}
		// The list (of the given messages, or new ones).
		var list testMems
		for p := head.u32(0); p != 0 && len(list) < 20; p = cmemAt(unsafe.Pointer(uintptr(p)), 416).u32(408) {
			list = append(list, cmemAt(unsafe.Pointer(uintptr(p)), 416))
		}
		res = append(res, ret, list.words(), list.ref(tail.u32(0)), seqs.clone(), rates.clone(), cnt.u32(0))
		for _, m := range list {
			if v := msgs.ref(uint32(m.addr(0))); v != uint32(m.addr(0)) {
				res = append(res, v)
			} else {
				res = append(res, "new")
			}
		}
		for p := s.Players.First(); p != nil; p = s.Players.Next(p) {
			res = append(res, p.Index(), cmemAt(p.C(), 3684).u32(3680))
		}
		if h == nil {
			if c := alloc.AsClass(unsafe.Pointer(uintptr(cls.u32(0)))); c != nil {
				// (A dynamic class has more objects than its count.)
				k := 0
				for k <= int(cnt.u32(0)) && c.NewObject() != nil {
					k++
				}
				res = append(res, c.String(), k)
				c.Free()
			}
		} else {
			res = append(res, freeOrder(h, msgs))
		}
	}
	require.Equal(t, "eb72e1c63db1ce2e7d97e2a11fd36b61475b07f2", hashResults(res...))
}
