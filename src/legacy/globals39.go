package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the kinds of objects (units, crowns, game balls, pixies, glyphs), ported to Go.
// They keep their C names and signatures, for the C code that calls them.

// typeID is the id of the type of the name, cached at off (of 0x5D4594).
func typeID(off uintptr, name *int8) uint32 {
	p := memmap.PtrUint32(0x5D4594, off)
	if *p == 0 {
		*p = objectTypeIndByIDC(name)
	}
	return *p
}

func sub_4E79B0(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 1567712) = uint32(a1)
	return a1
}

func nox_xxx_isUnit_4E5B50(a1p *nox_object_t) int32 {
	obj := AsObjectP(unsafe.Pointer(a1p))
	if nox_common_gameFlags_check_40A5C0(0x2000) || obj.ObjClass&2 == 0 || obj.ObjSubClass&0x100 == 0 {
		return 0
	}
	return 1
}

func sub_4EF6F0(a1 *server.Object) int32 {
	// The count of the glyphs of the inventory of the unit.
	id := typeID(1568268, internCStr("Glyph"))
	var n int32
	for i := nox_xxx_inventoryGetFirst_4E7980(a1); i != 0; i = nox_xxx_inventoryGetNext_4E7990((*server.Object)(intPtr(i))) {
		if uint32(AsObjectP(intPtr(i)).TypeInd) == id {
			n++
		}
	}
	return n
}

// hasChild is whether the object has a child (at 516, of 512) of the type id.
func hasChild(a1 *server.Object, id uint32) int32 {
	for p := a1.Field129; p != nil; p = p.Field128 {
		if uint32(p.TypeInd) == id {
			return 1
		}
	}
	return 0
}

func nox_xxx_unitIsCrown_4E7BE0(a1 *server.Object) int32 {
	return hasChild(a1, typeID(1567716, internCStr("Crown")))
}

func nox_xxx_unitIsGameball_4E7C30(a1 *server.Object) int32 {
	return hasChild(a1, typeID(1567720, internCStr("GameBall")))
}

func sub_4E5B80(a1p *nox_object_t) int32 {
	// Whether the object is a pixie of a player (for 2048).
	id := typeID(1565592, internCStr("Pixie"))
	obj := AsObjectP(unsafe.Pointer(a1p))
	if obj == nil || obj.ObjClass&1 == 0 || !nox_common_gameFlags_check_40A5C0(2048) || uint32(obj.TypeInd) != id {
		return 0
	}
	if pl := AsObjectP(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580(a1p))); pl != nil && pl.ObjClass&4 != 0 {
		return 1
	}
	return 0
}
