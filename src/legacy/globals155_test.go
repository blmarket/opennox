package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the reports of the healths and the manas of the players. The
// expected values are those of the original C code.

func TestHealthManaReports(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	t.Cleanup(s.Players.ResetAll)
	small := func(r interface{ IntN(int) int }) uint16 {
		return uint16([]int{0, 5, 9, 10, 11, 100, 0xFFFF, r.IntN(200)}[r.IntN(8)])
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		frame := []uint32{0, 1000, r.Uint32()}[r.IntN(3)]
		s.SetFrame(frame)
		s.SetTickRate([]uint32{0, 1, 30, 32}[r.IntN(4)])
		net.reset(t, r)
		team := r.IntN(2) == 0
		setGameFlags(t, noxflags.GameFlag(map[bool]uint32{false: 0, true: 4096}[team]))
		// The player (of its unit at 2056, and the frames of its reports at 2176 and 2180), and the
		// unit (of its health at 556: the current one at 0, and the max at 4; and its data: of the
		// manas at 4, 6 and 8, the health at 10, and the player at 276).
		s.Players.ResetAll()
		pl := cmemAt(s.Players.NewRaw(100).C(), 4800)
		unit, ud, hp := newObject(t), newCmem(t, 300), newCmem(t, 16)
		unit.set32(8, 4)
		unit.setPtr(748, ud)
		unit.setPtr(556, hp)
		ud.setPtr(276, pl)
		pl.setPtr(2056, unit)
		at := func() uint32 {
			return frame - []uint32{0, 1, 7, 8, 9, 30, r.Uint32()}[r.IntN(7)]
		}
		pl.set32(2176, at())
		pl.set32(2180, at())
		hp.set16(0, small(r))
		hp.set16(4, small(r))
		if team && hp.u16(4) == 0 {
			// (The reports to the teams are of the percents of the healths: of none, they crash.)
			hp.set16(4, 1)
		}
		ud.set16(10, []uint16{hp.u16(0), small(r)}[r.IntN(2)])
		ud.set16(4, small(r))
		ud.set16(6, []uint16{ud.u16(4), small(r)}[r.IntN(2)])
		ud.set16(8, small(r))
		v := ctest_sub_528030(unit.addr(0))
		res = append(res, v, ud[4:12].clone(), pl.u32(2176), pl.u32(2180), nl.take(), net.sent())
	}
	require.Equal(t, "3f312b728210816ca20e19368958b5978381752a", hashResults(res...))
}
