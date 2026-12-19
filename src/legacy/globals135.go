package legacy

/*
#include "defs.h"
extern nox_window_yyy nox_windows_arr_1093036[7];
extern uint32_t dword_5d4594_1303508;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the times (of the ticks of the platform) of the timeouts, the starts and the sounds,
// the repeats of the keys, the positions of the mouse, and the spells of the phonemes, ported to Go.
// They keep their C names and signatures, for the C code that calls them.

//export sub_40A230
func sub_40A230() C.int {
	// The time left of the timeout (at 3468), of its low word.
	return C.int(memmap.Uint32(0x5D4594, 3468) - uint32(nox_platform_get_ticks()))
}

//export sub_40A310
func sub_40A310(a1 C.int) C.longlong {
	// Sets the timeout (at 3468) to a1 from now.
	*memmap.PtrUint64(0x5D4594, 3468) = uint64(int64(a1)) + uint64(nox_platform_get_ticks())
	return C.longlong(a1)
}

//export nox_xxx_initTime_435570
func nox_xxx_initTime_435570() C.longlong {
	// Sets the start (at 811908) to now.
	res := uint64(nox_platform_get_ticks())
	*memmap.PtrUint64(0x5D4594, 811908) = res
	return C.longlong(res)
}

//export sub_452690
func sub_452690(a3 C.int, a4 C.longlong, a5 C.int) C.longlong {
	// Sets the sound a3 to the value a5 (at 32), of the time (at 288) a4 from now, and the state 2
	// (at 28).
	p := intPtr(a3)
	(*[9]uint32)(p)[8] = uint32(a5)
	res := uint64(a4) + uint64(nox_platform_get_ticks())
	(*soundInstance)(p).Ticks = res
	(*[9]uint32)(p)[7] = 2
	return C.longlong(res)
}

//export nox_xxx___Getcvt_57B180
func nox_xxx___Getcvt_57B180() C.longlong {
	return C.longlong(memmap.Uint64(0x5D4594, 2523788))
}

//export sub_472080
func sub_472080() C.int {
	// Moves the field 1 of the window 4 of the array to its field 2 by 100 per second, of the
	// repeats of the key 17.
	w := &C.nox_windows_arr_1093036[4]
	res := C.int(w.field_1)
	if w.field_1 != w.field_2 {
		res = C.int(bool2int(bool(sub_416120(0x11))))
		if res != 0 {
			d := uint32(0x64) / gameFPS()
			res = C.int(d)
			w.field_1 += C.uint32_t(d)
		}
	}
	return res
}

//export nox_client_setMousePos_430B10
func nox_client_setMousePos_430B10(x, y C.int) {
	nox_client_changeMousePos_430A00(int(x), int(y), true)
}

//export sub_49BB80
func sub_49BB80(a1 C.char) unsafe.Pointer {
	// Starts the spell of the phonemes (at 1303504) of a1, of the frame, from the tree of them (at
	// 1303508).
	*memmap.PtrUint8(0x5D4594, 1303504) = uint8(a1)
	*memmap.PtrUint8(0x5D4594, 1303512) = 0
	*memmap.PtrUint32(0x5D4594, 1303516) = gameFrame()
	res := nox_xxx_spellGetDefArrayPtr_424820()
	C.dword_5d4594_1303508 = C.uint32_t(uintptr(res))
	return res
}
