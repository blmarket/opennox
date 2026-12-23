package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of votes (of players), ported to Go. They keep their C names and signatures, for the
// C code that calls them.

//export sub_506C90
func sub_506C90(a1, a2 C.int, a3 *C.wchar2_t) {
	// Takes the vote a1 of the player unit a2.
	if a2 == 0 || AsObjectP(intPtr(a2)).ObjClass&4 == 0 {
		return
	}
	switch a1 {
	case 0, 1:
		sub_506D00(a2, a3)
	case 2:
		sub_506DE0(a2)
	case 3:
		sub_506E50(a2, a3)
	}
}

//export sub_507000
func sub_507000(a1 *C.nox_vote_t) C.int {
	// Whether the vote passes: of the votes needed, or of all the players (of its team, for 1)
	// but one, and of 2 at least.
	if a1.count >= a1.needed {
		return 1
	}
	n := uint32(0)
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		if a1.field_20 != 1 || nox_xxx_servCompareTeams_419150(C.int(a1.team), C.int(uintptr(unsafe.Pointer(&AsObjectP(unsafe.Pointer(u)).TeamVal)))) != 0 {
			n++
		}
	}
	return C.int(bool2int(uint32(a1.count) >= n-1 && a1.count >= 2))
}
