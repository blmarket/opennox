package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME3_3.c. The expected values are those of the original C code.

func TestUnitNeedSync(t *testing.T) {
	o := newObject(t)
	ctest_nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(o.ptr(0)))
	require.Equal(t, uint32(0xFFFFFFFF), o.u32(152))
}

func TestSub4E4500(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 64; seed++ {
		r := newTestRand(seed)
		o := newObject(t)
		o.set32(148, r.Uint32())
		for i := 0; i < 32; i++ {
			o.set32(560+4*i, r.Uint32()&r.Uint32())
		}
		a2, a3 := int32(r.Uint32()&r.Uint32()), int32(r.Uint32()&r.Uint32())
		p := ctest_sub_4E4500((*nox_object_t)(o.ptr(0)), a2, a3, int32(seed%2))
		require.Equal(t, o.ptr(560+4*32), p)
		res = append(res, o[560:560+4*32].clone())
	}
	require.Equal(t, "8aab16add2682c62a7c4c75a6cb657f025e9d33e", hashResults(res...))
}

func TestObjectFields(t *testing.T) {
	o := newObject(t)
	o.set32(ctestObjectNetCode, 0x1234)
	o.set16(ctestObjectTypInd, 0xbeef)
	o.set32(ctestObjectInitData, 0x5678)
	o.set32(0, 0x9abc)
	require.Equal(t, int32(0x1234), ctest_sub_4E4C00((*nox_object_t)(o.ptr(0))))
	require.Equal(t, int32(0xbeef), ctest_sub_4E4C10((*nox_object_t)(o.ptr(0))))
	require.Equal(t, int32(0x5678), ctest_nox_object_getInitData_4E4C30((*nox_object_t)(o.ptr(0))))
	require.Equal(t, int32(0x9abc), ctest_sub_4E4C80((*nox_object_t)(o.ptr(0))))
	require.Equal(t, int32(0), ctest_sub_4E4C00(nil))
	require.Equal(t, int32(0), ctest_sub_4E4C10(nil))
	require.Equal(t, int32(0), ctest_nox_object_getInitData_4E4C30(nil))
	require.Equal(t, int32(0), ctest_sub_4E4C80(nil))
}

func TestSub4E7700(t *testing.T) {
	var res []int32
	for seed := uint64(0); seed < 16; seed++ {
		r := newTestRand(seed)
		o := newObject(t)
		for i := range o {
			o[i] = byte(r.Uint32())
		}
		o.set32(556, 0)
		if seed%2 == 1 {
			hp := newCmem(t, 6)
			for i := range hp {
				hp[i] = byte(r.Uint32())
			}
			o.setPtr(556, hp)
		}
		res = append(res, ctest_sub_4E7700((*server.Object)(intPtr(o.addr(0)))))
	}
	require.Equal(t, "2f7e2abce224c3e0166c316e7774ef5110ecf3d3", hashResults(res))
}

func TestInventoryList(t *testing.T) {
	o := newObject(t)
	items := []cmem{newObject(t), newObject(t), newObject(t), newObject(t)}
	o.setPtr(504, items[0])
	for i := 0; i < len(items)-1; i++ {
		items[i].setPtr(496, items[i+1])
	}
	require.Equal(t, items[0].addr(0), ctest_nox_xxx_inventoryGetFirst_4E7980((*server.Object)(intPtr(o.addr(0)))))
	require.Equal(t, items[1].addr(0), ctest_nox_xxx_inventoryGetNext_4E7990((*server.Object)(intPtr(items[0].addr(0)))))
	require.Equal(t, int32(0), ctest_nox_xxx_inventoryGetNext_4E7990((*server.Object)(intPtr(items[3].addr(0)))))
	require.Equal(t, int32(0), ctest_nox_xxx_inventoryGetNext_4E7990(nil))

	// Counts: all, or of a type and not destroyed (flag 0x20).
	items[0].set16(4, 7)
	items[1].set16(4, 7)
	items[1].set8(16, 0x20)
	items[2].set16(4, 7)
	items[2].set8(16, 0x21)
	items[3].set16(4, 7)
	items[3].set8(16, 0x01)
	require.Equal(t, int32(4), ctest_nox_xxx_inventoryCountObjects_4E7D30((*server.Object)(intPtr(o.addr(0))), 0))
	require.Equal(t, int32(2), ctest_nox_xxx_inventoryCountObjects_4E7D30((*server.Object)(intPtr(o.addr(0))), 7))
	require.Equal(t, int32(0), ctest_nox_xxx_inventoryCountObjects_4E7D30((*server.Object)(intPtr(o.addr(0))), 8))
	require.Equal(t, int32(0), ctest_nox_xxx_inventoryCountObjects_4E7D30(nil, 7))
	require.Equal(t, int32(0), ctest_nox_xxx_inventoryCountObjects_4E7D30((*server.Object)(intPtr(items[3].addr(0))), 0))
}

func TestSub4E7BC0(t *testing.T) {
	o := newObject(t)
	require.Equal(t, int32(0), ctest_sub_4E7BC0(nil))
	require.Equal(t, int32(0), ctest_sub_4E7BC0((*server.Object)(intPtr(o.addr(0)))))
	o.set32(8, 0xfffffffb)
	require.Equal(t, int32(0), ctest_sub_4E7BC0((*server.Object)(intPtr(o.addr(0)))))
	o.set32(8, 4)
	require.Equal(t, int32(1), ctest_sub_4E7BC0((*server.Object)(intPtr(o.addr(0)))))
}

func TestUnitCountSlaves(t *testing.T) {
	o := newObject(t)
	require.Equal(t, int32(0), ctest_nox_xxx_unitCountSlaves_4E7CF0((*server.Object)(intPtr(o.addr(0))), 1, 1))
	slaves := []cmem{newObject(t), newObject(t), newObject(t), newObject(t)}
	o.setPtr(516, slaves[0])
	for i := 0; i < len(slaves)-1; i++ {
		slaves[i].setPtr(512, slaves[i+1])
	}
	for i, s := range slaves {
		s.set32(8, uint32(1+i))
		s.set32(12, uint32(4-i))
	}
	// Classes 1, 2, 3, 4 and subclasses 4, 3, 2, 1.
	require.Equal(t, int32(2), ctest_nox_xxx_unitCountSlaves_4E7CF0((*server.Object)(intPtr(o.addr(0))), 1, 6))
	require.Equal(t, int32(3), ctest_nox_xxx_unitCountSlaves_4E7CF0((*server.Object)(intPtr(o.addr(0))), 3, 7))
	require.Equal(t, int32(0), ctest_nox_xxx_unitCountSlaves_4E7CF0((*server.Object)(intPtr(o.addr(0))), 8, 7))
	require.Equal(t, int32(0), ctest_nox_xxx_unitCountSlaves_4E7CF0((*server.Object)(intPtr(o.addr(0))), 1, 1))
	require.Equal(t, int32(0), ctest_nox_xxx_unitCountSlaves_4E7CF0(nil, 1, 1))
	require.Equal(t, int32(0), ctest_nox_xxx_unitCountSlaves_4E7CF0((*server.Object)(intPtr(o.addr(0))), 0, 1))
	require.Equal(t, int32(0), ctest_nox_xxx_unitCountSlaves_4E7CF0((*server.Object)(intPtr(o.addr(0))), 1, 0))
}

func TestSub4E7DE0(t *testing.T) {
	newItem := func(typ uint16, init []uint32, use string) (cmem, cmem) {
		o := newObject(t)
		o.set16(ctestObjectTypInd, typ)
		data := newCmem(t, 16)
		for i, v := range init {
			data.set32(4*i, v)
		}
		o.setPtr(ctestObjectInitData, data)
		u := newCmem(t, len(use)+1)
		copy(u, use)
		o.setPtr(ctestObjectUseData, u)
		return o, data
	}
	// a1 has the type at 4, the class at 8, the subclass at 12, the init data at 692 and the use
	// data at 736: as an object too.
	a, adata := newItem(5, []uint32{1, 2, 3, 4}, "abc")
	b, bdata := newItem(5, []uint32{1, 2, 3, 4}, "abc")
	call := func() int32 { return ctest_sub_4E7DE0((*server.Object)(intPtr(a.addr(0))), (*nox_object_t)(b.ptr(0))) }

	require.Equal(t, int32(0), ctest_sub_4E7DE0(nil, (*nox_object_t)(b.ptr(0))))
	require.Equal(t, int32(0), ctest_sub_4E7DE0((*server.Object)(intPtr(a.addr(0))), nil))
	b.set16(ctestObjectTypInd, 6)
	require.Equal(t, int32(0), call())
	b.set16(ctestObjectTypInd, 5)
	// Neither compared: equal.
	require.Equal(t, int32(1), call())
	// Init data compared.
	a.set32(8, 0x1000)
	require.Equal(t, int32(1), call())
	bdata.set32(12, 9)
	require.Equal(t, int32(0), call())
	bdata.set32(12, 4)
	adata.set32(0, 9)
	require.Equal(t, int32(0), call())
	adata.set32(0, 1)
	// Use data compared: by its first byte, or as strings.
	a.set32(8, 0x1100)
	for _, c := range []struct {
		sub  uint32
		use  string
		same int32
	}{
		{1, "abc", 1}, {1, "abd", 1}, {1, "xbc", 0},
		{2, "abc", 1}, {2, "abd", 0},
		{0, "abc", 1}, {0, "abd", 1}, {0, "xbc", 0},
		{4, "abc", 1}, {4, "xbc", 0},
	} {
		a.set32(12, c.sub)
		u := newCmem(t, len(c.use)+1)
		copy(u, c.use)
		b.setPtr(ctestObjectUseData, u)
		require.Equal(t, c.same, call(), "%+v", c)
	}
}

func TestCollideSignAndPentagram(t *testing.T) {
	sign, plr := newObject(t), newObject(t)
	var gotA, gotB int32
	signUse := server.NewUse("testCollideSignUse", func(a, b *server.Object) bool {
		gotA = int32(uintptr(a.CObj()))
		gotB = int32(uintptr(b.CObj()))
		return true
	})
	(*server.Object)(sign.ptr(0)).Use = signUse
	ctest_nox_xxx_collideSign_4EAB40(sign.addr(0), 0)
	ctest_nox_xxx_collideSign_4EAB40(sign.addr(0), plr.addr(0))
	require.Equal(t, [2]int32{0, 0}, [2]int32{gotA, gotB})
	plr.set32(8, 4)
	ctest_nox_xxx_collideSign_4EAB40(sign.addr(0), plr.addr(0))
	require.Equal(t, [2]int32{plr.addr(0), sign.addr(0)}, [2]int32{gotA, gotB})

	ud := newCmem(t, 8)
	sign.setPtr(748, ud)
	require.Equal(t, sign.addr(0), ctest_nox_xxx_collidePentagram_4EAB20(sign.addr(0)))
	require.Equal(t, uint32(1), ud.u32(4))
}

func TestObserverFindGoodSlave(t *testing.T) {
	// The observer's slaves: 516 is the first, 512 the next, 508 the current one. A good one is a
	// monster (class 2) with the flag 0x80 at 1440 of its data.
	o := newObject(t)
	slaves := []cmem{newObject(t), newObject(t), newObject(t), newObject(t)}
	uds := make([]cmem, len(slaves))
	for i, s := range slaves {
		if i+1 < len(slaves) {
			s.setPtr(512, slaves[i+1])
		}
		uds[i] = newCmem(t, 1444)
		s.setPtr(748, uds[i])
	}
	find2 := func() int32 {
		return ctest_nox_xxx_playerObserverFindGoodSlave2_4EC3E0((*server.Object)(intPtr(o.addr(0))))
	}
	find := func() int32 {
		return ctest_nox_xxx_playerObserverFindGoodSlave_4EC420((*server.Object)(intPtr(o.addr(0))))
	}

	require.Equal(t, int32(0), ctest_nox_xxx_playerObserverFindGoodSlave2_4EC3E0(nil))
	require.Equal(t, int32(0), ctest_nox_xxx_playerObserverFindGoodSlave_4EC420(nil))
	require.Equal(t, int32(0), find2())
	require.Equal(t, int32(0), find())
	o.setPtr(516, slaves[0])
	o.setPtr(508, slaves[0])
	require.Equal(t, int32(0), find2())
	require.Equal(t, int32(0), find())
	o.setPtr(512, slaves[1])
	require.Equal(t, int32(0), find())
	// A monster without the flag, then one with it.
	slaves[1].set8(8, 2)
	slaves[2].set8(8, 2)
	uds[2].set8(1440, 0x80)
	uds[3].set8(1440, 0x80)
	require.Equal(t, slaves[2].addr(0), find2())
	require.Equal(t, slaves[2].addr(0), find())
	slaves[0].set8(8, 2)
	uds[0].set8(1440, 0x80)
	require.Equal(t, slaves[0].addr(0), find2())
	require.Equal(t, slaves[2].addr(0), find())
}

func TestUnitRemoveChild(t *testing.T) {
	ctest_nox_xxx_unitRemoveChild_4EC470(nil)
	o := newObject(t)
	ctest_nox_xxx_unitRemoveChild_4EC470((*nox_object_t)(o.ptr(0)))
	children := []cmem{newObject(t), newObject(t), newObject(t)}
	o.setPtr(516, children[0])
	for i, c := range children {
		c.setPtr(508, o)
		if i+1 < len(children) {
			c.setPtr(512, children[i+1])
		}
	}
	ctest_nox_xxx_unitRemoveChild_4EC470((*nox_object_t)(o.ptr(0)))
	require.Equal(t, uint32(0), o.u32(516))
	for _, c := range children {
		require.Equal(t, [2]uint32{}, [2]uint32{c.u32(508), c.u32(512)})
	}
}

func TestSub4ECDE0(t *testing.T) {
	testNodeList(t, ctest_sub_4ECDE0, ctest_sub_4ECE10)
}

// testNodeList tests the functions that add a node first to a list and remove one. The nodes have
// the previous one at 4 and the next at 8; the list has the first and the last.
func testNodeList(t *testing.T, add, remove func(unsafe.Pointer, int32) int32) {
	list := newCmem(t, 8)
	nodes := []cmem{newCmem(t, 12), newCmem(t, 12), newCmem(t, 12)}
	for _, n := range nodes {
		n.set32(4, 0xdead)
		require.Equal(t, n.addr(0), add(list.ptr(0), n.addr(0)))
	}
	state := func() []uint32 {
		v := []uint32{list.u32(0), list.u32(4)}
		for _, n := range nodes {
			v = append(v, n.u32(4), n.u32(8))
		}
		return v
	}
	a := func(i int) uint32 { return uint32(nodes[i].addr(0)) }
	require.Equal(t, []uint32{a(2), a(0), a(1), 0, a(2), a(0), 0, a(1)}, state())
	// Remove the middle, the last, then the only one.
	remove(list.ptr(0), nodes[1].addr(0))
	require.Equal(t, []uint32{a(2), a(0), a(2), 0, a(2), a(0), 0, a(0)}, state())
	remove(list.ptr(0), nodes[0].addr(0))
	require.Equal(t, []uint32{a(2), a(2), a(2), 0, a(2), a(0), 0, 0}, state())
	require.Equal(t, int32(0), remove(list.ptr(0), nodes[2].addr(0)))
	require.Equal(t, []uint32{0, 0, a(2), 0, a(2), a(0), 0, 0}, state())
	require.Equal(t, nodes[1].addr(0), remove(list.ptr(0), nodes[1].addr(0)))
}

func TestUnitDropCheckSome(t *testing.T) {
	a, b := newObject(t), newObject(t)
	var res []int32
	for _, cls := range []uint8{0, 2, 4, 8} {
		for _, flags := range []uint32{0, 0x20, 0x10000000, 0x10000020} {
			a.set8(8, cls)
			b.set32(16, flags)
			res = append(res, ctest_nox_xxx_unitDropCheckSome_4EDCD0((*server.Object)(intPtr(a.addr(0))), (*server.Object)(intPtr(b.addr(0)))))
		}
	}
	require.Equal(t, []int32{1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 0, 1, 1, 1, 1, 1}, res)
}

func TestUnitHP(t *testing.T) {
	o := newObject(t)
	ud := newCmem(t, 80)
	o.setPtr(748, ud)
	require.Equal(t, int16(0), ctest_nox_xxx_unitGetHP_4EE780(nil))
	require.Equal(t, int16(0), ctest_nox_xxx_unitGetHP_4EE780((*nox_object_t)(o.ptr(0))))
	require.Equal(t, int16(0), ctest_nox_xxx_unitGetMaxHP_4EE7A0(nil))
	require.Equal(t, int16(0), ctest_nox_xxx_unitGetMaxHP_4EE7A0((*server.Object)(intPtr(o.addr(0)))))
	require.Equal(t, int32(0), ctest_nox_xxx_unitSetMaxHP_4EE7C0(nil, 5))
	require.Equal(t, int32(0), ctest_nox_xxx_unitSetMaxHP_4EE7C0((*server.Object)(intPtr(o.addr(0))), 5))
	ctest_nox_xxx_playerHP_4EE730(nil)
	o.set8(8, 4)
	ctest_nox_xxx_playerHP_4EE730((*server.Object)(intPtr(o.addr(0))))
	require.Equal(t, make(cmem, 80), ud)

	hp := newCmem(t, 6)
	hp.set16(0, 0xfff0)
	o.setPtr(ctestObjectHealthData, hp)
	require.Equal(t, int16(-16), ctest_nox_xxx_unitGetHP_4EE780((*nox_object_t)(o.ptr(0))))
	require.Equal(t, hp.addr(0), ctest_nox_xxx_unitSetMaxHP_4EE7C0((*server.Object)(intPtr(o.addr(0))), -2))
	require.Equal(t, int16(-2), ctest_nox_xxx_unitGetMaxHP_4EE7A0((*server.Object)(intPtr(o.addr(0)))))
	o.set8(8, 2)
	ctest_nox_xxx_playerHP_4EE730((*server.Object)(intPtr(o.addr(0))))
	require.Equal(t, make(cmem, 80), ud)
	o.set8(8, 4)
	ctest_nox_xxx_playerHP_4EE730((*server.Object)(intPtr(o.addr(0))))
	for i := 0; i < 33; i++ {
		require.Equal(t, uint16(0xfff0), ud.u16(12+2*i))
	}
	require.Equal(t, [2]uint16{0, 0}, [2]uint16{ud.u16(10), ud.u16(78)})
}

func TestUnitMana(t *testing.T) {
	o := newObject(t)
	ud := newCmem(t, 12)
	o.setPtr(748, ud)
	ud.set16(4, 0xfff1)
	ud.set16(8, 300)
	require.Equal(t, int16(0), ctest_nox_xxx_unitGetOldMana_4EEC80(nil))
	require.Equal(t, int16(0), ctest_nox_xxx_playerGetMaxMana_4EECB0(nil))
	require.Equal(t, int32(0), ctest_nox_xxx_playerSetMaxMana_4EECD0(0, 1))
	require.Equal(t, int16(0), ctest_nox_xxx_unitGetOldMana_4EEC80((*server.Object)(intPtr(o.addr(0)))))
	o.set8(8, 2)
	require.Equal(t, int16(1000), ctest_nox_xxx_unitGetOldMana_4EEC80((*server.Object)(intPtr(o.addr(0)))))
	require.Equal(t, int16(0), ctest_nox_xxx_playerGetMaxMana_4EECB0((*server.Object)(intPtr(o.addr(0)))))
	require.Equal(t, o.addr(0), ctest_nox_xxx_playerSetMaxMana_4EECD0(o.addr(0), 1))
	require.Equal(t, uint16(300), ud.u16(8))
	o.set8(8, 6)
	require.Equal(t, int16(-15), ctest_nox_xxx_unitGetOldMana_4EEC80((*server.Object)(intPtr(o.addr(0)))))
	require.Equal(t, int16(300), ctest_nox_xxx_playerGetMaxMana_4EECB0((*server.Object)(intPtr(o.addr(0)))))
	require.Equal(t, ud.addr(0), ctest_nox_xxx_playerSetMaxMana_4EECD0(o.addr(0), -7))
	require.Equal(t, int16(-7), ctest_nox_xxx_playerGetMaxMana_4EECB0((*server.Object)(intPtr(o.addr(0)))))
}

func TestUnitInits(t *testing.T) {
	o := newObject(t)
	ud := newCmem(t, 8)
	o.setPtr(748, ud)
	require.Equal(t, ud.ptr(0), ctest_nox_xxx_unitSparkInit_4F0390((*server.Object)(intPtr(o.addr(0)))))
	require.Equal(t, [2]uint32{32, 32}, [2]uint32{ud.u32(0), ud.u32(4)})

	o.set32(56, 0x11111111)
	o.set32(60, 0x22222222)
	require.Equal(t, o.ptr(0), ctest_nox_xxx_unitBoulderInit_4F0420(o.ptr(0)))
	require.Equal(t, [2]uint32{0x11111111, 0x22222222}, [2]uint32{o.u32(156), o.u32(160)})
}

func TestSub4F2570(t *testing.T) {
	var res []int32
	for i := int32(-2); i <= 8; i++ {
		res = append(res, ctest_sub_4F2570(i))
	}
	require.Equal(t, []int32{0, 0, 0, 1, 1, 1, 1, 1, 0, 0, 0}, res)
}
