package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_2487564, dword_5d4594_2487568, dword_5d4594_2487584;
*/
import "C"
import "unsafe"

func g358Globals() (cmTick, lastTick, sorted unsafe.Pointer) {
	return unsafe.Pointer(&C.dword_5d4594_2487564), unsafe.Pointer(&C.dword_5d4594_2487568), unsafe.Pointer(&C.dword_5d4594_2487584)
}
func g358Flags() { C.nox_xxx_mapGenSetFlags_5235F0(-100) }
func g358Trim(r, b unsafe.Pointer) int {
	return int(C.sub_523A10((*C.nox_mapgen_room_t)(r), (*C.nox_mapgen_room_t)(b)))
}
func g358Point(r, p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_523D30((*C.nox_mapgen_room_t)(r), (*C.float)(p)))
}
func g358Dist(r, prev unsafe.Pointer, d float32) {
	C.sub_5259F0((*C.nox_mapgen_room_t)(r), (*C.nox_mapgen_room_t)(prev), C.float(d))
}
func g358Rank(r unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_525AF0((*C.nox_mapgen_room_t)(r)))
}
func g358Sort() unsafe.Pointer { return unsafe.Pointer(C.sub_525C90()) }
func g358Paths(theme unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_522D30(C.int(uintptr(theme))))
}
func g358Next(theme unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_mapGenTryNextRoom_522F40((*C.uint32_t)(theme)))
}
func g358Floor(pt unsafe.Pointer, w, h int) uintptr {
	return uintptr(unsafe.Pointer(C.sub_5245A0(0, (*C.float)(pt), C.int(w), C.int(h))))
}
func g358Column(pt unsafe.Pointer, h int) uintptr {
	return uintptr(unsafe.Pointer(C.sub_524610(0, (*C.float)(pt), C.int(h))))
}
