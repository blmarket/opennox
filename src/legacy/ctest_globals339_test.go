package legacy

import "unsafe"

func g339Sub4E22A0(a1, a2, a3 unsafe.Pointer, a4 int32, a5 float32, a6 int32) int32 {
	return int32(sub_4E22A0(int32(uintptr(a1)), int32(uintptr(a2)), int32(uintptr(a3)), int32(a4), float32(a5), int32(a6)))
}
func g339Sub4E23C0(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(sub_4E23C0(int32(uintptr(a1)), int32(uintptr(a2)), int32(uintptr(a3)), int32(a4), int32(a5)))
}
func g339Sub4E24B0(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(sub_4E24B0(int32(uintptr(a1)), int32(uintptr(a2)), int32(uintptr(a3)), int32(a4), int32(a5)))
}
func g339Sub4E24E0(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(sub_4E24E0(int32(uintptr(a1)), int32(uintptr(a2)), int32(uintptr(a3)), int32(a4), int32(a5)))
}
func g339DamageFlammable(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(nox_xxx_damageFlammable_4E2520(int32(uintptr(a1)), int32(uintptr(a2)), int32(uintptr(a3)), int32(a4), int32(a5)))
}
func g339DamageBlackPowder(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(nox_xxx_damageBlackPowder_4E2560(int32(uintptr(a1)), int32(uintptr(a2)), int32(uintptr(a3)), int32(a4), int32(a5)))
}
func g339DamageMonsterGen(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(nox_xxx_damageMonsterGen_4E27D0(int32(uintptr(a1)), int32(uintptr(a2)), int32(uintptr(a3)), int32(a4), int32(a5)))
}
func g339Sub4E3DD0() int16 {
	return int16(sub_4E3DD0())
}
func g339Sub4E41B0(path *byte) int32 {
	return int32(sub_4E41B0((*int8)(unsafe.Pointer(path))))
}
func g339Sub4E43F0(path *byte) uintptr {
	return uintptr(unsafe.Pointer(sub_4E43F0((*int8)(unsafe.Pointer(path)))))
}
func g339UnitSetHP(obj unsafe.Pointer, amount uint16) int32 {
	return int32(nox_xxx_unitSetHP_4E4560((*nox_object_t)(obj), uint16(amount)))
}
func g339SetUnitBuffFlags(a1 unsafe.Pointer, a2 int32) uintptr {
	return uintptr(unsafe.Pointer(nox_xxx_setUnitBuffFlags_4E48F0(int32(uintptr(a1)), int32(a2))))
}
