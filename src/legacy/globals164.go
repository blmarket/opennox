package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the objects in the rooms of the maps generated, the texts of the ranks, and the
// names of the modes of the games and the modifiers, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_521EB0
func sub_521EB0(a1 *C.nox_mapgen_room_t, a2 *C.nox_mapgen_roomObj_t) C.int {
	// Whether the object a2 (of its min at 4 and max at 12) is in the rect (at 36) of the room a1,
	// of halves (of the double precision of the C code).
	r, o := unsafe.Pointer(a1), unsafe.Pointer(a2)
	f := func(p unsafe.Pointer, off int) float64 { return float64(math.Float32frombits((*[13]uint32)(p)[off/4])) }
	if f(o, 4)+0.5 >= f(r, 36) && f(o, 12)-0.5 <= f(r, 44) &&
		f(o, 8)+0.5 >= f(r, 40) && f(o, 16)-0.5 <= f(r, 48) {
		return 1
	}
	return 0
}

const guirankFile = "C:\\NoxPost\\src\\client\\Gui\\guirank.c"

//export sub_46DC60
func sub_46DC60(a1 C.int, a2 C.uchar, a3 C.int) *wchar2_t {
	// Sets the text a3 (of the error, of none) of the window a1, of a2.
	if a3 != 0 {
		return (*wchar2_t)(intPtr(sub_46DC00(a1, a2, a3)))
	}
	res := nox_strman_loadString_40F1D0(internCStr("InternalError"), nil, internCStr(guirankFile), 1050)
	if res != nil {
		res = (*wchar2_t)(intPtr(sub_46DC00(a1, a2, C.int(uintptr(unsafe.Pointer(res))))))
	}
	return res
}

//export sub_46F030
func sub_46F030() *wchar2_t {
	// Loads the 3 texts (at 1084056) of the ranks, of their names (at 145676).
	var res *wchar2_t
	for i := uintptr(0); i < 12; i += 4 {
		res = nox_strman_loadString_40F1D0((*C.char)(intPtr(C.int(memmap.Uint32(0x587000, 145676+i)))), nil,
			internCStr(guirankFile), 167)
		*memmap.PtrUint32(0x5D4594, 1084056+i) = uint32(uintptr(unsafe.Pointer(res)))
	}
	return res
}

//export nox_gui_wol_gameModeString_43BCB0
func nox_gui_wol_gameModeString_43BCB0(a1 C.short) *wchar2_t {
	// The name of the mode of the game of the flags a1.
	load := func(name string, line int) *wchar2_t {
		return nox_strman_loadString_40F1D0(internCStr(name), nil, internCStr("C:\\NoxPost\\src\\client\\shell\\noxworld.c"), line)
	}
	switch {
	case a1&0x1000 != 0:
		return load("Quest", 3534)
	case a1&0x20 != 0:
		return load("CTF", 3541)
	case a1&0x400 != 0:
		return load("Highlander", 3545)
	case a1&0x10 != 0:
		return load("KotR", 3550)
	case a1&0x40 != 0:
		return load("Flagball", 3555)
	case a1&0x80 == 0:
		return load("Arena", 3563)
	}
	return load("Chat", 3559)
}

//export sub_413480
func sub_413480(a1 C.char) *wchar2_t {
	// The name of the modifier (of the 6 of 20 bytes at 27332) of the key a1 (of its sign: of no
	// keys of the high bit), or none.
	for v1 := uintptr(0); v1 < 6; v1++ {
		if int(a1) == int(memmap.Uint8(0x587000, 27332+20*v1)) {
			return nox_strman_loadString_40F1D0((*C.char)(intPtr(C.int(memmap.Uint32(0x587000, 27344+20*v1)))), nil,
				internCStr("C:\\NoxPost\\src\\common\\Object\\Modifier.c"), 2087)
		}
	}
	return nil
}
