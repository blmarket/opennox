package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

func callAnimFuncPtr(fn *[0]byte) {
	if fn != nil {
		_ = (*gui.AnimFunc)(unsafe.Pointer(fn)).Func()()
	}
}

// Functions of the ends of the animations of the menus (of the classes, the options, the inputs
// and the colors), and the frees of the dialog of the amounts of items, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

func sub_4A49A0() int32 {
	// Ends the animation out of the menu of the classes: frees the animation (at 1307732, of its
	// function 13 read before), destroys the window (at 1307736), and calls the function.
	v0 := nox_wnd_xxx_1307732.field_13
	nox_gui_freeAnimation_43C570(nox_wnd_xxx_1307732)
	nox_xxx_windowDestroyMB_46C4E0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1307736)))))
	callAnimFuncPtr(v0)
	return 1
}

func sub_4AB0C0() int32 {
	// Ends the animation out of the menu of the options: frees the animation (at 1309740, of its
	// function 13 read before), destroys the window (at 1309720), and calls the function.
	v0 := nox_wnd_xxx_1309740.field_13
	nox_gui_freeAnimation_43C570(nox_wnd_xxx_1309740)
	nox_xxx_windowDestroyMB_46C4E0((*nox_window)(dword_5d4594_1309720))
	callAnimFuncPtr(v0)
	return 1
}

func sub_4CBBB0() int32 {
	// Ends the animation out of the menu of the inputs: frees the animation (at 1522608, of its
	// function 13 read before), destroys the windows (at 1522604 and 1522612), and calls the
	// function.
	v0 := nox_wnd_xxx_1522608.field_13
	nox_gui_freeAnimation_43C570(nox_wnd_xxx_1522608)
	nox_xxx_windowDestroyMB_46C4E0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1522604)))))
	nox_xxx_windowDestroyMB_46C4E0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1522612)))))
	callAnimFuncPtr(v0)
	return 1
}

func sub_4A6C90() int32 {
	// Ends the animation out of the menu of the colors: frees the animation (at 1308092, of its
	// function 13 read before), destroys the windows (at 1308084 and 1308088), and calls the
	// function; of none, resets the particles of the screen, draws the GUI, and hosts the server
	// for the flag 0x2000 of the game, or destroys the GUI.
	v0 := nox_wnd_xxx_1308092.field_13
	nox_gui_freeAnimation_43C570(nox_wnd_xxx_1308092)
	nox_xxx_windowDestroyMB_46C4E0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1308084)))))
	nox_xxx_windowDestroyMB_46C4E0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1308088)))))
	if v0 != nil {
		callAnimFuncPtr(v0)
		return 1
	}
	nox_client_resetScreenParticles_431510()
	nox_gui_draw()
	if !nox_common_gameFlags_check_40A5C0(0x2000) {
		nox_client_guiXxxDestroy_4A24A0()
		return 1
	}
	nox_xxx_serverHost_43B4D0()
	return 1
}

func nox_gui_itemAmount_free_4C03E0() {
	// Frees the dialog of the amounts of items: deletes its sprite (at 1319256, if any), destroys
	// its window (at 1319228), and resets them and the fields at 1319232, 1319236 and 1319264.
	if nox_gui_itemAmount_item_1319256 != nil {
		nox_xxx_spriteDelete_45A4B0((*nox_drawable)(nox_gui_itemAmount_item_1319256))
	}
	nox_gui_itemAmount_item_1319256 = nil
	nox_xxx_windowDestroyMB_46C4E0((*nox_window)(nox_gui_itemAmount_dialog_1319228))
	nox_gui_itemAmount_dialog_1319228 = nil
	dword_5d4594_1319232 = 0
	dword_5d4594_1319236 = 0
	dword_5d4594_1319264 = 0
}
