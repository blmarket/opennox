package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_1556136;
extern void* nox_alloc_tradeItems_2386496;
*/
import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions of the units of players (to count them, and open the doors of the quest), and of the
// items of shops, ported to Go. They keep their C names and signatures, for the C code that calls
// them.

//export nox_xxx_player_4E3CE0
func nox_xxx_player_4E3CE0() C.int {
	// The count of the units of players (of 1 at 4792), but the observer of a server of no
	// rendering.
	var n C.int
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		pi := unitPlayerInfo(unsafe.Pointer(u))
		if (!bool(nox_common_gameFlags_check_40A5C0(1)) || !noxflags.HasEngine(noxflags.EngineNoRendering) ||
			AsPlayerP(pi).PlayerInd != 31) && AsPlayerP(pi).Field4792 == 1 {
			n++
		}
	}
	return n
}

//export sub_4D71F0
func sub_4D71F0() C.uint {
	// Opens the doors of the quest, 9000 frames since dword_5d4594_1556136, for a unit of a player
	// (of a value at 308) of 2 players or more.
	since := uint32(C.dword_5d4594_1556136)
	if since == 0 || gameFrame()-since < 0x2328 {
		return C.uint(since)
	}
	u := nox_xxx_getFirstPlayerUnit_4DA7C0()
	if u == nil {
		return 0
	}
	found := false
	for ; u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		if asPlayerUpdate(AsObjectP(unsafe.Pointer(u)).UpdateData).Field77 != nil {
			found = true
		}
	}
	if !found {
		return 0
	}
	n := nox_xxx_player_4E3CE0()
	if uint32(n) <= 1 {
		return C.uint(n)
	}
	sub_4D71E0(0)
	if res := sub_4D72C0(); res != 0 {
		return C.uint(res)
	}
	sub_4D72B0(1)
	return C.uint(sub_4D7280(255, C.char(sub_4D72C0())))
}

//export sub_50E7A0
func sub_50E7A0(a1 *C.nox_trade_session_t, a2 C.int) C.int {
	// Removes the item a2 from the shop, reporting it to its player, and frees it.
	v := a1.shop_items
	for v != nil && C.int(uintptr(unsafe.Pointer(v.item))) != a2 {
		v = v.next
	}
	if v == nil {
		return 0
	}
	if v.next != nil {
		v.next.prev = v.prev
	}
	if v.prev != nil {
		v.prev.next = v.next
	}
	if v == a1.shop_items {
		a1.shop_items = v.next
	}
	pl := a1.player1
	if AsObjectP(intPtr(C.int(pl))).ObjClass&4 == 0 {
		pl = a1.player2
	}
	sub_50E820(C.int(pl), C.int(uintptr(unsafe.Pointer(v.item))))
	alloc.AsClass(C.nox_alloc_tradeItems_2386496).FreeObjectFirst(unsafe.Pointer(v))
	return 1
}
