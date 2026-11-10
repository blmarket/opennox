package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME5.h"
*/
import "C"
import "unsafe"

// ctest wrappers for Batch 269 functions in GAME5.c.

func ctest_nox_xxx_mobActionConfuse_545140(a1 int32) int8 {
	return int8(C.nox_xxx_mobActionConfuse_545140(C.int(a1)))
}

func ctest_nox_xxx_mobActionRetreat_545440(a1 int32) int8 {
	return int8(C.nox_xxx_mobActionRetreat_545440(C.int(a1)))
}

func ctest_sub_545580(a1 int32) int32 {
	return int32(C.sub_545580(C.int(a1)))
}

func ctest_nox_xxx_mobRetreatCheckEdibles_5455E0(a1 int32) *int32 {
	return (*int32)(unsafe.Pointer(C.nox_xxx_mobRetreatCheckEdibles_5455E0(C.int(a1))))
}

func ctest_sub_5456D0(a1 int32) {
	C.sub_5456D0(C.int(a1))
}

func ctest_nox_xxx_mobActionEscort_546430(a1 *int32) int8 {
	return int8(C.nox_xxx_mobActionEscort_546430((*C.int)(unsafe.Pointer(a1))))
}

func ctest_sub_5466F0(a1 *nox_object_t) int32 {
	return int32(C.sub_5466F0(a1))
}

func ctest_nox_xxx_mobAction_5469B0(a1 *nox_object_t) {
	C.nox_xxx_mobAction_5469B0(a1)
}

func ctest_nox_xxx_monsterCheckDodgeables_547C50(a1 int32) int32 {
	return int32(C.nox_xxx_monsterCheckDodgeables_547C50(C.int(a1)))
}

func ctest_sub_547DB0(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(C.sub_547DB0(C.int(a1), (*C.float2)(a2)))
}

func ctest_nox_xxx_collSysAddCollision_548630(a1 int32, a2 uint32, a3 unsafe.Pointer) {
	C.nox_xxx_collSysAddCollision_548630(C.int(a1), C.uint(a2), (*C.float2)(a3))
}

func ctest_nox_xxx_collide_548740() {
	C.nox_xxx_collide_548740()
}

func ctest_sub_548B60() {
	C.sub_548B60()
}

func ctest_nox_xxx_monsterLoadStrikeFn_549040(a1 unsafe.Pointer, a2 *byte) int32 {
	return int32(C.nox_xxx_monsterLoadStrikeFn_549040((*C.nox_monsterDef_t)(a1), (*C.char)(unsafe.Pointer(a2))))
}

func ctest_nox_xxx_monsterLoadDieFn_5490E0(a1 unsafe.Pointer, a2 *byte) int32 {
	return int32(C.nox_xxx_monsterLoadDieFn_5490E0((*C.nox_monsterDef_t)(a1), (*C.char)(unsafe.Pointer(a2))))
}

func ctest_nox_xxx_monsterLoadDeadFn_549180(a1 unsafe.Pointer, a2 *byte) int32 {
	return int32(C.nox_xxx_monsterLoadDeadFn_549180((*C.nox_monsterDef_t)(a1), (*C.char)(unsafe.Pointer(a2))))
}

func ctest_sub_549270(a1, a2 int32) {
	C.sub_549270(C.int(a1), C.int(a2))
}

func ctest_nox_xxx_strikeMonsterDefault_549380(a1 float32) int32 {
	return int32(C.nox_xxx_strikeMonsterDefault_549380(C.float(a1)))
}

func ctest_sub_54A950(a1 int32) int32 {
	return int32(C.sub_54A950(C.int(a1)))
}

func ctest_nox_xxx_strikeScorpion_5495B0(a1 float32) int32 {
	return int32(C.nox_xxx_strikeScorpion_5495B0(C.float(a1)))
}

func ctest_sub_549690(a1, a2 int32) int32 {
	return int32(C.sub_549690(C.int(a1), C.int(a2)))
}

func ctest_nox_xxx_strikeVileZombie_549700(a1 float32) int32 {
	return int32(C.nox_xxx_strikeVileZombie_549700(C.float(a1)))
}

func ctest_nox_xxx_monsterAttackAreaDamage_549860(a1 int32, a2 float32) {
	C.nox_xxx_monsterAttackAreaDamage_549860(C.int(a1), C.float(a2))
}

func ctest_nox_xxx_strikeWasp_549980(a1 float32) int32 {
	return int32(C.nox_xxx_strikeWasp_549980(C.float(a1)))
}

func ctest_nox_xxx_strikeGhost_549A60(a1 float32) int32 {
	return int32(C.nox_xxx_strikeGhost_549A60(C.float(a1)))
}

func ctest_nox_xxx_strikeSpider_549BC0(a1 float32) int32 {
	return int32(C.nox_xxx_strikeSpider_549BC0(C.float(a1)))
}

func ctest_nox_xxx_strikeSpittingSpider_549CA0(a1 float32) int32 {
	return int32(C.nox_xxx_strikeSpittingSpider_549CA0(C.float(a1)))
}

func ctest_sub_549D80(a1 int32) int32 {
	return int32(C.sub_549D80(C.int(a1)))
}

func ctest_sub_54A850(a1 int32) int32 {
	return int32(C.sub_54A850(C.int(a1)))
}

func ctest_sub_54A900(a1 int32) int32 {
	return int32(C.sub_54A900(C.int(a1)))
}
