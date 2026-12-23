package legacy

/*
#include <stdlib.h>
static char* nox_go_str_glyph_41B3E0() { return "Glyph"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that get the values of the guides of players, check the glyphs, free lists, find the
// values of keys (in tables), and init frogs, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_4FB000
func sub_4FB000(a1, a2 C.int) C.int {
	// The value (at 4248) of the guide of the creature a2 of the player a1.
	if a1 == 0 || a2 == 0 || uint8(AsObjectP(intPtr(a1)).ObjClass)&4 == 0 || uint8(AsObjectP(intPtr(a2)).ObjClass)&2 == 0 {
		return 0
	}
	ud := AsObjectP(intPtr(a1)).UpdateData
	g := nox_xxx_guide_427010(nox_xxx_getUnitName_4E39D0((*nox_object_t)(intPtr(a2))))
	if g == 0 {
		return 0
	}
	return C.int(asPlayerUpdate(ud).Player.BeastScrollLvl[g])
}

//export sub_41B3E0
func sub_41B3E0(a1 C.int) C.int {
	// Whether the object a1 is not a glyph, and not of the flag 0x40.
	id := typeID(527724, C.nox_go_str_glyph_41B3E0())
	obj := AsObjectP(intPtr(a1))
	if obj.ObjClass&0x40 == 0x40 {
		return 0
	}
	return C.int(bool2int(uint32(obj.TypeInd) != id))
}

// listFree removes the items of the list, and frees them; it is the first item.
func listFree(list unsafe.Pointer) unsafe.Pointer {
	first := listNext(list)
	for it := first; it != nil; {
		next := listNext(it)
		nox_common_list_remove_425920(it)
		C.free(it)
		it = next
	}
	return first
}

//export sub_4D11D0
func sub_4D11D0() {
	listFree(memmap.PtrOff(0x5D4594, 1548492))
}

//export sub_57ADF0
func sub_57ADF0(a1 *C.int) *C.int {
	return (*C.int)(listFree(unsafe.Pointer(a1)))
}

// keyValue is the value (at 0) of the key a1 (at 8) of the table (of 12 bytes, ending in none) at
// off, or 0.
func keyValue(off uintptr, a1 C.int) C.int {
	if memmap.Uint32(0x587000, off) == 0 {
		return 0
	}
	for ; ; off += 12 {
		if memmap.Uint32(0x587000, off+8) == uint32(a1) {
			return C.int(memmap.Uint32(0x587000, off))
		}
		if memmap.Uint32(0x587000, off+12) == 0 {
			return 0
		}
	}
}

//export sub_4159F0
func sub_4159F0(a1 C.int) C.int {
	return keyValue(33392, a1)
}

//export sub_415E80
func sub_415E80(a1 C.int) C.int {
	return keyValue(35496, a1)
}

type frogUpdate75 struct {
	Field0 uint8
	Field1 uint8
	Field2 uint8
}

//export nox_xxx_initFrog_4F03B0
func nox_xxx_initFrog_4F03B0(a1 C.int) C.int {
	// Inits the frog a1: of a random value of 55 to 60, and a random direction.
	p := intPtr(a1)
	ud := (*frogUpdate75)(AsObjectP(p).UpdateData)
	ud.Field0 = uint8(nox_common_randomInt_415FA0(55, 60))
	ud.Field1 = 1
	ud.Field2 = 0
	res := nox_common_randomInt_415FA0(0, 255)
	AsObjectP(p).Direction2 = server.Dir16(uint16(res))
	return C.int(res)
}
