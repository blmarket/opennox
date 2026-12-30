package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME4_3.c. The expected values are those of the original C code.

func TestSub530250(t *testing.T) {
	m := newCmem(t, 64)
	require.Equal(t, uint32(1), ctest_sub_530250((*server.DurSpell)(intPtr(m.addr(0)))))
	o := newObject(t)
	m.setPtr(48, o)
	for _, v := range []uint32{0, 0x20, 0x1F, 0xFFFFFF20, 0xFFFFFFDF, 0x2000} {
		o.set32(16, v)
		require.Equal(t, (v>>5)&1, ctest_sub_530250((*server.DurSpell)(intPtr(m.addr(0)))), "%x", v)
	}
}

func TestSub5319E0(t *testing.T) {
	require.Equal(t, int32(0), ctest_nox_xxx_spellTurnUndeadUpdate_531410())
	m := newCmem(t, 80)
	require.Equal(t, int32(0), ctest_sub_5319E0((*server.DurSpell)(intPtr(m.addr(0)))))
	o := newObject(t)
	ud := newCmem(t, 100)
	m.setPtr(72, o)
	o.setPtr(736, ud)
	ud.set32(96, 0xFFFFFFFF)
	require.Equal(t, ud.addr(0), ctest_sub_5319E0((*server.DurSpell)(intPtr(m.addr(0)))))
	require.Equal(t, uint32(0xFFFFFFFB), ud.u32(96))
}

// newTestMonster is a monster with its update data.
func newTestMonster(t *testing.T) (obj, ud cmem) {
	obj, ud = newObject(t), newCmem(t, 2200)
	obj.setPtr(748, ud)
	return obj, ud
}

func TestMonsterFlags(t *testing.T) {
	var res []int32
	obj, ud := newTestMonster(t)
	info := newCmem(t, 160)
	ud.setPtr(484, info)
	for seed := uint64(0); seed < 200; seed++ {
		r := newTestRand(seed)
		obj.set32(12, r.Uint32()&r.Uint32())
		ud.set32(2056, r.Uint32()&r.Uint32()&r.Uint32())
		ud.set32(2060, r.Uint32()&r.Uint32()&r.Uint32())
		ud.set32(1440, r.Uint32()&r.Uint32())
		info.set8(148, uint8(r.IntN(2)*r.IntN(256)))
		hp := newCmem(t, 6)
		if r.IntN(4) != 0 {
			hp.set16(0, uint16(r.IntN(4)))
			hp.set16(4, uint16(r.IntN(4)))
			obj.setPtr(556, hp)
		} else {
			obj.set32(556, 0)
		}
		obj.set8(540, uint8(r.IntN(2)))
		obj.set8(464, uint8(r.Uint32()))
		res = append(res,
			ctest_sub_534020((*server.Object)(intPtr(obj.addr(0)))),
			ctest_nox_xxx_monsterCanShoot_534280((*server.Object)(intPtr(obj.addr(0)))),
			ctest_nox_xxx_monsterHasShield_5342C0((*server.Object)(intPtr(obj.addr(0)))),
			ctest_nox_xxx_monsterCanCast_534300((*nox_object_t)(obj.ptr(0))),
			ctest_sub_5347A0((*nox_object_t)(obj.ptr(0))),
			ctest_sub_5347C0((*server.Object)(intPtr(obj.addr(0)))),
			ctest_nox_xxx_isNotPoisoned_5347F0((*server.Object)(intPtr(obj.addr(0)))),
			ctest_sub_537580((*server.Object)(intPtr(obj.addr(0)))),
		)
	}
	require.Equal(t, "6af2c070f59608286598c9438391635b0e840d9b", hashResults(res))
}

func TestMonsterAction(t *testing.T) {
	var res []int32
	obj, ud := newTestMonster(t)
	for _, f := range []uint32{0, 0x40} {
		for c := -23; c <= 20; c++ {
			for _, a := range []uint32{0, 1, 2, 4, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 0xFFFFFFFF} {
				ud.set32(1440, f)
				ud.set8(544, uint8(int8(c)))
				ud.set32(24*(c+23), a)
				res = append(res, ctest_sub_534340((*server.Object)(intPtr(obj.addr(0)))), ctest_sub_534710(obj.addr(0)), ctest_sub_5408A0((*server.Object)(intPtr(obj.addr(0)))))
			}
		}
	}
	require.Equal(t, "7cb7a5543da90c9f93f31e2a67768534a4e18ed0", hashResults(res))
}

func TestSub534750(t *testing.T) {
	obj, ud := newTestMonster(t)
	for _, c := range []struct{ in, set, clear uint32 }{
		{0, 0x4000, 0},
		{0x10000, 0x10000, 0x10000},
		{0x8000, 0xC000, 0x8000},
		{0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF},
		{0xFFFEBFFF, 0xFFFEFFFF, 0xFFFEBFFF},
		{0xFFFF7FFF, 0xFFFF7FFF, 0xFFFF3FFF},
	} {
		ud.set32(1440, c.in)
		require.Equal(t, int32(c.set), ctest_sub_534750(obj.addr(0)), "%x", c.in)
		require.Equal(t, c.set, ud.u32(1440))
		ud.set32(1440, c.in)
		require.Equal(t, int32(c.clear), ctest_sub_534780(obj.addr(0)), "%x", c.in)
		require.Equal(t, c.clear, ud.u32(1440))
	}
}

func TestSub537750(t *testing.T) {
	require.Equal(t, int32(0), ctest_sub_537750(nil))
	m := newCmem(t, 464)
	m.set32(460, 0x12345)
	require.Equal(t, int32(0x12345), ctest_sub_537750((*server.Object)(intPtr(m.addr(0)))))
}

func TestSub53B300(t *testing.T) {
	o := newObject(t)
	for _, c := range []struct {
		in, out uint32
	}{
		{0, 0x40}, {0x1000000, 0x1000000}, {0x1000040, 0x1000000}, {0xFFFFFFFF, 0xFFFFFFBF}, {0xFEFFFFBF, 0xFEFFFFFF},
	} {
		o.set32(16, c.in)
		require.Equal(t, int8(c.out), ctest_sub_53B300((*server.Object)(intPtr(o.addr(0)))), "%x", c.in)
		require.Equal(t, c.out, o.u32(16), "%x", c.in)
	}
}

func TestRechargeItem(t *testing.T) {
	var res []int32
	o := newObject(t)
	require.Equal(t, int32(0), ctest_nox_xxx_rechargeItem_53C520((*server.Object)(intPtr(o.addr(0))), 5))
	ud := newCmem(t, 120)
	o.setPtr(736, ud)
	for _, v := range []int32{-100, -1, 0, 50, 99, 100, 101, 1 << 30} {
		for _, a2 := range []int32{-200, -1, 0, 1, 10, 60, 1 << 30} {
			for _, mx := range []uint8{0, 7, 255} {
				for _, cur := range []uint8{0, 3, 255} {
					ud.set32(112, uint32(v))
					ud.set8(109, mx)
					ud.set8(108, cur)
					res = append(res, ctest_nox_xxx_rechargeItem_53C520((*server.Object)(intPtr(o.addr(0))), a2), int32(ud.u32(112)), int32(ud[108]))
				}
			}
		}
	}
	require.Equal(t, "ecc2441ac98094fb51fcf10a7ce8cc6b0fbe2746", hashResults(res))
}

func TestArmorHaveSameSubclass(t *testing.T) {
	var res []int
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		owner := newObject(t)
		a2 := newObject(t)
		a2.set32(12, uint32(r.IntN(3)))
		var items []cmem
		for i := 0; i < r.IntN(6); i++ {
			it := newObject(t)
			it.set32(16, uint32(r.IntN(2))*0x100)
			it.set32(8, uint32(r.IntN(2))*0x2000000)
			it.set32(12, uint32(r.IntN(3)))
			if i == 0 {
				owner.setPtr(504, it)
			} else {
				items[i-1].setPtr(496, it)
			}
			items = append(items, it)
		}
		p := ctest_nox_xxx_armorHaveSameSubclass_53E7B0((*server.Object)(intPtr(owner.addr(0))), (*server.Object)(intPtr(a2.addr(0))))
		idx := -1
		for i, it := range items {
			if it.ptr(0) == p {
				idx = i
			}
		}
		if idx < 0 {
			require.Nil(t, p)
		}
		res = append(res, idx)
	}
	require.Equal(t, "231260da56bd05ac67d9e64fd95292b016147ebd", hashResults(res))
}

func TestSub540D20(t *testing.T) {
	for a1 := int32(70); a1 <= 120; a1++ {
		require.Equal(t, int32(bool2int(a1 >= 75 && a1 <= 114)), ctest_sub_540D20(a1))
	}
	require.Equal(t, int32(0), ctest_sub_540D20(-1<<31))
}

func TestSub544F70(t *testing.T) {
	var res []any
	for _, n := range []int32{-5, 0, 1, 16, 220} {
		for _, k := range []uint8{0, 1, 17} {
			obj, ud := newTestMonster(t)
			r := newTestRand(uint64(n) + uint64(k))
			for i := range ud {
				ud[i] = byte(r.Uint32())
			}
			ud.set32(296, uint32(n))
			ud.set8(1129, k)
			require.Equal(t, ud.addr(0), ctest_sub_544F70((*server.Object)(intPtr(obj.addr(0)))))
			res = append(res, ud.clone())
		}
	}
	require.Equal(t, "14faf4bc4a2fc33b6ac2e73d92292b4d76cb4b9d", hashResults(res...))
}
