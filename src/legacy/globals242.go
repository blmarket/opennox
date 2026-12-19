package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern uint32_t dword_5d4594_1045540;
extern uint32_t dword_5d4594_1045544;
extern uint32_t dword_5d4594_1045548;
extern uint32_t dword_5d4594_1045596;
extern uint32_t dword_5d4594_1045684;
extern uint32_t dword_5d4594_1045688;
extern uint32_t dword_5d4594_1045692;
extern uint32_t dword_5d4594_1063636;
extern uint32_t dword_5d4594_1098456;
extern uint32_t dword_5d4594_1098576;
extern uint32_t dword_5d4594_1098600;
extern uint32_t nox_color_white_2523948;
extern unsigned int nox_player_netCode_85319C;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the draws of the windows of the options of the servers, of the lists of the
// players of the options of the servers, of the inventory, and of the instructions of the repairs
// of the shops, ported to Go. They keep their C names and signatures, for the C code that calls
// them.

//export sub_454A90
func sub_454A90(a1, a2 C.int) C.int {
	// Draws the window a1 of the options of the servers (of its draw data a2, as the lists of
	// them). Of the window at 1045540 shown (of the flag 8 at 4), it shows the window at 1045544 (of
	// its flag 8) for a string of the first one (of the event 16413 of its function, of a first
	// char), else hides it; then it shows the window at 1045548 for a selection of the window at
	// 1045596 (of the event 16404, not negative), else hides it.
	drawServOptsList(a1, a2)
	if (*[5]uint8)(intPtr(C.int(C.dword_5d4594_1045540)))[4]&8 != 0 {
		v2 := intPtr(C.int(callField94(winAt(C.dword_5d4594_1045540), 16413, 0, 0)))
		if v2 != nil && *(*uint16)(v2) != 0 {
			if (*[5]uint8)(intPtr(C.int(C.dword_5d4594_1045544)))[4]&8 == 0 {
				nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1045544), 1)
			}
		} else if (*[5]uint8)(intPtr(C.int(C.dword_5d4594_1045544)))[4]&8 != 0 {
			nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1045544), 0)
		}
	}
	v3 := int32(callField94(winAt(C.dword_5d4594_1045596), 16404, 0, 0))
	v4 := (*[5]uint8)(intPtr(C.int(C.dword_5d4594_1045548)))[4]
	if v3 < 0 {
		if v4&8 != 0 {
			nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1045548), 0)
		}
	} else if v4&8 == 0 {
		nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1045548), 1)
	}
	return 1
}

// playersChild is the child id of the window of the lists of the players of the options of the
// servers (at 1045684).
func playersChild(id int) *nox_window {
	return nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1045684), id)
}

//export sub_456640
func sub_456640(a1, a2 C.int) C.int {
	// Draws the window a1 of the lists of the players of the options of the servers (of its draw
	// data a2, as the lists of them; after a lookup of the team of the player, of no use). For a
	// host (of the game flag 1, not 0x8000, nor of sub_40A740), it hides the child 10503 of the
	// window at 1045684 for no selection of its child 10502 (of the event 16404, negative), else
	// shows it (after the event 16404 of its child 10501: the C code compares the word of its
	// result, unsigned, to 0, which gcc drops, so its result is not read). Then, for no selection
	// of the child 10502 (of the event again), it hides the windows at 1045688 and 1045692.
	nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
	drawServOptsList(a1, a2)
	if nox_common_gameFlags_check_40A5C0(1) && !nox_common_gameFlags_check_40A5C0(0x8000) && sub_40A740() == 0 {
		if int32(callField94(playersChild(10502), 16404, 0, 0)) < 0 {
			nox_xxx_wnd_46ABB0(playersChild(10503), 0)
		} else {
			callField94(playersChild(10501), 16404, 0, 0)
			nox_xxx_wnd_46ABB0(playersChild(10503), 1)
		}
	}
	if int32(callField94(playersChild(10502), 16404, 0, 0)) < 0 {
		nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1045688), 0)
		nox_xxx_wnd_46ABB0(winAt(C.dword_5d4594_1045692), 0)
	}
	return 1
}

//export nox_xxx_inventoryDrawProc_466580
func nox_xxx_inventoryDrawProc_466580(a1 *C.uint32_t) C.int {
	// Draws the window a1 of the inventory: its image (the one at 76 for the flag at 1049868, the
	// one at 60 otherwise) at its position, and in white, the name of the key of the inventory (35,
	// of its first one) at 19 and 102 of it, of the font at 1063636. (Its size is read, of no use.)
	win := (*C.nox_window)(unsafe.Pointer(a1))
	var px, py C.uint
	nox_client_wndGetPosition_46AA60(win, &px, &py)
	var w, h C.int
	nox_window_get_size(win, &w, &h)
	x, y := int32(px), int32(py)
	p := unsafe.Pointer(a1)
	var img unsafe.Pointer
	if memmap.Uint8(0x5D4594, 1049868) != 0 {
		img = (*[20]unsafe.Pointer)(p)[19]
	} else {
		img = (*[20]unsafe.Pointer)(p)[15]
	}
	nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(img), int(x), int(y))
	nox_xxx_drawSetTextColor_434390(int(int32(C.nox_color_white_2523948)))
	if s := sub_42E8E0(35, 1); s != nil {
		nox_xxx_drawString_43F6E0(intPtr(C.int(C.dword_5d4594_1063636)), s, int(x+19), int(y+102))
	}
	return 1
}

//export sub_478BC0
func sub_478BC0(a1 *C.int) *wchar2_t {
	// Draws the instructions of the repairs of the shop: in white, the image of the repairs (at
	// 1098456) at the point a1, and their string (at 1098600; loaded once, of the file of the shop)
	// wrapped in the child 3806 of the window of the shop (at 1098576), of a margin of 8, of no
	// font. Returns the result of the draw (as a pointer), or none of no string.
	v1 := nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1098576), 3806)
	var px, py C.uint
	nox_client_wndGetPosition_46AA60(v1, &px, &py)
	var w, h C.int
	nox_window_get_size(v1, &w, &h)
	nox_xxx_drawSetTextColor_434390(int(int32(C.nox_color_white_2523948)))
	p := unsafe.Pointer(a1)
	nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(C.int(C.dword_5d4594_1098456))), int(int32(*(*uint32)(p))), int(int32((*[2]uint32)(p)[1])))
	if C.dword_5d4594_1098600 == 0 {
		// (Of the string at 1098600 for the output of the load: none, then.)
		s := nox_strman_loadString_40F1D0(internCStr("RepairInstructions"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\GUIShop.c"), 628)
		C.dword_5d4594_1098600 = C.uint32_t(uintptr(unsafe.Pointer(s)))
		if s == nil {
			return nil
		}
	}
	s := (*wchar2_t)(intPtr(C.int(C.dword_5d4594_1098600)))
	x, y := int32(px), int32(py)
	r := nox_xxx_drawStringWrap_43FAF0(nil, s, int(x+8), int(y+8), int(int32(w)-16), int(int32(h)-16))
	return (*wchar2_t)(intPtr(C.int(r)))
}
