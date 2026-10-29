package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions that check the warps of quests (of the players ready, of their
// stages), and count the players (not eliminated) or teams (of such players). The expected values
// are those of the original C code.

func TestQuestWarpsPlayers(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	render := noxflags.HasEngine(noxflags.EngineNoRendering)
	oldPlay := noxflags.GetGamePlay()
	t.Cleanup(func() {
		if render {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
		}
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(oldPlay)
	})
	var allow bool
	var lvls []int
	oldAllow, oldNext := Nox_server_questAllowDefault, Nox_server_questNextStageThreshold_4D74F0
	Nox_server_questAllowDefault = func() bool { return allow }
	Nox_server_questNextStageThreshold_4D74F0 = func(lvl int) int {
		lvls = append(lvls, lvl)
		return lvl + 2
	}
	t.Cleanup(func() {
		Nox_server_questAllowDefault, Nox_server_questNextStageThreshold_4D74F0 = oldAllow, oldNext
	})
	stage := cmemmap(0x587000, 202028, 4).restored(t)
	teams := make([]cmem, len(s.Teams.Arr))
	for i := range teams {
		teams[i] = cmemAt(unsafe.Pointer(&s.Teams.Arr[i]), 80)
	}
	saved := make([][]byte, len(teams))
	for i, m := range teams {
		saved[i] = m.clone()
	}
	t.Cleanup(func() {
		for i, m := range teams {
			copy(m, saved[i])
		}
	})
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
		if r.IntN(2) == 0 {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
		}
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(noxflags.GameplayFlag([]uint32{0, 1, 4, 5}[r.IntN(4)]))
		allow = r.IntN(2) == 0
		lvls = lvls[:0]
		stage.set32(0, uint32(r.IntN(8)))
		// Players (active, for the next new player to be another), of units (of values at 316) or
		// not, of values at 4792, flags at 3680, and stages at 4696.
		s.Players.ResetAll()
		var pis []cmem
		for i, n := 0, r.IntN(6); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			pi.set32(2092, 1)
			pi.set8(2064, []uint8{uint8(i), uint8(i), uint8(i), 31}[r.IntN(4)])
			pi.set32(4792, []uint32{0, 1, 1}[r.IntN(3)])
			// (And the byte before it.)
			pi.set8(4791, uint8(r.Uint32()))
			pi.set32(3680, []uint32{0, 1, 0x20, r.Uint32()}[r.IntN(4)])
			pi.set32(4696, uint32(r.IntN(12)))
			pi.set32(2056, 0)
			if r.IntN(4) != 0 {
				unit := newObject(t)
				unit.set32(8, 4)
				ud := newCmem(t, 600)
				ud.setPtr(276, pi)
				ud.set32(316, []uint32{0, 1, 1}[r.IntN(3)])
				// (And the byte before it.)
				ud.set8(315, uint8(r.Uint32()))
				unit.setPtr(748, ud)
				pi.setPtr(2056, unit)
			}
			pis = append(pis, pi)
		}
		for _, pi := range pis {
			if r.IntN(6) == 0 {
				pi.set32(2092, 0)
			}
		}
		// Teams, active or not (of no active ones, or not).
		none := r.IntN(8) == 0
		for i, m := range teams {
			m[58] = uint8(i)
			m.set32(64, []uint32{0, 1}[r.IntN(2)])
			if none {
				m.set32(64, 0)
			}
		}
		var ret any
		if r.IntN(2) == 0 {
			ret = ctest_nox_server_questMaybeWarp_4E8F60()
		} else {
			ret = ctest_sub_40A770()
		}
		res = append(res, ret, append([]int(nil), lvls...))
	}
	require.Equal(t, "19ad42d53d1aabdc1648bf7419d006f198f06ff4", hashResults(res...))
}
