package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the exits of shops (of the sessions of their players, their end messages, and the
// sessions kept for the flag 4096, or freed), ported to Go. They keep their C names and signatures,
// for the C code that calls them.

//export nox_xxx_shopExit_50F4C0
func nox_xxx_shopExit_50F4C0(a1 *C.nox_trade_session_t) {
	// Ends the trade a1: of the sessions of its players, the unfreeze and the end message of the
	// first of them of a player (or the second), and the session kept for its player (at 2386364)
	// for the flag 4096 of the game, or freed.
	sub_50F490(a1, C.int(a1.player1))
	sub_50F490(a1, C.int(a1.player2))
	if uint8(AsObjectP(intPtr(C.int(a1.player1))).ObjClass)&4 != 0 {
		nox_xxx_unitUnFreeze_4E7A60((*nox_object_t)(intPtr(C.int(a1.player1))), 0)
	} else {
		nox_xxx_unitUnFreeze_4E7A60((*nox_object_t)(intPtr(C.int(a1.player2))), 0)
	}
	var pl C.int
	if uint8(AsObjectP(intPtr(C.int(a1.player1))).ObjClass)&4 != 0 {
		nox_xxx_sendEndTradeMsg_50F560(C.int(a1.player1))
		pl = C.int(a1.player1)
	} else {
		nox_xxx_sendEndTradeMsg_50F560(C.int(a1.player2))
		pl = C.int(a1.player2)
	}
	if nox_common_gameFlags_check_40A5C0(4096) {
		ind := AsPlayerP(unsafe.Pointer(asPlayerUpdate(AsObjectP(intPtr(pl)).UpdateData).Player)).PlayerInd
		*memmap.PtrUint32(0x5D4594, 2386364+4*uintptr(ind)) = uint32(uintptr(unsafe.Pointer(a1)))
	} else {
		sub_510000(a1)
	}
}
