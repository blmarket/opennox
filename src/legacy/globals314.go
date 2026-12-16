package legacy

/*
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
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "client__gui__window.h"
#include "client__gui__guicon.h"
#include "common__strman.h"
#include "operators.h"
#include "nox_wchar.h"

extern uint32_t dword_5d4594_3798820;
extern uint32_t dword_5d4594_3798800;
extern uint32_t dword_5d4594_3798824;
extern uint32_t dword_5d4594_3798808;
extern uint32_t nox_xxx_waypointCounterMB_587000_154948;
extern void* nox_video_tileBuf_ptr_3798796;
extern void* nox_video_tileBuf_end_3798844;
extern uint32_t dword_5d4594_3798804;
extern uint32_t dword_5d4594_3798840;
extern uint32_t dword_5d4594_3798836;
extern int nox_win_width;
extern int nox_win_height;
extern void* dword_5d4594_1096640;
extern uint32_t dword_5d4594_1096636;
extern uint32_t dword_8531A0_2576;
extern void* nox_client_spriteUnderCursorXxx_1096644;
extern uint32_t dword_5d4594_1098576;
extern uint32_t dword_5d4594_1098456;
extern uint32_t dword_5d4594_1098580;
extern uint32_t dword_5d4594_1098592;
extern uint32_t dword_5d4594_1107036;
extern uint32_t dword_5d4594_1098624;
extern uint32_t dword_5d4594_1098628;
extern uint32_t dword_5d4594_1098604;
extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_yellow_2589772;
extern void* dword_5d4594_1123524;
extern uint32_t dword_5d4594_1123520;
extern uint32_t dword_5d4594_3807116;
extern uint32_t dword_5d4594_3807152;
extern uint32_t dword_5d4594_3807140;
extern uint32_t dword_5d4594_3807136;
extern uint8_t** nox_pixbuffer_rows_3798784;
extern unsigned int nox_client_highResFrontWalls_80820;
extern unsigned int dword_5d4594_1193156;
extern nox_tileDef_t nox_tile_defs_arr[176];

extern int nox_thing_static_draw(uint32_t* vp, nox_drawable* dr);
extern int nox_xxx_client_4984B0_drawable(nox_drawable* dr);
extern int nox_client_getRenderGUI();
extern void nox_client_setRenderGUI(int v);
extern uint32_t nox_color_rgb_4344A0(int r, int g, int b);
extern int nox_xxx_wndButtonDrawNoImg_4A81D0(nox_window* a1, nox_window_data* a2);
extern int nox_getBackbufferPitch();
extern bool get_nox_client_texturedFloors_154956();
extern void sub_478730(int* a1);
extern void nox_client_tradeXxxBuyAccept_478880(int a1, short a2);
extern void sub_4788F0(int a1, int a2);
extern wchar2_t* sub_478B10(int2* a1);
extern wchar2_t* sub_478BC0(int* a1);
extern wchar2_t* nox_xxx_clientAskInfoMb_4BF050(nox_drawable* a1);
extern int nox_netlist_addToMsgListCli_40EBC0(int ind1, int ind2, unsigned char* buf, int sz);
extern int nox_xxx_bookGet_430B40_get_mouse_prev_seq();

static void* g314_fn_static_draw() { return (void*)&nox_thing_static_draw; }
static void* g314_fn_476E90() { return (void*)&sub_476E90; }
static void* g314_fn_478480() { return (void*)&sub_478480; }
static void* g314_fn_478650() { return (void*)&sub_478650; }
static void* g314_fn_478970() { return (void*)&sub_478970; }
static void* g314_fn_478E50() { return (void*)&sub_478E50; }
static void* g314_fn_479B00() { return (void*)&nox_xxx_guiDialog_479B00; }
static void* g314_fn_479BE0() { return (void*)&sub_479BE0; }
static void* g314_fn_479CB0() { return (void*)&sub_479CB0; }
static void* g314_fn_479D00() { return (void*)&sub_479D00; }
static void* g314_fn_479C40() { return (void*)&sub_479C40; }

static int g314_wnd_call94(int w, int a2, int a3, int a4) {
	return nox_window_call_field_94(w, a2, a3, a4);
}
static void g314_draw_dr300(void* vp, uint32_t dr) {
	void (*fn)(void*, uint32_t) = *(void (**)(void*, uint32_t))(dr + 300);
	fn(vp, dr);
}
static uint8_t* g314_pixbuf_row(int y) {
	return nox_pixbuffer_rows_3798784[y];
}
static void g314_memcpy(uintptr_t dst, uintptr_t src, uint32_t n) {
	memcpy((void*)dst, (const void*)src, n);
}
static void g314_sub_480860(uintptr_t dst, uintptr_t src, int n, int* c1, int* c2) {
	sub_480860((char*)dst, (char*)src, n, c1, c2);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_476AE0
func sub_476AE0(vp *C.nox_draw_viewport_t, dr *C.nox_drawable) unsafe.Pointer {
	p := uintptr(unsafe.Pointer(dr))
	fn300 := uintptr(*(*uint32)(unsafe.Pointer(p + 300)))
	var v4 uint32
	if fn300 == uintptr(C.g314_fn_static_draw()) {
		if (*(*uint32)(unsafe.Pointer(p+112))&0x40000) != 0 && (*(*uint32)(unsafe.Pointer(p+120))&0x1000000) == 0 {
			return unsafe.Pointer(fn300)
		}
		v4 = *(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 304))) + 4))
	} else {
		arr := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 304))) + 4)))
		v4 = *(*uint32)(unsafe.Pointer(arr + 4*uintptr(*(*uint32)(unsafe.Pointer(p + 308)))))
	}
	res := C.nox_video_getImagePixdata_42FB30((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(v4))))
	if res == nil {
		return nil
	}
	rp := uintptr(res)
	v5 := *(*int32)(unsafe.Pointer(rp))
	v6 := *(*int32)(unsafe.Pointer(rp + 4))
	v27 := v6
	v7 := *(*int32)(unsafe.Pointer(rp + 8)) + *(*int32)(unsafe.Pointer(p + 12)) - int32(*(*uint8)(unsafe.Pointer(p)))
	v8 := rp + 16
	resY := *(*int32)(unsafe.Pointer(rp + 12)) + *(*int32)(unsafe.Pointer(p + 16)) - int32(*(*int16)(unsafe.Pointer(p + 106))) - int32(*(*int16)(unsafe.Pointer(p + 104))) - int32(*(*uint8)(unsafe.Pointer(p + 1)))
	v31 := v5
	if v7 < int32(C.dword_5d4594_3798820) || v7+v5 >= int32(C.dword_5d4594_3798820)+int32(C.dword_5d4594_3798800) ||
		resY < int32(C.dword_5d4594_3798824) || resY+v6 >= int32(C.dword_5d4594_3798824)+int32(C.dword_5d4594_3798808) {
		*(*uint32)(unsafe.Pointer(p + 344)) = 0
		return unsafe.Pointer(uintptr(uint32(resY)))
	}
	v10 := int32(C.nox_xxx_waypointCounterMB_587000_154948)
	if v10 <= 0 {
		*(*uint32)(unsafe.Pointer(p + 344)) = 0
		v10 = int32(C.nox_xxx_waypointCounterMB_587000_154948)
	}
	if v10-*(*int32)(unsafe.Pointer(p+344)) <= 1 && v10 > 0 {
		*(*uint32)(unsafe.Pointer(p + 344)) = uint32(v10)
		return unsafe.Pointer(uintptr(uint32(resY)))
	}
	v11 := uint32(uintptr(C.nox_video_tileBuf_end_3798844))
	v29 := v11
	tilePtr := uint32(uintptr(C.nox_video_tileBuf_ptr_3798796))
	v26 := v11 - tilePtr
	v12 := v8 + 1
	v13 := uint32(C.dword_5d4594_3798804) * (uint32(resY) + uint32(C.dword_5d4594_3798840) - uint32(C.dword_5d4594_3798824))
	v14 := uint32(v7) + uint32(C.dword_5d4594_3798836) - uint32(C.dword_5d4594_3798820)
	v15 := v13 + tilePtr + 2*v14
	if v15 >= v11 {
		v15 -= v26
	}
	v25 := v15
	ret := v27 - 1
	if v27 != 0 {
		for v30 := v27; v30 != 0; v30-- {
			v16 := v15
			v28 := v31
			if v31 > 0 {
				for v28 > 0 {
					v17 := int32(*(*uint8)(unsafe.Pointer(v12 + 1)))
					v18 := int32(*(*uint8)(unsafe.Pointer(v12)) & 0xF)
					v12 += 2
					v19 := v18 - 1
					v20 := uint32(2 * v17)
					if v19 != 0 {
						if v19 == 1 {
							if v16 >= v11 || v16+v20 < v11 {
								C.sub_476D70((*C.uint32_t)(unsafe.Pointer(uintptr(v16))), (*C.int)(unsafe.Pointer(v12)), C.uint(v20))
								v12 += uintptr(v20)
								v16 += v20
							} else {
								v21 := v16 + v20 - v29
								v22 := v29 - v16
								C.sub_476D70((*C.uint32_t)(unsafe.Pointer(uintptr(v16))), (*C.int)(unsafe.Pointer(v12)), C.uint(v22))
								v23 := uint32(uintptr(C.nox_video_tileBuf_ptr_3798796))
								v24 := v12 + uintptr(v22)
								C.sub_476D70((*C.uint32_t)(unsafe.Pointer(uintptr(v23))), (*C.int)(unsafe.Pointer(v24)), C.uint(v21))
								v12 = v24 + uintptr(v21)
								v16 = v21 + v23
								v11 = v29
							}
						}
					} else {
						v16 += v20
						if v16 >= v11 {
							v16 -= v26
						}
					}
					v28 -= v17
				}
				v15 = v25
			}
			v15 += uint32(C.dword_5d4594_3798804)
			if v15 >= v11 {
				v15 -= v26
			}
			v25 = v15
			ret = v30 - 1
		}
	}
	return unsafe.Pointer(uintptr(uint32(ret)))
}

//export sub_476E20
func sub_476E20() *C.uint32_t {
	for v0 := uintptr(0); v0 < 32; v0 += 4 {
		name := *(**C.char)(memmap.PtrOff(0x587000, 151272+v0))
		v1 := C.nox_xxx_gLoadImg_42F970(name)
		*memmap.PtrUint32(0x5D4594, 1096564+v0) = uint32(uintptr(unsafe.Pointer(v1)))
		if v1 == nil {
			return nil
		}
	}
	v2 := C.nox_window_new(nil, 64, (C.nox_win_width-100)/2, (C.nox_win_height-100)/2, 1, 1, nil)
	C.nox_window_set_all_funcs(v2, nil, (*[0]byte)(C.g314_fn_476E90()), nil)
	return (*C.uint32_t)(unsafe.Pointer(v2))
}

//export nox_xxx_clientOnCursorHover_477050
func nox_xxx_clientOnCursorHover_477050(arg0 C.int, a2 C.int) {
	if *memmap.PtrUint32(0x5D4594, 1096648) == 0 {
		s, freeS := alloc.CString("Polyp")
		*memmap.PtrUint32(0x5D4594, 1096648) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(s))))
		freeS()
	}
	v2 := uintptr(uint32(arg0))
	if uint32(v2) == *memmap.PtrUint32(0x852978, 8) {
		return
	}
	v3 := *(*uint32)(unsafe.Pointer(v2 + 120))
	if (v3&0x8000) != 0 || (bool(C.nox_client_drawable_testBuff_4356C0((*C.nox_drawable)(unsafe.Pointer(v2)), 0)) &&
		!bool(C.nox_client_drawable_testBuff_4356C0((*C.nox_drawable)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x852978, 8)))), 21))) {
		return
	}
	v4 := *(*uint32)(unsafe.Pointer(v2 + 112))
	if (v4&2) != 0 && (*(*uint32)(unsafe.Pointer(v2+116))&0x4000) != 0 {
		return
	}
	if (v4&0x80400206) == 0 && *(*uint32)(unsafe.Pointer(v2+108)) != *memmap.PtrUint32(0x5D4594, 1096648) {
		return
	}
	if C.nox_xxx_client_4984B0_drawable((*C.nox_drawable)(unsafe.Pointer(v2))) == 0 {
		return
	}
	if (*(*uint8)(unsafe.Pointer(v2+112)) & 4) != 0 {
		v6 := C.nox_common_playerInfoGetByID_417040(C.int(*(*uint32)(unsafe.Pointer(v2 + 128))))
		if v6 == nil || (*(*uint8)(unsafe.Add(unsafe.Pointer(v6), 3680))&1) != 0 {
			return
		}
	}
	v7 := *(*uint32)(unsafe.Pointer(v2 + 112))
	if ((v7&0x400000) != 0 && (*(*uint8)(unsafe.Pointer(v2+116))&0x80) == 0) || ((v7&2) != 0 && *(*uint32)(unsafe.Pointer(v2+276)) == 10) {
		return
	}
	v23 := float32(float64(*(*int32)(unsafe.Pointer(v2+16))) - float64(*(*float32)(unsafe.Pointer(v2+100))) - float64(*(*int16)(unsafe.Pointer(v2+104))))
	v29 := int32(C.nox_float2int(C.float(v23)))
	v24 := float32(float64(*(*int32)(unsafe.Pointer(v2+16))) - float64(*(*float32)(unsafe.Pointer(v2+96))) - float64(*(*int16)(unsafe.Pointer(v2+104))))
	v8i := int32(C.nox_float2int(C.float(v24)))
	p2 := uintptr(uint32(a2))
	hit := false
	var v15i, v16i int32
	if *(*uint32)(unsafe.Pointer(v2 + 44)) == 2 {
		rad := *(*float32)(unsafe.Pointer(v2 + 48))
		radSq := int32(C.nox_float2int(C.float(rad * rad)))
		v17 := int32(C.nox_float2int(C.float(rad)))
		v18 := *(*int32)(unsafe.Pointer(v2 + 12))
		v19 := v18 - v17
		v20 := v18 + v17
		v21 := *(*int32)(unsafe.Pointer(p2 + 4))
		if v21 <= v8i {
			v8i = v29
			if v21 >= v29 {
				mx := *(*int32)(unsafe.Pointer(p2))
				if mx <= v19 || mx >= v20 {
					return
				}
				hit = true
			}
		}
		if !hit {
			dx := *(*int32)(unsafe.Pointer(p2)) - v18
			dy := v21 - v8i
			v15i = radSq
			v16i = dx*dx + dy*dy
		}
	} else {
		if *(*uint32)(unsafe.Pointer(v2 + 44)) != 3 {
			return
		}
		var a1f, a3f C.float2
		a1f.field_0 = C.float(float64(*(*int32)(unsafe.Pointer(v2 + 12))))
		a1f.field_4 = C.float(float64(v8i))
		a3f.field_0 = C.float(float64(*(*int32)(unsafe.Pointer(p2))))
		a3f.field_4 = C.float(float64(*(*int32)(unsafe.Pointer(p2 + 4))))
		if C.nox_xxx_map_57B850(&a1f, (*C.float)(unsafe.Pointer(v2+44)), &a3f) != 0 {
			hit = true
		} else {
			a1f.field_4 = C.float(float64(v29))
			if C.nox_xxx_map_57B850(&a1f, (*C.float)(unsafe.Pointer(v2+44)), &a3f) != 0 {
				hit = true
			} else {
				v9 := *(*int32)(unsafe.Pointer(v2 + 12)) + int32(C.nox_float2int(C.float(*(*float32)(unsafe.Pointer(v2 + 72)))))
				v10 := v29 + int32(C.nox_float2int(C.float(*(*float32)(unsafe.Pointer(v2 + 76)))))
				v11 := v8i + int32(C.nox_float2int(C.float(*(*float32)(unsafe.Pointer(v2 + 76)))))
				mx := *(*int32)(unsafe.Pointer(p2))
				my := *(*int32)(unsafe.Pointer(p2 + 4))
				if uint32(mx) > uint32(v9) && mx < *(*int32)(unsafe.Pointer(v2+12)) && uint32(my) > uint32(v10) && my < v11 {
					hit = true
				} else {
					v13 := *(*int32)(unsafe.Pointer(v2 + 12)) + int32(C.nox_float2int(C.float(*(*float32)(unsafe.Pointer(v2 + 80)))))
					v14 := v29 + int32(C.nox_float2int(C.float(*(*float32)(unsafe.Pointer(v2 + 84)))))
					v15i = v8i + int32(C.nox_float2int(C.float(*(*float32)(unsafe.Pointer(v2 + 84)))))
					if mx < *(*int32)(unsafe.Pointer(v2+12)) || mx >= v13 || my <= v14 {
						return
					}
					v16i = my
				}
			}
		}
	}
	if !hit && v16i >= v15i {
		return
	}
	v26 := float32(float64(*(*int16)(unsafe.Pointer(v2+104))) + float64(*(*int32)(unsafe.Pointer(v2+16))) + float64(*(*float32)(unsafe.Pointer(v2+96))))
	v22 := int32(C.nox_float2int(C.float(v26)))
	if v22 > *memmap.PtrInt32(0x5D4594, 1096628) {
		*memmap.PtrUint32(0x5D4594, 1096628) = uint32(v22)
		C.dword_5d4594_1096640 = unsafe.Pointer(v2)
	}
	if uint32(v2) != *memmap.PtrUint32(0x852978, 8) && v22 > int32(C.dword_5d4594_1096636) && C.nox_xxx_client_57B400(C.int(v2)) != 0 {
		if C.dword_8531A0_2576 != 0 && *(*uint8)(unsafe.Pointer(uintptr(C.dword_8531A0_2576)+2251)) == 1 &&
			*(*uint32)(unsafe.Pointer(v2+108)) == *memmap.PtrUint32(0x5D4594, 1096632) {
			if C.nox_client_spriteUnderCursorXxx_1096644 == nil {
				C.nox_client_spriteUnderCursorXxx_1096644 = unsafe.Pointer(v2)
				C.dword_5d4594_1096636 = 0
			}
		} else {
			C.dword_5d4594_1096636 = C.uint32_t(v22)
			C.nox_client_spriteUnderCursorXxx_1096644 = unsafe.Pointer(v2)
		}
	}
}

//export nox_xxx_cursorSetTooltip_4776B0
func nox_xxx_cursorSetTooltip_4776B0(a1 *C.wchar2_t) {
	dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1096676))
	if a1 != nil {
		if int32(C.nox_wcslen(a1)) >= 256 {
			C.nox_wcsncpy(dst, a1, 0xFF)
			*memmap.PtrUint16(0x5D4594, 1097186) = 0
		} else {
			C.nox_wcscpy(dst, a1)
		}
	} else {
		*memmap.PtrUint16(0x5D4594, 1096676) = 0
	}
}

//export sub_478110
func sub_478110() C.int {
	*memmap.PtrUint32(0x5D4594, 1098500) = uint32(C.nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1098504) = uint32(C.nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1098524) = uint32(C.nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1098492) = 0
	*memmap.PtrUint32(0x5D4594, 1098496) = 0
	*memmap.PtrUint32(0x5D4594, 1098528) = uint32(C.nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1098508) = 0
	*memmap.PtrUint32(0x5D4594, 1098512) = 0
	s1, free1 := alloc.CString("Shop.wnd")
	v0 := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(s1)), C.g314_fn_478480())
	free1()
	C.dword_5d4594_1098576 = C.uint32_t(uintptr(unsafe.Pointer(v0)))
	if v0 == nil {
		return 0
	}
	C.nox_window_set_all_funcs(v0, (*[0]byte)(C.g314_fn_478650()), (*[0]byte)(C.g314_fn_478970()), nil)
	v2 := C.nox_xxx_wndGetChildByID_46B0C0(v0, 3806)
	C.nox_gui_winSetFunc96_46B070(v2, C.g314_fn_478E50())
	for r := uintptr(0); r < 10; r++ {
		for c := uintptr(0); c < 6; c++ {
			*memmap.PtrUint32(0x5D4594, 1098636+140*r+1400*c) = 0
		}
	}
	C.sub_478F10()
	var v7, v8 C.int
	C.nox_window_get_size(v0, &v8, &v7)
	C.nox_window_setPos_46A9B0(v0, C.nox_win_width-v8, C.nox_win_height-v7)
	C.nox_window_set_hidden(v0, 1)
	C.nox_xxx_wnd_46ABB0(v0, 0)
	loadImg := func(name string, off uintptr) {
		s, freeS := alloc.CString(name)
		*memmap.PtrUint32(0x5D4594, off) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s))))))
		freeS()
	}
	loadImg("ShopBase", 1098400)
	loadImg("ShopTradeMode", 1098404)
	loadImg("ShopIdentifyMode", 1098408)
	loadImg("ShopRepairMode", 1098412)
	loadImg("ShopRepairMode", 1098416)
	loadImg("ShopExitMode", 1098420)
	loadImg("ShopInventoryBar1", 1098424)
	loadImg("ShopInventoryBar2", 1098428)
	loadImg("ShopInventorySlider", 1098432)
	loadImg("ShopInventorySliderSelected", 1098436)
	loadImg("ShopInventoryUp", 1098448)
	loadImg("ShopInventoryUpSelected", 1098452)
	loadImg("ShopInventorydown", 1098440)
	loadImg("ShopInventorydownSelected", 1098444)
	sB, freeSB := alloc.CString("ShopTextBorder")
	C.dword_5d4594_1098456 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(sB))))))
	freeSB()
	loadImg("ShopkeeperPic", 1098460)
	loadImg("ShopkeeperWarriorPic", 1098464)
	loadImg("ShopkeeperConjurerPic", 1098468)
	loadImg("ShopkeeperWizardPic", 1098472)
	loadImg("ShopkeeperLandOfTheDeadPic", 1098476)
	loadImg("ShopkeeperMagicShopPic", 1098480)

	sl := C.nox_xxx_wndGetChildByID_46B0C0(v0, 3807)
	C.dword_5d4594_1098580 = C.uint32_t(uintptr(unsafe.Pointer(sl)))
	*memmap.PtrUint32(0x5D4594, 1098584) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3808))))
	*memmap.PtrUint32(0x5D4594, 1098588) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3809))))
	v6 := C.nox_xxx_wndGetChildByID_46B0C0(v0, 3806)
	C.nox_client_wndGetPosition_46AA60(v6, (*C.uint)(memmap.PtrOff(0x5D4594, 1098380)), (*C.uint)(memmap.PtrOff(0x5D4594, 1098384)))
	C.nox_window_get_size(v6, (*C.int)(memmap.PtrOff(0x5D4594, 1098388)), (*C.int)(memmap.PtrOff(0x5D4594, 1098392)))
	*memmap.PtrUint32(0x5D4594, 1098388) += *memmap.PtrUint32(0x5D4594, 1098380)
	*memmap.PtrUint32(0x5D4594, 1098392) += *memmap.PtrUint32(0x5D4594, 1098384)
	slChild := uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(sl), 400)))
	*(*uint32)(unsafe.Pointer(slChild + 8)) = 16
	*(*uint32)(unsafe.Pointer(slChild + 12)) = 12
	C.nox_xxx_wndSetOffsetMB_46AE40(C.int(slChild), 0, -15)
	C.sub_4B5700(sl, nil, nil,
		unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098432))),
		unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098436))),
		unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098436))))
	slData := uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(sl), 32)))
	C.dword_5d4594_1098592 = C.uint32_t(*(*uint32)(unsafe.Pointer(slData + 4)))
	return 1
}

//export sub_478480
func sub_478480(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 != 16391 {
		if a2 == 16393 {
			C.dword_5d4594_1107036 = C.dword_5d4594_1098592 - C.uint32_t(a4)
		}
		return 0
	}
	if C.sub_45D9B0() != 0 {
		return 0
	}
	v5 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
	C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch v5 {
	case 3801:
		if C.dword_5d4594_1098624 != 0 {
			C.sub_478040()
		}
	case 3802:
		if C.dword_5d4594_1098624 != 0 {
			if C.dword_5d4594_1098628 == 4 {
				C.sub_467680()
			}
			C.nox_client_setCursorType_477610(12)
			C.dword_5d4594_1098628 = 3
			if C.sub_467C80() == 0 {
				C.sub_467BB0()
			}
		}
	case 3803:
		if C.dword_5d4594_1098624 != 0 {
			C.sub_467650()
			C.dword_5d4594_1098628 = 4
		}
	case 3804:
		if C.dword_5d4594_1098624 != 0 {
			if C.dword_5d4594_1098628 == 4 {
				C.sub_467680()
			}
			C.nox_client_setCursorType_477610(11)
			C.dword_5d4594_1098628 = 2
		}
	case 3808:
		cur := int32(C.dword_5d4594_1107036)
		var v8 int32
		if cur-50 >= 0 {
			v8 = cur - 50 - (cur-50)%50
		}
		C.dword_5d4594_1107036 = C.uint32_t(v8)
		C.g314_wnd_call94(C.int(C.dword_5d4594_1098580), 16394, C.int(int32(C.dword_5d4594_1098592)-v8), 0)
	case 3809:
		cur := int32(C.dword_5d4594_1107036)
		mx := int32(C.dword_5d4594_1098592)
		var v7 int32
		if cur+50 <= mx {
			v7 = cur + 50 - (cur+50)%50
		} else {
			v7 = mx
		}
		C.dword_5d4594_1107036 = C.uint32_t(v7)
		C.g314_wnd_call94(C.int(C.dword_5d4594_1098580), 16394, C.int(mx-v7), 0)
	}
	return 0
}

//export sub_478650
func sub_478650(a1 C.int, a2 C.int, a3 C.uint) C.int {
	var v5 C.int2
	v5.field_0 = C.int(uint16(a3))
	v5.field_4 = C.int(a3 >> 16)
	if C.sub_45D9B0() == 0 {
		switch a2 {
		case 5:
			if C.nox_xxx_pointInRect_4281F0(&v5, (*C.int4)(memmap.PtrOff(0x5D4594, 1098380))) != 0 {
				if C.dword_5d4594_1098628 == 2 {
					C.sub_478730(&v5.field_0)
				}
			}
		case 19:
			if C.dword_5d4594_1098628 == 2 {
				C.g314_wnd_call94(C.int(C.dword_5d4594_1098576), 16391, C.int(*memmap.PtrInt32(0x5D4594, 1098584)), 0)
				return 1
			}
		case 20:
			if C.dword_5d4594_1098628 == 2 {
				C.g314_wnd_call94(C.int(C.dword_5d4594_1098576), 16391, C.int(*memmap.PtrInt32(0x5D4594, 1098588)), 0)
				return 1
			}
		default:
			return 0
		}
	}
	return 1
}

//export sub_478850
func sub_478850(a1 C.int, a2 C.short, a3 C.int, a4 C.int) {
	if a4 != 0 {
		if a4 == 1 {
			C.nox_client_tradeXxxBuyAccept_478880(a3, a2)
		} else {
			C.sub_4788F0(a3, a4)
		}
	}
}

//export sub_478970
func sub_478970() C.int {
	var a1 C.int2
	a1.field_0 = C.nox_win_width - C.NOX_DEFAULT_WIDTH
	a1.field_4 = C.nox_win_height - C.NOX_DEFAULT_HEIGHT
	C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098400)))), a1.field_0, a1.field_4)
	switch C.dword_5d4594_1098628 {
	case 2:
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098404)))), a1.field_0, a1.field_4)
		sub_478C80()
	case 3:
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098408)))), a1.field_0, a1.field_4)
		C.sub_478B10(&a1)
	case 1:
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098412)))), a1.field_0, a1.field_4)
		sub_478A70(&a1)
	case 4:
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098416)))), a1.field_0, a1.field_4)
		C.sub_478BC0(&a1.field_0)
	}
	return 1
}

//export sub_478A70
func sub_478A70(a1 *C.int2) C.int {
	v1 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1098576))), 3806)
	var v5, v6 C.uint
	var v4, v3 C.int
	C.nox_client_wndGetPosition_46AA60(v1, &v5, &v6)
	C.nox_window_get_size(v1, &v4, &v3)
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1098456))), a1.field_0, a1.field_4)
	if C.dword_5d4594_1098604 != 0 {
		return C.nox_xxx_drawStringWrap_43FAF0(nil, (*C.wchar2_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1098604))), C.int(v5)+8, C.int(v6)+8, v4-16, v3-16)
	}
	return 0
}

//export sub_478C80
func sub_478C80() C.int {
	v8 := uint32(C.sub_4674A0())
	C.nox_xxx_wndDraw_49F7F0()
	x0 := *memmap.PtrInt32(0x5D4594, 1098380)
	y0 := *memmap.PtrInt32(0x5D4594, 1098384)
	x1 := *memmap.PtrInt32(0x5D4594, 1098388)
	y1 := *memmap.PtrInt32(0x5D4594, 1098392)
	C.nox_client_copyRect_49F6F0(C.int(x0), C.int(y0), C.int(x1-x0), C.int(y1-y0))
	v1 := y0 - int32(C.dword_5d4594_1107036)
	v9 := int32(C.nox_xxx_guiFontHeightMB_43F320(nil))
	var v11 [32]C.wchar2_t
	for v6 := uintptr(0); v6 < 10; v6++ {
		if v1 > y0-50 {
			C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098424+4*(v6%2))))), C.int(x0), C.int(v1))
			v3 := x0 + 5
			for col := uintptr(0); col < 6; col++ {
				slot := uintptr(1098640) + 140*v6 + 1400*col
				cnt := *memmap.PtrUint32(0x5D4594, slot)
				if cnt != 0 {
					dr := *memmap.PtrUint32(0x5D4594, slot-4)
					*(*int32)(unsafe.Pointer(uintptr(dr) + 12)) = v3 + 20
					*(*int32)(unsafe.Pointer(uintptr(dr) + 16)) = v1 + 25
					C.g314_draw_dr300(memmap.PtrOff(0x5D4594, 1098492), C.uint32_t(dr))
					price := *memmap.PtrUint32(0x5D4594, slot+132)
					if v8 < price {
						C.nox_client_drawRectFilledAlpha_49CF10(C.int(v3-5), C.int(v1), 50, 50)
					}
					if cnt > 1 {
						g314_swprintf_d(&v11[0], C.int(cnt))
						C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
						C.nox_xxx_drawStringWrap_43FAF0(nil, &v11[0], C.int(v3), C.int(v1+5), 320, 0)
					}
					g314_swprintf_d(&v11[0], C.int(price))
					C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_yellow_2589772))
					C.nox_xxx_drawStringWrap_43FAF0(nil, &v11[0], C.int(v3), C.int(v1-v9+45), 320, 0)
				}
				v3 += 50
			}
		}
		v1 += 50
		if v1 >= y1 {
			break
		}
	}
	return C.sub_49F860()
}

//export sub_478E50
func sub_478E50(a1 C.int, a2 C.int, a3 C.uint) C.int {
	if C.dword_5d4594_1098628 == 2 {
		v3 := int32(uint32(uint16(a3))-*memmap.PtrUint32(0x5D4594, 1098380)) / 50
		v4 := int32((uint32(a3)>>16)-*memmap.PtrUint32(0x5D4594, 1098384)+uint32(C.dword_5d4594_1107036)) / 50
		if v3 >= 6 {
			v3 = 5
		}
		if v4 >= 10 {
			v4 = 9
		}
		v5 := uintptr(35 * (v4 + 10*v3))
		if *memmap.PtrUint32(0x5D4594, 1098640+4*v5) != 0 {
			dr := uintptr(*memmap.PtrUint32(0x5D4594, 1098636+4*v5))
			*(*uint32)(unsafe.Pointer(dr + 128)) = *memmap.PtrUint32(0x5D4594, 1098636+4*v5+8)
			v7 := C.nox_xxx_clientAskInfoMb_4BF050((*C.nox_drawable)(unsafe.Pointer(dr)))
			nox_xxx_cursorSetTooltip_4776B0(v7)
		}
	}
	return 1
}

//export sub_479280
func sub_479280() {
	if C.dword_5d4594_1098624 != 0 {
		C.sub_467680()
		C.dword_5d4594_1098624 = 0
		C.dword_5d4594_1098628 = 0
		C.sub_478F10()
		C.sub_44D8F0()
		w := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1098576)))
		C.nox_window_set_hidden(w, 1)
		C.nox_xxx_wnd_46ABB0(w, 0)
		C.sub_467C10()
		C.nox_client_setCursorType_477610(0)
		if C.nox_client_getRenderGUI() == 0 && *memmap.PtrUint32(0x5D4594, 1098612) == 1 {
			C.nox_client_setRenderGUI(1)
		}
	}
}

//export sub_4799A0
func sub_4799A0() C.int {
	*memmap.PtrUint32(0x5D4594, 1107052) = uint32(C.nox_color_rgb_4344A0(240, 128, 64))
	s1, free1 := alloc.CString("Dialog.wnd")
	w := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(s1)), C.g314_fn_479B00())
	free1()
	C.dword_5d4594_1123524 = unsafe.Pointer(w)
	if w == nil {
		return 0
	}
	C.nox_xxx_wndSetWindowProc_46B300(C.int(uintptr(C.dword_5d4594_1123524)), (*[0]byte)(C.g314_fn_479BE0()))
	C.nox_xxx_wndSetDrawFn_46B340(C.int(uintptr(C.dword_5d4594_1123524)), (*[0]byte)(C.g314_fn_479CB0()))
	C.nox_gui_winSetFunc96_46B070(w, C.g314_fn_479D00())
	v1 := C.nox_xxx_wndGetChildByID_46B0C0(w, 3904)
	v2 := C.nox_xxx_wndGetChildByID_46B0C0(w, 3903)
	v10 := C.nox_xxx_wndGetChildByID_46B0C0(w, 3902)
	v3 := C.nox_xxx_wndGetChildByID_46B0C0(w, 3901)
	v4 := C.int(uintptr(unsafe.Pointer(v3)))
	v5 := (*[10]uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(v3), 32)))))
	sl, freeSl := alloc.CString("UISliderLit")
	sn, freeSn := alloc.CString("UISlider")
	v9 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(sl)))
	v8 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(sl)))
	v6 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(sn)))
	freeSl()
	freeSn()
	C.sub_4B5700(v1, nil, nil, unsafe.Pointer(v6), unsafe.Pointer(v8), unsafe.Pointer(v9))
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v1))), v4)
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v2))), v4)
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v10))), v4)
	v5[9] = uint32(uintptr(unsafe.Pointer(v1)))
	v5[7] = uint32(uintptr(unsafe.Pointer(v2)))
	v5[8] = uint32(uintptr(unsafe.Pointer(v10)))
	v7 := C.nox_xxx_wndGetChildByID_46B0C0(w, 3906)
	C.nox_xxx_wndSetDrawFn_46B340(C.int(uintptr(unsafe.Pointer(v7))), (*[0]byte)(C.g314_fn_479C40()))
	C.nox_xxx_wnd_46ABB0(w, 0)
	C.nox_window_set_hidden(w, 1)
	C.dword_5d4594_1123520 = 0
	return 1
}

//export nox_xxx_guiDialog_479B00
func nox_xxx_guiDialog_479B00(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 != 16391 {
		return 0
	}
	v3 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
	if C.sub_45D9B0() != 0 {
		return 0
	}
	C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch v3 {
	case 3906:
		C.sub_479950()
	case 3907:
		C.nox_xxx_playDialogFile_44D900((*C.uchar)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1115312)))), 100)
	case 3908:
		*memmap.PtrUint8(0x5D4594, 1123516) = 1
		buf, freeBuf := alloc.Make([]byte{}, 4)
		buf[0] = byte(720 & 0xFF)
		buf[1] = byte(720 >> 8)
		buf[2] = 1
		C.nox_netlist_addToMsgListCli_40EBC0(31, 0, (*C.uint8_t)(unsafe.Pointer(&buf[0])), 3)
		freeBuf()
	case 3909:
		*memmap.PtrUint8(0x5D4594, 1123516) = 2
		buf, freeBuf := alloc.Make([]byte{}, 4)
		buf[0] = byte(720 & 0xFF)
		buf[1] = byte(720 >> 8)
		buf[2] = 2
		C.nox_netlist_addToMsgListCli_40EBC0(31, 0, (*C.uint8_t)(unsafe.Pointer(&buf[0])), 3)
		freeBuf()
	}
	return 0
}

//export sub_479C40
func sub_479C40(a1 *C.uint32_t, a2 C.int) C.int {
	v2 := uint8(C.nox_xxx_bookGet_430B40_get_mouse_prev_seq())
	if C.sub_44D930() == 0 && (v2&0x7F) < 0x1E && (v2&8) != 0 {
		var xLeft, yTop C.uint
		C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &xLeft, &yTop)
		a1u := (*[4]uint32)(unsafe.Pointer(a1))
		C.sub_49CD30(C.int(xLeft), C.int(yTop), C.int(a1u[2]), C.int(a1u[3]-2), C.int(*memmap.PtrInt32(0x5D4594, 1107052)), 4)
	}
	return C.nox_xxx_wndButtonDrawNoImg_4A81D0((*C.nox_window)(unsafe.Pointer(a1)), (*C.nox_window_data)(unsafe.Pointer(uintptr(uint32(a2)))))
}

//export nox_xxx_edgeDraw_480EF0
func nox_xxx_edgeDraw_480EF0(a1 C.int, a2 C.int, a3 C.int, a4 *C.int, a5 *C.int, a6 C.int, a7 C.int, a8 C.int, a9 C.int, a10 C.int) *C.int {
	if a1 == 0 {
		return nil
	}
	v10 := int32(0)
	v44 := int32(0)
	v11 := C.nox_video_bag_image_type((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(uint32(a1)))))
	var v45, v46 C.int2
	if (v11 & 0x3F) != 3 {
		return (*C.int)(unsafe.Pointer(uintptr(uint32(a1))))
	}
	pix := C.nox_video_getImagePixdata_42FB30((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(uint32(a1)))))
	if pix == nil {
		return nil
	}
	pp := (*[4]int32)(pix)
	v12 := pp[0]
	v13 := pp[1] - int32(a9)
	v43 := v12
	v40 := v12
	v41 := v13
	if v13 <= 0 {
		return (*C.int)(pix)
	}
	resX := pp[2] + int32(a2)
	v15 := pp[3]
	v16 := uintptr(pix) + 17
	v17 := v15 + int32(a3)
	v53 := v17
	clipR := int32(C.dword_5d4594_3807116)
	clipB := int32(C.dword_5d4594_3807152)
	clipL := int32(C.dword_5d4594_3807140)
	clipT := int32(C.dword_5d4594_3807136)
	if resX > clipR || v17 > clipB {
		return (*C.int)(unsafe.Pointer(uintptr(uint32(resX))))
	}
	if resX < clipL {
		if resX+v12 < clipL {
			return (*C.int)(unsafe.Pointer(uintptr(uint32(resX))))
		}
		v10 = clipL - resX
		v40 = v12 - (clipL - resX)
		resX = clipL
	}
	if resX+v40 > clipR {
		v40 = clipR - resX
	}
	if v17 < clipT {
		if v13+v17 < clipT {
			return (*C.int)(unsafe.Pointer(uintptr(uint32(resX))))
		}
		v18 := clipT - v17
		v17 = clipT
		v13 -= v18
		v53 = clipT
		v41 = v13
		v44 = v18
	}
	if v13+v17 > clipB {
		v13 = clipB - v17
		v41 = v13
	}
	if v40 <= 0 || v13 <= 0 {
		return (*C.int)(unsafe.Pointer(uintptr(uint32(resX))))
	}
	v19 := int32(a6)
	if v19 < v17 {
		v19 = v17
	}
	if v13+v17 > v19 {
		v41 = v19 - v17
	}
	var v20 int32
	if int32(a7) > resX+v10 {
		v20 = int32(a7) - v10 - resX
		v10 = int32(a7) - resX
		v40 -= v20
	}
	if int32(a8) < resX+v40+v10 {
		v40 = int32(a8) - v10 - resX
	}
	if v40 <= 0 {
		return (*C.int)(unsafe.Pointer(uintptr(uint32(resX))))
	}
	v52 := uintptr(unsafe.Pointer(C.g314_pixbuf_row(C.int(v17)))) + uintptr(2*(resX+v20))
	a4s := (*[3]int32)(unsafe.Pointer(a4))
	a5s := (*[3]int32)(unsafe.Pointer(a5))
	v47 := a4s[0] << 8
	v48 := a4s[1] << 8
	v49 := a4s[2] << 8
	var v50, v51 [3]C.int
	v50[0] = C.int(((a5s[0] << 8) - v47) / v43)
	v50[1] = C.int(((a5s[1] << 8) - v48) / v43)
	v50[2] = C.int(((a5s[2] << 8) - v49) / v43)
	var opByte uint8 = uint8(a1)
	if v44 > 0 {
		for v27 := v44; v27 != 0; v27-- {
			for i := v43; i > 0; {
				v29 := *(*uint8)(unsafe.Pointer(v16))
				v57 := int32(*(*uint8)(unsafe.Pointer(v16 + 1)))
				v16 += 2
				opByte = v29
				if v29 == 2 {
					v16 += uintptr(2 * v57)
				}
				i -= v57
			}
		}
	}
	v46.field_4 = C.int(v53)
	C.sub_473970(&v46, &v45)
	v30 := uint32(0)
	v31 := uintptr(0)
	if v41 == 0 {
		return (*C.int)(unsafe.Pointer(uintptr(uint32(v41 - 1))))
	}
	v56 := v41
	bpitch := uintptr(C.nox_getBackbufferPitch())
	for {
		v32 := int32(0)
		v54 := uint32(0)
		v55 := int32(0)
		if C.nox_client_highResFrontWalls_80820 != 0 || (v45.field_4&1) == 0 {
			var v35 uint8
			if v10 <= 0 {
				v35 = opByte
			} else {
				for v32 < v10 {
					v35 = *(*uint8)(unsafe.Pointer(v16))
					v59 := int32(*(*uint8)(unsafe.Pointer(v16 + 1)))
					v16 += 2
					opByte = v35
					if v35 == 2 {
						v16 += uintptr(2 * v59)
					}
					v32 += v59
				}
			}
			v36 := v40
			if v32 > v10 {
				v37 := v40
				if v32-v10 <= v40 {
					v37 = v32 - v10
				}
				if v35 == 2 {
					v51[0] = C.int(v47 + v10*int32(v50[0]))
					v51[1] = C.int(v48 + v10*int32(v50[1]))
					v51[2] = C.int(v49 + v10*int32(v50[2]))
					C.g314_sub_480860(C.uintptr_t(v52), C.uintptr_t(v16-uintptr(2*(v32-v10))), C.int(v37), &v51[0], &v50[0])
					v54 = uint32(2 * v37)
				}
				v55 = 0
			}
			if v32 < v36+v10 {
				for v32 < v36+v10 {
					v38 := int32(*(*uint8)(unsafe.Pointer(v16 + 1)))
					opByte = *(*uint8)(unsafe.Pointer(v16))
					v16 += 2
					v60 := v38
					if opByte == 2 {
						if v38 > v10+v36-v32 {
							v55 = v32 + v38 - v36 - v10
							v60 = int32(uint8(-int8(int32(v32) + int32(-int8(v36)) - int32(v10))))
						}
						v51[0] = C.int(v47 + int32(v50[0])*v32)
						v51[2] = C.int(v49 + int32(v50[2])*v32)
						v51[1] = C.int(v48 + int32(v50[1])*v32)
						C.g314_sub_480860(C.uintptr_t(v52+uintptr(2*(v32-v10))), C.uintptr_t(v16), C.int(v60), &v51[0], &v50[0])
						v16 += uintptr(2 * v60)
					}
					v32 += v60
					v54 += uint32(2 * v60)
				}
				if v55 != 0 {
					if opByte == 2 {
						v16 += uintptr(2 * v55)
					}
					v32 += v55
				}
			}
			for v32 < v43 {
				v39 := *(*uint8)(unsafe.Pointer(v16))
				v61 := int32(*(*uint8)(unsafe.Pointer(v16 + 1)))
				v16 += 2
				opByte = v39
				if v39 == 2 {
					v16 += uintptr(2 * v61)
				}
				v32 += v61
			}
		} else {
			if v31 != 0 && v30 != 0 {
				C.g314_memcpy(C.uintptr_t(v52), C.uintptr_t(v31), C.uint32_t(v30))
			}
			for j := v43; j > 0; {
				v34 := *(*uint8)(unsafe.Pointer(v16))
				v58 := int32(*(*uint8)(unsafe.Pointer(v16 + 1)))
				v16 += 2
				opByte = v34
				if v34 == 2 {
					v16 += uintptr(2 * v58)
				}
				j -= v58
			}
		}
		v31 = v52
		v52 += bpitch
		v45.field_4++
		v56--
		if v56 == 0 {
			break
		}
		v30 = v54
	}
	return nil
}

//export nox_xxx_tileDraw_4815E0
func nox_xxx_tileDraw_4815E0(a1 *C.uint32_t, a2 C.int) C.char {
	a1u := (*[2]uint32)(unsafe.Pointer(a1))
	sh := memmap.Uint8(0x973F18, 7696)
	tilePtr := uint32(uintptr(C.nox_video_tileBuf_ptr_3798796))
	tileEnd := uint32(uintptr(C.nox_video_tileBuf_end_3798844))
	v2 := uint32(C.dword_5d4594_3798804)*(uint32(C.dword_5d4594_3798840)+a1u[1]-uint32(C.dword_5d4594_3798824)) + tilePtr +
		((uint32(C.dword_5d4594_3798836) + a1u[0] - uint32(C.dword_5d4594_3798820)) << sh)
	if v2 >= tileEnd {
		v2 += tilePtr - tileEnd
	}
	v3 := C.nox_video_getImagePixdata_42FB30((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(uint32(a2)))))
	if v3 == nil {
		return 0
	}
	v4 := uintptr(v3)
	v14 := v4
	v5 := tileEnd
	if v2+uint32(*memmap.PtrInt32(0x973CE0, 376)) >= tileEnd {
		for i := uintptr(0); i < 184; i += 4 {
			shCur := memmap.Uint8(0x973F18, 7696)
			v7 := *memmap.PtrUint32(0x973CE0, 192+i) << shCur
			v8 := *memmap.PtrUint32(0x973CE0, 384+i) << shCur
			if v2+v7+v8 < v5 {
				C.g314_memcpy(C.uintptr_t(v7+v2), C.uintptr_t(v4), C.uint32_t(v8))
			} else {
				v9 := int32(v5 - v7 - v2)
				if v9 > 0 {
					C.g314_memcpy(C.uintptr_t(v7+v2), C.uintptr_t(v4), C.uint32_t(v9))
					C.g314_memcpy(C.uintptr_t(tilePtr), C.uintptr_t(v14+uintptr(v9)), C.uint32_t(v8-uint32(v9)))
					v2 += tilePtr - tileEnd
				} else {
					v2 += tilePtr - v5
					C.g314_memcpy(C.uintptr_t(v7+v2), C.uintptr_t(v4), C.uint32_t(v8))
				}
			}
			v5 = uint32(uintptr(C.nox_video_tileBuf_end_3798844))
			v2 += uint32(C.dword_5d4594_3798804)
			v14 += uintptr(v8)
			v4 = v14
		}
		return C.char(int8(184 - 256))
	}
	return C.char(C.sub_4831C0(C.int(uintptr(v3)), C.int(v2)))
}

//export sub_481770
func sub_481770(a1 *C.uint32_t, a2 C.int, a3 C.ushort) *C.char {
	tile := &C.nox_tile_defs_arr[a3]
	if !bool(C.get_nox_client_texturedFloors_154956()) && (tile.field_58&1) == 1 {
		C.dword_5d4594_1193156 = 1
	}
	cl := C.int(tile.color_48)
	a1u := (*[2]uint32)(unsafe.Pointer(a1))
	v4 := memmap.Uint8(0x973F18, 7696)
	tilePtr := uint32(uintptr(C.nox_video_tileBuf_ptr_3798796))
	tileEnd := uint32(uintptr(C.nox_video_tileBuf_end_3798844))
	v5 := tileEnd
	v6 := uint32(C.dword_5d4594_3798804)*(uint32(C.dword_5d4594_3798840)+a1u[1]-uint32(C.dword_5d4594_3798824)) + tilePtr +
		((uint32(C.dword_5d4594_3798836) + a1u[0] - uint32(C.dword_5d4594_3798820)) << v4)
	if v6 >= tileEnd {
		v6 += tilePtr - tileEnd
	}
	if v6+*memmap.PtrUint32(0x973CE0, 376) < tileEnd {
		return (*C.char)(unsafe.Pointer(uintptr(uint32(C.sub_484450(cl, C.int(v6))))))
	}
	var res uintptr
	for v7 := uintptr(0); v7 < 184; v7 += 4 {
		v8 := *memmap.PtrUint32(0x973CE0, 192+v7) << v4
		v9 := *memmap.PtrUint32(0x973CE0, 384+v7) << v4
		if v6+v9+v8 < v5 {
			res = uintptr(uint32(C.sub_49D1C0(unsafe.Pointer(uintptr(v6+v8)), cl, C.int(v9))))
		} else {
			v10 := int32(v5 - v8 - v6)
			if v10 <= 0 {
				v6 += tilePtr - v5
				res = uintptr(uint32(C.sub_49D1C0(unsafe.Pointer(uintptr(v6+v8)), cl, C.int(v9))))
			} else {
				C.sub_49D1C0(unsafe.Pointer(uintptr(v6+v8)), cl, C.int(v10))
				C.sub_49D1C0(unsafe.Pointer(uintptr(tilePtr)), cl, C.int(v9-uint32(v10)))
				res = uintptr(tilePtr - tileEnd)
				v6 += tilePtr - tileEnd
			}
		}
		v5 = uint32(uintptr(C.nox_video_tileBuf_end_3798844))
		v6 += uint32(C.dword_5d4594_3798804)
		v4 = memmap.Uint8(0x973F18, 7696)
	}
	return (*C.char)(unsafe.Pointer(res))
}

func g314_swprintf_d(dst *C.wchar2_t, v C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%d", v)
}
