package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern uint32_t dword_5d4594_825744;
extern nox_window* nox_wnd_quitMenu_825760;
extern uint32_t dword_5d4594_1303452;
extern uint32_t dword_5d4594_1321216;
extern uint32_t dword_5d4594_1309820;
extern void* dword_5d4594_1123524;
extern uint32_t dword_5d4594_1123520;
extern uint32_t dword_5d4594_1320940;
extern uint32_t dword_5d4594_1320964;
extern uint32_t dword_5d4594_1307716;
extern uint32_t dword_5d4594_1309748;
extern uint32_t dword_5d4594_1309756;
extern uint32_t dword_5d4594_1045604;
extern uint32_t dword_5d4594_1045636;
extern uint32_t dword_5d4594_1045640;
extern uint32_t dword_5d4594_1045516;
extern uint32_t dword_5d4594_1049532;
extern uint32_t dword_5d4594_1047932;
extern uint32_t dword_5d4594_1064856;
extern uint32_t dword_5d4594_1064860;
extern uint32_t dword_5d4594_1064864;
extern uint32_t dword_5d4594_1064868;
extern uint32_t dword_5d4594_1321228;
extern uint32_t dword_5d4594_1321232;
extern nox_window* dword_5d4594_1321236;
extern nox_window* dword_5d4594_1321240;
extern nox_window* dword_5d4594_1321244;
extern nox_window* dword_5d4594_1321248;
extern uint32_t dword_5d4594_1197312;
extern uint32_t dword_5d4594_1197316;
extern uint32_t dword_5d4594_1197320;
extern uint32_t dword_5d4594_1197324;
extern uint32_t dword_5d4594_1197328;
extern uint32_t dword_5d4594_1197332;
extern uint32_t dword_5d4594_1197336;
*/
import "C"
import "github.com/opennox/opennox/v1/common/memmap"

// Functions that destroy, capture and release windows, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

// destroyWin destroys the window of the global v, and clears it.
func destroyWin(v *C.uint32_t) C.int {
	res := C.int(nox_xxx_windowDestroyMB_46C4E0(winAt(*v)))
	*v = 0
	return res
}

// destroyWinIf destroys the window of the global v (if any), and clears it.
func destroyWinIf(v *C.uint32_t) C.int {
	res := C.int(*v)
	if res != 0 {
		res = C.int(nox_xxx_windowDestroyMB_46C4E0(winAt(*v)))
	}
	*v = 0
	return res
}

//export nox_xxx_quitDialogNo_445B30
func nox_xxx_quitDialogNo_445B30() C.int {
	return C.int(nox_xxx_wndSetCaptureMain_46ADC0(C.nox_wnd_quitMenu_825760))
}

//export sub_445770
func sub_445770() C.int {
	return destroyWin(&C.dword_5d4594_825744)
}

//export sub_49B490
func sub_49B490() C.int {
	return destroyWin(&C.dword_5d4594_1303452)
}

//export sub_4C34A0
func sub_4C34A0() C.int {
	return destroyWin(&C.dword_5d4594_1321216)
}

//export sub_4AE3B0
func sub_4AE3B0() C.int {
	return destroyWin(&C.dword_5d4594_1309820)
}

//export sub_479D10
func sub_479D10() C.int {
	nox_xxx_windowDestroyMB_46C4E0((*nox_window)(C.dword_5d4594_1123524))
	C.dword_5d4594_1123524 = nil
	C.dword_5d4594_1123520 = 0
	return 0
}

//export nox_xxx_closeP2PTradeWnd_4C12A0
func nox_xxx_closeP2PTradeWnd_4C12A0() C.int {
	destroyWin(&C.dword_5d4594_1320940)
	C.dword_5d4594_1320964 = 0
	return 0
}

//export sub_4A2890
func sub_4A2890() C.int {
	res := C.int(C.dword_5d4594_1307716)
	if res != 0 {
		res = destroyWin(&C.dword_5d4594_1307716)
	}
	return res
}

//export sub_4AB470
func sub_4AB470() C.int {
	nox_xxx_windowDestroyMB_46C4E0(winAt(C.dword_5d4594_1309748))
	nox_xxx_windowDestroyMB_46C4E0(winAt(C.dword_5d4594_1309756))
	C.dword_5d4594_1309756 = 0
	C.dword_5d4594_1309748 = 0
	return 0
}

//export sub_455EE0
func sub_455EE0() C.int {
	res := destroyWinIf(&C.dword_5d4594_1045604)
	*memmap.PtrUint32(0x5D4594, 1045608) = 0
	return res
}

//export sub_456240
func sub_456240() C.int {
	res := destroyWinIf(&C.dword_5d4594_1045636)
	C.dword_5d4594_1045640 = 0
	return res
}

//export sub_4557D0
func sub_4557D0(a1 C.int) C.int {
	res := a1
	if a1 != 0 {
		return destroyWinIf(&C.dword_5d4594_1045516)
	}
	C.dword_5d4594_1045516 = 0
	return res
}

//export sub_460660
func sub_460660() C.int {
	// Releases the capture of the window, and clears it with the two others, if any of them.
	res := C.int(C.dword_5d4594_1049532)
	if C.dword_5d4594_1049532 != 0 || memmap.Uint32(0x5D4594, 1047928) != 0 || C.dword_5d4594_1047932 != 0 {
		nox_xxx_wndClearCaptureMain_46ADE0(winAt(C.dword_5d4594_1049532))
		C.dword_5d4594_1049532 = 0
		*memmap.PtrUint32(0x5D4594, 1047928) = 0
		C.dword_5d4594_1047932 = 0
		res = 1
	}
	return res
}

//export sub_46A860
func sub_46A860() C.int {
	res := C.int(C.dword_5d4594_1064856)
	if res != 0 {
		res = destroyWin(&C.dword_5d4594_1064856)
	}
	C.dword_5d4594_1064860 = 0
	C.dword_5d4594_1064864 = 0
	C.dword_5d4594_1064868 = 0
	*memmap.PtrUint32(0x5D4594, 1064872) = 0
	return res
}

//export sub_4C4220
func sub_4C4220() C.int {
	nox_xxx_windowDestroyMB_46C4E0(winAt(C.dword_5d4594_1321228))
	nox_xxx_windowDestroyMB_46C4E0(winAt(C.dword_5d4594_1321232))
	C.dword_5d4594_1321228 = 0
	C.dword_5d4594_1321232 = 0
	C.dword_5d4594_1321236 = nil
	C.dword_5d4594_1321240 = nil
	C.dword_5d4594_1321244 = nil
	C.dword_5d4594_1321248 = nil
	return 0
}

//export sub_48D450
func sub_48D450() C.int {
	// Destroys the window (out of the stack of windows and of the capture), and clears its values.
	win := winAt(C.dword_5d4594_1197312)
	nox_xxx_wnd_46C6E0(win)
	nox_xxx_wndClearCaptureMain_46ADE0(win)
	nox_xxx_windowDestroyMB_46C4E0(win)
	for _, v := range []*C.uint32_t{
		&C.dword_5d4594_1197312, &C.dword_5d4594_1197316, &C.dword_5d4594_1197320, &C.dword_5d4594_1197324,
		&C.dword_5d4594_1197328, &C.dword_5d4594_1197332, &C.dword_5d4594_1197336,
	} {
		*v = 0
	}
	return 0
}
