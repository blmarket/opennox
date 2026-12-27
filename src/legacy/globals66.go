package legacy

/*
#include <string.h>
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that check the teams of objects, delete the expired objects, clear lists, copy names
// (of the server), and set the statuses of chests, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_4F7CE0
func sub_4F7CE0(a1, a2 C.int) C.int {
	// Whether the object a1 is of the flag 0x1000000, and of the team a2 (of none, or of a1 of no
	// team).
	obj := AsObjectP(intPtr(a1))
	if obj.ObjFlags&0x1000000 == 0 {
		return 0
	}
	team := unsafe.Pointer(&obj.TeamVal)
	return C.int(bool2int(a2 == 0 || nox_xxx_servObjectHasTeam_419130(C.int(uintptr(team))) == 0 ||
		nox_xxx_teamCompare2_419180(team, C.uchar(a2)) != 0))
}

//export sub_41FA50
func sub_41FA50(a1 *C.char) {
	if a1 != nil {
		C.strcpy((*C.char)(memmap.PtrOff(0x5D4594, 534756)), a1)
	}
}

//export nox_xxx_updateOneSecondDie_53CB60
func nox_xxx_updateOneSecondDie_53CB60(a1 C.int) {
	if gameFrame()-AsObjectP(intPtr(a1)).Field32 >= gameFPS() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a1)))
	}
}

//export nox_xxx_updateSelfDestruct_53CC90
func nox_xxx_updateSelfDestruct_53CC90(a1 C.int) {
	if gameFrame()-AsObjectP(intPtr(a1)).Field32 > 2 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a1)))
	}
}

//export nox_xxx_updateExpire_53DB00
func nox_xxx_updateExpire_53DB00(a1 C.int) {
	if AsObjectP(intPtr(a1)).Field32 > gameFrame() || AsObjectP(intPtr(a1)).Field34 < gameFrame() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a1)))
	}
}

//export sub_40A740
func sub_40A740() C.int {
	// Whether the game is of the flag 128, and its settings of the flag 0x80 at 53.
	v0 := unsafe.Pointer(sub_4165B0())
	return C.int(bool2int(bool(nox_common_gameFlags_check_40A5C0(128)) && (*server.Settings2)(v0).Field52&0x8000 != 0))
}

//export sub_4259C0
func sub_4259C0() {
	if memmap.Uint32(0x5D4594, 599472) == 0 {
		nox_common_list_clear_425760((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 599460)))
		*memmap.PtrUint32(0x5D4594, 599472) = 1
	}
}

//export sub_4D11A0
func sub_4D11A0() {
	if memmap.Uint32(0x5D4594, 1548504) == 0 {
		nox_common_list_clear_425760((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1548492)))
		*memmap.PtrUint32(0x5D4594, 1548504) = 1
	}
}

//export nox_xxx_copyServerIPAndPort_431790
func nox_xxx_copyServerIPAndPort_431790(a1 *C.char) *C.char {
	if a1 == nil {
		return nil
	}
	return C.strncpy((*C.char)(memmap.PtrOff(0x5D4594, 806060)), a1, 23)
}

//export nox_xxx_initChest_4F0400
func nox_xxx_initChest_4F0400(a1 C.int) *C.int {
	if uint8(AsObjectP(intPtr(a1)).Field5)&0xE == 0 {
		nox_xxx_unitSetXStatus_4E4800((*nox_object_t)(intPtr(a1)), 2)
	}
	return (*C.int)(intPtr(a1))
}

//export nox_xxx_breakInit_4F0570
func nox_xxx_breakInit_4F0570(a1 C.int) *C.int {
	if uint8(AsObjectP(intPtr(a1)).Field5)&0xE == 0 {
		nox_xxx_unitSetXStatus_4E4800((*nox_object_t)(intPtr(a1)), 2)
	}
	return (*C.int)(intPtr(a1))
}

//export sub_48D7B0
func sub_48D7B0() *C.int {
	// Walks the list at 1197340, to its end.
	p := nox_common_list_getFirstSafe_425890((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1197340)))
	for p != nil {
		p = nox_common_list_getNextSafe_4258A0(p)
	}
	return nil
}
