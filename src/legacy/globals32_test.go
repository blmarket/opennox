package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the units of players, and of important messages that replace
// others. The expected values are those of the original C code.

func TestPlayerUnitsChapterEnd(t *testing.T) {
	s := newTestServer(t)
	setGameFlags(t, 0)
	net := newTestNet(t)
	chapter := cmemmap(0x5D4594, 2386828, 8).restored(t)
	t.Cleanup(s.Players.ResetAll)
	draw := Get_nox_gameDisableMapDraw_5d4594_2650672()
	t.Cleanup(func() { Set_nox_gameDisableMapDraw_5d4594_2650672(draw) })
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		for i := range chapter {
			chapter[i] = uint8(r.Uint32())
		}
		chapter.set32(4, []uint32{0, 1, 2, r.Uint32()}[r.IntN(4)])
		Set_nox_gameDisableMapDraw_5d4594_2650672(r.IntN(2))
		// Players, of units (of the players) or none.
		s.Players.ResetAll()
		var units testMems
		for i, n := 0, r.IntN(6); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			if r.IntN(4) == 0 {
				// (The index of the observer.)
				pi.set8(2064, 31)
			}
			unit := newObject(t)
			unit.set32(8, []uint32{4, 4, 4, 0, 1, 5}[r.IntN(6)])
			ud := newCmem(t, 280)
			ud.setPtr(276, pi)
			unit.setPtr(748, ud)
			if r.IntN(3) != 0 {
				pi.setPtr(2056, unit)
			}
			units = append(units, unit)
		}
		unit := func() cmem {
			if k := r.IntN(len(units) + 1); k < len(units) {
				return units[k]
			}
			return nil
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			ret = units.ref(uint32(uintptr(ctest_nox_xxx_getFirstPlayerUnit_4DA7C0())))
		case 1:
			u := unit()
			var p unsafe.Pointer
			if u != nil {
				p = u.ptr(0)
			}
			ret = units.ref(uint32(uintptr(ctest_nox_xxx_getNextPlayerUnit_4DA7F0((*nox_object_t)(p)))))
		default:
			ret = ctest_sub_516570()
		}
		res = append(res, ret, Get_nox_gameDisableMapDraw_5d4594_2650672(), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "6b075db27fa06bbf2d4faf421a51cce31c809461", hashResults(res...))
}

func TestNetReplace(t *testing.T) {
	s := newTestServer(t)
	setGameFlags(t, 0)
	net := newTestNet(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		// An object of the messages (of the players that see it, at 148).
		obj := newCmem(t, 200)
		obj.set32(148, r.Uint32())
		send := func(f func(a1 int32, data cmem, size, a4, a5 int32) int32) int32 {
			a1 := int32([]uint32{255, 0, 1, 3, 31, 0x81}[r.IntN(6)])
			data := newCmem(t, 8)
			for i := range data {
				data[i] = uint8(r.Uint32())
			}
			data[0] = []uint8{7, 8, 49, 50, 51, 0x87, 0xD2}[r.IntN(7)]
			var a4 int32
			if r.IntN(2) == 0 {
				a4 = obj.addr(0)
			}
			return f(a1, data, int32(1+r.IntN(8)), a4, int32(r.IntN(3)))
		}
		for i, n := 0, r.IntN(5); i < n; i++ {
			send(func(a1 int32, data cmem, size, a4, a5 int32) int32 {
				return ctest_nox_xxx_netSendPacket_4E5030(a1, data.ptr(0), size, a4, a5, int8(r.IntN(2)))
			})
		}
		ret := send(func(a1 int32, data cmem, size, a4, a5 int32) int32 {
			return ctest_sub_4E5450(a1, data.ptr(0), size, a4, a5)
		})
		sent := net.sent()
		for i := 4; i < len(sent); i += 9 {
			// (The object of the message, by its reference.)
			sent[i] = testMems{obj}.ref(sent[i].(uint32))
		}
		res = append(res, ret, sent, net.seqs.clone(), obj.u32(148))
	}
	require.Equal(t, "9190ffa63f726e858e82409404f6557fa65ece7d", hashResults(res...))
}
