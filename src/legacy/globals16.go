package legacy

/*
#include <string.h>
#include "defs.h"
extern void* nox_alloc_screenParticles_806044;
extern void* nox_alloc_tradeItems_2386496;
extern void* nox_alloc_tradeSession_2386492;
extern uint32_t dword_5d4594_2386500;
extern void* nox_alloc_hit_2491548;
extern uint32_t dword_5d4594_2491544;
extern uint32_t dword_5d4594_1565512;
extern uint32_t dword_5d4594_1565516;
extern uint32_t dword_5d4594_2649712;
extern void* nox_alloc_healthChange_1301772;
extern uint32_t dword_5d4594_1301776;
extern void* nox_alloc_monsterList_2386220;
extern uint32_t dword_5d4594_2386224;
extern uint32_t dword_5d4594_2386228;
extern void* nox_alloc_spawn_2386216;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that free objects of allocation classes (important messages, screen particles, trade
// items, health changes, hits, monster lists and spawns), and make and free the classes of
// trades, ported to Go. They keep their C names and signatures, for the C code that calls them.

//export sub_4E4FC0
func sub_4E4FC0(a1 *C.nox_important_msg_t) {
	// Removes the important message from the list, and frees it.
	if a1.prev != nil {
		a1.prev.next = a1.next
	} else {
		C.dword_5d4594_1565512 = C.uint32_t(uintptr(unsafe.Pointer(a1.next)))
	}
	if a1.next != nil {
		a1.next.prev = a1.prev
	} else {
		C.dword_5d4594_1565516 = C.uint32_t(uintptr(unsafe.Pointer(a1.prev)))
	}
	alloc.AsClass(*(*unsafe.Pointer)(memmap.PtrOff(0x5D4594, 1565508))).FreeObjectFirst(unsafe.Pointer(a1))
}

//export sub_4E54D0
func sub_4E54D0(a1 C.int, a2 *C.nox_important_msg_t, a3 C.int) {
	// Acks the important message by the players of the mask a1 (a3 is the player), and removes it
	// once its target or all of its players (but the excluded one) acked it.
	if v3 := a2.field_404; v3 != 0 {
		if d := a2.data[0]; d == 49 || d == 50 || d == 51 {
			AsObjectP(intPtr(C.int(v3))).Field37 &^= uint32(a1)
		}
	}
	v5 := uint32(C.dword_5d4594_2649712) & uint32(a2.players)
	switch v6 := int8(a2.target); {
	case v6 == -1:
		a2.acked |= C.uint32_t(a1)
		if v5&uint32(a2.acked) == v5 {
			sub_4E4FC0(a2)
		}
	case v6 >= 0:
		if C.int(a2.target) == a3 {
			sub_4E4FC0(a2)
		}
	default:
		// (x86 shifts by the count modulo 32.)
		v8 := uint32(1) << (uint32(v6) & 0x7F & 31)
		a2.acked |= C.uint32_t(a1)
		if v5&^v8&uint32(a2.acked) == v5&^v8 {
			sub_4E4FC0(a2)
		}
	}
}

// importantMsgs calls fnc for each important message, which may remove it.
func importantMsgs(fnc func(m *C.nox_important_msg_t)) {
	for m := (*C.nox_important_msg_t)(intPtr(C.int(C.dword_5d4594_1565512))); m != nil; {
		next := m.next
		fnc(m)
		m = next
	}
}

//export sub_4E55F0
func sub_4E55F0(a1 C.uchar) C.int {
	importantMsgs(func(m *C.nox_important_msg_t) {
		sub_4E54D0(C.int(1)<<(uint32(a1)&31), m, C.int(a1))
	})
	return 0
}

//export nox_net_importantACK_4E55A0
func nox_net_importantACK_4E55A0(a1, a2 C.int) C.int {
	importantMsgs(func(m *C.nox_important_msg_t) {
		if C.int(m.sent_frame[a1]) == a2 {
			sub_4E54D0(C.int(1)<<(uint32(a1)&31), m, a1)
		}
	})
	return 0
}

//export sub_4E4F80
func sub_4E4F80() C.int {
	importantMsgs(func(m *C.nox_important_msg_t) {
		if d := m.data[0]; d >= 0x31 && d <= 0x33 {
			sub_4E4FC0(m)
		}
	})
	return 0
}

//export sub_431700
func sub_431700(a1 *C.uint64_t) {
	sub_4316C0((*C.nox_screenParticle)(unsafe.Pointer(a1)))
	alloc.AsClass(C.nox_alloc_screenParticles_806044).FreeObjectFirst(unsafe.Pointer(a1))
}

//export sub_50F6B0
func sub_50F6B0(a1 *C.nox_trade_item_t) C.int {
	for p := a1; p != nil; {
		next := p.next
		alloc.AsClass(C.nox_alloc_tradeItems_2386496).FreeObjectFirst(unsafe.Pointer(p))
		p = next
	}
	return 0
}

//export sub_49A880
func sub_49A880(a1 *C.nox_health_change_t) {
	if a1.prev != nil {
		a1.prev.next = a1.next
	} else {
		C.dword_5d4594_1301776 = C.uint32_t(uintptr(unsafe.Pointer(a1.next)))
	}
	if a1.next != nil {
		a1.next.prev = a1.prev
	}
	alloc.AsClass(C.nox_alloc_healthChange_1301772).FreeObjectFirst(unsafe.Pointer(a1))
}

//export nox_xxx_deleteShopInventories_50E300
func nox_xxx_deleteShopInventories_50E300() C.int {
	if C.nox_alloc_tradeSession_2386492 != nil {
		alloc.AsClass(C.nox_alloc_tradeSession_2386492).Free()
	}
	C.nox_alloc_tradeSession_2386492 = nil
	if C.nox_alloc_tradeItems_2386496 != nil {
		alloc.AsClass(C.nox_alloc_tradeItems_2386496).Free()
	}
	C.memset(memmap.PtrOff(0x5D4594, 2386364), 0, 0x80)
	C.nox_alloc_tradeItems_2386496 = nil
	C.dword_5d4594_2386500 = 0
	return 0
}

//export nox_xxx_registerShopClasses_50E2A0
func nox_xxx_registerShopClasses_50E2A0() C.int {
	C.nox_alloc_tradeSession_2386492 = newAllocClass("TradeSessions", C.sizeof_nox_trade_session_t, 64)
	if C.nox_alloc_tradeSession_2386492 == nil {
		return 0
	}
	C.nox_alloc_tradeItems_2386496 = newAllocClass("TradeItems", C.sizeof_nox_trade_item_t, 500)
	if C.nox_alloc_tradeItems_2386496 == nil {
		nox_xxx_deleteShopInventories_50E300()
		return 0
	}
	C.memset(memmap.PtrOff(0x5D4594, 2386364), 0, 0x80)
	C.dword_5d4594_2386500 = 0
	return 1
}

//export nox_xxx_allocHitArray_5486D0
func nox_xxx_allocHitArray_5486D0() {
	// Makes the class of hits (and clears their buckets) the first time, else clears the buckets
	// of the hits, and frees them.
	cls := C.nox_alloc_hit_2491548
	if cls == nil {
		cls = newAllocClass("Hit", C.sizeof_nox_collide_hit_t, 1024)
		C.nox_alloc_hit_2491548 = cls
		C.memset(memmap.PtrOff(0x5D4594, 2490520), 0, 0x400)
	}
	for i := (*C.nox_collide_hit_t)(intPtr(C.int(C.dword_5d4594_2491544))); i != nil; i = i.next {
		*memmap.PtrUint32(0x5D4594, 2490520+4*uintptr(i.bucket)) = 0
	}
	alloc.AsClass(cls).FreeAllObjects()
	C.dword_5d4594_2491544 = 0
}

//export sub_50DE10
func sub_50DE10() C.int {
	for p := (*C.nox_monster_list_t)(intPtr(C.int(C.dword_5d4594_2386224))); p != nil; {
		next := p.next
		alloc.AsClass(C.nox_alloc_monsterList_2386220).FreeObjectFirst(unsafe.Pointer(p))
		p = next
		C.dword_5d4594_2386228--
	}
	C.dword_5d4594_2386224 = 0
	return 0
}

//export sub_50E140
func sub_50E140(a1 C.int) {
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
		sub_50E1B0((*C.nox_spawn_t)(s))
		alloc.AsClass(C.nox_alloc_spawn_2386216).FreeObjectFirst(unsafe.Pointer(uintptr(asMonsterUpdate(ud).Field549)))
		asMonsterUpdate(ud).Field549 = 0
	}
}
