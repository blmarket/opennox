package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1045636;
extern uint32_t dword_5d4594_1303452;
extern uint32_t dword_5d4594_1197312;
extern uint32_t dword_5d4594_1197316;
extern uint32_t dword_5d4594_1197320;
extern uint32_t dword_5d4594_1197324;
extern uint32_t dword_5d4594_1197328;
extern uint32_t dword_5d4594_1197332;
extern uint32_t dword_5d4594_1197336;
extern int nox_win_width;
int sub_4560D0(int a1, int a2);
int sub_49B420(int a1, int a2, int* a3, int a4);
int nox_xxx_guiKick_48D0A0(int a1, int a2, int* a3, int a4);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the inits of the window of the ball, of the window of the end of the games, and of
// the window of the kicks, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

//export sub_456070
func sub_456070() C.int {
	// Inits the window of the ball (at 1045636), once: loads it, sets its draw (and no proc nor
	// tooltip; before the check of no window), hides it, and loads the image of the borders of the
	// selected ones (at 1045648). Returns 1, or 0 of no window.
	if C.dword_5d4594_1045636 == 0 {
		C.dword_5d4594_1045636 = C.uint32_t(uintptr(unsafe.Pointer(nox_new_window_from_file(internCStr("gui_fb.wnd"), nil))))
		nox_window_set_all_funcs_go(winAt(C.dword_5d4594_1045636), nil, unsafe.Pointer(C.sub_4560D0), nil)
		if C.dword_5d4594_1045636 == 0 {
			return 0
		}
		sub_455F10(0)
		*memmap.PtrUint32(0x5D4594, 1045648) = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("FlagTeamBorder")))))
	}
	return 1
}

//export sub_49B3E0
func sub_49B3E0() C.int {
	// Inits the window of the end of the games (at 1303452): loads it (of its proc), hides it, and
	// clears the flag 8 of it and of its children. Returns 1, or 0 of no window.
	result := nox_new_window_from_file(internCStr("GGOver.wnd"), unsafe.Pointer(C.sub_49B420))
	C.dword_5d4594_1303452 = C.uint32_t(uintptr(unsafe.Pointer(result)))
	if result == nil {
		return 0
	}
	nox_window_set_hidden(result, 1)
	nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1303452), 0)
	return 1
}

//export sub_48D000_initGuiKick
func sub_48D000_initGuiKick() C.int {
	// Inits the window of the kicks (at 1197312): loads it (of its proc), finds its lists (the
	// children 4320, at 1197316, and 4321, at 1197320), centers it on the width of the screen (of
	// its width at 8, signed; at its offset y at 20), hides it, and clears the counts of the lists
	// (at 1197324 to 1197336). Returns 1, or 0 of no window.
	v0 := nox_new_window_from_file(internCStr("GuiKick.wnd"), unsafe.Pointer(C.nox_xxx_guiKick_48D0A0))
	C.dword_5d4594_1197312 = C.uint32_t(uintptr(unsafe.Pointer(v0)))
	if v0 == nil {
		return 0
	}
	C.dword_5d4594_1197316 = C.uint32_t(uintptr(unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(v0, 4320))))
	C.dword_5d4594_1197320 = C.uint32_t(uintptr(unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1197312), 4321))))
	win := unsafe.Pointer(winAt(C.dword_5d4594_1197312))
	nox_window_setPos_46A9B0(winAt(C.dword_5d4594_1197312), int((C.nox_win_width-C.int(uint32(AsWindowP(win).SizeVal.X)))/2), int(int32(uint32(AsWindowP(win).Off.Y))))
	nox_window_set_hidden(winAt(C.dword_5d4594_1197312), 1)
	C.dword_5d4594_1197324 = 0
	C.dword_5d4594_1197328 = 0
	C.dword_5d4594_1197332 = 0
	C.dword_5d4594_1197336 = 0
	return 1
}
