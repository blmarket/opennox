package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that place, show and focus windows, and start the chat, ported to Go. They keep their
// C names and signatures, for the C code that calls them.

func sub_4375C0(a1 int32) {
	// Sets or clears the flag 8 of the children of the world window of the server results.
	if n := nox_wol_server_result_cnt_815088; n != 0 {
		sub_46AD20(nox_wol_wnd_world_814980, 10070, int32(n+10069), a1)
	}
}

func sub_4AD820() int32 {
	nox_xxx_windowDestroyMB_46C4E0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1309812)))))
	dword_5d4594_1309812 = 0
	return sub_4BE610()
}

func sub_4A7580(a1, a2 int32) int32 {
	// Shows the window as modal (in the stack of windows), placed by its size at (a1, a2).
	win := winAt((*nox_window)(intPtr(int32(dword_5d4594_1308088))))
	nox_xxx_wndShowModalMB_46A8C0(win)
	sub_46C690(win)
	return int32(nox_window_setPos_46A9B0(win, int(int32(uint32(a1)-uint32(win.width))), int(int32(uint32(a2)-uint32(win.height)/2))))
}

func sub_4BFBF0() int32 {
	// Shows the window (with the flag 8) at the center of the screen, and clears the focus.
	res := int32(dword_5d4594_1319060)
	if res != 0 {
		win := winAt((*nox_window)(intPtr(int32(dword_5d4594_1319060))))
		nox_window_set_hidden(win, 0)
		nox_xxx_wnd_46ABB0(win, 1)
		var w, h int32
		nox_window_get_size(win, &w, &h)
		nox_window_setPos_46A9B0(win, int(nox_win_width/2-w/2), int(nox_win_height/2-h/2))
		res = int32(nox_xxx_windowFocus_46B500(nil))
	}
	return res
}

func sub_4C0560(a1, a2 int32) int32 {
	// Places the item amount dialog at (a1, a2) (by its offset), within the screen.
	win := (*nox_window)(nox_gui_itemAmount_dialog_1319228)
	var w, h int32
	nox_window_get_size(win, &w, &h)
	x := a1 - int32(dword_587000_183456)
	y := a2 - int32(dword_587000_183460)
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x+w >= nox_win_width {
		x = nox_win_width - w
	}
	if y+h >= nox_win_height {
		y = nox_win_height - h
	}
	return int32(nox_window_setPos_46A9B0(win, int(x), int(y)))
}

func nox_client_chatStart_46A430(a1 int32) {
	// Clears the chat text, and shows its window as modal (with the focus), unless it is shown.
	if nox_common_gameFlags_check_40A5C0(2048) {
		return
	}
	if dword_5d4594_1064868 != 0 {
		return
	}
	buf := unsafe.Slice((*uint16)(intPtr(int32(dword_5d4594_1064864))), 527)
	buf[0] = 0
	buf[526] = 0
	nox_xxx_wndShowModalMB_46A8C0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1064856)))))
	sub_46C690(winAt((*nox_window)(intPtr(int32(dword_5d4594_1064856)))))
	nox_xxx_windowFocus_46B500(winAt((*nox_window)(intPtr(int32(dword_5d4594_1064860)))))
	dword_5d4594_1064868 = 1
	*memmap.PtrUint32(0x5D4594, 1064872) = uint32(a1)
}
