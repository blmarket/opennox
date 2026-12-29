package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME2_1.c that use globals. The expected values are those of the
// original C code.

func TestGame21Getters(t *testing.T) {
	for _, c := range []struct {
		g   cmem
		get func() int32
	}{
		{cvar(ctestvar_dword_5d4594_1047932()), ctest_sub_4611A0},
		{cvar(ctestvar_dword_5d4594_1062552()), ctest_sub_4674A0},
		{cvar(ctestvar_dword_5d4594_1049864()), ctest_sub_4675B0},
		{cvar(ctestvar_dword_5d4594_1062488()), ctest_sub_4678C0},
		{cvar(ctestvar_dword_5d4594_1064868()), ctest_sub_46A4A0},
		{cvar(ctestvar_dword_5d4594_1096252()), ctest_nox_xxx_playerGet_470A90},
	} {
		c.g.restored(t)
		for _, v := range []uint32{0, 1, 0x80000000, 0xFFFFFFFF} {
			c.g.set32(0, v)
			require.Equal(t, int32(v), c.get())
		}
	}
	g1049508 := cvar(ctestvar_dword_5d4594_1049508()).restored(t)
	g1062452 := cvar(ctestvar_dword_5d4594_1062452()).restored(t)
	g1090048 := cvar(ctestvar_dword_5d4594_1090048()).restored(t)
	g1090120 := cvar(ctestvar_dword_5d4594_1090120()).restored(t)
	for _, v := range []uint32{0, 1, 0x80000000, 0xFFFFFFFF} {
		g1049508.set32(0, v)
		require.Equal(t, bool2int32(v != 0), ctest_sub_460D40())
		g1062452.set32(0, v)
		require.Equal(t, uintptr(v), ctest_nox_xxx_wndGetHandle_4676A0())
		for _, v2 := range []uint32{0, 1, 0xFFFFFFFF} {
			g1090048.set32(0, v)
			g1090120.set32(0, v2)
			require.Equal(t, bool2int32(v != 0 && v2 != 0), ctest_sub_4706A0())
		}
	}
}

func TestGame21Setters(t *testing.T) {
	g1062488 := cvar(ctestvar_dword_5d4594_1062488()).restored(t)
	g1049864 := cvar(ctestvar_dword_5d4594_1049864()).restored(t)
	g1062552 := cvar(ctestvar_dword_5d4594_1062552()).restored(t)
	zoom := cvar(ctestvar_nox_xxx_minimap_587000_149232()).restored(t)
	g1062480 := cvar(ctestvar_dword_5d4594_1062480()).restored(t)
	var res []any
	for _, v := range []uint32{0, 1, 6, 7, 490, 499, 500, 505, 510, 3990, 3995, 4000, 4005, 0x7FFFFFFA, 0x80000000, 0xFFFFFFF6, 0xFFFFFFFF} {
		require.Equal(t, int32(v), ctest_sub_467740(int32(v)))
		require.Equal(t, v, g1062488.u32(0))
		require.Equal(t, int32(v), ctest_sub_467490(int32(v)))
		require.Equal(t, v, g1062552.u32(0))
		g1049864.set32(0, v)
		ctest_sub_467680()
		res = append(res, g1049864.u32(0))

		require.Equal(t, int32(v), ctest_nox_xxx_cliSetMinimapZoom_472520(int32(v)))
		require.Equal(t, v, zoom.u32(0))
		ctest_nox_client_mapZoomIn_4724E0()
		res = append(res, zoom.u32(0))
		zoom.set32(0, v)
		ctest_nox_client_mapZoomOut_472500()
		res = append(res, zoom.u32(0))
	}
	g1062480.set32(0, 0)
	require.Equal(t, int32(0), ctest_sub_4678B0())
	m := newCmem(t, 8)
	m.set32(4, 0xABCD)
	g1062480.setPtr(0, m)
	require.Equal(t, int32(0xABCD), ctest_sub_4678B0())
	require.Equal(t, "762d5bcb8d0b4c09891fe785d4bac13fa8a9df0f", hashResults(res...))
}

func TestInventoryGrid(t *testing.T) {
	grid := cvar(ctestvar_nox_client_inventory_grid_1050020()).restored(t)
	for i := range grid {
		if i%148 < 4 {
			grid[i] = 0
		} else {
			grid[i] = byte(i*7 + 3)
		}
	}
	var res []any
	for _, a := range []int32{-1, 0, 1, 3, 4, -0x80000000} {
		for _, b := range []int32{-1, 0, 1, 19, 20, 21, 0x7FFFFFFF} {
			p := ctest_sub_467870(a, b)
			off := -1
			if p != nil {
				off = int(uintptr(p) - uintptr(grid.ptr(0)))
			}
			res = append(res, ctest_sub_467810(a, b), off)
		}
	}
	require.Equal(t, "93d06b582e1c55b42edd4ee7f4c462189a3506cf", hashResults(res...))
}

func TestHealthAndMana(t *testing.T) {
	arr := cvar(ctestvar_nox_windows_arr_1093036()).restored(t)
	pl := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	g1096260 := cvar(ctestvar_dword_5d4594_1096260()).restored(t)
	g1096264 := cvar(ctestvar_dword_5d4594_1096264()).restored(t)
	g1090280 := cvar(ctestvar_dword_5d4594_1090280()).restored(t)
	g1090284 := cvar(ctestvar_dword_5d4594_1090284()).restored(t)
	c1 := cmemmap(0x5D4594, 1091964, 4).restored(t)
	c2 := cmemmap(0x5D4594, 1092992, 4).restored(t)
	g1090280.set32(0, 0x11)
	g1090284.set32(0, 0x22)
	c1.set32(0, 0x33)
	c2.set32(0, 0x44)

	var res []any
	info := newCmem(t, 3688)
	for _, withPl := range []bool{false, true} {
		pl.set32(0, 0)
		if withPl {
			pl.setPtr(0, info)
		}
		for _, v := range []uint32{0, 1, 0x80, 0xFF, 0x80000000, 0xFFFFFFFF} {
			for i := range arr {
				if i%20 < 4 {
					arr[i] = 0
				} else {
					arr[i] = byte(i)
				}
			}
			info.set8(3684, uint8(v))
			g1096260.set32(0, 0)
			res = append(res, ctest_sub_467590())
			res = append(res, ctest_sub_470CB0(int32(v)), ctest_sub_470CC0(), ctest_sub_470CD0())
			res = append(res, ctest_nox_xxx_cliSetMana_470D10(int32(v+1)), ctest_nox_xxx_cliGetMana_470DD0())
			res = append(res, ctest_nox_xxx_cliSetTotalHealth_470C80(int32(v), int32(v+2)), g1096260.u32(0))
			g1096260.set32(0, 0)
			res = append(res, ctest_nox_xxx_cliSetManaAndMax_470CE0(int32(v+3), int32(v+4)), g1096260.u32(0))
			res = append(res, ctest_sub_470C40(int32(v)), g1096264.u32(0), arr.clone(), info.u32(2243), info.u32(2247))
		}
	}
	// Expected hash reflects keeping nox_windows_arr_1093036[i].win nil (GC-scanned pointer field).
	require.Equal(t, "fb0c5b53af51403bdeb7653c0064ec063db7e98a", hashResults(res...))
}
