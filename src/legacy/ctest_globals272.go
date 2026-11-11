package legacy

/*
#include "defs.h"
#include "GAME5.h"
extern uint32_t dword_5d4594_2491716;
*/
import "C"
import "unsafe"

func ctestvar_dword_5d4594_2491716() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_2491716), int(unsafe.Sizeof(C.dword_5d4594_2491716))
}

func ctest_nox_xxx_updateMonsterGenerator_54E930(a1 unsafe.Pointer) int8 {
	return int8(C.nox_xxx_updateMonsterGenerator_54E930((*C.uint32_t)(a1)))
}

func ctest_nox_xxx_mobGeneratorPick_54EBA0(a1, a2 unsafe.Pointer, a4 int32) int32 {
	return int32(C.nox_xxx_mobGeneratorPick_54EBA0((*C.uint32_t)(a1), (*C.float2)(a2), C.int(a4)))
}

func ctest_nox_xxx_mgenSetCreaturePos_54ED50(a1 int32, a2 unsafe.Pointer, a3, a4 int32) int32 {
	return int32(C.nox_xxx_mgenSetCreaturePos_54ED50(C.int(a1), (*C.float2)(a2), C.int(a3), C.int(a4)))
}

func ctest_nox_xxx_unitUpdateMover_54F740(a1 int32) {
	C.nox_xxx_unitUpdateMover_54F740(C.int(a1))
}

func ctest_sub_54FFC0(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(C.sub_54FFC0((*C.int2)(a1), C.int(a2)))
}

func ctest_sub_550580(a1, a2 unsafe.Pointer) int32 {
	return int32(C.sub_550580((*C.int2)(a1), (*C.float)(a2)))
}

func ctest_nox_xxx_collisionCheckCircleCircle_550D00(a1, a2 int32) {
	C.nox_xxx_collisionCheckCircleCircle_550D00(C.int(a1), C.int(a2))
}

func ctest_sub_550F80(a1 unsafe.Pointer, a2 int32) {
	C.sub_550F80((*C.float)(a1), C.int(a2))
}

func ctest_sub_551250(a1 uint32, a2 unsafe.Pointer, a3 int32) {
	C.sub_551250(C.uint(a1), (*C.float)(a2), C.int(a3))
}

func ctest_sub_551960(a1, a2, a3, a4 unsafe.Pointer) int32 {
	return int32(C.sub_551960((*C.float4)(a1), (*C.float4)(a2), (*C.float4)(a3), (*C.float2)(a4)))
}

func ctest_sub_551AE0(a1, a2, a3 int32) {
	C.sub_551AE0(C.int(a1), C.int(a2), C.int(a3))
}

func ctest_sub_551C40(a1, a2 int32) {
	C.sub_551C40(C.int(a1), C.int(a2))
}
