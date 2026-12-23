package legacy

/*
#include "defs.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t nox_client_gui_flag_1556112;
int nox_xxx_drawAllMB_475810_draw_B(nox_draw_viewport_t* vp);
*/
import "C"
import "unsafe"

func ctest_nox_xxx_guiHealthManaTubeProc_472100(a1, a2 int32) int32 {
	return int32(nox_xxx_guiHealthManaTubeProc_472100(C.int(a1), C.int(a2)))
}
func ctest_sub_471250(a1 unsafe.Pointer) int32 {
	return int32(sub_471250((*C.uint32_t)(a1)))
}
func ctest_sub_471450(a1 unsafe.Pointer) int32 {
	return int32(sub_471450((*C.uint32_t)(a1)))
}
func ctest_nox_xxx_guiBottleSlotDrawFn_471A80(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_guiBottleSlotDrawFn_471A80((*C.uint32_t)(a1)))
}
func ctest_sub_472280() unsafe.Pointer {
	return unsafe.Pointer(sub_472280())
}
func ctest_sub_472540(a1 int32) int32 {
	return int32(sub_472540(C.int(a1)))
}
func ctest_nox_xxx_drawMinimapAndLines_4738E0() int32 {
	return int32(nox_xxx_drawMinimapAndLines_4738E0())
}
func ctest_nox_xxx_drawWalls_473C10(vp, data unsafe.Pointer) {
	nox_xxx_drawWalls_473C10((*C.nox_draw_viewport_t)(vp), data)
}
func ctest_nox_xxx_drawAllMB_475810_draw_B(vp unsafe.Pointer) int32 {
	return int32(nox_xxx_drawAllMB_475810_draw_B((*C.nox_draw_viewport_t)(vp)))
}

func ctestvar_dword_8531A0_2576_303() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_8531A0_2576), 4
}
func ctestvar_nox_client_gui_flag_1556112_303() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.nox_client_gui_flag_1556112), 4
}
