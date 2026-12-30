package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the sorts of the pixels, the allowed armors, and the fits of the
// summons. The expected values are those of the original C code.

func TestPixelsArmorsSummons(t *testing.T) {
	s := newTestServer(t)
	names := []string{"LeatherArmor", "StreetShirt", "StreetPants", "SteelHelm", "WizardRobe", "SteelShield", "WoodenShield", "Sword"}
	setTestTypes(t, s, names...)
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipArmor_415AB0()
	// (Of the grid of 2 by 2, and the cells past it.)
	grid := cmemmap(0x5D4594, 1321180, 48).restored(t)
	// A table (of 4 cells, of 8 bytes) at 184456: not loaded for the tests.
	cells := cmemmap(0x587000, 184456, 32).restored(t)
	// The 4 slots of the summons (of 32 bytes at 1321052: of their uses at 8, cells at 12, sizes at
	// 20, and indexes at 24).
	slots := cmemmap(0x5D4594, 1321052, 32*4).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		var ret any
		switch r.IntN(3) {
		case 0:
			n := []int{0, 1, 2, 3, 5, 16, r.IntN(40)}[r.IntN(7)]
			pix := newCmem(t, 4*n+4)
			for i := 0; i < n; i++ {
				pix.set32(4*i, []uint32{0, 1, 0x80000000, 0xFFFFFFFF, r.Uint32(), uint32(r.IntN(8))}[r.IntN(6)])
			}
			pix.set32(4*n, 0xEEEEEEEE)
			ctest_sub_48C580((*pixel8888)(pix.ptr(0)), int32(n))
			ret = pix.clone()
		case 1:
			// (Of the types of the armors allowed, or not.)
			for _, n := range names {
				s.Types.ByID(n).SetAllowed(r.IntN(3) != 0)
			}
			ret = ctest_sub_453710()
		default:
			for i := 0; i < 12; i++ {
				grid.set32(4*i, []uint32{0, 0, 0, 1, 0x1000000, r.Uint32()}[r.IntN(6)])
			}
			for i := 0; i < 8; i++ {
				cells.set32(4*i, uint32(r.IntN(2)))
			}
			for i := 0; i < 4; i++ {
				sl := slots[32*i : 32*(i+1)]
				for k := range sl {
					sl[k] = uint8(r.Uint32())
				}
				sl.set32(8, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
				sl.set8(20, uint8([]int{0, 1, 2, 3, 4, 4}[r.IntN(6)]))
				sl.set32(24, uint32(i))
			}
			p := ctest_sub_4C2F70()
			// (Of the slots in the grid as refs: their addresses are of the build.)
			var words []uint32
			for i := 0; i < 12; i++ {
				words = append(words, testMems{slots}.ref(grid.u32(4*i)))
			}
			ret = []any{p == nil, words, slots.clone()}
		}
		res = append(res, ret)
	}
	require.Equal(t, "6e470413473a466552acbcef5cb515c82af7c557", hashResults(res...))
}
