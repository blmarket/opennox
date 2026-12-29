package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions that free trade sessions (with their objects), remove units of the list of units, decay
// objects, and find monsters and game balls of the objects of the server, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

func sub_50E360() int32 {
	// Frees the objects of the items of the shops, and all the trade sessions and items.
	for s := (*server.TradeSession)(intPtr(int32(dword_5d4594_2386500))); s != nil; s = s.Next {
		if s.IsShop != 0 {
			for it := s.ShopItems; it != nil; it = it.Next {
				nox_xxx_objectFreeMem_4E38A0(asObjectC(it.Item))
			}
			s.ShopItems = nil
		}
	}
	alloc.AsClass(nox_alloc_tradeSession_2386492).FreeAllObjects()
	alloc.AsClass(nox_alloc_tradeItems_2386496).FreeAllObjects()
	cMemset(memmap.PtrOff(0x5D4594, 2386364), 0, 0x80)
	dword_5d4594_2386500 = 0
	return 0
}

func nox_xxx_createShopStruct_50E870() *server.TradeSession {
	// A new trade session (with two gold objects), first in the list.
	s := (*server.TradeSession)(alloc.AsClass(nox_alloc_tradeSession_2386492).NewObject())
	if s == nil {
		return nil
	}
	s.Player1 = nil
	s.Player2 = nil
	s.Accept1 = 0
	s.Accept2 = 0
	s.Offer1 = nil
	s.Offer2 = nil
	s.Gold1 = 0
	s.Gold2 = 0
	s.ShopItems = nil
	s.GoldObj1 = asObjectS(nox_xxx_newObjectByTypeID_4E3810(internCStr("Gold")))
	s.GoldObj2 = asObjectS(nox_xxx_newObjectByTypeID_4E3810(internCStr("Gold")))
	s.Prev = nil
	s.Next = (*server.TradeSession)(intPtr(int32(dword_5d4594_2386500)))
	if s.Next != nil {
		s.Next.Prev = s
	}
	dword_5d4594_2386500 = uint32(uintptr(unsafe.Pointer(s)))
	return s
}

func sub_510000(a1 *server.TradeSession) {
	// Frees the trade session, its shop items (with their objects), gold objects and offers.
	for it := a1.ShopItems; it != nil; {
		next := it.Next
		nox_xxx_objectFreeMem_4E38A0(asObjectC(it.Item))
		alloc.AsClass(nox_alloc_tradeItems_2386496).FreeObjectFirst(unsafe.Pointer(it))
		it = next
	}
	nox_xxx_objectFreeMem_4E38A0(asObjectC(a1.GoldObj1))
	nox_xxx_objectFreeMem_4E38A0(asObjectC(a1.GoldObj2))
	sub_50F6B0(a1.Offer1)
	sub_50F6B0(a1.Offer2)
	if a1.Next != nil {
		a1.Next.Prev = a1.Prev
	}
	if a1.Prev != nil {
		a1.Prev.Next = a1.Next
	}
	if uint32(uintptr(unsafe.Pointer(a1))) == uint32(dword_5d4594_2386500) {
		dword_5d4594_2386500 = uint32(uintptr(unsafe.Pointer(a1.Next)))
	}
	alloc.AsClass(nox_alloc_tradeSession_2386492).FreeObjectFirst(unsafe.Pointer(a1))
}

func nox_xxx_decay_511750() {
	// Removes the objects of the list of decays (by 468) to decay now (at 136, or with 492), and
	// deletes the ones of their times.
	for p := intPtr(int32(dword_5d4594_2386576)); p != nil; {
		next := unsafe.Pointer(uintptr(AsObjectP(p).Field117))
		if AsObjectP(p).InvHolder != nil {
			nox_xxx_decay_5116F0((*nox_object_t)(p))
		} else {
			if AsObjectP(p).Field34 > gameFrame() {
				return
			}
			nox_xxx_decay_5116F0((*nox_object_t)(p))
			AsObjectP(p).Field5 |= 0x80
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p))
		}
		p = next
	}
}

func sub_4E6230() int32 {
	// The first object of the server that is a game ball.
	if dword_5d4594_1565616 == 0 {
		dword_5d4594_1565616 = uint32(nox_xxx_getNameId_4E3AA0(internCStr("GameBall")))
	}
	for p := nox_server_getFirstObject_4DA790(); p != nil; p = nox_server_getNextObject_4DA7A0(p) {
		if uint32(AsObjectP(unsafe.Pointer(p)).TypeInd) == uint32(dword_5d4594_1565616) {
			return int32(uintptr(unsafe.Pointer(p)))
		}
	}
	return 0
}

// minimapMonster is the first monster of the objects of the server from p (as dword_5d4594_1599696),
// as its position (at 56), or 0.
func minimapMonster(p *nox_object_t) int32 {
	for {
		dword_5d4594_1599696 = uint32(uintptr(unsafe.Pointer(p)))
		if p == nil {
			return 0
		}
		if obj := AsObjectP(unsafe.Pointer(p)); obj.ObjClass&2 != 0 {
			return int32(uintptr(unsafe.Pointer(&obj.PosVec)))
		}
		p = nox_server_getNextObject_4DA7A0(p)
	}
}

func nox_xxx_minimapFirstMonster_50AAE0() int32 {
	return minimapMonster(nox_server_getFirstObject_4DA790())
}

func nox_xxx_minimapNextMonster_50AB10() int32 {
	return minimapMonster(nox_server_getNextObject_4DA7A0((*nox_object_t)(intPtr(int32(dword_5d4594_1599696)))))
}
