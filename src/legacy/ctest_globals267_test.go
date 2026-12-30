package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

var ctestFuncSub549E70 = unsafe.Pointer(server.NewCollide("sub_549E70", func(obj, _ *server.Object, _ *types.Pointf) int {
	return int(sub_549E70(obj))
}))

func ctest_nox_xxx_dropAnkhTradable_4EE370(a1 *nox_object_t, a2 *nox_object_t, a3 *float2) int32 {
	return nox_xxx_dropAnkhTradable_4EE370(a1, a2, a3)
}

func ctest_nox_xxx_unitAdjustHP_4EE460(unit *nox_object_t, dv int32) {
	nox_xxx_unitAdjustHP_4EE460(unit, dv)
}

func ctest_nox_xxx_unitHPsetOnMax_4EE6F0(unit int32) {
	nox_xxx_unitHPsetOnMax_4EE6F0(unit)
}

func ctest_nox_xxx_spellBuffOff_4FF5B0(a1 *nox_object_t, a2 int32) int32 {
	return nox_xxx_spellBuffOff_4FF5B0(a1, a2)
}

func ctest_nox_xxx_updateUnitBuffs_4FF620(a1 *nox_object_t) {
	nox_xxx_updateUnitBuffs_4FF620(a1)
}

func ctest_sub_5341D0(a1 *nox_object_t) int32 {
	return sub_5341D0(a1)
}

func ctest_nox_xxx_monsterCanMelee_534220(a1 int32) int32 {
	return nox_xxx_monsterCanMelee_534220(a1)
}

func ctest_nox_xxx_monsterMimicCheckMorph_534950(a1 *nox_object_t) {
	nox_xxx_monsterMimicCheckMorph_534950(a1)
}

func ctest_nox_xxx_mobRaiseZombie_534AB0(a1 int32) uint32 {
	return nox_xxx_mobRaiseZombie_534AB0(a1)
}

func ctest_sub_5361B0(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(uintptr(unsafe.Pointer(sub_5361B0((*int8)(a1), a2))))
}

func ctest_sub_536260(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(uintptr(unsafe.Pointer(sub_536260((*int8)(a1), a2))))
}

func ctest_nox_xxx_traceRay_5374B0(a1 *float4) int32 {
	return nox_xxx_traceRay_5374B0(a1)
}

func ctest_nox_xxx_updatePush_53B030(a1 *server.Object) {
	nox_xxx_updatePush_53B030(a1)
}

func ctest_nox_xxx_updateElevatorShaft_53B380(a1 int32) int8 {
	return nox_xxx_updateElevatorShaft_53B380(a1)
}

func ctest_nox_xxx_fnElevatorShaft_53B410(a1 int32, a2 *server.Object) {
	nox_xxx_fnElevatorShaft_53B410(a1, a2)
}

func ctest_nox_xxx_updateElevator_53B5D0(a1 unsafe.Pointer) {
	nox_xxx_updateElevator_53B5D0((*uint32)(a1))
}

func ctest_nox_xxx_elevatorFn_53B750(a1 int32, a2 *server.Object) {
	nox_xxx_elevatorFn_53B750(a1, a2)
}

func ctest_nox_xxx_updatePhantomPlayer_53B860(a1 int32) {
	nox_xxx_updatePhantomPlayer_53B860(a1)
}

func ctest_sub_53BD10(a1, a2 int32) {
	sub_53BD10(a1, a2)
}

func ctest_nox_xxx_updateMagicMissile_53BDA0(a1 int32) int32 {
	return nox_xxx_updateMagicMissile_53BDA0(a1)
}

func ctest_nox_xxx_updateTeleportPentagram_53BEF0(a1 int32) int32 {
	return nox_xxx_updateTeleportPentagram_53BEF0(a1)
}

func ctest_nox_xxx_fnPentagramTeleport_53C060(a1 unsafe.Pointer, a2 int32) {
	nox_xxx_fnPentagramTeleport_53C060((*float32)(a1), a2)
}

func ctest_nox_xxx_updateInvisiblePentagram_53C0C0(a1 int32) int32 {
	return nox_xxx_updateInvisiblePentagram_53C0C0(a1)
}

func ctest_sub_53C140(a1 unsafe.Pointer, a2 int32) {
	sub_53C140((*float32)(a1), a2)
}

func ctest_nox_xxx_updateBlow_53C160(a3 int32) {
	nox_xxx_updateBlow_53C160(a3)
}
