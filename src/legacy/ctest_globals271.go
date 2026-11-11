package legacy

/*
#include "defs.h"
#include "GAME5.h"
extern uint32_t dword_5d4594_2490504;
extern uint32_t dword_5d4594_2491616;
*/
import "C"
import "unsafe"

func ctestvar_dword_5d4594_2490504() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_2490504), int(unsafe.Sizeof(C.dword_5d4594_2490504))
}

func ctestvar_dword_5d4594_2491616() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_2491616), int(unsafe.Sizeof(C.dword_5d4594_2491616))
}

func ctest_nox_xxx_mobActionRoam_5457E0(a1 unsafe.Pointer) int8 {
	return int8(C.nox_xxx_mobActionRoam_5457E0((*C.int)(a1)))
}

func ctest_nox_xxx_monsterRoamDeadEnd_545BB0(a1, a2 int32) int32 {
	return int32(C.nox_xxx_monsterRoamDeadEnd_545BB0(C.int(a1), C.int(a2)))
}

func ctest_nox_xxx_monsterMainAIFn_547210(a1 unsafe.Pointer) {
	C.nox_xxx_monsterMainAIFn_547210((*nox_object_t)(a1))
}

func ctest_sub_547F20(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(C.sub_547F20(C.int(a1), (*C.float)(a2)))
}

func ctest_sub_548100(a1 unsafe.Pointer, a2 int32) {
	C.sub_548100((*C.int2)(a1), C.int(a2))
}

func ctest_sub_5494C0(a1 unsafe.Pointer, a2 int32) {
	C.sub_5494C0((*C.float)(a1), C.int(a2))
}

func ctest_sub_54B2D0(a1 unsafe.Pointer, a2 int32, a3 unsafe.Pointer) int32 {
	return int32(C.sub_54B2D0((*C.int)(a1), C.int(a2), (*C.uint32_t)(a3)))
}

func ctest_sub_54B810(a1, a2 int32, a3, a4 unsafe.Pointer, a5 int32) int32 {
	return int32(C.sub_54B810(C.int(a1), C.int(a2), (*C.int)(a3), (*C.int2)(a4), C.int(a5)))
}

func ctest_sub_54BB20(a1, a2 int32, a3, a4 unsafe.Pointer, a5 int32) int32 {
	return int32(C.sub_54BB20(C.int(a1), C.int(a2), (*C.int)(a3), (*C.uint32_t)(a4), C.int(a5)))
}

func ctest_sub_54BD90(a1, a2 int32, a3, a4 unsafe.Pointer, a5 int32) int32 {
	return int32(C.sub_54BD90(C.int(a1), C.int(a2), (*C.int)(a3), (*C.int)(a4), C.int(a5)))
}

func ctest_sub_54BF20(a1, a2 int32, a3, a4 unsafe.Pointer, a5 int32) int32 {
	return int32(C.sub_54BF20(C.int(a1), C.int(a2), (*C.int)(a3), (*C.int)(a4), C.int(a5)))
}

func ctest_nox_xxx_createWeapon_54C710(a1 int32) int32 {
	return int32(C.nox_xxx_createWeapon_54C710(C.int(a1)))
}

func ctest_nox_xxx_playerHandleElimDeath_54D7A0(a1, a2 int32) {
	C.nox_xxx_playerHandleElimDeath_54D7A0(C.int(a1), C.int(a2))
}



