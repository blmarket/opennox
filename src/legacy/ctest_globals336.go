package legacy

/*
#include "defs.h"
#include "GAME4_3.h"
*/
import "C"
import "unsafe"

func g336Sub53E3A0(a1, obj unsafe.Pointer) int32 {
	return int32(C.sub_53E3A0(C.int(uintptr(a1)), (*C.nox_object_t)(obj)))
}
func g336Sub53E430(a1, obj unsafe.Pointer, a3, a4 int32) int32 {
	return int32(C.sub_53E430((*C.uint32_t)(a1), (*C.nox_object_t)(obj), C.int(a3), C.int(a4)))
}
func g336NPCEquipArmor(a1, a2 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_NPCEquipArmor_53E520(C.int(uintptr(a1)), (*C.uint32_t)(a2)))
}
func g336Sub53E600(a1 unsafe.Pointer) {
	C.sub_53E600((*C.uint32_t)(a1))
}
func g336PlayerEquipArmor(a1, item unsafe.Pointer, a3, a4 int32) int32 {
	return int32(C.nox_xxx_playerEquipArmor_53E650((*C.uint32_t)(a1), (*C.nox_object_t)(item), C.int(a3), C.int(a4)))
}
func g336PickupArmor(a1, a2 unsafe.Pointer, a3, a4 int32) int32 {
	return int32(C.nox_xxx_pickupArmor_53E7F0(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(a3), C.int(a4)))
}
func g336DropArmor(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_dropArmor_53EB70(C.int(uintptr(a1)), (*C.uint32_t)(a2), (*C.int)(a3)))
}
