package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of the updates of the objects for the new players, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

//export sub_4DE410
func sub_4DE410(a1 C.int) {
	// Sets the bit of the player a1 of the objects (at 152), clears it (at 148) of the objects of
	// no class 0x20400000, and sets their fields of the player (at 560) to the changes of them (as
	// of sub_4E4C90, of the bits 0x10000 and up), and of their low 12 bits.
	v2 := uint32(1) << uint32(a1)
	off := 560 + 4*int(a1)
	for o := nox_server_getFirstObject_4DA790(); o != nil; o = nox_server_getNextObject_4DA7A0(o) {
		p := unsafe.Pointer(o)
		cls := ldU32(p, 8)
		stU32(p, 152, ldU32(p, 152)|v2)
		if cls&0x20400000 == 0 {
			stU32(p, 148, ldU32(p, 148)&^v2)
		}
		stU32(p, off, ldU32(p, off)&0xFFF)
		if ldU32(p, 8)&0x20400000 != 0 {
			v6 := uint32(0x10000)
			for v7 := uint(1); v7 < 0x10000; v7 *= 2 {
				if sub_4E4C90(o, v7) != 0 {
					stU32(p, off, ldU32(p, off)|v6)
				}
				v6 *= 2
			}
		}
	}
}
