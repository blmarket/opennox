package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME4_2.c. The expected values are those of the original C code.

func TestRoomLinks(t *testing.T) {
	r1, r2 := newCmem(t, ctestRoomSize), newCmem(t, ctestRoomSize)
	for a3 := 0; a3 < 4; a3++ {
		for i := 0; i < 9; i++ {
			exp := int32(bool2int(i < 8))
			require.Equal(t, exp, ctest_sub_521900((*nox_mapgen_room_t)(r1.ptr(0)), (*nox_mapgen_room_t)(r2.ptr(0)), int32(a3)))
		}
		require.Equal(t, uint8(8), r1[216+a3])
		for i := 0; i < 8; i++ {
			require.Equal(t, uint32(r2.addr(0)), r1.u32(88+4*(8*a3+i)))
		}
	}
	r1.set8(217, 200)
	require.Equal(t, int32(0), ctest_sub_521900((*nox_mapgen_room_t)(r1.ptr(0)), (*nox_mapgen_room_t)(r2.ptr(0)), 1))
}

func TestRoomKinds(t *testing.T) {
	var res []int32
	r := newCmem(t, ctestRoomSize)
	for kind := uint32(0); kind <= 6; kind++ {
		r.set32(0, kind)
		for a2 := int32(-1); a2 <= 4; a2++ {
			res = append(res, ctest_sub_521AA0((*nox_mapgen_room_t)(r.ptr(0)), a2))
		}
		res = append(res, ctest_sub_521AA0((*nox_mapgen_room_t)(r.ptr(0)), r.addr(0)))
		res = append(res, ctest_nox_xxx_mapGenCheckRoomType_5238F0((*nox_mapgen_room_t)(r.ptr(0))))
	}
	for a1 := int32(-1); a1 <= 7; a1++ {
		res = append(res, ctest_sub_523920(a1), ctest_sub_523970(a1))
	}
	require.Equal(t, "711ed23c10923bad41b78e4d22f0e624d69b452a", hashResults(res))
}

func TestSub522300(t *testing.T) {
	owner := newObject(t)
	a, b := newObject(t), newObject(t)
	a.set32(500, 0x1111)
	require.Equal(t, a.ptr(0), ctest_sub_522300((*server.Object)(intPtr(owner.addr(0))), (*server.Object)(a.ptr(0))))
	require.Equal(t, []uint32{0, 0, uint32(owner.addr(0)), uint32(a.addr(0))}, []uint32{a.u32(500), a.u32(496), a.u32(492), owner.u32(504)})
	require.Equal(t, b.ptr(0), ctest_sub_522300((*server.Object)(intPtr(owner.addr(0))), (*server.Object)(b.ptr(0))))
	require.Equal(t, []uint32{0, uint32(a.addr(0)), uint32(owner.addr(0)), uint32(b.addr(0)), uint32(b.addr(0))},
		[]uint32{b.u32(500), b.u32(496), b.u32(492), owner.u32(504), a.u32(500)})
}

func TestDecorRoom(t *testing.T) {
	var res []int32
	d, r := newCmem(t, ctestDecorSize), newCmem(t, ctestRoomSize)
	for _, c := range []uint8{0, 1, 6, 0x80} {
		for _, f := range []uint32{0, 2, 0x80, 0xFFFFFF00} {
			d.set8(64, c)
			r.set32(364, f)
			res = append(res, ctest_nox_xxx_mapGenDecorChkConstaint_5241C0((*nox_mapgen_decor_t)(d.ptr(0)), (*nox_mapgen_room_t)(r.ptr(0))))
		}
	}
	for _, w := range []int32{-5, 0, 3, 10} {
		for _, h := range []int32{-5, 0, 3, 10} {
			for _, mn := range []int32{-6, 3, 4} {
				for _, mx := range []int32{2, 3, 10, 11} {
					r.set32(12, uint32(w))
					r.set32(16, uint32(h))
					d.set32(76, uint32(mn))
					d.set32(80, uint32(mx))
					res = append(res, ctest_nox_xxx_mapGenChkDecorFillsRoom_5241F0((*nox_mapgen_decor_t)(d.ptr(0)), (*nox_mapgen_room_t)(r.ptr(0))))
				}
			}
		}
	}
	require.Equal(t, "256e4f36193d4a3dc073192c8142dc508b2a8deb", hashResults(res))
}

func TestCheckIsKillable(t *testing.T) {
	o := newObject(t)
	require.Equal(t, int32(0), ctest_nox_xxx_checkIsKillable_528190((*nox_object_t)(o.ptr(0))))
	hp := newCmem(t, 6)
	o.setPtr(556, hp)
	for _, c := range []struct {
		hp, mx uint16
		exp    int32
	}{{0, 0, 1}, {0, 5, 0}, {5, 0, 1}, {5, 5, 1}} {
		hp.set16(0, c.hp)
		hp.set16(4, c.mx)
		require.Equal(t, c.exp, ctest_nox_xxx_checkIsKillable_528190((*nox_object_t)(o.ptr(0))), "%v", c)
	}
}

func TestSub528950(t *testing.T) {
	var res []int32
	obj, ud := newTestMonster(t)
	for _, n := range []uint8{0, 1, 3, 17} {
		for i := 0; i < 20; i++ {
			ud.set32(1132+4*i, uint32(i*3))
		}
		ud.set8(1129, n)
		for a2 := int32(-1); a2 <= 60; a2++ {
			res = append(res, ctest_sub_528950((*server.Object)(intPtr(obj.addr(0))), a2))
		}
	}
	require.Equal(t, "891ace1346b23174ededcb14366acadd87d3e914", hashResults(res))
}

func TestAssignIfGreater(t *testing.T) {
	var res []int32
	m := newCmem(t, 4)
	for _, v := range []int32{-5, 0, 1, 10, 1<<31 - 1} {
		for _, a2 := range []int32{-11, -10, -1, 0, 1, 5, 1<<31 - 1} {
			m.set32(0, uint32(v))
			res = append(res, ctest_nox_xxx_AssignIfGreater_52A420(m.ptr(0), a2), int32(m.u32(0)))
		}
	}
	require.Equal(t, "7e4059031f57c78838e4eb3a63a5138c6581affc", hashResults(res))
}

func TestSub52BA70(t *testing.T) {
	require.Equal(t, int32(0), ctest_sub_52BA70(nil))
	var res []uint32
	for seed := uint64(0); seed < 200; seed++ {
		r := newTestRand(seed)
		owner := newObject(t)
		var items []cmem
		for i := 0; i < r.IntN(8); i++ {
			it := newObject(t)
			it.set32(16, 0xFFFF00FF|uint32(r.IntN(2))*0x100|uint32(r.IntN(2))*0x200)
			it.set32(8, []uint32{0, 0x1000, 0x1000000, 0x2000000, 0x2001000}[r.IntN(5)])
			it.set32(12, []uint32{0, 2, 4, 0x400, 0x80000000}[r.IntN(5)])
			if i == 0 {
				owner.setPtr(504, it)
			} else {
				items[i-1].setPtr(496, it)
			}
			items = append(items, it)
		}
		require.Equal(t, int32(0), ctest_sub_52BA70((*server.Object)(intPtr(owner.addr(0)))))
		for _, it := range items {
			res = append(res, it.u32(16))
		}
	}
	require.Equal(t, "bfe18ae83f700aebc78a71ceffb9b95257fe4f0e", hashResults(res))
}

func TestObjectMovable(t *testing.T) {
	var res []uint32
	o := newObject(t)
	bitCombos([]uint32{8, 0x20, 0x40, 0x8000, 1}, func(v16 uint32) {
		for _, v8 := range []uint32{0, 0x400000, 0xFFBFFFFF, 0xFFFFFFFF} {
			o.set32(16, v16)
			o.set32(8, v8)
			res = append(res, ctest_nox_xxx_isObjectMovable_52E020((*server.Object)(intPtr(o.addr(0)))))
		}
	})
	require.Equal(t, "c079757d23120ea6be689f5315c42dac154478ac", hashResults(res))

	m := newCmem(t, 64)
	require.Equal(t, int32(1), ctest_sub_52F650((*server.DurSpell)(intPtr(m.addr(0)))))
	m.setPtr(48, o)
	for _, v := range []uint32{0, 0x20, 0x8000, 0xFFFF7FDF} {
		o.set32(16, v)
		require.Equal(t, int32(bool2int(v&0x8020 != 0)), ctest_sub_52F650((*server.DurSpell)(intPtr(m.addr(0)))))
	}
}
