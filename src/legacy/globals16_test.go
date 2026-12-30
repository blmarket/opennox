package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that free objects of allocation classes (important messages, screen
// particles, trade items, health changes, hits, monster lists and spawns), and make and free the
// classes of trades. The expected values are those of the original C code.

// classObjects allocates n objects of the class h, as C memory of the size.
func classObjects(h unsafe.Pointer, n, size int) testMems {
	var objs testMems
	for i := 0; i < n; i++ {
		objs = append(objs, cmemAt(alloc.AsClass(h).NewObject(), size))
	}
	return objs
}

// freeOrder allocates the free objects of the class h, and returns their indexes in objs (-1 for
// others), in the order of the class.
func freeOrder(h unsafe.Pointer, objs testMems) []int {
	var res []int
	for {
		p := alloc.AsClass(h).NewObject()
		if p == nil {
			return res
		}
		k := -1
		for i, m := range objs {
			if m.ptr(0) == p {
				k = i
			}
		}
		res = append(res, k)
	}
}

// linkList links objs (by next and prev offsets, prev < 0 for none) into a list, and returns its
// head and tail (0 for none).
func linkList(objs testMems, next, prev int) (uint32, uint32) {
	for i, m := range objs {
		m.set32(next, 0)
		if i+1 < len(objs) {
			m.setPtr(next, objs[i+1])
		}
		if prev >= 0 {
			m.set32(prev, 0)
			if i > 0 {
				m.setPtr(prev, objs[i-1])
			}
		}
	}
	if len(objs) == 0 {
		return 0, 0
	}
	return uint32(objs[0].addr(0)), uint32(objs[len(objs)-1].addr(0))
}

// listOrder is the indexes in objs of the list at head (by next).
func listOrder(head uint32, objs testMems, next int) []uint32 {
	var res []uint32
	for p := head; p != 0 && len(res) < 100; p = cmemAt(unsafe.Pointer(uintptr(p)), next+4).u32(next) {
		res = append(res, objs.ref(p))
	}
	return res
}

func TestImportantMsgsAck(t *testing.T) {
	cls := cmemmap(0x5D4594, 1565508, 4).restored(t)
	head := cvar(ctestvar_dword_5d4594_1565512()).restored(t)
	tail := cvar(ctestvar_dword_5d4594_1565516()).restored(t)
	mask := cvar(ctestvar_dword_5d4594_2649712()).restored(t)
	var res []any
	for seed := uint64(0); seed < 400; seed++ {
		r := newTestRand(seed)
		n := r.IntN(5)
		h := newTestClass(t, 416, n+1)
		cls.set32(0, uint32(uintptr(h)))
		msgs := classObjects(h, n, 416)
		var units testMems
		for _, m := range msgs {
			m.set8(251, uint8(0x30+r.IntN(5)))
			// (With the bit 31 of the player excluded by a target of -1.)
			m.set32(168, r.Uint32()&0x8000000F)
			m.set32(176, r.Uint32()&0x8000000F)
			m.set8(250, []uint8{0xFF, 0, 1, 2, 0x80, 0x81, 0x83}[r.IntN(7)])
			for k := 0; k < 4; k++ {
				m.set32(4+4*k, uint32(r.IntN(3)))
			}
			if r.IntN(2) == 0 {
				u := newCmem(t, 152)
				u.set32(148, 0xFFFFFFFF)
				m.setPtr(404, u)
				units = append(units, u)
			}
		}
		h1, t1 := linkList(msgs, 408, 412)
		head.set32(0, h1)
		tail.set32(0, t1)
		mask.set32(0, r.Uint32()&0x8000000F)
		switch k := r.IntN(4); k {
		case 0:
			res = append(res, ctest_sub_4E55F0(uint8(r.IntN(4))))
		case 1:
			res = append(res, ctest_nox_net_importantACK_4E55A0(int32(r.IntN(4)), int32(r.IntN(3))))
		case 2:
			res = append(res, ctest_sub_4E4F80())
		case 3:
			if n > 0 {
				i, a3 := r.IntN(n), r.IntN(4)
				ctest_sub_4E54D0(int32(1)<<a3|int32(r.IntN(16)), (*nox_important_msg_t)(msgs[i].ptr(0)), int32(a3))
			}
		}
		order := listOrder(head.u32(0), msgs, 408)
		res = append(res, order, msgs.ref(tail.u32(0)))
		for _, p := range order {
			m := msgs[p>>16&0xFF]
			res = append(res, m.u32(168), msgs.ref(m.u32(412)))
		}
		res = append(res, units.words(), freeOrder(h, msgs))
	}
	require.Equal(t, "3730f14315d223a573d48ea5b4dbbac99c88ad92", hashResults(res...))
}

func TestScreenParticleFree(t *testing.T) {
	cls := cvar(ctestvar_nox_alloc_screenParticles_806044()).restored(t)
	head := cvar(ctestvar_nox_screenParticles_head()).restored(t)
	tail := cvar(ctestvar_dword_5d4594_806052()).restored(t)
	var res []any
	for i := 0; i < 3; i++ {
		h := newTestClass(t, 52, 4)
		cls.set32(0, uint32(uintptr(h)))
		ps := classObjects(h, 3, 52)
		h1, t1 := linkList(ps, 44, 48)
		head.set32(0, h1)
		tail.set32(0, t1)
		ctest_sub_431700(ps[i].ptr(0))
		res = append(res, listOrder(head.u32(0), ps, 44), ps.ref(tail.u32(0)), freeOrder(h, ps))
	}
	require.Equal(t, "01b83994aaeb247211f13c07ed9b946ff5c69364", hashResults(res...))
}

func TestClassListsFree(t *testing.T) {
	items := cvar(ctestvar_nox_alloc_tradeItems_2386496()).restored(t)
	health := cvar(ctestvar_nox_alloc_healthChange_1301772()).restored(t)
	healthList := cvar(ctestvar_dword_5d4594_1301776()).restored(t)
	monsters := cvar(ctestvar_nox_alloc_monsterList_2386220()).restored(t)
	monsterList := cvar(ctestvar_dword_5d4594_2386224()).restored(t)
	monsterCnt := cvar(ctestvar_dword_5d4594_2386228()).restored(t)
	var res []any
	for n := 0; n < 4; n++ {
		h := newTestClass(t, 16, 5)
		items.set32(0, uint32(uintptr(h)))
		objs := classObjects(h, n, 16)
		h1, _ := linkList(objs, 8, 12)
		res = append(res, ctest_sub_50F6B0((*server.TradeItem)(unsafe.Pointer(uintptr(h1)))), freeOrder(h, objs))

		h = newTestClass(t, 148, 5)
		monsters.set32(0, uint32(uintptr(h)))
		objs = classObjects(h, n, 148)
		h1, _ = linkList(objs, 140, 144)
		monsterList.set32(0, h1)
		monsterCnt.set32(0, 10)
		res = append(res, ctest_sub_50DE10(), monsterList.u32(0), monsterCnt.u32(0), freeOrder(h, objs))
	}
	for i := 0; i < 3; i++ {
		h := newTestClass(t, 20, 4)
		health.set32(0, uint32(uintptr(h)))
		objs := classObjects(h, 3, 20)
		h1, _ := linkList(objs, 12, 16)
		healthList.set32(0, h1)
		ctest_sub_49A880((*nox_health_change_t)(objs[i].ptr(0)))
		res = append(res, listOrder(healthList.u32(0), objs, 12), freeOrder(h, objs))
	}
	require.Equal(t, "d659fa61cb5ef33bfe31c0b82be34d87815dcbe7", hashResults(res...))
}

func TestShopClasses(t *testing.T) {
	initHandles()
	sessions := cvar(ctestvar_nox_alloc_tradeSession_2386492()).restored(t)
	items := cvar(ctestvar_nox_alloc_tradeItems_2386496()).restored(t)
	shops := cmemmap(0x5D4594, 2386364, 0x80+8).restored(t)
	g := cvar(ctestvar_dword_5d4594_2386500()).restored(t)
	var res []any
	fill := func() {
		for i := range shops {
			shops[i] = 0xEE
		}
		g.set32(0, 0xEE)
	}
	fill()
	res = append(res, ctest_nox_xxx_registerShopClasses_50E2A0(), shops.clone(), g.u32(0))
	for _, c := range []cmem{sessions, items} {
		h := unsafe.Pointer(uintptr(c.u32(0)))
		name, n, d := classInfo(h)
		res = append(res, name, n, d)
		alloc.AsClass(h).Free()
	}
	for k := 0; k < 4; k++ {
		var hs []unsafe.Pointer
		for i, c := range []cmem{sessions, items} {
			c.set32(0, 0)
			hs = append(hs, nil)
			if k>>i&1 != 0 {
				hs[i] = newTestClass(t, 8, 2)
				c.set32(0, uint32(uintptr(hs[i])))
			}
		}
		fill()
		res = append(res, ctest_nox_xxx_deleteShopInventories_50E300(), sessions.u32(0), items.u32(0), shops.clone(), g.u32(0))
		for _, h := range hs {
			res = append(res, h != nil && alloc.AsClass(h) == nil)
		}
	}
	require.Equal(t, "1f3d0c19759745bbd27f58616a133a295fc56521", hashResults(res...))
}

func TestHitArrayAlloc(t *testing.T) {
	initHandles()
	cls := cvar(ctestvar_nox_alloc_hit_2491548()).restored(t)
	list := cvar(ctestvar_dword_5d4594_2491544()).restored(t)
	buckets := cmemmap(0x5D4594, 2490520, 0x400+4).restored(t)
	var res []any
	fill := func() {
		for i := range buckets {
			buckets[i] = 0xEE
		}
	}
	cls.set32(0, 0)
	list.set32(0, 0)
	fill()
	ctest_nox_xxx_allocHitArray_5486D0()
	h := unsafe.Pointer(uintptr(cls.u32(0)))
	name, n, d := classInfo(h)
	res = append(res, name, n, d, buckets.clone(), list.u32(0))
	alloc.AsClass(h).Free()
	for seed := uint64(0); seed < 10; seed++ {
		r := newTestRand(seed)
		h := newTestClass(t, 28, 6)
		cls.set32(0, uint32(uintptr(h)))
		hits := classObjects(h, r.IntN(5), 28)
		for _, m := range hits {
			m.set32(24, uint32(r.IntN(256)))
		}
		h1, _ := linkList(hits, 4, -1)
		list.set32(0, h1)
		fill()
		ctest_nox_xxx_allocHitArray_5486D0()
		res = append(res, cls.u32(0) == uint32(uintptr(h)), buckets.clone(), list.u32(0), freeOrder(h, hits))
	}
	require.Equal(t, "2e4e0336967fbcb6c8dfbc463c539f80d3eb6392", hashResults(res...))
}

func TestSpawnOfMonsterFree(t *testing.T) {
	cls := cvar(ctestvar_nox_alloc_spawn_2386216()).restored(t)
	spawns := cvar(ctestvar_dword_5d4594_2386212()).restored(t)
	var res []any
	ctest_sub_50E140(nil)
	for k := 0; k < 8; k++ {
		h := newTestClass(t, 12, 4)
		cls.set32(0, uint32(uintptr(h)))
		objs := classObjects(h, 3, 12)
		h1, _ := linkList(objs, 4, 8)
		spawns.set32(0, h1)
		a1, ud := newObject(t), newCmem(t, 2200)
		a1.setPtr(748, ud)
		other, ud2 := newObject(t), newCmem(t, 100)
		other.setPtr(748, ud2)
		ud2.set8(86, 5)
		if k&1 != 0 {
			ud.setPtr(2192, other)
		}
		if k&6 != 0 {
			ud.setPtr(2196, objs[k>>1-1])
		}
		ctest_sub_50E140((*server.Object)(intPtr(a1.addr(0))))
		res = append(res, ud.u32(2192), ud.u32(2196), ud2[86], listOrder(spawns.u32(0), objs, 4), freeOrder(h, objs))
	}
	require.Equal(t, "df64fd8ae797509d4bd39195da0a8f3190036b72", hashResults(res...))
}
