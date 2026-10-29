package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of tables of the client: the flags of the abilities, the indexes of
// the found items, the summons, the allies, the lists of the options of the players, and a table of
// names. The expected values are those of the original C code.

func TestFlagsSummonsAlliesNames(t *testing.T) {
	// (Of the 6 abilities, of 24 bytes, and the one past them.)
	abils := cmemmap(0x5D4594, 1047764, 24*7).restored(t)
	cnt := cmemmap(0x5D4594, 1090116, 1).restored(t)
	found := cmemmap(0x5D4594, 1087248, 56*8).restored(t)
	// (Of the 4 summons, of 32 bytes, and the ones past them.)
	summons := cmemmap(0x5D4594, 1321052, 32*4+24).restored(t)
	allies := cmemmap(0x5D4594, 1200916, 16*32+16).restored(t)
	head := cmemmap(0x5D4594, 1045652, 12).restored(t)
	// A table (of names and values, of 8 bytes) at 177488: not loaded for the tests.
	table := cmemmap(0x587000, 177488, 8*6).restored(t)
	names := []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon"}
	var strs testMems
	for _, n := range append(names, "Zeta") {
		strs = append(strs, newCstr(t, n))
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		for _, m := range []cmem{abils, cnt, found, summons, allies, table} {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		for i := 0; i < 7; i++ {
			abils.set32(24*i, uint32(r.IntN(8)))
			abils.set32(24*i+12, []uint32{0, 0xFF, r.Uint32()}[r.IntN(3)])
		}
		cnt[0] = uint8(r.IntN(9))
		for i := 0; i < 8; i++ {
			found.set32(56*i, uint32(r.IntN(8)))
		}
		for i := 0; i < 4; i++ {
			summons.set32(32*i+8, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
		}
		for i := 0; i < 33; i++ {
			allies.set32(16*i+12, []uint32{0, 1, 1, r.Uint32()}[r.IntN(4)])
			allies.set32(16*i, uint32(r.IntN(4)))
		}
		// (The one past them of an ally of none of them, or not.)
		allies.set32(16*32, uint32(r.IntN(6)))
		n := r.IntN(6)
		for i := 0; i < 6; i++ {
			if i < n {
				table.setPtr(8*i, strs[r.IntN(len(names))])
			} else {
				table.set32(8*i, 0)
			}
		}
		var ret any
		switch r.IntN(8) {
		case 0:
			ret = memOff(0x5D4594, ctest_sub_461120(int32(r.IntN(8)), int32([]int{0, 1, 2}[r.IntN(3)])))
		case 1:
			ret = ctest_sub_46FE60(int32(r.IntN(8)))
		case 2:
			ret = memOff(0x5D4594, ctest_sub_4C2BF0())
		case 3:
			// (Of all the summons in use, or not.)
			if r.IntN(3) == 0 {
				for i := 0; i < 4; i++ {
					summons.set32(32*i+8, 1)
				}
				// (And of the one past them not in use, or not.)
				summons.set32(32*4+8, uint32(r.IntN(2)))
			}
			if p := ctest_sub_4C2F20(); p == nil {
				ret = "nil"
			} else {
				ret = memOff(0x5D4594, p)
			}
		case 4:
			// (Of all the allies in use, or not.)
			if r.IntN(3) == 0 {
				for i := 0; i < 32; i++ {
					allies.set32(16*i+12, 1)
				}
			}
			ret = ctest_sub_495060(int32(r.IntN(6)), int16(r.Uint32()), int16(r.Uint32()))
		case 5, 6:
			// A list of the options of the players (at 1045652, of items of values at 60, for the C
			// code to free).
			head.setPtr(0, head)
			head.setPtr(4, head)
			head.setPtr(8, head)
			var items testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				it := newOwned(72)
				for k := range it {
					it[k] = uint8(r.Uint32())
				}
				items = append(items, it)
			}
			for i, it := range items {
				it.setPtr(0, head)
				if i+1 < len(items) {
					it.setPtr(0, items[i+1])
				}
				it.setPtr(4, head)
				if i > 0 {
					it.setPtr(4, items[i-1])
				}
				it.setPtr(8, head)
				it.set32(60, uint32(r.IntN(4)))
			}
			if len(items) > 0 {
				head.setPtr(0, items[0])
				head.setPtr(4, items[len(items)-1])
			}
			ret = ctest_sub_456E40(int32(r.IntN(4)), int32(r.IntN(2)))
			// (The items left, freed.)
			all := append(testMems{head}, items...)
			var left []any
			for p := head.u32(0); p != uint32(head.addr(0)); {
				left = append(left, all.ref(p))
				it := cmemAt(unsafe.Pointer(uintptr(p)), 72)
				p = it.u32(0)
				ctestFree(it.ptr(0))
			}
			ret = []any{ret, left}
			copy(head, make([]byte, 12))
		default:
			a1 := newCmem(t, 4)
			a1.setPtr(0, strs[r.IntN(len(strs))])
			if r.IntN(8) == 0 {
				ret = ctest_sub_4B9470(nil)
			} else {
				ret = ctest_sub_4B9470(a1.ptr(0))
			}
		}
		res = append(res, ret, abils.clone(), summons.clone(), allies.clone())
	}
	require.Equal(t, "b9023d5a4f0d9c703e1b7f45c298913d860c4f65", hashResults(res...))
}
