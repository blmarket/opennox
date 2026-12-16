package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import "unsafe"

func g357Book(theme, name unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_mapGenMakeSpellbook_5220E0(C.int(uintptr(theme)), (*C.char)(name)))
}
func g357Hall(theme unsafe.Pointer, kind, width int) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_mapGenMakeHall_523EC0(C.int(uintptr(theme)), C.int(kind), C.int(width)))
}
func g357Point(room, pt unsafe.Pointer) int {
	return int(C.sub_522CA0((*C.nox_mapgen_room_t)(room), (*C.float)(pt)))
}
