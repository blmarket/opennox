package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern uint32_t nox_color_white_2523948;
extern uint32_t dword_5d4594_1049864;
extern uint32_t dword_5d4594_1062480;
extern uint32_t dword_5d4594_1063636;
extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1193712;
extern uint32_t dword_5d4594_1046868;
extern uint32_t dword_5d4594_1047516;
extern uint32_t dword_5d4594_1046932;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the draws of the windows of the world (of their images and the static texts of
// their children), of the slot of the secondary weapon of the inventory, of the icon of the
// observer mode, and of the icons of the pages of the book, ported to Go. They keep their C names
// and signatures, for the C code that calls them.

//export sub_438E30
func sub_438E30(a1 *C.uint32_t, a2 C.int) C.int {
	// Draws the window a1 of the world: its image (the one at 76 for the flags 2 or 4 of its draw
	// data at 36, the one at 60 otherwise) at its position and its point of the images (at 96 and
	// 100), then the static texts of its children (of the first one at 400 and the next ones at
	// 388; of the style 2048 at 44, not hidden of the flag 0x10 at 4): the strings of the first
	// word of the data of their widgets (at 32), in white, of their fonts (at 236), styled, at the
	// position of a1 and their offsets (at 16 and 20).
	win := (*C.nox_window)(unsafe.Pointer(a1))
	x, y := winPos(unsafe.Pointer(win))
	dy := int32(win.draw_data.img_py)
	img := win.draw_data.bg_image
	if win.draw_data.field_0&6 != 0 {
		img = win.draw_data.hl_image
	}
	nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(img), int(x+int32(win.draw_data.img_px)), int(y+dy))
	for c := win.field_100; c != nil; c = c.prev {
		if c.flags&0x10 == 0 && c.draw_data.style == 2048 {
			s := (*wchar2_t)(*(*unsafe.Pointer)(c.widget_data))
			nox_xxx_drawSetTextColor_434390(int(int32(C.nox_color_white_2523948)))
			nox_xxx_drawStringStyle_43F7B0(c.draw_data.font, s, int(x+int32(c.off_x)), int(y+int32(c.off_y)))
		}
	}
	return 1
}

//export sub_4625D0
func sub_4625D0(a1 *C.uint32_t) C.int {
	// Draws the slot of the secondary weapon of the inventory (but in the mode 5 at 1049864), for
	// the window a1 of a bottom below the top of the screen (of its position and its height,
	// signed): in white, the drawable of the cell of the weapon (at 1062480, if any, of its
	// drawable at 0, if any) at the middle of a1 (of the halves of its size, signed) by its
	// function at 300 (of the viewport at 1049732), and the name of the key of the swap (35, of
	// its first one) at 22 and 41 of a1, of the font at 1063636.
	if C.dword_5d4594_1049864 == 5 {
		return 1
	}
	win := (*C.nox_window)(unsafe.Pointer(a1))
	var px, py C.uint
	nox_client_wndGetPosition_46AA60(win, &px, &py)
	var w, h C.int
	nox_window_get_size(win, &w, &h)
	x, y := int32(px), int32(py)
	if y+int32(h) > 0 {
		nox_xxx_drawSetTextColor_434390(int(int32(C.nox_color_white_2523948)))
		cell := (*nativeInventoryCell)(intPtr(C.int(C.dword_5d4594_1062480)))
		if cell != nil && cell.field_0 != nil {
			dr := AsDrawableP(unsafe.Pointer(cell.field_0))
			dr.PosVec.X = int(x + int32(w)/2)
			dr.PosVec.Y = int(y + int32(h)/2)
			ccall.CallVoidPtr2(dr.DrawFuncPtr, memmap.PtrOff(0x5D4594, 1049732), unsafe.Pointer(cell.field_0))
		}
		if s := sub_42E8E0(35, 1); s != nil {
			nox_xxx_drawString_43F6E0(intPtr(C.int(C.dword_5d4594_1063636)), s, int(x+22), int(y+41))
		}
	}
	return 1
}

//export sub_48C9F0
func sub_48C9F0(a1 *C.int) C.int {
	// Draws the icon of the observer mode (of a player at dword_8531A0_2576): its tooltip (of the
	// draw data at 36 of the window at 1193712) of the string of the mode, and the image of the
	// window a1 (at 60) at its position and its point of the images (at 96 and 100).
	win := (*C.nox_window)(unsafe.Pointer(a1))
	x, y := winPos(unsafe.Pointer(win))
	x += int32(win.draw_data.img_px)
	y += int32(win.draw_data.img_py)
	if C.dword_8531A0_2576 != 0 {
		s := nox_strman_loadString_40F1D0(internCStr("observermode"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\guiobs.c"), 41)
		nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(intPtr(C.int(C.dword_5d4594_1193712+36))), s)
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(win.draw_data.bg_image), int(x), int(y))
	}
	return 1
}

//export nox_xxx_bookDrawIconFn_45CB30
func nox_xxx_bookDrawIconFn_45CB30(a1 *C.uint32_t) C.int {
	// Draws the icon of the page of the book (at 1046868) at the position of the window a1, of the
	// spell of its index (at 1046932, of the spells at 1046960): of the page 0, the icon of the
	// spell (of a player at 1047516 of a class at 2251) or of the ability (of no class); of the
	// page 1, the icon of the creature (of the spell and 74) of the conjurers (of the class 2) of
	// the flag at 4232 or of the game flag 0x2000 but not 0x1000; none otherwise.
	pl := AsPlayerP(intPtr(C.int(C.dword_5d4594_1047516)))
	spell := func() uint32 {
		return memmap.Uint32(0x5D4594, 1046960+4*uintptr(C.dword_5d4594_1046932))
	}
	var img unsafe.Pointer
	if C.dword_5d4594_1046868 != 0 {
		type bookFlagsRec struct {
			_    [4232]byte
			Flag uint32
		}
		if C.dword_5d4594_1046868 != 1 || uint8(pl.PlayerClass()) != 2 ||
			(*bookFlagsRec)(unsafe.Pointer(pl)).Flag == 0 && (!nox_common_gameFlags_check_40A5C0(0x2000) || nox_common_gameFlags_check_40A5C0(4096)) {
			return 1
		}
		img = nox_xxx_spellIcon_424A90(int(int32(spell() + 74)))
	} else if uint8(pl.PlayerClass()) != 0 {
		img = nox_xxx_spellIcon_424A90(int(int32(spell())))
	} else {
		img = unsafe.Pointer(nox_xxx_spellGetAbilityIcon_425310(int(int32(spell())), 0))
	}
	if img != nil {
		x, y := winPos(unsafe.Pointer(a1))
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(img), int(x), int(y))
	}
	return 1
}
