package legacy

import "unsafe"

func g359Sequence() (unsafe.Pointer, int)  { return unsafe.Pointer(&dword_5d4594_3835392), 4 }
func g359Variation() (unsafe.Pointer, int) { return unsafe.Pointer(&dword_5d4594_3835372), 4 }
func g359Wall(p unsafe.Pointer) int        { return int(sub_526E60((*float32)(p))) }
func g359Lookup(p, out unsafe.Pointer) int { return int(sub_526DD0((*float2)(p), (*int32)(out))) }
func g359Delete(p unsafe.Pointer) int      { return int(sub_527030((*float2)(p))) }
func g359Line(p unsafe.Pointer, n int, vert bool) int {
	if vert {
		return int(sub_524550((*int32)(p), int32(n)))
	}
	return int(sub_524500((*float2)(p), int32(n)))
}
func g359Door(room, p unsafe.Pointer, n, mode int) int {
	r, pt := (*nox_mapgen_room_t)(room), (*float2)(p)
	switch mode {
	case 0:
		return int(nox_xxx_mapgen_525690(r, pt, int32(n)))
	case 1:
		return int(nox_xxx_mapgen_525740(r, pt, int32(n)))
	case 2:
		return int(nox_xxx_mapgen_525830(r, pt, int32(n)))
	default:
		return int(nox_xxx_mapgen_5258E0(r, pt, int32(n)))
	}
}
func g359Move(obj, p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenMoveObject_527A10((*float32)(obj), (*float2)(p)))
}
func g359Spawn(p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenPlaceObj_5279B0((*float2)(p)))
}
