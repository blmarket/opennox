package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that show, hide and check windows, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

// winAt is the window of the address v (of a global).
func winAt(v *nox_window) *nox_window {
	return v
}

// hiddenFor is the hidden flag of the windows for the visible flag v.
func hiddenFor(v int32) int {
	if v != 0 {
		return 0
	}
	return 1
}

func nox_xxx_guiChatShowHide_445730(a1 int32) int32 {
	return int32(nox_window_set_hidden(winAt((*nox_window)(intPtr(int32(dword_5d4594_825744)))), int(a1)))
}

func nox_xxx_showObserverWindow_48CA70(a1 int32) int32 {
	return int32(nox_window_set_hidden(winAt((*nox_window)(intPtr(int32(dword_5d4594_1193712)))), int(a1)))
}

func sub_4C3460(a1 int32) int32 {
	return int32(nox_window_set_hidden(winAt((*nox_window)(intPtr(int32(dword_5d4594_1321216)))), int(a1)))
}

func sub_4C4280() int32 {
	return bool2Cint(wndIsShown_nox_xxx_wndIsShown_46ACC0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1321228))))) == 0)
}

func sub_470580() int32 {
	return bool2Cint(dword_5d4594_1090120 != 0 && wndIsShown_nox_xxx_wndIsShown_46ACC0(dword_5d4594_1090048) != 1)
}

func sub_470D70() {
	nox_window_set_hidden(nox_windows_arr_1093036[5].win, 1)
	nox_window_set_hidden(nox_windows_arr_1093036[6].win, 1)
}

func nox_window_set_visible_unk5(visible int32) {
	nox_window_set_hidden(nox_win_unk5, hiddenFor(visible))
}

func sub_4721A0(a1 int32) int32 {
	return int32(nox_window_set_hidden(winAt((*nox_window)(intPtr(int32(dword_5d4594_1090276)))), hiddenFor(a1)))
}

func sub_48CAD0() int32 {
	// Hides the window (out of the stack of windows), unless it is hidden.
	win := winAt((*nox_window)(intPtr(int32(dword_5d4594_1197312))))
	if wndIsShown_nox_xxx_wndIsShown_46ACC0(win) != 0 {
		return 0
	}
	nox_xxx_wnd_46C6E0(win)
	nox_window_set_hidden(win, 1)
	return 1
}

func sub_459D80(a1 int32) int32 {
	res := int32(dword_5d4594_1046492)
	if res != 0 {
		res = int32(nox_window_set_hidden(winAt((*nox_window)(intPtr(int32(uint32(dword_5d4594_1046492))))), int(a1)))
	}
	return res
}

func nox_xxx_showP2PTradeWnd_4C12D0() int32 {
	res := int32(dword_5d4594_1320964)
	if res != 0 {
		res = int32(nox_xxx_wndShowModalMB_46A8C0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1320940))))))
	}
	return res
}

// showModalOrHide shows the window as modal for a1 and ok (when it has the flag 0x10), else
// hides it.
func showModalOrHide(win uint32, a1 int32, ok bool) int32 {
	if a1 != 0 && ok && nox_xxx_wndGetFlags_46ADA0((*gui.Window)(intPtr(int32(win))))&0x10 != 0 {
		return int32(nox_xxx_wndShowModalMB_46A8C0(winAt((*nox_window)(intPtr(int32(win))))))
	}
	return int32(nox_window_set_hidden(winAt((*nox_window)(intPtr(int32(win)))), 1))
}

func sub_455A00(a1 int32) int32 {
	return showModalOrHide(dword_5d4594_1045604, a1, memmap.Uint32(0x5D4594, 1045608) != 0)
}

func sub_455F10(a1 int32) int32 {
	return showModalOrHide(dword_5d4594_1045636, a1, dword_5d4594_1045640 != 0)
}

func sub_4AB4A0(a1 int32) int32 {
	return int32(nox_window_set_hidden(winAt((*nox_window)(intPtr(int32(dword_5d4594_1309756)))), hiddenFor(a1)))
}

func sub_4AE3D0() int32 {
	if wndIsShown_nox_xxx_wndIsShown_46ACC0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1309820))))) != 0 {
		return sub_4C4280()
	}
	return 1
}

func sub_455E70(a1 uint8) int32 {
	// Clears the flag 0x20 of the children (by their ids from 8811) of the window, but sets it for
	// the one of a1.
	root := winAt((*nox_window)(intPtr(int32(dword_5d4594_1045604))))
	for i := 0; i < int(memmap.Uint8(0x5D4594, 1045628)); i++ {
		v := nox_xxx_wndGetChildByID_46B0C0(root, i+8811)
		nox_xxx_wndClearFlag_46AD80((*gui.Window)(unsafe.Pointer(v)), 32)
	}
	v := nox_xxx_wndGetChildByID_46B0C0(root, int(a1)+8810)
	return nox_xxx_wnd_46AD60((*gui.Window)(unsafe.Pointer(v)), 32)
}

func nox_xxx_cliShowHideTubes_470AA0(a1 int32) {
	dword_5d4594_1096252 = uint32(a1)
	if memmap.Uint32(0x5D4594, 1093176) != 0 {
		nox_window_set_hidden(nox_windows_arr_1093036[2].win, hiddenFor(a1))
		nox_window_set_hidden(nox_windows_arr_1093036[3].win, hiddenFor(a1))
	}
}

func sub_470D90(a1, a2 int32) int32 {
	nox_window_set_hidden(nox_windows_arr_1093036[5].win, 0)
	nox_window_set_hidden(nox_windows_arr_1093036[6].win, 0)
	for _, i := range []int{5, 6} {
		nox_windows_arr_1093036[i].field_1 = uint32(a1)
		nox_windows_arr_1093036[i].field_2 = uint32(a2)
	}
	return a1
}
