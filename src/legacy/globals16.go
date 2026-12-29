package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions that free objects of allocation classes (important messages, screen particles, trade
// items, health changes, hits, monster lists and spawns), and make and free the classes of
// trades, ported to Go. They keep their C names and signatures, for the C code that calls them.

func sub_4E4FC0(a1 *nox_important_msg_t) {
	// Removes the important message from the list, and frees it.
	if a1.prev != nil {
		a1.prev.next = a1.next
	} else {
		dword_5d4594_1565512 = uint32(uintptr(unsafe.Pointer(a1.next)))
	}
	if a1.next != nil {
		a1.next.prev = a1.prev
	} else {
		dword_5d4594_1565516 = uint32(uintptr(unsafe.Pointer(a1.prev)))
	}
	alloc.AsClass(*(*unsafe.Pointer)(memmap.PtrOff(0x5D4594, 1565508))).FreeObjectFirst(unsafe.Pointer(a1))
}

func sub_4E54D0(a1 int32, a2 *nox_important_msg_t, a3 int32) {
	// Acks the important message by the players of the mask a1 (a3 is the player), and removes it
	// once its target or all of its players (but the excluded one) acked it.
	if v3 := a2.field_404; v3 != 0 {
		if d := a2.data[0]; d == 49 || d == 50 || d == 51 {
			AsObjectP(intPtr(int32(v3))).Field37 &^= uint32(a1)
		}
	}
	v5 := uint32(dword_5d4594_2649712) & uint32(a2.players)
	switch v6 := int8(a2.target); {
	case v6 == -1:
		a2.acked |= uint32(a1)
		if v5&uint32(a2.acked) == v5 {
			sub_4E4FC0(a2)
		}
	case v6 >= 0:
		if int32(a2.target) == a3 {
			sub_4E4FC0(a2)
		}
	default:
		// (x86 shifts by the count modulo 32.)
		v8 := uint32(1) << (uint32(v6) & 0x7F & 31)
		a2.acked |= uint32(a1)
		if v5&^v8&uint32(a2.acked) == v5&^v8 {
			sub_4E4FC0(a2)
		}
	}
}

// importantMsgs calls fnc for each important message, which may remove it.
func importantMsgs(fnc func(m *nox_important_msg_t)) {
	for m := (*nox_important_msg_t)(intPtr(int32(dword_5d4594_1565512))); m != nil; {
		next := m.next
		fnc(m)
		m = next
	}
}

func sub_4E55F0(a1 uint8) int32 {
	importantMsgs(func(m *nox_important_msg_t) {
		sub_4E54D0(int32(1)<<(uint32(a1)&31), m, int32(a1))
	})
	return 0
}

func nox_net_importantACK_4E55A0(a1, a2 int32) int32 {
	importantMsgs(func(m *nox_important_msg_t) {
		if int32(m.sent_frame[a1]) == a2 {
			sub_4E54D0(int32(1)<<(uint32(a1)&31), m, a1)
		}
	})
	return 0
}

func sub_4E4F80() int32 {
	importantMsgs(func(m *nox_important_msg_t) {
		if d := m.data[0]; d >= 0x31 && d <= 0x33 {
			sub_4E4FC0(m)
		}
	})
	return 0
}

func sub_431700(a1 *uint64) {
	sub_4316C0((*nox_screenParticle)(unsafe.Pointer(a1)))
	alloc.AsClass(nox_alloc_screenParticles_806044).FreeObjectFirst(unsafe.Pointer(a1))
}

func sub_50F6B0(a1 *server.TradeItem) int32 {
	for p := a1; p != nil; {
		next := p.Next
		alloc.AsClass(nox_alloc_tradeItems_2386496).FreeObjectFirst(unsafe.Pointer(p))
		p = next
	}
	return 0
}

func sub_49A880(a1 *nox_health_change_t) {
	if a1.prev != nil {
		a1.prev.next = a1.next
	} else {
		dword_5d4594_1301776 = uint32(uintptr(unsafe.Pointer(a1.next)))
	}
	if a1.next != nil {
		a1.next.prev = a1.prev
	}
	alloc.AsClass(nox_alloc_healthChange_1301772).FreeObjectFirst(unsafe.Pointer(a1))
}

func nox_xxx_deleteShopInventories_50E300() int32 {
	if nox_alloc_tradeSession_2386492 != nil {
		alloc.AsClass(nox_alloc_tradeSession_2386492).Free()
	}
	nox_alloc_tradeSession_2386492 = nil
	if nox_alloc_tradeItems_2386496 != nil {
		alloc.AsClass(nox_alloc_tradeItems_2386496).Free()
	}
	cMemset(memmap.PtrOff(0x5D4594, 2386364), 0, 0x80)
	nox_alloc_tradeItems_2386496 = nil
	dword_5d4594_2386500 = 0
	return 0
}

func nox_xxx_registerShopClasses_50E2A0() int32 {
	nox_alloc_tradeSession_2386492 = newAllocClass("TradeSessions", unsafe.Sizeof(server.TradeSession{}), 64)
	if nox_alloc_tradeSession_2386492 == nil {
		return 0
	}
	nox_alloc_tradeItems_2386496 = newAllocClass("TradeItems", unsafe.Sizeof(server.TradeItem{}), 500)
	if nox_alloc_tradeItems_2386496 == nil {
		nox_xxx_deleteShopInventories_50E300()
		return 0
	}
	cMemset(memmap.PtrOff(0x5D4594, 2386364), 0, 0x80)
	dword_5d4594_2386500 = 0
	return 1
}

func nox_xxx_allocHitArray_5486D0() {
	// Makes the class of hits (and clears their buckets) the first time, else clears the buckets
	// of the hits, and frees them.
	cls := nox_alloc_hit_2491548
	if cls == nil {
		cls = newAllocClass("Hit", sizeof_nox_collide_hit_t, 1024)
		nox_alloc_hit_2491548 = cls
		cMemset(memmap.PtrOff(0x5D4594, 2490520), 0, 0x400)
	}
	for i := (*nox_collide_hit_t)(intPtr(int32(dword_5d4594_2491544))); i != nil; i = i.next {
		*memmap.PtrUint32(0x5D4594, 2490520+4*uintptr(i.bucket)) = 0
	}
	alloc.AsClass(cls).FreeAllObjects()
	dword_5d4594_2491544 = 0
}

func sub_50DE10() int32 {
	for p := (*nox_monster_list_t)(intPtr(int32(dword_5d4594_2386224))); p != nil; {
		next := p.next
		alloc.AsClass(nox_alloc_monsterList_2386220).FreeObjectFirst(unsafe.Pointer(p))
		p = next
		dword_5d4594_2386228--
	}
	dword_5d4594_2386224 = 0
	return 0
}

func sub_50E140(a1 int32) {
	// Frees the spawn of the monster a1 (at 2196 of its data), and releases its owner (at 2192).
	if a1 == 0 {
		return
	}
	type spawnOwnerUD16 struct {
		_     [86]byte
		Count uint8
	}
	ud := AsObjectP(intPtr(a1)).UpdateData
	if v2 := unsafe.Pointer(asMonsterUpdate(ud).Field548); v2 != nil {
		ud2 := AsObjectP(v2).UpdateData
		(*spawnOwnerUD16)(ud2).Count--
		asMonsterUpdate(ud).Field548 = nil
	}
	if s := unsafe.Pointer(uintptr(asMonsterUpdate(ud).Field549)); s != nil {
		sub_50E1B0((*nox_spawn_t)(s))
		alloc.AsClass(nox_alloc_spawn_2386216).FreeObjectFirst(unsafe.Pointer(uintptr(asMonsterUpdate(ud).Field549)))
		asMonsterUpdate(ud).Field549 = 0
	}
}
