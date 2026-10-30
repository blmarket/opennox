package legacy

/*
#include "defs.h"
#include <stdlib.h>
#include <string.h>
*/
import "C"
import "unsafe"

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
	if gameFrame()%ldU32(intPtr(a1), 108) != 0 {
		return
	}
	p := unsafe.Pointer(a2)
	if ldU32(p, 8)&0x1000 == 0 {
		return
	}
	d := ldPtr(p, 736)
	cur, max := ldU8(d, 108), ldU8(d, 109)
	stU8(d, 108, cur+1)
	if cur+1 > max {
		stU8(d, 108, max)
	}
	v := ldU8(d, 108)
	if cur == v {
		return
	}
	if h := ldPtr(p, 492); h != nil && ldU8(h, 8)&4 != 0 {
		ind := ldU8(ldPtr(ldPtr(h, 748), 276), 2064)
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
	pl := ldPtr(unsafe.Pointer(a2), 8)
	if ldU8(pl, 8)&4 != 0 {
		pl = ldPtr(unsafe.Pointer(a2), 12)
	}
	shop := ldPtr(pl, 692)
	i := int(nox_xxx_getSomeShopData_5103A0(a2, a1))
	if i == -1 {
		return
	}
	c := ldU8(shop, 28*i+8) - 1
	stU8(shop, 28*i+8, c)
	if c != 0 {
		return
	}
	for j := i; j < int(ldU8(shop, 0))-1; j++ {
		C.memcpy(unsafe.Add(shop, 4+28*j), unsafe.Add(shop, 4+28*(j+1)), 28)
	}
	stU8(shop, 0, ldU8(shop, 0)-1)
}

//export nox_xxx_journalEntryAdd_427490
func nox_xxx_journalEntryAdd_427490(a1p *nox_playerInfo, a2 *C.char, a3 C.short) *C.nox_playerInfo_journal {
	// Adds the entry a2 (of up to 63 bytes, of the flags a3) first in the journal (at 3644) of the
	// player a1. Its result is the entry, or nil.
	q := (*C.nox_playerInfo_journal)(C.calloc(1, C.sizeof_nox_playerInfo_journal))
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
