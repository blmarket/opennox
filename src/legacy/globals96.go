package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions that set the tiles of the corners of the grids of the map generator (by their sides),
// and use objects by their functions of uses, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_51D9C0
func sub_51D9C0(a1, a2, a3, a4, a5 C.int) C.int {
	// Sets the tile a5 of the corner of the cell (a1, a2) of the grid (inside its borders), of the
	// sides a3 and a4 (by 46): the edge of the cell, or the tile of the cell left or up of it.
	if a1-1 <= 0 || a1 >= 127 || a2-1 <= 0 || a2 >= 127 {
		return 0
	}
	far := 46-a3 <= a4
	switch {
	case a3 <= a4 && far:
		return sub_51DA70(a1, a2, a5, 2, 0)
	case a3 <= a4:
		return sub_51DA70(a1-1, a2, a5, 1, 0)
	case far:
		return sub_51DA70(a1, a2, a5, 1, 0)
	default:
		return sub_51DA70(a1, a2-1, a5, 2, 0)
	}
}

//export nox_xxx_useByNetCode_53F8E0
func nox_xxx_useByNetCode_53F8E0(a1, a2 C.int) C.int {
	// Uses the object a2 by a1, by its function of uses (at 732), unless of the checks of a1: 1 of
	// none.
	if a2 == 0 {
		return 1
	}
	fn := (*[184]unsafe.Pointer)(intPtr(a2))[183]
	if fn == nil {
		return 1
	}
	res := sub_419E60((*nox_object_t)(intPtr(a1)))
	if res != 1 {
		res = ccall.CallIntInt2(fn, int(a1), int(a2))
	}
	return C.int(res)
}
