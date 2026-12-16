package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import "unsafe"

func g361Assign(theme unsafe.Pointer) int {
	return int(C.nox_xxx_mapGenMakeRooms_524310(C.int(uintptr(theme))))
}
func g361Floor(room, style unsafe.Pointer) int {
	return int(C.nox_xxx_gen_524680(0, (*C.nox_mapgen_room_t)(room), (*C.nox_mapgen_wallFloor_t)(style)))
}
func g361Draw(room unsafe.Pointer) { C.nox_xxx_gen_524E00(0, (*C.nox_mapgen_room_t)(room)) }
func g361Join(room, other unsafe.Pointer, side int) int {
	return int(C.sub_524FB0((*C.nox_mapgen_room_t)(room), (*C.nox_mapgen_room_t)(other), C.int(side)))
}
func g361Corner(pt unsafe.Pointer) int { return int(C.sub_5253B0((*C.float)(pt))) }
func g361Remove(pt unsafe.Pointer, n int, vertical bool) uintptr {
	p := (*C.float2)(pt)
	if vertical {
		return uintptr(unsafe.Pointer(C.sub_525370(p, C.int(n))))
	}
	return uintptr(unsafe.Pointer(C.sub_525330(p, C.int(n))))
}
func g361Doors(room unsafe.Pointer) { C.nox_xxx_mapgen_525510(0, (*C.nox_mapgen_room_t)(room)) }
