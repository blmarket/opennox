package legacy

import "unsafe"

func g336Sub53E3A0(a1, obj unsafe.Pointer) int32 {
	return int32(sub_53E3A0(int32(uintptr(a1)), (*nox_object_t)(obj)))
}
func g336Sub53E430(a1, obj unsafe.Pointer, a3, a4 int32) int32 {
	return int32(sub_53E430((*uint32)(a1), (*nox_object_t)(obj), int32(a3), int32(a4)))
}
func g336NPCEquipArmor(a1, a2 unsafe.Pointer) int32 {
	return int32(nox_xxx_NPCEquipArmor_53E520(int32(uintptr(a1)), (*uint32)(a2)))
}
func g336Sub53E600(a1 unsafe.Pointer) {
	sub_53E600((*uint32)(a1))
}
func g336PlayerEquipArmor(a1, item unsafe.Pointer, a3, a4 int32) int32 {
	return int32(nox_xxx_playerEquipArmor_53E650((*uint32)(a1), (*nox_object_t)(item), int32(a3), int32(a4)))
}
func g336PickupArmor(a1, a2 unsafe.Pointer, a3, a4 int32) int32 {
	return int32(nox_xxx_pickupArmor_53E7F0(int32(uintptr(a1)), int32(uintptr(a2)), int32(a3), int32(a4)))
}
func g336DropArmor(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(nox_xxx_dropArmor_53EB70(int32(uintptr(a1)), (*uint32)(a2), (*int32)(a3)))
}
