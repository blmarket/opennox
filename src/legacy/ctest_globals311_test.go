package legacy

import "unsafe"

func ctest311_get_1307716() uint32  { return uint32(dword_5d4594_1307716) }
func ctest311_set_1307716(v uint32) { dword_5d4594_1307716 = uint32(v) }
func ctest311_get_1307720() uint32  { return uint32(dword_5d4594_1307720) }
func ctest311_set_1307720(v uint32) { dword_5d4594_1307720 = uint32(v) }

func ctest311_list_clear(l unsafe.Pointer) {
	nox_common_list_clear_425760((*nox_list_item_t)(l))
}

func ctest311_list_append(l, cur unsafe.Pointer) {
	nox_common_list_append_4258E0((*nox_list_item_t)(l), (*nox_list_item_t)(cur))
}

func ctest_sub_4A2560(a1 *uint32, a2 uintptr) int32 {
	return int32(sub_4A2560((*uint32)(unsafe.Pointer(a1)), int32(a2)))
}

func ctest_sub_4A25C0(a1 *uint32, a2 unsafe.Pointer) int32 {
	return int32(sub_4A25C0((*uint32)(unsafe.Pointer(a1)), (*int32)(a2)))
}

func ctest_sub_4A2610(a1 uintptr, a2 *uint32, a3 unsafe.Pointer) int32 {
	return int32(sub_4A2610(int32(a1), (*uint32)(unsafe.Pointer(a2)), (*int32)(a3)))
}

func ctest_nox_xxx_wndListboxProcWithoutData10_4A28E0(a1 unsafe.Pointer, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(nox_xxx_wndListboxProcWithoutData10_4A28E0((*uint32)(a1), int32(a2), uint32(a3), int32(a4)))
}

func ctest_nox_xxx_wndListBox_4A2D10(a1 uintptr, a2, a3 int32) int32 {
	return int32(nox_xxx_wndListBox_4A2D10(int32(a1), int32(a2), int32(a3)))
}

func ctest_nox_xxx_wndListboxProcWithData10_4A2DE0(a1 uintptr, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(nox_xxx_wndListboxProcWithData10_4A2DE0(int32(a1), int32(a2), uint32(a3), int32(a4)))
}

func ctest_nox_xxx_wndListboxProcPre_4A30D0(win unsafe.Pointer, ev uint32, a3 uint32, a4 int32) int32 {
	return int32(nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(win), uint32(ev), uint32(a3), int32(a4)))
}

func ctest_nox_xxx_wndListBox_4A3A70(a1 uintptr) int32 {
	return int32(nox_xxx_wndListBox_4A3A70(int32(a1)))
}

func ctest_nox_xxx_wndListboxInit_4A3C00(a1, a2 uintptr) {
	nox_xxx_wndListboxInit_4A3C00(int32(a1), int32(a2))
}
