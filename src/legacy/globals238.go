package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1522968;
*/
import "C"

// Functions of the updates of the drawables of the death balls, of the sparks of the death balls
// (of one), of the clouds (of the large and the small puffs), and of the charms (of the sprites
// they spawn), ported to Go. They keep their C names and signatures, for the table of the updates
// of the drawables.

//export nox_xxx_updDrawDBall_4CDF80
func nox_xxx_updDrawDBall_4CDF80(a1, a2 C.int) C.int {
	// Spawns 3 sparks of the death balls at the drawable a2 (of the count of a pointer of the C
	// code, here of an int).
	updDrawAddRndSparks(a2, 3)
	return 1
}

//export sub_4CE0A0
func sub_4CE0A0(a1, a2 C.int) C.int {
	// Spawns a spark of the death balls at the drawable a2 (of the count of a pointer of the C
	// code, here of an int).
	updDrawAddRndSparks(a2, 1)
	return 1
}

//export nox_xxx_updDrawCloud_4CE1D0
func nox_xxx_updDrawCloud_4CE1D0(a1, a2 C.int) C.int {
	// Spawns a puff at 75 at most of the drawable a2, of the odd frames.
	if uint8(gameFrame())&1 != 0 {
		sub_4CE200(a1, a2, 1, 75)
	}
	return 1
}

//export sub_4CE360
func sub_4CE360(a1, a2 C.int) C.int {
	// Spawns a puff at 35 at most of the drawable a2, of the odd frames.
	if uint8(gameFrame())&1 != 0 {
		sub_4CE200(a1, a2, 1, 35)
	}
	return 1
}

//export sub_4CD400
func sub_4CD400(a1 *C.uint32_t, a2 C.int) C.int {
	// Spawns the orbs of the charms (of the type cached in dword_5d4594_1522968, when none is
	// cached, of 0) of the drawable a2 on the viewport a1: from the source to the target, then
	// back (of the type of the cache again), each of 1 chance of 2.
	v2 := C.dword_5d4594_1522968
	if C.dword_5d4594_1522968 == 0 {
		v2 = C.uint32_t(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("CharmOrb")))
		C.dword_5d4594_1522968 = v2
	}
	sub_4CD150(C.int(v2), a1, a2, 1)
	sub_4CD150(C.int(C.dword_5d4594_1522968), a1, a2, 0)
	return 1
}
