package legacy

/*
#include <stdint.h>
*/
import "C"
import "unsafe"

// Functions of the updates of trap doors (of their statuses, ons, and frames of opens and
// closes), ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_updateTrapDoor_53DE80
func nox_xxx_updateTrapDoor_53DE80(a1 *C.uint32_t) *C.int {
	// Steps the door: when on (of 0x1000000 at 16), from its status 2 (at 20) or 4 at its frame
	// (at 16 of its data at 700) to 8, or else clears its value at 24; when off, sets it on at its
	// frame (of the status 4, and its next frame 5 seconds on, of the sound 874). Its result is the
	// last value of the C code, of the statuses or the frame (of no use to the updates).
	p := unsafe.Pointer(a1)
	obj := (*nox_object_t)(p)
	data := ldPtr(p, 700)
	var res uint32
	if ldU32(p, 16)&0x1000000 != 0 {
		res = ldU32(p, 20)
		switch st := uint8(res); {
		case st&2 != 0:
			nox_xxx_unitUnsetXStatus_4E4780(obj, 2)
			nox_xxx_unitSetXStatus_4E4800(obj, 8)
		case st&4 != 0:
			res = ldU32(data, 16)
			if gameFrame() >= res {
				nox_xxx_unitUnsetXStatus_4E4780(obj, 4)
				nox_xxx_unitSetXStatus_4E4800(obj, 8)
			}
		default:
			stU32(data, 24, 0)
		}
	} else {
		res = ldU32(data, 16)
		if res != 0 && gameFrame() >= res {
			nox_xxx_unitSetOnOff_4E4670(C.int(uintptr(p)), 1)
			nox_xxx_unitUnsetXStatus_4E4780(obj, 2)
			nox_xxx_unitSetXStatus_4E4800(obj, 4)
			stU32(data, 16, ldU32(data, 16)+5*gameFPS())
			nox_xxx_aud_501960(874, obj, 0, 0)
		}
	}
	return (*C.int)(intPtr(C.int(res)))
}
