package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME3_1.c to GAME5_2.c that use globals: lists and lookups. The
// expected values are those of the original C code.

func TestTileCheckImageVari(t *testing.T) {
	defs := cvar(ctestvar_nox_tile_defs_arr()).restored(t)
	cur := cmemmap(0x973F18, 35912, 4).restored(t)
	vari := cvar(ctestvar_dword_5d4594_3835348()).restored(t)
	var res []any
	for _, ind := range []uint32{0, 3, 175} {
		cur.set32(0, ind)
		for _, wh := range [][2]uint8{{0, 0}, {1, 1}, {3, 4}, {255, 255}} {
			defs.set8(60*int(ind)+52, wh[0])
			defs.set8(60*int(ind)+53, wh[1])
			for _, a := range []int32{-0x80000000, -2, -1, 0, 1, 11, 12, 65024, 65025} {
				vari.set32(0, 0xEE)
				res = append(res, ctest_nox_xxx_tileCheckImageVari_51D570(a), vari.u32(0))
			}
		}
	}
	require.Equal(t, "6cd1c270d728e65c641c340ef88ed515886bd899", hashResults(res...))
}

func TestMapgenGridCell(t *testing.T) {
	grid := cvar(ctestvar_dword_5d4594_2487532()).restored(t)
	off := cvar(ctestvar_dword_5d4594_2487536()).restored(t)
	size := cvar(ctestvar_dword_5d4594_2487540()).restored(t)
	rows := newCmem(t, 4*4)
	var cells testMems
	for i := 0; i < 4; i++ {
		c := newCmem(t, 20*4)
		rows.setPtr(4*i, c)
		cells = append(cells, c)
	}
	grid.setPtr(0, rows)
	a1 := newCmem(t, 8)
	var res []any
	for _, o := range []uint32{0, 1, 0xFFFFFFFF} {
		for _, n := range []uint32{0, 3, 4} {
			off.set32(0, o)
			size.set32(0, n)
			for x := int32(-2); x < 6; x++ {
				for y := int32(-2); y < 6; y++ {
					a1.set32(0, uint32(x))
					a1.set32(4, uint32(y))
					res = append(res, cells.ref(uint32(uintptr(ctest_sub_520E60((*int2)(a1.ptr(0)))))))
				}
			}
		}
	}
	require.Equal(t, "3443673dd631a8a13a69c1f5c9247516e8e58243", hashResults(res...))
}

func TestObjectLists(t *testing.T) {
	// The list of objects of sub_537700 (by 460, with flags at 464).
	first := cvar(ctestvar_dword_5d4594_2488604()).restored(t)
	last := cvar(ctestvar_dword_5d4594_2488608()).restored(t)
	var objs testMems
	for i := 0; i < 3; i++ {
		o := newObject(t)
		o.set32(464, 0xFF)
		if i > 0 {
			objs[i-1].setPtr(460, o)
		}
		objs = append(objs, o)
	}
	first.setPtr(0, objs[0])
	last.set32(0, 7)
	var res []any
	for i := 0; i < 3; i++ {
		res = append(res, objs.ref(uint32(uintptr(ctest_sub_537700()))), objs.ref(first.u32(0)), last.u32(0))
	}
	res = append(res, objs.words())

	// Walls by position.
	walls := cvar(ctestvar_dword_5d4594_1599532()).restored(t)
	walls.set32(0, 0)
	require.Nil(t, ctest_nox_xxx_cliWallGet_5042F0(0, 0))
	var nodes testMems
	for i := 0; i < 3; i++ {
		n, w := newCmem(t, 12), newCmem(t, 36)
		w.set8(5, uint8(i))
		w.set8(6, uint8(2-i))
		n.setPtr(0, w)
		if i > 0 {
			nodes[i-1].setPtr(4, n)
		} else {
			walls.setPtr(0, n)
		}
		nodes = append(nodes, n)
	}
	for x := int32(0); x < 4; x++ {
		for y := int32(0); y < 4; y++ {
			res = append(res, nodes.ref(uint32(uintptr(ctest_nox_xxx_cliWallGet_5042F0(x, y)))))
		}
	}

	// Monsters by object, and monster definitions by type.
	mons := cvar(ctestvar_dword_5d4594_2386224()).restored(t)
	defs := cvar(ctestvar_nox_monsterBin_head_2386924()).restored(t)
	mons.set32(0, 0)
	defs.set32(0, 0)
	require.Nil(t, ctest_sub_50DE60(nil))
	require.Nil(t, ctest_nox_xxx_monsterDefByTT_517560(0))
	var ms, ds testMems
	for i := 0; i < 3; i++ {
		m, d := newCmem(t, 148), newCmem(t, 248)
		m.set32(0, uint32(100+i))
		d.set32(240, uint32(10+i))
		if i > 0 {
			ms[i-1].setPtr(140, m)
			ds[i-1].setPtr(244, d)
		} else {
			mons.setPtr(0, m)
			defs.setPtr(0, d)
		}
		ms = append(ms, m)
		ds = append(ds, d)
	}
	for i := uint32(0); i < 4; i++ {
		res = append(res, ms.ref(uint32(uintptr(ctest_sub_50DE60((*nox_object_t)(unsafe.Pointer(uintptr(99+i))))))))
		res = append(res, ds.ref(uint32(uintptr(ctest_nox_xxx_monsterDefByTT_517560(int32(9+i))))))
	}
	require.Equal(t, "ff0b06fcb8f8041e3d5145daba2e33b6267b46de", hashResults(res...))
}

func TestNamedIndexes(t *testing.T) {
	cnt := cvar(ctestvar_dword_5d4594_2487248()).restored(t)
	stack := cmemmap(0x973F18, 16200, 12*4).restored(t)
	for i := 0; i < 12; i++ {
		stack.set32(4*i, uint32(i+1))
	}
	a, b, c := newCmem(t, 4), newCmem(t, 4), newCmem(t, 4)
	var res []any
	for _, n := range []uint32{0, 1, 4, 0x80000000} {
		cnt.set32(0, n)
		res = append(res, ctest_sub_51DE30(a.ptr(0), b.ptr(0), c.ptr(0)), cnt.u32(0), a.u32(0), b.u32(0), c.u32(0))
	}

	names := cvar(ctestvar_dword_5d4594_2487672()).restored(t)
	nnames := cvar(ctestvar_dword_5d4594_2487676()).restored(t)
	arr := newCmem(t, 64*3)
	for i, s := range []string{"alpha", "beta", "alpha"} {
		copy(arr[64*i:], s)
	}
	names.setPtr(0, arr)
	tiles := cvar(ctestvar_dword_5d4594_251572()).restored(t)
	tnames := cmemmap(0x85B3FC, 28644, 60*3).restored(t)
	for i := range tnames {
		tnames[i] = 0
	}
	for i, s := range []string{"tile", "wall", "x"} {
		copy(tnames[60*i:], s)
	}
	require.Equal(t, int32(-1), ctest_sub_543FB0(nil))
	for _, n := range []uint32{0, 1, 3, 0x80000000} {
		nnames.set32(0, n)
		tiles.set32(0, n)
		for _, s := range []string{"alpha", "beta", "gamma", "", "tile", "wall", "x"} {
			res = append(res, ctest_sub_5268F0(newCstr(t, s).ptr(0)), ctest_sub_543FB0(newCstr(t, s).ptr(0)))
		}
	}
	require.Equal(t, "54299fc68780b450f748fc3432ec72814c610797", hashResults(res...))
}

func TestSub4D0F30(t *testing.T) {
	cnt := cvar(ctestvar_dword_5d4594_1548476()).restored(t)
	g1548480 := cvar(ctestvar_dword_5d4594_1548480()).restored(t)
	arr := cmemmap(0x5D4594, 1525156, 32*5).restored(t)
	// (The count is unsigned: a negative one is a huge one.)
	for _, n := range []uint32{0, 3, 5} {
		for i := range arr {
			arr[i] = 0xEE
		}
		cnt.set32(0, n)
		ctest_sub_4D0F30()
		require.Equal(t, uint32(1000), g1548480.u32(0))
		for i := 0; i < 5; i++ {
			exp := uint32(0xEEEEEEEE)
			if int32(n) > int32(i) {
				exp = 0
			}
			require.Equal(t, []uint32{exp, exp, 0xEEEEEEEE}, []uint32{arr.u32(32 * i), arr.u32(32*i + 4), arr.u32(32*i + 8)})
		}
	}
}

func TestScriptObjects(t *testing.T) {
	dirty := cvar(ctestvar_dword_587000_237036()).restored(t)
	lists := cmemmap(0x5D4594, 2386620, 208).restored(t)
	free, used := 0, 200
	var objs testMems
	for i := 0; i < 4; i++ {
		o := newObject(t)
		o.set32(44, uint32(10+i%3))
		o.set32(16, uint32(i/3)*0x20)
		objs = append(objs, o)
	}
	all := append(testMems{lists}, objs...)
	// fill resets the lists, and uses 4 entries for the objects.
	fill := func() {
		ctest_sub_511D20()
		for i, o := range objs {
			e := lists.addr(8 + 12*i)
			ctest_sub_511CE0(lists.ptr(free), e)
			lists.setPtr(8+12*i, o)
			ctest_sub_511CB0(lists.ptr(used), e)
		}
	}
	var res []any
	dirty.set32(0, 1)
	ctest_sub_511D20()
	res = append(res, dirty.u32(0), all.words())
	for _, d := range []uint32{0, 1} {
		fill()
		for _, a := range []int32{9, 10, 11, 12} {
			dirty.set32(0, d)
			res = append(res, all.ref(uint32(uintptr(ctest_nox_xxx_script_511C50(a)))), all.words())
		}
	}
	fill()
	dirty.set32(0, 1)
	res = append(res, all.ref(uint32(ctest_sub_511DE0((*nox_object_t)(objs[0].ptr(0))))), all.ref(uint32(ctest_sub_511E20())), all.words())
	dirty.set32(0, 0)
	for _, o := range append(testMems{nil}, objs...) {
		res = append(res, all.ref(uint32(ctest_sub_511DE0((*nox_object_t)(ptrOf(o))))), all.words())
	}
	fill()
	res = append(res, all.ref(uint32(ctest_sub_511E20())), all.words())
	lists.set32(used, 0)
	res = append(res, all.ref(uint32(ctest_sub_511E20())), all.ref(uint32(ctest_sub_511DE0((*nox_object_t)(objs[0].ptr(0))))), ctest_nox_xxx_script_511C50(10))
	require.Equal(t, "c1b38e5e2936b6d5202acddca6401fb63bc76664", hashResults(res...))
}

func TestUnlinkLists(t *testing.T) {
	shadows := cvar(ctestvar_dword_5d4594_1556856()).restored(t)
	sentries := cvar(ctestvar_dword_5d4594_2386564()).restored(t)
	votes := cvar(ctestvar_dword_5d4594_1599656()).restored(t)
	spawns := cvar(ctestvar_dword_5d4594_2386212()).restored(t)
	var res []any
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		shadows.set32(0, 0)
		sentries.set32(0, 0)
		votes.set32(0, 0)
		spawns.set32(0, 0)
		var os, vs, ss testMems
		for i := 0; i < 1+r.IntN(4); i++ {
			o := newObject(t)
			// The objects with the flag 0x10000 are those in the list.
			o.set32(16, []uint32{0, 0x400000, 0x80000000, 0x80400000}[r.IntN(4)])
			o.set32(468, 0xEE)
			o.set32(472, 0xEE)
			ctest_nox_xxx_unitNewAddShadow_4DA9A0((*nox_object_t)(o.ptr(0)))
			os = append(os, o)
			v := newCmem(t, 52)
			ctest_nox_xxx_voteAddMB_506AD0((*nox_vote_t)(v.ptr(0)))
			vs = append(vs, v)
			s := newCmem(t, 12)
			ctest_sub_50E110((*nox_spawn_t)(s.ptr(0)))
			ss = append(ss, s)
		}
		// Sentries: by 496 and 500.
		for i, o := range os {
			if i > 0 {
				o.setPtr(500, os[i-1])
				os[i-1].setPtr(496, o)
			} else {
				sentries.setPtr(0, o)
			}
		}
		all := append(append(append(testMems{}, os...), vs...), ss...)
		res = append(res, all.ref(shadows.u32(0)), all.words())
		for len(os) > 0 {
			i := r.IntN(len(os))
			ctest_nox_xxx_action_4DA9F0((*nox_object_t)(os[i].ptr(0)))
			ctest_nox_xxx_sentryUpdateList_510FD0(os[i].ptr(0))
			res = append(res, all.ref(uint32(ctest_sub_506810((*nox_vote_t)(vs[i].ptr(0))))), all.ref(uint32(ctest_sub_50E1B0((*nox_spawn_t)(ss[i].ptr(0))))))
			res = append(res, all.ref(shadows.u32(0)), all.ref(sentries.u32(0)), all.ref(votes.u32(0)), all.ref(spawns.u32(0)), all.words())
			os = append(os[:i:i], os[i+1:]...)
			vs = append(vs[:i:i], vs[i+1:]...)
			ss = append(ss[:i:i], ss[i+1:]...)
		}
	}
	require.Equal(t, "3de10198e8146aa20e55c30d0b6d811ce43c0b2c", hashResults(res...))
}

func TestProtections(t *testing.T) {
	head := cvar(ctestvar_dword_5d4594_2516344()).restored(t)
	key := cvar(ctestvar_dword_5d4594_2516348()).restored(t)
	swaps := cmemmap(0x5D4594, 2516360, 4).restored(t)
	head.set32(0, 0)
	require.Nil(t, ctest_sub_56F590(0))
	require.Nil(t, ctest_sub_56F6F0(0))
	var ps testMems
	for i := 0; i < 3; i++ {
		p := newCmem(t, 16)
		p.set32(0, uint32(0x27350000+i))
		p.set32(4, uint32(i))
		if i > 0 {
			ps[i-1].setPtr(8, p)
		} else {
			head.setPtr(0, p)
		}
		ps = append(ps, p)
	}
	var res []any
	for _, k := range []uint32{0, 0x55} {
		key.set32(0, k)
		for i := int32(-1); i < 4; i++ {
			res = append(res, ps.ref(uint32(uintptr(ctest_sub_56F590(0x27350000^int32(k)+i)))), ps.ref(uint32(uintptr(ctest_sub_56F6F0(i)))))
		}
	}
	key.set32(0, 0)
	swaps.set32(0, 5)
	ctest_sub_56F720(nil, (*nox_protection_t)(ps[0].ptr(0)))
	ctest_sub_56F720((*nox_protection_t)(ps[0].ptr(0)), nil)
	ctest_sub_56F720((*nox_protection_t)(ps[0].ptr(0)), (*nox_protection_t)(ps[2].ptr(0)))
	key.set32(0, 9)
	ctest_sub_56F720((*nox_protection_t)(ps[1].ptr(0)), (*nox_protection_t)(ps[2].ptr(0)))
	res = append(res, swaps.u32(0), ps.words())

	// Checks of strings by their CRCs.
	data := newCmem(t, 8)
	copy(data, "abcdefg")
	key.set32(0, 0x1234)
	for i, p := range ps {
		p.set32(0, uint32(657757279+i)^0x1234)
	}
	ps[0].set32(4, 0x1234^uint32(ctest_nox_xxx_protectionStringCRCLen_56FAE0(data.ptr(0), 7)))
	ps[1].set32(4, 0x1234^uint32(ctest_nox_xxx_protectionStringCRCLen_56FAE0(data.ptr(0), 7)))
	for _, a3 := range []int32{657757278, 657757279, 657757280, 657757281, 657757282} {
		res = append(res, ctest_sub_56FB00(data.ptr(0), 7, a3), ctest_sub_56FB00(data.ptr(0), 6, a3))
	}
	require.Equal(t, "1f592b959c5a420ff9df369bef2041fa49182f43", hashResults(res...))
}

func TestPlayerIcons(t *testing.T) {
	on := cvar(ctestvar_dword_5d4594_1320964()).restored(t)
	g1320944 := cvar(ctestvar_dword_5d4594_1320944()).restored(t)
	g1320948 := cvar(ctestvar_dword_5d4594_1320948()).restored(t)
	a1 := newCmem(t, 4)
	var res []any
	for _, o := range []uint32{0, 1} {
		for _, b := range []uint8{0, 1, 2, 3, 0xFC, 0xFF} {
			on.set32(0, o)
			g1320944.set32(0, 0xEE)
			g1320948.set32(0, 0xEE)
			a1.set8(2, b)
			r := ctest_sub_4C1BC0(a1.addr(0))
			if r == a1.addr(0) {
				r = -1
			}
			res = append(res, r, g1320944.u32(0), g1320948.u32(0))
		}
	}

	win := cvar(ctestvar_dword_5d4594_1321040()).restored(t)
	g1321024 := cvar(ctestvar_dword_5d4594_1321024()).restored(t)
	mode := cmemmap(0x587000, 184448, 4).restored(t)
	icons := cmemmap(0x5D4594, 1321008, 24).restored(t)
	for i := 0; i < 6; i++ {
		icons.set32(4*i, uint32(0x100+i))
	}
	g1321024.set32(0, 0x200)
	w := newCmem(t, ctestWindowSize)
	for _, withWin := range []bool{false, true} {
		win.set32(0, 0)
		if withWin {
			win.setPtr(0, w)
		}
		for _, a := range []int32{0, 2, 3, 4, 5, 6, -1} {
			for i := range w {
				w[i] = 0
			}
			res = append(res, ctest_sub_4C1CA0(a), mode.u32(0), w.clone())
		}
	}
	require.Equal(t, "836f9aeed0a780e256ef5cb010d471d39abeb91c", hashResults(res...))
}
