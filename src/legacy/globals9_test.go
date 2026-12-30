package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that call ported functions with globals, and of some more with
// globals: windows, secret walls, decays and settings. The expected values are those of the
// original C code.

func TestWndPointIn(t *testing.T) {
	var res []any
	out, pos := newCmem(t, 8), newCmem(t, 8)
	for seed := uint64(0); seed < 20; seed++ {
		tw := newTestWindows(t, seed, 1+int(seed%5))
		for i, w := range tw.w {
			w.set32(16, uint32(10*i))
			w.set32(20, uint32(5*i))
			w.set32(8, uint32(20+i))
			w.set32(12, uint32(10+i))
		}
		for _, w := range tw.w {
			for _, x := range []int32{-1, 0, 9, 10, 30, 31, 60, 100} {
				for _, y := range []int32{-1, 0, 5, 15, 16, 40} {
					res = append(res, ctest_nox_xxx_wndPointInWnd_46AAB0(w.ptr(0), x, y))
				}
			}
			pos.set32(0, 100)
			pos.set32(4, 0xFFFFFFFF)
			res = append(res, ctest_sub_463370(w.ptr(0), (*nox_point)(pos.ptr(0)), out.ptr(0)), out.clone())
			require.Equal(t, int32(1), ctest_nox_xxx_wndScrollBoxDraw_4B5620((*nox_window)(w.ptr(0)), 0))
		}
	}
	res = append(res, ctest_nox_xxx_wndPointInWnd_46AAB0(nil, 0, 0), ctest_nox_xxx_wndPointInWnd_46AAB0(nil, 1, 0))
	require.Equal(t, int32(1), ctest_nox_xxx_wndScrollBoxDraw_4B5620(nil, 0))

	// The buttons of a spell box.
	box := newCmem(t, 240)
	for i := 0; i < 5; i++ {
		w := newCmem(t, ctestWindowSize)
		w.set32(16, uint32(20*i))
		w.set32(8, 10)
		w.set32(12, 10)
		box.setPtr(212+4*i, w)
	}
	for _, x := range []int32{-1, 0, 10, 15, 30, 85, 90, 100} {
		for _, y := range []int32{0, 11} {
			res = append(res, ctest_nox_xxx_spellBoxPointToWnd_45DE60((*quickBar)(intPtr(box.addr(0))), x, y))
		}
	}
	w := newCmem(t, ctestWindowSize)
	for _, a2 := range []int32{0, 4, 5, 8, 9, 15, 16} {
		res = append(res, ctest_sub_479BE0(w.ptr(0), a2, 0x00050003, 0))
	}
	require.Equal(t, "56e741c9c410196c46901a1d5b83fc3ddb3a3434", hashResults(res...))
}

func TestSecretWallByID(t *testing.T) {
	walls := cvar(ctestvar_dword_5d4594_251560()).restored(t)
	walls.set32(0, 0)
	require.Equal(t, int32(0), ctest_sub_410550(0))
	var ws []cmem
	for i := 0; i < 3; i++ {
		s, wall := newCmem(t, 32), newCmem(t, 12)
		wall.set16(10, []uint16{5, 0xFFFF, 7}[i])
		s.setPtr(12, wall)
		ctest_nox_xxx_wallSecretBlock_410760((*nox_wall_secret_t)(s.ptr(0)))
		ws = append(ws, wall)
	}
	for _, c := range []struct {
		id  int16
		exp int
	}{{5, 0}, {7, 2}, {-1, -1}, {6, -1}, {0, -1}} {
		exp := int32(0)
		if c.exp >= 0 {
			exp = ws[c.exp].addr(0)
		}
		require.Equal(t, exp, ctest_sub_410550(c.id), "%d", c.id)
	}
}

func TestInventoryAndNames(t *testing.T) {
	grid := cvar(ctestvar_nox_client_inventory_grid_1050020()).restored(t)
	for i := range grid {
		if i%148 < 4 {
			grid[i] = 0
		} else {
			grid[i] = byte(i * 7)
		}
	}
	var res []any
	res = append(res, ctest_sub_41B3B0())
	for i := range grid {
		if i%148 < 4 {
			grid[i] = 0
		} else {
			grid[i] = 0xFF
		}
	}
	res = append(res, ctest_sub_41B3B0())

	list := cvar(ctestvar_dword_5d4594_531648()).restored(t)
	list.set32(0, 0)
	res = append(res, ctest_sub_41F800(newCstr(t, "a").ptr(0)))
	e, d := newCmem(t, 24), newCmem(t, 40)
	copy(d[36:], "a")
	e.setPtr(0, d)
	list.setPtr(0, e)
	res = append(res, ctest_sub_41F800(newCstr(t, "a").ptr(0)) == d.addr(0), ctest_sub_41F800(newCstr(t, "b").ptr(0)))
	require.Equal(t, "5a22f3ccea1bc062d181a4cf88baa38577c5f59a", hashResults(res...))
}

func TestAudioDriverOfChannel(t *testing.T) {
	g := cvar(ctestvar_dword_587000_155144()).restored(t)
	drv := newCmem(t, 28)
	g.setPtr(0, drv)
	ctest_nox_common_list_clear_425760((*nox_list_item_t)(drv.ptr(0)))
	out, idx := newCmem(t, 4), newCmem(t, 4)
	var res []any
	var ds testMems
	for k := 0; k < 3; k++ {
		for _, a := range []int32{-1, 0, 1, 2, 3, 5, 6, 100} {
			out.set32(0, 0xEE)
			idx.set32(0, 0xEE)
			r := ctest_sub_487360(a, out.ptr(0), idx.ptr(0))
			res = append(res, ds.ref(out.u32(0)), int32(idx.u32(0)), r == idx.ptr(0))
		}
		d := newCmem(t, 88)
		d.set32(20, uint32(k+2))
		ctest_sub_425900(drv.ptr(0), d.ptr(0))
		ds = append(testMems{d}, ds...)
	}
	require.Equal(t, "76a24788c35ccb1575d05027827c3a62e4a94ca6", hashResults(res...))
}

func TestGridRoom(t *testing.T) {
	grid := cvar(ctestvar_dword_5d4594_2487532()).restored(t)
	off := cvar(ctestvar_dword_5d4594_2487536()).restored(t)
	size := cvar(ctestvar_dword_5d4594_2487540()).restored(t)
	rows, row := newCmem(t, 4), newCmem(t, 40)
	rows.setPtr(0, row)
	row.set32(16, 0x1234)
	row.set32(36, 0x5678)
	grid.setPtr(0, rows)
	off.set32(0, 0)
	size.set32(0, 1)
	a := newCmem(t, 8)
	require.Equal(t, uintptr(0x1234), uintptr(ctest_sub_521290((*int2)(a.ptr(0)))))
	a.set32(4, 1)
	require.Nil(t, ctest_sub_521290((*int2)(a.ptr(0))))
	size.set32(0, 2)
	require.Equal(t, uintptr(0x5678), uintptr(ctest_sub_521290((*int2)(a.ptr(0)))))
}

func TestMonsterDirection(t *testing.T) {
	g2491552 := cvar(ctestvar_dword_5d4594_2491552()).restored(t)
	var res []any
	for _, v := range []uint16{0, 1, 255, 256, 300, 0x7FFF, 0x8000, 0xFFFF} {
		for _, a := range []int16{0, 1, -1, 255, 256, -256, 1000, -0x8000} {
			obj, ud := newObject(t), newCmem(t, 44)
			obj.setPtr(748, ud)
			ud.set16(40, v)
			g2491552.set32(0, 0)
			ctest_sub_548860((*server.Object)(intPtr(obj.addr(0))), a)
			res = append(res, ud.u16(40), ud.u32(28), g2491552.u32(0) == uint32(ud.addr(0)))
		}
	}
	require.Equal(t, "7826b481c86f43f664fe2447dd63259bc586783a", hashResults(res...))
}

func TestDecay(t *testing.T) {
	head := cvar(ctestvar_dword_5d4594_2386576()).restored(t)
	var res []any
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		head.set32(0, 0)
		var objs testMems
		for i := 0; i < r.IntN(5); i++ {
			o := newObject(t)
			o.set32(16, []uint32{0x400000, 0x400000, 0, 0xFFFFFFFF}[r.IntN(4)])
			if i == 0 {
				head.setPtr(0, o)
			} else {
				objs[i-1].setPtr(468, o)
			}
			objs = append(objs, o)
		}
		// Not in the list.
		x := newObject(t)
		x.set32(16, 0x400000)
		all := append(testMems{x}, objs...)
		res = append(res, all.ref(uint32(ctest_nox_xxx_decay_5116F0((*nox_object_t)(x.ptr(0))))))
		for len(objs) > 0 && r.IntN(3) != 0 {
			i := r.IntN(len(objs))
			res = append(res, all.ref(uint32(ctest_nox_xxx_decay_5116F0((*nox_object_t)(objs[i].ptr(0))))), all.ref(head.u32(0)), all.words())
			objs = append(objs[:i:i], objs[i+1:]...)
		}
		res = append(res, all.ref(uint32(ctest_nox_xxx_decayDestroy_5117B0())), head.u32(0), all.words())
	}
	require.Equal(t, "2371c6ab936bb6ded11fe5e58718dad52c25806b", hashResults(res...))
}

func TestGameSetMapPath(t *testing.T) {
	upd := cvar(ctestvar_nox_server_gameSettingsUpdated()).restored(t)
	path := cmemmap(0x5D4594, 2598188, 82).restored(t)
	name := cmemmap(0x85B3FC, 36, 100).restored(t)
	var res []any
	for _, cur := range []string{"", "maps\\Estate.map"} {
		for _, s := range []string{"", "maps\\Estate.map", "MAPS\\ESTATE.MAP", "maps\\other.map", "a\\b\\long.map", "nopath.map", "abc", "x\\abcd", "a very long path name that is longer than eighty characters for sure\\with a file.map"} {
			for i := range path {
				path[i] = 0xEE
			}
			for i := range name {
				name[i] = 0xEE
			}
			copy(path, cur+"\x00")
			upd.set32(0, 0)
			ret := ctest_nox_xxx_gameSetMapPath_409D70(newCstr(t, s).ptr(0))
			res = append(res, ret != nil, upd.u32(0), path.clone(), name.clone())
		}
	}
	require.Equal(t, "0e3f5198e69be8f09e767b8b8d940e488f8c96aa", hashResults(res...))
}

func TestXferIndexedDirection(t *testing.T) {
	lim := cvar(ctestvar_dword_587000_230092()).restored(t)
	dirs := cmemmap(0x587000, 192088, 8*8).restored(t)
	vals := []int32{-0x80000000, -100, -2, -1, 0, 1, 2, 100}
	for i, v := range vals {
		dirs.set32(8*i, uint32(v))
		dirs.set32(8*i+4, uint32(vals[(i+3)%8]))
	}
	out := newCmem(t, 8)
	var res []any
	for _, l := range []uint32{0, 1, 2, 0x7FFFFFFF, 0x80000000} {
		lim.set32(0, l)
		for a := int32(0); a < 8; a++ {
			res = append(res, ctest_nox_xxx_xferIndexedDirection_509E20(a, (*int2)(out.ptr(0))), out.clone())
		}
	}
	require.Equal(t, "3c9c2fbdfe191aefaf5172863ac7f643995b851e", hashResults(res...))
}

func TestApplyProtectionCRC(t *testing.T) {
	head := cvar(ctestvar_dword_5d4594_2516344()).restored(t)
	key := cvar(ctestvar_dword_5d4594_2516348()).restored(t)
	p := newCmem(t, 16)
	head.setPtr(0, p)
	key.set32(0, 0x55)
	p.set32(0, 657757300^0x55)
	args := newCmem(t, 4*6)
	for i := 0; i < 6; i++ {
		args.set32(4*i, uint32(i%3))
	}
	var res []any
	for _, v := range []uint32{0x55, 0x55 ^ 0x4, 0x55 ^ 0x14, 0x55 ^ 0x34, 0} {
		p.set32(4, v)
		for _, a1 := range []int32{1, 657757279, 657757300} {
			for _, n := range []int32{-1, 0, 1, 2, 3, 6} {
				res = append(res, ctest_nox_xxx_playerApplyProtectionCRC_56FD50(a1, args.ptr(0), n))
			}
		}
	}
	require.Equal(t, "4cdb530f364ec4905e0311f0dcd28e6364ab3a5e", hashResults(res...))
}

func TestObjectListRemove(t *testing.T) {
	first := cvar(ctestvar_dword_5d4594_2488604()).restored(t)
	last := cvar(ctestvar_dword_5d4594_2488608()).restored(t)
	var res []any
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		first.set32(0, 0)
		var objs testMems
		for i := 0; i < r.IntN(5); i++ {
			o := newObject(t)
			o.set8(464, uint8(r.IntN(4)))
			if i == 0 {
				first.setPtr(0, o)
			} else {
				objs[i-1].setPtr(460, o)
			}
			objs = append(objs, o)
		}
		if len(objs) > 0 {
			last.setPtr(0, objs[len(objs)-1])
		} else {
			last.set32(0, 0)
		}
		x := newObject(t)
		x.set8(464, 1)
		all := append(testMems{x}, objs...)
		ctest_sub_5375A0(x.addr(0))
		for len(objs) > 0 && r.IntN(4) != 0 {
			i := r.IntN(len(objs))
			ctest_sub_5375A0(objs[i].addr(0))
			res = append(res, all.ref(first.u32(0)), all.ref(last.u32(0)), all.words())
			objs = append(objs[:i:i], objs[i+1:]...)
		}
	}
	require.Equal(t, "ed9ca8d7a00666ad3295345dc4e48c035cf12da0", hashResults(res...))
}
