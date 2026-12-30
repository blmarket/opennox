package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME2_2.c and GAME2_3.c that use globals. The expected values are
// those of the original C code.

func TestGame22Globals(t *testing.T) {
	for _, c := range []struct {
		g   cmem
		get func() int32
	}{
		{cvar(ctestvar_dword_5d4594_1098624()), ctest_sub_478030},
		{cvar(ctestvar_dword_5d4594_1098628()), ctest_sub_479590},
		{cvar(ctestvar_dword_5d4594_1123520()), ctest_sub_47A260},
	} {
		c.g.restored(t)
		for _, v := range []uint32{0, 1, 0x80000000, 0xFFFFFFFF} {
			c.g.set32(0, v)
			require.Equal(t, int32(v), c.get())
		}
	}
	g1098628 := cvar(ctestvar_dword_5d4594_1098628()).restored(t)
	g1098620 := cvar(ctestvar_dword_5d4594_1098620()).restored(t)
	wp := cvar(ctestvar_nox_xxx_waypointCounterMB_587000_154948()).restored(t)
	g1049864 := cvar(ctestvar_dword_5d4594_1049864()).restored(t)
	g1305680 := cvar(ctestvar_dword_5d4594_1305680()).restored(t)
	g1305684 := cvar(ctestvar_dword_5d4594_1305684()).restored(t)
	g1197332 := cvar(ctestvar_dword_5d4594_1197332()).restored(t)
	g1197336 := cvar(ctestvar_dword_5d4594_1197336()).restored(t)
	var res []any
	for _, v := range []uint32{0, 1, 2, 4, 6, 0x80000000, 0xFFFFFFFF} {
		g1098628.set32(0, v)
		require.Equal(t, bool2int32(v == 2), ctest_sub_479870())
		g1098620.set32(0, v+1)
		ctest_sub_479810()
		require.Equal(t, uint32(0), g1098620.u32(0))
		wp.set32(0, v)
		ctest_sub_481410()
		require.Equal(t, uint32(0xFFFFFFFF), wp.u32(0))
		g1305680.set32(0, v)
		require.Equal(t, bool2int32(v != 0), ctest_sub_49C810())
		g1305684.set32(0, v)
		require.Equal(t, bool2int32(v != 0), ctest_sub_49CB40())
		g1197332.set32(0, v+1)
		g1197336.set32(0, v+1)
		require.Equal(t, int32(0), ctest_sub_48D4A0())
		require.Equal(t, []uint32{0, 0}, []uint32{g1197332.u32(0), g1197336.u32(0)})
		for _, a := range []uint32{0, 4, 6} {
			for _, w := range []uint32{0, 6, 7} {
				g1098628.set32(0, v)
				g1049864.set32(0, w)
				ctest_sub_4795A0(int32(a))
				res = append(res, g1098628.u32(0), g1049864.u32(0))
			}
		}
	}
	require.Equal(t, "09adc33e5c8162e4f7b66560c5e141cd29c0be59", hashResults(res...))
}

func TestTile486060(t *testing.T) {
	g1193188 := cvar(ctestvar_dword_5d4594_1193188()).restored(t)
	g3798804 := cvar(ctestvar_dword_5d4594_3798804()).restored(t)
	out := cmemmap(0x973CE0, 376, 4).restored(t)
	sh := cmemmap(0x973F18, 7696, 1).restored(t)
	var res []any
	for _, v := range []uint32{0, 1, 100, 0x7FFFFFFF, 0xFFFFFFFF} {
		for _, s := range []uint8{0, 1, 5, 26, 31} {
			g1193188.set32(0, 0)
			g3798804.set32(0, v)
			sh.set8(0, s)
			res = append(res, ctest_nox_xxx_tile_486060(), g1193188.u32(0), out.u32(0))
		}
	}
	require.Equal(t, "dd670b36acc1e1cccb3da47afc2c19b11e9a52b7", hashResults(res...))
}

func TestPacketGetMarshall(t *testing.T) {
	g := cvar(ctestvar_dword_5d4594_1096640()).restored(t)
	g.set32(0, 0)
	require.Equal(t, uint32(0), ctest_nox_xxx_packetGetMarshall_476F40())
	obj := newObject(t)
	g.setPtr(0, obj)
	for _, code := range []uint32{0, 5, 0x7FFF, 0x8000} {
		for _, cls := range []uint32{0, 0x400000, 0x20000000} {
			obj.set32(128, code)
			obj.set32(112, cls)
			require.Equal(t, ctest_nox_xxx_netGetUnitCodeCli_578B00((*client.Drawable)(intPtr(obj.addr(0)))), ctest_nox_xxx_packetGetMarshall_476F40())
		}
	}
}

func TestSub4780A0(t *testing.T) {
	on := cvar(ctestvar_dword_5d4594_1098624()).restored(t)
	grid := cmemmap(0x5D4594, 1098636, 140*60).restored(t)
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		for i := range grid {
			grid[i] = 0
		}
		for k := 0; k < 60; k++ {
			if r.IntN(4) == 0 {
				grid.set32(140*k+4, uint32(r.IntN(2)))
				grid.set32(140*k, uint32(1000+k))
				for j := 0; j < 32; j++ {
					grid.set32(140*k+8+4*j, uint32(r.IntN(200)))
				}
			}
		}
		a1 := int32(r.IntN(220))
		p := ctest_sub_4780A0(a1)
		off := -1
		if p != nil {
			off = int(uintptr(p) - uintptr(grid.ptr(0)))
		}
		on.set32(0, uint32(r.IntN(2)))
		res = append(res, off, ctest_sub_478080(a1))
	}
	require.Equal(t, "8a0f0f517a097dd14156b301f392f4d275cfd35c", hashResults(res...))
}

func TestAudioChannelLists(t *testing.T) {
	g := cvar(ctestvar_dword_587000_155144()).restored(t)
	drv := newCmem(t, 28)
	g.setPtr(0, drv)
	ctest_nox_common_list_clear_425760((*nox_list_item_t)(drv.ptr(0)))
	ctest_nox_common_list_clear_425760((*nox_list_item_t)(drv.ptr(12)))
	cur := newCmem(t, 4)
	require.Nil(t, ctest_sub_4870E0(cur.ptr(0)))
	require.Nil(t, ctest_sub_4875B0(cur.ptr(0)))
	a, b := newCmem(t, 12), newCmem(t, 12)
	ctest_sub_425900(drv.ptr(0), a.ptr(0))
	ctest_sub_425900(drv.ptr(12), b.ptr(0))
	require.Equal(t, a.ptr(0), ctest_sub_4870E0(cur.ptr(0)))
	require.Equal(t, uint32(a.addr(0)), cur.u32(0))
	require.Equal(t, b.ptr(0), ctest_sub_4875B0(cur.ptr(0)))
	require.Equal(t, uint32(b.addr(0)), cur.u32(0))

	var res []any
	for _, n := range []uint32{0, 1, 5, 0x7FFFFFFF, 0xFFFFFFFF, 0x80000000} {
		drv.set32(24, n)
		ctest_sub_425900(drv.ptr(12), b.ptr(0))
		p := ctest_sub_4876A0(b.ptr(0))
		res = append(res, testMems{drv}.ref(uint32(p)), drv.u32(24), uint32(b.addr(0)) == b.u32(0))
	}
	require.Equal(t, "e9e7d2f019750351f2bbcf19936594c760375e28", hashResults(res...))
}

func TestDrawDataSaves(t *testing.T) {
	cur := cvar(ctestvar_nox_draw_curDrawData_3799572()).restored(t)
	saved := cvar(ctestvar_dword_5d4594_1305748()).restored(t)
	out := cmemmap(0x5D4594, 1305732, 44).restored(t)
	d := newCmem(t, 1056)
	for i := 0; i < 36; i++ {
		d.set8(i, uint8(i+1))
	}
	cur.setPtr(0, d)
	require.Equal(t, int32(0x04030201), ctest_sub_49F6D0(7))
	require.Equal(t, uint32(7), d.u32(0))
	for i := range out {
		out[i] = 0xEE
	}
	saved.set32(0, 1)
	ctest_nox_xxx_wndDraw_49F7F0()
	require.Equal(t, uint32(0xEEEEEEEE), out.u32(40))
	saved.set32(0, 0)
	ctest_nox_xxx_wndDraw_49F7F0()
	require.Equal(t, uint32(1), saved.u32(0))
	require.Equal(t, "bf2a69706acaaf07d39ecd61e5e88be948c33d7c", hashResults(out.clone()))

	list := cmemmap(0x5D4594, 1197340, 22).restored(t)
	g1197352 := cvar(ctestvar_dword_5d4594_1197352()).restored(t)
	g1197356 := cvar(ctestvar_dword_5d4594_1197356()).restored(t)
	for i := range list {
		list[i] = 0xEE
	}
	g1197352.set32(0, 1)
	g1197356.set32(0, 1)
	require.Equal(t, int32(0), ctest_sub_48D740())
	a := uint32(list.addr(0))
	require.Equal(t, []uint32{a, a, a, 0, 0, 0x0000EEEE}, []uint32{list.u32(0), list.u32(4), list.u32(8), g1197352.u32(0), g1197356.u32(0), uint32(list.u16(20))<<16 | uint32(list.u16(18))})
}

func TestFriendList(t *testing.T) {
	g := cvar(ctestvar_dword_5d4594_1203864()).restored(t)
	g.set32(0, 0)
	require.Equal(t, int32(0), ctest_sub_495A80(0))
	var prev cmem
	for i := 0; i < 3; i++ {
		f := newCmem(t, 8)
		f.set32(0, uint32(10+i))
		if prev == nil {
			g.setPtr(0, f)
		} else {
			prev.setPtr(4, f)
		}
		prev = f
	}
	for _, c := range []int32{0, 9, 10, 11, 12, 13} {
		require.Equal(t, bool2int32(c >= 10 && c <= 12), ctest_sub_495A80(c))
	}
}

func TestWolServers(t *testing.T) {
	list := cvar(ctestvar_nox_gui_wol_servers_list()).restored(t)
	require.Equal(t, list.ptr(0), ctest_sub_4A0020())
	ctest_nox_common_list_clear_425760((*nox_list_item_t)(list.ptr(0)))
	require.Equal(t, int32(1), ctest_sub_4A0410(newCstr(t, "a").ptr(0), 0))
	require.Nil(t, ctest_sub_4A0490(0))
	require.Nil(t, ctest_sub_4A04C0(0))
	names := []string{"one", "two", "One", "two"}
	var srvs testMems
	for i, name := range names {
		s := newCmem(t, 112)
		copy(s[12:], name)
		s.set32(36, uint32(100+i))
		s.set16(109, []uint16{1, 0xFFFF, 1, 2}[i])
		ctest_sub_425900(list.ptr(0), s.ptr(0))
		srvs = append(testMems{s}, srvs...)
	}
	var res []any
	for _, name := range append(names, "three", "") {
		for _, port := range []int16{0, 1, 2, -1} {
			res = append(res, ctest_sub_4A0410(newCstr(t, name).ptr(0), port))
		}
	}
	for i := int32(-1); i < 6; i++ {
		res = append(res, srvs.ref(uint32(uintptr(ctest_sub_4A0490(100+i)))), srvs.ref(uint32(uintptr(ctest_sub_4A04C0(i)))))
	}
	require.Equal(t, "556df14610c5c3b3137a0c46a6a104a51ae098bd", hashResults(res...))
}
