package legacy

/*
#include <stdint.h>
#include "defs.h"
*/
import "C"
import "unsafe"

func g345Chest(a1, a2 unsafe.Pointer) {
	nox_xxx_chest_4EDF00(C.int(uintptr(a1)), C.int(uintptr(a2)))
}

func g345UnitDamageClear(unit unsafe.Pointer, dmg int32) {
	nox_xxx_unitDamageClear_4EE5E0((*C.nox_object_t)(unit), C.int(dmg))
}

func g345ActivatePoison(a1 unsafe.Pointer, a2, a3 int32) int32 {
	return int32(nox_xxx_activatePoison_4EE7E0(C.int(uintptr(a1)), C.int(a2), C.int(a3)))
}

func g345PlayerManaAdd(unit unsafe.Pointer, amount int16) uint16 {
	return uint16(nox_xxx_playerManaAdd_4EEB80((*C.nox_object_t)(unit), C.short(amount)))
}

func g345PlayerManaSub(unit unsafe.Pointer, amount int32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_playerManaSub_4EEBF0(C.int(uintptr(unit)), C.int(amount)))
}

func g345PlayerManaRefresh(unit unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_playerManaRefresh_4EECF0(C.int(uintptr(unit))))
}

func g345AbilGivePlayerAll(a1 unsafe.Pointer, a2 int8, a3 int32) {
	nox_xxx_abilGivePlayerAll_4EED40(C.int(uintptr(a1)), C.char(a2), C.int(a3))
}

func g345PlrReadVals(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(nox_xxx_plrReadVals_4EEDC0((*C.nox_object_t)(a1), C.int(a2)))
}

func g345Sub4EF140(a1 unsafe.Pointer) int32 {
	return int32(sub_4EF140(C.int(uintptr(a1))))
}

func g345Sub4EF410(a1 unsafe.Pointer, a2 uint8) {
	sub_4EF410(C.int(uintptr(a1)), C.uchar(a2))
}
