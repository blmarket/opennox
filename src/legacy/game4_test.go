package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME4.c. The expected values are those of the original C code.

func TestEquipedItemByCode(t *testing.T) {
	owner := newObject(t)
	require.Equal(t, int32(0), ctest_nox_xxx_equipedItemByCode_4F7920((*server.Object)(intPtr(owner.addr(0))), 1))
	var items []cmem
	for i, code := range []uint32{5, 7, 5} {
		it := newObject(t)
		it.set32(36, code)
		if i == 0 {
			owner.setPtr(504, it)
		} else {
			items[i-1].setPtr(496, it)
		}
		items = append(items, it)
	}
	require.Equal(t, items[0].addr(0), ctest_nox_xxx_equipedItemByCode_4F7920((*server.Object)(intPtr(owner.addr(0))), 5))
	require.Equal(t, items[1].addr(0), ctest_nox_xxx_equipedItemByCode_4F7920((*server.Object)(intPtr(owner.addr(0))), 7))
	require.Equal(t, int32(0), ctest_nox_xxx_equipedItemByCode_4F7920((*server.Object)(intPtr(owner.addr(0))), 6))
}

func TestWeaponGetStaminaByType(t *testing.T) {
	var res []int32
	for i := 0; i < 32; i++ {
		res = append(res, ctest_nox_xxx_weaponGetStaminaByType_4F7E80(int32(uint32(1)<<i)))
	}
	r := newTestRand(1)
	for i := 0; i < 500; i++ {
		res = append(res, ctest_nox_xxx_weaponGetStaminaByType_4F7E80(int32(r.Uint32()&r.Uint32()&r.Uint32()&r.Uint32())))
	}
	res = append(res, ctest_nox_xxx_weaponGetStaminaByType_4F7E80(0))
	require.Equal(t, "dcbd42b349711abaf33d9088b9bdc1b35b6bc9a3", hashResults(res))
}

func TestSub4F9A80(t *testing.T) {
	obj, ud := newTestMonster(t)
	for _, idx := range []uint8{0, 1, 4, 255} {
		ud.set8(181, idx)
		ud.set32(168+4*int(idx), 0)
		require.Equal(t, int32(0), ctest_sub_4F9A80((*nox_object_t)(obj.ptr(0))))
		ud.set32(168+4*int(idx), 0x100)
		require.Equal(t, int32(1), ctest_sub_4F9A80((*nox_object_t)(obj.ptr(0))))
		ud.set32(168+4*int(idx), 0)
	}
}

func TestUnitStrengthGold(t *testing.T) {
	require.Equal(t, int32(0), ctest_nox_xxx_unitGetStrength_4F9FD0(0))
	require.Equal(t, int32(0), ctest_nox_object_getGold_4FA6D0(nil))
	obj, ud, pl := newTestPlayerUnit(t)
	pl.set32(2239, 0x11223344)
	pl.set32(2164, 0x5566)
	ud.set8(1324, 200)
	var res []int32
	for _, v8 := range []uint32{0, 2, 4, 6, 0xFFFFFFF9} {
		for _, v12 := range []uint32{0, 0x10, 0xFFFFFFEF} {
			obj.set32(8, v8)
			obj.set32(12, v12)
			res = append(res, ctest_nox_xxx_unitGetStrength_4F9FD0(obj.addr(0)), ctest_nox_object_getGold_4FA6D0((*nox_object_t)(obj.ptr(0))))
		}
	}
	require.Equal(t, "4cd81af84a74f9dc281f7bfd3162eb4564eba417", hashResults(res))
	require.Equal(t, int32(0x5566), ctest_nox_xxx_playerGetGold_4FA6B0((*server.Object)(intPtr(obj.addr(0)))))
}

// udOf is the update data of the object: 0 for ud, else its value.
func udOf(obj, ud cmem) uint32 {
	if obj.u32(748) == uint32(ud.addr(0)) {
		return 0
	}
	return obj.u32(748)
}

func TestMobMorph(t *testing.T) {
	var res []any
	for _, v8 := range []uint32{0, 2, 4, 6, 0xFFFFFFFF, 0x12345678, 0xFFFFFF00} {
		obj, ud := newTestMonster(t)
		ud.set32(292, 0xAAAA)
		ud.set32(2180, 0xBBBB)
		obj.set32(8, v8)
		obj.set32(12, 0x77)
		res = append(res, ctest_nox_xxx_mobMorphFromPlayer_4FAAC0((*server.Object)(obj.ptr(0))), obj.u32(8), obj.u32(12), udOf(obj, ud))
		obj.setPtr(748, ud)
		obj.set32(8, v8)
		obj.set32(12, 0x77)
		res = append(res, ctest_nox_xxx_mobMorphToPlayer_4FAAF0((*server.Object)(obj.ptr(0))), obj.u32(8), obj.u32(12), udOf(obj, ud))
	}
	require.Equal(t, "dd783335960d075c5605a6b4f4da4c24ecd91f12", hashResults(res...))
}

func TestMonsterActionToPlrState(t *testing.T) {
	var res []int8
	obj, ud := newTestMonster(t)
	mud := newCmem(t, 2200)
	ud.setPtr(292, mud)
	for _, f := range []uint32{0, 0x4000} {
		for c := -2; c <= 3; c++ {
			for a := uint32(0); a <= 33; a++ {
				mud.set32(1440, f)
				mud.set8(544, uint8(int8(c)))
				if c != -1 {
					mud.set32(24*(c+23), a)
				}
				res = append(res, ctest_nox_xxx_monsterActionToPlrState_4FABC0((*server.Object)(intPtr(obj.addr(0)))))
			}
		}
	}
	require.Equal(t, "121eb16d9a08abbc61e4f83f5a8a27405f5e4e59", hashResults(res))
}

func TestUnitBuffs(t *testing.T) {
	var res []int32
	require.Equal(t, int32(0), ctest_nox_xxx_testUnitBuffs_4FF350(nil, 1))
	require.Equal(t, int32(0), ctest_nox_xxx_unitGetBuffTimer_4FF550(nil, 1))
	require.Equal(t, int8(0), ctest_nox_xxx_buffGetPower_4FF570(nil, 1))
	o := newObject(t)
	r := newTestRand(1)
	for i := 0; i < 32; i++ {
		o.set16(344+2*i, uint16(r.Uint32()))
		o.set8(408+i, uint8(r.Uint32()))
	}
	o.set32(340, 0xA5C3F00F)
	for b := int32(-2); b <= 33; b++ {
		res = append(res, ctest_nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(o.ptr(0)), int8(b)),
			ctest_nox_xxx_unitGetBuffTimer_4FF550((*nox_object_t)(o.ptr(0)), b), int32(ctest_nox_xxx_buffGetPower_4FF570((*nox_object_t)(o.ptr(0)), b)))
	}
	res = append(res, ctest_nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(o.ptr(0)), -128), ctest_nox_xxx_unitGetBuffTimer_4FF550((*nox_object_t)(o.ptr(0)), -1<<31))
	require.Equal(t, "78870918939725adb924a038eb917be606f9b5b5", hashResults(res))
}

func TestSub5049C0(t *testing.T) {
	m := newCmem(t, 448)
	m.set32(444, 0x1234)
	m.set32(4, 0x5678)
	require.Equal(t, int32(0), ctest_sub_5049C0(nil))
	require.Equal(t, int32(0), ctest_sub_5049E0(0))
	require.Equal(t, int32(0x1234), ctest_sub_5049C0((*server.Object)(intPtr(m.addr(0)))))
	require.Equal(t, int32(0x5678), ctest_sub_5049E0(m.addr(0)))
}
