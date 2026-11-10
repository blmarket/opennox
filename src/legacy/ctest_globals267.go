package legacy

/*
#include "defs.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_3.h"
#include "GAME5.h"
*/
import "C"
import "unsafe"

var ctestFuncSub549E70 = unsafe.Pointer(C.sub_549E70)

func ctest_nox_xxx_dropAnkhTradable_4EE370(a1, a2 int32, a3 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_dropAnkhTradable_4EE370(C.int(a1), C.int(a2), (*C.int)(a3)))
}

func ctest_nox_xxx_unitAdjustHP_4EE460(unit unsafe.Pointer, dv int32) {
	C.nox_xxx_unitAdjustHP_4EE460((*C.nox_object_t)(unit), C.int(dv))
}

func ctest_nox_xxx_unitHPsetOnMax_4EE6F0(unit int32) {
	C.nox_xxx_unitHPsetOnMax_4EE6F0(C.int(unit))
}

func ctest_nox_xxx_spellBuffOff_4FF5B0(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(C.nox_xxx_spellBuffOff_4FF5B0((*C.nox_object_t)(a1), C.int(a2)))
}

func ctest_nox_xxx_updateUnitBuffs_4FF620(a1 unsafe.Pointer) {
	C.nox_xxx_updateUnitBuffs_4FF620((*C.nox_object_t)(a1))
}

func ctest_sub_5341D0(a1 int32) int32 {
	return int32(C.sub_5341D0(C.int(a1)))
}

func ctest_nox_xxx_monsterCanMelee_534220(a1 int32) int32 {
	return int32(C.nox_xxx_monsterCanMelee_534220(C.int(a1)))
}

func ctest_nox_xxx_monsterMimicCheckMorph_534950(a1 unsafe.Pointer) {
	C.nox_xxx_monsterMimicCheckMorph_534950((*C.nox_object_t)(a1))
}

func ctest_nox_xxx_mobRaiseZombie_534AB0(a1 int32) uint32 {
	return uint32(C.nox_xxx_mobRaiseZombie_534AB0(C.int(a1)))
}

func ctest_sub_5361B0(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(uintptr(unsafe.Pointer(C.sub_5361B0((*C.char)(a1), C.int(a2)))))
}

func ctest_sub_536260(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(uintptr(unsafe.Pointer(C.sub_536260((*C.char)(a1), C.int(a2)))))
}

func ctest_nox_xxx_traceRay_5374B0(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_traceRay_5374B0((*C.float4)(a1)))
}

func ctest_nox_xxx_updatePush_53B030(a1 int32) {
	C.nox_xxx_updatePush_53B030(C.int(a1))
}

func ctest_nox_xxx_updateElevatorShaft_53B380(a1 int32) int8 {
	return int8(C.nox_xxx_updateElevatorShaft_53B380(C.int(a1)))
}

func ctest_nox_xxx_fnElevatorShaft_53B410(a1, a2 int32) {
	C.nox_xxx_fnElevatorShaft_53B410(C.int(a1), C.int(a2))
}

func ctest_nox_xxx_updateElevator_53B5D0(a1 unsafe.Pointer) {
	C.nox_xxx_updateElevator_53B5D0((*C.uint32_t)(a1))
}

func ctest_nox_xxx_elevatorFn_53B750(a1, a2 int32) {
	C.nox_xxx_elevatorFn_53B750(C.int(a1), C.int(a2))
}

func ctest_nox_xxx_updatePhantomPlayer_53B860(a1 int32) {
	C.nox_xxx_updatePhantomPlayer_53B860(C.int(a1))
}

func ctest_sub_53BD10(a1, a2 int32) {
	C.sub_53BD10(C.int(a1), C.int(a2))
}

func ctest_nox_xxx_updateMagicMissile_53BDA0(a1 int32) int32 {
	return int32(C.nox_xxx_updateMagicMissile_53BDA0(C.int(a1)))
}

func ctest_nox_xxx_updateTeleportPentagram_53BEF0(a1 int32) int32 {
	return int32(C.nox_xxx_updateTeleportPentagram_53BEF0(C.int(a1)))
}

func ctest_nox_xxx_fnPentagramTeleport_53C060(a1 unsafe.Pointer, a2 int32) {
	C.nox_xxx_fnPentagramTeleport_53C060((*C.float)(a1), C.int(a2))
}

func ctest_nox_xxx_updateInvisiblePentagram_53C0C0(a1 int32) int32 {
	return int32(C.nox_xxx_updateInvisiblePentagram_53C0C0(C.int(a1)))
}

func ctest_sub_53C140(a1 unsafe.Pointer, a2 int32) {
	C.sub_53C140((*C.float)(a1), C.int(a2))
}

func ctest_nox_xxx_updateBlow_53C160(a3 int32) {
	C.nox_xxx_updateBlow_53C160(C.int(a3))
}
