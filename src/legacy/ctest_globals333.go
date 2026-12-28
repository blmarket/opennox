package legacy

import "unsafe"

func g333EquipWeaponNPC(a1, a2 unsafe.Pointer) int32 {
	return int32(nox_xxx_equipWeaponNPC_53A030(int32(uintptr(a1)), int32(uintptr(a2))))
}
func g333Sub53A0F0(a1 unsafe.Pointer, a2, a3 int32) {
	sub_53A0F0(int32(uintptr(a1)), int32(a2), int32(a3))
}
func g333PlayerDequipWeapon(a1, item unsafe.Pointer, a3, a4 int32) int32 {
	return int32(nox_xxx_playerDequipWeapon_53A140((*uint32)(a1), (*nox_object_t)(item), int32(a3), int32(a4)))
}
func g333NPCEquipWeapon(a1, item unsafe.Pointer) int32 {
	return int32(nox_xxx_NPCEquipWeapon_53A2C0(int32(uintptr(a1)), (*nox_object_t)(item)))
}
func g333Sub53A3D0(a1 unsafe.Pointer) {
	sub_53A3D0((*uint32)(a1))
}
func g333PlayerEquipWeapon(a1, item unsafe.Pointer, a3, a4 int32) int32 {
	return int32(nox_xxx_playerEquipWeapon_53A420((*uint32)(a1), (*nox_object_t)(item), int32(a3), int32(a4)))
}
func g333Sub53A680(a1 unsafe.Pointer) int32 {
	return int32(sub_53A680(int32(uintptr(a1))))
}
func g333Sub53A720(a1, item unsafe.Pointer, a3, a4 int32) int32 {
	return int32(sub_53A720(int32(uintptr(a1)), (*nox_object_t)(item), int32(a3), int32(a4)))
}
func g333OblivionPickup(a1, item unsafe.Pointer, a3, a4 int32) int32 {
	return int32(nox_xxx_sendMsgOblivionPickup_53A9C0(int32(uintptr(a1)), (*nox_object_t)(item), int32(a3), int32(a4)))
}
func g333DropWeapon(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(nox_xxx_dropWeapon_53AB10(int32(uintptr(a1)), (*uint32)(a2), (*int32)(a3)))
}
