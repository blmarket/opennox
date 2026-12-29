package legacy

import "unsafe"

func g348RewardMakePotion(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_rewardMakePotion_4F1C40(int32(uintptr(a1)), uint32(a2)))
}

func g348CreateGem(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_createGem_4F1D30(int32(uintptr(a1)), uint32(a2)))
}

func g348CreateGem2(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_createGem2_4F1F00(int32(uintptr(a1)), uint32(a2)))
}

func g348Sub4F2110() {
	sub_4F2110()
}

func g348Sub4F2210() int32 {
	return int32(sub_4F2210())
}

func g348Sub4F2C30(a1 unsafe.Pointer) int32 {
	return int32(sub_4F2C30(int32(uintptr(a1))))
}

func g348PlayerTryEquip(a1, item unsafe.Pointer) int32 {
	return int32(nox_xxx_playerTryEquip_4F2F70((*nox_object_t)(a1), (*nox_object_t)(item)))
}

func g348PlayerTryDequip(a1, item unsafe.Pointer) int32 {
	return int32(nox_xxx_playerTryDequip_4F2FB0((*nox_object_t)(a1), (*nox_object_t)(item)))
}

func g348Sub4F3400(a1, a2 unsafe.Pointer, a3 int32) int32 {
	return int32(sub_4F3400(int32(uintptr(a1)), int32(uintptr(a2)), int32(a3)))
}

func g348PickupTreasure(a1, a2 unsafe.Pointer, a3 int32) int32 {
	return int32(nox_xxx_pickupTreasure_4F3580(int32(uintptr(a1)), int32(uintptr(a2)), int32(a3)))
}

func g348PickupAmmo(a1, item unsafe.Pointer, a3, a4 int32) int32 {
	return int32(nox_xxx_pickupAmmo_4F3B00(int32(uintptr(a1)), (*nox_object_t)(item), int32(a3), int32(a4)))
}

func g348GetDword1568280() uint32  { return uint32(dword_5d4594_1568280) }
func g348SetDword1568280(v uint32) { dword_5d4594_1568280 = uint32(v) }
func g348GetDword1568288() uint32  { return uint32(dword_5d4594_1568288) }
func g348SetDword1568288(v uint32) { dword_5d4594_1568288 = uint32(v) }
