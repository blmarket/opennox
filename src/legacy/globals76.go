package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that set the types of scorches (of a table of names), remove the protections of keys,
// and set the statuses of animations, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

//export nox_xxx_scorchInit_537BD0
func nox_xxx_scorchInit_537BD0() C.int {
	// Sets the types of the 3 scorches (of names and types, of 8 bytes, at 276824).
	var id int
	for off := uintptr(276824); off < 276848; off += 8 {
		id = nox_xxx_getNameId_4E3AA0((*C.char)(ldPtr(memmap.PtrOff(0x587000, off), 0)))
		*memmap.PtrUint32(0x587000, off+4) = uint32(id)
	}
	*memmap.PtrUint32(0x5D4594, 2488636) = 1
	return C.int(id)
}

//export sub_56F4F0
func sub_56F4F0(a1 *C.int) C.int {
	// Removes the protection of the key *a1, and clears it, if any.
	res := sub_56F510(*a1)
	if res != 0 {
		*a1 = 0
	}
	return res
}

//export nox_xxx_createFnAnim_54CA50
func nox_xxx_createFnAnim_54CA50(a1 C.int) {
	nox_xxx_unitSetXStatus_4E4800((*nox_object_t)(intPtr(a1)), 2)
}
