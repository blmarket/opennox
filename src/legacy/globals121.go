package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of the notifies of the creates of units (of the bits of the players they are not
// hostile to, of mimics), ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export nox_xxx_unitPostCreateNotify_4E7F10
func nox_xxx_unitPostCreateNotify_4E7F10(a1p *nox_object_t) *C.char {
	// Sets the bits (at 140 and 144) of the players (of their indices at 2064) of the units (at
	// 2056) that the unit a1 is not hostile to. Its result is of the end of the list.
	p := unsafe.Pointer(a1p)
	stU32(p, 140, 0)
	stU32(p, 144, 0)
	for it := nox_common_playerInfoGetFirst_416EA0(); it != nil; it = nox_common_playerInfoGetNext_416EE0(it) {
		u := ldPtr(unsafe.Pointer(it), 2056)
		// (Of the shifts of x86, of the low 5 bits.)
		bit := uint32(1) << (ldU8(unsafe.Pointer(it), 2064) & 31)
		if u != nil && nox_xxx_unitIsHostileMimic_4E7F90((*nox_object_t)(u), a1p) == 1 {
			stU32(p, 140, ldU32(p, 140)|bit)
			stU32(p, 144, ldU32(p, 144)|bit)
		}
	}
	return nil
}
