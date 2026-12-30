package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that report team bases, walls, and the units of players to players, as
// important messages. The expected values are those of the original C code.

func TestNetReportWalls(t *testing.T) {
	s := newTestServer(t)
	setGameFlags(t, 0)
	net := newTestNet(t)
	setTestTypes(t, s, "Wolf", "TeamBase")
	base := cmemmap(0x5D4594, 1556320, 4).restored(t)
	t.Cleanup(s.Players.ResetAll)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		// (Of room for the messages: the C code kicks players for more, using a freed message.)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		base.set32(0, []uint32{0, 0, 1, 2}[r.IntN(4)])
		// Players, of units (of the players) or none.
		s.Players.ResetAll()
		var units testMems
		for i, n := 0, r.IntN(6); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			unit := testUnit(t, r)
			unit.set32(4, r.Uint32())
			unit.set32(36, []uint32{uint32(100 + i), r.Uint32()}[r.IntN(2)])
			ud := cmemAt(unsafe.Pointer(uintptr(unit.u32(748))), 400)
			ud.setPtr(276, pi)
			ud.set32(260, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			pi.set32(2056, 0)
			if r.IntN(4) != 0 {
				pi.setPtr(2056, unit)
			}
			units = append(units, unit)
		}
		wall := newCmem(t, 16)
		wall.set32(8, r.Uint32())
		a1 := int32([]uint32{255, 0, 1, 3, 0x81}[r.IntN(5)])
		var ret any
		switch r.IntN(5) {
		case 0:
			item := testTradeItem(t, r)
			item.set32(4, uint32(r.IntN(3)))
			ret = ctest_nox_xxx_netReportTeamBase_4D92D0(a1, item.addr(0))
		case 1:
			// (Of 32 for all of the units of players.)
			if r.IntN(2) == 0 {
				a1 = 32
			}
			ret = ctest_nox_xxx_wallSendDestroyed_4DF0A0((*server.Wall)(intPtr(wall.addr(0))), a1)
		case 2:
			pi := newCmem(t, 4800)
			pi.set32(2060, []uint32{100, 101, r.Uint32()}[r.IntN(3)])
			pi.set8(2064, uint8([]int{0, 1, 2, 3, 31}[r.IntN(5)]))
			ret = ctest_nox_xxx_sendAllPlayerIDs_4DE270((*server.Player)(intPtr(pi.addr(0))))
		case 3:
			ret = ctest_sub_4DF120((*server.Wall)(wall.ptr(0)))
		default:
			ret = ctest_sub_4DF180((*server.Wall)(wall.ptr(0)))
		}
		res = append(res, ret, base.u32(0), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "4f73f6fc15ac3e2f909c308c15c1239255dbf9b6", hashResults(res...))
}
