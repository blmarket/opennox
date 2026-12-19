package legacy

/*
#include <string.h>
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that copy names of the client, find names of abilities and of fields (in tables of
// names, ending in none), and delete the objects of a player, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

// copyName copies the name a1 (with its end) to off, if any.
func copyName(off uintptr, a1 *C.char) C.int {
	if a1 == nil {
		return 0
	}
	n := C.strlen(a1) + 1
	copy(memmap.Slice(0x5D4594, off)[:n], unsafe.Slice((*byte)(unsafe.Pointer(a1)), n))
	return 1
}

//export sub_4A7A80
func sub_4A7A80(a1 *C.char) C.int {
	return copyName(1308644, a1)
}

//export sub_4A7AC0
func sub_4A7AC0(a1 *C.char) C.int {
	return copyName(1308172, a1)
}

//export sub_4A7B00
func sub_4A7B00(a1 *C.char) C.int {
	return copyName(1308352, a1)
}

//export nox_xxx_abilityNameToN_424D80
func nox_xxx_abilityNameToN_424D80(a1 *C.char) C.int {
	// The index of the ability a1 (of the table at 69736, ending in none), or 0.
	for i := 0; ; i++ {
		name := (*C.char)(*memmap.PtrPtr(0x587000, uintptr(69736+4*i)))
		if name == nil {
			return 0
		}
		if C.strcmp(name, a1) == 0 {
			return C.int(i)
		}
	}
}

//export sub_4240F0
func sub_4240F0(a1 C.int, a2 *C.char, a3 C.int) C.int {
	// Sets the field a2 (of the table of names and offsets at 64704, ending in none) of a1 to a3.
	for i := 0; ; i++ {
		name := (*C.char)(*memmap.PtrPtr(0x587000, uintptr(64704+8*i)))
		if name == nil {
			return 0
		}
		if C.strcmp(a2, name) == 0 {
			offset := int(memmap.Uint32(0x587000, uintptr(64708+8*i)))
			binary.LittleEndian.PutUint32(unsafe.Slice((*byte)(intPtr(a1)), offset+4)[offset:], uint32(a3))
			return 1
		}
	}
}

//export sub_4F7950
func sub_4F7950(a1p *nox_object_t) {
	ud := (*server.PlayerUpdateData)(asObjectS(a1p).UpdateData)
	for i, wp := range ud.Waypoints[:] {
		if wp != nil {
			nox_xxx_delayedDeleteObject_4E5CC0(asObjectC(wp))
		}
		ud.Waypoints[i] = nil
	}
	ud.WaypointIndex = 0
	ud.WaypointCount = 0
}
