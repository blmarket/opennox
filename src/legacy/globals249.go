package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern uint32_t dword_5d4594_826028;
extern uint32_t dword_5d4594_826032;
extern void* dword_5d4594_815000;
extern uint32_t dword_5d4594_815044;
extern uint32_t nox_wol_wnd_gameList_815012;
extern uint32_t dword_5d4594_815056;
extern nox_window* nox_wol_wnd_world_814980;
extern uint32_t nox_game_createOrJoin_815048;
extern uint32_t dword_5d4594_1309820;
extern uint32_t dword_5d4594_1309824;
int sub_4466C0(int a1, int a2, int a3, int a4);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the loads of the window of the messages of the day, the draws of the window of the
// games of the Nox world (of the hides of its popups and of the cursors), and the shows of the
// windows of the options of the video, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

//export nox_xxx_guiMotdLoad_4465C0
func nox_xxx_guiMotdLoad_4465C0() C.int {
	// Loads the window of the messages of the day (at 826028, of the proc sub_4466C0) and finds its
	// window of the text (of the id 4203, at 826032), its slider (4204) and its buttons of the
	// scrolls (4205 and 4206): the thumb of the slider (its child at 400) is of the size 16 by 10,
	// and of the images of the sliders (lit for the selected and the highlighted ones); the slider
	// and the buttons are of the text as the window of their draw data (at 52), and in the widget
	// data of the text (at 36, 28 and 32). Returns the window (at 826028).
	v0 := nox_new_window_from_file(internCStr("motd.wnd"), unsafe.Pointer(C.sub_4466C0))
	C.dword_5d4594_826028 = C.uint32_t(uintptr(unsafe.Pointer(v0)))
	v1 := nox_xxx_wndGetChildByID_46B0C0(v0, 4203)
	C.dword_5d4594_826032 = C.uint32_t(uintptr(unsafe.Pointer(v1)))
	v2 := (*[9]unsafe.Pointer)(unsafe.Pointer(v1))[8]
	v7 := nox_xxx_gLoadImg_42F970(internCStr("UISlider"))
	v3 := nox_xxx_gLoadImg_42F970(internCStr("UISliderLit"))
	v4 := nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_826028), 4204)
	v5 := nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_826028), 4205)
	v8 := nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_826028), 4206)
	(*[4]uint32)((*[101]unsafe.Pointer)(unsafe.Pointer(v4))[100])[2] = 16
	(*[4]uint32)((*[101]unsafe.Pointer)(unsafe.Pointer(v4))[100])[3] = 10
	sub_4B5700(v4, nil, nil, unsafe.Pointer(v7), unsafe.Pointer(v3), unsafe.Pointer(v3))
	nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v4))), C.int(C.dword_5d4594_826032))
	nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v5))), C.int(C.dword_5d4594_826032))
	nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v8))), C.int(C.dword_5d4594_826032))
	(*[10]uint32)(v2)[9] = uint32(uintptr(unsafe.Pointer(v4)))
	(*[10]uint32)(v2)[7] = uint32(uintptr(unsafe.Pointer(v5)))
	(*[10]uint32)(v2)[8] = uint32(uintptr(unsafe.Pointer(v8)))
	return C.int(C.dword_5d4594_826028)
}

//export sub_438C80
func sub_438C80(a1, a2 C.int) C.int {
	// The draw of the window of the games of the Nox world (of no draws): for the mouse out of the
	// shown popup at 815000 (of a copy of it, grown of 32 on every side) and no flag at 815044, it
	// hides the popup, calls the list of the games (at 815012) with the event 16403 (of -1), clears
	// the value at 815056, pops the popup off the stack and focuses the world (at 814980); for the
	// mouse out of the window at 815036 and a popup at 1307716, it destroys the latter and focuses
	// the world. Then it sets the cursor 9 for the mouse in the bounds of the games of the creates
	// or joins (at 815048), else the cursor 0 of no dialog (of sub_44A4A0). Returns 1.
	mpos := nox_client_getMousePos_4309F0()
	if wndIsShown_nox_xxx_wndIsShown_46ACC0((*nox_window)(C.dword_5d4594_815000)) == 0 {
		var v2 [404]byte
		copy(v2[:], unsafe.Slice((*byte)(C.dword_5d4594_815000), len(v2)))
		p := unsafe.Pointer(&v2[0])
		(*[6]uint32)(p)[4] = (*[6]uint32)(p)[4] - 32
		(*[6]uint32)(p)[5] = (*[6]uint32)(p)[5] - 32
		(*[6]uint32)(p)[2] = (*[6]uint32)(p)[2] + 64
		(*[6]uint32)(p)[3] = (*[6]uint32)(p)[3] + 64
		if C.dword_5d4594_815044 == 0 && !nox_xxx_wndPointInWnd_46AAB0((*C.uint)(p), mpos.x, mpos.y) {
			nox_window_set_hidden((*nox_window)(C.dword_5d4594_815000), 1)
			callField94(winAt(C.nox_wol_wnd_gameList_815012), 16403, -1, 0)
			C.dword_5d4594_815056 = 0
			nox_xxx_wnd_46C6E0((*nox_window)(C.dword_5d4594_815000))
			nox_xxx_windowFocus_46B500(C.nox_wol_wnd_world_814980)
		}
	}
	if sub_4A28B0() != 0 && !nox_xxx_wndPointInWnd_46AAB0((*C.uint)(intPtr(C.int(memmap.Uint32(0x5D4594, 815036)))), mpos.x, mpos.y) {
		sub_4A2890()
		nox_xxx_windowFocus_46B500(C.nox_wol_wnd_world_814980)
	}
	if C.nox_game_createOrJoin_815048 != 0 && sub_438DD0(C.uint(mpos.x), C.uint(mpos.y)) != 0 {
		nox_client_setCursorType_477610(9)
	} else if sub_44A4A0() == 0 {
		nox_client_setCursorType_477610(0)
	}
	return 1
}

//export sub_4ADA40
func sub_4ADA40() C.int {
	// Shows the windows of the options of the video (at 1309820 and 1309824) as modal, paused (of
	// sub_413A00(1)), of the advanced options loaded, and calls the button of the cut size of the
	// video (of the id 311 for the sizes to 69, 312 to 79, 313 to 89, else 314; of the first window)
	// with the event 16392. Sets the width of the tabs to 15, and returns the one before.
	sub_413A00(1)
	nox_xxx_wndShowModalMB_46A8C0(winAt(C.dword_5d4594_1309820))
	nox_xxx_wndShowModalMB_46A8C0(winAt(C.dword_5d4594_1309824))
	nox_client_advVideoOptsLoad_4CB330()
	v0 := nox_video_getCutSize_4766D0()
	var id int
	switch {
	case v0 <= 69:
		id = 311
	case v0 <= 79:
		id = 312
	case v0 <= 89:
		id = 313
	default:
		id = 314
	}
	if v1 := nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1309820), id); v1 != nil {
		callField94(v1, 16392, 0, 0)
	}
	return C.int(nox_draw_setTabWidth_43FE20(15))
}
