package legacy

/*
#include <string.h>
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that clear lists, check the names of facades, and find the volumes of distances, ported
// to Go. They keep their C names and signatures, for the C code that calls them.

//export sub_452010
func sub_452010() C.int {
	// Clears the 60 lists (of 12 bytes) at 839892, and counts it (at 1045444).
	for i := 0; i < 60; i++ {
		nox_common_list_clear_425760(&soundRanks()[i/10][i%10])
	}
	*memmap.PtrUint32(0x5D4594, 1045444)++
	return C.int(memmap.Uint32(0x5D4594, 1045444))
}

//export nox_xxx_checkFacade_4117E0
func nox_xxx_checkFacade_4117E0(tile *C.nox_tileDef_t) C.int {
	// Whether the name of the tile is of the names of facades (ending in none, at 26488).
	for off := uintptr(26488); ; off += 4 {
		name := (*C.char)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, off)))
		if name == nil {
			return 0
		}
		if C.strcmp(name, &tile.name[0]) == 0 {
			return 1
		}
	}
}

//export sub_4C4EC0
func sub_4C4EC0(a1 *C.uint32_t, a2 C.int) C.char {
	// The volume (of 128 at most, or -1 for the buff 21 of the drawable of the player) of the
	// distance of the point a2 (at 12) to the center of the rectangle a1 (at 16, of sizes at 32).
	if dr := (*C.nox_drawable)(*(*unsafe.Pointer)(memmap.PtrOff(0x852978, 8))); dr != nil && bool(nox_client_drawable_testBuff_4356C0(dr, 21)) {
		return -1
	}
	vp := (*C.nox_draw_viewport_t)(unsafe.Pointer(a1))
	dr := AsDrawableP(intPtr(a2))
	v3 := int32(uint32(dr.PosVec.X) - uint32(vp.width)/2 - uint32(vp.field_4))
	v4 := int32(uint32(dr.PosVec.Y) - uint32(vp.height)/2 - uint32(vp.field_5))
	v5 := int32(128 - uint32((v3*v3+v4*v4)<<7)/memmap.Uint32(0x587000, 185464))
	if v5 < 0 {
		return 0
	}
	if v5 > 128 {
		return -128
	}
	return C.char(v5)
}
