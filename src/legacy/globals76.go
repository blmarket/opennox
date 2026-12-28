package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that set the types of scorches (of a table of names), remove the protections of keys,
// and set the statuses of animations, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

func nox_xxx_scorchInit_537BD0() int32 {
	// Sets the types of the 3 scorches (of names and types, of 8 bytes, at 276824).
	var id int
	for off := uintptr(276824); off < 276848; off += 8 {
		id = nox_xxx_getNameId_4E3AA0((*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, off))))
		*memmap.PtrUint32(0x587000, off+4) = uint32(id)
	}
	*memmap.PtrUint32(0x5D4594, 2488636) = 1
	return int32(id)
}

func sub_56F4F0(a1 *int32) int32 {
	// Removes the protection of the key *a1, and clears it, if any.
	res := sub_56F510(*a1)
	if res != 0 {
		*a1 = 0
	}
	return res
}

func nox_xxx_createFnAnim_54CA50(a1 int32) {
	nox_xxx_unitSetXStatus_4E4800((*nox_object_t)(intPtr(a1)), 2)
}
