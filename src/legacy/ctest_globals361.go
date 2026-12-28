package legacy

import "unsafe"

func g361Assign(theme unsafe.Pointer) int {
	return int(nox_xxx_mapGenMakeRooms_524310(int32(uintptr(theme))))
}
func g361Floor(room, style unsafe.Pointer) int {
	return int(nox_xxx_gen_524680(0, (*nox_mapgen_room_t)(room), (*nox_mapgen_wallFloor_t)(style)))
}
func g361Draw(room unsafe.Pointer) { nox_xxx_gen_524E00(0, (*nox_mapgen_room_t)(room)) }
func g361Join(room, other unsafe.Pointer, side int) int {
	return int(sub_524FB0((*nox_mapgen_room_t)(room), (*nox_mapgen_room_t)(other), int32(side)))
}
func g361Corner(pt unsafe.Pointer) int { return int(sub_5253B0((*float32)(pt))) }
func g361Remove(pt unsafe.Pointer, n int, vertical bool) uintptr {
	p := (*float2)(pt)
	if vertical {
		return uintptr(unsafe.Pointer(sub_525370(p, int32(n))))
	}
	return uintptr(unsafe.Pointer(sub_525330(p, int32(n))))
}
func g361Doors(room unsafe.Pointer) { nox_xxx_mapgen_525510(0, (*nox_mapgen_room_t)(room)) }
