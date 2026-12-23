package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the builtins of the scripts of the flags of objects and the roams of monsters, the
// kinds of the edges of walls of lists, and the checks of the names of the sounds, ported to Go.
// They keep their C names and signatures, for the C code that calls them. (The builtins are called
// with no arguments, as in the C code: of the arguments they push for no object.)

//export nox_script_builtin_516790
func nox_script_builtin_516790(this unsafe.Pointer) C.int {
	// Pushes the flag 0x100 (at 12) of the object of the script, or this for none.
	if p := nox_server_scriptValToObjectPtr_511B60(nox_script_pop()); p != nil {
		nox_script_push(int(uint32(AsObjectP(unsafe.Pointer(p)).ObjSubClass) >> 8 & 1))
	} else {
		nox_script_push(int(uintptr(this)))
	}
	return 0
}

//export nox_script_builtin_516850
func nox_script_builtin_516850(this unsafe.Pointer) C.int {
	// Pushes the flag 0x80 (at 12) of the object of the script, or this for none.
	if p := nox_server_scriptValToObjectPtr_511B60(nox_script_pop()); p != nil {
		nox_script_push(int(uint32(AsObjectP(unsafe.Pointer(p)).ObjSubClass) & 0xFF >> 7))
	} else {
		nox_script_push(int(uintptr(this)))
	}
	return 0
}

//export nox_script_SetRoamFlag_515C40
func nox_script_SetRoamFlag_515C40(a1 C.int) C.int {
	// Sets the flag of the roams of the monster of the script.
	v1 := C.uint8_t(nox_script_pop())
	if p := nox_server_scriptValToObjectPtr_511B60(nox_script_pop()); p != nil {
		sub_515C80(C.int(uintptr(unsafe.Pointer(p))), &v1)
	}
	return 0
}

type wallEdgeNode138 struct {
	Val       uint32
	_         uint32
	Edge      uint32
	Variation uint32
	Next      uint32
}

var (
	_ = [1]struct{}{}[8-unsafe.Offsetof(wallEdgeNode138{}.Edge)]
	_ = [1]struct{}{}[12-unsafe.Offsetof(wallEdgeNode138{}.Variation)]
	_ = [1]struct{}{}[16-unsafe.Offsetof(wallEdgeNode138{}.Next)]
)

//export sub_411350
func sub_411350(a1, a2 *C.int, a3 C.int) C.int {
	// The value (at 0) of the last of the list a1 (of the edges at 8, the variations at 12, and the
	// nexts at 16) of the kinds of a2, or a3.
	v4 := a3
	for v3 := unsafe.Pointer(a1); v3 != nil; v3 = intPtr(C.int((*wallEdgeNode138)(v3).Next)) {
		n := (*wallEdgeNode138)(v3)
		v5 := sub_411490(C.int(n.Edge), C.int(n.Variation))
		if sub_4113A0(a2, v5) != 0 {
			v4 = C.int(n.Val)
		}
	}
	return v4
}

//export sub_41D650
func sub_41D650() C.int {
	// Checks the sound of the name at 534756, and sets the flag at 371700.
	sub_41F800(sub_41FA40())
	*memmap.PtrUint32(0x5D4594, 371700) = 1
	return 0
}
