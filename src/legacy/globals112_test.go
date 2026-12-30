package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the cancels of the duration spells (of their casters, of the
// targets of players, and of the plasma and chain lightning of items). The expected values are
// those of the original C code.

func TestDurSpellsCancel(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	// (The sends of the server, of the game, to the messages.)
	s.NetSendPacketXxx = Nox_xxx_netSendPacket_4E5030
	t.Cleanup(func() { s.Spells.Dur.List = nil })
	// (Of no rays but the plasma, and the chain lightning of no subs.)
	sids := []uint32{1, 2, 43, 59, 59, 75}
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		// The casters (of no players) and targets (of players, or not).
		var objs testMems
		for i := 0; i < 3; i++ {
			o := newObject(t)
			setObjServer(t, o, s)
			o.set32(8, []uint32{0, 2, 0x10}[r.IntN(3)])
			o.set32(36, uint32(r.IntN(0x10000)))
			o.set16(124, uint16(r.IntN(256)))
			objs = append(objs, o)
		}
		var targets testMems
		for i := 0; i < 2; i++ {
			o := newObject(t)
			setObjServer(t, o, s)
			o.set32(8, []uint32{0, 4, 2, 0xFFFFFFFB, 6, 5, r.Uint32()}[r.IntN(7)])
			o.set32(36, uint32(r.IntN(0x10000)))
			targets = append(targets, o)
		}
		// The list (of 120 bytes, of the next at 116), of its spells (at 4), levels (at 8), casters
		// (at 16), targets (at 48), and flags (at 88).
		var list testMems
		for i, n := 0, r.IntN(6); i < n; i++ {
			d := newCmem(t, 120)
			d.set32(4, sids[r.IntN(len(sids))])
			d.set32(8, uint32(r.IntN(6)))
			if r.IntN(6) != 0 {
				d.setPtr(16, objs[r.IntN(len(objs))])
			}
			if r.IntN(2) == 0 {
				d.setPtr(48, targets[r.IntN(len(targets))])
			}
			d.set32(88, r.Uint32()&^1)
			if len(list) > 0 {
				list[len(list)-1].setPtr(116, d)
			}
			list = append(list, d)
		}
		s.Spells.Dur.List = nil
		if len(list) > 0 {
			s.Spells.Dur.List = (*server.DurSpell)(list[0].ptr(0))
		}
		a1 := objs[r.IntN(len(objs))]
		var ret any
		switch r.IntN(3) {
		case 0:
			ret = ctest_nox_xxx_playerCancelSpells_4FEAE0((*nox_object_t)(a1.ptr(0)))
		case 1:
			ret = ctest_sub_4FCEB0(int32([]int{0, 1, 1, 2}[r.IntN(4)]))
		default:
			// An item (of the class 0x1000, of the flags of the plasma and the chain lightning).
			a2 := newObject(t)
			a2.set32(8, []uint32{0, 0x1000, 0x1000, r.Uint32()}[r.IntN(4)])
			a2.set32(12, []uint32{0, 0x40000, 0x4000000, 0x4040000, r.Uint32()}[r.IntN(5)])
			ctest_sub_4FEB60((*nox_object_t)(intPtr(a1.addr(0))), (*server.Object)(intPtr(a2.addr(0))))
		}
		var flags []any
		for _, d := range list {
			flags = append(flags, d.u32(88))
		}
		res = append(res, ret, flags, net.sent())
	}
	require.Equal(t, "887c01d4ba5c6762a3c25017df346efb16d57f51", hashResults(res...))
}
