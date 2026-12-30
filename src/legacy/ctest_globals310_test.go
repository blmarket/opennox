package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

func ctest_nox_xxx_playerIncrementElimDeath_4D8D40(a1 *server.Object) {
	nox_xxx_playerIncrementElimDeath_4D8D40(a1)
}

func ctest_nox_xxx_playerReportAnything_4D9900(a1 uintptr) {
	nox_xxx_playerReportAnything_4D9900(int32(a1))
}

func ctest_nox_xxx_gameServerReadyMB_4DD180(a1 int32) uintptr {
	return uintptr(unsafe.Pointer(nox_xxx_gameServerReadyMB_4DD180(int32(a1))))
}

func ctest_sub_4DF3C0(pl *nox_playerInfo) {
	sub_4DF3C0(pl)
}

func ctest_nox_xxx_effectRegeneration_4E01D0(a1 *server.ModifierEff, a2 *server.Object) {
	nox_xxx_effectRegeneration_4E01D0(a1, a2)
}

func ctest_nox_xxx_stunEffect_4E04D0(a1 *server.ModifierEff, a2 uintptr, a3 uintptr, a4 uintptr) {
	nox_xxx_stunEffect_4E04D0(a1, int32(a2), int32(a3), int32(a4))
}

func ctest_nox_xxx_confuseEffect_4E0670(a1 *server.ModifierEff, a2 uintptr, a3 uintptr, a4 uintptr) {
	nox_xxx_confuseEffect_4E0670(a1, int32(a2), int32(a3), int32(a4))
}

func ctest_nox_xxx_lightngEffect_4E06F0(a1 *server.ModifierEff, a2 uintptr, a3 uintptr, a4 uintptr) {
	nox_xxx_lightngEffect_4E06F0(a1, int32(a2), int32(a3), int32(a4))
}

func ctest_nox_xxx_drainMEffect_4E0740(a1 *server.ModifierEff, a2 uintptr, a3 *nox_object_t, a4 uintptr, a5 *int32) {
	nox_xxx_drainMEffect_4E0740(a1, int32(a2), a3, int32(a4), (*int32)(unsafe.Pointer(a5)))
}

func ctest_nox_xxx_vampirismEffect_4E07C0(a1 *server.ModifierEff, a2 uintptr, a3 *nox_object_t, a4 *server.Object, a5 *int32) {
	nox_xxx_vampirismEffect_4E07C0(a1, int32(a2), a3, a4, (*int32)(unsafe.Pointer(a5)))
}

func ctest_nox_xxx_poisonEffect_4E0850(a1 *server.ModifierEff, a2 uintptr, a3 *server.Object, a4 uintptr) {
	nox_xxx_poisonEffect_4E0850(a1, int32(a2), a3, int32(a4))
}

func ctest_nox_xxx_sympathyEffect_4E08E0(a1 *server.ModifierEff, a2 uintptr, a3 *nox_object_t, a4 uintptr, a5 *int32) {
	nox_xxx_sympathyEffect_4E08E0(a1, int32(a2), a3, int32(a4), (*int32)(unsafe.Pointer(a5)))
}

func ctest_nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3 uintptr, a4, a5 int32) int32 {
	return int32(nox_xxx_damageDefaultProc_4E0B30(int32(a1), int32(a2), int32(a3), int32(a4), int32(a5)))
}

func ctest_nox_xxx_gameballOnPlayerDamage_4E1230(a1 *server.Object, a2 uintptr, a3 int32) {
	nox_xxx_gameballOnPlayerDamage_4E1230(a1, int32(a2), int32(a3))
}

func ctest_sub_4E14B0(a1, a2, a3 uintptr, a4, a5 int32) int32 {
	return int32(sub_4E14B0(int32(a1), int32(a2), int32(a3), int32(a4), int32(a5)))
}

func ctest_nox_xxx_damageArmor_4E1500(a1, a2, a3 uintptr, a4, a5 int32) int32 {
	return int32(nox_xxx_damageArmor_4E1500(int32(a1), int32(a2), int32(a3), int32(a4), int32(a5)))
}
