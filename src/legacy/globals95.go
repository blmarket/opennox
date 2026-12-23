package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

// Functions that apply the engage and disengage effects of the modifiers of items (of their 2
// modifiers, by their functions), ported to Go. They keep their C names and signatures, for the C
// code that calls them.

// applyEffects calls the engage or disengage functions of the 2 modifiers (at 8 of the init data at
// 692) of the item with a2. Its result is of the last modifier (or none), or of its function.
func applyEffects(item unsafe.Pointer, a2 C.int, disengage bool) C.int {
	data := (*server.ModifierInitData)(AsObjectP(item).InitData)
	var res C.int
	for _, m := range data.Modifiers[2:4] {
		res = C.int(uintptr(unsafe.Pointer(m)))
		if m == nil {
			continue
		}
		fn := m.Engage112
		if disengage {
			fn = m.Disengage116
		}
		if fn != nil {
			res = C.int(ccall.CallIntInt3(fn, int(uintptr(unsafe.Pointer(m))), int(a2), int(uintptr(item))))
		}
	}
	return res
}

//export nox_xxx_itemApplyEngageEffect_4F2FF0
func nox_xxx_itemApplyEngageEffect_4F2FF0(item *nox_object_t, a2 C.int) C.int {
	return applyEffects(unsafe.Pointer(item), a2, false)
}

//export nox_xxx_itemApplyDisengageEffect_4F3030
func nox_xxx_itemApplyDisengageEffect_4F3030(object *nox_object_t, a2 C.int) C.int {
	return applyEffects(unsafe.Pointer(object), a2, true)
}
