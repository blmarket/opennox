package legacy

/*
#include "GAME3.h"
#include "common__system__team.h"
extern uint32_t dword_5d4594_1307716;
extern uint32_t dword_5d4594_1307720;
extern void nox_common_list_clear_425760(nox_list_item_t* a1);
extern void nox_common_list_append_4258E0(nox_list_item_t* list, nox_list_item_t* cur);
extern int sub_4A2560(uint32_t* a1, int a2);
extern int sub_4A25C0(uint32_t* a1, int* a2);
extern int sub_4A2610(int a1, uint32_t* a2, int* a3);
extern int nox_xxx_wndListboxProcWithoutData10_4A28E0(uint32_t* a1, int a2, unsigned int a3, int a4);
extern int nox_xxx_wndListBox_4A2D10(int a1, int a2, int a3);
extern int nox_xxx_wndListboxProcWithData10_4A2DE0(int a1, int a2, unsigned int a3, int a4);
extern int nox_xxx_wndListboxProcPre_4A30D0(nox_window* win, unsigned int ev, uint32_t a3, int a4);
extern int nox_xxx_wndListBox_4A3A70(int a1);
extern void nox_xxx_wndListboxInit_4A3C00(int a1, int a2);
*/
import "C"
import "unsafe"

func ctest311_get_1307716() uint32  { return uint32(C.dword_5d4594_1307716) }
func ctest311_set_1307716(v uint32) { C.dword_5d4594_1307716 = C.uint32_t(v) }
func ctest311_get_1307720() uint32  { return uint32(C.dword_5d4594_1307720) }
func ctest311_set_1307720(v uint32) { C.dword_5d4594_1307720 = C.uint32_t(v) }

func ctest311_list_clear(l unsafe.Pointer) {
	C.nox_common_list_clear_425760((*C.nox_list_item_t)(l))
}

func ctest311_list_append(l, cur unsafe.Pointer) {
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(l), (*C.nox_list_item_t)(cur))
}

func ctest_sub_4A2560(a1 *uint32, a2 uintptr) int32 {
	return int32(C.sub_4A2560((*C.uint32_t)(unsafe.Pointer(a1)), C.int(a2)))
}

func ctest_sub_4A25C0(a1 *uint32, a2 unsafe.Pointer) int32 {
	return int32(C.sub_4A25C0((*C.uint32_t)(unsafe.Pointer(a1)), (*C.int)(a2)))
}

func ctest_sub_4A2610(a1 uintptr, a2 *uint32, a3 unsafe.Pointer) int32 {
	return int32(C.sub_4A2610(C.int(a1), (*C.uint32_t)(unsafe.Pointer(a2)), (*C.int)(a3)))
}

func ctest_nox_xxx_wndListboxProcWithoutData10_4A28E0(a1 unsafe.Pointer, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(C.nox_xxx_wndListboxProcWithoutData10_4A28E0((*C.uint32_t)(a1), C.int(a2), C.uint(a3), C.int(a4)))
}

func ctest_nox_xxx_wndListBox_4A2D10(a1 uintptr, a2, a3 int32) int32 {
	return int32(C.nox_xxx_wndListBox_4A2D10(C.int(a1), C.int(a2), C.int(a3)))
}

func ctest_nox_xxx_wndListboxProcWithData10_4A2DE0(a1 uintptr, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(C.nox_xxx_wndListboxProcWithData10_4A2DE0(C.int(a1), C.int(a2), C.uint(a3), C.int(a4)))
}

func ctest_nox_xxx_wndListboxProcPre_4A30D0(win unsafe.Pointer, ev uint32, a3 uint32, a4 int32) int32 {
	return int32(C.nox_xxx_wndListboxProcPre_4A30D0((*C.nox_window)(win), C.uint(ev), C.uint32_t(a3), C.int(a4)))
}

func ctest_nox_xxx_wndListBox_4A3A70(a1 uintptr) int32 {
	return int32(C.nox_xxx_wndListBox_4A3A70(C.int(a1)))
}

func ctest_nox_xxx_wndListboxInit_4A3C00(a1, a2 uintptr) {
	C.nox_xxx_wndListboxInit_4A3C00(C.int(a1), C.int(a2))
}
