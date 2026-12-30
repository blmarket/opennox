package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the players (their rates, status, lessons, observers, and journals)
// that report them to players, as important messages. The expected values are those of the
// original C code.

func TestPlayersStatus(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	rate := cmemmap(0x587000, 4728, 4).restored(t)
	t.Cleanup(s.Players.ResetAll)
	names := []string{"quest", "map", "key"}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, 0x8000, 0x20000, r.Uint32()}[r.IntN(5)]))
		net.reset(t, r)
		// (Of room for the messages: the C code kicks players for more, using a freed message.)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		rate.set32(0, uint32(1+r.IntN(3)))
		// Players (of units, or none), of journals.
		s.Players.ResetAll()
		var pis, units, entries testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			if r.IntN(4) == 0 {
				pi.set8(2064, 31)
			}
			pi.set32(2060, r.Uint32())
			pi.set32(2136, r.Uint32())
			pi.set32(2140, r.Uint32())
			pi.set32(3680, []uint32{0, 1, 0x21, 0x423, r.Uint32()}[r.IntN(5)])
			pi.set32(3644, 0)
			for j, m := 0, r.IntN(4); j < m; j++ {
				e := newCmem(t, 76)
				copy(e, names[r.IntN(3)])
				e.set16(72, uint16(r.Uint32()))
				e.set32(64, pi.u32(3644))
				pi.setPtr(3644, e)
				entries = append(entries, e)
			}
			unit := newObject(t)
			unit.set32(8, []uint32{4, 4, 4, 0}[r.IntN(4)])
			unit.set32(36, r.Uint32())
			ud := newCmem(t, 280)
			ud.setPtr(276, pi)
			unit.setPtr(748, ud)
			pi.set32(2056, 0)
			if r.IntN(4) != 0 {
				pi.setPtr(2056, unit)
			}
			pis = append(pis, pi)
			units = append(units, unit)
		}
		pi := newCmem(t, 4800)
		if len(pis) > 0 && r.IntN(4) != 0 {
			pi = pis[r.IntN(len(pis))]
		}
		name := newCstr(t, names[r.IntN(3)])
		refs := append(append(append(testMems{pi}, pis...), units...), entries...)
		var ret any
		switch r.IntN(7) {
		case 0:
			ret = ctest_nox_xxx_rateUpdate_40A6D0(int32(1 + r.IntN(3)))
		case 1:
			ret = ctest_nox_xxx_netNeedTimestampStatus_4174F0((*nox_playerInfo)(pi.ptr(0)), int32([]uint32{0, 1, 0x20, 0x400, r.Uint32()}[r.IntN(5)]))
		case 2:
			ret = refs.ref(uint32(uintptr(ctest_nox_xxx_playerForceSendLessons_416E50(int32(r.IntN(2))))))
		case 3:
			ret = refs.ref(uint32(uintptr(ctest_nox_xxx_sendAllClientStatus_4175C0((*server.Player)(intPtr(pi.addr(0)))))))
		case 4:
			ret = ctest_nox_xxx_countObserverPlayers_425BF0()
		case 5:
			if len(units) == 0 {
				break
			}
			ret = refs.ref(uint32(ctest_nox_xxx_comJournalEntryUpdate_427720((*server.Object)(intPtr(units[r.IntN(len(units))].addr(0))), name.ptr(0), int16(r.Uint32()))))
		default:
			ret = refs.ref(uint32(ctest_nox_xxx_comUpdateEntryAll_427770(name.ptr(0), int16(r.Uint32()))))
		}
		res = append(res, ret, rate.u32(0), net.sent(), net.seqs.clone())
		for _, p := range append(testMems{pi}, pis...) {
			res = append(res, p.u32(2136), p.u32(2140), p.u32(3680))
		}
		for _, e := range entries {
			res = append(res, e.u16(72))
		}
	}
	require.Equal(t, "b5d27bfa7f591db6a1d2bff5d737e6798ae0ef75", hashResults(res...))
}
