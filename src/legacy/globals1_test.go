package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server/mapio"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME1.c and GAME1_1.c that use globals. The expected values are
// those of the original C code.

func TestServerSettingsFlags(t *testing.T) {
	flags := cvar(ctestvar_dword_5d4594_3484()).restored(t)
	upd := cvar(ctestvar_nox_server_gameSettingsUpdated()).restored(t)
	plrs := cmemmap(0x5D4594, 3464, 4).restored(t)

	ctest_nox_server_gameSettingsUpdated_40A670()
	require.Equal(t, int32(1), ctest_nox_server_gameDoSwitchMap_40A680())
	ctest_nox_server_gameUnsetMapLoad_40A690()
	require.Equal(t, int32(0), ctest_nox_server_gameDoSwitchMap_40A680())
	upd.set32(0, 0xFFFFFFFF)
	require.Equal(t, int32(-1), ctest_nox_server_gameDoSwitchMap_40A680())

	var res []any
	vals := []uint32{0, 1, 6, 0x80, 0xFF, 0x80000000, 0xFFFFFFFF}
	for _, v := range vals {
		for _, a := range vals {
			for _, u := range []uint32{0, 1, 5} {
				flags.set32(0, v)
				upd.set32(0, u)
				require.Equal(t, int32(v), ctest_nox_xxx_getServerSubFlags_409E60())
				res = append(res, ctest_sub_409E40(int32(a)), flags.u32(0), upd.u32(0))
				flags.set32(0, v)
				upd.set32(0, u)
				res = append(res, ctest_sub_409EC0(int32(a)), flags.u32(0), upd.u32(0))
				plrs.set32(0, v)
				upd.set32(0, u)
				res = append(res, ctest_nox_xxx_servSetPlrLimit_409F80(int32(a)), plrs.u32(0), upd.u32(0))
			}
		}
	}
	require.Equal(t, "a42576512c5f7c4a8318e0078db406dbed9fc5f5", hashResults(res...))
}

func TestGame1Globals(t *testing.T) {
	g10984 := cvar(ctestvar_dword_5d4594_10984()).restored(t)
	g371692 := cvar(ctestvar_dword_5d4594_371692()).restored(t)
	g526276 := cvar(ctestvar_dword_5d4594_526276()).restored(t)
	g527988 := cvar(ctestvar_dword_5d4594_527988()).restored(t)
	g251744 := cvar(ctestvar_dword_5d4594_251744()).restored(t)
	g4134 := []cmem{
		cvar(ctestvar_dword_5d4594_251708()).restored(t), cvar(ctestvar_dword_5d4594_251712()).restored(t),
		cvar(ctestvar_dword_5d4594_251716()).restored(t), cvar(ctestvar_dword_5d4594_251720()).restored(t),
	}
	g41E3 := []cmem{
		cvar(ctestvar_dword_5d4594_528252()).restored(t), cvar(ctestvar_dword_5d4594_528256()).restored(t),
		cvar(ctestvar_dword_5d4594_528260()).restored(t), cvar(ctestvar_dword_5d4594_528264()).restored(t),
	}
	for _, v := range []uint32{0, 1, 0x80000000, 0xFFFFFFFF} {
		g10984.set32(0, v+1)
		ctest_sub_40E090()
		require.Equal(t, uint32(0), g10984.u32(0))
		g371692.set32(0, v+1)
		ctest_sub_4164F0()
		require.Equal(t, uint32(0), g371692.u32(0))
		g526276.set32(0, v)
		require.Equal(t, int32(v), ctest_sub_417DC0())
		g527988.set32(0, v)
		require.Equal(t, int32(v), ctest_sub_41E2F0())
		g251744.set32(0, v)
		require.Equal(t, int32(bool2int(v != 0)), ctest_sub_4139B0())
		for _, g := range g4134 {
			g.set32(0, v+1)
		}
		require.Equal(t, int32(0), ctest_sub_4134D0())
		for _, g := range g4134 {
			require.Equal(t, uint32(0), g.u32(0))
		}
		for _, g := range g41E3 {
			g.set32(0, v+1)
		}
		require.Equal(t, int32(0), ctest_sub_41E370())
		for _, g := range g41E3 {
			require.Equal(t, uint32(0), g.u32(0))
		}
	}
}

func TestFreeLists(t *testing.T) {
	walls := cvar(ctestvar_dword_5d4594_251560()).restored(t)
	tiles := cvar(ctestvar_dword_5d4594_588084()).restored(t)
	walls.set32(0, 0)
	tiles.set32(0, 0)
	require.Nil(t, ctest_nox_xxx_wallSecretGetFirstWall_410780())
	var ws, ts []cmem
	for i := 0; i < 3; i++ {
		w, tl := newCmem(t, 8), newCmem(t, 20)
		w.set32(0, 0xEE)
		tl.set32(16, 0xEE)
		require.Equal(t, w.ptr(0), ctest_nox_xxx_wallSecretBlock_410760((*nox_wall_secret_t)(w.ptr(0))))
		require.Equal(t, w.ptr(0), ctest_nox_xxx_wallSecretGetFirstWall_410780())
		require.Equal(t, tl.addr(0), ctest_nox_xxx_tileFreeTileOne_4221E0((*mapio.Tile)(tl.ptr(0))))
		require.Equal(t, uint32(tl.addr(0)), tiles.u32(0))
		ws = append(ws, w)
		ts = append(ts, tl)
	}
	require.Equal(t, []uint32{0, uint32(ws[0].addr(0)), uint32(ws[1].addr(0))}, []uint32{ws[0].u32(0), ws[1].u32(0), ws[2].u32(0)})
	require.Equal(t, []uint32{0, uint32(ts[0].addr(0)), uint32(ts[1].addr(0))}, []uint32{ts[0].u32(16), ts[1].u32(16), ts[2].u32(16)})
}

func TestSpellPairs(t *testing.T) {
	cnt := cvar(ctestvar_dword_587000_66116()).restored(t)
	tbl := cmemmap(0x587000, 66000, 4*32).restored(t)
	obj := newObject(t)
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		for i := 0; i < 32; i++ {
			tbl.set32(4*i, []uint32{uint32(r.IntN(8)), uint32(r.IntN(40)), 0xFF, 0x80000000}[r.IntN(4)])
		}
		cnt.set32(0, []uint32{0, 1, 2, uint32(r.IntN(30)), 29, 0xFFFFFFFF, 0x80000000}[r.IntN(7)])
		obj.set32(340, r.Uint32())
		res = append(res, ctest_sub_424D00(), ctest_sub_424D20(int32(r.IntN(8))), ctest_sub_424CB0((*nox_object_t)(intPtr(obj.addr(0)))))
	}
	require.Equal(t, "e2d42741bd2c638669a3963fc2e5e84cd219e7bb", hashResults(res...))
}

func TestSub41FBE0(t *testing.T) {
	idx := cvar(ctestvar_dword_587000_60044()).restored(t)
	a, b := newCmem(t, 4), newCmem(t, 4)
	idx.set32(0, 0xFFFFFFFF)
	a.set32(0, 7)
	require.Equal(t, int32(0), ctest_sub_41FBE0(a.ptr(0), b.ptr(0)))
	require.Equal(t, []uint32{7, 0}, []uint32{a.u32(0), b.u32(0)})
	for _, i := range []uint32{0, 1, 5, 100} {
		idx.set32(0, i)
		require.Equal(t, int32(1), ctest_sub_41FBE0(a.ptr(0), b.ptr(0)))
		require.Equal(t, uint32(cmemmap(0x5D4594, uintptr(531660+24*i), 4).addr(0)), a.u32(0))
		require.Equal(t, uint32(cmemmap(0x5D4594, uintptr(531670+24*i), 4).addr(0)), b.u32(0))
	}
}

// polygonSlots are the memory map slots of polygon angles (n of 16 bytes) or of polygons (n of 140
// bytes), with the global of their count.
func polygonSlots(t *testing.T, size int) (slots, next cmem) {
	if size == 16 {
		return cmemmap(0x5D4594, 535844, 16*1024).restored(t), cvar(ctestvar_nox_xxx_polygonNextAngle_587000_60356()).restored(t)
	}
	return cmemmap(0x5D4594, 552228, 140*40).restored(t), cvar(ctestvar_nox_xxx_polygonNextIdx_587000_60352()).restored(t)
}

func TestPolygonAngles(t *testing.T) {
	slots, next := polygonSlots(t, 16)
	var res []any
	base := slots.addr(0)
	for seed := uint64(0); seed < 500; seed++ {
		r := newTestRand(seed)
		for i := 0; i < 40; i++ {
			slots.set32(16*i+12, uint32(r.IntN(2))*uint32(r.IntN(3)+1))
		}
		n := []uint32{0, 1, 2, uint32(r.IntN(40)), uint32(r.IntN(40))}[r.IntN(5)]
		next.set32(0, n)
		p := ctest_nox_xxx_polygon_420CA0()
		res = append(res, int32(uintptr(p))-base*bool2int32(p != nil))
		cur := newCmem(t, 4)
		cur.set32(0, []uint32{0, 1, uint32(r.IntN(40)), 0xFFFFFFFF}[r.IntN(4)])
		p = ctest_nox_xxx_polygon_420CD0((*mapio.PolygonVertex)(cur.ptr(0)))
		res = append(res, int32(uintptr(p))-base*bool2int32(p != nil))
		res = append(res, ctest_sub_420D10(), next.u32(0))
	}
	require.Equal(t, "780a3094f05dd075e771750979a960711f0b1d02", hashResults(res...))

	// Clears the first word of the 1023 slots after the first, and resets the count.
	slots, next = polygonSlots(t, 16)
	for i := range slots {
		slots[i] = byte(i | 1)
	}
	next.set32(0, 7)
	p := ctest_sub_421010()
	require.Equal(t, cmemmap(0x5D4594, 552240, 4).ptr(0), p)
	require.Equal(t, uint32(1), next.u32(0))
	for i := 0; i < 1024; i++ {
		for j := 0; j < 16; j++ {
			exp := byte((16*i + j) | 1)
			if i > 0 && j >= 12 {
				exp = 0
			}
			require.Equal(t, exp, slots[16*i+j], "%d %d", i, j)
		}
	}
}

func bool2int32(v bool) int32 {
	return int32(bool2int(v))
}

func TestPolygons(t *testing.T) {
	slots, next := polygonSlots(t, 140)
	var res []any
	base := slots.addr(0)
	for seed := uint64(0); seed < 500; seed++ {
		r := newTestRand(seed)
		for i := 0; i < 40; i++ {
			slots.set32(140*i+84, uint32(r.IntN(2))*uint32(r.IntN(3)+1))
		}
		n := []uint32{0, 1, 2, uint32(r.IntN(40)), uint32(r.IntN(40))}[r.IntN(5)]
		next.set32(0, n)
		p := ctest_nox_xxx_polygonGetNext_4210A0()
		res = append(res, int32(uintptr(p))-base*bool2int32(p != nil))
		cur := newCmem(t, 84)
		cur.set32(80, []uint32{0, 1, uint32(r.IntN(40)), 0xFFFFFFFF}[r.IntN(4)])
		p = ctest_sub_4210E0((*mapio.MapPolygon)(intPtr(cur.addr(0))))
		res = append(res, int32(uintptr(p))-base*bool2int32(p != nil))
		res = append(res, ctest_sub_421130(), next.u32(0))
	}
	require.Equal(t, "d5146ba65120299d7507f0672bbf1ed50d99da7d", hashResults(res...))
}

func TestSub421040(t *testing.T) {
	remaps := cvar(ctestvar_dword_5d4594_588068()).restored(t)
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		remaps.set32(0, 0)
		var prev cmem
		for i := 0; i < r.IntN(5); i++ {
			m := newCmem(t, 12)
			m.set32(0, uint32(100+r.IntN(10)))
			m.set32(4, uint32(r.IntN(6)))
			if prev == nil {
				remaps.setPtr(0, m)
			} else {
				prev.setPtr(8, m)
			}
			prev = m
		}
		poly, pts := newCmem(t, 132), newCmem(t, 4*8)
		poly.setPtr(108, pts)
		for i := 0; i < 8; i++ {
			pts.set32(4*i, uint32(r.IntN(6)))
		}
		poly.set16(128, uint16(r.IntN(9)))
		ctest_sub_421040((*mapio.MapPolygon)(intPtr(poly.addr(0))))
		res = append(res, pts.clone())
	}
	require.Equal(t, "2a4ae90974fccfabc44324838f683ee55707d57b", hashResults(res...))
}

func TestNamedLists(t *testing.T) {
	list41F := cvar(ctestvar_dword_5d4594_531648()).restored(t)
	sets := cvar(ctestvar_dword_5d4594_588120()).restored(t)
	names := []string{"Alpha", "beta", "Gamma", ""}
	var res []int
	for seed := uint64(0); seed < 200; seed++ {
		r := newTestRand(seed)
		list41F.set32(0, 0)
		sets.set32(0, 0)
		var ents, ss []cmem
		for i := 0; i < r.IntN(5); i++ {
			e := newCmem(t, 24)
			name := names[r.IntN(len(names))]
			d := newCmem(t, 36+len(name)+1)
			copy(d[36:], name)
			e.setPtr(0, d)
			s := newCmem(t, 84)
			s.setPtr(0, newCstr(t, name))
			if i == 0 {
				list41F.setPtr(0, e)
				sets.setPtr(0, s)
			} else {
				ents[i-1].setPtr(20, e)
				ss[i-1].setPtr(76, s)
			}
			ents = append(ents, e)
			ss = append(ss, s)
		}
		name := names[r.IntN(len(names))]
		var str unsafe.Pointer
		if r.IntN(5) != 0 {
			str = newCstr(t, name).ptr(0)
		}
		e, s := ctest_sub_41F790(str), ctest_nox_xxx_getDefaultSoundSet_424350(str)
		ie, is := -1, -1
		for i := range ents {
			if ents[i].ptr(0) == e {
				ie = i
			}
			if ss[i].ptr(0) == s {
				is = i
			}
		}
		if ie < 0 {
			require.Nil(t, e)
		}
		if is < 0 {
			require.Nil(t, s)
		}
		res = append(res, ie, is)
	}
	require.Equal(t, "b0bd2a5a7fd40cbeabcfaa962c042c91a1e52f68", hashResults(res))
}
