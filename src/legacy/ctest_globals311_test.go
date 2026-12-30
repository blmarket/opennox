package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"unsafe"
)

func ctest311_get_1307716() uint32  { return uint32(dword_5d4594_1307716) }
func ctest311_set_1307716(v uint32) { dword_5d4594_1307716 = uint32(v) }
func ctest311_get_1307720() uint32  { return uint32(dword_5d4594_1307720) }
func ctest311_set_1307720(v uint32) { dword_5d4594_1307720 = uint32(v) }

func ctest311_list_clear(l *nox_list_item_t) {
	nox_common_list_clear_425760(l)
}

func ctest311_list_append(l *nox_list_item_t, cur *nox_list_item_t) {
	nox_common_list_append_4258E0(l, cur)
}

func ctest_sub_4A2560(a1 *int2, a2 *Nox_gui_server_ent_t) int32 {
	return int32(sub_4A2560(a1, a2))
}

func ctest_sub_4A25C0(a1 *int2, a2 *nox_list_item_t) int32 {
	return int32(sub_4A25C0(a1, a2))
}

func ctest_sub_4A2610(a1 uintptr, a2 *int2, a3 *nox_list_item_t) int32 {
	return int32(sub_4A2610(int32(a1), a2, a3))
}

func ctest_nox_xxx_wndListboxProcWithoutData10_4A28E0(a1 unsafe.Pointer, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(nox_xxx_wndListboxProcWithoutData10_4A28E0((*uint32)(a1), int32(a2), uint32(a3), int32(a4)))
}

func ctest_nox_xxx_wndListBox_4A2D10(a1 *gui.Window, a2, a3 int32) int32 {
	return int32(nox_xxx_wndListBox_4A2D10(a1, int32(a2), int32(a3)))
}

func ctest_nox_xxx_wndListboxProcWithData10_4A2DE0(a1 uintptr, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(nox_xxx_wndListboxProcWithData10_4A2DE0(int32(a1), int32(a2), uint32(a3), int32(a4)))
}

func ctest_nox_xxx_wndListboxProcPre_4A30D0(win *nox_window, ev uint32, a3 uint32, a4 int32) int32 {
	return int32(nox_xxx_wndListboxProcPre_4A30D0(win, uint32(ev), uint32(a3), int32(a4)))
}

func ctest_nox_xxx_wndListBox_4A3A70(a1 *gui.Window) int32 {
	return int32(nox_xxx_wndListBox_4A3A70(a1))
}

func ctest_nox_xxx_wndListboxInit_4A3C00(a1 uintptr, a2 *listBoxState) {
	nox_xxx_wndListboxInit_4A3C00(int32(a1), a2)
}
