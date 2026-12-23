package legacy

/*
#include "defs.h"
extern nox_render_data_t* nox_draw_curDrawData_3799572;
extern unsigned int dword_5d4594_1046492;
extern uint32_t dword_5d4594_1046528;
extern uint32_t dword_5d4594_1046532;
extern uint32_t dword_5d4594_1046536;
extern uint32_t dword_5d4594_1523028;
extern uint32_t dword_5d4594_1523032;
extern uint32_t dword_5d4594_1523036;
extern uint32_t dword_5d4594_1523040;
extern uint32_t dword_5d4594_1523044;
extern uint32_t dword_5d4594_1523048;
extern uint32_t dword_587000_129656;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the clips of the columns of the draws, of the draws of the images of the progress
// bars and of the windows of the lists of the rules, of the inits of the tables of the colors of
// the draws of the magic and of the tails of the arrows, and of the hides of the window of the
// options of the servers, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

//export sub_49F780
func sub_49F780(xLeft, a2 C.int) *C.int4 {
	// Sets the clip of the draw data to its columns xLeft to a2 (of its clip, of its rows), of
	// nox_client_copyRect_49F6F0: its result.
	d := C.nox_draw_curDrawData_3799572
	x := xLeft
	if xLeft < d.clip.min_x {
		x = d.clip.min_x
	}
	x2 := a2
	if a2 > d.clip.max_x {
		x2 = d.clip.max_x
	}
	return nox_client_copyRect_49F6F0(x, d.clip.min_y, x2-x, d.clip.max_y-d.clip.min_y)
}

//export sub_4CB1A0
func sub_4CB1A0(a1 *C.uint32_t, a2 C.int) C.int {
	// Draws the progress bar a1 of images (of its draw data a2): its image at 24 of a2, if any, at
	// its position, clipped to its height (at 12) and to its width (at 8) of its value (at 32, of
	// 100, unsigned), for a width not 0; of the flag and the rectangles of the drawing data saved
	// before and restored after.
	type progressWin246 struct {
		_      [8]byte
		Width  uint32 // 2, 8
		Height uint32 // 3, 12
		_      [16]byte
		Val    uint32 // 8, 32
	}
	p := unsafe.Pointer(a1)
	img := unsafe.Pointer(asWindowDataP(intPtr(a2)).BgImageHnd)
	var x, y C.uint
	nox_client_wndGetPosition_46AA60((*C.nox_window)(p), &x, &y)
	nox_xxx_wndDraw_49F7F0()
	pw := (*progressWin246)(p)
	w := int32(pw.Width * pw.Val / 100)
	nox_client_copyRect_49F6F0(C.int(x), C.int(y), C.int(w), C.int(pw.Height))
	if img != nil && w > 0 {
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(img), int(int32(x)), int(int32(y)))
	}
	sub_49F860()
	return 1
}

// flagAt is the low byte of the flags (at 4) of the window v.
func flagAt(v C.uint32_t) uint8 {
	return uint8(AsWindowP(intPtr(C.int(v))).Flags)
}

//export sub_4CEED0
func sub_4CEED0(a1, a2 C.int) C.int {
	// Draws the window a1 of the lists of the rules (of its draw data a2): its image at 24 of a2
	// for its flag 0x80 at 4 (of its low byte as signed), else a rectangle of its size (at 8 and
	// 12) for a color at 20 of a2 (not the transparent 0x80000000). Then it hides the windows at
	// 1523040, 1523044 and 1523048 (of their flags 8 at 4) for no selection of the list at 1523028
	// (of the event 16404, negative), else shows them (the second one for none of the game flags
	// 0xC000); and of the focus on the window of the id 10171, it shows the button at 1523036 for a
	// string of the entry at 1523032 (of the event 16413, of a first char), else hides it.
	win := intPtr(a1)
	wd := asWindowDataP(intPtr(a2))
	var x, y C.uint
	nox_client_wndGetPosition_46AA60((*C.nox_window)(win), &x, &y)
	if int8(uint8(AsWindowP(win).Flags)) >= 0 {
		if wd.BgColorVal != 0x80000000 {
			nox_client_drawRectFilledOpaque_49CE30(int(int32(x)), int(int32(y)), int(int32(uint32(AsWindowP(win).SizeVal.X))), int(int32(uint32(AsWindowP(win).SizeVal.Y))))
		}
	} else {
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(unsafe.Pointer(wd.BgImageHnd)), int(int32(x)), int(int32(y)))
	}
	v2 := int32(callField94(winAt(C.dword_5d4594_1523028), 16404, 0, 0))
	v3 := flagAt(C.dword_5d4594_1523040)
	if v2 < 0 {
		if v3&8 != 0 {
			nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1523040), 0)
		}
		if flagAt(C.dword_5d4594_1523044)&8 != 0 {
			nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1523044), 0)
		}
		if flagAt(C.dword_5d4594_1523048)&8 != 0 {
			nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1523048), 0)
		}
	} else {
		if v3&8 == 0 {
			nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1523040), 1)
		}
		if flagAt(C.dword_5d4594_1523044)&8 == 0 && !nox_common_gameFlags_check_40A5C0(0xC000) {
			nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1523044), 1)
		}
		if flagAt(C.dword_5d4594_1523048)&8 == 0 {
			nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1523048), 1)
		}
	}
	v4 := intPtr(C.int(callField94(winAt(C.dword_5d4594_1523032), 16413, 0, 0)))
	v5 := unsafe.Pointer(nox_xxx_wndGetFocus_46B4F0())
	if v5 != nil && *(*uint32)(v5) == 10171 {
		if v4 != nil && *(*uint16)(v4) != 0 {
			if flagAt(C.dword_5d4594_1523036)&8 == 0 {
				nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1523036), 1)
				return 1
			}
		} else if flagAt(C.dword_5d4594_1523036)&8 != 0 {
			nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1523036), 0)
		}
	}
	return 1
}

//export sub_4B5CD0
func sub_4B5CD0() C.int {
	// Sets the tables of the colors of the draws: at 1312500, 64 of black but the last one (of 85,
	// 153 and 255: of the quotients by 63 of a char counted down from 0, of the C code); at 1312756,
	// 32 of yellows of 255*i/32 (and at 1312884, 32 of 255 and 255 less them, of reds to yellows),
	// at 1313012, 64 of grays of 255*i/63, and at 1313268, 64 of 255*i/63 and 50 and 50. Its result
	// is the last color.
	for i := 0; i < 64; i++ {
		v := int(uint8(int8(-i) / 63))
		*memmap.PtrUint32(0x5D4594, uintptr(1312500+4*i)) = uint32(nox_color_rgb_4344A0(v/3, 3*v/5, v))
	}
	for i := 0; i < 32; i++ {
		v := 255 * i / 32
		*memmap.PtrUint32(0x5D4594, uintptr(1312756+4*i)) = uint32(nox_color_rgb_4344A0(v, v, 0))
		*memmap.PtrUint32(0x5D4594, uintptr(1312884+4*i)) = uint32(nox_color_rgb_4344A0(255, 255-v, 0))
	}
	for i := 0; i < 64; i++ {
		v := 255 * i / 63
		*memmap.PtrUint32(0x5D4594, uintptr(1313012+4*i)) = uint32(nox_color_rgb_4344A0(v, v, v))
	}
	var res C.uint32_t
	for i := 0; i < 64; i++ {
		res = nox_color_rgb_4344A0(255*i/63, 50, 50)
		*memmap.PtrUint32(0x5D4594, uintptr(1313268+4*i)) = uint32(res)
	}
	return C.int(res)
}

//export nox_xxx_guiServerOptionsHide_4597E0
func nox_xxx_guiServerOptionsHide_4597E0(a1 C.int) *C.int {
	// Hides the window of the options of the servers (at 1046492, if any): it clears the focus of
	// a child of it, destroys it (reset after), frees its options and its players (of sub_456D60),
	// and its windows (of sub_4BE610 and sub_4AD820, and the ones at 1046532, 1045516, 1046528 and
	// 1046536, reset). For a1, it frees the list at 1045956 (of its first item, freed, as its
	// result) and sets the flag at 129656 of 0x587000; else its result is nil.
	if C.dword_5d4594_1046492 != 0 {
		focus := nox_xxx_wndGetFocus_46B4F0()
		if nox_window_is_child(winAt(C.dword_5d4594_1046492), focus) != 0 {
			nox_xxx_windowFocus_46B500(nil)
		}
		nox_xxx_windowDestroyMB_46C4E0(winAt(C.dword_5d4594_1046492))
		C.dword_5d4594_1046492 = 0
		sub_456D60(0)
		sub_4BE610()
		C.dword_5d4594_1046532 = 0
		sub_4557D0(0)
		C.dword_5d4594_1046528 = 0
		sub_4AD820()
		C.dword_5d4594_1046536 = 0
	}
	if a1 == 0 {
		return nil
	}
	res := sub_57ADF0((*C.int)(memmap.PtrOff(0x5D4594, 1045956)))
	C.dword_587000_129656 = 1
	return res
}
