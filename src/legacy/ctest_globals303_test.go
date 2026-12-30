package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

func ctest_nox_xxx_guiHealthManaTubeProc_472100(a1, a2 int32) int32 {
	return int32(nox_xxx_guiHealthManaTubeProc_472100(int32(a1), int32(a2)))
}
func ctest_sub_471250(a1 *nox_window) int32 {
	return int32(sub_471250(a1))
}
func ctest_sub_471450(a1 *nox_window) int32 {
	return int32(sub_471450(a1))
}
func ctest_nox_xxx_guiBottleSlotDrawFn_471A80(a1 *nox_window) int32 {
	return int32(nox_xxx_guiBottleSlotDrawFn_471A80(a1))
}
func ctest_sub_472280() unsafe.Pointer {
	return unsafe.Pointer(sub_472280())
}
func ctest_sub_472540(a1 int32) int32 {
	return int32(sub_472540(int32(a1)))
}
func ctest_nox_xxx_drawMinimapAndLines_4738E0() int32 {
	return int32(nox_xxx_drawMinimapAndLines_4738E0())
}
func ctest_nox_xxx_drawWalls_473C10(vp *nox_draw_viewport_t, data *server.Wall) {
	nox_xxx_drawWalls_473C10(vp, data)
}
func ctest_nox_xxx_drawAllMB_475810_draw_B(vp *nox_draw_viewport_t) int32 {
	return int32(nox_xxx_drawAllMB_475810_draw_B(vp))
}

func ctestvar_dword_8531A0_2576_303() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_8531A0_2576), 4
}
func ctestvar_nox_client_gui_flag_1556112_303() (unsafe.Pointer, int) {
	return unsafe.Pointer(&nox_client_gui_flag_1556112), 4
}
