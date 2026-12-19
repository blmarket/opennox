package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"
)

// Functions of the updates of opens and breaks of objects (of their statuses), and the buffs of the
// spells of enchantments, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

// updateStatuses steps the object through its statuses (at 20) of 2, 4 and 8: of 2 when dead (of
// the bit 0x8000 at 16, marked of 0x40 for mark), to 4 for 2 seconds (to the frame at 136), and to
// 8, then removes it from the updatable objects. Its result is the last value of the C code, of
// the statuses, the flags or the frame (of no use to the updates).
func updateStatuses(a1 *C.uint32_t, mark bool) *C.int {
	p := unsafe.Pointer(a1)
	obj := (*nox_object_t)(p)
	res := uintptr(AsObjectP(p).Field5)
	switch st := uint8(res); {
	case st&2 != 0:
		res = uintptr(uint32(AsObjectP(p).ObjFlags))
		if int8(uint8(res>>8)) < 0 {
			nox_xxx_unitUnsetXStatus_4E4780(obj, 2)
			nox_xxx_unitSetXStatus_4E4800(obj, 4)
			if mark {
				res = uintptr(uint32(AsObjectP(p).ObjFlags) | 0x40)
				AsObjectP(p).Field34 = gameFrame() + 2*gameFPS()
				AsObjectP(p).ObjFlags = object.Flags(uint32(res))
			} else {
				res = uintptr(gameFrame())
				AsObjectP(p).Field34 = gameFrame() + 2*gameFPS()
			}
		}
	case st&4 != 0:
		res = uintptr(gameFrame())
		if gameFrame() > AsObjectP(p).Field34 {
			nox_xxx_unitUnsetXStatus_4E4780(obj, 4)
			nox_xxx_unitSetXStatus_4E4800(obj, 8)
		}
	case st&8 != 0:
		nox_xxx_unitRemoveFromUpdatable_4DA920(obj)
	}
	return (*C.int)(intPtr(C.int(res)))
}

//export nox_xxx_updateBreak_53DB30
func nox_xxx_updateBreak_53DB30(a1 *C.uint32_t) *C.int { return updateStatuses(a1, true) }

//export nox_xxx_updateOpen_53DBB0
func nox_xxx_updateOpen_53DBB0(a1 *C.uint32_t) *C.int { return updateStatuses(a1, false) }

//export sub_540CE0
func sub_540CE0(a1, a2 C.int) C.int {
	// Whether the unit a1 has the buff of the enchantment of the spell a2 (of the first one), or 0.
	for i := 0; i < 32; i++ {
		if nox_xxx_getEnchantSpell_424920(i) == int(a2) {
			return nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(intPtr(a1)), C.char(i))
		}
	}
	return 0
}
