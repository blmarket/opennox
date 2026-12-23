package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of the replenishes of the charges of items, the removes of the items of shops, and the
// adds of the entries of journals, ported to Go. They keep their C names and signatures, for the C
// code that calls them.

//export nox_xxx_attribContinualReplen_4E02C0
func nox_xxx_attribContinualReplen_4E02C0(a1 C.int, a2 *C.uint32_t) {
	// Adds a charge (at 108 of its data at 736, up to the one at 109) to the item a2 (of the class
	// 0x1000), every period of the modifier a1 (at 108), and reports it to the player of its
	// holder (at 492).
	if a2 == nil {
		return
	}
	if gameFrame()%uint32((*server.ModifierEff)(intPtr(a1)).Update100.Val) != 0 {
		return
	}
	p := unsafe.Pointer(a2)
	if uint32(AsObjectP(p).ObjClass)&0x1000 == 0 {
		return
	}
	d := AsObjectP(p).UseData.Ptr
	cur, max := (*mapWeaponUse)(d).Current, (*mapWeaponUse)(d).Limit
	(*mapWeaponUse)(d).Current = cur + 1
	if cur+1 > max {
		(*mapWeaponUse)(d).Current = max
	}
	v := (*mapWeaponUse)(d).Current
	if cur == v {
		return
	}
	if h := unsafe.Pointer(AsObjectP(p).InvHolder); h != nil && uint8(AsObjectP(h).ObjClass)&4 != 0 {
		ind := asPlayerUpdate(AsObjectP(h).UpdateData).Player.PlayerInd
		nox_xxx_netReportCharges_4D82B0(C.int(ind), (*nox_object_t)(p), C.char(v), C.char(max))
	}
}

//export sub_510320
func sub_510320(a1 C.int, a2 *C.nox_trade_session_t) {
	// Removes one of the item a1 from the shop (at 692) of the trader of the trade a2 (of its count
	// at 4 of the entries of 28 bytes at 4), and the entry of none left (of the count at 0).
	if a1 == 0 || a2 == nil {
		return
	}
	pl := intPtr(C.int(a2.player1))
	if uint8(AsObjectP(pl).ObjClass)&4 != 0 {
		pl = intPtr(C.int(a2.player2))
	}
	shop := AsObjectP(pl).InitData
	i := int(nox_xxx_getSomeShopData_5103A0(a2, a1))
	if i == -1 {
		return
	}
	sk := (*struct {
		Count uint8
		_     [3]byte
		Items [256]struct {
			_     uint32
			Count byte
			_     [23]byte
		}
	})(shop)
	sk.Items[i].Count--
	if sk.Items[i].Count != 0 {
		return
	}
	n := int(sk.Count)
	copy(sk.Items[i:n-1], sk.Items[i+1:n])
	sk.Count--
}

//export nox_xxx_journalEntryAdd_427490
func nox_xxx_journalEntryAdd_427490(a1p *nox_playerInfo, a2 *C.char, a3 C.short) *C.nox_playerInfo_journal {
	// Adds the entry a2 (of up to 63 bytes, of the flags a3) first in the journal (at 3644) of the
	// player a1. Its result is the entry, or nil.
	q := nativeAlloc[C.nox_playerInfo_journal]()
	if q == nil {
		return nil
	}
	C.strncpy(&q.entry[0], a2, 63)
	q.entry[63] = 0
	q.field_3 = C.uint16_t(a3)
	q.prev = nil
	q.next = a1p.field_3644
	if next := a1p.field_3644; next != nil {
		next.prev = q
	}
	a1p.field_3644 = q
	return q
}
