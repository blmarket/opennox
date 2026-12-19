package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "defs.h"
extern void* nox_alloc_tradeSession_2386492;
extern void* nox_alloc_tradeItems_2386496;
extern uint32_t dword_5d4594_2386500;
extern uint32_t dword_5d4594_2386576;
extern void* dword_5d4594_1599540;
extern uint32_t dword_5d4594_1599696;
extern uint32_t dword_5d4594_1565616;
static char* nox_go_str_gold_50E870() { return "Gold"; }
static char* nox_go_str_gameball_4E6230() { return "GameBall"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that free trade sessions (with their objects), remove units of the list of units, decay
// objects, and find monsters and game balls of the objects of the server, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

//export sub_50E360
func sub_50E360() C.int {
	// Frees the objects of the items of the shops, and all the trade sessions and items.
	for s := (*C.nox_trade_session_t)(intPtr(C.int(C.dword_5d4594_2386500))); s != nil; s = s.next {
		if s.is_shop != 0 {
			for it := s.shop_items; it != nil; it = it.next {
				nox_xxx_objectFreeMem_4E38A0(it.item)
			}
			s.shop_items = nil
		}
	}
	alloc.AsClass(C.nox_alloc_tradeSession_2386492).FreeAllObjects()
	alloc.AsClass(C.nox_alloc_tradeItems_2386496).FreeAllObjects()
	C.memset(memmap.PtrOff(0x5D4594, 2386364), 0, 0x80)
	C.dword_5d4594_2386500 = 0
	return 0
}

//export nox_xxx_createShopStruct_50E870
func nox_xxx_createShopStruct_50E870() *C.nox_trade_session_t {
	// A new trade session (with two gold objects), first in the list.
	s := (*C.nox_trade_session_t)(alloc.AsClass(C.nox_alloc_tradeSession_2386492).NewObject())
	if s == nil {
		return nil
	}
	s.player1 = 0
	s.player2 = 0
	s.accept1 = 0
	s.accept2 = 0
	s.offer1 = nil
	s.offer2 = nil
	s.gold1 = 0
	s.gold2 = 0
	s.shop_items = nil
	s.gold_obj1 = C.uint32_t(uintptr(unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(C.nox_go_str_gold_50E870()))))
	s.gold_obj2 = C.uint32_t(uintptr(unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(C.nox_go_str_gold_50E870()))))
	s.prev = nil
	s.next = (*C.nox_trade_session_t)(intPtr(C.int(C.dword_5d4594_2386500)))
	if s.next != nil {
		s.next.prev = s
	}
	C.dword_5d4594_2386500 = C.uint32_t(uintptr(unsafe.Pointer(s)))
	return s
}

//export sub_510000
func sub_510000(a1 *C.nox_trade_session_t) {
	// Frees the trade session, its shop items (with their objects), gold objects and offers.
	for it := a1.shop_items; it != nil; {
		next := it.next
		nox_xxx_objectFreeMem_4E38A0(it.item)
		alloc.AsClass(C.nox_alloc_tradeItems_2386496).FreeObjectFirst(unsafe.Pointer(it))
		it = next
	}
	nox_xxx_objectFreeMem_4E38A0((*nox_object_t)(intPtr(C.int(a1.gold_obj1))))
	nox_xxx_objectFreeMem_4E38A0((*nox_object_t)(intPtr(C.int(a1.gold_obj2))))
	sub_50F6B0(a1.offer1)
	sub_50F6B0(a1.offer2)
	if a1.next != nil {
		a1.next.prev = a1.prev
	}
	if a1.prev != nil {
		a1.prev.next = a1.next
	}
	if uint32(uintptr(unsafe.Pointer(a1))) == uint32(C.dword_5d4594_2386500) {
		C.dword_5d4594_2386500 = C.uint32_t(uintptr(unsafe.Pointer(a1.next)))
	}
	alloc.AsClass(C.nox_alloc_tradeSession_2386492).FreeObjectFirst(unsafe.Pointer(a1))
}

//export sub_504A10
func sub_504A10(a1 C.int) C.int {
	// Removes the unit a1 from the list of units (and from the list of objects, by 444 and 448),
	// and frees it.
	if a1 == 0 {
		return 0
	}
	n := (*C.nox_dblLinkedList)(C.dword_5d4594_1599540)
	if n == nil {
		return 0
	}
	for C.int(uintptr(n.value)) != a1 {
		n = (*C.nox_dblLinkedList)(n.next)
		if n == nil {
			return 0
		}
	}
	if next := (*C.nox_dblLinkedList)(n.next); next != nil {
		next.prev = n.prev
	}
	if prev := (*C.nox_dblLinkedList)(n.prev); prev != nil {
		prev.next = n.next
	}
	if unsafe.Pointer(n) == C.dword_5d4594_1599540 {
		C.dword_5d4594_1599540 = n.next
	}
	if v := unsafe.Pointer(AsObjectP(n.value).ObjNext); v != nil {
		(*[113]uint32)(v)[112] = uint32(uintptr(unsafe.Pointer(AsObjectP(n.value).ObjPrev)))
	}
	if v := unsafe.Pointer(AsObjectP(n.value).ObjPrev); v != nil {
		(*[113]uint32)(v)[111] = uint32(uintptr(unsafe.Pointer(AsObjectP(n.value).ObjNext)))
	}
	nox_xxx_objectFreeMem_4E38A0((*nox_object_t)(n.value))
	C.free(unsafe.Pointer(n))
	return 1
}

//export nox_xxx_decay_511750
func nox_xxx_decay_511750() {
	// Removes the objects of the list of decays (by 468) to decay now (at 136, or with 492), and
	// deletes the ones of their times.
	for p := intPtr(C.int(C.dword_5d4594_2386576)); p != nil; {
		next := unsafe.Pointer(uintptr(AsObjectP(p).Field117))
		if AsObjectP(p).InvHolder != nil {
			nox_xxx_decay_5116F0((*C.nox_object_t)(p))
		} else {
			if AsObjectP(p).Field34 > gameFrame() {
				return
			}
			nox_xxx_decay_5116F0((*C.nox_object_t)(p))
			(*[21]uint8)(p)[20] = uint8(AsObjectP(p).Field5) | 0x80
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p))
		}
		p = next
	}
}

//export sub_4E6230
func sub_4E6230() C.int {
	// The first object of the server that is a game ball.
	if C.dword_5d4594_1565616 == 0 {
		C.dword_5d4594_1565616 = C.uint32_t(nox_xxx_getNameId_4E3AA0(C.nox_go_str_gameball_4E6230()))
	}
	for p := nox_server_getFirstObject_4DA790(); p != nil; p = nox_server_getNextObject_4DA7A0(p) {
		if uint32((*[3]uint16)(unsafe.Pointer(p))[2]) == uint32(C.dword_5d4594_1565616) {
			return C.int(uintptr(unsafe.Pointer(p)))
		}
	}
	return 0
}

// minimapMonster is the first monster of the objects of the server from p (as dword_5d4594_1599696),
// as its position (at 56), or 0.
func minimapMonster(p *nox_object_t) C.int {
	for {
		C.dword_5d4594_1599696 = C.uint32_t(uintptr(unsafe.Pointer(p)))
		if p == nil {
			return 0
		}
		if (*[9]uint8)(unsafe.Pointer(p))[8]&2 != 0 {
			return C.int(uintptr(unsafe.Pointer(p))) + 56
		}
		p = nox_server_getNextObject_4DA7A0(p)
	}
}

//export nox_xxx_minimapFirstMonster_50AAE0
func nox_xxx_minimapFirstMonster_50AAE0() C.int {
	return minimapMonster(nox_server_getFirstObject_4DA790())
}

//export nox_xxx_minimapNextMonster_50AB10
func nox_xxx_minimapNextMonster_50AB10() C.int {
	return minimapMonster(nox_server_getNextObject_4DA7A0((*nox_object_t)(intPtr(C.int(C.dword_5d4594_1599696)))))
}
