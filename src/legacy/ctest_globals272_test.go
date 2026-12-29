package legacy

import "unsafe"

func ctestvar_dword_5d4594_2491716() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_2491716), int(unsafe.Sizeof(dword_5d4594_2491716))
}

func ctest_nox_xxx_updateMonsterGenerator_54E930(a1 unsafe.Pointer) int8 {
	return int8(nox_xxx_updateMonsterGenerator_54E930((*uint32)(a1)))
}

func ctest_nox_xxx_mobGeneratorPick_54EBA0(a1, a2 unsafe.Pointer, a4 int32) int32 {
	return int32(nox_xxx_mobGeneratorPick_54EBA0((*uint32)(a1), (*float2)(a2), int32(a4)))
}

func ctest_nox_xxx_mgenSetCreaturePos_54ED50(a1 int32, a2 unsafe.Pointer, a3, a4 int32) int32 {
	return int32(nox_xxx_mgenSetCreaturePos_54ED50(int32(a1), (*float2)(a2), int32(a3), int32(a4)))
}

func ctest_nox_xxx_unitUpdateMover_54F740(a1 int32) {
	nox_xxx_unitUpdateMover_54F740(int32(a1))
}

func ctest_sub_54FFC0(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(sub_54FFC0((*int2)(a1), int32(a2)))
}

func ctest_sub_550580(a1, a2 unsafe.Pointer) int32 {
	return int32(sub_550580((*int2)(a1), (*float32)(a2)))
}

func ctest_nox_xxx_collisionCheckCircleCircle_550D00(a1, a2 int32) {
	nox_xxx_collisionCheckCircleCircle_550D00(int32(a1), int32(a2))
}

func ctest_sub_550F80(a1 unsafe.Pointer, a2 int32) {
	sub_550F80((*float32)(a1), int32(a2))
}

func ctest_sub_551250(a1 uint32, a2 unsafe.Pointer, a3 int32) {
	sub_551250(uint32(a1), (*float32)(a2), int32(a3))
}

func ctest_sub_551960(a1, a2, a3, a4 unsafe.Pointer) int32 {
	return int32(sub_551960((*float4)(a1), (*float4)(a2), (*float4)(a3), (*float2)(a4)))
}

func ctest_sub_551AE0(a1, a2, a3 int32) {
	sub_551AE0(int32(a1), int32(a2), int32(a3))
}

func ctest_sub_551C40(a1, a2 int32) {
	sub_551C40(int32(a1), int32(a2))
}
