package legacy

import (
	"github.com/opennox/libs/types"
	"unsafe"
)

func g359Sequence() (unsafe.Pointer, int)          { return unsafe.Pointer(&dword_5d4594_3835392), 4 }
func g359Variation() (unsafe.Pointer, int)         { return unsafe.Pointer(&dword_5d4594_3835372), 4 }
func g359Wall(p unsafe.Pointer) int                { return int(sub_526E60((*float32)(p))) }
func g359Lookup(p *float2, out unsafe.Pointer) int { return int(sub_526DD0(p, (*int32)(out))) }
func g359Delete(p *float2) int                     { return int(sub_527030(p)) }
func g359Line(p unsafe.Pointer, n int, vert bool) int {
	if vert {
		return int(sub_524550((*types.Pointf)(p), int32(n)))
	}
	return int(sub_524500((*float2)(p), int32(n)))
}
func g359Door(room *nox_mapgen_room_t, p *float2, n, mode int) int {
	r, pt := room, p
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
func g359Move(obj unsafe.Pointer, p *float2) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenMoveObject_527A10((*float32)(obj), p))
}
func g359Spawn(p *float2) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenPlaceObj_5279B0(p))
}
