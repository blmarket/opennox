package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions that apply the engage and disengage effects of the modifiers of items (of their 2
// modifiers, by their functions), ported to Go. They keep their C names and signatures, for the C
// code that calls them.

// applyEffects calls the functions (at off) of the 2 modifiers (at 8 of the init data at 692) of
// the item with a2. Its result is of the last modifier (or none), or of its function.
func applyEffects(item unsafe.Pointer, a2 C.int, off int) C.int {
	data := ldPtr(item, 692)
	var res C.int
	for k := 0; k < 2; k++ {
		m := ldPtr(data, 8+4*k)
		res = C.int(uintptr(m))
		if m == nil {
			continue
		}
		if fn := ldPtr(m, off); fn != nil {
			res = C.int(ccall.CallIntInt3(fn, int(uintptr(m)), int(a2), int(uintptr(item))))
		}
	}
	return res
}

//export nox_xxx_itemApplyEngageEffect_4F2FF0
func nox_xxx_itemApplyEngageEffect_4F2FF0(item *nox_object_t, a2 C.int) C.int {
	return applyEffects(unsafe.Pointer(item), a2, 112)
}

//export nox_xxx_itemApplyDisengageEffect_4F3030
func nox_xxx_itemApplyDisengageEffect_4F3030(object *nox_object_t, a2 C.int) C.int {
	return applyEffects(unsafe.Pointer(object), a2, 116)
}
