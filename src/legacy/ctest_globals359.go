package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_3835392, dword_5d4594_3835372;
*/
import "C"
import "unsafe"

func g359Sequence() (unsafe.Pointer, int)  { return unsafe.Pointer(&C.dword_5d4594_3835392), 4 }
func g359Variation() (unsafe.Pointer, int) { return unsafe.Pointer(&C.dword_5d4594_3835372), 4 }
func g359Wall(p unsafe.Pointer) int        { return int(C.sub_526E60((*C.float)(p))) }
func g359Lookup(p, out unsafe.Pointer) int { return int(C.sub_526DD0((*C.float2)(p), (*C.int)(out))) }
func g359Delete(p unsafe.Pointer) int      { return int(C.sub_527030((*C.float2)(p))) }
func g359Line(p unsafe.Pointer, n int, vert bool) int {
	if vert {
		return int(C.sub_524550((*C.int)(p), C.int(n)))
	}
	return int(C.sub_524500((*C.float2)(p), C.int(n)))
}
func g359Door(room, p unsafe.Pointer, n, mode int) int {
	r, pt := (*C.nox_mapgen_room_t)(room), (*C.float2)(p)
	switch mode {
	case 0:
		return int(C.nox_xxx_mapgen_525690(r, pt, C.int(n)))
	case 1:
		return int(C.nox_xxx_mapgen_525740(r, pt, C.int(n)))
	case 2:
		return int(C.nox_xxx_mapgen_525830(r, pt, C.int(n)))
	default:
		return int(C.nox_xxx_mapgen_5258E0(r, pt, C.int(n)))
	}
}
func g359Move(obj, p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_mapGenMoveObject_527A10((*C.float)(obj), (*C.float2)(p)))
}
func g359Spawn(p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_mapGenPlaceObj_5279B0((*C.float2)(p)))
}
