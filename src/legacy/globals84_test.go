package legacy

import (
	"encoding/binary"
	"runtime"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions that fit summons in a grid, set the modes of teams of the client, find
// drawables in tables, and send teams. The expected values are those of the original C code.

func TestGridsModesTablesTeams(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	net := newTestNet(t)
	// (Of the grid of 2 by 2, and the cells past it.)
	grid := cmemmap(0x5D4594, 1321180, 48).restored(t)
	// A table (of 4 cells, of 8 bytes) at 184456: not loaded for the tests.
	cells := cmemmap(0x587000, 184456, 32).restored(t)
	modes := cmemmap(0x5D4594, 1090128, 4).restored(t)
	// (Of 2 tables of 96 drawables, the first of a count at 1304308.)
	draws := cmemmap(0x5D4594, 1303540, 4*192+4).restored(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 512, r.Uint32()}[r.IntN(3)]))
		for _, m := range []cmem{modes} {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		for i := 0; i < 12; i++ {
			grid.set32(4*i, []uint32{0, 0, 0, 1, 0x1000000, r.Uint32()}[r.IntN(6)])
		}
		for i := 0; i < 8; i++ {
			cells.set32(4*i, uint32(r.IntN(2)))
		}
		for i := 0; i < 192; i++ {
			draws.set32(4*i, uint32(r.IntN(400)))
		}
		draws.set32(4*192, []uint32{0, 1, 5, 96, 0x80000000}[r.IntN(5)])
		size := uint32([]int{0, 1, 2, 3, 4, 4}[r.IntN(6)])
		var ret any
		switch r.IntN(7) {
		case 0:
			// (Or of a cell of an overflowing column, of no cells.)
			a1 := newCmem(t, 8)
			a1.set32(0, []uint32{0, 1, 0x7FFFFFFF}[r.IntN(3)])
			a1.set32(4, uint32(r.IntN(2)))
			ret = ctest_sub_4C30C0(a1.ptr(0), int32(size))
		case 1:
			// (Or of a cell of an overflowing column, of no cells.)
			a1 := newCmem(t, 8)
			a1.set32(0, []uint32{0, 1, 0x7FFFFFFF}[r.IntN(3)])
			a1.set32(4, uint32(r.IntN(2)))
			ret = ctest_sub_4C3030(a1.ptr(0), int32(size), int32(r.Uint32()))
		case 2:
			// A summon (of a cell at 12, and a size at 20).
			a1 := newCmem(t, 24)
			for i := range a1 {
				a1[i] = uint8(r.Uint32())
			}
			a1.set8(20, uint8(size))
			ret = []any{ctest_sub_4C2FD0(a1.addr(0)), a1.clone()}
			// (The cells of the summon are of its pointer.)
			for i := 0; i < 12; i++ {
				if grid.u32(4*i) == uint32(a1.addr(0)) {
					grid.set32(4*i, 0xA1A1A1A1)
				}
			}
		case 3:
			ret = ctest_sub_4705F0(int8(r.IntN(4)), int8(r.IntN(4)), int16(r.Uint32()))
		case 4:
			// (Of a drawable of the tables, or the first of the counted ones, or the one past them, or
			// of the count.)
			a1 := uint32(r.IntN(400))
			switch cnt := draws.u32(4 * 192); r.IntN(5) {
			case 0:
				a1 = draws.u32(0)
			case 1:
				if cnt < 96 {
					a1 = draws.u32(4 * int(cnt))
				}
			case 2:
				a1 = cnt
			}
			ret = ctest_sub_49C520((*nox_drawable)(unsafe.Pointer(uintptr(a1))))
		default:
			// A team (of a name, and fields at 52), or none, sent to a player.
			team := newCmem(t, 72)
			for i := range team {
				team[i] = uint8(r.Uint32())
			}
			n := r.IntN(25)
			for i := 0; i < 26; i++ {
				if i >= n {
					team.set16(2*i, 0)
				} else if team.u16(2*i) == 0 {
					team.set16(2*i, 'a')
				}
			}
			if r.IntN(8) == 0 {
				ctest_sub_4197C0(nil, int32(r.IntN(4)))
			} else {
				ctest_sub_4197C0(team.ptr(0), int32([]int{0, 1, 31, 159}[r.IntN(4)]))
			}
		}
		res = append(res, ret, grid.clone(), modes.clone(), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "2f6616876901ee481a4cbdaa2f8687ed681609cd", hashResults(res...))
}

func TestTeamPacketGoSliceLimitAndOwnership(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	net := newTestNet(t)

	resetTestServer(s)
	net.reset(t, newTestRand(1))
	net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
	setGameFlags(t, noxflags.GameFlag(512))

	// Name of 66 UTF-16 chars => 2*66 + 18 = 150 bytes (exact limit, accepted).
	team := newCmem(t, 256)
	for i := 0; i < 66; i++ {
		team.set16(2*i, uint16('A'+(i%26)))
	}
	team.set16(2*66, 0)
	// Team struct fields sit past the 52-byte name in normal teams, but sub_4197C0 reads
	// asTeamP(p) directly while measuring wcslen from p.
	ctest_sub_4197C0(team.ptr(0), 1)
	sentBefore := net.sent()
	require.Len(t, sentBefore, 9)
	pktData := sentBefore[2].([]byte)
	require.Len(t, pktData, 150)
	require.Equal(t, uint16(196), binary.LittleEndian.Uint16(pktData[0:2]))
	require.Equal(t, byte(1), pktData[14])
	require.Equal(t, byte(66), pktData[15])

	// Mutate the source team buffer and force GC; queued packet must keep its copy.
	expected := append([]byte(nil), pktData...)
	for i := range team {
		team[i] = 0x55
	}
	runtime.GC()
	sentAfter := net.sent()
	require.Len(t, sentAfter, 9)
	require.Equal(t, expected, sentAfter[2].([]byte))

	// Name of 67 UTF-16 chars => 2*67 + 18 = 152 bytes (> 150 limit, rejected).
	net.reset(t, newTestRand(2))
	net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
	for i := 0; i < 67; i++ {
		team.set16(2*i, uint16('a'+(i%26)))
	}
	team.set16(2*67, 0)
	ctest_sub_4197C0(team.ptr(0), 1)
	require.Empty(t, net.sent())
}
