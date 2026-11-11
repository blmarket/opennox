package legacy

/*
#include "defs.h"
#include "GAME5_2.h"

extern uint32_t dword_5d4594_2523776;
extern uint32_t dword_5d4594_2523780;

char sub_57F1D0(float2* a1);
int sub_57F2A0(float2* a1, int a2, int a3);
*/
import "C"
import "unsafe"

func ctestvar_dword_5d4594_2523776() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_2523776), int(unsafe.Sizeof(C.dword_5d4594_2523776))
}

func ctestvar_dword_5d4594_2523780() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_2523780), int(unsafe.Sizeof(C.dword_5d4594_2523780))
}

func ctest_sub_56F780(a1, a2 int32) uint32 {
	return uint32(uintptr(unsafe.Pointer(C.sub_56F780(C.int(a1), C.int(a2)))))
}

func ctest_nox_xxx_playerResetProtectionCRC_56F7D0(a1, a2 int32) uint32 {
	return uint32(uintptr(unsafe.Pointer(C.nox_xxx_playerResetProtectionCRC_56F7D0(C.int(a1), C.int(a2)))))
}

func ctest_sub_56F820(a1 int32, a2 uint8) uint32 {
	return uint32(uintptr(unsafe.Pointer(C.sub_56F820(C.int(a1), C.uchar(a2)))))
}

func ctest_nox_xxx_protectPlayerHPMana_56F870(a1 int32, a2 uint16) uint32 {
	return uint32(uintptr(unsafe.Pointer(C.nox_xxx_protectPlayerHPMana_56F870(C.int(a1), C.ushort(a2)))))
}

func ctest_sub_56F8C0(a1 int32, a2 float32) uint32 {
	return uint32(uintptr(unsafe.Pointer(C.sub_56F8C0(C.int(a1), C.float(a2)))))
}

func ctest_sub_56F920(a1, a2 int32) uint32 {
	return uint32(uintptr(unsafe.Pointer(C.sub_56F920(C.int(a1), C.int(a2)))))
}

func ctest_nox_xxx_protectMana_56F9E0(a1 int32, a2 int16) uint32 {
	return uint32(uintptr(unsafe.Pointer(C.nox_xxx_protectMana_56F9E0(C.int(a1), C.short(a2)))))
}

func ctest_sub_56FA40(a1 int32, a2 float32) uint32 {
	return uint32(uintptr(unsafe.Pointer(C.sub_56FA40(C.int(a1), C.float(a2)))))
}

func ctest_sub_56FF80(a1, a2 int32) int32 {
	return int32(C.sub_56FF80(C.int(a1), C.int(a2)))
}

func ctest_sub_57B0A0() {
	C.sub_57B0A0()
}

func ctest_sub_57F1D0(a1 unsafe.Pointer) int8 {
	return int8(C.sub_57F1D0((*C.float2)(a1)))
}

func ctest_sub_57F2A0(a1 unsafe.Pointer, a2, a3 int32) int32 {
	return int32(C.sub_57F2A0((*C.float2)(a1), C.int(a2), C.int(a3)))
}
