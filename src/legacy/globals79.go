package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_1599708;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that free the spawns of monsters (but of zombies), mark enemies, and free the trade
// sessions of players, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_50E1E0
func sub_50E1E0(object C.int) {
	if object != 0 && nox_xxx_unitIsZombie_534A40(object) == 0 {
		sub_50E140(object)
	}
}

//export sub_50CAC0
func sub_50CAC0(a1, a2 C.int) {
	// Marks (at 1599708) whether a2 is an enemy to a1.
	if C.dword_5d4594_1599708 != 1 && nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(intPtr(a2)), (*nox_object_t)(intPtr(a1))) != 0 {
		C.dword_5d4594_1599708 = 1
	}
}

//export sub_510E20
func sub_510E20(a1 C.int) {
	// Frees the trade session (if any, of the 32 at 2386364) of the player a1, and clears it.
	off := uintptr(2386364 + 4*int(a1))
	if p := *(*unsafe.Pointer)(memmap.PtrOff(0x5D4594, off)); p != nil {
		sub_510000((*C.nox_trade_session_t)(p))
	}
	*memmap.PtrUint32(0x5D4594, off) = 0
}
