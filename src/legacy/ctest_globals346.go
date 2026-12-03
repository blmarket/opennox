package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME3_3.h"
*/
import "C"
import "unsafe"

func g346PlayerMakeDefItems(a1 unsafe.Pointer, a2, a3 int32) int8 {
	return int8(C.nox_xxx_playerMakeDefItems_4EF7D0(C.int(uintptr(a1)), C.int(a2), C.int(a3)))
}

func g346UnitInitPlayer(a1 unsafe.Pointer) int8 {
	return int8(C.nox_xxx_unitInitPlayer_4EFE80((*C.nox_object_t)(a1)))
}

func g346Sub4EFF10(a1 unsafe.Pointer) int32 {
	return int32(C.sub_4EFF10(C.int(uintptr(a1))))
}

func g346ActivateMarker(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_server_rewardgen_activateMarker_4F0720(C.int(uintptr(a1)), C.uint(a2)))
}

func g346RewardSpellBook(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_rewardSpellBook_4F09F0(C.int(uintptr(a1)), C.uint(a2)))
}

func g346PickRandomSlots(a1 uint32) int32 {
	return int32(C.nox_server_rewardGen_pickRandomSlots_4F0B60(C.uint(a1)))
}

func g346RewardFieldGuide(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_rewardFieldGuide_4F0D20(C.int(uintptr(a1)), C.uint(a2)))
}
