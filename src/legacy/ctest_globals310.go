package legacy

/*
#include "GAME3_2.h"
*/
import "C"
import "unsafe"

func ctest_nox_xxx_playerIncrementElimDeath_4D8D40(a1 uintptr) {
	nox_xxx_playerIncrementElimDeath_4D8D40(C.int(a1))
}

func ctest_nox_xxx_playerReportAnything_4D9900(a1 uintptr) {
	nox_xxx_playerReportAnything_4D9900(C.int(a1))
}

func ctest_nox_xxx_gameServerReadyMB_4DD180(a1 int32) uintptr {
	return uintptr(unsafe.Pointer(nox_xxx_gameServerReadyMB_4DD180(C.int(a1))))
}

func ctest_sub_4DF3C0(pl unsafe.Pointer) {
	sub_4DF3C0((*C.nox_playerInfo)(pl))
}

func ctest_nox_xxx_effectRegeneration_4E01D0(a1, a2 uintptr) {
	nox_xxx_effectRegeneration_4E01D0(C.int(a1), C.int(a2))
}

func ctest_nox_xxx_stunEffect_4E04D0(a1, a2, a3, a4 uintptr) {
	nox_xxx_stunEffect_4E04D0(C.int(a1), C.int(a2), C.int(a3), C.int(a4))
}

func ctest_nox_xxx_confuseEffect_4E0670(a1, a2, a3, a4 uintptr) {
	nox_xxx_confuseEffect_4E0670(C.int(a1), C.int(a2), C.int(a3), C.int(a4))
}

func ctest_nox_xxx_lightngEffect_4E06F0(a1, a2, a3, a4 uintptr) {
	nox_xxx_lightngEffect_4E06F0(C.int(a1), C.int(a2), C.int(a3), C.int(a4))
}

func ctest_nox_xxx_drainMEffect_4E0740(a1, a2, a3, a4 uintptr, a5 *int32) {
	nox_xxx_drainMEffect_4E0740(C.int(a1), C.int(a2), C.int(a3), C.int(a4), (*C.int)(unsafe.Pointer(a5)))
}

func ctest_nox_xxx_vampirismEffect_4E07C0(a1, a2, a3, a4 uintptr, a5 *int32) {
	nox_xxx_vampirismEffect_4E07C0(C.int(a1), C.int(a2), C.int(a3), C.int(a4), (*C.int)(unsafe.Pointer(a5)))
}

func ctest_nox_xxx_poisonEffect_4E0850(a1, a2, a3, a4 uintptr) {
	nox_xxx_poisonEffect_4E0850(C.int(a1), C.int(a2), C.int(a3), C.int(a4))
}

func ctest_nox_xxx_sympathyEffect_4E08E0(a1, a2, a3, a4 uintptr, a5 *int32) {
	nox_xxx_sympathyEffect_4E08E0(C.int(a1), C.int(a2), C.int(a3), C.int(a4), (*C.int)(unsafe.Pointer(a5)))
}

func ctest_nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3 uintptr, a4, a5 int32) int32 {
	return int32(nox_xxx_damageDefaultProc_4E0B30(C.int(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5)))
}

func ctest_nox_xxx_gameballOnPlayerDamage_4E1230(a1, a2 uintptr, a3 int32) {
	nox_xxx_gameballOnPlayerDamage_4E1230(C.int(a1), C.int(a2), C.int(a3))
}

func ctest_sub_4E14B0(a1, a2, a3 uintptr, a4, a5 int32) int32 {
	return int32(sub_4E14B0(C.int(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5)))
}

func ctest_nox_xxx_damageArmor_4E1500(a1, a2, a3 uintptr, a4, a5 int32) int32 {
	return int32(nox_xxx_damageArmor_4E1500(C.int(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5)))
}
