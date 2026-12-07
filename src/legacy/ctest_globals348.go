package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME3_3.h"

extern uint32_t dword_5d4594_1568280;
extern uint32_t dword_5d4594_1568288;
*/
import "C"
import "unsafe"

func g348RewardMakePotion(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_rewardMakePotion_4F1C40(C.int(uintptr(a1)), C.uint(a2)))
}

func g348CreateGem(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_createGem_4F1D30(C.int(uintptr(a1)), C.uint(a2)))
}

func g348CreateGem2(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_createGem2_4F1F00(C.int(uintptr(a1)), C.uint(a2)))
}

func g348Sub4F2110() {
	C.sub_4F2110()
}

func g348Sub4F2210() int32 {
	return int32(C.sub_4F2210())
}

func g348Sub4F2C30(a1 unsafe.Pointer) int32 {
	return int32(C.sub_4F2C30(C.int(uintptr(a1))))
}

func g348PlayerTryEquip(a1, item unsafe.Pointer) int32 {
	return int32(C.nox_xxx_playerTryEquip_4F2F70((*C.nox_object_t)(a1), (*C.nox_object_t)(item)))
}

func g348PlayerTryDequip(a1, item unsafe.Pointer) int32 {
	return int32(C.nox_xxx_playerTryDequip_4F2FB0((*C.nox_object_t)(a1), (*C.nox_object_t)(item)))
}

func g348Sub4F3400(a1, a2 unsafe.Pointer, a3 int32) int32 {
	return int32(C.sub_4F3400(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(a3)))
}

func g348PickupTreasure(a1, a2 unsafe.Pointer, a3 int32) int32 {
	return int32(C.nox_xxx_pickupTreasure_4F3580(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(a3)))
}

func g348PickupAmmo(a1, item unsafe.Pointer, a3, a4 int32) int32 {
	return int32(C.nox_xxx_pickupAmmo_4F3B00(C.int(uintptr(a1)), (*C.nox_object_t)(item), C.int(a3), C.int(a4)))
}

func g348GetDword1568280() uint32    { return uint32(C.dword_5d4594_1568280) }
func g348SetDword1568280(v uint32)   { C.dword_5d4594_1568280 = C.uint32_t(v) }
func g348GetDword1568288() uint32    { return uint32(C.dword_5d4594_1568288) }
func g348SetDword1568288(v uint32)   { C.dword_5d4594_1568288 = C.uint32_t(v) }
