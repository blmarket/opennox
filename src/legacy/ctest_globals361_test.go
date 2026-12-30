package legacy

import (
	"github.com/opennox/opennox/v1/server/mapgen"
	"unsafe"
)

func g361Assign(theme *mapgen.Theme) int {
	return int(nox_xxx_mapGenMakeRooms_524310(theme))
}
func g361Floor(room *nox_mapgen_room_t, style *nox_mapgen_wallFloor_t) int {
	return int(nox_xxx_gen_524680(nil, room, style))
}
func g361Draw(room *nox_mapgen_room_t) { nox_xxx_gen_524E00(nil, room) }
func g361Join(room *nox_mapgen_room_t, other *nox_mapgen_room_t, side int) int {
	return int(sub_524FB0(room, other, int32(side)))
}
func g361Corner(pt unsafe.Pointer) int { return int(sub_5253B0((*float32)(pt))) }
func g361Remove(pt *float2, n int, vertical bool) uintptr {
	p := pt
	if vertical {
		return uintptr(unsafe.Pointer(sub_525370(p, int32(n))))
	}
	return uintptr(unsafe.Pointer(sub_525330(p, int32(n))))
}
func g361Doors(room *nox_mapgen_room_t) { nox_xxx_mapgen_525510(nil, room) }
