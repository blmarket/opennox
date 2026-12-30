package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that call functions ported before them (GAME4_3.c, GAME5.c, GAME5_2.c
// and client__gui__window.c). The expected values are those of the original C code.

func TestMonsterFlagWrappers(t *testing.T) {
	type fnc func(int32) int32
	for _, c := range []struct {
		fnc  fnc
		like fnc
	}{
		{ctest_sub_544740, ctest_sub_534750},
		{ctest_nox_xxx_mobActionReturnToHome_544920, ctest_sub_534750},
		{ctest_sub_5456B0, ctest_sub_534750},
		{ctest_sub_544750, ctest_sub_534780},
		{ctest_sub_544930, ctest_sub_534780},
		{ctest_sub_544940, ctest_sub_534780},
		{ctest_sub_5456C0, ctest_sub_534780},
		{ctest_sub_546410, ctest_sub_534780},
		{ctest_sub_546420, ctest_sub_534780},
	} {
		for _, v := range []uint32{0, 0x4000, 0x8000, 0x10000, 0xFFFFFFFF, 0xFFFEBFFF, 0xFFFF7FFF} {
			obj, ud := newTestMonster(t)
			ud.set32(1440, v)
			r := c.fnc(obj.addr(0))
			got := ud.u32(1440)
			ud.set32(1440, v)
			require.Equal(t, c.like(obj.addr(0)), r)
			require.Equal(t, ud.u32(1440), got)
		}
	}
	var res []int32
	for _, v := range []uint32{0, 0x100, 0x4000, 0x8000, 0x8100, 0xFFFFFFFF, 0xFFFF7FFF} {
		obj, ud := newTestMonster(t)
		ud.set32(1440, v)
		res = append(res, ctest_sub_531E90(obj.addr(0)), int32(ud.u32(1440)))
	}
	require.Equal(t, "08066872d0af3f9759cd125da710c436aa73e2b7", hashResults(res))
}

func TestMonsterCanCast2(t *testing.T) {
	obj, ud := newTestMonster(t)
	for _, f := range []uint8{0, 0x20, 0xDF, 0xFF} {
		for _, buffs := range []uint32{0, 1 << 29, 0xDFFFFFFF} {
			ud.set8(1440, f)
			obj.set32(340, buffs)
			require.Equal(t, int32(bool2int(f&0x20 != 0 && buffs&(1<<29) != 0)), ctest_nox_xxx_monsterCanCast2_5455B0(obj.addr(0)))
		}
	}
}

func TestSub545B60(t *testing.T) {
	var res []int
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		m := newCmem(t, 368)
		var wps []cmem
		for i := 0; i < 16; i++ {
			if r.IntN(3) == 0 {
				continue
			}
			w := newCmem(t, 484)
			w.set8(480, uint8(r.IntN(2)))
			w.set8(477, uint8(r.IntN(4)))
			m.setPtr(300+4*i, w)
			wps = append(wps, w)
		}
		m.set32(364, uint32(r.IntN(16)))
		p := ctest_sub_545B60(m.addr(0), uint8(r.IntN(4)))
		idx := -1
		for i, w := range wps {
			if w.addr(0) == p {
				idx = i
			}
		}
		if idx < 0 {
			require.Zero(t, p)
		}
		res = append(res, idx)
	}
	require.Equal(t, "c0ae67153cf63a130782ce0e1c40d66be8557c55", hashResults(res))
	require.Equal(t, int32(0), ctest_sub_547EE0(nil, 1))
}

func TestCreateFnObelisk(t *testing.T) {
	obj := newObject(t)
	ud := newCmem(t, 8)
	ud.set32(0, 7)
	ud.set32(4, 7)
	obj.setPtr(748, ud)
	require.Equal(t, int32(0), ctest_nox_xxx_createFnObelisk_54CA10(obj.addr(0)))
	require.Equal(t, []uint32{50, 7, 0xFFFFFFFF}, []uint32{ud.u32(0), ud.u32(4), obj.u32(152)})
}

func TestProtectionStringCRCLen(t *testing.T) {
	require.Equal(t, int32(0), ctest_nox_xxx_protectionStringCRCLen_56FAE0(nil, 8))
	m := newCmem(t, 16)
	r := newTestRand(1)
	for i := range m {
		m[i] = byte(r.Uint32())
	}
	for n := uint32(0); n <= 16; n++ {
		require.Equal(t, ctest_nox_xxx_protectionStringCRC_56FAC0(m.ptr(0), n), ctest_nox_xxx_protectionStringCRCLen_56FAE0(m.ptr(0), n))
	}
}

func TestWnd46ABB0(t *testing.T) {
	require.Equal(t, int32(-2), ctest_nox_xxx_wnd_46ABB0(nil, 1))
	var res []uint32
	for seed := uint64(0); seed < 40; seed++ {
		tw := newTestWindows(t, seed, 1+int(seed%12))
		start := tw.w[int(seed)%len(tw.w)]
		require.Equal(t, int32(0), ctest_nox_xxx_wnd_46ABB0((*nox_window)(start.ptr(0)), int32(seed%2)))
		for _, w := range tw.w {
			res = append(res, w.u32(4))
		}
	}
	require.Equal(t, "c0f85936a389247c510d625e9f4b03f1e69e5e49", hashResults(res))
}
