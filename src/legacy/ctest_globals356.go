package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_1599644;
*/
import "C"
import "unsafe"

func g356State() (unsafe.Pointer, int) { return unsafe.Pointer(&C.dword_5d4594_1599644), 4 }
func g356Place(theme, room, item unsafe.Pointer) int {
	return int(C.sub_521CB0(C.int(uintptr(theme)), (*C.nox_mapgen_room_t)(room), (*C.nox_mapgen_decorItem_t)(item), 0))
}
func g356Each(theme, rule unsafe.Pointer) int {
	return int(C.nox_xxx_mapgen_521C60(C.int(uintptr(theme)), (*C.nox_mapgen_foreach_t)(rule)))
}
func g356Item(name, sets unsafe.Pointer, n int) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_mapGenMakeEnchantedItem_5221A0((*C.char)(name), (*C.nox_mapgen_itemSet_t)(sets), C.int(n)))
}
