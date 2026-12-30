package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions that report the interesting units of players to players (as important
// messages), and of the settings of the game that reset them. The expected values are those of
// the original C code.

func TestInterestingIds(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	settings := cvar(ctestvar_dword_5d4594_3484()).restored(t)
	updated := cvar(ctestvar_nox_server_gameSettingsUpdated()).restored(t)
	t.Cleanup(s.Players.ResetAll)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
		net.reset(t, r)
		// (Of room for the messages: the C code kicks players for more, using a freed message.)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		s.SetFrame(r.Uint32())
		settings.set32(0, []uint32{0, 0x2000, r.Uint32()}[r.IntN(3)])
		updated.set32(0, uint32(r.IntN(2)))
		// Players, of units (of the players) or none.
		s.Players.ResetAll()
		var units, uds testMems
		for i, n := 0, r.IntN(6); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			if r.IntN(4) == 0 {
				pi.set8(2064, 31)
			}
			unit := newObject(t)
			unit.set32(4, r.Uint32())
			unit.set32(8, []uint32{4, 4, 4, 0, 1}[r.IntN(5)])
			unit.set32(36, r.Uint32())
			ud := newCmem(t, 280)
			for off := 248; off < 264; off += 4 {
				ud.set32(off, r.Uint32())
			}
			ud.set32(260, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			ud.setPtr(276, pi)
			unit.setPtr(748, ud)
			pi.set32(2056, 0)
			if r.IntN(4) != 0 {
				pi.setPtr(2056, unit)
			}
			units = append(units, unit)
			uds = append(uds, ud)
		}
		unit := newObject(t)
		if len(units) > 0 && r.IntN(4) != 0 {
			unit = units[r.IntN(len(units))]
		}
		flags := int32([]uint32{0, 0x2000, 0x2001, r.Uint32()}[r.IntN(4)])
		var ret any
		switch r.IntN(5) {
		case 0:
			ret = ctest_nox_xxx_netSendInterestingId_4D7BE0(unit.addr(0))
		case 1:
			ret = selfOr(ctest_sub_4D7E50((*nox_object_t)(unit.ptr(0))), unit.addr(0))
		case 2:
			ret = ctest_sub_4D7EA0()
		case 3:
			ret = ctest_sub_409E70(flags)
		default:
			ret = ctest_sub_409EF0(flags)
		}
		// (The values of the interesting units, of the units of players.)
		for _, ud := range uds {
			res = append(res, ud[248:264].clone())
		}
		res = append(res, ret, settings.u32(0), updated.u32(0), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "b455b4dd7f5c0d86076c1389b166a4e59792da4e", hashResults(res...))
}
