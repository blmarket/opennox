package legacy

import "unsafe"

func g357Book(theme, name unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenMakeSpellbook_5220E0(int32(uintptr(theme)), (*int8)(name)))
}
func g357Hall(theme unsafe.Pointer, kind, width int) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenMakeHall_523EC0(int32(uintptr(theme)), int32(kind), int32(width)))
}
func g357Point(room, pt unsafe.Pointer) int {
	return int(sub_522CA0((*nox_mapgen_room_t)(room), (*float32)(pt)))
}
