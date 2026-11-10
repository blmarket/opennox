package legacy

/*
#include "defs.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"

extern uint32_t dword_5d4594_2491592;
extern uint32_t dword_5d4594_1049844;
*/
import "C"
import "unsafe"

func ctestvar_dword_5d4594_2491592() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_2491592), int(unsafe.Sizeof(C.dword_5d4594_2491592))
}

func ctestvar_dword_5d4594_1049844() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1049844), int(unsafe.Sizeof(C.dword_5d4594_1049844))
}

func ctest_sub_534440(a1 int32) int32 {
	return int32(C.sub_534440(C.int(a1)))
}

func ctest_sub_534470(a1 int32) float64 {
	return float64(C.sub_534470(C.int(a1)))
}

func ctest_nox_xxx_mobActionRandomWalk_545020(a1 int32) int8 {
	return int8(C.nox_xxx_mobActionRandomWalk_545020(C.int(a1)))
}

func ctest_sub_545090(a1 int32) int32 {
	return int32(C.sub_545090(C.int(a1)))
}

func ctest_nox_xxx_monsterCanResumeAttack_545520(a1 int32) int32 {
	return int32(C.nox_xxx_monsterCanResumeAttack_545520(C.int(a1)))
}

func ctest_nox_xxx_strikeOgre_549220(a1 float32) int32 {
	return int32(C.nox_xxx_strikeOgre_549220(C.float(a1)))
}

func ctest_nox_xxx_monsterPickMeleeTarget_549440(a3, a2 int32) int32 {
	return int32(C.nox_xxx_monsterPickMeleeTarget_549440(C.int(a3), C.int(a2)))
}

func ctest_nox_xxx_strikeStoneGolem_5497E0(a1 float32) int32 {
	return int32(C.nox_xxx_strikeStoneGolem_5497E0(C.float(a1)))
}

func ctest_nox_xxx_sendEquakeAfterGolem_549800(a1 float32) int32 {
	return int32(C.nox_xxx_sendEquakeAfterGolem_549800(C.float(a1)))
}

func ctest_nox_xxx_strikeMechGolem_549960(a1 float32) int32 {
	return int32(C.nox_xxx_strikeMechGolem_549960(C.float(a1)))
}

func ctest_sub_549E00(a1 int32) int32 {
	return int32(C.sub_549E00(C.int(a1)))
}

func ctest_sub_549E70(a1 int32) int32 {
	return int32(C.sub_549E70(C.int(a1)))
}

func ctest_sub_54A250(a1 int32) int32 {
	return int32(C.sub_54A250(C.int(a1)))
}

func ctest_nox_xxx_findObjectAtCursor_54AF40(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_findObjectAtCursor_54AF40((*C.nox_object_t)(a1)))
}

func ctest_nox_xxx_dieGameBall_54E620(a1 int32) int32 {
	return int32(C.nox_xxx_dieGameBall_54E620(C.int(a1)))
}

func ctest_sub_54E810(a1 int32, a2 unsafe.Pointer, a3 int32) int32 {
	return int32(C.sub_54E810(C.int(a1), (*C.float2)(a2), C.int(a3)))
}

func ctest_sub_54EF00(a3 unsafe.Pointer) int32 {
	return int32(C.sub_54EF00((*C.float)(a3)))
}

func ctest_sub_54FBF0(a3 int32) int32 {
	return int32(C.sub_54FBF0(C.int(a3)))
}

func ctest_sub_550280(a1 int32, a2, a3 float32, a4, a5, a6, a7 int32) int32 {
	return int32(C.sub_550280(C.int(a1), C.float(a2), C.float(a3), C.int(a4), C.int(a5), C.int(a6), C.int(a7)))
}

func ctest_sub_5502F0(a1 unsafe.Pointer, a2, a3 float32, a4, a5 int32, a6, a7 unsafe.Pointer) int32 {
	return int32(C.sub_5502F0((*C.float2)(a1), C.float(a2), C.float(a3), C.int(a4), C.int(a5), (*C.float2)(a6), (*C.float2)(a7)))
}

func ctest_sub_551780(a1 unsafe.Pointer, a2, a3, a4 float32, a5 unsafe.Pointer, a6 int32) int32 {
	return int32(C.sub_551780((*C.float4)(a1), C.float(a2), C.float(a3), C.float(a4), (*C.float2)(a5), C.int(a6)))
}

func ctest_sub_551870(a1 unsafe.Pointer, a2, a3, a4 float32, a5 unsafe.Pointer, a6 int32) int32 {
	return int32(C.sub_551870((*C.float4)(a1), C.float(a2), C.float(a3), C.float(a4), (*C.float2)(a5), C.int(a6)))
}

func ctest_sub_551A90(a1, a2 unsafe.Pointer) int32 {
	return int32(C.sub_551A90((*C.float2)(a1), (*C.float4)(a2)))
}

func ctest_nox_xxx_protect_56F240() int32 {
	return int32(C.nox_xxx_protect_56F240())
}

func ctest_nox_xxx_j_inventoryNameSignInit_467460() int32 {
	return int32(C.nox_xxx_j_inventoryNameSignInit_467460())
}
