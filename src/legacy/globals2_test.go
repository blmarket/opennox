package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME1_2.c and GAME1_3.c that use globals. The expected values are
// those of the original C code.

func TestGame12Getters(t *testing.T) {
	for _, c := range []struct {
		g   cmem
		get func() int32
	}{
		{cvar(ctestvar_dword_5d4594_805820()), ctest_nox_client_mousePriKey_430AF0},
		{cvar(ctestvar_nox_xxx_useAudio_587000_80772()), ctest_nox_xxx_cursor_430B00},
		{cvar(ctestvar_dword_5d4594_815052()), ctest_sub_43AF30},
		{cvar(ctestvar_nox_game_createOrJoin_815048()), ctest_sub_43AF40},
		{cvar(ctestvar_dword_5d4594_814548()), ctest_sub_43AF80},
		{cvar(ctestvar_dword_5d4594_815044()), ctest_sub_43B6D0},
		{cvar(ctestvar_dword_5d4594_816368()), ctest_sub_43DB20},
		{cvar(ctestvar_dword_587000_93156()), ctest_sub_43DC30},
	} {
		c.g.restored(t)
		for _, v := range []uint32{0, 1, 0x80000000, 0xFFFFFFFF} {
			c.g.set32(0, v)
			require.Equal(t, int32(v), c.get())
		}
	}
}

func TestGame12Setters(t *testing.T) {
	g93156 := cvar(ctestvar_dword_587000_93156()).restored(t)
	g816368 := cvar(ctestvar_dword_5d4594_816368()).restored(t)
	g816376 := cvar(ctestvar_dword_5d4594_816376()).restored(t)
	g814548 := cvar(ctestvar_dword_5d4594_814548()).restored(t)
	connErr := cvar(ctestvar_nox_client_connError_814552()).restored(t)
	g811904 := cvar(ctestvar_dword_5d4594_811904()).restored(t)
	g805820 := cvar(ctestvar_dword_5d4594_805820()).restored(t)
	audio := cvar(ctestvar_nox_xxx_useAudio_587000_80772()).restored(t)
	g3807 := []cmem{
		cvar(ctestvar_dword_5d4594_3807140()).restored(t), cvar(ctestvar_dword_5d4594_3807136()).restored(t),
		cvar(ctestvar_dword_5d4594_3807116()).restored(t), cvar(ctestvar_dword_5d4594_3807152()).restored(t),
	}
	var res []any
	for _, v := range []uint32{0, 1, 2, 3, 0x80000000, 0xFFFFFFFF} {
		g93156.set32(0, 7)
		ctest_sub_43DC00()
		require.Equal(t, uint32(0), g93156.u32(0))

		require.Equal(t, int32(v), ctest_sub_43DB30(int32(v)))
		require.Equal(t, v, g816368.u32(0))

		g816376.set32(0, v)
		g93156.set32(0, 7)
		res = append(res, ctest_sub_43DC10(), g93156.u32(0))

		require.Equal(t, int32(v), ctest_sub_43AF90(int32(v)))
		require.Equal(t, v, g814548.u32(0))
		ctest_nox_client_setConnError_43AFA0(int32(v))
		require.Equal(t, []uint32{v, 2}, []uint32{connErr.u32(0), g814548.u32(0)})

		g811904.set32(0, v)
		res = append(res, ctest_sub_435F60(), g811904.u32(0))

		res = append(res, ctest_sub_430AA0(int32(v)), g805820.u32(0), audio.u32(0))

		require.Equal(t, int32(v+3), ctest_sub_430B50(int32(v), int32(v+1), int32(v+2), int32(v+3)))
		for i, g := range g3807 {
			require.Equal(t, v+uint32(i), g.u32(0))
		}
	}
	require.Equal(t, "2560778642b0666d6be6458fc332aae290f17cf3", hashResults(res...))
}

func TestServerPort(t *testing.T) {
	g815056 := cvar(ctestvar_dword_5d4594_815056()).restored(t)
	g814624 := cvar(ctestvar_dword_5d4594_814624()).restored(t)
	port := cmemmap(0x5D4594, 814604, 4).restored(t)
	srv := newCmem(t, 168)
	g814624.setPtr(0, srv)
	srv.set16(163, 0xABCD)
	port.set32(0, 0x12345)
	g815056.set32(0, 0)
	require.Equal(t, int32(0), ctest_nox_client_getServerPort_43B320())
	require.Equal(t, int32(0), ctest_sub_43B340())
	g815056.set32(0, 0x100)
	require.Equal(t, int32(0x12345), ctest_nox_client_getServerPort_43B320())
	require.Equal(t, int32(0xABCD), ctest_sub_43B340())
}

func TestSub43DB40(t *testing.T) {
	g := cvar(ctestvar_dword_5d4594_816372()).restored(t)
	for _, v := range []uint32{0, 1, 3} {
		g.set32(0, v)
		for _, a := range []int32{0, 1, 5, -1} {
			require.Equal(t, cmemmap(0x5D4594, uintptr(815772+16*(a+6*int32(v))), 4).ptr(0), ctest_sub_43DB40(a))
		}
	}
}

func TestClientIsObserver(t *testing.T) {
	g := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	g.set32(0, 0)
	require.Equal(t, int32(0), ctest_nox_xxx_clientIsObserver_4372E0())
	pl := newCmem(t, 3684)
	g.setPtr(0, pl)
	var res []int32
	for _, a := range []uint32{0, 1, 2, 0xFFFFFFFF} {
		for _, b := range []uint32{0, 1, 2, 3, 4, 0xFFFFFFFC} {
			pl.set32(2092, a)
			pl.set32(3680, b)
			res = append(res, ctest_nox_xxx_clientIsObserver_4372E0())
		}
	}
	require.Equal(t, "35f14ea2da179b292771bd2c261de8a94656a9bc", hashResults(res))
}

func TestMenuBounds(t *testing.T) {
	g87412 := cvar(ctestvar_dword_587000_87412()).restored(t)
	g87408 := cvar(ctestvar_dword_587000_87408()).restored(t)
	var res []any
	vals := []uint32{0, 0x1B, 0x1C, 0x25, 0x26, 0xD8, 0xD9, 0xE2, 0xE3, 0x1B8, 0x1B9, 0x1C2, 0x1C3, 0x24D, 0x24E, 0x257, 0x258, 0x80000000, 0xFFFFFFFF}
	for _, g := range []uint32{0xFFFFFFFF, 0, 1} {
		g87412.set32(0, g)
		for _, a := range vals {
			for _, b := range vals {
				res = append(res, ctest_sub_438DD0(a, b))
			}
		}
	}
	a3 := newCmem(t, 12)
	ivals := []int32{-0x80000000, -100, 0, 20, 46, 47, 75, 76, 280, 281, 351, 352, 535, 536, 600, 0x7FFFFFFF}
	for _, g := range []uint32{1, 0, 2} {
		g87408.set32(0, g)
		for _, a := range ivals {
			for _, b := range ivals {
				a3.set32(8, 0xEE)
				require.Equal(t, a3.ptr(0), ctest_sub_439450(a, b, a3.ptr(0)))
				res = append(res, a3.clone())
			}
		}
	}
	require.Equal(t, "345a0870e749031cba98be43b8944dbd4425b00c", hashResults(res...))
}

func TestSub42A0F0(t *testing.T) {
	maxX := cvar(ctestvar_dword_5d4594_741356()).restored(t)
	maxY := cvar(ctestvar_dword_5d4594_741364()).restored(t)
	minX := cmemmap(0x5D4594, 741360, 4).restored(t)
	minY := cmemmap(0x5D4594, 741368, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		for _, g := range []cmem{maxX, maxY, minX, minY} {
			g.set32(0, []uint32{0, 0xFFFFFFFF, 0x80000000, 100, 200, 255, 256}[r.IntN(7)])
		}
		a1 := newCmem(t, 8)
		a1.set8(5, uint8(r.IntN(256)))
		a1.set8(6, []uint8{0, 100, 200, 255, uint8(r.IntN(256))}[r.IntN(5)])
		res = append(res, ctest_sub_42A0F0((*server.Wall)(intPtr(a1.addr(0)))), maxX.u32(0), maxY.u32(0), minX.u32(0), minY.u32(0))
	}
	require.Equal(t, "8836398d8e093d29dd7f94ec57d47e276f712caa", hashResults(res...))
}

func TestSub437320(t *testing.T) {
	g87412 := cvar(ctestvar_dword_587000_87412()).restored(t)
	tbl := cmemmap(0x587000, 87484, 12).restored(t)
	vals := cmemmap(0x5D4594, 814556, 48).restored(t)
	for i := 0; i < 12; i++ {
		vals.set32(4*i, uint32(0x100+i))
	}
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		for i := 0; i < 3; i++ {
			tbl.set32(4*i, []uint32{0, 10, 20, 30, 0xFFFFFFFF, 0x80000000}[r.IntN(6)])
		}
		g87412.set32(0, []uint32{0xFFFFFFFF, 0, 1}[r.IntN(3)])
		a1, d := newCmem(t, 100), newCmem(t, 88)
		a1.setPtr(28, d)
		a1.set32(96, []uint32{0, 5, 10, 15, 20, 25, 30, 35, 0x80000000, 0xFFFFFFFF}[r.IntN(10)])
		res = append(res, ctest_sub_437320(a1.addr(0)), d.clone())
	}
	require.Equal(t, "6f465954e45bbadf818ca56f997eeb82ef1fd795", hashResults(res...))
}

func TestScreenParticles(t *testing.T) {
	head := cvar(ctestvar_nox_screenParticles_head()).restored(t)
	tail := cvar(ctestvar_dword_5d4594_806052()).restored(t)
	var res []any
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		head.set32(0, 0)
		tail.set32(0, 0)
		var ps testMems
		for i := 0; i < 1+r.IntN(5); i++ {
			p := newCmem(t, 52)
			p.set32(48, 0xEE)
			ctest_nox_client_addScreenParticle_431680((*nox_screenParticle)(p.ptr(0)))
			ps = append(ps, p)
		}
		for len(ps) > 0 && r.IntN(4) != 0 {
			i := r.IntN(len(ps))
			ctest_sub_4316C0((*nox_screenParticle)(ps[i].ptr(0)))
			res = append(res, i, ps.ref(head.u32(0)), ps.ref(tail.u32(0)), ps.words())
			ps = append(ps[:i:i], ps[i+1:]...)
		}
		res = append(res, ps.ref(head.u32(0)), ps.ref(tail.u32(0)), ps.words())
	}
	require.Equal(t, "eb5f4bea542e0b6d5a05b0d6d7f2df14b0783fa7", hashResults(res...))
}

func TestWindowChecks(t *testing.T) {
	g826028 := cvar(ctestvar_dword_5d4594_826028()).restored(t)
	quit := cvar(ctestvar_nox_wnd_quitMenu_825760()).restored(t)
	g826028.set32(0, 0)
	quit.set32(0, 0)
	require.Equal(t, int32(0), ctest_sub_446950())
	require.Equal(t, uint32(0), ctest_nox_gui_xxx_check_446360())
	w := newCmem(t, ctestWindowSize)
	g826028.setPtr(0, w)
	quit.setPtr(0, w)
	for _, f := range []uint32{0, 0x10, 0xFFFFFFEF, 0xFFFFFFFF} {
		w.set32(4, f)
		exp := bool2int32(f&0x10 == 0)
		require.Equal(t, exp, ctest_sub_446950())
		require.Equal(t, uint32(exp), ctest_nox_gui_xxx_check_446360())
	}
}
