package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern uint32_t dword_587000_87408;
extern uint32_t nox_wol_wnd_gameList_815012;
extern uint32_t dword_5d4594_1090120;
extern nox_window* dword_5d4594_1090048;
extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1193712;
extern uint32_t dword_5d4594_1321228;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the classes of the types of things of the client, the calls of the functions of
// windows, and the shows and hides of the windows of the observers, the flags and the selections of
// characters, ported to Go. They keep their C names and signatures, for the C code that calls them.

// callField94 calls the function (at 94) of the window p with the event a2 (of the args a3 and a4),
// as the macro nox_window_call_field_94 (of no file and line, for the log).
func callField94(p *nox_window, a2, a3, a4 int) int {
	return nox_window_call_field_94_fnc(p, a2, a3, a4, nil, 0)
}

//export sub_44D040
func sub_44D040(i C.int) C.int {
	// Whether the type i of things is of the class 0x400000 (at 32).
	t := nox_get_thing(int(i))
	if t == nil {
		return 0
	}
	return C.int((*[9]uint32)(unsafe.Pointer(t))[8] >> 22 & 1)
}

//export sub_44D060
func sub_44D060(a1 C.int) C.int {
	// Whether the type a1 of things is of the class 0x400000 (at 32), and of the subclasses 0x18 (at 36).
	t := nox_get_thing(int(a1))
	return C.int(bool2int(t != nil && (*[9]uint32)(unsafe.Pointer(t))[8]&0x400000 != 0 && (*[37]uint8)(unsafe.Pointer(t))[36]&0x18 != 0))
}

//export sub_44D090
func sub_44D090(a1 C.int) C.int {
	// Whether the type a1 of things is of the classes 0x20400000 (at 32).
	t := nox_get_thing(int(a1))
	return C.int(bool2int(t != nil && (*[9]uint32)(unsafe.Pointer(t))[8]&0x20400000 != 0))
}

//export sub_46AEE0
func sub_46AEE0(a1, a2 C.int) C.int {
	// Sets the text a2 of the window a1.
	callField94((*nox_window)(intPtr(a1)), 16385, int(a2), 0)
	return 0
}

//export sub_46DC00
func sub_46DC00(a1 C.int, a2 C.uchar, a3 C.int) C.int {
	// Calls the window a1 with the event 16397, of a3 and a2.
	callField94((*nox_window)(intPtr(a1)), 16397, int(a3), int(a2))
	return 1
}

//export sub_4379C0
func sub_4379C0() {
	// Calls the window of the list of games with the event 16399, of the page (at 87408) of 1.
	if C.dword_587000_87408 == 1 {
		callField94(winAt(C.uint32_t(C.nox_wol_wnd_gameList_815012)), 16399, 0, 0)
	}
}

//export sub_455C10
func sub_455C10() C.int {
	// Hides the window (at 1045604) of the flags, of its flag (at 1045608) reset.
	*memmap.PtrUint32(0x5D4594, 1045608) = 0
	return sub_455A00(0)
}

//export sub_4705B0
func sub_4705B0() {
	// Shows the window (at 1090048) of the selections, of its mode (at 1090120) reset.
	if p := C.dword_5d4594_1090048; p != nil {
		if wndIsShown_nox_xxx_wndIsShown_46ACC0(p) != 0 {
			nox_window_set_hidden(p, 0)
		}
		C.dword_5d4594_1090120 = 0
		sub_4703F0()
	}
}

//export nox_xxx_cliToggleObsWindow_4357A0
func nox_xxx_cliToggleObsWindow_4357A0() C.int {
	// Hides the window of the observers for the player of the client of the flag 1 at 3680, or
	// shows it.
	if pi := C.dword_8531A0_2576; pi != 0 && uint8(AsPlayerP(intPtr(C.int(pi))).Field3680)&1 != 0 {
		return nox_xxx_showObserverWindow_48CA70(0)
	}
	return nox_xxx_showObserverWindow_48CA70(1)
}

//export sub_4C4260
func sub_4C4260() {
	// Shows the window (at 1321228) of the selections of characters as modal.
	sub_4C3B70()
	nox_xxx_wndShowModalMB_46A8C0(winAt(C.dword_5d4594_1321228))
	sub_413A00(1)
}
