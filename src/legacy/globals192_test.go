package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the checks of the joins of the players. The expected values are
// those of the original C code.

func TestPlayerJoinChecks(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	oldPlay := noxflags.GetGamePlay()
	t.Cleanup(func() {
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(oldPlay)
	})
	teams := make([]cmem, len(s.Teams.Arr))
	saved := make([][]byte, len(teams))
	for i := range teams {
		teams[i] = cmemAt(unsafe.Pointer(&s.Teams.Arr[i]), 80)
		saved[i] = teams[i].clone()
	}
	t.Cleanup(func() {
		for i, m := range teams {
			copy(m, saved[i])
		}
	})
	// The settings (of 4 of 58 bytes at 371380, of the index at 371688, and the ones at 371516),
	// the flag at 3508, the frame at 3520, and the count at 526276.
	settings := cmemmap(0x5D4594, 371380, 58*4).restored(t)
	ind := cmemmap(0x5D4594, 371688, 4).restored(t)
	flag := cmemmap(0x5D4594, 3508, 4).restored(t)
	frame := cmemmap(0x5D4594, 3520, 4).restored(t)
	count := cvar(ctestvar_dword_5d4594_526276()).restored(t)
	var res []any
	for seed := uint64(0); seed < 4000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetTickRate(uint32([]int{1, 30}[r.IntN(2)]))
		s.SetFrame(r.Uint32())
		// The flags of the game (of each of the ones of the checks), and of the gameplay 4.
		var gf uint32
		for _, f := range []uint32{0x10, 0x20, 0x40, 0x80, 0x400, 0x8000} {
			if r.IntN(3) == 0 {
				gf |= f
			}
		}
		if r.IntN(6) == 0 {
			gf |= 0x1000
		}
		setGameFlags(t, noxflags.GameFlag(gf))
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(noxflags.GameplayFlag([]uint32{0, 4}[r.IntN(2)]))
		for i := range settings {
			settings[i] = uint8(r.Uint32())
		}
		ind.set32(0, uint32(r.IntN(4)))
		settings[371516-371380+52] = uint8([]int{0, 1, 2, 3, 3, 3, 4, r.IntN(256)}[r.IntN(8)])
		for i := 0; i < 4; i++ {
			settings[58*i+53] = []uint8{0, 0x80, uint8(r.Uint32())}[r.IntN(3)]
		}
		flag.set32(0, []uint32{0, 1}[r.IntN(2)])
		// (Of the frames of 20 seconds at most, or more.)
		d := []uint32{0, 20, 21, 600, 601, r.Uint32()}[r.IntN(6)]
		frame.set32(0, s.Frame()-d)
		count.set32(0, []uint32{0, 1, 2, 3, 5, 0xFFFFFFFF}[r.IntN(6)])
		// The teams (of their values at 60), active or not (or of few active: of counts of the
		// teams of 0 to 3, about the limits).
		few := r.IntN(2) == 0
		for i, m := range teams {
			m[57] = uint8(r.IntN(4))
			m[58] = uint8(i)
			m.set32(60, []uint32{0, 0, 1, 2, 3}[r.IntN(5)])
			m.set32(64, []uint32{0, 1, 1}[r.IntN(3)])
			if few {
				m.set32(64, 0)
			}
		}
		if few {
			for k, n := 0, r.IntN(4); k < n; k++ {
				m := teams[1+r.IntN(len(teams)-1)]
				m.set32(60, uint32(1+r.IntN(3)))
				m.set32(64, 1)
			}
		}
		// The players (of their flags at 3680, indexes at 2064, teams at 2068 and lives at 2140).
		s.Players.ResetAll()
		var pls []cmem
		for i, n := 0, r.IntN(9); i < n; i++ {
			pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			pl.set32(3680, []uint32{0, 0, 0x100, 1, 0x101, r.Uint32()}[r.IntN(6)])
			pl.set32(2068, []uint32{0, 1, 2, 3, 7, 7, r.Uint32()}[r.IntN(7)])
			pl.set32(2140, []uint32{0, 0, 1, 0xFFFFFFFF, r.Uint32()}[r.IntN(5)])
			pls = append(pls, pl)
		}
		var pl unsafe.Pointer
		if len(pls) > 0 && r.IntN(8) != 0 {
			pl = pls[r.IntN(len(pls))].ptr(0)
		}
		res = append(res, ctest_sub_40AA70((*nox_playerInfo)(pl)))
	}
	require.Equal(t, "9db6e467377d48a963dc42e332ab806ee9cdabe2", hashResults(res...))
}
