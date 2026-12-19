package legacy

import "C"
import "unsafe"

// Functions of the checks of the spells of units (of their enables, the classes of players, and
// the limits of the summons of the players of their owners), ported to Go. They keep their C names
// and signatures, for the C code that calls them.

//export sub_4FD0E0
func sub_4FD0E0(a1p *nox_object_t, a2 C.int) C.int {
	// Checks the spell a2 of the unit a1: 10 when not enabled, of the class of the player (at 2251
	// of its info) for the players, and else 0, but 10 for the summons past the limit of the player
	// of its owners. (The C code gets the flags of the spell first, of no use.)
	owner := nox_xxx_findParentChainPlayer_4EC580(a1p)
	if !bool(nox_xxx_spellIsEnabled_424B70(int(a2))) {
		return 10
	}
	p := unsafe.Pointer(a1p)
	if uint8(AsObjectP(p).ObjClass)&4 != 0 {
		return nox_xxx_playerCheckSpellClass_57AEA0(C.int(uint8(AsPlayerP(unsafe.Pointer(asPlayerUpdate(AsObjectP(p).UpdateData).Player)).PlayerClass())), a2)
	}
	if sub_57AEE0(int(a2), owner) != 0 {
		return 0
	}
	return 10
}
