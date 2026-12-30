package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server/mapio"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that use globals: windows, spell bars, the cache of net codes, tiles
// and settings. The expected values are those of the original C code.

func TestWndGetPosition(t *testing.T) {
	require.Equal(t, int32(-2), ctest_nox_client_wndGetPosition_46AA60(nil, nil, nil))
	px, py := newCmem(t, 4), newCmem(t, 4)
	var res []any
	for seed := uint64(0); seed < 30; seed++ {
		tw := newTestWindows(t, seed, 1+int(seed%8))
		for i, w := range tw.w {
			w.set32(16, uint32(10*i+1))
			w.set32(20, uint32(0xFFFFFFF0-uint32(i)))
		}
		for _, w := range tw.w {
			res = append(res, ctest_nox_client_wndGetPosition_46AA60((*nox_window)(w.ptr(0)), px.ptr(0), py.ptr(0)), px.u32(0), py.u32(0))
		}
	}
	require.Equal(t, "1b17551d93b28089153feefccd1dfa69d4e08cfc", hashResults(res...))

	// The positions of buttons of the spell bar, and of a window.
	bar := cvar(ctestvar_nox_xxx_aClosewoodengat_587000_133480()).restored(t)
	g1046952 := cvar(ctestvar_dword_5d4594_1046952()).restored(t)
	b := newCmem(t, 240)
	bar.setPtr(0, b)
	var ws []cmem
	for i := 0; i < 5; i++ {
		w := newCmem(t, ctestWindowSize)
		w.set32(16, uint32(i+1))
		w.set32(20, uint32(i+100))
		b.setPtr(212+4*i, w)
		ws = append(ws, w)
	}
	pos := newCmem(t, 8)
	ctest_nox_xxx_buttonSetImgMB_461320(0, nil)
	for _, a := range []int32{-1, 0, 4, 5} {
		pos.set32(0, 0xEE)
		pos.set32(4, 0xEE)
		ctest_nox_xxx_buttonSetImgMB_461320(a, pos.ptr(0))
		res = append(res, pos.clone())
	}
	require.Nil(t, ctest_sub_45D550(nil))
	g1046952.setPtr(0, ws[2])
	require.Equal(t, int32(0), int32(uintptr(ctest_sub_45D550(pos.ptr(0)))))
	require.Equal(t, []uint32{3, 102}, []uint32{pos.u32(0), pos.u32(4)})
	g1046952.set32(0, 0)
	require.Equal(t, uint32(0xFFFFFFFE), uint32(uintptr(ctest_sub_45D550(pos.ptr(0)))))
	require.Equal(t, "7adc6bec2fc8fc7e80f3b4bd8e413d24d047d038", hashResults(res...))
}

func TestSpellBar(t *testing.T) {
	bar := cvar(ctestvar_nox_xxx_aClosewoodengat_587000_133480()).restored(t)
	saved := cmemmap(0x5D4594, 1047564, 200).restored(t)
	b := newCmem(t, 240)
	bar.setPtr(0, b)
	var res []any
	for seed := uint64(0); seed < 200; seed++ {
		r := newTestRand(seed)
		for i := 0; i < 25; i++ {
			b.set32(8*i, []uint32{0, 0, 1, 2, 3, 7}[r.IntN(6)])
		}
		b.set8(200, uint8(r.IntN(5)))
		res = append(res, ctest_sub_4612A0(), ctest_nox_xxx_buttonHaveSpellInBarMB_4612D0(int32(r.IntN(8))))
	}
	for i := range saved {
		saved[i] = byte(i*3 + 1)
	}
	for i := range b {
		b[i] = 0xEE
	}
	res = append(res, ctest_sub_461400(), b.clone())
	require.Equal(t, "5473c629428112ef5ce9a222e18e1c96618a38bb", hashResults(res...))
}

func TestNetCodeCache(t *testing.T) {
	cache := cvar(ctestvar_nox_server_netCodeCache()).restored(t)
	need := cvar(ctestvar_nox_server_needInitNetCodeCache()).restored(t)
	var objs testMems
	for i := 0; i < 20; i++ {
		o := newObject(t)
		o.set32(36, uint32(i))
		objs = append(objs, o)
	}
	all := append(testMems{cache}, objs...)
	var res []any
	for seed := uint64(0); seed < 30; seed++ {
		r := newTestRand(seed)
		need.set32(0, 1)
		for i := range cache {
			cache[i] = 0
		}
		res = append(res, ctest_sub_4ECFE0(), ctest_sub_4ECFA0(nil))
		res = append(res, all.ref(uint32(ctest_nox_server_netCodeCache_lookupObj_4ECD90(0))), need.u32(0), all.words())
		for k := 0; k < 60; k++ {
			o := objs[r.IntN(len(objs))]
			switch r.IntN(6) {
			case 0, 1:
				res = append(res, all.ref(uint32(ctest_nox_server_netCodeCache_addObj_4ECEA0(o.addr(0)))))
			case 2, 3:
				res = append(res, all.ref(uint32(ctest_nox_server_netCodeCache_lookupObj_4ECD90(int32(r.IntN(22))))))
			case 4:
				res = append(res, all.ref(uint32(ctest_sub_4ECFA0((*nox_object_t)(o.ptr(0))))))
			default:
				if r.IntN(4) == 0 {
					res = append(res, all.ref(uint32(ctest_sub_4ECFE0())))
				}
			}
			res = append(res, all.words())
		}
		res = append(res, all.ref(uint32(ctest_nox_server_netCodeCache_initArray_4ECE50())), need.u32(0), all.words())
	}
	require.Equal(t, "6d5741e417604c6f893ee96c2eb446497e7c7882", hashResults(res...))
}

func TestTileFree(t *testing.T) {
	free := cvar(ctestvar_dword_5d4594_588084()).restored(t)
	grid := cvar(ctestvar_ptr_5D4594_2650668()).restored(t)
	free.set32(0, 0)
	rows := newCmem(t, 4*128)
	var cells testMems
	for i := 0; i < 128; i++ {
		row := newCmem(t, 44*128)
		for j := range row {
			row[j] = 0xEE
		}
		for x := 0; x < 128; x++ {
			row.set32(44*x+20, 0)
			row.set32(44*x+40, 0)
		}
		rows.setPtr(4*i, row)
		cells = append(cells, row)
	}
	grid.setPtr(0, rows)
	r := newTestRand(1)
	var subs testMems
	for k := 0; k < 40; k++ {
		row, x := cells[r.IntN(128)], 44*r.IntN(128)
		off := x + []int{4, 24}[r.IntN(2)]
		var prev cmem
		for i := 0; i < 1+r.IntN(3); i++ {
			s := newCmem(t, 20)
			s.set32(16, 0)
			if prev == nil {
				row.setPtr(off+16, s)
			} else {
				prev.setPtr(16, s)
			}
			prev = s
			subs = append(subs, s)
		}
	}
	// One tile alone.
	tile := newCmem(t, 20)
	require.Equal(t, int32(0), ctest_nox_xxx_tileFreeTile_422200((*mapio.Tile)(intPtr(tile.addr(0)))))
	ctest_nox_xxx_mapSwitchLevel_4D12E0_tileFree()
	all := append(testMems{}, subs...)
	res := []any{all.ref(free.u32(0)), all.words()}
	for _, row := range cells {
		for x := 0; x < 128; x++ {
			require.Equal(t, []uint32{0xEEEEEE00, 255, 0, 255, 0}, []uint32{row.u32(44 * x), row.u32(44*x + 4), row.u32(44*x + 20), row.u32(44*x + 24), row.u32(44*x + 40)})
		}
	}
	require.Equal(t, "62eb5f722ffee7f152e97acc34b0c4e8eb73695e", hashResults(res...))
}

func TestGame1To4Settings(t *testing.T) {
	var res []any
	// Bits of a byte (or of all the bits) of the flags of the game.
	all := cvar(ctestvar_dword_5d4594_1045460()).restored(t)
	bits := cmemmap(0x5D4594, 1045451, 12).restored(t)
	for i := range bits {
		bits[i] = byte(0x11 * (i + 1))
	}
	bits.set32(5, 0x0F0F00FF)
	for _, g := range []uint32{0, 1} {
		all.set32(0, g)
		for _, a := range []uint8{0, 1, 7, 8, 15, 16, 23, 24, 30, 31} {
			res = append(res, ctest_sub_453080(int8(a)))
		}
	}
	for _, a := range []int32{-0x80000000, -1, 0, 1, 0x80, 0xFF, 0x100, 0x1234, 0xFFFF, 0x10000, 0x123456, 0x1000000, 0x7FFFFFFF} {
		res = append(res, ctest_sub_453660(a), ctest_sub_453690(a))
	}

	// Window areas.
	w := cvar(ctestvar_nox_win_width()).restored(t)
	h := cvar(ctestvar_nox_win_height()).restored(t)
	for _, wh := range [][2]uint32{{640, 480}, {0, 0}, {1, 2}, {1024, 768}} {
		w.set32(0, wh[0])
		h.set32(0, wh[1])
		for _, x := range []int32{-1, 0, 1, 212, 213, 214, 426, 427, 640, 1000} {
			for _, y := range []int32{-1, 0, 159, 160, 319, 320, 480} {
				res = append(res, ctest_sub_48E530(x, y))
			}
		}
	}

	// Sorting of servers.
	sorting := cvar(ctestvar_nox_wol_servers_sorting_166704()).restored(t)
	for _, s := range []uint32{0, 1, 2, 3, 4, 6, 8, 9, 10} {
		for id := int32(10046); id < 10053; id++ {
			sorting.set32(0, s)
			ctest_nox_wol_servers_sortBtnHandler_4A0290(id)
			res = append(res, sorting.u32(0))
		}
	}

	// The server name.
	upd := cvar(ctestvar_nox_server_gameSettingsUpdated()).restored(t)
	name := cmemmap(0x5D4594, 1324, 20).restored(t)
	for _, s := range []string{"", "server", "SERVER", "a very long server name", "other"} {
		for _, cur := range []string{"", "server"} {
			for i := range name {
				name[i] = 0xEE
			}
			copy(name, cur+"\x00")
			upd.set32(0, 0)
			ret := ctest_nox_xxx_gameSetServername_40A440(newCstr(t, s).ptr(0))
			res = append(res, ret != nil, upd.u32(0), name.clone())
		}
	}
	upd.set32(0, 0)
	name.set8(0, 'x')
	require.Nil(t, ctest_nox_xxx_gameSetServername_40A440(nil))
	require.Equal(t, []uint32{1, 0}, []uint32{upd.u32(0), uint32(name[0])})
	require.Equal(t, "a69930166b1c9ab3fb06c642a56d8a1923d5b9f0", hashResults(res...))
}

func TestNamedSettings(t *testing.T) {
	var res []any
	// Tiles of map generation by name.
	on := cvar(ctestvar_dword_5d4594_2489436()).restored(t)
	b3 := cvar(ctestvar_dword_5d4594_3835356()).restored(t)
	n := cvar(ctestvar_dword_5d4594_251572()).restored(t)
	tnames := cmemmap(0x85B3FC, 28644, 60*3).restored(t)
	for i := range tnames {
		tnames[i] = 0
	}
	for i, s := range []string{"tile", "wall", "NONE"} {
		copy(tnames[60*i:], s)
	}
	n.set32(0, 3)
	for _, s := range []string{"tile", "wall", "x", "NONE", "none", "None"} {
		on.set32(0, 7)
		b3.set32(0, 7)
		res = append(res, ctest_sub_544020(newCstr(t, s).ptr(0)), on.u32(0), b3.u32(0))
	}

	// Prefabs by name, case insensitive.
	idx := cvar(ctestvar_dword_5d4594_1599576()).restored(t)
	cnt := cvar(ctestvar_dword_5d4594_1599596()).restored(t)
	arr := newCmem(t, 76*3)
	for i, s := range []string{"Alpha", "beta", "alpha"} {
		copy(arr[76*i:], s)
	}
	idx.setPtr(0, arr)
	for _, c := range []uint32{0, 1, 3, 0x80000000} {
		cnt.set32(0, c)
		for _, s := range []string{"alpha", "BETA", "gamma", ""} {
			res = append(res, ctest_sub_5029A0(newCstr(t, s).ptr(0)))
		}
	}

	// Tile definitions by name.
	defs := cvar(ctestvar_nox_tile_defs_arr()).restored(t)
	cur := cmemmap(0x973F18, 35912, 4).restored(t)
	for i := range defs {
		defs[i] = 0
	}
	copy(defs[60*3:], "Grass")
	copy(defs[60*7:], "grass")
	copy(defs[60*175:], "Dirt")
	for _, s := range []string{"grass", "DIRT", "none", "stone", ""} {
		cur.set32(0, 0xEE)
		res = append(res, ctest_nox_xxx_tileGetDefByName_51D4D0(newCstr(t, s).ptr(0)), cur.u32(0))
	}
	require.Equal(t, "ad012d0c8c847f5152a64c477d3fbcd11bacd525", hashResults(res...))
}

func TestGame1To5Misc(t *testing.T) {
	var res []any
	// Clears the names of 3 entries.
	g825736 := cvar(ctestvar_dword_5d4594_825736()).restored(t)
	area := cmemmap(0x5D4594, 823804, 826380-823804).restored(t)
	for i := range area {
		area[i] = byte(i)
	}
	copy(area[825740-823804:], []byte{'a', 0, 'b', 0, 0, 0})
	g825736.set32(0, 7)
	ret := ctest_sub_445450()
	require.Equal(t, uint32(0), g825736.u32(0))
	res = append(res, int32(uintptr(ret))-area.addr(0), area.clone())

	// Restores the drawing data.
	curd := cvar(ctestvar_nox_draw_curDrawData_3799572()).restored(t)
	saved := cvar(ctestvar_dword_5d4594_1305748()).restored(t)
	data := cmemmap(0x5D4594, 1305732, 44).restored(t)
	for i := range data {
		data[i] = byte(i + 1)
	}
	d := newCmem(t, 1056)
	curd.setPtr(0, d)
	saved.set32(0, 0)
	res = append(res, ctest_sub_49F860(), d.clone())
	saved.set32(0, 5)
	res = append(res, ctest_sub_49F860(), saved.u32(0), d.clone())

	// Protections of spells.
	head := cvar(ctestvar_dword_5d4594_2516344()).restored(t)
	key := cvar(ctestvar_dword_5d4594_2516348()).restored(t)
	sum := cvar(ctestvar_dword_5d4594_2516328()).restored(t)
	p := newCmem(t, 16)
	head.setPtr(0, p)
	key.set32(0, 0x55)
	p.set32(0, 657757300^0x55)
	p.set32(4, 0x1000)
	sum.set32(0, 0x777)
	for _, a := range [][3]int32{{1, 2, 3}, {657757279, 1, 1}, {657757300, 3, 1}, {657757300, 40, 1}, {657757300, 5, 0}, {657757300, -1, 1}, {657757300, 2, 1}, {657757300, 4, 1}} {
		res = append(res, ctest_nox_xxx_playerAwardSpellProtectionCRC_56FCE0(a[0], a[1], a[2]), p.u32(4), sum.u32(0))
	}
	require.Equal(t, "915067a302b77b5c84357b513109209aca305e34", hashResults(res...))
}
