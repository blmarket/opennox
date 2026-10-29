package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_825744;
extern uint32_t dword_5d4594_1193712;
extern uint32_t dword_5d4594_1321216;
extern uint32_t dword_5d4594_1321228;
extern uint32_t dword_5d4594_1090120;
extern nox_window* dword_5d4594_1090048;
extern nox_window* nox_win_unk5;
extern uint32_t dword_5d4594_1090276;
extern uint32_t dword_5d4594_1197312;
extern unsigned int dword_5d4594_1046492;
extern uint32_t dword_5d4594_1320940;
extern uint32_t dword_5d4594_1320964;
extern uint32_t dword_5d4594_1045604;
extern uint32_t dword_5d4594_1045636;
extern uint32_t dword_5d4594_1045640;
extern uint32_t dword_5d4594_1309756;
extern uint32_t dword_5d4594_1309820;
extern uint32_t dword_5d4594_1096252;
extern nox_window_yyy nox_windows_arr_1093036[7];
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that show, hide and check windows, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

// winAt is the window of the address v (of a global).
func winAt(v C.uint32_t) *nox_window {
	return (*nox_window)(intPtr(C.int(v)))
}

// hiddenFor is the hidden flag of the windows for the visible flag v.
func hiddenFor(v C.int) int {
	if v != 0 {
		return 0
	}
	return 1
}

//export nox_xxx_guiChatShowHide_445730
func nox_xxx_guiChatShowHide_445730(a1 C.int) C.int {
	return C.int(nox_window_set_hidden(winAt(C.dword_5d4594_825744), int(a1)))
}

//export nox_xxx_showObserverWindow_48CA70
func nox_xxx_showObserverWindow_48CA70(a1 C.int) C.int {
	return C.int(nox_window_set_hidden(winAt(C.dword_5d4594_1193712), int(a1)))
}

//export sub_4C3460
func sub_4C3460(a1 C.int) C.int {
	return C.int(nox_window_set_hidden(winAt(C.dword_5d4594_1321216), int(a1)))
}

//export sub_4C4280
func sub_4C4280() C.int {
	return C.int(bool2int(wndIsShown_nox_xxx_wndIsShown_46ACC0(winAt(C.dword_5d4594_1321228)) == 0))
}

//export sub_470580
func sub_470580() C.int {
	return C.int(bool2int(C.dword_5d4594_1090120 != 0 && wndIsShown_nox_xxx_wndIsShown_46ACC0(C.dword_5d4594_1090048) != 1))
}

//export sub_470D70
func sub_470D70() {
	nox_window_set_hidden(C.nox_windows_arr_1093036[5].win, 1)
	nox_window_set_hidden(C.nox_windows_arr_1093036[6].win, 1)
}

//export nox_window_set_visible_unk5
func nox_window_set_visible_unk5(visible C.int) {
	nox_window_set_hidden(C.nox_win_unk5, hiddenFor(visible))
}

//export sub_4721A0
func sub_4721A0(a1 C.int) C.int {
	return C.int(nox_window_set_hidden(winAt(C.dword_5d4594_1090276), hiddenFor(a1)))
}

//export sub_48CAD0
func sub_48CAD0() C.int {
	// Hides the window (out of the stack of windows), unless it is hidden.
	win := winAt(C.dword_5d4594_1197312)
	if wndIsShown_nox_xxx_wndIsShown_46ACC0(win) != 0 {
		return 0
	}
	nox_xxx_wnd_46C6E0(win)
	nox_window_set_hidden(win, 1)
	return 1
}

//export sub_459D80
func sub_459D80(a1 C.int) C.int {
	res := C.int(C.dword_5d4594_1046492)
	if res != 0 {
		res = C.int(nox_window_set_hidden(winAt(C.uint32_t(C.dword_5d4594_1046492)), int(a1)))
	}
	return res
}

//export nox_xxx_showP2PTradeWnd_4C12D0
func nox_xxx_showP2PTradeWnd_4C12D0() C.int {
	res := C.int(C.dword_5d4594_1320964)
	if res != 0 {
		res = C.int(nox_xxx_wndShowModalMB_46A8C0(winAt(C.dword_5d4594_1320940)))
	}
	return res
}

// showModalOrHide shows the window as modal for a1 and ok (when it has the flag 0x10), else
// hides it.
func showModalOrHide(win C.uint32_t, a1 C.int, ok bool) C.int {
	if a1 != 0 && ok && nox_xxx_wndGetFlags_46ADA0(C.int(win))&0x10 != 0 {
		return C.int(nox_xxx_wndShowModalMB_46A8C0(winAt(win)))
	}
	return C.int(nox_window_set_hidden(winAt(win), 1))
}

//export sub_455A00
func sub_455A00(a1 C.int) C.int {
	return showModalOrHide(C.dword_5d4594_1045604, a1, memmap.Uint32(0x5D4594, 1045608) != 0)
}

//export sub_455F10
func sub_455F10(a1 C.int) C.int {
	return showModalOrHide(C.dword_5d4594_1045636, a1, C.dword_5d4594_1045640 != 0)
}

//export sub_4AB4A0
func sub_4AB4A0(a1 C.int) C.int {
	return C.int(nox_window_set_hidden(winAt(C.dword_5d4594_1309756), hiddenFor(a1)))
}

//export sub_4AE3D0
func sub_4AE3D0() C.int {
	if wndIsShown_nox_xxx_wndIsShown_46ACC0(winAt(C.dword_5d4594_1309820)) != 0 {
		return sub_4C4280()
	}
	return 1
}

//export sub_455E70
func sub_455E70(a1 C.uchar) C.int {
	// Clears the flag 0x20 of the children (by their ids from 8811) of the window, but sets it for
	// the one of a1.
	root := winAt(C.dword_5d4594_1045604)
	for i := 0; i < int(memmap.Uint8(0x5D4594, 1045628)); i++ {
		v := nox_xxx_wndGetChildByID_46B0C0(root, i+8811)
		nox_xxx_wndClearFlag_46AD80(C.int(uintptr(unsafe.Pointer(v))), 32)
	}
	v := nox_xxx_wndGetChildByID_46B0C0(root, int(a1)+8810)
	return nox_xxx_wnd_46AD60(C.int(uintptr(unsafe.Pointer(v))), 32)
}

//export nox_xxx_cliShowHideTubes_470AA0
func nox_xxx_cliShowHideTubes_470AA0(a1 C.int) {
	C.dword_5d4594_1096252 = C.uint32_t(a1)
	if memmap.Uint32(0x5D4594, 1093176) != 0 {
		nox_window_set_hidden(C.nox_windows_arr_1093036[2].win, hiddenFor(a1))
		nox_window_set_hidden(C.nox_windows_arr_1093036[3].win, hiddenFor(a1))
	}
}

//export sub_470D90
func sub_470D90(a1, a2 C.int) C.int {
	nox_window_set_hidden(C.nox_windows_arr_1093036[5].win, 0)
	nox_window_set_hidden(C.nox_windows_arr_1093036[6].win, 0)
	for _, i := range []int{5, 6} {
		C.nox_windows_arr_1093036[i].field_1 = C.uint32_t(a1)
		C.nox_windows_arr_1093036[i].field_2 = C.uint32_t(a2)
	}
	return a1
}
