package legacy

/*
#include "defs.h"

extern uint32_t dword_5d4594_1321800;
extern uint32_t dword_5d4594_1522632;
*/
import "C"
import "unsafe"

func ctest_sub_4C5060(vp unsafe.Pointer) int32 {
	return int32(sub_4C5060((*C.nox_draw_viewport_t)(vp)))
}
func ctest_nox_gui_newProgressBar_4CAF10(a1, a2, a3, a4, a5, a6 int32, a7 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_gui_newProgressBar_4CAF10(
		C.int(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5), C.int(a6), (*C.uint32_t)(a7),
	))
}
func ctest_sub_4CC140(a1 unsafe.Pointer, a2, a3 uint32, a4 int32) int32 {
	return int32(sub_4CC140((*C.uint32_t)(a1), C.uint(a2), C.uint(a3), C.int(a4)))
}
func ctest_sub_4CC170(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(sub_4CC170(C.int(a1), C.int(a2), (*C.char)(a3), C.int(a4)))
}
func ctest_sub_4CC280(a1 uint32) int32 {
	return int32(sub_4CC280(C.uint(a1)))
}
func ctest_sub_4CC3C0(a1 uint32) int32 {
	return int32(sub_4CC3C0(C.uint(a1)))
}
func ctest_sub_4CCD00(a1, a2 int32) int32 {
	return int32(sub_4CCD00(C.int(a1), C.int(a2)))
}
func ctest_nox_xxx_updDrawFist_4CCDB0(a1, a2 int32) int32 {
	return int32(nox_xxx_updDrawFist_4CCDB0(C.int(a1), C.int(a2)))
}
func ctest_sub_4CCE70(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_4CCE70(C.int(a1), (*C.uint32_t)(a2)))
}
func ctest_sub_4CD090(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_4CD090(C.int(a1), (*C.uint32_t)(a2)))
}
func ctest_sub_4CD0C0(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_4CD0C0(C.int(a1), (*C.uint32_t)(a2)))
}
func ctest_sub_4CD0F0(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_4CD0F0(C.int(a1), (*C.uint32_t)(a2)))
}
func ctest_sub_4CD120(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_4CD120(C.int(a1), (*C.uint32_t)(a2)))
}

func ctestvar_dword_5d4594_1321800_300() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1321800), 4
}
func ctestvar_dword_5d4594_1522632_300() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1522632), 4
}
func ctest_nox_xxx_sprite_4CA540(vp, dr unsafe.Pointer) int32 {
	return int32(nox_xxx_sprite_4CA540((*C.uint32_t)(vp), C.int(uintptr(dr))))
}
