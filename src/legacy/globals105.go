package legacy

/*
#include "defs.h"
*/
import "C"

// Functions of the flags of the weapons and armor of respawns (of the types allowed), ported to
// Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_getRespawnWeaponFlags_4EF580
func nox_xxx_getRespawnWeaponFlags_4EF580() C.char {
	// The flags of the types allowed of the armor and weapons of the bits (of their tables), in
	// their order.
	var res uint8
	for i, it := range []struct {
		weapon bool
		bit    int
	}{{false, 0x400}, {false, 4}, {false, 1}, {true, 0x8000}, {false, 0x4000}, {true, 0x100}, {true, 0x200}, {false, 0x1000000}} {
		var ind int
		if it.weapon {
			ind = sub_415840(it.bit)
		} else {
			ind = sub_415CD0(it.bit)
		}
		if nox_xxx_getUnitDefDd10_4E3BA0(ind) != 0 {
			res |= 1 << i
		}
	}
	return C.char(res)
}
