package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern uint32_t nox_wol_server_result_cnt_815088;
extern nox_window* nox_wol_wnd_world_814980;
extern uint32_t dword_5d4594_1309812;
extern uint32_t dword_5d4594_1308088;
extern uint32_t dword_5d4594_1319060;
extern int nox_win_width;
extern int nox_win_height;
extern void* nox_gui_itemAmount_dialog_1319228;
extern uint32_t dword_587000_183456;
extern uint32_t dword_587000_183460;
extern uint32_t dword_5d4594_1064868;
extern uint32_t dword_5d4594_1064864;
extern uint32_t dword_5d4594_1064856;
extern uint32_t dword_5d4594_1064860;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that place, show and focus windows, and start the chat, ported to Go. They keep their
// C names and signatures, for the C code that calls them.

//export sub_4375C0
func sub_4375C0(a1 C.int) {
	// Sets or clears the flag 8 of the children of the world window of the server results.
	if n := C.nox_wol_server_result_cnt_815088; n != 0 {
		sub_46AD20((*C.uint)(unsafe.Pointer(C.nox_wol_wnd_world_814980)), 10070, C.int(n+10069), a1)
	}
}

//export sub_4AD820
func sub_4AD820() C.int {
	nox_xxx_windowDestroyMB_46C4E0(winAt(C.dword_5d4594_1309812))
	C.dword_5d4594_1309812 = 0
	return sub_4BE610()
}

//export sub_4A7580
func sub_4A7580(a1, a2 C.int) C.int {
	// Shows the window as modal (in the stack of windows), placed by its size at (a1, a2).
	win := winAt(C.dword_5d4594_1308088)
	nox_xxx_wndShowModalMB_46A8C0(win)
	sub_46C690(win)
	p := unsafe.Pointer(win)
	return C.int(nox_window_setPos_46A9B0(win, int(int32(uint32(a1)-(*[4]uint32)(p)[2])), int(int32(uint32(a2)-(*[4]uint32)(p)[3]/2))))
}

//export sub_4BFBF0
func sub_4BFBF0() C.int {
	// Shows the window (with the flag 8) at the center of the screen, and clears the focus.
	res := C.int(C.dword_5d4594_1319060)
	if res != 0 {
		win := winAt(C.dword_5d4594_1319060)
		nox_window_set_hidden(win, 0)
		nox_xxx_wnd_46ABB0(win, 1)
		var w, h C.int
		nox_window_get_size(win, &w, &h)
		nox_window_setPos_46A9B0(win, int(C.nox_win_width/2-w/2), int(C.nox_win_height/2-h/2))
		res = C.int(nox_xxx_windowFocus_46B500(nil))
	}
	return res
}

//export sub_4C0560
func sub_4C0560(a1, a2 C.int) C.int {
	// Places the item amount dialog at (a1, a2) (by its offset), within the screen.
	win := (*nox_window)(C.nox_gui_itemAmount_dialog_1319228)
	var w, h C.int
	nox_window_get_size(win, &w, &h)
	x := a1 - C.int(C.dword_587000_183456)
	y := a2 - C.int(C.dword_587000_183460)
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x+w >= C.nox_win_width {
		x = C.nox_win_width - w
	}
	if y+h >= C.nox_win_height {
		y = C.nox_win_height - h
	}
	return C.int(nox_window_setPos_46A9B0(win, int(x), int(y)))
}

//export nox_client_chatStart_46A430
func nox_client_chatStart_46A430(a1 C.int) {
	// Clears the chat text, and shows its window as modal (with the focus), unless it is shown.
	if nox_common_gameFlags_check_40A5C0(2048) {
		return
	}
	if C.dword_5d4594_1064868 != 0 {
		return
	}
	buf := intPtr(C.int(C.dword_5d4594_1064864))
	*(*uint16)(buf) = 0
	(*[527]uint16)(buf)[526] = 0
	nox_xxx_wndShowModalMB_46A8C0(winAt(C.dword_5d4594_1064856))
	sub_46C690(winAt(C.dword_5d4594_1064856))
	nox_xxx_windowFocus_46B500(winAt(C.dword_5d4594_1064860))
	C.dword_5d4594_1064868 = 1
	*memmap.PtrUint32(0x5D4594, 1064872) = uint32(a1)
}
