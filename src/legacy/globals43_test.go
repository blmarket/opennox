package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the lists of units found by scripts, of names of players, of the
// values of tiles, and of the flags of items of trades. The expected values are those of the
// original C code.

func TestScriptFoundUnits(t *testing.T) {
	dirty := cvar(ctestvar_dword_587000_237036()).restored(t)
	lists := cmemmap(0x5D4594, 2386620, 208).restored(t)
	tiles := cmemmap(0x973F18, 35912, 8).restored(t)
	names := cmemmap(0x5D4594, 1599676, 12).restored(t)
	// The table (of flags of items) at 10308: not loaded for the tests.
	table := cmemmap(0x581450, 10308, 8*6).restored(t)
	var res []any
	for seed := uint64(0); seed < 500; seed++ {
		r := newTestRand(seed)
		dirty.set32(0, 0)
		// (Of no objects of the entries, of the seeds before.)
		for i := range lists {
			lists[i] = 0
		}
		ctest_sub_511D20()
		for i := range tiles {
			tiles[i] = uint8(r.Uint32())
		}
		for i := range table {
			table[i] = 0
		}
		for i, n := 0, r.IntN(6); i < n; i++ {
			table.set32(8*i, []uint32{0, 0x40, 0x100, r.Uint32()}[r.IntN(4)])
			table.set32(8*i+4, []uint32{0x1000, 0x1000000, 0x2000000, r.Uint32()}[r.IntN(4)])
		}
		// The list of names of players.
		ctest_nox_common_list_clear_425760((*nox_list_item_t)(names.ptr(0)))
		strs := []string{"ann", "bob", "cy"}
		var items testMems
		for i, n := 0, r.IntN(4); i < n; i++ {
			it := newCmem(t, 32)
			copy(it[12:24], strs[r.IntN(3)])
			it.set32(24, uint32(r.IntN(2)))
			it.set8(28, uint8(r.IntN(2)))
			ctest_sub_425900(names.ptr(0), it.ptr(0))
			items = append(items, it)
		}
		var objs testMems
		for i := 0; i < 20; i++ {
			objs = append(objs, newObject(t))
		}
		all := append(testMems{lists}, objs...)
		for k := 0; k < 30; k++ {
			var ret any
			switch r.IntN(8) {
			case 0:
				ret = ctest_nox_xxx_tileCheckImage_51D540(int32([]int{-1, 0, 1, 175, 176, int(r.Uint32())}[r.IntN(6)]))
			case 1:
				ret = ctest_nox_xxx_tile_51D5C0(int32([]uint32{0, 1, 2, r.Uint32()}[r.IntN(4)]))
			case 2:
				item := newObject(t)
				item.set32(8, []uint32{0, 0x1000, 0x1000000, 0x2000000, r.Uint32()}[r.IntN(5)])
				item.set32(12, []uint32{0, 0x40, 0x100, r.Uint32()}[r.IntN(4)])
				ti := newCmem(t, 16)
				ti.setPtr(0, item)
				ti.set32(4, r.Uint32())
				ret = ctest_sub_50EEC0((*server.TradeItem)(ti.ptr(0)))
			case 3:
				ret = all.ref(uint32(ctest_sub_511DC0()))
			case 4:
				name := newCstr(t, strs[r.IntN(3)])
				ret = ctest_sub_509CF0(name.ptr(0), int8(r.IntN(2)), int32(r.IntN(2)))
			case 5:
				pi := newCmem(t, 2200)
				copy(pi[2096:], strs[r.IntN(3)])
				ret = ctest_sub_509D80((*server.Player)(intPtr(pi.addr(0))))
			default:
				ret = all.ref(uint32(ctest_nox_xxx_scriptPrepareFoundUnit_511D70((*nox_object_t)(objs[r.IntN(len(objs))].ptr(0)))))
			}
			res = append(res, ret, wordsRefs(testMems{lists}, all), tiles.clone())
		}
	}
	require.Equal(t, "423961923f38a770915d4314fea66dac4e9eabfc", hashResults(res...))
}
