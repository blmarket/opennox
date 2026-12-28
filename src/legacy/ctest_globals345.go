package legacy

import "unsafe"

func g345Chest(a1, a2 unsafe.Pointer) {
	nox_xxx_chest_4EDF00(int32(uintptr(a1)), int32(uintptr(a2)))
}

func g345UnitDamageClear(unit unsafe.Pointer, dmg int32) {
	nox_xxx_unitDamageClear_4EE5E0((*nox_object_t)(unit), int32(dmg))
}

func g345ActivatePoison(a1 unsafe.Pointer, a2, a3 int32) int32 {
	return int32(nox_xxx_activatePoison_4EE7E0(int32(uintptr(a1)), int32(a2), int32(a3)))
}

func g345PlayerManaAdd(unit unsafe.Pointer, amount int16) uint16 {
	return uint16(nox_xxx_playerManaAdd_4EEB80((*nox_object_t)(unit), int16(amount)))
}

func g345PlayerManaSub(unit unsafe.Pointer, amount int32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_playerManaSub_4EEBF0(int32(uintptr(unit)), int32(amount)))
}

func g345PlayerManaRefresh(unit unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_playerManaRefresh_4EECF0(int32(uintptr(unit))))
}

func g345AbilGivePlayerAll(a1 unsafe.Pointer, a2 int8, a3 int32) {
	nox_xxx_abilGivePlayerAll_4EED40(int32(uintptr(a1)), int8(a2), int32(a3))
}

func g345PlrReadVals(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(nox_xxx_plrReadVals_4EEDC0((*nox_object_t)(a1), int32(a2)))
}

func g345Sub4EF140(a1 unsafe.Pointer) int32 {
	return int32(sub_4EF140(int32(uintptr(a1))))
}

func g345Sub4EF410(a1 unsafe.Pointer, a2 uint8) {
	sub_4EF410(int32(uintptr(a1)), uint8(a2))
}
