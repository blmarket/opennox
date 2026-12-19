package legacy

/*
static char* nox_go_str_glyph_50E210() { return "Glyph"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the frees of the spawns of monsters (of the deletes of the glyphs of their
// inventories, for the flag 0x2000 at 12), ported to Go. They keep their C names and signatures,
// for the C code that calls them.

//export sub_50E210
func sub_50E210(a1p *nox_object_t) {
	// Deletes the glyphs (of the type found once) of the inventory of the monster a1 of the flag
	// 0x2000 at 12 and a spawn (at 2196 of its data), and frees its spawn.
	p := unsafe.Pointer(a1p)
	ud := AsObjectP(p).UpdateData
	if memmap.Uint32(0x5D4594, 2386360) == 0 {
		*memmap.PtrUint32(0x5D4594, 2386360) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_glyph_50E210()))
	}
	if uint8(AsObjectP(p).ObjClass)&2 != 0 && uint32(AsObjectP(p).ObjSubClass)&0x2000 != 0 && asMonsterUpdate(ud).Field549 != 0 {
		for it := nox_xxx_inventoryGetFirst_4E7980(C.int(uintptr(p))); it != 0; {
			next := nox_xxx_inventoryGetNext_4E7990(it)
			if uint32(AsObjectP(intPtr(it)).TypeInd) == memmap.Uint32(0x5D4594, 2386360) {
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(it)))
			}
			it = next
		}
	}
	sub_50E140(C.int(uintptr(p)))
}
