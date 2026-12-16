package legacy

/*
#include <stdlib.h>
#include <string.h>

#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME5_2.h"
#include "client__drawable__drawable.h"
#include "client__gui__guiinput.h"
#include "client__gui__guisumn.h"
#include "client__gui__tooltip.h"
#include "client__gui__window.h"
#include "client__shell__inputcfg__inputcfg.h"
#include "client__system__ctrlevnt.h"
#include "client__video__draw_common.h"
#include "common__net_list.h"
#include "input_common.h"
#include "memmap.h"

extern uint32_t dword_8531A0_2572;
extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1320932;
extern uint32_t dword_5d4594_1320936;
extern uint32_t dword_5d4594_1320940;
extern uint32_t dword_5d4594_1320944;
extern uint32_t dword_5d4594_1320948;
extern uint32_t dword_5d4594_1320964;
extern uint32_t dword_5d4594_1320968;
extern uint32_t dword_5d4594_1320972;
extern uint32_t dword_5d4594_1320988;
extern uint32_t dword_5d4594_1320992;
extern uint32_t dword_5d4594_1321032;
extern uint32_t dword_5d4594_1321040;
extern uint32_t dword_5d4594_1321044;
extern uint32_t dword_5d4594_1321196;
extern uint32_t dword_5d4594_1321204;
extern uint32_t dword_5d4594_1321216;
extern uint32_t dword_5d4594_1321228;
extern uint32_t dword_5d4594_1321232;
extern nox_window* dword_5d4594_1321244;
extern nox_window* dword_5d4594_1321248;
extern uint32_t dword_5d4594_1321252;
extern int nox_win_width;
extern int nox_win_height;
extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_yellow_2589772;
extern uint32_t nox_color_violet_2598268;

void nox_common_writecfgfile(char* a1);

static int c299_call94(void* win, int msg, int a3, int a4) {
	return nox_window_call_field_94_fnc((nox_window*)win, msg, a3, a4, "globals299.go", 0);
}
static void c299_call_draw_300(uint32_t dr, void* vp) {
	(*(void (**)(void*, uint32_t))(uintptr_t)(dr + 300))(vp, dr);
}
static void c299_set_vote_funcs(uint32_t w) {
	nox_window_set_all_funcs((nox_window*)(uintptr_t)w, 0, sub_4C3410, 0);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_4C0630
func sub_4C0630(a1 C.int, a2 C.uint, a3 C.uint) C.int {
	var a1a C.int2
	a1a.field_4 = C.int(a3 >> 16)
	a1a.field_0 = C.int(uint16(a3))
	w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1320940)))
	if a2 == 5 {
		v12 := C.nox_xxx_wndGetChildByID_46B0C0(w, 3704)
		if bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(v12)), a1a.field_0, a1a.field_4)) {
			v13 := u32Ptr(uint32(uint8(sub_4C0910(&a1a))))
			if ldU32(v13, 4) != 0 {
				C.nox_xxx_wndSetCaptureMain_46ADC0(w)
				C.nox_xxx_setKeybTimeout_4160D0(2)
				*(*C.int2)(memmap.PtrOff(0x5D4594, 1319276)) = a1a
				C.dword_5d4594_1320968 = C.uint32_t(ldU32(v13, 0))
				cnt := int(ldU32(v13, 4))
				stU32(u32Ptr(uint32(C.dword_5d4594_1320968)), 128, ldU32(v13, (cnt+1)*4))
				stU32(v13, (cnt+1)*4, 0)
				C.nox_xxx_cursorSetDraggedItem_477690((*C.nox_drawable)(u32Ptr(uint32(C.dword_5d4594_1320968))))
				v15 := uint32(cnt - 1)
				stU32(v13, 4, v15)
				if v15 == 0 {
					stU32(v13, 0, 0)
				}
				C.dword_5d4594_1320972 = C.uint32_t(uintptr(v13))
				*memmap.PtrUint32(0x5D4594, 1320304) = 0
				C.nox_xxx_clientPlaySoundSpecial_452D80(791, 100)
			}
		}
		return 1
	}
	if a2 <= 5 || a2 > 7 {
		return 0
	}
	v3 := C.nox_xxx_wndGetCaptureMain_46AE00()
	if uintptr(unsafe.Pointer(v3)) == uintptr(C.dword_5d4594_1320940) {
		C.nox_xxx_wndClearCaptureMain_46ADE0(w)
		w = (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1320940)))
	}
	if C.dword_5d4594_1320968 == 0 {
		return 1
	}
	if memmap.Uint32(0x5D4594, 1320304) != 0 {
		if memmap.Uint32(0x5D4594, 1320304) == 1 {
			v8 := C.nox_xxx_wndGetChildByID_46B0C0(w, 3705)
			if !bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(v8)), a1a.field_0, a1a.field_4)) {
				C.nox_xxx_clientTrade_0_4C08E0(C.int(C.dword_5d4594_1320968))
			} else {
				v9 := int32(memmap.Uint32(0x5D4594, 1319276)) - int32(a1a.field_0)
				v10 := int32(memmap.Uint32(0x5D4594, 1319280)) - int32(a1a.field_4)
				if !bool(C.nox_xxx_checkKeybTimeout_4160F0(3, C.uint(gameFPS()/3))) && v9*v9+v10*v10 < 100 {
					C.nox_xxx_clientTrade_0_4C08E0(C.int(C.dword_5d4594_1320968))
				}
			}
		}
	} else {
		v5 := C.nox_xxx_wndGetChildByID_46B0C0(w, 3704)
		if bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(v5)), a1a.field_0, a1a.field_4)) {
			v6 := int32(memmap.Uint32(0x5D4594, 1319276)) - int32(a1a.field_0)
			v7 := int32(memmap.Uint32(0x5D4594, 1319280)) - int32(a1a.field_4)
			if !bool(C.nox_xxx_checkKeybTimeout_4160F0(2, C.uint(gameFPS()/3))) && v6*v6+v7*v7 < 100 {
				C.nox_xxx_clientTrade_0_4C08E0(C.int(C.dword_5d4594_1320968))
			}
		} else {
			C.nox_xxx_clientTrade_0_4C08E0(C.int(C.dword_5d4594_1320968))
		}
	}
	p972 := u32Ptr(uint32(C.dword_5d4594_1320972))
	idx := ldU32(p972, 4)
	stU32(p972, 4, idx+1)
	stU32(p972, int(4*idx+8), ldU32(u32Ptr(uint32(C.dword_5d4594_1320968)), 128))
	if ldU32(p972, 4) == 1 {
		stU32(p972, 0, uint32(C.dword_5d4594_1320968))
	}
	C.nox_xxx_cursorResetDraggedItem_4776A0()
	C.dword_5d4594_1320968 = 0
	C.dword_5d4594_1320972 = 0
	return 1
}

//export sub_4C0910
func sub_4C0910(a1 *C.int2) C.char {
	v1 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1320940))), 3704)
	var v8, v9 C.uint
	C.nox_client_wndGetPosition_46AA60(v1, &v8, &v9)
	var v5 C.int
	var v10 C.int4
	for v7 := 0; v7 < 2; v7++ {
		v2 := C.int(v7 * 50)
		for v3 := 0; v3 < 2; v3++ {
			i := C.int(v3 * 50)
			v10.field_0 = i + C.int(v8)
			v10.field_8 = i + C.int(v8) + 50
			v10.field_4 = v2 + C.int(v9)
			v10.field_C = v2 + C.int(v9) + 50
			v5 = C.nox_xxx_pointInRect_4281F0(a1, &v10)
			if v5 != 0 {
				return C.char(uintptr(memmap.PtrOff(0x5D4594, uintptr(1319284+140*(v7+2*v3)))))
			}
		}
	}
	return C.char(v5)
}

//export sub_4C0C90
func sub_4C0C90(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 == 16391 {
		v3 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		if v3 == 3708 {
			C.nox_xxx_clientTrade_4C0CE0()
		} else if v3 == 3710 {
			C.nox_xxx_func_4C0610()
			return 0
		}
	}
	return 0
}

//export sub_4C0D00
func sub_4C0D00() C.int {
	w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1320940)))
	var v19, v20, v21, v22 C.uint
	C.nox_gui_getWindowOffs_46AA20(w, &v21, &v22)
	C.nox_window_get_size(w, (*C.int)(unsafe.Pointer(&v20)), (*C.int)(unsafe.Pointer(&v19)))
	x0, y0 := C.int(v21), C.int(v22)
	C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1320164))), x0, y0)
	C.c299_call94(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 3711)), 16385, C.int(uintptr(memmap.PtrOff(0x5D4594, 1320240))), 0)
	C.c299_call94(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 3712)), 16385, C.int(uintptr(memmap.PtrOff(0x5D4594, 1320868))), 0)
	C.c299_call94(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 3713)), 16385, C.int(uintptr(memmap.PtrOff(0x5D4594, 1320100))), 0)
	img184 := (*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1320184)))
	C.nox_client_drawImageAt_47D2C0(img184, x0+C.int(memmap.Uint32(0x587000, 183696))-64, y0+C.int(memmap.Uint32(0x587000, 183700))-64)
	C.nox_client_drawImageAt_47D2C0(img184, x0+C.int(memmap.Uint32(0x587000, 183704))-64, y0+C.int(memmap.Uint32(0x587000, 183708))-64)

	v3 := unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 3708))
	if C.dword_5d4594_1320944 != 0 {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1320172))), x0, y0)
	} else if ldU32(v3, 9*4)&4 != 0 {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1320168))), x0, y0)
	}
	if C.dword_5d4594_1320948 != 0 {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1320176))), x0, y0)
	}
	v4 := unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 3710))
	if memmap.Uint32(0x5D4594, 1320960) != 0 || ldU32(v4, 9*4)&4 != 0 {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1320180))), x0, y0)
	}

	v18 := int32(C.nox_xxx_guiFontHeightMB_43F320(nil))
	var v23 [32]C.wchar2_t
	drawGrid := func(childID C.int, baseOff uintptr) {
		var px, py C.uint
		C.nox_client_wndGetPosition_46AA60(C.nox_xxx_wndGetChildByID_46B0C0(w, childID), &px, &py)
		for row := 0; row < 2; row++ {
			dy := int32(row * 50)
			for col := 0; col < 2; col++ {
				dx := int32(col * 50)
				slot := memmap.PtrOff(0x5D4594, baseOff+uintptr(row*140+col*280))
				if ldU32(slot, 4) != 0 {
					dr := ldU32(slot, 0)
					drPtr := u32Ptr(dr)
					stU32(drPtr, 12, uint32(dx+int32(px)+25))
					stU32(drPtr, 16, uint32(int32(py)+dy+25))
					C.c299_call_draw_300(C.uint32_t(dr), memmap.PtrOff(0x5D4594, 1320188))
					c299_swprintf_d(&v23[0], C.int(ldU32(slot, 4)))
					C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
					C.nox_xxx_drawString_43F6E0(nil, &v23[0], C.int(dx+int32(px)+5), C.int(int32(py)+dy+5))
					v9 := int32(py) + dy + 50
					c299_swprintf_d(&v23[0], C.int(ldU32(slot, 34*4)))
					C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_yellow_2589772))
					C.nox_xxx_drawString_43F6E0(nil, &v23[0], C.int(dx+int32(px)+5), C.int(v9-v18-5))
				}
			}
		}
	}
	drawGrid(3704, 1319284)
	drawGrid(3705, 1320308)
	return 1
}

//export sub_4C1120
func sub_4C1120(a1 C.int, a2 C.int, a3 **C.wchar2_t) C.int {
	var a1a C.int2
	a3u := uint32(uintptr(unsafe.Pointer(a3)))
	a1a.field_0 = C.int(uint16(a3u))
	a1a.field_4 = C.int(a3u >> 16)
	w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1320940)))
	var v4 unsafe.Pointer
	v3 := C.nox_xxx_wndGetChildByID_46B0C0(w, 3704)
	if bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(v3)), a1a.field_0, a1a.field_4)) {
		v4 = u32Ptr(uint32(uint8(sub_4C0910(&a1a))))
	} else {
		v5 := C.nox_xxx_wndGetChildByID_46B0C0(w, 3705)
		if bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(v5)), a1a.field_0, a1a.field_4)) {
			v4 = u32Ptr(uint32(uint8(sub_4C11E0((*C.uint32_t)(unsafe.Pointer(&a1a))))))
		} else {
			v4 = unsafe.Pointer(a3)
		}
	}
	if p := ldPtr(v4, 0); p != nil {
		stU32(p, 32*4, ldU32(v4, 2*4))
		v6 := C.nox_xxx_clientAskInfoMb_4BF050((*C.nox_drawable)(p))
		C.nox_xxx_cursorSetTooltip_4776B0(v6)
	}
	return 1
}

//export sub_4C11E0
func sub_4C11E0(a1 *C.uint32_t) C.char {
	v1 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1320940))), 3705)
	var v8, v9 C.uint
	C.nox_client_wndGetPosition_46AA60(v1, &v8, &v9)
	var v5 C.int
	var v10 C.int4
	for v7 := 0; v7 < 2; v7++ {
		v2 := C.int(v7 * 50)
		for v3 := 0; v3 < 2; v3++ {
			i := C.int(v3 * 50)
			v10.field_0 = i + C.int(v8)
			v10.field_8 = i + C.int(v8) + 50
			v10.field_4 = v2 + C.int(v9)
			v10.field_C = v2 + C.int(v9) + 50
			v5 = C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(a1)), &v10)
			if v5 != 0 {
				return C.char(uintptr(memmap.PtrOff(0x5D4594, uintptr(1320308+140*(v7+2*v3)))))
			}
		}
	}
	return C.char(v5)
}

//export nox_xxx_netP2PStartTrade_4C1320
func nox_xxx_netP2PStartTrade_4C1320(a1 C.int) C.int {
	v1 := C.dword_8531A0_2576
	if v1 == 0 || C.dword_5d4594_1320964 == 1 {
		return 0
	}
	C.dword_5d4594_1320964 = 1
	sub_4C1410()
	C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1319844)), (*C.wchar2_t)(intPtr(a1+2)))
	w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1320940)))
	C.nox_xxx_wnd_46ABB0(w, 1)
	C.nox_xxx_showP2PTradeWnd_4C12D0()
	var v5, v6 C.int
	C.nox_window_get_size(w, &v6, &v5)
	C.nox_window_setPos_46A9B0(w, 198, 193)
	v3 := C.nox_xxx_wndGetChildByID_46B0C0(w, 3702)
	C.c299_call94(unsafe.Pointer(v3), 16385, C.int(v1+4704), 0)
	v4 := C.nox_xxx_wndGetChildByID_46B0C0(w, 3703)
	C.c299_call94(unsafe.Pointer(v4), 16385, C.int(uintptr(memmap.PtrOff(0x5D4594, 1319844))), 0)
	C.sub_467BB0()
	return 1
}

//export sub_4C1410
func sub_4C1410() C.int {
	*memmap.PtrUint16(0x5D4594, 1320240) = 0
	*memmap.PtrUint16(0x5D4594, 1320868) = 0
	*memmap.PtrUint16(0x5D4594, 1320100) = 0
	w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1320940)))
	C.c299_call94(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 3702)), 16385, C.int(uintptr(memmap.PtrOff(0x5D4594, 1320976))), 0)
	C.c299_call94(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 3703)), 16385, C.int(uintptr(memmap.PtrOff(0x5D4594, 1320980))), 0)
	clearGrid := func(baseOff uintptr) {
		for row := 0; row < 2; row++ {
			for col := 0; col < 2; col++ {
				slot := memmap.PtrOff(0x5D4594, baseOff+uintptr(row*140+col*280))
				if p := ldPtr(slot, 0); p != nil {
					C.nox_xxx_spriteDelete_45A4B0((*C.nox_drawable)(p))
				}
				stU32(slot, 0, 0)
				stU32(slot, 4, 0)
			}
		}
	}
	clearGrid(1319284)
	clearGrid(1320308)
	var v12 [64]C.wchar2_t
	c299_swprintf_fmt_d(&v12[0], (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1319972)), 0)
	C.c299_call94(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 3711)), 16385, C.int(uintptr(unsafe.Pointer(&v12[0]))), 0)
	C.c299_call94(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 3712)), 16385, C.int(uintptr(unsafe.Pointer(&v12[0]))), 0)
	result := C.c299_call94(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 3713)), 16385, C.int(uintptr(unsafe.Pointer(&v12[0]))), 0)
	C.dword_5d4594_1320944 = 0
	C.dword_5d4594_1320948 = 0
	C.dword_5d4594_1320968 = 0
	C.dword_5d4594_1320972 = 0
	C.dword_5d4594_1320932 = 0
	C.dword_5d4594_1320936 = 0
	return result
}

//export sub_4C1590
func sub_4C1590() C.int {
	if C.dword_5d4594_1320964 == 0 {
		return 0
	}
	sub_4C1410()
	w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1320940)))
	C.nox_window_set_hidden(w, 1)
	C.nox_xxx_wnd_46ABB0(w, 0)
	C.dword_5d4594_1320964 = 0
	return C.sub_467C10()
}

//export nox_xxx_tradeClientAddItem_4C1790
func nox_xxx_tradeClientAddItem_4C1790(a1 C.int) *C.char {
	if C.dword_5d4594_1320964 == 0 {
		return nil
	}
	p1 := intPtr(a1)
	C.dword_5d4594_1320944 = 0
	C.dword_5d4594_1320948 = 0
	tt := C.int(ldU16(p1, 3))
	var v3 unsafe.Pointer
	if ldU8(p1, 2) == 1 {
		if C.dword_5d4594_1320932 != 0 {
			if C.sub_4C18E0(tt, (*C.uint32_t)(u32Ptr(uint32(C.dword_5d4594_1320932)))) != 0 {
				v3 = u32Ptr(uint32(C.dword_5d4594_1320932))
			} else {
				v3 = unsafe.Pointer(C.sub_4C1910(tt))
			}
		} else {
			v3 = unsafe.Pointer(C.sub_4C1910(tt))
		}
	} else {
		if C.dword_5d4594_1320936 != 0 {
			if C.sub_4C18E0(tt, (*C.uint32_t)(u32Ptr(uint32(C.dword_5d4594_1320936)))) != 0 {
				v3 = u32Ptr(uint32(C.dword_5d4594_1320936))
			} else {
				v3 = unsafe.Pointer(C.sub_4C19C0(tt))
			}
		} else {
			v3 = unsafe.Pointer(C.sub_4C19C0(tt))
		}
	}
	if v3 == nil {
		return nil
	}
	if ldU32(v3, 0) == 0 {
		v4 := unsafe.Pointer(C.nox_new_drawable_for_thing(tt))
		stU32(v3, 0, uint32(uintptr(v4)))
		if ldU32(v4, 28*4)&0x13001000 != 0 {
			for i := 0; i < 4; i++ {
				b := ldU8(p1, 11+i)
				if b == 0xFF {
					stU32(v4, (108+i)*4, 0)
				} else {
					stU32(v4, (108+i)*4, uint32(uintptr(C.nox_xxx_modifGetDescById_413330(C.int(b)))))
				}
			}
		}
		stU32(v3, 4, 0)
		stU32(v3, 34*4, 0)
	}
	cnt := ldU32(v3, 4)
	stU32(v3, int(4*cnt+8), uint32(ldU16(p1, 5)))
	stU32(v3, 4, cnt+1)
	res := ldU32(p1, 7) + ldU32(v3, 34*4)
	stU32(v3, 34*4, res)
	C.dword_5d4594_1320932 = 0
	C.dword_5d4594_1320936 = 0
	return (*C.char)(u32Ptr(res))
}

//export sub_4C1B50
func sub_4C1B50(a1 C.int) C.int {
	if C.dword_5d4594_1320964 == 0 {
		return 0
	}
	p1 := intPtr(a1)
	c299_swprintf_d((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1320240)), C.int(ldU32(p1, 2)))
	if ldU32(p1, 6) != 0 {
		c299_swprintf_paren_d((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1320868)), C.int(ldU32(p1, 6)))
	} else {
		C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1320868)), (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1320984)))
	}
	c299_swprintf_d((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1320100)), C.int(ldU32(p1, 10)))
	return C.int(C.nox_wcslen((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1320100))))
}

//export nox_xxx_prepareP2PTrade_4C1BF0
func nox_xxx_prepareP2PTrade_4C1BF0() C.int {
	if C.dword_5d4594_1320964 == 0 || C.dword_8531A0_2576 == 0 {
		return C.int(C.dword_5d4594_1320964)
	}
	v1 := C.dword_8531A0_2576
	sub_4C1410()
	w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1320940)))
	C.c299_call94(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 3702)), 16385, C.int(v1+4704), 0)
	return C.c299_call94(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 3703)), 16385, C.int(uintptr(memmap.PtrOff(0x5D4594, 1319844))), 0)
}

//export nox_xxx_guiDrawSummonBox_4C1FE0
func nox_xxx_guiDrawSummonBox_4C1FE0(a1 *C.uint32_t) C.int {
	mpos := C.nox_client_getMousePos_4309F0()
	v24 := mpos
	st := memmap.Uint8(0x5D4594, 1321200)
	w032 := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1321032)))
	w040 := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1321040)))
	if st == 1 {
		C.dword_5d4594_1320992 += 20
		if int32(C.dword_5d4594_1320992) >= memmap.Int32(0x5D4594, 1321004) {
			C.dword_5d4594_1320992 = C.uint32_t(memmap.Uint32(0x5D4594, 1321004))
			*memmap.PtrUint8(0x5D4594, 1321200) = 2
		}
	} else if st == 3 {
		C.dword_5d4594_1320992 -= 20
		if int32(C.dword_5d4594_1320992) <= memmap.Int32(0x5D4594, 1321000) {
			C.dword_5d4594_1320992 = C.uint32_t(memmap.Uint32(0x5D4594, 1321000))
			*memmap.PtrUint8(0x5D4594, 1321200) = 0
			C.nox_window_set_hidden(w032, 1)
			C.nox_window_set_hidden(w040, 1)
		}
	}
	C.nox_window_setPos_46A9B0(w032, C.int(C.dword_5d4594_1320988), C.int(C.dword_5d4594_1320992))
	C.nox_window_setPos_46A9B0(w040, C.int(C.dword_5d4594_1320988)+27, C.int(C.dword_5d4594_1320992)+12)
	var v28, v29 C.uint
	var v21, v20 C.int
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &v28, &v29)
	C.nox_window_get_size((*C.nox_window)(unsafe.Pointer(a1)), &v21, &v20)
	C.nox_xxx_guiFontHeightMB_43F320(nil)
	if img := memmap.Uint32(0x5D4594, 1320996); img != 0 {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(img)), C.int(C.dword_5d4594_1320988), C.int(C.dword_5d4594_1320992))
	}
	v22, v23 := int32(0), int32(0)
	for off := uintptr(1321064); off < 1321192; off += 32 {
		v2 := memmap.PtrOff(0x5D4594, off)
		if ldU32(v2, -4) != 0 {
			switch ldU8(v2, 8) {
			case 1:
				v22, v23 = 1, 1
			case 2:
				v22, v23 = 1, 2
			case 4:
				v22, v23 = 2, 2
			}
			v3 := int32(v28) + 38*ldI32(v2, 0) + 2
			v5 := int32(v29) + 38*ldI32(v2, 4) + 2
			bw := 38*v22 - 4
			bh := 38*v23 - 4
			if ldU32(v2, 16) != 0 {
				C.nox_client_drawSetColor_434460(C.int(C.nox_color_yellow_2589772))
				stU32(v2, 16, 0)
				C.nox_client_drawRectFilledOpaque_49CE30(C.int(v3), C.int(v5), C.int(bw), C.int(bh))
			} else {
				v6 := C.nox_xxx_guiDrawSummon_4C2440(C.int(ldU32(v2, -8)))
				if v6 != 0 {
					C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(intPtr(v6)), C.int(v3), C.int(v5))
				} else {
					v7 := v3 + bw/2
					v8 := v5 + bh/2
					C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x85B3FC, 956)))
					C.nox_client_drawPoint_4B0BC0(C.int(v7), C.int(v8), 9)
					C.nox_video_drawCircleColored_4C3270(C.int(v7), C.int(v8), 9, C.int(memmap.Int32(0x852978, 4)))
				}
			}
			var v27, v26 C.uint16_t
			var v19 C.uint8_t
			if C.sub_495180(C.int(ldU32(v2, -12)), &v27, &v26, &v19) != 0 {
				var v9 int32
				if uint16(v26) != 0 {
					v9 = bh * int32(uint16(v27)) / int32(uint16(v26))
				}
				if v19 != 0 {
					C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x85B3FC, 984)))
				} else {
					C.nox_client_drawSetColor_434460(C.int(C.nox_color_violet_2598268))
				}
				C.nox_client_drawRectFilledOpaque_49CE30(C.int(bw+v3-2), C.int(v5), 2, C.int(bh))
				if v19 != 0 {
					C.nox_client_drawSetColor_434460(C.int(C.dword_8531A0_2572))
				} else {
					C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x85B3FC, 940)))
				}
				C.nox_client_drawRectFilledOpaque_49CE30(C.int(bw+v3-2), C.int(bh+v5-v9), 2, C.int(v9))
			}
			mpos = v24
		}
	}
	v10 := bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(u32Ptr(uint32(C.dword_5d4594_1321040))), mpos.x, mpos.y))
	if bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(a1)), mpos.x, mpos.y)) || v10 || memmap.Uint32(0x5D4594, 1321212) == 1 {
		var a1a C.int2
		a1a.field_0 = C.int((int32(mpos.x) - int32(v28)) / 38)
		a1a.field_4 = C.int((int32(mpos.y) - int32(v29)) / 38)
		v13 := nox_xxx_wndSummonGet_4C2410(&a1a)
		*memmap.PtrUint32(0x5D4594, 1321212) = 0
		for v14 := C.sub_4C2D60(); v14 != nil; v14 = C.sub_4C2D90(C.int(uintptr(unsafe.Pointer(v14)))) {
			v15 := unsafe.Pointer(C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(ldU32(unsafe.Pointer(v14), 0))))
			if v15 != nil {
				if uintptr(unsafe.Pointer(v14)) == uintptr(uint32(v13)) || v10 {
					stU32(v15, 30*4, ldU32(v15, 30*4)|0x40000000)
					*memmap.PtrUint32(0x5D4594, 1321212) = 1
				} else {
					stU32(v15, 30*4, ldU32(v15, 30*4)&0xBFFFFFFF)
				}
			}
		}
		mpos = v24
	}
	if C.dword_5d4594_1321044 != 0 && !bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(u32Ptr(uint32(C.dword_5d4594_1321044))), mpos.x, mpos.y)) {
		nox_xxx_guiHideSummonWindow_4C2470()
	}
	return 1
}

//export nox_xxx_wndSummonGet_4C2410
func nox_xxx_wndSummonGet_4C2410(a1 *C.int2) C.int {
	if a1 != nil {
		v2 := int32(a1.field_0)
		if v2 >= 0 && v2 < 2 {
			v3 := int32(a1.field_4)
			if v3 >= 0 && v3 < 2 {
				return C.int(memmap.Uint32(0x5D4594, uintptr(1321180+4*(v3+2*v2))))
			}
		}
	}
	return 0
}

//export nox_xxx_guiHideSummonWindow_4C2470
func nox_xxx_guiHideSummonWindow_4C2470() C.int {
	C.nox_xxx_windowDestroyMB_46C4E0((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1321044))))
	C.dword_5d4594_1321044 = 0
	C.dword_5d4594_1321204 = 0
	C.nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
	p := u32Ptr(uint32(C.dword_5d4594_1321040))
	stU32(p, 36, ldU32(p, 36)&0xFFFFFFFD)
	return C.int(C.dword_5d4594_1321040)
}

//export nox_xxx_wndSummonBigButtonProc_4C24B0
func nox_xxx_wndSummonBigButtonProc_4C24B0(a1 C.int, a2 C.int, a3 C.uint) C.int {
	switch a2 {
	case 5, 6:
		return 1
	case 7:
		C.dword_5d4594_1321204 = 0
		var a1a C.int2
		a1a.field_4 = C.int(a3 >> 16)
		a1a.field_0 = C.int(uint16(a3))
		C.nox_xxx_wndSummonCreateList_4C2560(&a1a)
		p := u32Ptr(uint32(C.dword_5d4594_1321040))
		stU32(p, 36, ldU32(p, 36)|2)
		return 1
	case 17:
		p := u32Ptr(uint32(C.dword_5d4594_1321040))
		stU32(p, 36, ldU32(p, 36)|2)
		return 0
	case 18:
		p := u32Ptr(uint32(C.dword_5d4594_1321040))
		stU32(p, 36, ldU32(p, 36)&0xFFFFFFFD)
		return 0
	default:
		return 0
	}
}

//export nox_client_orderCreature
func nox_client_orderCreature(creature C.int, command C.int) {
	var buf [4]C.uchar
	buf[0] = 0x78
	if creature != 0 {
		v := ldU16(intPtr(creature), 0)
		buf[1] = C.uchar(v)
		buf[2] = C.uchar(v >> 8)
	} else {
		if command == 1 {
			return
		}
		buf[1] = 0
		buf[2] = 0
	}
	buf[3] = C.uchar(command)
	C.nox_netlist_addToMsgListCli_40EBC0(31, 0, &buf[0], 4)
	nox_xxx_guiHideSummonWindow_4C2470()
	if command == 0 {
		C.nox_xxx_clientPlaySoundSpecial_452D80(777, 100)
	} else {
		C.nox_xxx_clientPlaySoundSpecial_452D80(898, 100)
	}
}

//export nox_xxx_clientOrderCreature_4C2A60
func nox_xxx_clientOrderCreature_4C2A60(a1 C.int, a2 C.uint) C.int {
	if a2 >= 5 {
		if a2 <= 6 {
			return 1
		}
		if a2 == 7 {
			res := ldI32(intPtr(a1), 32)
			if res == 2 || (C.dword_5d4594_1321204 == 0 && res == 1) {
				return 1
			}
			nox_client_orderCreature(C.int(C.dword_5d4594_1321204), C.int(res))
			return 1
		}
	}
	return 0
}

//export nox_xxx_wndSummonProc_4C2B10
func nox_xxx_wndSummonProc_4C2B10(a1 *C.uint32_t, a2 C.uint, a3 C.uint) C.int {
	if a2 >= 5 {
		if a2 <= 6 {
			return 1
		}
		if a2 == 7 {
			var v5, a1a C.int2
			v5.field_4 = C.int(a3 >> 16)
			v5.field_0 = C.int(uint16(a3))
			var wx, wy C.uint
			C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &wx, &wy)
			a1a.field_0 = C.int((int32(v5.field_0) - int32(wx)) / 38)
			a1a.field_4 = C.int((int32(v5.field_4) - int32(wy)) / 38)
			C.dword_5d4594_1321204 = C.uint32_t(nox_xxx_wndSummonGet_4C2410(&a1a))
			if C.dword_5d4594_1321204 != 0 {
				C.nox_xxx_wndSummonCreateList_4C2560(&v5)
			}
			return 1
		}
	}
	return 0
}

//export sub_4C2C20
func sub_4C2C20(a1 *C.uint32_t, a2 C.int, a3 C.uint) C.int {
	var a2a C.int2
	a2a.field_4 = C.int(a3 >> 16)
	a2a.field_0 = C.int(uint16(a3))
	v3 := (*C.wchar2_t)(intPtr(sub_4C2C60(a1, &a2a)))
	C.nox_xxx_cursorSetTooltip_4776B0(v3)
	return 1
}

//export sub_4C2C60
func sub_4C2C60(a1 *C.uint32_t, a2 *C.int2) C.int {
	var wx, wy C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &wx, &wy)
	var a1a C.int2
	a1a.field_0 = C.int((int32(a2.field_0) - int32(wx)) / 38)
	a1a.field_4 = C.int((int32(a2.field_4) - int32(wy)) / 38)
	v4 := nox_xxx_wndSummonGet_4C2410(&a1a)
	if v4 != 0 {
		return C.int(uintptr(unsafe.Pointer(C.nox_get_thing_pretty_name(C.int(ldU32(intPtr(v4), 4))))))
	}
	return 0
}

//export nox_xxx_cliSummonCreat_4C2E50
func nox_xxx_cliSummonCreat_4C2E50(a1 C.int, a2 C.int, a3 C.int) C.char {
	for v3 := C.sub_4C2D60(); v3 != nil; v3 = C.sub_4C2D90(C.int(uintptr(unsafe.Pointer(v3)))) {
		p := unsafe.Pointer(v3)
		if ldI32(p, 0) == int32(a1) && ldI32(p, 4) == int32(a2) {
			return C.char(uintptr(p))
		}
	}
	v3 := C.sub_4C2F20()
	if v3 != nil {
		p := unsafe.Pointer(v3)
		stU32(p, 0, uint32(a1))
		stU32(p, 4, uint32(a2))
		stU8(p, 20, uint8(C.sub_4C2EF0(a2)))
		C.sub_4C2F70()
		st := memmap.Uint8(0x5D4594, 1321200)
		var ret C.char = C.char(st)
		if st == 0 || st == 3 {
			if a3 == 0 {
				C.nox_xxx_clientPlaySoundSpecial_452D80(801, 100)
			}
			*memmap.PtrUint8(0x5D4594, 1321200) = 1
			C.nox_window_set_hidden((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1321032))), 0)
			ret = C.char(C.nox_window_set_hidden((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1321040))), 0))
		}
		C.dword_5d4594_1321196++
		return ret
	}
	return 0
}

//export nox_xxx_cliSummonOnDieOrBanish_4C3140
func nox_xxx_cliSummonOnDieOrBanish_4C3140(a1 C.int, a2 unsafe.Pointer) {
	v3 := C.sub_4C31D0(a1)
	if v3 == nil {
		return
	}
	if uintptr(unsafe.Pointer(v3)) == uintptr(C.dword_5d4594_1321204) {
		nox_xxx_guiHideSummonWindow_4C2470()
	}
	v4 := unsafe.Pointer(C.nox_xxx_netSpriteByCodeDynamic_45A6F0(a1))
	if v4 != nil {
		stU32(v4, 30*4, ldU32(v4, 30*4)&0xBFFFFFFF)
	}
	p3 := unsafe.Pointer(v3)
	C.sub_4C3030((*C.int)(unsafe.Add(p3, 12)), C.int(ldU8(p3, 20)), 0)
	C.sub_4C3210(C.int(uintptr(p3)))
	C.sub_4C2F70()
	C.dword_5d4594_1321196--
	if C.dword_5d4594_1321196 == 0 {
		if a2 == nil {
			C.nox_xxx_clientPlaySoundSpecial_452D80(802, 100)
		}
		*memmap.PtrUint8(0x5D4594, 1321200) = 3
	}
}

//export sub_4C3390
func sub_4C3390() C.int {
	cs := C.CString("VoteInProgress")
	img := C.nox_xxx_gLoadImg_42F970(cs)
	C.free(unsafe.Pointer(cs))
	*memmap.PtrUint32(0x5D4594, 1321220) = uint32(uintptr(unsafe.Pointer(img)))
	w := C.nox_window_new(nil, 136, C.nox_win_width-50, C.nox_win_height/2-100, 50, 50, nil)
	C.dword_5d4594_1321216 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(unsafe.Pointer(w))), C.int(uintptr(unsafe.Pointer(img))))
	C.c299_set_vote_funcs(C.dword_5d4594_1321216)
	C.nox_window_set_hidden(w, 1)
	return 1
}

//export sub_4C35B0
func sub_4C35B0(a1 C.int) C.int {
	w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1321228)))
	if C.wndIsShown_nox_xxx_wndIsShown_46ACC0(w) != 0 {
		return 0
	}
	C.sub_413A00(0)
	if a1 != 0 {
		C.nox_window_set_hidden(w, 1)
	} else {
		C.sub_4C3620()
		cs := C.CString("nox.cfg")
		C.nox_common_writecfgfile(cs)
		C.free(unsafe.Pointer(cs))
		C.nox_window_set_hidden(w, 1)
		C.sub_472280()
		C.sub_4ADA40()
	}
	return 1
}

//export sub_4C3A60
func sub_4C3A60(a1 *C.uint32_t, a2 C.uint, a3 C.uint, a4 C.int) C.int {
	if a2 < 0x13 || a2 > 0x14 {
		return C.nox_xxx_wndListboxProcWithoutData10_4A28E0(a1, C.int(a2), a3, a4)
	}
	return 0
}

//export sub_4C3EB0
func sub_4C3EB0(a1 C.int, a2 C.int, a3 C.uint, a4 C.int) C.int {
	w232 := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1321232)))
	hide := func() {
		C.nox_xxx_windowFocus_46B500(nil)
		C.nox_xxx_wnd_46C6E0(w232)
		C.nox_window_set_hidden(w232, 1)
	}
	switch a2 {
	case 6, 7:
		sub_4C4100(0x10000)
		hide()
		return 1
	case 10, 11:
		sub_4C4100(0x10002)
		hide()
		return 1
	case 14, 15:
		sub_4C4100(0x10001)
		hide()
		return 1
	case 19:
		sub_4C4100(0x10003)
		hide()
		return 1
	case 20:
		sub_4C4100(0x10004)
		hide()
		return 1
	case 21:
		if a3 == 1 {
			if a4 == 2 {
				hide()
				if C.dword_5d4594_1321252 != 0 {
					C.c299_call94(u32Ptr(uint32(C.dword_5d4594_1321252)), 16403, -1, 0)
				}
			}
			return 1
		}
		if a4 == 1 && sub_4C3FC0(a3) != 0 {
			sub_4C4100(0x10000)
			hide()
			return 1
		}
		return 0
	default:
		return 0
	}
}

//export sub_4C3FC0
func sub_4C3FC0(a1 C.uint) C.int {
	v6 := C.nox_xxx_keybind_titleByKeyZero_42EA00(a1)
	if v6 == nil {
		return 0
	}
	if C.dword_5d4594_1321252 == 0 {
		return 1
	}
	w244 := unsafe.Pointer(C.dword_5d4594_1321244)
	v8 := ldPtr(w244, 32)
	if n := ldU16(v8, 44); n > 0 {
		for v7 := 0; v7 < int(int16(n)); v7++ {
			v9 := (*C.wchar2_t)(intPtr(C.c299_call94(w244, 16406, C.int(v7), 0)))
			if C.nox_wcscmp(v9, v6) == 0 {
				C.c299_call94(w244, 16407, C.int(uintptr(memmap.PtrOff(0x587000, 185444))), C.int(v7))
			}
		}
	}
	w248 := unsafe.Pointer(C.dword_5d4594_1321248)
	v11 := ldPtr(w248, 32)
	if n := ldU16(v11, 44); n > 0 {
		for v10 := 0; v10 < int(int16(n)); v10++ {
			v12 := (*C.wchar2_t)(intPtr(C.c299_call94(w248, 16406, C.int(v10), 0)))
			if C.nox_wcscmp(v12, v6) == 0 {
				C.c299_call94(w248, 16407, C.int(uintptr(memmap.PtrOff(0x587000, 185448))), C.int(v10))
			}
		}
	}
	w252 := u32Ptr(uint32(C.dword_5d4594_1321252))
	C.c299_call94(w252, 16407, C.int(uintptr(unsafe.Pointer(v6))), C.int(ldU32(ldPtr(w252, 32), 48)))
	C.c299_call94(w252, 16403, -1, 0)
	C.dword_5d4594_1321252 = 0
	return 1
}

//export sub_4C4100
func sub_4C4100(a1 C.uint) C.int {
	v1 := (*C.wchar2_t)(unsafe.Pointer(C.nox_xxx_keybind_titleByKey_42EA00(a1)))
	if C.dword_5d4594_1321252 == 0 {
		return 1
	}
	w244 := unsafe.Pointer(C.dword_5d4594_1321244)
	v3 := ldPtr(w244, 32)
	if n := ldU16(v3, 44); n > 0 {
		for v2 := 0; v2 < int(int16(n)); v2++ {
			v4 := (*C.wchar2_t)(intPtr(C.c299_call94(w244, 16406, C.int(v2), 0)))
			if C.nox_wcscmp(v4, v1) == 0 {
				C.c299_call94(w244, 16407, C.int(uintptr(memmap.PtrOff(0x587000, 185452))), C.int(v2))
			}
		}
	}
	w248 := unsafe.Pointer(C.dword_5d4594_1321248)
	v6 := ldPtr(w248, 32)
	if n := ldU16(v6, 44); n > 0 {
		for v5 := 0; v5 < int(int16(n)); v5++ {
			v7 := (*C.wchar2_t)(intPtr(C.c299_call94(w248, 16406, C.int(v5), 0)))
			if C.nox_wcscmp(v7, v1) == 0 {
				C.c299_call94(w248, 16407, C.int(uintptr(memmap.PtrOff(0x587000, 185456))), C.int(v5))
			}
		}
	}
	w252 := u32Ptr(uint32(C.dword_5d4594_1321252))
	C.c299_call94(w252, 16407, C.int(uintptr(unsafe.Pointer(v1))), C.int(ldU32(ldPtr(w252, 32), 48)))
	C.c299_call94(w252, 16403, -1, 0)
	C.dword_5d4594_1321252 = 0
	return 1
}

func c299_swprintf_d(dst *C.wchar2_t, v C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%d", v)
}

func c299_swprintf_paren_d(dst *C.wchar2_t, v C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "(%d)", v)
}

func c299_swprintf_fmt_d(dst *C.wchar2_t, fmt *C.wchar2_t, v C.int) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), v)
}
