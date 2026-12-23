package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern uint32_t dword_5d4594_1303452;
extern uint32_t dword_5d4594_1319060;
extern uint32_t dword_5d4594_1316972;
extern uint32_t dword_5d4594_1316708;
extern uint32_t dword_5d4594_1316712;
extern uint32_t dword_5d4594_1046504;
extern uint32_t dword_5d4594_1046516;
extern uint32_t dword_5d4594_1046520;
extern unsigned int dword_5d4594_1046492;
extern uint32_t dword_5d4594_1308088;
extern uint32_t dword_5d4594_1307792;
extern nox_window* nox_wnd_quitMenu_825760;
extern uint32_t nox_color_black_2650656;
extern uint32_t nox_color_orange_2614256;
extern uint32_t dword_5d4594_1193384;
extern uint32_t dword_5d4594_1308084;
extern uint32_t dword_5d4594_1049500;
extern uint32_t dword_5d4594_1049504;
extern uint32_t dword_5d4594_1049508;
extern uint32_t dword_5d4594_1049512;
extern uint32_t dword_5d4594_1049516;
extern uint32_t dword_5d4594_1049520;
extern uint32_t dword_5d4594_1049532;
extern uint32_t dword_5d4594_1047932;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that hide, focus and destroy windows, and set flags and values of the children of
// windows (by their ids), ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_49B6B0
func sub_49B6B0() C.int {
	win := winAt(C.dword_5d4594_1303452)
	nox_window_set_hidden(win, 1)
	nox_xxx_wnd_46ABB0(win, 0)
	return C.int(nox_xxx_windowFocus_46B500(nil))
}

//export sub_4BFC70
func sub_4BFC70() C.int {
	res := C.int(C.dword_5d4594_1319060)
	if res != 0 {
		nox_window_set_hidden(winAt(C.dword_5d4594_1319060), 1)
		res = C.int(nox_xxx_windowFocus_46B500(nil))
	}
	return res
}

// destroyFocused destroys the window of the global v (out of the stack of windows), clears it, and
// clears the focus.
func destroyFocused(v *C.uint32_t) C.int {
	nox_xxx_wnd_46C6E0(winAt(*v))
	nox_xxx_windowDestroyMB_46C4E0(winAt(*v))
	*v = 0
	return C.int(nox_xxx_windowFocus_46B500(nil))
}

//export sub_4BE610
func sub_4BE610() C.int {
	res := C.int(C.dword_5d4594_1316972)
	if res != 0 {
		res = destroyFocused(&C.dword_5d4594_1316972)
	}
	return res
}

//export sub_4BDF30
func sub_4BDF30() C.int {
	res := C.int(C.dword_5d4594_1316708)
	if res != 0 {
		nox_xxx_wnd_46C6E0(winAt(C.dword_5d4594_1316708))
		nox_xxx_windowDestroyMB_46C4E0(winAt(C.dword_5d4594_1316708))
		C.dword_5d4594_1316708 = 0
		C.dword_5d4594_1316712 = 0
		res = C.int(nox_xxx_windowFocus_46B500(nil))
	}
	return res
}

//export sub_457F30
func sub_457F30(a1 C.int) C.int {
	// Sets the flag 8 of some windows (and of their children) unless a1 is 1, and hides or shows
	// others (by a1).
	v1 := C.int(bool2int(a1 != 1))
	nox_xxx_wnd_46ABB0(nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1046504), 10152), v1)
	nox_xxx_wnd_46ABB0(nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1046504), 10141), v1)
	nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1046516), v1)
	nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1046520), v1)
	root := winAt(C.uint32_t(C.dword_5d4594_1046492))
	if a1 == 1 {
		v4 := nox_xxx_wndGetChildByID_46B0C0(root, 10122)
		if wndIsShown_nox_xxx_wndIsShown_46ACC0(v4) == 0 {
			nox_window_set_hidden(v4, 1)
		}
	}
	return C.int(nox_window_set_hidden(nox_xxx_wndGetChildByID_46B0C0(root, 10183), int(a1)))
}

type windowWidgetInt24 struct {
	_          [32]byte
	WidgetData uint32
}

//export sub_4A72D0
func sub_4A72D0(a1 C.ushort) *C.uint32_t {
	// Hides the window (out of the stack of windows), and sets the value (at 32) of its child of the
	// id at dword_5d4594_1307792, for a1 (to 32).
	win := winAt(C.dword_5d4594_1308088)
	nox_xxx_wnd_46C6E0(win)
	res := intPtr(C.int(nox_window_set_hidden(win, 1)))
	if a1 < 0x20 {
		c := nox_xxx_wndGetChildByID_46B0C0(win, int(int32(C.dword_5d4594_1307792)))
		res = unsafe.Pointer(c)
		if c != nil {
			(*windowWidgetInt24)(res).WidgetData = uint32(memmap.Uint16(0x5D4594, 1307788)) | uint32(a1)<<16
		}
	}
	return (*C.uint32_t)(res)
}

//export sub_445FF0
func sub_445FF0() *C.uint32_t {
	// Sets the colors of the quit menu, and of its children 9001 to 9006.
	quit := C.nox_wnd_quitMenu_825760
	if quit != nil {
		quit.draw_data.bg_color = C.nox_color_black_2650656
	}
	var res *nox_window
	for i := 9001; i <= 9006; i++ {
		res = nox_xxx_wndGetChildByID_46B0C0(quit, i)
		if res != nil {
			res.draw_data.text_color = C.nox_color_orange_2614256
		}
	}
	return (*C.uint32_t)(unsafe.Pointer(res))
}

//export sub_4A7530
func sub_4A7530(a1 C.ushort) *C.uint32_t {
	// Sets the values (at 32) of the children 761 to 792 of the window, to a1 and their numbers.
	*memmap.PtrUint32(0x5D4594, 1307788) = uint32(a1)
	var res *nox_window
	for i := 761; i <= 792; i++ {
		res = nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1308088), i)
		if res != nil {
			(*windowWidgetInt24)(unsafe.Pointer(res)).WidgetData = uint32(a1) | uint32(uint16(i-761))<<16
		}
	}
	return (*C.uint32_t)(unsafe.Pointer(res))
}

//export sub_46AD20
func sub_46AD20(a1 *C.uint, a2, a3, a4 C.int) {
	// Sets or clears the flag 8 of the children a2 to a3 of the window (and of their children).
	for i := a2; i <= a3; i++ {
		nox_xxx_wnd_46ABB0(nox_xxx_wndGetChildByID_46B0C0((*nox_window)(unsafe.Pointer(a1)), int(i)), a4)
	}
}

//export sub_489DC0
func sub_489DC0() {
	// Shows the window, and sets the flag 8 of some of its children by the ones of others.
	root := winAt(C.dword_5d4594_1193384)
	nox_window_set_hidden(root, 0)
	v := nox_xxx_wndGetChildByID_46B0C0(root, 10028).draw_data.field_0&4 != 0
	nox_xxx_wnd_46ABB0(nox_xxx_wndGetChildByID_46B0C0(root, 10031), C.int(bool2int(v)))
	v = nox_xxx_wndGetChildByID_46B0C0(root, 10015).draw_data.field_0&4 != 0
	sub_46AD20((*C.uint)(unsafe.Pointer(root)), 10016, 10017, C.int(bool2int(v)))
}

//export sub_460D50
func sub_460D50() C.int {
	// Destroys the windows of the quick bar, and clears them.
	destroy := func(p *uint32) C.int {
		res := C.int(nox_xxx_windowDestroyMB_46C4E0(winAt(C.uint32_t(*p))))
		*p = 0
		return res
	}
	for _, v := range []*C.uint32_t{
		&C.dword_5d4594_1049500, &C.dword_5d4594_1049504, &C.dword_5d4594_1049520,
		&C.dword_5d4594_1049508, &C.dword_5d4594_1049512, &C.dword_5d4594_1049516,
	} {
		destroy((*uint32)(unsafe.Pointer(v)))
	}
	for off := uintptr(1048404); off < 1049684; off += 256 {
		destroy(memmap.PtrUint32(0x5D4594, off))
		for k := uintptr(0); k < 5; k++ {
			destroy(memmap.PtrUint32(0x5D4594, off+4+4*k))
			destroy(memmap.PtrUint32(0x5D4594, off+24+4*k))
		}
	}
	destroy(memmap.PtrUint32(0x5D4594, 1048148))
	var res C.int
	for off := uintptr(1048152); off < 1048164; off += 4 {
		res = destroy(memmap.PtrUint32(0x5D4594, off))
	}
	C.dword_5d4594_1049532 = 0
	*memmap.PtrUint32(0x5D4594, 1047928) = 0
	C.dword_5d4594_1047932 = 0
	return res
}

//export sub_4A61E0
func sub_4A61E0(a1 *C.uint32_t, a2 C.int, a3 *C.uchar) *C.uchar {
	// Finds the color a3 in the 32 colors of a2, and (for a2 = 1) sets the flags of the children of
	// the window by the id of a1, by it; sets the value of a1 (at 32) to a2 and its number (9 for
	// none, for a2 = 1).
	type colorRGB24 [3]byte
	c := unsafe.Slice((*uint8)(unsafe.Pointer(a3)), 3)
	colors := unsafe.Slice((*colorRGB24)(memmap.PtrOff(0x5D4594, uintptr(1307796+96*int(a2)))), 33)
	id := int(int32(*a1))
	root := winAt(C.dword_5d4594_1308084)
	v3 := uint32(0)
	found := true
	for colors[v3][0] != c[0] || colors[v3][1] != c[1] || colors[v3][2] != c[2] {
		v3++
		if v3 >= 0x20 {
			found = false
			break
		}
	}
	res := unsafe.Pointer(&colors[v3][1])
	if found && a2 == 1 {
		nox_xxx_wnd_46ABB0(nox_xxx_wndGetChildByID_46B0C0(root, id-10), 1)
		w := nox_xxx_wndGetChildByID_46B0C0(root, id+10)
		w.draw_data.field_0 |= 6
		res = unsafe.Pointer(w)
	}
	if v3 == 32 && a2 == 1 {
		res = intPtr(nox_xxx_wnd_46ABB0(nox_xxx_wndGetChildByID_46B0C0(root, id-10), 0))
		v3 = 9
	}
	(*windowWidgetInt24)(unsafe.Pointer(a1)).WidgetData = uint32(uint16(a2)) | uint32(uint16(v3))<<16
	return (*C.uchar)(res)
}
