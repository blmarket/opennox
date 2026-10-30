package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of the removes of the active teams, the allocations of the hits, and the shields of the
// players, ported to Go. They keep their C names and signatures, for the C code that calls them.

//export sub_417CF0
func sub_417CF0() C.int { return C.int(nox_server_teamsZzz_419030(0)) }

//export nox_xxx_j_allocHitArray_511840
func nox_xxx_j_allocHitArray_511840() { nox_xxx_allocHitArray_5486D0() }

//export sub_980523
func sub_980523(unit *nox_object_t) {
	// Sets the shield (at 2500 of the player at 276 of the data of the unit) to the equipped
	// shields (of the class 0x2000000 and the flag 0x100) of the items of the unit.
	if unit == nil {
		return
	}
	u := unsafe.Pointer(unit)
	for it := ldPtr(u, 504); it != nil; it = ldPtr(it, 496) {
		if ldU32(it, 8)&0x2000000 != 0 && ldU32(it, 16)&0x100 != 0 {
			if nox_xxx_unitArmorInventoryEquipFlags_415C70((*nox_object_t)(it))&0x3000000 != 0 {
				stU32(ldPtr(ldPtr(u, 748), 276), 2500, uint32(uintptr(it)))
			}
		}
	}
}
