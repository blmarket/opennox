package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the messages of the lists of the net (of the chats of all the
// players, the sends of clients, and the private messages to players). The expected values are
// those of the original C code.

// testNetList is the net lists of the server, of new lists, until the end of the test.
type testNetList struct{ s *server.Server }

func newTestNetList(t testing.TB, s *server.Server) *testNetList {
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	return &testNetList{s: s}
}

// take are the messages of the lists (of their players and kinds), taken from them.
func (l *testNetList) take() []any {
	var res []any
	for i := ntype.PlayerInd(0); i < 32; i++ {
		for k := netlist.Kind0; k <= netlist.Kind2; k++ {
			if b := l.s.NetList.CopyPacketsA(i, k); len(b) > 0 {
				res = append(res, int(i), int(k), b)
			}
		}
	}
	l.s.NetList.ResetAll()
	return res
}

func TestNetListMessages(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	t.Cleanup(s.Players.ResetAll)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, 1, r.Uint32()}[r.IntN(4)]))
		s.Players.ResetAll()
		// The players (of their units at 2056, of the class 4 and the players at 276 of their data,
		// and of the bits of the players of sub_419E60, or none).
		var units []cmem
		for i, n := 0, r.IntN(4); i < n; i++ {
			pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			if r.IntN(4) == 0 {
				continue
			}
			u := newObject(t)
			u.set32(8, 4)
			ud := newCmem(t, 280)
			ud.setPtr(276, pl)
			u.setPtr(748, ud)
			pl.setPtr(2056, u)
			s.Players.SetXxx((*server.Object)(u.ptr(0)), int32(r.IntN(3)/2))
			units = append(units, u)
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			ret = ctest_nox_xxx_destroyEveryChatMB_528D60()
		case 1:
			// (Of the kind 0 of the host only, for the flag 1: of no lists of the others.)
			a1 := int32([]uint32{0, 1, 3, 31, 255, 0x80, 0x81, 256}[r.IntN(8)])
			if noxflags.HasGame(1) {
				a1 = 31
			}
			data := newCmem(t, 40)
			for i := range data {
				data[i] = uint8(r.Uint32())
			}
			ret = ctest_nox_xxx_netClientSend2_4E53C0(a1, data.ptr(0), int32([]int{0, 1, 5, 40}[r.IntN(4)]), int32(r.IntN(100)), int32(r.IntN(3)))
		default:
			// A unit (of a player, or not), and a message (of up to 48 bytes, or more), or none.
			var a1 cmem
			if len(units) > 0 && r.IntN(4) != 0 {
				a1 = units[r.IntN(len(units))]
			} else {
				a1 = newObject(t)
				a1.set32(8, []uint32{0, 2, 1}[r.IntN(3)])
			}
			msg := newCmem(t, 64)
			for i := range msg {
				msg[i] = uint8(1 + r.IntN(255))
			}
			msg[[]int{0, 1, 5, 47, 48, 49, 60}[r.IntN(7)]] = 0
			p1, p2 := a1.ptr(0), msg.ptr(0)
			if r.IntN(10) == 0 {
				p1 = nil
			}
			if r.IntN(10) == 0 {
				p2 = nil
			}
			ctest_nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), p2, int8(r.Uint32()))
		}
		res = append(res, ret, nl.take(), net.sent(), net.seqs.clone())
		for _, u := range units {
			s.Players.SetXxx((*server.Object)(u.ptr(0)), 0)
		}
	}
	require.Equal(t, "1b115e2bef455b20cee65d73e1610c87fdef1544", hashResults(res...))
}
