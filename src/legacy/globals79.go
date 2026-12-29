package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that free the spawns of monsters (but of zombies), mark enemies, and free the trade
// sessions of players, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func sub_50E1E0(object int32) {
	if object != 0 && nox_xxx_unitIsZombie_534A40(object) == 0 {
		sub_50E140(object)
	}
}

func sub_50CAC0(a1, a2 int32) {
	// Marks (at 1599708) whether a2 is an enemy to a1.
	if dword_5d4594_1599708 != 1 && nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(intPtr(a2)), (*nox_object_t)(intPtr(a1))) != 0 {
		dword_5d4594_1599708 = 1
	}
}

func sub_510E20(a1 int32) {
	// Frees the trade session (if any, of the 32 at 2386364) of the player a1, and clears it.
	off := uintptr(2386364 + 4*int(a1))
	if p := *(*unsafe.Pointer)(memmap.PtrOff(0x5D4594, off)); p != nil {
		sub_510000((*server.TradeSession)(p))
	}
	*memmap.PtrUint32(0x5D4594, off) = 0
}
