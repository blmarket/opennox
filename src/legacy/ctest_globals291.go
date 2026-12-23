package legacy

/*
#include "GAME5.h"
*/
import "C"
import "unsafe"

func ctest_sub_545240(a1 int32, a2 *float32) int8 {
	return int8(sub_545240(C.int(a1), (*C.float)(a2)))
}

func ctest_sub_545340(a1 int32) int8 {
	return int8(sub_545340(C.int(a1)))
}

func ctest_nox_xxx_BuildWaypointPath_547F70(a1 *uint32, a2 int32, a3 *uint32, a4 int32) int32 {
	return int32(nox_xxx_BuildWaypointPath_547F70((*C.uint32_t)(a1), C.int(a2), (*C.uint32_t)(a3), C.int(a4)))
}

func ctest_sub_54A990(a1 unsafe.Pointer, a2 float32, a3 int32, a4 unsafe.Pointer) float64 {
	return float64(sub_54A990((*C.float2)(a1), C.float(a2), C.int(a3), (*C.float2)(a4)))
}

func ctest_nox_xxx_playerCursorScanFn_54AFB0(a1 int32, a2 *float32) {
	nox_xxx_playerCursorScanFn_54AFB0(C.int(a1), (*C.float)(a2))
}

func ctest_nox_xxx_unitCreatureCopyUC_54F2B0(a1, a2 int32) {
	nox_xxx_unitCreatureCopyUC_54F2B0(C.int(a1), C.int(a2))
}

func ctest_sub_550760(a1 int32, a2, a3, a4, a5 unsafe.Pointer, a6 float32) int32 {
	return int32(sub_550760(C.int(a1), (*C.float2)(a2), (*C.float2)(a3), (*C.float4)(a4), (*C.float2)(a5), C.float(a6)))
}

func ctest_sub_550A10(a1 int32, a2, a3, a4, a5 unsafe.Pointer, a6 float32) int32 {
	return int32(sub_550A10(C.int(a1), (*C.float2)(a2), (*C.float2)(a3), (*C.float4)(a4), (*C.float2)(a5), C.float(a6)))
}

func ctest_sub_550CB0(a1, a2 unsafe.Pointer) int8 {
	return int8(sub_550CB0((*C.float2)(a1), (*C.float2)(a2)))
}

func ctest_sub_5516A0(a1, a2, a3 unsafe.Pointer, a4, a6 int32) int32 {
	return int32(sub_5516A0((*C.float4)(a1), (*C.float4)(a2), (*C.float2)(a3), C.int(a4), C.int(a6)))
}

func ctest_nox_xxx_diePlayer_54D2B0(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_diePlayer_54D2B0(C.int(uintptr(a1))))
}

func ctest_nox_xxx_playerUpdateScore_54D980(a1, a2, a3, a4 unsafe.Pointer) {
	nox_xxx_playerUpdateScore_54D980(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(uintptr(a3)), C.int(uintptr(a4)))
}

func ctest_nox_xxx_playerHandleKotrDeath_54DC40(a1, a2 unsafe.Pointer) {
	nox_xxx_playerHandleKotrDeath_54DC40(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
