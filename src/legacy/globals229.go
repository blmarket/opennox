package legacy

/*
#include <stdint.h>
#include "nox_wchar.h"
*/
import "C"
import "unsafe"

// Functions of the teams of the objects (or the drawables) of the net codes, and of the sends of
// the teams to the players, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

//export nox_xxx_objGetTeamByNetCode_418C80
func nox_xxx_objGetTeamByNetCode_418C80(a1 C.int) *C.uint32_t {
	// The team (at 48) of the object of the net code a1 of the host, else the team (at 24) of the
	// dynamic drawable of it of the client, or none.
	if nox_common_gameFlags_check_40A5C0(1) {
		if v1 := nox_server_getObjectFromNetCode_4ECCB0(a1); v1 != nil {
			return (*C.uint32_t)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(v1)).TeamVal))
		}
	} else if v3 := nox_xxx_netSpriteByCodeDynamic_45A6F0(int(a1)); v3 != nil {
		return (*C.uint32_t)(unsafe.Pointer(&asDrawable(v3).TeamVal))
	}
	return nil
}

//export sub_4DF2E0
func sub_4DF2E0(a1 C.int) {
	// Sends the teams to the player a1 (not 31), each followed by the units of the players of its
	// members (of the teams at 48 of the units), by their net codes at 36.
	if a1 == 31 {
		return
	}
	for i := nox_server_teamFirst_418B10(); i != nil; i = nox_server_teamNext_418B60(i) {
		sub_4197C0((*C.wchar2_t)(unsafe.Pointer(i)), a1)
		for j := nox_xxx_getFirstPlayerUnit_4DA7C0(); j != nil; j = nox_xxx_getNextPlayerUnit_4DA7F0(j) {
			jp := unsafe.Pointer(j)
			if nox_xxx_teamCompare2_419180(unsafe.Pointer(&AsObjectP(jp).TeamVal), C.uchar(uint8(asTeamP(unsafe.Pointer(i)).IDVal))) != 0 {
				sub_4198A0(C.int(uintptr(unsafe.Pointer(&AsObjectP(jp).TeamVal))), a1, C.int(AsObjectP(jp).NetCode))
			}
		}
	}
}
