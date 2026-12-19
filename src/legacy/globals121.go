package legacy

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
	(*[37]uint32)(p)[35] = 0
	(*[37]uint32)(p)[36] = 0
	for it := nox_common_playerInfoGetFirst_416EA0(); it != nil; it = nox_common_playerInfoGetNext_416EE0(it) {
		u := unsafe.Pointer(AsPlayerP(unsafe.Pointer(it)).PlayerUnit)
		// (Of the shifts of x86, of the low 5 bits.)
		bit := uint32(1) << (AsPlayerP(unsafe.Pointer(it)).PlayerInd & 31)
		if u != nil && nox_xxx_unitIsHostileMimic_4E7F90((*nox_object_t)(u), a1p) == 1 {
			(*[37]uint32)(p)[35] = (*[37]uint32)(p)[35] | bit
			(*[37]uint32)(p)[36] = (*[37]uint32)(p)[36] | bit
		}
	}
	return nil
}
