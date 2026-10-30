package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Unit tests of C functions of the winners of the deathmatches (of the lowest and the highest
// scores) and the checks of the victories. The expected values are those of the original C code.

func TestDeathmatchWinnersVictories(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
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
	t.Cleanup(s.Players.ResetAll)
	// The tables of the modes (at 4704) and of their limits (at 3488).
	modes := cmemmap(0x587000, 4704, 4*6).restored(t)
	limits := cmemmap(0x5D4594, 3488, 2*6).restored(t)
	for i, m := range []uint32{0x10, 0x20, 0x40, 0x100, 0x400, 0x1000} {
		modes.set32(4*i, m)
	}
	var res []any
	for seed := uint64(0); seed < 4000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		setGameFlags(t, noxflags.GameFlag([]uint32{0x400, 0x400, 0x400, 0x200, 0x600, 0x10, 0x20, 0x40, 0x100, 0x1000, 0x110, 0, r.Uint32() & 0x17F0}[r.IntN(13)]))
		// The limits (of the modes, of 16 bits).
		lim := []uint16{0, 1, 2, 5, 0x7FFF, 0x8000, 0xFFFF, uint16(r.IntN(10))}
		for i := 0; i < 6; i++ {
			limits.set16(2*i, lim[r.IntN(len(lim))])
		}
		// (The limit of the mode of the flags: of the index of the flags of 0x17F0 in the table, or
		// 0.)
		mode := 0
		for i := 5; i >= 0; i-- {
			if modes.u32(4*i) == uint32(noxflags.GetGame())&0x17F0 {
				mode = i
			}
		}
		limit := uint32(limits.u16(2 * mode))
		// scores are scores (of the signed compares, of the bounds and about the limit).
		scores := []uint32{0, 0, 1, 2, 3, limit - 1, limit, limit + 1, 0xFFFFFFFF, 0x80000000, 0x7FFFFFFF, uint32(r.IntN(8)), r.Uint32()}
		score := func() uint32 { return scores[r.IntN(len(scores))] }
		// The teams (of their scores at 52, their ids at 57), active or not (or none active, or a
		// single one: of the bounds of the scores, of no ties of the first).
		active := []int{-1, 1 + r.IntN(len(teams)-1), 0, 0, 0, 0}[r.IntN(6)]
		for i, m := range teams {
			m.set32(52, score())
			m[57] = uint8(r.IntN(4))
			m[58] = uint8(i)
			m.set32(64, []uint32{0, 1, 1}[r.IntN(3)])
			if active != 0 {
				m.set32(64, uint32(bool2int(i == active)))
			}
			m.set32(72, 0)
		}
		// The players (of their flags at 3680 and their scores at 2136 and 2140), of their units (of
		// their classes, net codes at 36, and teams at 52).
		s.Players.ResetAll()
		var mems testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			u := newObject(t)
			setObjServer(t, u, s)
			u.set32(8, []uint32{4, 4, 4, 0, 0x404}[r.IntN(5)])
			u.set32(36, uint32(r.IntN(0x10000)))
			u[52] = uint8([]int{0, 0, 1, 1, 2, r.IntN(4), r.IntN(256)}[r.IntN(7)])
			ud := newCmem(t, 2200)
			ud.setPtr(276, pl)
			u.setPtr(748, ud)
			pl.setPtr(2056, u)
			pl.set32(3680, []uint32{0, 0, 1, 0x20, 0x21, r.Uint32()}[r.IntN(6)])
			pl.set32(2136, score())
			pl.set32(2140, score())
			mems = append(mems, u)
		}
		// (Of the class of the messages full, or not: of the sends failed.)
		if r.IntN(5) == 0 {
			for c := alloc.AsClass(unsafe.Pointer(uintptr(net.cls.u32(0)))); c.NewObject() != nil; {
			}
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			ret = mems.ref(uint32(ctest_sub_5095E0()))
		case 1:
			ret = mems.ref(uint32(ctest_sub_5098A0()))
		default:
			ctest_nox_server_checkVictory_509A60()
		}
		res = append(res, ret, uint32(noxflags.GetGame()), net.sent())
	}
	require.Equal(t, "2d7e9f91c946bba35f6cff9622a6f50e10f06af8", hashResults(res...))
}
