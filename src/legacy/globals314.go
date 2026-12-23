package legacy

/*
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME5_2.h"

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
	void (*fn)(void*, uint32_t) = (void (*)(void*, uint32_t))((nox_drawable*)dr)->draw_func;
	fn(vp, dr);
}
static uint8_t* g314_pixbuf_row(int y) {
	return nox_pixbuffer_rows_3798784[y];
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
	d := asDrawable(dr)
	var img *C.nox_video_bag_image_t
	if d.DrawFuncPtr == C.g314_fn_static_draw() {
		if d.ObjClass&0x40000 != 0 && d.ObjFlags&0x1000000 == 0 {
			return d.DrawFuncPtr
		}
		img = (*C.nox_thing_static_draw_t)(d.DrawData).img
	} else {
		data := (*C.nox_thing_static_random_draw_t)(d.DrawData)
		if d.AnimFrameSlave >= uint32(data.count) {
			return nil
		}
		img = unsafe.Slice(data.images, data.count)[d.AnimFrameSlave]
	}
	pix := asImage(img).Pixdata()
	if len(pix) < 17 {
		return nil
	}
	v5, v6, x, y := spriteGeometry(pix)
	v7 := x + int32(d.PosVec.X) - int32(byte(d.Field_0))
	resY := y + int32(d.PosVec.Y) - int32(int16(d.ZVal2)) - int32(int16(d.ZVal)) - int32(byte(d.Field_0>>8))
	if v7 < int32(C.dword_5d4594_3798820) || v7+v5 >= int32(C.dword_5d4594_3798820)+int32(C.dword_5d4594_3798800) ||
		resY < int32(C.dword_5d4594_3798824) || resY+v6 >= int32(C.dword_5d4594_3798824)+int32(C.dword_5d4594_3798808) {
		d.Field_86 = 0
		return unsafe.Pointer(uintptr(uint32(resY))) //pointeraudit:ignore The C return type carries a screen coordinate.
	}
	v10 := int32(C.nox_xxx_waypointCounterMB_587000_154948)
	if v10 <= 0 {
		d.Field_86 = 0
		v10 = int32(C.nox_xxx_waypointCounterMB_587000_154948)
	}
	if v10-int32(d.Field_86) <= 1 && v10 > 0 {
		d.Field_86 = uint32(v10)
		return unsafe.Pointer(uintptr(uint32(resY))) //pointeraudit:ignore The C return type carries a screen coordinate.
	}
	pitch := int(C.dword_5d4594_3798804)
	row := int(resY) + int(C.dword_5d4594_3798840) - int(C.dword_5d4594_3798824)
	col := int(v7) + int(C.dword_5d4594_3798836) - int(C.dword_5d4594_3798820)
	currentTilePixels().drawRuns(pix[17:], row*pitch+2*col, pitch, int(v5), int(v6))
	if v6 == 0 {
		return unsafe.Pointer(uintptr(^uint32(0)))
	}
	return nil
}

func currentTilePixels() tilePixels {
	base := C.nox_video_tileBuf_ptr_3798796
	size := uintptr(C.nox_video_tileBuf_end_3798844) - uintptr(base)
	return unsafe.Slice((*byte)(base), size)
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
	v2 := AsDrawableP(intPtr(arg0))
	if uint32(arg0) == *memmap.PtrUint32(0x852978, 8) {
		return
	}
	v3 := v2.ObjFlags
	if (v3&0x8000) != 0 || (bool(C.nox_client_drawable_testBuff_4356C0((*C.nox_drawable)(unsafe.Pointer(v2)), 0)) &&
		!bool(C.nox_client_drawable_testBuff_4356C0((*C.nox_drawable)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x852978, 8)))), 21))) {
		return
	}
	v4 := v2.ObjClass
	if (v4&2) != 0 && (v2.ObjSubClass&0x4000) != 0 {
		return
	}
	if (v4&0x80400206) == 0 && v2.TypeIDVal != *memmap.PtrUint32(0x5D4594, 1096648) {
		return
	}
	if C.nox_xxx_client_4984B0_drawable((*C.nox_drawable)(unsafe.Pointer(v2))) == 0 {
		return
	}
	if (v2.ObjClass & 4) != 0 {
		v6 := C.nox_common_playerInfoGetByID_417040(C.int(v2.NetCode32))
		if v6 == nil || (asPlayerS(v6).Field3680&1) != 0 {
			return
		}
	}
	v7 := v2.ObjClass
	if ((v7&0x400000) != 0 && (v2.ObjSubClass&0x80) == 0) || ((v7&2) != 0 && v2.AnimInd == 10) {
		return
	}
	v23 := float32(float64(int32(v2.PosVec.Y)) - float64(v2.ZSizeMax) - float64(int16(v2.ZVal)))
	v29 := int32(C.nox_float2int(C.float(v23)))
	v24 := float32(float64(int32(v2.PosVec.Y)) - float64(v2.ZSizeMin) - float64(int16(v2.ZVal)))
	v8i := int32(C.nox_float2int(C.float(v24)))
	p2 := (*C.int2)(intPtr(a2))
	hit := false
	var v15i, v16i int32
	if v2.Shape.Kind == 2 {
		rad := v2.Shape.Circle.R
		radSq := int32(C.nox_float2int(C.float(rad * rad)))
		v17 := int32(C.nox_float2int(C.float(rad)))
		v18 := int32(v2.PosVec.X)
		v19 := v18 - v17
		v20 := v18 + v17
		v21 := int32(p2.field_4)
		if v21 <= v8i {
			v8i = v29
			if v21 >= v29 {
				mx := int32(p2.field_0)
				if mx <= v19 || mx >= v20 {
					return
				}
				hit = true
			}
		}
		if !hit {
			dx := int32(p2.field_0) - v18
			dy := v21 - v8i
			v15i = radSq
			v16i = dx*dx + dy*dy
		}
	} else {
		if v2.Shape.Kind != 3 {
			return
		}
		var a1f, a3f C.float2
		a1f.field_0 = C.float(float64(int32(v2.PosVec.X)))
		a1f.field_4 = C.float(float64(v8i))
		a3f.field_0 = C.float(float64(int32(p2.field_0)))
		a3f.field_4 = C.float(float64(int32(p2.field_4)))
		if C.nox_xxx_map_57B850(&a1f, (*C.float)(unsafe.Pointer(&v2.Shape)), &a3f) != 0 {
			hit = true
		} else {
			a1f.field_4 = C.float(float64(v29))
			if C.nox_xxx_map_57B850(&a1f, (*C.float)(unsafe.Pointer(&v2.Shape)), &a3f) != 0 {
				hit = true
			} else {
				v9 := int32(v2.PosVec.X) + int32(C.nox_float2int(C.float(v2.Shape.Box.LeftBottom2)))
				v10 := v29 + int32(C.nox_float2int(C.float(v2.Shape.Box.LeftTop2)))
				v11 := v8i + int32(C.nox_float2int(C.float(v2.Shape.Box.LeftTop2)))
				mx := int32(p2.field_0)
				my := int32(p2.field_4)
				if uint32(mx) > uint32(v9) && mx < int32(v2.PosVec.X) && uint32(my) > uint32(v10) && my < v11 {
					hit = true
				} else {
					v13 := int32(v2.PosVec.X) + int32(C.nox_float2int(C.float(v2.Shape.Box.RightTop)))
					v14 := v29 + int32(C.nox_float2int(C.float(v2.Shape.Box.RightBottom)))
					v15i = v8i + int32(C.nox_float2int(C.float(v2.Shape.Box.RightBottom)))
					if mx < int32(v2.PosVec.X) || mx >= v13 || my <= v14 {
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
	v26 := float32(float64(int16(v2.ZVal)) + float64(int32(v2.PosVec.Y)) + float64(v2.ZSizeMin))
	v22 := int32(C.nox_float2int(C.float(v26)))
	if v22 > *memmap.PtrInt32(0x5D4594, 1096628) {
		*memmap.PtrUint32(0x5D4594, 1096628) = uint32(v22)
		C.dword_5d4594_1096640 = unsafe.Pointer(v2)
	}
	if uint32(arg0) != *memmap.PtrUint32(0x852978, 8) && v22 > int32(C.dword_5d4594_1096636) && C.nox_xxx_client_57B400(arg0) != 0 {
		if C.dword_8531A0_2576 != 0 && AsPlayerP(unsafe.Pointer(uintptr(C.dword_8531A0_2576))).PlayerClass() == 1 &&
			v2.TypeIDVal == *memmap.PtrUint32(0x5D4594, 1096632) {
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
	sl.field_100.width = 16
	sl.field_100.height = 12
	C.nox_xxx_wndSetOffsetMB_46AE40(C.int(uintptr(unsafe.Pointer(sl.field_100))), 0, -15)
	C.sub_4B5700(sl, nil, nil,
		unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098432))),
		unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098436))),
		unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098436))))
	C.dword_5d4594_1098592 = (*C.nox_slider_data)(sl.widget_data).max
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
					AsDrawableP(unsafe.Pointer(uintptr(dr))).PosVec.X = int(v3) + 20
					AsDrawableP(unsafe.Pointer(uintptr(dr))).PosVec.Y = int(v1) + 25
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
			AsDrawableP(unsafe.Pointer(dr)).NetCode32 = *memmap.PtrUint32(0x5D4594, 1098636+4*v5+8)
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
	v5 := (*listBoxState)(v3.widget_data)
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
	v5.Slider = uint32(uintptr(unsafe.Pointer(v1)))
	v5.Up = uint32(uintptr(unsafe.Pointer(v2)))
	v5.Down = uint32(uintptr(unsafe.Pointer(v10)))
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
		pkt, freeBuf := alloc.New(choicePacket{})
		*pkt = choicePacket{Op: 0xd0, Action: 2, Choice: 1}
		C.nox_netlist_addToMsgListCli_40EBC0(31, 0, (*C.uint8_t)(unsafe.Pointer(pkt)), 3)
		freeBuf()
	case 3909:
		*memmap.PtrUint8(0x5D4594, 1123516) = 2
		pkt, freeBuf := alloc.New(choicePacket{})
		*pkt = choicePacket{Op: 0xd0, Action: 2, Choice: 2}
		C.nox_netlist_addToMsgListCli_40EBC0(31, 0, (*C.uint8_t)(unsafe.Pointer(pkt)), 3)
		freeBuf()
	}
	return 0
}

//export sub_479C40
func sub_479C40(a1 *C.uint32_t, a2 C.int) C.int {
	v2 := uint8(C.nox_xxx_bookGet_430B40_get_mouse_prev_seq())
	if C.sub_44D930() == 0 && (v2&0x7F) < 0x1E && (v2&8) != 0 {
		var xLeft, yTop C.uint
		w := (*C.nox_window)(unsafe.Pointer(a1))
		C.nox_client_wndGetPosition_46AA60(w, &xLeft, &yTop)
		C.sub_49CD30(C.int(xLeft), C.int(yTop), w.width, w.height-2, C.int(*memmap.PtrInt32(0x5D4594, 1107052)), 4)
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
	pix := asImage((*C.nox_video_bag_image_t)(intPtr(a1))).Pixdata()
	if len(pix) < 17 {
		return nil
	}
	v12, h, x, v15 := spriteGeometry(pix)
	v13 := h - int32(a9)
	v43 := v12
	v40 := v12
	v41 := v13
	if v13 <= 0 {
		return (*C.int)(unsafe.Pointer(&pix[0]))
	}
	resX := x + int32(a2)
	runs := spriteRuns(pix[17:])
	v17 := v15 + int32(a3)
	v53 := v17
	clipR := int32(C.dword_5d4594_3807116)
	clipB := int32(C.dword_5d4594_3807152)
	clipL := int32(C.dword_5d4594_3807140)
	clipT := int32(C.dword_5d4594_3807136)
	if resX > clipR || v17 > clipB {
		return (*C.int)(unsafe.Pointer(uintptr(uint32(resX)))) //pointeraudit:ignore The C return type carries a screen coordinate.
	}
	if resX < clipL {
		if resX+v12 < clipL {
			return (*C.int)(unsafe.Pointer(uintptr(uint32(resX)))) //pointeraudit:ignore The C return type carries a screen coordinate.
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
			return (*C.int)(unsafe.Pointer(uintptr(uint32(resX)))) //pointeraudit:ignore The C return type carries a screen coordinate.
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
		return (*C.int)(unsafe.Pointer(uintptr(uint32(resX)))) //pointeraudit:ignore The C return type carries a screen coordinate.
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
		return (*C.int)(unsafe.Pointer(uintptr(uint32(resX)))) //pointeraudit:ignore The C return type carries a screen coordinate.
	}
	for i := int32(0); i < v44; i++ {
		if _, ok := runs.drawEdgeRow(nil, int(v43), 0, nil); !ok {
			return nil
		}
	}
	v46.field_4 = C.int(v53)
	C.sub_473970(&v46, &v45)
	if v41 <= 0 {
		return (*C.int)(unsafe.Pointer(uintptr(^uint32(0))))
	}
	first, last := unsafe.Slice((*int32)(unsafe.Pointer(a4)), 3), unsafe.Slice((*int32)(unsafe.Pointer(a5)), 3)
	var base, step [3]uint32
	for i := range base {
		base[i] = uint32(first[i] << 8)
		step[i] = uint32(((last[i] << 8) - (first[i] << 8)) / v43)
	}
	shade := func(dst, src []uint16, x int) {
		var start [3]uint32
		for i := range start {
			start[i] = base[i] + uint32(x)*step[i]
		}
		Sub_480860(dst, src, len(src), start[:], step[:])
	}
	col := int(resX + v20)
	pitch := int(C.nox_getBackbufferPitch()) / 2
	if col < 0 || col+int(v40) > pitch {
		return nil
	}
	var previous []uint16
	for y := int32(0); y < v41; y++ {
		row := unsafe.Slice((*uint16)(unsafe.Pointer(C.g314_pixbuf_row(C.int(v17+y)))), pitch)[col : col+int(v40)]
		if C.nox_client_highResFrontWalls_80820 != 0 || (v45.field_4&1) == 0 {
			n, ok := runs.drawEdgeRow(row, int(v43), int(v10), shade)
			if !ok {
				return nil
			}
			previous = row[:n]
		} else {
			copy(row, previous)
			previous = nil
			if _, ok := runs.drawEdgeRow(nil, int(v43), 0, nil); !ok {
				return nil
			}
		}
		v45.field_4++
	}
	return nil
}

func tileStart(point *C.uint32_t, shift byte, pitch int) int {
	xy := (*C.int2)(unsafe.Pointer(point))
	row := int(xy.field_4) + int(C.dword_5d4594_3798840) - int(C.dword_5d4594_3798824)
	col := int(xy.field_0) + int(C.dword_5d4594_3798836) - int(C.dword_5d4594_3798820)
	return row*pitch + (col << shift)
}

//export nox_xxx_tileDraw_4815E0
func nox_xxx_tileDraw_4815E0(a1 *C.uint32_t, a2 C.int) C.char {
	buf := currentTilePixels()
	src := asImage((*C.nox_video_bag_image_t)(intPtr(a2))).Pixdata()
	if len(buf) == 0 || len(src) == 0 {
		return 0
	}
	shift := memmap.Uint8(0x973F18, 7696)
	pitch := int(C.dword_5d4594_3798804)
	start := tileStart(a1, shift, pitch) % len(buf)
	if start < 0 {
		start += len(buf)
	}
	if start+int(*memmap.PtrInt32(0x973CE0, 376)) < len(buf) {
		return C.char(sub_4831C0(C.int(uintptr(unsafe.Pointer(&src[0]))), C.int(uintptr(unsafe.Pointer(&buf[start])))))
	}
	offsets := memmap.PtrT[[46]uint32](0x973CE0, 192)
	sizes := memmap.PtrT[[46]uint32](0x973CE0, 384)
	for i, off := range offsets {
		n := int(sizes[i] << shift)
		if n > len(src) || n > len(buf) {
			return 0
		}
		first, second := buf.spans(start+(int(off)<<shift), n)
		copy(first, src[:n])
		copy(second, src[len(first):n])
		src = src[n:]
		start += pitch
	}
	return C.char(int8(184 - 256))
}

//export sub_481770
func sub_481770(a1 *C.uint32_t, a2 C.int, a3 C.ushort) *C.char {
	tile := &C.nox_tile_defs_arr[a3]
	if !bool(C.get_nox_client_texturedFloors_154956()) && (tile.field_58&1) == 1 {
		C.dword_5d4594_1193156 = 1
	}
	cl := C.int(tile.color_48)
	buf := currentTilePixels()
	if len(buf) == 0 {
		return nil
	}
	shift := memmap.Uint8(0x973F18, 7696)
	pitch := int(C.dword_5d4594_3798804)
	start := tileStart(a1, shift, pitch) % len(buf)
	if start < 0 {
		start += len(buf)
	}
	if start+int(*memmap.PtrUint32(0x973CE0, 376)) < len(buf) {
		return (*C.char)(unsafe.Pointer(uintptr(uint32(sub_484450(cl, C.int(uintptr(unsafe.Pointer(&buf[start]))))))))
	}
	offsets := memmap.PtrT[[46]uint32](0x973CE0, 192)
	sizes := memmap.PtrT[[46]uint32](0x973CE0, 384)
	var res int
	for i, off := range offsets {
		n := int(sizes[i] << shift)
		if n > len(buf) {
			return nil
		}
		pos := (start + (int(off) << shift)) % len(buf)
		first, second := buf.spans(pos, n)
		fillTileBytes(first, uint32(cl))
		fillTileBytes(second, uint32(cl))
		res = 0
		if pos+n >= len(buf) {
			res = -len(buf)
		}
		start += pitch
	}
	return (*C.char)(unsafe.Pointer(uintptr(res)))
}

func g314_swprintf_d(dst *C.wchar2_t, v C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%d", v)
}
