package legacy

/*
#include "defs.h"
static char* nox_go_str_undeadkiller_531420() { return "UndeadKiller"; }
*/
import "C"
import "unsafe"

// Functions that delete the undead killers of a spell, and reset the quests and the marks of a
// player for the others, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export nox_xxx_spellTurnUndeadDelete_531420
func nox_xxx_spellTurnUndeadDelete_531420(a1 C.int) C.int {
	// Deletes the undead killers of the spell a1 (at the data at 700).
	id := typeID(2487928, C.nox_go_str_undeadkiller_531420())
	for o := nox_server_getFirstObject_4DA790(); o != nil; o = nox_server_getNextObject_4DA7A0(o) {
		p := unsafe.Pointer(o)
		if uint32(ldU16(p, 4)) == id && ldU32(ldPtr(p, 700), 0) == uint32(a1) {
			nox_xxx_delayedDeleteObject_4E5CC0(o)
		}
	}
	return 0
}

//export sub_4D79C0
func sub_4D79C0(a1p *nox_object_t) C.int {
	// Resets the quest of the player of the unit, and its marks (at 324, 452, 484 and 516 of the
	// data) of the units of the players.
	ind := int(ldU8(unitPlayerInfo(unsafe.Pointer(a1p)), 2064))
	sub_4D9D20(255, a1p)
	sub_4D6000(a1p)
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		ud := ldPtr(unsafe.Pointer(u), 748)
		stU8(ud, 452+ind, 0)
		stU32(ud, 324+4*ind, 0)
		stU8(ud, 484+ind, 0)
		stU8(ud, 516+ind, 0)
	}
	return 0
}
