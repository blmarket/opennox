package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of tables of the client (of 32 entries of ids), kinds of items and
// objects (armors and game balls), players that can talk, and resets of the quests of players.
// The expected values are those of the original C code.

func TestPlayersQuestsKinds(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "GameBall", "StreetSneakers", "StreetPants", "StreetShirt", "LeatherBoots")
	// (The armors of the types, of the server.)
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipArmor_415AB0()
	t.Cleanup(s.Players.ResetAll)
	table := cmemmap(0x5D4594, 1200916, 16*32).restored(t)
	ball := cmemmap(0x5D4594, 2491788, 4).restored(t)
	stage := cmemmap(0x587000, 202028, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, []noxflags.GameFlag{0, 2, noxflags.GameFlag(r.Uint32())}[r.IntN(3)])
		for i := range table {
			table[i] = uint8(r.Uint32())
		}
		for i := 0; i < 32; i++ {
			table.set32(16*i, uint32(r.IntN(4)))
			table.set32(16*i+12, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
		}
		ball.set32(0, []uint32{0, 0, 1, 2}[r.IntN(4)])
		stage.set32(0, r.Uint32())
		id := int32(r.IntN(5))
		var ret any
		switch r.IntN(7) {
		case 0:
			ret = ctest_sub_495120(id, int16(r.Uint32()), int16(r.Uint32()))
		case 1:
			out := newCmem(t, 8)
			ret = []any{ctest_sub_495180(id, out.ptr(0), out.ptr(2), out.ptr(4)), out.clone()}
		case 2:
			it := testTradeItem(t, r)
			it.set32(4, uint32(r.IntN(8)))
			ret = ctest_sub_53E2D0(it.addr(0))
		case 3:
			o := newObject(t)
			o.set16(4, uint16(r.IntN(3)))
			ret = ctest_sub_550480((*server.Object)(intPtr(o.addr(0))))
		case 4:
			var p int32
			if r.IntN(4) != 0 {
				pi := newCmem(t, 4000)
				pi.set32(3680, []uint32{0, 8, r.Uint32()}[r.IntN(3)])
				p = pi.addr(0)
			}
			ret = ctest_nox_xxx_playerCanTalkMB_57A160((*server.Player)(intPtr(p)))
		default:
			// Players (of units, or not), of quests of random values.
			s.Players.ResetAll()
			var infos testMems
			var units []unsafe.Pointer
			for i, n := 0, r.IntN(4); i < n; i++ {
				pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				pi.set32(2092, 1)
				for off := 4652; off < 4696; off++ {
					pi[off] = uint8(r.Uint32())
				}
				pi.set32(2056, 0)
				if r.IntN(4) != 0 {
					unit := newObject(t)
					unit.set32(8, 4)
					ud := newCmem(t, 280)
					ud.setPtr(276, pi)
					unit.setPtr(748, ud)
					pi.setPtr(2056, unit)
					units = append(units, unit.ptr(0))
				}
				infos = append(infos, pi)
			}
			if len(units) > 0 && r.IntN(2) == 0 {
				ret = infos.ref(uint32(ctest_sub_4D6000((*nox_object_t)(units[r.IntN(len(units))]))))
			} else if r.IntN(4) == 0 {
				ret = ctest_sub_4D6000(nil)
			} else {
				ret = ctest_sub_4D60B0()
			}
			for _, pi := range infos {
				res = append(res, pi[4652:4696].clone())
			}
		}
		res = append(res, ret, table.clone(), ball.clone())
	}
	require.Equal(t, "ae67b9ade209912ec5960b32c9a9b634931d948d", hashResults(res...))
}
