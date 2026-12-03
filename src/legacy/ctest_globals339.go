package legacy

/*
#include "defs.h"
#include "GAME3_3.h"
*/
import "C"
import "unsafe"

func g339Sub4E22A0(a1, a2, a3 unsafe.Pointer, a4 int32, a5 float32, a6 int32) int32 {
	return int32(C.sub_4E22A0(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(uintptr(a3)), C.int(a4), C.float(a5), C.int(a6)))
}
func g339Sub4E23C0(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(C.sub_4E23C0(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(uintptr(a3)), C.int(a4), C.int(a5)))
}
func g339Sub4E24B0(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(C.sub_4E24B0(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(uintptr(a3)), C.int(a4), C.int(a5)))
}
func g339Sub4E24E0(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(C.sub_4E24E0(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(uintptr(a3)), C.int(a4), C.int(a5)))
}
func g339DamageFlammable(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(C.nox_xxx_damageFlammable_4E2520(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(uintptr(a3)), C.int(a4), C.int(a5)))
}
func g339DamageBlackPowder(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(C.nox_xxx_damageBlackPowder_4E2560(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(uintptr(a3)), C.int(a4), C.int(a5)))
}
func g339DamageMonsterGen(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(C.nox_xxx_damageMonsterGen_4E27D0(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(uintptr(a3)), C.int(a4), C.int(a5)))
}
func g339Sub4E3DD0() int16 {
	return int16(C.sub_4E3DD0())
}
func g339Sub4E41B0(path *byte) int32 {
	return int32(C.sub_4E41B0((*C.char)(unsafe.Pointer(path))))
}
func g339Sub4E43F0(path *byte) uintptr {
	return uintptr(unsafe.Pointer(C.sub_4E43F0((*C.char)(unsafe.Pointer(path)))))
}
func g339UnitSetHP(obj unsafe.Pointer, amount uint16) int32 {
	return int32(C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(obj), C.ushort(amount)))
}
func g339SetUnitBuffFlags(a1 unsafe.Pointer, a2 int32) uintptr {
	return uintptr(unsafe.Pointer(C.nox_xxx_setUnitBuffFlags_4E48F0(C.int(uintptr(a1)), C.int(a2))))
}
