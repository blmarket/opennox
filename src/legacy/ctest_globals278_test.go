package legacy

import (
	"github.com/opennox/opennox/v1/client/noxrender"
	"unsafe"
)

func ctest_nox_thing_door_draw(a1 unsafe.Pointer, dr *nox_drawable) int32 {
	return int32(nox_thing_door_draw((*uint32)(a1), dr))
}

func ctest_nox_thing_monster_gen_draw(a1 *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(nox_thing_monster_gen_draw(a1, dr))
}

func ctest_nox_thing_bubble_draw(a1 *noxrender.Viewport, dr *nox_drawable) int32 {
	return int32(nox_thing_bubble_draw(a1, dr))
}

func ctest_nox_xxx_clientDrawAll_436100_draw_A() {
	nox_xxx_clientDrawAll_436100_draw_A()
}

func ctest_nox_xxx_clientDrawAll_436100_draw_B() {
	nox_xxx_clientDrawAll_436100_draw_B()
}

func ctest_sub_436F50() int32 {
	return int32(sub_436F50())
}

func ctest_sub_4CBD30() uintptr {
	return uintptr(unsafe.Pointer(sub_4CBD30()))
}

func ctest_sub_4CBF60(a1 *nox_window, a2 uint32, a3, a4 int32) int32 {
	return int32(sub_4CBF60(a1, uint32(a2), int32(a3), int32(a4)))
}

func ctest_sub_4A22A0(a1 *nox_window, a2 *nox_window_data) int32 {
	return int32(sub_4A22A0(a1, a2))
}

func ctest_nox_xxx_netDrawRays_49BDD0(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_netDrawRays_49BDD0((*uint8)(a1)))
}

func ctest_sub_454740() uintptr {
	return uintptr(unsafe.Pointer(sub_454740()))
}

func ctest_nox_xxx_gui_4AD320(a1 *nox_window) int32 {
	return int32(nox_xxx_gui_4AD320(a1))
}

func ctest_sub_4AD840() int32 {
	return int32(sub_4AD840())
}

func ctest_sub_4A4A20(a1 uintptr, a2 int32, a3 *nox_window, a4 int32) int32 {
	return int32(sub_4A4A20(int32(a1), int32(a2), a3, int32(a4)))
}

func ctest_sub_4A4B70(a1 int32) uintptr {
	return uintptr(sub_4A4B70(int32(a1)))
}

func ctest_nox_xxx_dieArmor_54E170_obj_die(a1 uintptr) {
	nox_xxx_dieArmor_54E170_obj_die(int32(a1))
}

func ctest_nox_xxx_dieWeapon_54E370_obj_die(a1 uintptr) {
	nox_xxx_dieWeapon_54E370_obj_die(int32(a1))
}

func ctest_nox_thing_animate_draw(a1 *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(nox_thing_animate_draw(a1, dr))
}

func ctestvar_dword_5d4594_1304328_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1304328))
}

func ctestvar_dword_5d4594_1522620_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1522620))
}

func ctestvar_dword_5d4594_1522624_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1522624))
}

func ctestvar_dword_5d4594_1522628_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1522628))
}

func ctestvar_dword_5d4594_1522632_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1522632))
}

func ctestvar_dword_5d4594_1522612_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1522612))
}

func ctestvar_dword_5d4594_1522604_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1522604))
}

func ctestvar_dword_5d4594_1045596_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1045596))
}

func ctestvar_dword_5d4594_1045556_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1045556))
}

func ctestvar_dword_5d4594_1045520_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1045520))
}

func ctestvar_dword_5d4594_1045552_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1045552))
}

func ctestvar_dword_5d4594_1045584_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1045584))
}

func ctestvar_dword_5d4594_1045588_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1045588))
}

func ctestvar_dword_5d4594_1045532_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1045532))
}

func ctestvar_dword_5d4594_1045528_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1045528))
}

func ctestvar_dword_5d4594_1045516_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1045516))
}

func ctestvar_nox_server_sendMotd_108752_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&nox_server_sendMotd_108752))
}

func ctestvar_dword_5d4594_1309812_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1309812))
}

func ctestvar_dword_5d4594_1307724_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1307724))
}

func ctestvar_nox_wnd_xxx_1307732_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&nox_wnd_xxx_1307732))
}

func ctestvar_dword_5d4594_1307736_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1307736))
}

func ctestvar_dword_8531A0_2576_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_8531A0_2576))
}

func ctestvar_nox_color_white_2523948_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&nox_color_white_2523948))
}
