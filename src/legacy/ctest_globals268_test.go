package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

var ctest268Dmg549E70 = server.NewDamage("sub_549E70", func(obj, _, _ *server.Object, _ int, _ object.DamageType) int {
	return int(sub_549E70(obj))
})

// ctest wrappers for Batch 268 functions in GAME4_3.c.

func ctestvar_dword_5d4594_2489160() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_2489160), int(unsafe.Sizeof(dword_5d4594_2489160))
}

func ctest268Fn549E70() uint32 {
	return uint32(uintptr(unsafe.Pointer(ctest268Dmg549E70)))
}

func ctest_nox_xxx_updateWaterBarrel_53CB90(a1 int32) {
	nox_xxx_updateWaterBarrel_53CB90(a1)
}

func ctest_nox_xxx_waterBarrel_53CC30(a1 *float32, a2 *types.Pointf) {
	nox_xxx_waterBarrel_53CC30(a1, a2)
}

func ctest_nox_xxx_updateMoonglow_53D270(a1 int32) {
	nox_xxx_updateMoonglow_53D270(a1)
}

func ctest_nox_xxx_updateTelekinesis_53D330(a1 int32) {
	nox_xxx_updateTelekinesis_53D330(a1)
}

func ctest_nox_xxx_updateFist_53D400(a1 int32) {
	nox_xxx_updateFist_53D400(a1)
}

func ctest_nox_xxx_updateFlameCleanse_53D510(a1 int32) {
	nox_xxx_updateFlameCleanse_53D510(a1)
}

func ctest_nox_xxx_updateToxicCloud_53D850(a1 int32) {
	nox_xxx_updateToxicCloud_53D850(a1)
}

func ctest_sub_53D8C0(a1, a2 int32) {
	sub_53D8C0(a1, a2)
}

func ctest_nox_xxx_updateSmallToxicCloud_53D960(a1 int32) {
	nox_xxx_updateSmallToxicCloud_53D960(a1)
}

func ctest_nox_xxx_toxicCloudPoison_53D9D0(a1, a2 int32) {
	nox_xxx_toxicCloudPoison_53D9D0(a1, a2)
}

func ctest_nox_xxx_updateFlag_53DDF0(a1 int32) int32 {
	return nox_xxx_updateFlag_53DDF0(a1)
}

func ctest_nox_xxx_updateCrown_53E1D0(a1 int32) {
	nox_xxx_updateCrown_53E1D0(a1)
}

func ctest_nox_xxx_recalculateArmorVal_53E300(a1 *server.Object) int32 {
	return nox_xxx_recalculateArmorVal_53E300(a1)
}

func ctest_sub_53F930(a1, a2 int32) int32 {
	return sub_53F930(a1, a2)
}

func ctest_nox_xxx_useSpellReward_53F9E0(a1, a2 int32) int32 {
	return nox_xxx_useSpellReward_53F9E0(a1, a2)
}

func ctest_nox_xxx_useAbilityReward_53FAE0(a1, a2 int32) int32 {
	return nox_xxx_useAbilityReward_53FAE0(a1, a2)
}

func ctest_nox_xxx_createCorpse_53FCA0() {
	nox_xxx_createCorpse_53FCA0()
}

func ctest_nox_xxx_mobHealSomeone_5411A0(a3p *nox_object_t) int32 {
	return nox_xxx_mobHealSomeone_5411A0(a3p)
}

func ctest_nox_xxx_mobMayHealThis_5412A0(a1 *float32, a2 int32) {
	nox_xxx_mobMayHealThis_5412A0(a1, a2)
}

func ctest_nox_xxx_tileSubtile_544310(a1 *float32) int32 {
	return nox_xxx_tileSubtile_544310((*float2)(unsafe.Pointer(a1)))
}

func ctest_nox_xxx_mobActionMoveTo_5443F0(a1 int32) int8 {
	return nox_xxx_mobActionMoveTo_5443F0(a1)
}

func ctest_nox_xxx_mobActionMoveToFar_5445C0(a1 *int32) int8 {
	return nox_xxx_mobActionMoveToFar_5445C0(a1)
}

func ctest_nox_xxx_mobActionDodge_544640(a1 int32) {
	nox_xxx_mobActionDodge_544640(a1)
}

func ctest_sub_544950(a1 int32) int8 {
	return sub_544950(a1)
}

func ctest_nox_xxx_mobSearchEdible_544A00(a1 *nox_object_t, a2 float32) int32 {
	return nox_xxx_mobSearchEdible_544A00(a1, a2)
}

func ctest_nox_xxx_mobSearchEdible2_544A40(a1, a2 int32) {
	nox_xxx_mobSearchEdible2_544A40(a1, a2)
}

func ctest_nox_xxx_mobActionPickupObject_544B90(a1 int32) int8 {
	return nox_xxx_mobActionPickupObject_544B90(a1)
}

func ctest_nox_xxx_zombieBurnDeleteCheck_544CA0(a1 *uint32) {
	nox_xxx_zombieBurnDeleteCheck_544CA0(a1)
}

func ctest_nox_xxx_zombieBurnDelete_544CE0(a1 *uint32) {
	nox_xxx_zombieBurnDelete_544CE0(a1)
}

func ctest_nox_xxx_mobActionDead2_544EC0(a1 int32) {
	nox_xxx_mobActionDead2_544EC0(a1)
}
