package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that test the enchantments of the items of inventories (of a table of
// modifiers), disengage effects (and play their sounds), and play the sounds of materials. The
// expected values are those of the original C code.

func TestEnchantsDisengageSounds(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	// A table (of modifiers and enchantments, of 20 bytes) at 200160: not loaded for the tests.
	table := cmemmap(0x587000, 200160, 20*7).restored(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		snd.evs = snd.evs[:0]
		for i := range table {
			table[i] = uint8(r.Uint32())
		}
		for i := 0; i < 7; i++ {
			table.set32(20*i, uint32(r.IntN(6)))
			table[20*i+4] = []uint8{1, 2, 4, 8, 16, 32, 0}[r.IntN(7)]
		}
		// An owner (of its effects at 440), of an inventory (at 504, of nexts at 496) of items (of
		// flags at 16, classes at 8, and modifiers at 692, of values at 112), or none.
		a2 := newObject(t)
		a2.set32(8, []uint32{0, 1, 4, 4, 2}[r.IntN(5)])
		a2.set16(24, []uint16{0, 2, 4, 8, 0x10, 0x18, uint16(r.Uint32())}[r.IntN(7)])
		a2[12] = uint8([]int{0, 0x20, r.IntN(256)}[r.IntN(3)])
		a2[440] = uint8(r.Uint32())
		var prev cmem
		for i, n := 0, r.IntN(4); i < n; i++ {
			it := newObject(t)
			it.set32(16, []uint32{0, 0x100, 0x100, r.Uint32()}[r.IntN(4)])
			it.set32(8, []uint32{0, 0x1000, 0x1000000, 0x10000000, 0x2000000, r.Uint32()}[r.IntN(6)])
			// (Of the 4 modifiers, and the one past them.)
			mods := newCmem(t, 20)
			for k := 0; k < 5; k++ {
				if r.IntN(2) == 0 {
					m := newCmem(t, 120)
					m.set32(112, uint32(r.IntN(6)))
					mods.setPtr(4*k, m)
				}
			}
			it.setPtr(692, mods)
			if prev == nil {
				a2.setPtr(504, it)
			} else {
				prev.setPtr(496, it)
			}
			prev = it
		}
		p2 := a2.addr(0)
		if r.IntN(10) == 0 {
			p2 = 0
		}
		flag := int8([]int{0, 1, 2, 4, 8, 16, 32, r.IntN(256)}[r.IntN(8)])
		var ret any
		switch r.IntN(8) {
		case 0, 1:
			ret = ctest_nox_xxx_enchantItemTestInventory_4DFBB0((*server.Object)(intPtr(p2)), flag)
		case 2:
			ctest_sub_4DFB80(0, a2.addr(0))
		case 3:
			a3 := int32(r.IntN(2))
			ctest_nox_xxx_modifFireProtection_4DFD40(0, p2, a3)
		case 4:
			ctest_sub_4DFDB0(0, a2.addr(0))
		case 5:
			ctest_sub_4DFE10(0, a2.addr(0))
		case 6:
			ctest_sub_4E0170(0, p2)
		default:
			ctest_sub_53EAE0(p2)
		}
		res = append(res, ret, snd.take(testMems{a2}), a2[440])
	}
	require.Equal(t, "6fcd02741a5c2b9efdea7207a72014cfa98a67f5", hashResults(res...))
}
