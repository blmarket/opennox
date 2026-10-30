package legacy

/*
#include "defs.h"
static char* nox_go_str_material7_4133D0() { return "Material7"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the checks of the materials of items (of the modifier Material7, found once), ported
// to Go. They keep their C names and signatures, for the C code that calls them.

//export sub_4133D0
func sub_4133D0(a1p *nox_object_t) C.int {
	// Whether the item a1 (of the classes 0x13001000) is of the material Material7 (of the modifier
	// at 4 of its init data at 692; its desc found once).
	p := unsafe.Pointer(a1p)
	desc := memmap.Uint32(0x5D4594, 251620)
	data := ldPtr(p, 692)
	if desc == 0 {
		desc = uint32(uintptr(nox_xxx_modifGetDescById_413330(nox_xxx_modifGetIdByName_413290(C.nox_go_str_material7_4133D0()))))
		*memmap.PtrUint32(0x5D4594, 251620) = desc
	}
	return C.int(bool2int(ldU32(p, 8)&0x13001000 != 0 && ldU32(data, 4) == desc))
}
