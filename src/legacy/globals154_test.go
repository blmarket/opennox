package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the removes of the armors and the slots of the players, and the
// timeouts of the players. The expected values are those of the original C code.

func TestArmorsSlotsTimeouts(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	t.Cleanup(s.Players.ResetAll)
	setTestTypes(t, s, "Sword", "LeatherArmor", "StreetShirt", "StreetPants", "StreetSneakers", "SteelHelm")
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipArmor_415AB0()
	var types []uint16
	for _, n := range []string{"Sword", "LeatherArmor", "StreetShirt", "StreetPants", "StreetSneakers", "SteelHelm"} {
		types = append(types, uint16(s.Types.IndByID(n)))
	}
	times := cmemmap(0x5D4594, 1556172, 4*32).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		frame := []uint32{0, 1000, r.Uint32()}[r.IntN(3)]
		s.SetFrame(frame)
		s.SetTickRate([]uint32{0, 1, 30}[r.IntN(3)])
		s.Rand.Logic.Reset(r.IntN(1 << 30))
		net.reset(t, r)
		testDeleted = nil
		var ret any
		switch r.IntN(3) {
		case 0:
			// The unit (of its items at 504, of their next at 496), of the items (of their types at
			// 4, classes at 8, and flags at 16).
			unit := newObject(t)
			var items testMems
			for i, n := 0, r.IntN(6); i < n; i++ {
				it := newObject(t)
				it.set16(4, types[r.IntN(len(types))])
				it.set32(8, []uint32{0, 0x2000000, 0x2000000, r.Uint32()}[r.IntN(4)])
				it.set32(16, []uint32{0, 0x100, 0x100, r.Uint32()}[r.IntN(4)])
				items = append(items, it)
			}
			if len(items) != 0 {
				h, _ := linkList(items, 496, -1)
				unit.set32(504, h)
			}
			ctest_sub_54CD30((*server.Object)(intPtr(unit.addr(0))))
			var deleted []uint32
			for _, p := range testDeleted {
				deleted = append(deleted, items.ref(uint32(p)))
			}
			ret = deleted
		case 1:
			// The unit (of its player of its data at 276: of its class at 2251, the index at 2064,
			// and the slots at 3696).
			unit, ud, pl := newObject(t), newCmem(t, 300), newCmem(t, 3720)
			unit.setPtr(748, ud)
			ud.setPtr(276, pl)
			pl[2251] = []uint8{0, 0, 0, 1, 2}[r.IntN(5)]
			pl[2064] = uint8([]int{0, 1, 31}[r.IntN(3)])
			for i := 0; i < 6; i++ {
				pl.set32(3696+4*i, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			}
			ret = []any{ctest_sub_54CFB0((*server.Object)(intPtr(unit.addr(0)))), pl[3696:3720].clone()}
		default:
			// The players (of their fields at 2092 and 4792, and their units at 2056, of their data),
			// and the times of the players.
			s.Players.ResetAll()
			var uds testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				pl.set32(2092, []uint32{0, 1}[r.IntN(2)])
				pl.set32(4792, []uint32{0, 1, 2}[r.IntN(3)])
				pl.set32(2056, 0)
				if r.IntN(4) != 0 {
					u, ud := newObject(t), newCmem(t, 600)
					for k := range ud {
						ud[k] = uint8(r.Uint32())
					}
					// (Of players, of their players at 276 of the data: for the next units.)
					u.set32(8, 4)
					ud.setPtr(276, pl)
					u.setPtr(748, ud)
					pl.setPtr(2056, u)
					uds = append(uds, ud)
				}
			}
			for i := 0; i < 32; i++ {
				times.set32(4*i, []uint32{0, frame, frame - 1, frame - 30, frame - 31, frame - 901, r.Uint32()}[r.IntN(7)])
			}
			v := ctest_sub_4D7A80()
			var words []any
			for _, ud := range uds {
				words = append(words, ud[300:560].clone())
			}
			ret = []any{v, times.clone(), words}
		}
		res = append(res, ret, nl.take(), net.sent())
	}
	require.Equal(t, "4d904e5fd9c42186d38b428d3aa46e45e774c932", hashResults(res...))
}
