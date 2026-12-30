package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

// ctest wrappers for Batch 269 functions in GAME5.c.

func ctest_nox_xxx_mobActionConfuse_545140(a1 int32) int8 {
	return nox_xxx_mobActionConfuse_545140(a1)
}

func ctest_nox_xxx_mobActionRetreat_545440(a1 int32) int8 {
	return nox_xxx_mobActionRetreat_545440(a1)
}

func ctest_sub_545580(a1 int32) int32 {
	return sub_545580(a1)
}

func ctest_nox_xxx_mobRetreatCheckEdibles_5455E0(a1 *nox_object_t) *int32 {
	return nox_xxx_mobRetreatCheckEdibles_5455E0(a1)
}

func ctest_sub_5456D0(a1 int32) {
	sub_5456D0(a1)
}

func ctest_nox_xxx_mobActionEscort_546430(a1 *int32) int8 {
	return nox_xxx_mobActionEscort_546430(a1)
}

func ctest_sub_5466F0(a1 *nox_object_t) int32 {
	return sub_5466F0(a1)
}

func ctest_nox_xxx_mobAction_5469B0(a1 *nox_object_t) {
	nox_xxx_mobAction_5469B0(a1)
}

func ctest_nox_xxx_monsterCheckDodgeables_547C50(a1 int32) int32 {
	return nox_xxx_monsterCheckDodgeables_547C50(a1)
}

func ctest_sub_547DB0(a1 *server.Object, a2 *float2) int32 {
	return sub_547DB0(a1, a2)
}

func ctest_nox_xxx_collSysAddCollision_548630(a1 int32, a2 uint32, a3 *float2) {
	nox_xxx_collSysAddCollision_548630(a1, a2, a3)
}

func ctest_nox_xxx_collide_548740() {
	nox_xxx_collide_548740()
}

func ctest_sub_548B60() {
	sub_548B60()
}

func ctest_nox_xxx_monsterLoadStrikeFn_549040(a1 *nox_monsterDef_t, a2 *byte) int32 {
	return nox_xxx_monsterLoadStrikeFn_549040(a1, (*int8)(unsafe.Pointer(a2)))
}

func ctest_nox_xxx_monsterLoadDieFn_5490E0(a1 *nox_monsterDef_t, a2 *byte) int32 {
	return nox_xxx_monsterLoadDieFn_5490E0(a1, (*int8)(unsafe.Pointer(a2)))
}

func ctest_nox_xxx_monsterLoadDeadFn_549180(a1 *nox_monsterDef_t, a2 *byte) int32 {
	return nox_xxx_monsterLoadDeadFn_549180(a1, (*int8)(unsafe.Pointer(a2)))
}

func ctest_sub_549270(a1, a2 int32) {
	sub_549270(a1, a2)
}

func ctest_nox_xxx_strikeMonsterDefault_549380(a1 unsafe.Pointer) int32 {
	return nox_xxx_strikeMonsterDefault_549380(a1)
}

func ctest_sub_54A950(a1 *server.Object) int32 {
	return sub_54A950(a1)
}

func ctest_nox_xxx_strikeScorpion_5495B0(a1 unsafe.Pointer) int32 {
	return nox_xxx_strikeScorpion_5495B0(a1)
}

func ctest_sub_549690(a1 *server.Object, a2 int32) int32 {
	return sub_549690(a1, a2)
}

func ctest_nox_xxx_strikeVileZombie_549700(a1 unsafe.Pointer) int32 {
	return nox_xxx_strikeVileZombie_549700(a1)
}

func ctest_nox_xxx_monsterAttackAreaDamage_549860(a1 int32, a2 unsafe.Pointer) {
	nox_xxx_monsterAttackAreaDamage_549860(a1, a2)
}

func ctest_nox_xxx_strikeWasp_549980(a1 unsafe.Pointer) int32 {
	return nox_xxx_strikeWasp_549980(a1)
}

func ctest_nox_xxx_strikeGhost_549A60(a1 unsafe.Pointer) int32 {
	return nox_xxx_strikeGhost_549A60(a1)
}

func ctest_nox_xxx_strikeSpider_549BC0(a1 unsafe.Pointer) int32 {
	return nox_xxx_strikeSpider_549BC0(a1)
}

func ctest_nox_xxx_strikeSpittingSpider_549CA0(a1 unsafe.Pointer) int32 {
	return nox_xxx_strikeSpittingSpider_549CA0(a1)
}

func ctest_sub_549D80(a1 int32) int32 {
	return sub_549D80(a1)
}

func ctest_sub_54A850(a1 *server.Object) int32 {
	return sub_54A850(a1)
}

func ctest_sub_54A900(a1 *server.Object) int32 {
	return sub_54A900(a1)
}
