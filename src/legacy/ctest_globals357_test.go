package legacy

import (
	"github.com/opennox/opennox/v1/server/mapgen"
	"unsafe"
)

func g357Book(theme *mapgen.Theme, name unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenMakeSpellbook_5220E0(theme, (*int8)(name)))
}
func g357Hall(theme *mapgen.Theme, kind, width int) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenMakeHall_523EC0(theme, int32(kind), int32(width)))
}
func g357Point(room *nox_mapgen_room_t, pt unsafe.Pointer) int {
	return int(sub_522CA0(room, (*float32)(pt)))
}
