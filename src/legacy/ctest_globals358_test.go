package legacy

import "unsafe"

func g358Globals() (cmTick, lastTick, sorted unsafe.Pointer) {
	return unsafe.Pointer(&dword_5d4594_2487564), unsafe.Pointer(&dword_5d4594_2487568), unsafe.Pointer(&dword_5d4594_2487584)
}
func g358Flags() { nox_xxx_mapGenSetFlags_5235F0(-100) }
func g358Trim(r, b unsafe.Pointer) int {
	return int(sub_523A10((*nox_mapgen_room_t)(r), (*nox_mapgen_room_t)(b)))
}
func g358Point(r, p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_523D30((*nox_mapgen_room_t)(r), (*float32)(p)))
}
func g358Dist(r, prev unsafe.Pointer, d float32) {
	sub_5259F0((*nox_mapgen_room_t)(r), (*nox_mapgen_room_t)(prev), float32(d))
}
func g358Rank(r unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_525AF0((*nox_mapgen_room_t)(r)))
}
func g358Sort() unsafe.Pointer { return unsafe.Pointer(sub_525C90()) }
func g358Paths(theme unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_522D30(int32(uintptr(theme))))
}
func g358Next(theme unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenTryNextRoom_522F40((*uint32)(theme)))
}
func g358Floor(pt unsafe.Pointer, w, h int) uintptr {
	return uintptr(unsafe.Pointer(sub_5245A0(0, (*float32)(pt), int32(w), int32(h))))
}
func g358Column(pt unsafe.Pointer, h int) uintptr {
	return uintptr(unsafe.Pointer(sub_524610(0, (*float32)(pt), int32(h))))
}
