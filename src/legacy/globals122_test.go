package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the saves of the player of the client, and the lines printed to all
// the players. The expected values are those of the original C code.

func TestNetSavePrintLines(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	code := cvar(ctestvar_nox_player_netCode_85319C()).restored(t)
	t.Cleanup(s.Players.ResetAll)
	var res []any
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
		code.set32(0, r.Uint32())
		// The players (of their units at 2056, of the players at 276 of their data, and of the
		// bits of the players of sub_419E60), or none.
		s.Players.ResetAll()
		var units []cmem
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
			if u.u32(8) == 4 {
				s.Players.SetXxx((*server.Object)(u.ptr(0)), int32(r.IntN(3)/2))
			}
			units = append(units, u)
		}
		var ret any
		if r.IntN(3) == 0 {
			ret = ctest_nox_xxx_netSavePlayer_41CE00()
		} else {
			// A line (of up to 48 bytes, or more).
			msg := newCmem(t, 64)
			for i := range msg {
				msg[i] = uint8(1 + r.IntN(255))
			}
			msg[[]int{0, 1, 5, 47, 48, 49, 60}[r.IntN(7)]] = 0
			ret = testMems(units).ref(uint32(ctest_nox_xxx_netPrintLineToAll_4DA390(msg.ptr(0))))
		}
		res = append(res, ret, nl.take(), net.sent(), net.seqs.clone())
		for _, u := range units {
			if u.u32(8) == 4 {
				s.Players.SetXxx((*server.Object)(u.ptr(0)), 0)
			}
		}
	}
	require.Equal(t, "170ee590b181bf00183aa464adb1d244b49db279", hashResults(res...))
}
