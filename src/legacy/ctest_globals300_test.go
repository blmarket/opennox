package legacy

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"unsafe"
)

func ctest_sub_4C5060(vp *nox_draw_viewport_t) int32 {
	return int32(sub_4C5060(vp))
}
func ctest_nox_gui_newProgressBar_4CAF10(a1 *nox_window, a2 int32, a3 int32, a4 int32, a5 int32, a6 int32, a7 *nox_window_data) unsafe.Pointer {
	return unsafe.Pointer(nox_gui_newProgressBar_4CAF10(
		a1, int32(a2), int32(a3), int32(a4), int32(a5), int32(a6), a7,
	))
}
func ctest_sub_4CC140(a1 unsafe.Pointer, a2, a3 uint32, a4 int32) int32 {
	return int32(sub_4CC140((*uint32)(a1), uint32(a2), uint32(a3), int32(a4)))
}
func ctest_sub_4CC170(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(sub_4CC170(int32(a1), int32(a2), (*int8)(a3), int32(a4)))
}
func ctest_sub_4CC280(a1 uint32) int32 {
	return int32(sub_4CC280(uint32(a1)))
}
func ctest_sub_4CC3C0(a1 uint32) int32 {
	return int32(sub_4CC3C0(uint32(a1)))
}
func ctest_sub_4CCD00(a1 int32, a2 *client.Drawable) int32 {
	return int32(sub_4CCD00(int32(a1), a2))
}
func ctest_nox_xxx_updDrawFist_4CCDB0(a1 int32, a2 *client.Drawable) int32 {
	return int32(nox_xxx_updDrawFist_4CCDB0(int32(a1), a2))
}
func ctest_sub_4CCE70(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_4CCE70(int32(a1), (*uint32)(a2)))
}
func ctest_sub_4CD090(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_4CD090(int32(a1), (*uint32)(a2)))
}
func ctest_sub_4CD0C0(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_4CD0C0(int32(a1), (*uint32)(a2)))
}
func ctest_sub_4CD0F0(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_4CD0F0(int32(a1), (*uint32)(a2)))
}
func ctest_sub_4CD120(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_4CD120(int32(a1), (*uint32)(a2)))
}

func ctestvar_dword_5d4594_1321800_300() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1321800), 4
}
func ctestvar_dword_5d4594_1522632_300() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1522632), 4
}
func ctest_nox_xxx_sprite_4CA540(vp *noxrender.Viewport, dr unsafe.Pointer) int32 {
	return int32(nox_xxx_sprite_4CA540(vp, int32(uintptr(dr))))
}
