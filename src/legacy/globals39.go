package legacy

/*
static char* nox_go_str_glyph_4EF6F0() { return "Glyph"; }
static char* nox_go_str_crown_4E7BE0() { return "Crown"; }
static char* nox_go_str_gameball_4E7C30() { return "GameBall"; }
static char* nox_go_str_pixie_4E5B80() { return "Pixie"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the kinds of objects (units, crowns, game balls, pixies, glyphs), ported to Go.
// They keep their C names and signatures, for the C code that calls them.

// typeID is the id of the type of the name, cached at off (of 0x5D4594).
func typeID(off uintptr, name *C.char) uint32 {
	p := memmap.PtrUint32(0x5D4594, off)
	if *p == 0 {
		*p = uint32(nox_xxx_getNameId_4E3AA0(name))
	}
	return *p
}

//export sub_4E79B0
func sub_4E79B0(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1567712) = uint32(a1)
	return a1
}

//export nox_xxx_isUnit_4E5B50
func nox_xxx_isUnit_4E5B50(a1p *nox_object_t) C.int {
	p := unsafe.Pointer(a1p)
	if bool(nox_common_gameFlags_check_40A5C0(0x2000)) || (*[9]uint8)(p)[8]&2 == 0 || (*[4]uint32)(p)[3]&0x100 == 0 {
		return 0
	}
	return 1
}

//export sub_4EF6F0
func sub_4EF6F0(a1 C.int) C.int {
	// The count of the glyphs of the inventory of the unit.
	id := typeID(1568268, C.nox_go_str_glyph_4EF6F0())
	var n C.int
	for i := nox_xxx_inventoryGetFirst_4E7980(a1); i != 0; i = nox_xxx_inventoryGetNext_4E7990(i) {
		if uint32((*[3]uint16)(intPtr(i))[2]) == id {
			n++
		}
	}
	return n
}

// hasChild is whether the object has a child (at 516, of 512) of the type id.
func hasChild(a1 C.int, id uint32) C.int {
	for p := unsafe.Pointer(AsObjectP(intPtr(a1)).Field129); p != nil; p = (*[129]unsafe.Pointer)(p)[128] {
		if uint32((*[3]uint16)(p)[2]) == id {
			return 1
		}
	}
	return 0
}

//export nox_xxx_unitIsCrown_4E7BE0
func nox_xxx_unitIsCrown_4E7BE0(a1 C.int) C.int {
	return hasChild(a1, typeID(1567716, C.nox_go_str_crown_4E7BE0()))
}

//export nox_xxx_unitIsGameball_4E7C30
func nox_xxx_unitIsGameball_4E7C30(a1 C.int) C.int {
	return hasChild(a1, typeID(1567720, C.nox_go_str_gameball_4E7C30()))
}

//export sub_4E5B80
func sub_4E5B80(a1p *nox_object_t) C.int {
	// Whether the object is a pixie of a player (for 2048).
	id := typeID(1565592, C.nox_go_str_pixie_4E5B80())
	p := unsafe.Pointer(a1p)
	if p == nil || (*[9]uint8)(p)[8]&1 == 0 || !bool(nox_common_gameFlags_check_40A5C0(2048)) || uint32((*[3]uint16)(p)[2]) != id {
		return 0
	}
	if pl := unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580(a1p)); pl != nil && (*[9]uint8)(pl)[8]&4 != 0 {
		return 1
	}
	return 0
}
