package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that set the targets of spells and the traps of the GUI of the client, and count the
// teams, ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_guiSpellTargetClickSet_45D9D0
func nox_xxx_guiSpellTargetClickSet_45D9D0(a1 C.int) C.int {
	// Sets the spell a1 to target (at 1047916), unless there is one.
	if memmap.Uint32(0x5D4594, 1047916) != 0 {
		return 0
	}
	*memmap.PtrUint32(0x5D4594, 1047916) = uint32(a1)
	*memmap.PtrUint8(0x5D4594, 1047920) = 0
	nox_xxx_setKeybTimeout_4160D0(5)
	*memmap.PtrUint32(0x5D4594, 1047928) = 0
	*memmap.PtrUint32(0x5D4594, 1047924) = 0
	return 1
}

//export nox_client_trapSetSelect_4604B0
func nox_client_trapSetSelect_4604B0(a1 C.int) C.int {
	// Selects the trap a1 (of 3, of 40 bytes, at 1047940).
	if a1 < 0 || a1 >= 3 {
		return a1
	}
	*memmap.PtrUint8(0x5D4594, 1048140) = uint8(a1)
	*memmap.PtrUint32(0x5D4594, 1048144) = uint32(uintptr(memmap.PtrOff(0x5D4594, uintptr(1047940+40*a1))))
	return 5 * a1
}

//export sub_417DE0
func sub_417DE0() C.char {
	// The count of the teams of a value at 60.
	var n C.char
	for t := nox_server_teamFirst_418B10(); t != nil; t = nox_server_teamNext_418B60(t) {
		if ldU32(unsafe.Pointer(t), 60) != 0 {
			n++
		}
	}
	return n
}
