package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME3_3.h"

extern uint32_t dword_5d4594_1563320;
*/
import "C"
import "unsafe"

func g351PlayerDamage(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(C.nox_server_handler_PlayerDamage_4E17B0(
		C.int(uintptr(a1)),
		C.int(uintptr(a2)),
		C.int(uintptr(a3)),
		C.int(a4),
		C.int(a5),
	))
}

func g351GetDword1563320() uint32  { return uint32(C.dword_5d4594_1563320) }
func g351SetDword1563320(v uint32) { C.dword_5d4594_1563320 = C.uint32_t(v) }
