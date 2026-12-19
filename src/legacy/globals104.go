package legacy

/*
#include <string.h>
static char* nox_go_str_teambase_4E4990() { return "TeamBase"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that set the modifiers of items (of their init data, for weapons, armor and team
// bases), and mark them, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export nox_xxx_modifSetItemAttrs_4E4990
func nox_xxx_modifSetItemAttrs_4E4990(a1p *nox_object_t, a2 *C.int) *C.int {
	// Sets the modifiers a2 (of 20 bytes) of the item (unless of none of the 4, but for the weapons
	// of the flags 0x47F0000) to its init data at 692, for the weapons, armor and wands (of the
	// classes 0x13001000) and the team bases (of their type, found once), and marks its updates of
	// the bit 0x2000000 (of the kind 512), all of them for the classes of players, the immobile and
	// persisted ones. Its result is the last value of the C code, of the end of the modifiers or
	// the updates, or the type of the team bases.
	p := unsafe.Pointer(a1p)
	m := (*server.ModifierInitData)(unsafe.Pointer(a2))
	if uint32(AsObjectP(p).ObjClass)&0x1000 == 0 || uint32(AsObjectP(p).ObjSubClass)&0x47F0000 == 0 {
		if !m.HasModifiers() {
			return (*C.int)(unsafe.Pointer(&m.Field16))
		}
	}
	id := memmap.Uint32(0x5D4594, 1564960)
	if id == 0 {
		id = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_teambase_4E4990()))
		*memmap.PtrUint32(0x5D4594, 1564960) = id
	}
	if uint32(AsObjectP(p).ObjClass)&0x13001000 == 0 && uint32(AsObjectP(p).TypeInd) != id {
		return (*C.int)(intPtr(C.int(id)))
	}
	nox_xxx_unitNeedSync_4E44F0(a1p)
	*(*server.ModifierInitData)(AsObjectP(p).InitData) = *m
	if uint32(AsObjectP(p).ObjClass)&0x20400004 == 0 {
		return sub_4E4500(a1p, 0x2000000, 512, C.int(sub_4E4C90(a1p, 0x200)))
	}
	for i := 0; i < 32; i++ {
		AsObjectP(p).Field140[i] = AsObjectP(p).Field140[i]&0xFFFFF000 | 0x2000000
	}
	return (*C.int)(unsafe.Pointer(&AsObjectP(p).Init))
}
