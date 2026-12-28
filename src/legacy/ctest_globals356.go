package legacy

import "unsafe"

func g356State() (unsafe.Pointer, int) { return unsafe.Pointer(&dword_5d4594_1599644), 4 }
func g356Place(theme, room, item unsafe.Pointer) int {
	return int(sub_521CB0(int32(uintptr(theme)), (*nox_mapgen_room_t)(room), (*nox_mapgen_decorItem_t)(item), 0))
}
func g356Each(theme, rule unsafe.Pointer) int {
	return int(nox_xxx_mapgen_521C60(int32(uintptr(theme)), (*nox_mapgen_foreach_t)(rule)))
}
func g356Item(name, sets unsafe.Pointer, n int) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenMakeEnchantedItem_5221A0((*int8)(name), (*nox_mapgen_itemSet_t)(sets), int32(n)))
}
