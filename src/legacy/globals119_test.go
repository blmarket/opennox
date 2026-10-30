package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the messages of the new players (of all the players, and their
// items) to a player. The expected values are those of the original C code.

func TestNewPlayerSendAllPlayers(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	setTestTypes(t, s, "Wolf", "Flag")
	flag := cvar(ctestvar_dword_5d4594_1563276()).restored(t)
	t.Cleanup(s.Players.ResetAll)
	render := noxflags.HasEngine(noxflags.EngineNoRendering)
	t.Cleanup(func() {
		if render {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
		}
	})
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		// (Of room for the messages: the C code kicks players for more, using a freed message.)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		flag.set32(0, []uint32{0, 0, 1, 2}[r.IntN(4)])
		if r.IntN(2) == 0 {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
		}
		// The players (of the fields of the messages, of names of 9 to 12 bytes: the C code sends
		// the bytes past shorter ones, of its stack), of units of items, or none.
		s.Players.ResetAll()
		for i, n := 0, r.IntN(4); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			for _, off := range []int{0, 4, 2060, 2136, 2140, 2152, 2156, 3680} {
				pi.set32(off, r.Uint32())
			}
			pi.set32(3676, uint32(r.IntN(5)))
			for k := 0; k < 97; k++ {
				pi[2185+k] = uint8(r.Uint32())
			}
			name := pi[2096 : 2096+13]
			for k := range name {
				name[k] = 0
			}
			for k, m := 0, 9+r.IntN(4); k < m; k++ {
				name[k] = uint8('a' + r.IntN(26))
			}
			// (Of the index, or 31 for the last: the nexts of the players are past their indices.)
			if i == n-1 && r.IntN(4) == 0 {
				pi[2064] = 31
			}
			pi.set32(2056, 0)
			if r.IntN(3) != 0 {
				unit := testUnit(t, r)
				var inv testMems
				for j, m := 0, r.IntN(3); j < m; j++ {
					it := testTradeItem(t, r)
					it.set32(4, uint32(r.IntN(3)))
					it.set32(16, []uint32{0, 0x100, r.Uint32()}[r.IntN(3)])
					it.setPtr(492, unit)
					inv = append(inv, it)
				}
				h, _ := linkList(inv, 496, -1)
				unit.set32(504, h)
				pi.setPtr(2056, unit)
			}
		}
		a1 := int32([]uint32{0, 1, 2, 31, 255, 0x81}[r.IntN(6)])
		ret := ctest_nox_xxx_newPlayerSendAllPlayers_4DE300(a1) != nil
		res = append(res, ret, flag.u32(0), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "c8c54f032ddbae624108c6248401bbde7784f72b", hashResults(res...))
}
