package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME4_1.c and GAME5.c. The expected values are those of the original
// C code.

func TestSub509FF0(t *testing.T) {
	m := newCmem(t, 4)
	o := newObject(t)
	for _, f := range []uint8{0, 0x20, 0xDF, 0xFF} {
		m.setPtr(0, o)
		o.set8(16, f)
		require.Equal(t, m.addr(0), ctest_sub_509FF0(m.addr(0)))
		if f&0x20 != 0 {
			require.Equal(t, uint32(0), m.u32(0))
		} else {
			require.Equal(t, uint32(o.addr(0)), m.u32(0))
		}
	}
}

func TestMonsterActionIsCondition(t *testing.T) {
	for a1 := int32(30); a1 <= 50; a1++ {
		require.Equal(t, int32(bool2int(a1 > 39)), ctest_nox_xxx_monsterActionIsCondition_50A010(a1))
	}
	require.Equal(t, int32(0), ctest_nox_xxx_monsterActionIsCondition_50A010(-1<<31))
	require.Equal(t, int32(1), ctest_nox_xxx_monsterActionIsCondition_50A010(1<<31-1))
}

func TestMonsterActionStack(t *testing.T) {
	var res []int32
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		obj, ud := newTestMonster(t)
		n := r.IntN(10) - 1
		for i := 0; i < 10; i++ {
			ud.set32(552+24*i, uint32(r.IntN(6)))
		}
		ud.set8(544, uint8(int8(n)))
		if n >= 0 {
			res = append(res, ctest_nox_xxx_mobActionGet_50A020((*server.Object)(intPtr(obj.addr(0)))))
		}
		for a2 := int32(0); a2 < 6; a2++ {
			res = append(res, ctest_nox_xxx_monsterIsActionScheduled_50A090((*server.Object)(intPtr(obj.addr(0))), a2))
		}
		require.Equal(t, int32(ud.u32(552+24*n)), ctest_nox_xxx_mobActionGet_50A020((*server.Object)(intPtr(obj.addr(0)))))

		// Cancel the current one.
		require.Equal(t, ud.addr(0), ctest_sub_5457C0((*server.Object)(intPtr(obj.addr(0)))))
		require.Equal(t, uint32(0), ud.u32(556+24*n))
	}
	require.Equal(t, "fe0a99962282232e878510b3b0494a7c2a7d9a78", hashResults(res))
}

func TestSub511CB0(t *testing.T) {
	testNodeList(t, ctest_sub_511CB0, ctest_sub_511CE0)
}

func TestSub515C80(t *testing.T) {
	v := newCmem(t, 1)
	v.set8(0, 0x5A)
	require.Equal(t, int32(0), ctest_sub_515C80(0, v.ptr(0)))
	obj, ud := newTestMonster(t)
	obj.set32(8, 0xFFFFFFFD)
	require.Equal(t, obj.addr(0), ctest_sub_515C80(obj.addr(0), v.ptr(0)))
	require.Equal(t, uint8(0), ud[1332])
	obj.set32(8, 2)
	require.Equal(t, ud.addr(0), ctest_sub_515C80(obj.addr(0), v.ptr(0)))
	require.Equal(t, uint8(0x5A), ud[1332])
}

func TestSub51D300(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		m := newCmem(t, 480)
		n := r.IntN(34)
		if seed < 2 {
			n = 0
		}
		for i := 0; i < 32; i++ {
			m.set32(92+8*i, uint32(r.IntN(3)))
			m.set8(96+8*i, uint8(r.IntN(3)))
		}
		if seed%5 == 0 {
			m.set8(96+8*r.IntN(32), 0xFF)
		}
		m.set8(476, uint8(n))
		for i := 0; i < 4; i++ {
			a2 := int32(r.IntN(3))
			if seed%7 == 0 && i == 0 {
				a2 = m.addr(0)
			}
			a3 := int8(r.IntN(3))
			if seed%5 == 0 {
				a3 = -1
			}
			res = append(res, ctest_sub_51D300(m.addr(0), a2, a3))
		}
		res = append(res, m.clone())
	}
	require.Equal(t, "acd97262b1b9530687518553682457076bd135ef", hashResults(res...))
}

func TestSub545790(t *testing.T) {
	obj, ud := newTestMonster(t)
	for i := range ud {
		ud[i] = 0xEE
	}
	require.Equal(t, int64(uint32(ud.addr(0))), ctest_sub_545790((*server.Object)(intPtr(obj.addr(0)))))
	for i := 296; i < 372; i += 4 {
		exp := uint32(0xEEEEEEEE)
		if i == 300 || i == 364 {
			exp = 0
		}
		require.Equal(t, exp, ud.u32(i), "%d", i)
	}
}

func TestSub545B00(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 50; seed++ {
		r := newTestRand(seed)
		m := newCmem(t, 368)
		for i := 0; i < 16; i++ {
			m.set32(300+4*i, uint32(r.IntN(5)))
		}
		m.set32(364, uint32(r.IntN(18)-1))
		for i := 0; i < 20; i++ {
			ctest_sub_545B00(m.addr(0), int32(r.IntN(5)))
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "2bef0c0d7f9bb5bef4a0f7893738af16b40fe48c", hashResults(res...))
}

func TestSub5485B0(t *testing.T) {
	var res []int32
	obj, ud := newObject(t), newCmem(t, 3200)
	obj.setPtr(748, ud)
	it := newObject(t)
	for _, n := range []uint8{0, 1, 3, 255} {
		for i := 0; i < 255; i++ {
			ud.set32(2140+4*i, uint32(i*7))
		}
		ud.set8(2172, n)
		for _, v := range []uint32{0, 7, 14, 21, 1778, 1785, 5} {
			it.set32(36, v)
			res = append(res, ctest_sub_5485B0((*server.Object)(intPtr(obj.addr(0))), (*server.Object)(intPtr(it.addr(0)))))
		}
	}
	require.Equal(t, "c4f45134d0d2ed42914ecf02834ce9e6e31aed05", hashResults(res))
}

func TestCreateFuncs(t *testing.T) {
	require.Equal(t, int32(1), ctest_nox_xxx_strikeBomber_549BB0())
	obj := newObject(t)
	ud := newCmem(t, 100)
	for i := range ud {
		ud[i] = 0xEE
	}
	obj.setPtr(748, ud)
	require.Equal(t, ud.ptr(0), ctest_nox_xxx_createTrigger_54CA60((*server.Object)(intPtr(obj.addr(0)))))
	require.Equal(t, []byte{0xEE, 90, 90, 90, 10, 10, 10, 0xEE}, []byte(ud[53:61]))
	for i := range ud {
		ud[i] = 0xEE
	}
	require.Equal(t, ud.ptr(0), ctest_nox_xxx_createMonsterGen_54CA90((*server.Object)(intPtr(obj.addr(0)))))
	require.Equal(t, []uint32{0xEEEEEEEE, 0xFFFFFFFF, 0xEEEEEEEE, 0xFFFFFFFF, 0xEEEEEEEE, 0xFFFFFFFF, 0xEEEEEEEE, 0xFFFFFFFF, 0xEEEEEEEE, 0xEEEEEEEE, 0xEEEEEEEE, 2, 0xEEEEEEEE},
		[]uint32{ud.u32(48), ud.u32(52), ud.u32(56), ud.u32(60), ud.u32(64), ud.u32(68), ud.u32(72), ud.u32(76), ud.u32(80), ud.u32(84), ud.u32(88), ud.u32(92), ud.u32(96)})

	init := newCmem(t, 220)
	for i := range init {
		init[i] = 0xEE
	}
	obj.setPtr(692, init)
	require.Equal(t, init.ptr(0), ctest_nox_xxx_createRewardMarker_54CAC0((*server.Object)(intPtr(obj.addr(0)))))
	require.Equal(t, []uint32{255, 0xEEEEEEEE, 0xEEEEEEEE, 0, 0xEEEEEEEE}, []uint32{init.u32(0), init.u32(4), init.u32(208), init.u32(212), init.u32(216)})
}
