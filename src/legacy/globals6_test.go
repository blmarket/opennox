package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME3.c to GAME5_2.c (and some others) that use globals. The
// expected values are those of the original C code.

func TestGame3To5Getters(t *testing.T) {
	for _, c := range []struct {
		g   cmem
		get func() int32
		neq bool
	}{
		{cvar(ctestvar_dword_5d4594_1307716()), ctest_sub_4A28B0, true},
		{cvar(ctestvar_dword_5d4594_1319056()), ctest_sub_4BFD30, false},
		{cvar(ctestvar_dword_5d4594_1320964()), ctest_sub_4C12C0, false},
		{cvar(ctestvar_dword_5d4594_1599596()), ctest_sub_502A20, false},
		{cvar(ctestvar_dword_5d4594_1599656()), ctest_sub_5071C0, true},
		{cvar(ctestvar_dword_5d4594_2488604()), ctest_sub_537740, false},
		{cvar(ctestvar_dword_5d4594_2523804()), ctest_nox_xxx_get_57AF20, false},
		{cvar(ctestvar_dword_5d4594_1550916()), ctest_sub_4D42C0, false},
		{cvar(ctestvar_dword_5d4594_2487576()), ctest_sub_5259E0, false},
	} {
		c.g.restored(t)
		for _, v := range []uint32{0, 1, 0x80000000, 0xFFFFFFFF} {
			c.g.set32(0, v)
			exp := int32(v)
			if c.neq {
				exp = bool2int32(v != 0)
			}
			require.Equal(t, exp, c.get())
		}
	}
	for _, c := range []struct {
		g   cmem
		clr func()
	}{
		{cvar(ctestvar_dword_5d4594_1321800()), ctest_sub_4C5050},
		{cvar(ctestvar_dword_5d4594_2386564()), ctest_sub_510E50},
		{cvar(ctestvar_dword_5d4594_2487244()), ctest_sub_51D0E0},
		{cvar(ctestvar_dword_5d4594_1098616()), ctest_sub_479680},
	} {
		c.g.restored(t)
		c.g.set32(0, 7)
		c.clr()
		require.Equal(t, uint32(0), c.g.u32(0))
	}
	g1599540 := cvar(ctestvar_dword_5d4594_1599540()).restored(t)
	g2487560 := cvar(ctestvar_dword_5d4594_2487560()).restored(t)
	g2488620 := cvar(ctestvar_dword_5d4594_2488620()).restored(t)
	m := newCmem(t, 4)
	g1599540.setPtr(0, m)
	g2487560.setPtr(0, m)
	require.Equal(t, m.ptr(0), ctest_sub_5049D0())
	require.Equal(t, m.ptr(0), ctest_nox_xxx_mapGenGetTopRoom_521710())
	g2488620.set32(0, 0)
	require.Equal(t, uint32(0), ctest_sub_537760())
	g2488620.set32(0, 5)
	require.Equal(t, uint32(cmemmap(0x5D4594, 2488612, 4).addr(0)), ctest_sub_537760())
}

func TestGame3To5Setters(t *testing.T) {
	g171388 := cvar(ctestvar_dword_587000_171388()).restored(t)
	g1556136 := cvar(ctestvar_dword_5d4594_1556136()).restored(t)
	g3835364 := cvar(ctestvar_dword_5d4594_3835364()).restored(t)
	g3835368 := cvar(ctestvar_dword_5d4594_3835368()).restored(t)
	g1319260 := cvar(ctestvar_dword_5d4594_1319260()).restored(t)
	g1319264 := cvar(ctestvar_dword_5d4594_1319264()).restored(t)
	g1556128 := cvar(ctestvar_dword_5d4594_1556128()).restored(t)
	prev := cmemmap(0x5D4594, 1556132, 4).restored(t)
	var res []any
	for _, v := range []uint32{0, 1, 2, 0x80000000, 0xFFFFFFFF} {
		require.Equal(t, int32(v), ctest_sub_4A7A60(int32(v)))
		require.Equal(t, v, g171388.u32(0))
		require.Equal(t, int32(v), ctest_sub_4D71E0(int32(v)))
		require.Equal(t, v, g1556136.u32(0))
		g3835364.set32(0, 7)
		g3835368.set32(0, 7)
		res = append(res, ctest_sub_526C40(int32(v)), g3835364.u32(0), ctest_sub_526C80(int32(v)), g3835368.u32(0))
		require.Equal(t, int32(v), ctest_sub_4C05F0(int32(v), int32(v+1)))
		require.Equal(t, []uint32{v, v + 1}, []uint32{g1319264.u32(0), g1319260.u32(0)})
		g1556128.set32(0, v+5)
		require.Equal(t, int32(v+5), ctest_sub_4D72D0(int32(v)))
		require.Equal(t, []uint32{v, v + 5}, []uint32{g1556128.u32(0), prev.u32(0)})
	}
	require.Equal(t, "058350e775cb5e8636768787cbcded9855f59140", hashResults(res...))
}

func TestTileCheckBytes(t *testing.T) {
	on := cvar(ctestvar_dword_5d4594_2489436()).restored(t)
	n := cvar(ctestvar_dword_5d4594_251572()).restored(t)
	b3 := cvar(ctestvar_dword_5d4594_3835356()).restored(t)
	b4 := cvar(ctestvar_dword_5d4594_3835360()).restored(t)
	tiles := cmemmap(0x85B3FC, 28688, 60*8).restored(t)
	for i := 0; i < 8; i++ {
		tiles.set16(60*i, uint16(i*2))
	}
	var res []any
	for _, cnt := range []uint32{0, 1, 5, 0x80000000} {
		for _, a := range []int32{-0x80000000, -1, 0, 1, 2, 4, 5, 7} {
			n.set32(0, cnt)
			on.set32(0, 0)
			b3.set32(0, 0xEE)
			res = append(res, ctest_nox_xxx_tileCheckByte3_544070(a), on.u32(0), b3.u32(0))
			for _, v3 := range []uint32{0, 0xFFFFFFFF} {
				for _, o := range []uint32{0, 1} {
					on.set32(0, o)
					b3.set32(0, v3)
					b4.set32(0, 0xEE)
					res = append(res, ctest_nox_xxx_tileCheckByte4_5440A0(a), b4.u32(0))
				}
			}
		}
	}
	require.Equal(t, "61c58390dde2dbfc1b9eb2ea3b8eba1cd601ef0b", hashResults(res...))
}

func TestGame3To5Arrays(t *testing.T) {
	g1307720 := cvar(ctestvar_dword_5d4594_1307720()).restored(t)
	arr := cmemmap(0x5D4594, 1307316, 4*16).restored(t)
	for i := 0; i < 16; i++ {
		arr.set32(4*i, uint32(100+i))
	}
	var res []any
	for _, cnt := range []uint32{0, 5, 16, 0x80000000} {
		g1307720.set32(0, cnt)
		for a := int32(-1); a < 16; a++ {
			if a >= 0 || cnt == 0x80000000 {
				res = append(res, ctest_sub_4A28C0(a))
			}
		}
	}
	idx := cvar(ctestvar_dword_5d4594_1599576()).restored(t)
	cnt := cvar(ctestvar_dword_5d4594_1599596()).restored(t)
	names := cvar(ctestvar_dword_5d4594_2487672()).restored(t)
	m := newCmem(t, 4)
	idx.setPtr(0, m)
	names.setPtr(0, m)
	for _, c := range []uint32{0, 3, 0x80000000, 0xFFFFFFFF} {
		cnt.set32(0, c)
		for _, a := range []int32{-1, 0, 1, 3, 4} {
			p := ctest_sub_5029F0(a)
			if p != 0 {
				p -= m.addr(0)
			}
			res = append(res, p)
		}
	}
	for _, a := range []int32{-1, 0, 1, 5} {
		require.Equal(t, uint32(64*a), uint32(ctest_sub_526AA0(a))-uint32(m.addr(0)))
	}
	require.Equal(t, "2a10111f937b71de80551462e54187a39f1d5738", hashResults(res...))
}

func TestGame3To5Lists(t *testing.T) {
	g2491552 := cvar(ctestvar_dword_5d4594_2491552()).restored(t)
	votes := cvar(ctestvar_dword_5d4594_1599656()).restored(t)
	spawns := cvar(ctestvar_dword_5d4594_2386212()).restored(t)
	g2491552.set32(0, 0)
	votes.set32(0, 0)
	spawns.set32(0, 0)
	var ms, vs, ss testMems
	for i := 0; i < 3; i++ {
		m := newCmem(t, 40)
		m.set32(28, uint32(i%2))
		m.set32(36, 0xEE)
		ctest_sub_548830(m.addr(0))
		ctest_sub_548830(m.addr(0))
		ms = append(ms, m)
		v := newCmem(t, 52)
		v.set32(48, 0xEE)
		require.Equal(t, v.addr(0), ctest_nox_xxx_voteAddMB_506AD0((*nox_vote_t)(v.ptr(0))))
		vs = append(vs, v)
		s := newCmem(t, 12)
		s.set32(8, 0xEE)
		require.Equal(t, s.addr(0), ctest_sub_50E110((*nox_spawn_t)(s.ptr(0))))
		ss = append(ss, s)
	}
	all := append(append(append(testMems{}, ms...), vs...), ss...)
	res := []any{all.ref(g2491552.u32(0)), all.ref(votes.u32(0)), all.ref(spawns.u32(0)), all.words()}
	require.Equal(t, "ad553c01a6c3ee28b7af9f4be45e9077430fd537", hashResults(res...))
}

func TestGame3To5Misc(t *testing.T) {
	require.Equal(t, int32(-2), ctest_nox_gui_getWindowOffs_46AA20(nil, newCmem(t, 4).ptr(0), newCmem(t, 4).ptr(0)))
	w, px, py := newCmem(t, ctestWindowSize), newCmem(t, 4), newCmem(t, 4)
	px.set32(0, 7)
	require.Equal(t, int32(-2), ctest_nox_gui_getWindowOffs_46AA20(nil, px.ptr(0), py.ptr(0)))
	require.Equal(t, []uint32{0, 0}, []uint32{px.u32(0), py.u32(0)})
	w.set32(16, 0xFFFFFFF0)
	w.set32(20, 30)
	require.Equal(t, int32(0), ctest_nox_gui_getWindowOffs_46AA20((*nox_window)(w.ptr(0)), px.ptr(0), py.ptr(0)))
	require.Equal(t, []uint32{0xFFFFFFF0, 30}, []uint32{px.u32(0), py.u32(0)})

	strs := cvar(ctestvar_dword_5d4594_1599628()).restored(t)
	tbl := cmemmap(0x973F18, 26664, 4*1024).restored(t)
	s := newCmem(t, 4)
	for _, n := range []uint32{0, 5, 1023} {
		strs.set32(0, n)
		require.Equal(t, int32(n), ctest_sub_512E80(s.ptr(0)))
		require.Equal(t, []uint32{n + 1, uint32(s.addr(0))}, []uint32{strs.u32(0), tbl.u32(4 * int(n))})
	}
	for _, n := range []uint32{1024, 2000} {
		strs.set32(0, n)
		require.Equal(t, int32(n-1), ctest_sub_512E80(s.ptr(0)))
		require.Equal(t, n, strs.u32(0))
	}
	// A negative count is less than 1024 (and the offset of 0x80000000 wraps to 0).
	strs.set32(0, 0x80000000)
	tbl.set32(0, 0)
	require.Equal(t, int32(-0x80000000), ctest_sub_512E80(s.ptr(0)))
	require.Equal(t, []uint32{0x80000001, uint32(s.addr(0))}, []uint32{strs.u32(0), tbl.u32(0)})

	shield := cvar(ctestvar_dword_5d4594_1313788()).restored(t)
	ids := cmemmap(0x5D4594, 1313748, 36).restored(t)
	for i := 0; i < 9; i++ {
		ids.set32(4*i, uint32(10+i))
	}
	d, a2 := newCmem(t, 436), newCmem(t, 4)
	var res []any
	for _, id := range []uint32{9, 10, 14, 18, 19} {
		for _, v := range []uint32{0, 1} {
			shield.set32(0, 0)
			d.set32(108, id)
			d.set32(432, 5)
			a2.set32(0, 4+v)
			ctest_nox_xxx_spriteScanForShield_4B81E0((*client.Drawable)(intPtr(d.addr(0))), a2.addr(0))
			res = append(res, shield.u32(0))
		}
	}

	codes := cvar(ctestvar_nox_server_netCodeCache()).restored(t)
	a, b := newCmem(t, 12), newCmem(t, 12)
	a.setPtr(8, b)
	codes.setPtr(0, a)
	require.Equal(t, a.addr(0), ctest_nox_server_netCodeCache_nextUnused_4ECEF0())
	require.Equal(t, b.addr(0), ctest_nox_server_netCodeCache_nextUnused_4ECEF0())
	require.Equal(t, int32(0), ctest_nox_server_netCodeCache_nextUnused_4ECEF0())
	require.Equal(t, int32(0), ctest_nox_server_netCodeCache_nextUnused_4ECEF0())

	g1321800 := cvar(ctestvar_dword_5d4594_1321800()).restored(t)
	pairs := cmemmap(0x5D4594, 1321532, 8*34).restored(t)
	src := newCmem(t, 9)
	for i := range src {
		src[i] = byte(i + 1)
	}
	for _, n := range []uint32{0, 5, 31, 32, 0x80000000, 0xFFFFFFFF} {
		g1321800.set32(0, n)
		res = append(res, ctest_sub_4C5020(src.addr(0)), g1321800.u32(0))
	}
	res = append(res, pairs.clone())

	buf := cvar(ctestvar_dword_5d4594_1599592()).restored(t)
	b2 := newCmem(t, 2049)
	buf.setPtr(0, b2)
	empty := cmemmap(0x5D4594, 1599612, 1).restored(t)
	empty.set8(0, 'x')
	for i := range b2 {
		b2[i] = 0xEE
	}
	require.Equal(t, int32(0), ctest_sub_502AB0(nil))
	res = append(res, b2.clone())
	require.Equal(t, int32(1), ctest_sub_502AB0(newCstr(t, "abc").ptr(0)))
	res = append(res, b2.clone())
	long := make([]byte, 3000)
	for i := range long {
		long[i] = 'a' + byte(i%26)
	}
	require.Equal(t, int32(1), ctest_sub_502AB0(newCstr(t, string(long)).ptr(0)))
	res = append(res, b2.clone())

	maps := cvar(ctestvar_nox_common_maplist()).restored(t)
	ctest_nox_common_list_clear_425760((*nox_list_item_t)(maps.ptr(0)))
	require.Nil(t, ctest_nox_common_maplist_first_4D09B0())
	it := newCmem(t, 12)
	ctest_sub_425900(maps.ptr(0), it.ptr(0))
	require.Equal(t, it.ptr(0), ctest_nox_common_maplist_first_4D09B0())
	require.Equal(t, "d4918a30192b3402664da8f8cb21e8711534c732", hashResults(res...))
}
