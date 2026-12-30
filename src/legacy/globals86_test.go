package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that take spells and guides (at random, of tables of them) from
// players, and send them. The expected values are those of the original C code.

func TestTakeSpellsGuides(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	net := newTestNet(t)
	// Tables (of ids and values, of 12 bytes) at 207108 and 207796: not loaded for the tests.
	tables := []cmem{cmemmap(0x587000, 207108, 12*16).restored(t), cmemmap(0x587000, 207796, 12*16).restored(t)}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		// (Of a state of the random values, of the draws before.)
		for i, n := 0, r.IntN(64); i < n; i++ {
			s.Rand.Logic.IntClamp(0, 1)
		}
		for _, tb := range tables {
			for i := range tb {
				tb[i] = 0
			}
			for i, n := 0, r.IntN(15); i < n; i++ {
				tb.set32(12*i, uint32([]int{1, 9, 27, 34, 40, 41, 137, r.IntN(45), r.IntN(140)}[r.IntN(9)]))
				tb.set32(12*i+4, []uint32{0, 1, 1, 0x1000000, r.Uint32()}[r.IntN(5)])
				tb.set32(12*i+8, r.Uint32())
			}
		}
		// A player (of a class at 2251, spells at 3696, and guides at 4244), of a unit.
		s.Players.ResetAll()
		pi := cmemAt(s.Players.NewRaw(100+r.IntN(4)).C(), 4800)
		pi.set8(2251, uint8([]int{0, 1, 2, 3}[r.IntN(4)]))
		// (Of the bytes around the index of the player at 2064.)
		pi.set8(2063, uint8(r.Uint32()))
		pi.set8(2065, uint8(r.Uint32()))
		for i := 0; i < 137; i++ {
			pi.set32(3696+4*i, []uint32{0, 0, 1, 2, r.Uint32()}[r.IntN(5)])
		}
		// (And the one past the guides; of values of high bytes, or not.)
		for i := 0; i < 42; i++ {
			pi.set32(4244+4*i, []uint32{0, 1, 1, 2, r.Uint32()}[r.IntN(5)])
		}
		if r.IntN(4) == 0 {
			// (Of none of them, but the ones past them, or not.)
			for i := 0; i < 137; i++ {
				pi.set32(3696+4*i, 0)
			}
			for i := 1; i < 41; i++ {
				pi.set32(4244+4*i, 0)
			}
		}
		unit, ud := newObject(t), newCmem(t, 300)
		ud.setPtr(276, pi)
		unit.setPtr(748, ud)
		if r.IntN(2) == 0 {
			ctest_sub_54CE00((*server.Object)(intPtr(unit.addr(0))))
		} else {
			ctest_sub_54CEE0((*server.Object)(intPtr(unit.addr(0))))
		}
		res = append(res, pi[3696:3696+4*137].clone(), pi[4244:4244+4*42].clone(), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "f5ea06914196201ab479a4c4565196c4032de292", hashResults(res...))
}
