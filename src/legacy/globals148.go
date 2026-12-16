package legacy

/*
#include <stdlib.h>
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the walls and floors, the shapes, the links and the objects of the rooms of the
// generation of the maps, and the timeouts of the games, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_5244D0
func sub_5244D0(a1 *C.nox_mapgen_decor_t) *C.nox_mapgen_wallFloor_t {
	// A random wall and floor of the decor a1.
	res := a1.wall_floor
	for v1 := nox_xxx_mapGenRandFunc_526AC0(0, C.int(a1.wall_floor_cnt)-1); v1 != 0; v1-- {
		res = res.next
	}
	return res
}

//export sub_4D5D20
func sub_4D5D20(a1 *C.nox_mapgen_room_t) C.int {
	// The shape of the room a1: 1 of its length along its kind, else random (of the chances at
	// 1549820 and 1549824), of 32, 1, 4 or 2.
	if a1.kind == 2 || a1.kind == 3 {
		if uint32(a1.width) >= uint32(a1.height) {
			return 1
		}
	} else if uint32(a1.height) >= uint32(a1.width) {
		return 1
	}
	if nox_xxx_mapGenRandFunc_526AC0(1, 100) <= C.int(memmap.Int32(0x5D4594, 1549820)) {
		nox_xxx_mapGenRandFunc_526AC0(1, 100)
		return 32
	}
	if nox_xxx_mapGenRandFunc_526AC0(1, 100) <= C.int(memmap.Int32(0x5D4594, 1549824)) {
		return 1
	}
	if nox_xxx_mapGenRandFunc_526AC0(1, 100) >= 50 {
		return 4
	}
	return 2
}

//export sub_521A70
func sub_521A70(a1, a2 *C.nox_mapgen_room_t, a3 C.int) C.int {
	// Links the rooms a1 and a2, in the direction a3 and its opposite.
	sub_521900(a1, a2, a3)
	return sub_521900(a2, a1, sub_523960(a3))
}

//export sub_521C10
func sub_521C10(a1 *C.nox_mapgen_room_t) *C.uint32_t {
	// Frees the objects of the kind 1 of the room a1. Its result is of none.
	var prev *C.nox_mapgen_roomObj_t
	for it := a1.objs; it != nil; {
		next := it.next
		if it.kind == 1 {
			if prev != nil {
				prev.next = next
			} else {
				a1.objs = next
			}
			C.free(unsafe.Pointer(it))
		} else {
			prev = it
		}
		it = next
	}
	return nil
}

//export sub_40A1F0
func sub_40A1F0(a1 C.int) C.int {
	// Sets the timeout (at 4660) to a1, and sends its status (of the timer 159) to all, for the
	// flag 1 of the game.
	*memmap.PtrUint32(0x587000, 4660) = uint32(a1)
	if !nox_common_gameFlags_check_40A5C0(1) {
		return 0
	}
	return nox_xxx_netTimerStatus_4D8F50(159, a1)
}
