package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern uint32_t dword_5d4594_1045464;
extern uint32_t dword_5d4594_1045468;
extern uint32_t dword_5d4594_1045480;
extern uint32_t dword_5d4594_1045484;
extern uint32_t dword_5d4594_1045508;
extern uint32_t dword_5d4594_1321224;
extern int nox_win_width;
extern int nox_win_height;
*/
import "C"
import "unsafe"

// Functions of the layouts of the lists of the objects and the spells of the options of the
// servers, the draws of their windows, and the load of the dialog of yes or no, ported to Go. They
// keep their C names and signatures, for the C code that calls them.

// listLineHeight is the height of the lines of the list (at the address v of a global): the height
// of its font (at 236), plus 1.
func listLineHeight(v C.uint32_t) C.int {
	return C.int(nox_xxx_guiFontHeightMB_43F320(AsWindowP(intPtr(C.int(v))).DrawData().FontPtr)) + 1
}

// setListHeight sets the height of the list (at the address v of a global) to 15 lines of the
// height v0, plus 2 (of its width at 8).
func setListHeight(v C.uint32_t, v0 C.int) {
	p := intPtr(C.int(v))
	sub_46AB20((*C.uint)(p), C.int(AsWindowP(p).SizeVal.X), 15*v0+2)
}

// setListLines sets the offsets y (at 20) of the children of the ids id to id+13 of the window (at
// the global win) to the lines of the height v0, from v2. Returns the last child.
func setListLines(win *C.uint32_t, id int, v2, v0 C.int) *C.uint32_t {
	var result unsafe.Pointer
	for v1 := id; v1 < id+14; v1++ {
		result = unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(winAt(*win), v1))
		AsWindowP(result).Off.Y = int(v2)
		v2 += v0
	}
	return (*C.uint32_t)(result)
}

//export sub_4532E0
func sub_4532E0() *C.uint32_t {
	// Lays out the list of the objects (at 1045464) of the options of the servers: sets its height
	// to 15 lines (of the height of its font, plus 1) plus 2, and the offsets y of the children of
	// the ids 1520 to 1533 of its window (at 1045468) to the lines, from below its offset y (at 20,
	// plus 2). Returns the last child.
	v0 := listLineHeight(C.dword_5d4594_1045464)
	setListHeight(C.dword_5d4594_1045464, v0)
	v2 := C.int(AsWindowP(intPtr(C.int(C.dword_5d4594_1045464))).Off.Y) + v0 + 2
	return setListLines(&C.dword_5d4594_1045468, 1520, v2, v0)
}

//export sub_453B00
func sub_453B00() *C.uint32_t {
	// Lays out the lists of the spells (at 1045480 and 1045508) of the options of the servers: sets
	// their heights to 15 lines (of the height of the font of the first, plus 1) plus 2, and the
	// offsets y of the children of the ids 1120 to 1133 of their window (at 1045484) to the lines,
	// from below the offset y of the first (at 20, plus 2). Returns the last child.
	v0 := listLineHeight(C.dword_5d4594_1045480)
	setListHeight(C.dword_5d4594_1045480, v0)
	setListHeight(C.dword_5d4594_1045508, v0)
	v2 := C.int(AsWindowP(intPtr(C.int(C.dword_5d4594_1045480))).Off.Y) + v0 + 2
	return setListLines(&C.dword_5d4594_1045484, 1120, v2, v0)
}

// drawServOptsList draws the window a1 of the lists of the options of the servers (of its draw data
// a2): its image (at 24 of a2) for a window of an image (of the flag 0x80 at 4), else a rectangle
// of its size (at 8 and 12) of the color of the alpha, but for the transparent color (0x80000000,
// at 20 of a2). Returns 1.
func drawServOptsList(a1, a2 C.int) C.int {
	var xLeft, yTop C.uint
	nox_client_wndGetPosition_46AA60((*C.nox_window)(intPtr(a1)), &xLeft, &yTop)
	win := AsWindowP(intPtr(a1))
	wd := asWindowDataP(intPtr(a2))
	if int8(uint8(win.Flags)) >= 0 {
		if wd.BgColorVal != 0x80000000 {
			nox_client_drawRectFilledAlpha_49CF10(int(int32(xLeft)), int(int32(yTop)), int(int32(win.SizeVal.X)), int(int32(win.SizeVal.Y)))
		}
		return 1
	}
	nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(unsafe.Pointer(wd.BgImageHnd)), int(int32(xLeft)), int(int32(yTop)))
	return 1
}

//export sub_453350
func sub_453350(a1, a2 C.int) C.int {
	// Draws the window of the list of the objects of the options of the servers.
	return drawServOptsList(a1, a2)
}

//export sub_453B80
func sub_453B80(a1, a2 C.int) C.int {
	// Draws the window of the lists of the spells of the options of the servers.
	return drawServOptsList(a1, a2)
}

//export sub_4C3500
func sub_4C3500() C.int {
	// Loads the dialog of yes or no (at 1321224) and, if any, centers it (of a size of 320 by 240)
	// on the screen; hides it. Returns it.
	v0 := nox_new_window_from_file(internCStr("yesno.wnd"), nil)
	C.dword_5d4594_1321224 = C.uint32_t(uintptr(unsafe.Pointer(v0)))
	if v0 != nil {
		nox_window_setPos_46A9B0(v0, int((C.nox_win_width-320)/2), int((C.nox_win_height-240)/2))
		v0 = winAt(C.dword_5d4594_1321224)
	}
	nox_window_set_hidden(v0, 1)
	return C.int(C.dword_5d4594_1321224)
}
