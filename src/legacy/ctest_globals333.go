package legacy

/*
#include "defs.h"
#include "GAME4_3.h"
*/
import "C"
import "unsafe"

func g333EquipWeaponNPC(a1, a2 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_equipWeaponNPC_53A030(C.int(uintptr(a1)), C.int(uintptr(a2))))
}
func g333Sub53A0F0(a1 unsafe.Pointer, a2, a3 int32) {
	C.sub_53A0F0(C.int(uintptr(a1)), C.int(a2), C.int(a3))
}
func g333PlayerDequipWeapon(a1, item unsafe.Pointer, a3, a4 int32) int32 {
	return int32(C.nox_xxx_playerDequipWeapon_53A140((*C.uint32_t)(a1), (*C.nox_object_t)(item), C.int(a3), C.int(a4)))
}
func g333NPCEquipWeapon(a1, item unsafe.Pointer) int32 {
	return int32(C.nox_xxx_NPCEquipWeapon_53A2C0(C.int(uintptr(a1)), (*C.nox_object_t)(item)))
}
func g333Sub53A3D0(a1 unsafe.Pointer) {
	C.sub_53A3D0((*C.uint32_t)(a1))
}
func g333PlayerEquipWeapon(a1, item unsafe.Pointer, a3, a4 int32) int32 {
	return int32(C.nox_xxx_playerEquipWeapon_53A420((*C.uint32_t)(a1), (*C.nox_object_t)(item), C.int(a3), C.int(a4)))
}
func g333Sub53A680(a1 unsafe.Pointer) int32 {
	return int32(C.sub_53A680(C.int(uintptr(a1))))
}
func g333Sub53A720(a1, item unsafe.Pointer, a3, a4 int32) int32 {
	return int32(C.sub_53A720(C.int(uintptr(a1)), (*C.nox_object_t)(item), C.int(a3), C.int(a4)))
}
func g333OblivionPickup(a1, item unsafe.Pointer, a3, a4 int32) int32 {
	return int32(C.nox_xxx_sendMsgOblivionPickup_53A9C0(C.int(uintptr(a1)), (*C.nox_object_t)(item), C.int(a3), C.int(a4)))
}
func g333DropWeapon(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_dropWeapon_53AB10(C.int(uintptr(a1)), (*C.uint32_t)(a2), (*C.int)(a3)))
}
