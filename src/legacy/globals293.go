package legacy

/*
#include <stdlib.h>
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
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME5_2.h"
#include "client__drawable__drawable.h"
#include "common__system__team.h"
#include "client__gui__chathelp.h"
#include "client__gui__gadgets__listbox.h"
#include "client__gui__guicon.h"
#include "client__gui__guiinv.h"
#include "client__gui__guiquit.h"
#include "client__gui__guivote.h"
#include "client__gui__window.h"
#include "client__network__cdecode.h"
#include "client__network__deathmsg.h"
#include "client__shell__noxworld.h"
#include "client__draw__fx.h"
#include "client__gui__guibook.h"
#include "client__video__draw_common.h"
#include "common__magic__speltree.h"
#include "common__net_list.h"
#include "defs.h"
#include "input_common.h"

extern int nox_win_height;
extern int nox_win_width;
extern nox_list_item_t nox_gui_wol_servers_list;
extern nox_render_data_t* nox_draw_curDrawData_3799572;
extern uint32_t dword_5d4594_1203832;
extern uint32_t dword_5d4594_1301776;
extern uint32_t dword_5d4594_1301780;
extern uint32_t dword_5d4594_1303508;
extern uint32_t dword_5d4594_1305684;
extern uint32_t dword_5d4594_1305788;
extern uint32_t dword_8531A0_2572;
extern uint32_t nox_color_black_2650656;
extern uint32_t nox_color_yellow_2589772;
extern uint32_t nox_server_connectionType_3596;
extern uint32_t nox_server_sanctuaryHelp_54276;
extern uint32_t nox_wol_servers_sorting_166704;
extern unsigned int nox_player_netCode_85319C;

static void c293_call_draw_fn(void* fn, int vp, int dr) {
	((void (*)(int, int))fn)(vp, dr);
}

static uint32_t c293_fn_4CA540() {
	return (uint32_t)(uintptr_t)&nox_xxx_sprite_4CA540;
}

static void c293_swprintf_copy(wchar2_t* dst, const wchar2_t* fmt) {
	nox_swprintf(dst, fmt);
}

static void c293_swprintf_plus_s(wchar2_t* dst, const wchar2_t* s) {
	static const wchar2_t fmt[] = {'+', '%', 's', 0};
	nox_swprintf(dst, fmt, s);
}

static void c293_swprintf_int(wchar2_t* dst, int v) {
	static const wchar2_t fmt[] = {'%', 'd', 0};
	nox_swprintf(dst, fmt, v);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_495500
func sub_495500(a1 *C.int) *C.int {
	p1 := unsafe.Pointer(a1)
	csLarge := C.CString("large")
	v1 := C.nox_xxx_guiFontPtrByName_43F360(csLarge)
	C.free(unsafe.Pointer(csLarge))
	v2 := ldI32(p1, 0)
	v3 := 0
	v28, free28 := alloc.Make([]C.wchar2_t{}, 32)
	defer free28()
	v29, free29 := alloc.Make([]C.wchar2_t{}, 32)
	defer free29()
	v30, free30 := alloc.Make([]C.wchar2_t{}, 32)
	defer free30()
	v28[0] = 0
	v29[0] = 0
	v30[0] = 0
	var v21, v22, v23, v25, v26, v27 C.int
	if v2 != 0 {
		v5 := unsafe.Pointer(C.nox_common_playerInfoGetByID_417040(C.int(v2)))
		if v5 != nil {
			v3 = 1
			C.c293_swprintf_copy(&v29[0], (*C.wchar2_t)(unsafe.Add(v5, 4704)))
		}
	}
	if ldI32(p1, 4) != 0 {
		v6 := unsafe.Pointer(C.nox_common_playerInfoGetByID_417040(C.int(ldI32(p1, 4))))
		if v6 != nil {
			if v3 != 0 {
				C.c293_swprintf_plus_s(&v28[0], (*C.wchar2_t)(unsafe.Add(v6, 4704)))
			} else {
				C.c293_swprintf_copy(&v28[0], (*C.wchar2_t)(unsafe.Add(v6, 4704)))
			}
		}
	}
	if ldI32(p1, 8) != 0 {
		v7 := unsafe.Pointer(C.nox_common_playerInfoGetByID_417040(C.int(ldI32(p1, 8))))
		if v7 != nil {
			C.c293_swprintf_copy(&v30[0], (*C.wchar2_t)(unsafe.Add(v7, 4704)))
		}
	}
	var v8 unsafe.Pointer
	if ldI32(p1, 16) != 1 {
		if ldI32(p1, 16) == 2 {
			switch ldI32(p1, 12) {
			case 1, 12:
				v8 = unsafe.Pointer(C.nox_xxx_spellIcon_424A90(5))
			case 2:
				v8 = unsafe.Pointer(C.nox_xxx_spellGetAbilityIcon_425310(1, 0))
			case 4:
				v8 = unsafe.Pointer(C.nox_xxx_spellIcon_424A90(130))
			case 5:
				v8 = unsafe.Pointer(C.nox_xxx_spellIcon_424A90(60))
			case 9, 17:
				v8 = unsafe.Pointer(C.nox_xxx_spellIcon_424A90(43))
			case 15:
				v8 = unsafe.Pointer(C.nox_xxx_spellIcon_424A90(56))
			case 16:
				v8 = unsafe.Pointer(C.nox_xxx_spellIcon_424A90(16))
			default:
				v8 = u32Ptr(memmap.Uint32(0x5D4594, 1203828))
			}
		} else {
			v8 = u32Ptr(memmap.Uint32(0x5D4594, 1203828))
		}
	} else {
		t9 := C.nox_get_thing(C.int(ldI32(p1, 12)))
		if t9 == nil {
			v8 = u32Ptr(memmap.Uint32(0x5D4594, 1203828))
		} else {
			if t9.pri_class&0x1001000 != 0 {
				C.sub_4B9650(C.int(ldI32(p1, 12)))
			}
			v8 = u32Ptr(uint32(t9.pretty_image))
		}
	}
	if v8 == nil {
		v8 = u32Ptr(memmap.Uint32(0x5D4594, 1203828))
	}
	C.nox_draw_imageMeta_47D5C0((*C.nox_video_bag_image_t)(v8), (*C.uint32_t)(unsafe.Pointer(&v27)), (*C.uint32_t)(unsafe.Pointer(&v26)), (*C.uint32_t)(unsafe.Pointer(&v23)), (*C.uint32_t)(unsafe.Pointer(&v25)))
	C.nox_xxx_drawGetStringSize_43F840(v1, &v29[0], &v21, &v22, 0)
	v11 := v21
	C.nox_xxx_drawGetStringSize_43F840(v1, &v28[0], &v21, &v22, 0)
	v12 := v21 + v11
	C.nox_xxx_drawGetStringSize_43F840(v1, &v30[0], &v21, &v22, 0)
	v13 := v12 + v23 + v21 + 20
	v14 := C.nox_win_width - (v12 + v23 + v21 + 10)
	v15 := v14 / 2
	v16 := C.int(36 * C.dword_5d4594_1203832)
	C.nox_client_drawRectFilledAlpha_49CF10(v14/2-5, v16, v13, 36)
	v17 := v16 + (36-v22)/2
	if ldI32(p1, 0) != 0 {
		C.nox_xxx_drawSetTextColor_434390(C.int(memmap.Int32(0x5D4594, 2597996)))
		if uint32(ldI32(p1, 0)) == uint32(C.nox_player_netCode_85319C) {
			C.nox_xxx_drawSetTextColor_434390(C.int(C.dword_8531A0_2572))
		}
		v15 = C.nox_xxx_drawString_43F6E0(v1, &v29[0], v14/2, v17)
	}
	if ldI32(p1, 4) != 0 {
		C.nox_xxx_drawSetTextColor_434390(C.int(memmap.Int32(0x5D4594, 2597996)))
		if uint32(ldI32(p1, 4)) == uint32(C.nox_player_netCode_85319C) {
			C.nox_xxx_drawSetTextColor_434390(C.int(C.dword_8531A0_2572))
		}
		v15 = C.nox_xxx_drawString_43F6E0(v1, &v28[0], v15, v17)
	}
	v18 := v15 + 5
	if v8 != nil {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(v8), v18-v27, v16+(36-v25)/2-v26)
	}
	result := a1
	v20 := v18 + v23 + 5
	if ldI32(p1, 8) != 0 {
		C.nox_xxx_drawSetTextColor_434390(C.int(memmap.Int32(0x5D4594, 2597996)))
		if uint32(ldI32(p1, 8)) == uint32(C.nox_player_netCode_85319C) {
			C.nox_xxx_drawSetTextColor_434390(C.int(C.dword_8531A0_2572))
		}
		result = (*C.int)(intPtr(C.nox_xxx_drawString_43F6E0(v1, &v30[0], v20, v17)))
	}
	return result
}

//export sub_495BB0
func sub_495BB0(dr *C.nox_drawable, vp *C.nox_draw_viewport_t) *C.uint32_t {
	p1 := unsafe.Pointer(dr)
	p2 := unsafe.Pointer(vp)
	result := ldPtr(p1, 114*4)
	for result != nil {
		v3 := ldPtr(result, 16*4)
		kind := ldU32(result, 0)
		if kind == 1 {
			sub_495BF0(C.int(uintptr(p1)), C.int(uintptr(result)), C.int(uintptr(p2)))
		} else if kind == 2 {
			sub_495D00((*C.uint32_t)(p1), C.int(uintptr(result)), (*C.uint32_t)(p2))
		}
		result = v3
	}
	return (*C.uint32_t)(result)
}

//export sub_495BF0
func sub_495BF0(a1, a2, a3 C.int) C.int {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	result := int(ldU8(p2, 56))
	v13 := byte(0xFF)
	if result <= 0 {
		if ldU32(p1, 12) == ldU32(p1, 32) && ldU32(p1, 16) == ldU32(p1, 36) {
			stU8(p2, 56, 0)
			return C.int(result)
		}
	} else {
		allSame := true
		for v3 := 0; v3 < result; v3++ {
			off := 8 + 8*v3
			if !(ldU32(p2, off) == ldU32(p2, off+8) || ldU32(p2, off+4) == ldU32(p2, off+12)) {
				allSame = false
				break
			}
		}
		if allSame && ldU32(p1, 12) == ldU32(p1, 32) && ldU32(p1, 16) == ldU32(p1, 36) {
			stU8(p2, 56, 0)
			return C.int(result)
		}
	}
	v6 := ldU32(p1, 12)
	v7 := ldU32(p1, 16)
	if result > 0 {
		for v8 := 0; v8 < int(ldU8(p2, 56)); v8++ {
			v13 -= 42
			C.nox_client_drawEnableAlpha_434560(1)
			C.nox_client_drawSetAlpha_434580(C.uchar(v13))
			stU32(p1, 12, ldU32(p2, 8+8*v8))
			stU32(p1, 16, ldU32(p2, 12+8*v8))
			C.c293_call_draw_fn(ldPtr(p1, 300), a3, a1)
		}
	}
	for v10 := int(ldU8(p2, 56)); v10 > 0; v10-- {
		off := 8 * v10
		stU32(p2, off+8, ldU32(p2, off))
		stU32(p2, off+12, ldU32(p2, off+4))
	}
	stU32(p1, 12, v6)
	stU32(p1, 16, v7)
	v12 := ldU8(p2, 56)
	stU32(p2, 8, v6)
	stU32(p2, 12, v7)
	if v12 != 5 {
		stU8(p2, 56, v12+1)
	}
	C.nox_client_drawEnableAlpha_434560(0)
	return 1
}

//export sub_495D00
func sub_495D00(a1 *C.uint32_t, a2 C.int, a3 *C.uint32_t) C.int {
	p1 := unsafe.Pointer(a1)
	p2 := intPtr(a2)
	p3 := unsafe.Pointer(a3)
	v4 := int(ldU8(p2, 56))
	v26 := byte(0xFF)
	if v4 <= 0 {
		if ldU32(p1, 12) == ldU32(p1, 32) {
			res := ldU32(p1, 36)
			if ldU32(p1, 16) == res {
				stU8(p2, 56, 0)
				return C.int(res)
			}
		}
	} else {
		allSame := true
		for v3 := 0; v3 < v4; v3++ {
			off := 8 + 8*v3
			if !(ldU32(p2, off) == ldU32(p2, off+8) || ldU32(p2, off+4) == ldU32(p2, off+12)) {
				allSame = false
				break
			}
		}
		if allSame && ldU32(p1, 12) == ldU32(p1, 32) {
			res := ldU32(p1, 36)
			if ldU32(p1, 16) == res {
				stU8(p2, 56, 0)
				return C.int(res)
			}
		}
	}
	v9 := ldI32(p1, 12) + ldI32(p3, 0) - ldI32(p3, 16)
	dirOff := uintptr(64 * ldU32(p1, 77*4))
	v30 := ldI32(p1, 16) - int32(ldI16(p1, 104)) - int32(ldI16(p1, 106)) - ldI32(p3, 20) + ldI32(p3, 4) - 10
	dxF := memmap.Float32(0x587000, 194136+dirOff)
	dyF := memmap.Float32(0x587000, 194140+dirOff)
	v11 := int32(C.nox_float2int(C.float(float64(dxF)*-12.0))) + v9
	v31 := int32(C.nox_float2int(C.float(float64(dyF)*-12.0))) + v30
	if ldU8(p2, 56) != 0 {
		for v27 := 0; v27 < int(ldU8(p2, 56)); v27++ {
			v26 -= 63
			C.nox_client_drawEnableAlpha_434560(1)
			C.nox_client_drawSetAlpha_434580(C.uchar(v26))
			hx := ldI32(p2, 8+8*v27)
			hy := ldI32(p2, 12+8*v27)
			v13 := ldI32(p3, 0) + hx - ldI32(p3, 16)
			v14 := hy - int32(ldI16(p1, 104)) - int32(ldI16(p1, 106)) - ldI32(p3, 20) + ldI32(p3, 4) - 10
			v15 := int32(C.nox_float2int(C.float(float64(dxF)*-12.0))) + v13
			v16 := int32(C.nox_float2int(C.float(float64(dyF)*-12.0))) + v14
			v17 := C.nox_color_rgb_4344A0(200, 200, 200)
			C.nox_client_drawSetColor_434460(C.int(v17))
			C.nox_client_drawAddPoint_49F500(C.int(v11), C.int(v31))
			C.nox_client_drawAddPoint_49F500(C.int(v15), C.int(v16))
			C.nox_client_drawLineFromPoints_49E4B0()
			v11 = v15
			v31 = v16
		}
	}
	for v19 := int(ldU8(p2, 56)); v19 > 0; v19-- {
		off := 8 * v19
		stU32(p2, off+8, ldU32(p2, off))
		stU32(p2, off+12, ldU32(p2, off+4))
	}
	stU32(p2, 8, ldU32(p1, 12))
	stU32(p2, 12, ldU32(p1, 16))
	v21 := ldU8(p2, 56)
	if v21 != 5 {
		stU8(p2, 56, v21+1)
	}
	C.nox_client_drawEnableAlpha_434560(0)
	return 1
}

//export nox_xxx_fxDrawTurnUndead_499880
func nox_xxx_fxDrawTurnUndead_499880(a1 *C.short) *C.uint32_t {
	if memmap.Uint32(0x5D4594, 1217508) == 0 {
		cs := C.CString("UndeadKiller")
		*memmap.PtrUint32(0x5D4594, 1217508) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0(cs))
		C.free(unsafe.Pointer(cs))
	}
	p1 := unsafe.Pointer(a1)
	x := int32(ldI16(p1, 0))
	y := int32(ldI16(p1, 2))
	var result unsafe.Pointer
	fn4CA540 := uint32(C.c293_fn_4CA540())
	for i := 0; i < 256; i += 6 {
		result = unsafe.Pointer(C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(memmap.Int32(0x5D4594, 1217508)), C.int(x), C.int(y)))
		if result != nil {
			v4 := uintptr(8 * int16(i))
			stU16(result, 254*2, uint16(i))
			stF32(result, 117*4, float32(float64(memmap.Float32(0x587000, 194136+v4))*4.0))
			stF32(result, 118*4, float32(float64(memmap.Float32(0x587000, 194140+v4))*4.0))
			stU32(result, 119*4, 0)
			stU32(result, 79*4, uint32(C.gameFrame()))
			stU32(result, 81*4, uint32(x))
			stU32(result, 82*4, uint32(y))
			stU32(result, 115*4, fn4CA540)
			C.nox_xxx_spriteToList_49BC80_drawable((*C.nox_drawable)(result))
			C.nox_xxx_spriteToSightDestroyList_49BAB0_drawable((*C.nox_drawable)(result))
		}
	}
	return (*C.uint32_t)(result)
}

//export nox_xxx_bookRewardCli_499CF0
func nox_xxx_bookRewardCli_499CF0(a1 *C.int, a2, a3 C.int) {
	if !C.nox_common_gameFlags_check_40A5C0(2048) ||
		uint32(C.nox_xxx_bookGet_430B40_get_mouse_prev_seq())-memmap.Uint32(0x5D4594, 1217504) >= 2 {
		*memmap.PtrUint32(0x5D4594, 1217504) = uint32(C.nox_xxx_bookGet_430B40_get_mouse_prev_seq())
		var v4 C.int
		if uintptr(unsafe.Pointer(a1)) == 2 {
			v4 = 0
		} else if uintptr(unsafe.Pointer(a1)) == 3 {
			v4 = 3
		} else {
			v4 = 2
		}
		var a3a C.int2
		a3a.field_0 = 5
		a3a.field_4 = C.nox_win_height / 3
		C.nox_xxx_bookSetForward_45D200(a1, a2, &a3a)
		C.nox_xxx_draw_499E70(v4, a3a.field_0, a3a.field_4, 271, 166, 1, 1)
		C.nox_xxx_draw_499E70(v4, a3a.field_0, a3a.field_4, 135, 166, 2, 1)
		C.nox_xxx_draw_499E70(v4, a3a.field_0, a3a.field_4+166, 135, 166, 2, 1)
		C.nox_xxx_draw_499E70(v4, a3a.field_0+271, a3a.field_4, 271, 166, 1, 2)
		C.nox_xxx_draw_499E70(v4, a3a.field_0+135, a3a.field_4, 135, 166, 2, 2)
		C.nox_xxx_draw_499E70(v4, a3a.field_0+135, a3a.field_4+166, 135, 166, 2, 2)
		if uintptr(unsafe.Pointer(a1)) != 4 && a3 == 1 {
			C.nox_xxx_bookFillAll_45D570(C.int(uintptr(unsafe.Pointer(a1))), a2)
		}
	}
}

//export sub_499F60
func sub_499F60(a1, a2, a3 C.int, a4 C.short, a5, a6, a7, a8, a9 C.char, a10 C.int) {
	if memmap.Uint32(0x5D4594, 1217512) == 0 {
		names := []struct {
			off  uintptr
			name string
		}{
			{1217512, "RedBubbleParticle"},
			{1217516, "WhiteBubbleParticle"},
			{1217520, "LightBlueBubbleParticle"},
			{1217524, "OrangeBubbleParticle"},
			{1217528, "GreenBubbleParticle"},
			{1217532, "VioletBubbleParticle"},
			{1217536, "LightVioletBubbleParticle"},
			{1217540, "YellowBubbleParticle"},
		}
		for _, n := range names {
			cs := C.CString(n.name)
			*memmap.PtrUint32(0x5D4594, n.off) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0(cs))
			C.free(unsafe.Pointer(cs))
		}
	}
	v13 := unsafe.Pointer(C.nox_xxx_spriteLoadAdd_45A360_drawable(a1, a2, a3))
	if v13 != nil {
		stU16(v13, 104, uint16(a4))
		r := C.int(ldU8(v13, 152)) | (C.int(uint16(a4)>>8) << 8)
		g := C.int(ldU8(v13, 156))
		b := C.int(ldU8(v13, 160))
		stU32(v13, 108*4, uint32(C.nox_color_rgb_4344A0(r, g, b)))
		var v14 C.uint32_t
		u1 := uint32(a1)
		switch {
		case u1 == memmap.Uint32(0x5D4594, 1217512):
			v14 = C.nox_color_rgb_4344A0(255, 128, 128)
		case u1 == memmap.Uint32(0x5D4594, 1217516):
			v14 = C.nox_color_rgb_4344A0(255, 255, 255)
		case u1 == memmap.Uint32(0x5D4594, 1217524):
			v14 = C.nox_color_rgb_4344A0(255, 100, 50)
		case u1 == memmap.Uint32(0x5D4594, 1217528):
			v14 = C.nox_color_rgb_4344A0(64, 255, 64)
		case u1 == memmap.Uint32(0x5D4594, 1217532):
			v14 = C.nox_color_rgb_4344A0(255, 100, 255)
		case u1 == memmap.Uint32(0x5D4594, 1217536):
			v14 = C.nox_color_rgb_4344A0(255, 200, 255)
		case u1 == memmap.Uint32(0x5D4594, 1217540):
			v14 = C.nox_color_rgb_4344A0(255, 255, 200)
		default:
			v14 = C.nox_color_rgb_4344A0(200, 200, 255)
		}
		stU32(v13, 109*4, uint32(v14))
		stU8(v13, 440, byte(a5))
		stU8(v13, 443, byte(a6))
		stU8(v13, 442, byte(a6))
		stU8(v13, 441, 1)
		stU8(v13, 444, byte(a8))
		stU8(v13, 445, byte(a9))
		stU8(v13, 446, byte(a7))
		C.nox_xxx_spriteToSightDestroyList_49BAB0_drawable((*C.nox_drawable)(v13))
		C.nox_xxx_spriteTransparentDecay_49B950((*C.nox_drawable)(v13), a10)
		C.nox_xxx_sprite_45A110_drawable((*C.nox_drawable)(v13))
	}
}

//export sub_49A6A0
func sub_49A6A0(vp *C.nox_draw_viewport_t, dr *C.nox_drawable) {
	p1 := unsafe.Pointer(vp)
	p2 := unsafe.Pointer(dr)
	v10 := int32(C.nox_xxx_bookGet_430B40_get_mouse_prev_seq())
	var v9 C.int
	if uint32(uintptr(p2)) == memmap.Uint32(0x852978, 8) {
		v9 = C.int(memmap.Uint32(0x85B3FC, 940))
	} else {
		v9 = C.int(C.nox_color_yellow_2589772)
	}
	v2 := (*C.nox_health_change_t)(u32Ptr(uint32(C.dword_5d4594_1301776)))
	if v2 == nil {
		return
	}
	v13, free13 := alloc.Make([]C.wchar2_t{}, 80)
	defer free13()
	for v2 != nil {
		v3 := int32(v2.frame)
		v4 := v2.next
		if uint32(v10-v3) <= 0x1E {
			if uint32(v2.net_code) == ldU32(p2, 128) {
				v5 := ldI32(p1, 0) + ldI32(p2, 12) - ldI32(p1, 16)
				v6 := ldI32(p2, 16) + ldI32(p1, 4) + 2*(v3-v10) - int32(ldI16(p2, 104)) -
					int32(int64(ldF32(p2, 100))) - ldI32(p1, 20)
				d := int32(v2.delta)
				if d < 0 {
					d = -d
				}
				C.c293_swprintf_int(&v13[0], C.int(d))
				var v12 C.int
				font := u32Ptr(uint32(C.dword_5d4594_1301780))
				C.nox_xxx_drawGetStringSize_43F840(font, &v13[0], &v12, nil, 0)
				v7 := int32(v12)/-2 + v5
				C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_black_2650656))
				C.nox_xxx_drawString_43F6E0(font, &v13[0], C.int(v7-1), C.int(v6-1))
				C.nox_xxx_drawString_43F6E0(font, &v13[0], C.int(v7-1), C.int(v6+1))
				C.nox_xxx_drawString_43F6E0(font, &v13[0], C.int(v7+1), C.int(v6-1))
				C.nox_xxx_drawString_43F6E0(font, &v13[0], C.int(v7+1), C.int(v6+1))
				if v2.delta <= 0 {
					C.nox_xxx_drawSetTextColor_434390(v9)
				} else {
					C.nox_xxx_drawSetTextColor_434390(C.int(C.dword_8531A0_2572))
				}
				C.nox_xxx_drawString_43F6E0(font, &v13[0], C.int(v7), C.int(v6))
			}
		} else {
			C.sub_49A880(v2)
		}
		v2 = v4
	}
}

//export sub_49B420
func sub_49B420(a1, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 == 16391 {
		v3 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		if v3 == 10701 {
			C.nox_client_quit_4460C0()
			C.sub_49B6B0()
		} else if v3 == 10702 {
			pkt, freePkt := alloc.Make([]uint16{}, 1)
			defer freePkt()
			pkt[0] = 1008
			C.nox_xxx_netClientSend2_4E53C0(31, unsafe.Pointer(&pkt[0]), 2, 0, 1)
			C.sub_49B6B0()
			return 0
		}
	}
	return 0
}

//export nox_xxx_consoleEsc_49B7A0
func nox_xxx_consoleEsc_49B7A0() {
	v0 := 0
	if C.nox_xxx_guiCursor_477600() == 0 && C.nox_video_inFadeTransition_44E0D0() == 0 {
		if C.sub_460660() != 0 {
			v0 = 1
		}
		if C.sub_46A6A0() == 0 && v0 != 1 {
			if C.sub_45D9B0() == 1 {
				C.sub_45D870()
			} else {
				if C.sub_4BFE40() != 0 {
					v0 = 1
				}
				if C.nox_xxx_quickBarClose_4606B0() != 0 {
					v0 = 1
				}
				if C.sub_462740() != 0 {
					v0 = 1
				}
				if C.sub_44A4E0() == 0 && v0 != 1 {
					st := C.sub_479590()
					if st == 2 || st == 3 || st == 4 {
						C.sub_4795A0(1)
					} else if C.sub_478040() == 0 && C.sub_479950() == 0 {
						if C.sub_467C10() != 0 {
							v0 = 1
						}
						if C.nox_xxx_bookHideMB_45ACA0(0) != 0 {
							v0 = 1
						}
						if C.nox_gui_console_Hide_4512B0() != 0 {
							v0 = 1
						}
						if C.sub_446780() != 0 {
							v0 = 1
						}
						if C.nox_xxx_guiServerOptionsTryHide_4574D0() != 0 {
							v0 = 1
						}
						if C.sub_48CAD0() != 0 {
							v0 = 1
						}
						if C.sub_4AD9B0(1) != 0 {
							v0 = 1
						}
						if C.sub_4C35B0(1) != 0 {
							v0 = 1
						}
						if C.sub_46D6F0() == 0 && v0 != 1 {
							if C.nox_xxx_game_4DCCB0() != 0 {
								C.sub_445C40()
							} else {
								C.nox_xxx_clientPlaySoundSpecial_452D80(231, 100)
							}
						}
					}
				}
			}
		}
	}
}

//export sub_49BBC0
func sub_49BBC0() {
	spell := memmap.Uint8(0x5D4594, 1303504)
	if spell != 0 {
		v1 := byte(C.nox_xxx_spellPhonemes_424A20(C.int(spell), C.int(memmap.Uint8(0x5D4594, 1303512))))
		if int32(C.gameFrame()) >= memmap.Int32(0x5D4594, 1303516) {
			v0 := C.nox_xxx_spellGetPhoneme_4FE1C0(C.int(C.nox_player_netCode_85319C), C.char(v1))
			C.nox_xxx_clientPlaySoundSpecial_452D80(v0, 100)
			C.nox_client_setPhonemeFrame_476E00(C.int(memmap.Uint32(0x587000, uintptr(163576+4*int(v1)))))
			*memmap.PtrUint32(0x5D4594, 1303516) = uint32(C.gameFrame()) + 3
			C.dword_5d4594_1303508 = C.uint32_t(uintptr(C.nox_xxx_updateSpellRelated_424830(u32Ptr(uint32(C.dword_5d4594_1303508)), C.int(v1))))
			*memmap.PtrUint8(0x5D4594, 1303512)++
		}
		if ldU32(u32Ptr(uint32(C.dword_5d4594_1303508)), 0) == uint32(memmap.Uint8(0x5D4594, 1303504)) {
			C.sub_49BBB0()
		}
	}
}

//export nox_xxx_clientAddRayEffect_49C160
func nox_xxx_clientAddRayEffect_49C160(a1 C.int) *C.uint32_t {
	p1 := intPtr(a1)
	result := u32Ptr(memmap.Uint32(0x5D4594, 1304312))
	if memmap.Int32(0x5D4594, 1304312) < 96 {
		if memmap.Uint32(0x5D4594, 1304352) == 0 {
			names := []struct {
				off  uintptr
				name string
			}{
				{1304352, "DynamicLightning"},
				{1304356, "DynamicChainLightning"},
				{1304360, "DynamicEnergyBolt"},
				{1304364, "OrbRay"},
				{1304368, "PlasmaRay"},
				{1304372, "DrainManaRay"},
				{1304376, "HealRay"},
				{1304380, "CharmRay"},
				{1304384, "DrainManaOrb"},
				{1304388, "HealOrb"},
				{1304392, "CharmOrb"},
				{1304396, "HarpoonRope"},
			}
			for _, n := range names {
				cs := C.CString(n.name)
				*memmap.PtrUint32(0x5D4594, n.off) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0(cs))
				C.free(unsafe.Pointer(cs))
			}
		}
		nc1 := ldU16(p1, 3)
		nc2 := ldU16(p1, 5)
		v3 := C.nox_xxx_netClearHighBit_578B30(C.short(nc1))
		v5 := C.nox_xxx_netClearHighBit_578B30(C.short(nc2))
		var v7, r2 unsafe.Pointer
		if C.nox_xxx_netTestHighBit_578B70(C.uint(nc1)) != 0 {
			v7 = unsafe.Pointer(C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v3)))
		} else {
			v7 = unsafe.Pointer(C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v3)))
		}
		if C.nox_xxx_netTestHighBit_578B70(C.uint(nc2)) != 0 {
			r2 = unsafe.Pointer(C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v5)))
		} else {
			r2 = unsafe.Pointer(C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v5)))
		}
		result = r2
		if v7 != nil && r2 != nil {
			v8 := ldI32(v7, 12)
			v9 := ldI32(v7, 16)
			v10 := ldI32(r2, 16) - v9
			v11 := v8 + (ldI32(r2, 12)-v8)/2
			midY := v9 + v10/2
			result = u32Ptr(uint32(midY))
			var v12 uint32
			switch ldU8(p1, 1) {
			case 1:
				v12 = memmap.Uint32(0x5D4594, 1304368)
			case 2:
				v12 = memmap.Uint32(0x5D4594, 1304380)
			case 3:
				v12 = memmap.Uint32(0x5D4594, 1304356)
			case 4:
				v12 = memmap.Uint32(0x5D4594, 1304360)
			case 5:
				v12 = memmap.Uint32(0x5D4594, 1304372)
			case 6:
				v12 = memmap.Uint32(0x5D4594, 1304376)
			case 7:
				v12 = memmap.Uint32(0x5D4594, 1304396)
			case 0x8C:
				v12 = memmap.Uint32(0x5D4594, 1304352)
			default:
				return (*C.uint32_t)(result)
			}
			result = unsafe.Pointer(C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(v12), C.int(v11), C.int(midY)))
			if result == nil {
				return nil
			}
			stU8(result, 432, 1)
			stU32(result, 437, uint32(nc1))
			stU32(result, 441, uint32(nc2))
			stU32(result, 433, uint32(ldU8(p1, 2)))
			for v13 := uintptr(0); 1303924+4*v13 < 1304308; v13++ {
				if memmap.Uint32(0x5D4594, 1303924+4*v13) == 0 {
					*memmap.PtrUint32(0x5D4594, 1303924+4*v13) = uint32(uintptr(result))
					break
				}
			}
		}
	}
	return (*C.uint32_t)(result)
}

//export nox_xxx_wnd_49C760
func nox_xxx_wnd_49C760(a1, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 == 16391 {
		v3 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		if v3 == 4103 {
			C.sub_49C7A0()
		}
	}
	return 1
}

//export sub_49CA60
func sub_49CA60(a1, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 == 16391 {
		v3 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		if v3 == 10353 {
			w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1305684)))
			C.nox_xxx_wnd_46C6E0(w)
			C.nox_xxx_wndClearCaptureMain_46ADE0(w)
			if C.nox_common_gameFlags_check_40A5C0(128) && C.nox_server_sanctuaryHelp_54276 != 0 {
				C.nox_xxx_cliShowHelpGui_49C560()
			} else {
				C.sub_459D80(0)
			}
			v4 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10352)
			v5 := C.nox_window_call_field_94_fnc(v4, 16404, 0, 0, nil, 0)
			C.nox_server_connectionType_3596 = C.uint32_t(v5 + 1)
			v6 := C.sub_40A710(C.int(v5 + 1))
			C.nox_xxx_rateUpdate_40A6D0(v6)
			C.nox_xxx_windowDestroyMB_46C4E0(w)
			C.dword_5d4594_1305684 = 0
			C.nox_xxx_windowFocus_46B500(nil)
		}
	}
	return 1
}

//export sub_49CD30
func sub_49CD30(xLeft, yTop, a3, a4, a5, a6 C.int) {
	if a3 != 0 && a4 != 0 {
		draw := C.nox_draw_curDrawData_3799572.flag_0 == 0
		if !draw {
			var rc C.nox_rect
			C.noxSetRect(&rc, xLeft, yTop, xLeft+a3, yTop+a4)
			draw = C.nox_xxx_utilRect_49F930((*C.int4)(unsafe.Pointer(&rc)), (*C.int4)(unsafe.Pointer(&rc)), (*C.int4)(unsafe.Pointer(&C.nox_draw_curDrawData_3799572.clip))) != nil
		}
		if draw {
			C.nox_draw_set54RGB32_434040(a5)
			C.sub_434080(a6)
			C.nox_client_drawAddPoint_49F500(xLeft, yTop)
			C.nox_client_drawAddPoint_49F500(xLeft+a3-1, yTop)
			C.sub_49E4F0(64)
			C.nox_client_drawAddPoint_49F500(xLeft+a3, yTop)
			C.nox_client_drawAddPoint_49F500(xLeft+a3, yTop+a4-1)
			C.sub_49E4F0(64)
			C.nox_client_drawAddPoint_49F500(xLeft+a3, yTop+a4)
			C.nox_client_drawAddPoint_49F500(xLeft, yTop+a4)
			C.sub_49E4F0(64)
			C.nox_client_drawAddPoint_49F500(xLeft, yTop+a4-1)
			C.nox_client_drawAddPoint_49F500(xLeft, yTop+1)
			C.sub_49E4F0(64)
		}
	}
}

//export sub_49FDB0
func sub_49FDB0(a1 C.int) {
	if C.dword_5d4594_1305788 == 0 {
		v8, free8 := alloc.Make([]byte{}, 140)
		defer free8()
		p8 := unsafe.Pointer(&v8[0])
		for off := uintptr(165744); off < 166016; off += 16 {
			v1 := memmap.PtrOff(0x587000, off)
			cnt := int(ldI8(v1, 0))
			for j := 0; j < cnt; j++ {
				v3 := uintptr(8 * int(ldI8(v1, j+1)))
				C.sub_420DA0(C.float(memmap.Float32(0x587000, 165104+v3)), C.float(memmap.Float32(0x587000, 165108+v3)))
			}
			C.strcpy((*C.char)(unsafe.Add(p8, 4)), (*C.char)(ldPtr(v1, 12)))
			C.sub_4211D0(C.int(uintptr(p8)))
			C.sub_4214D0()
		}
		C.dword_5d4594_1305788 = 1
	}
}

//export nox_wol_servers_addResult_4A0030
func nox_wol_servers_addResult_4A0030(srv *C.nox_gui_server_ent_t) C.int {
	sz := C.sizeof_nox_gui_server_ent_t
	rec := C.calloc(1, C.size_t(sz))
	C.memcpy(rec, unsafe.Pointer(srv), C.size_t(sz))
	recEnt := (*C.nox_gui_server_ent_t)(rec)
	recItem := (*C.nox_list_item_t)(rec)
	listPtr := &C.nox_gui_wol_servers_list
	v2 := C.int(0)
	switch C.nox_wol_servers_sorting_166704 {
	case 0: // by name (asc)
		if unsafe.Pointer(listPtr.field_1) == unsafe.Pointer(listPtr) {
			return C.sub_425790((*C.int)(unsafe.Pointer(listPtr)), (*C.uint32_t)(rec))
		}
		v3 := C.nox_common_list_getFirstSafe_425890(listPtr)
		if v3 == nil {
			C.nox_common_list_append_4258E0(listPtr, recItem)
			return 0
		}
		for v3 != nil {
			if C.nox_strcmpi((*C.char)(unsafe.Add(rec, 120)), (*C.char)(unsafe.Add(unsafe.Pointer(v3), 120))) <= 0 {
				C.nox_common_list_append_4258E0(v3, recItem)
				return v2
			}
			v2++
			v3 = C.nox_common_list_getNextSafe_4258A0(v3)
		}
		C.nox_common_list_append_4258E0(listPtr, recItem)
		return v2
	case 1: // by name (desc)
		if unsafe.Pointer(listPtr.field_1) == unsafe.Pointer(listPtr) {
			return C.sub_425790((*C.int)(unsafe.Pointer(listPtr)), (*C.uint32_t)(rec))
		}
		v3 := C.nox_common_list_getFirstSafe_425890(listPtr)
		if v3 == nil {
			C.nox_common_list_append_4258E0(listPtr, recItem)
			return 0
		}
		for C.nox_strcmpi((*C.char)(unsafe.Add(rec, 120)), (*C.char)(unsafe.Add(unsafe.Pointer(v3), 120))) < 0 {
			v2++
			v3 = C.nox_common_list_getNextSafe_4258A0(v3)
			if v3 == nil {
				C.nox_common_list_append_4258E0(listPtr, recItem)
				return v2
			}
		}
		C.nox_common_list_append_4258E0(v3, recItem)
		return v2
	case 2: // by players (asc)
		recEnt.sort_key = C.int(recEnt.players)
		return C.sub_425790((*C.int)(unsafe.Pointer(listPtr)), (*C.uint32_t)(rec))
	case 3: // by players (desc)
		recEnt.sort_key = C.int(32 - recEnt.players)
		return C.sub_425790((*C.int)(unsafe.Pointer(listPtr)), (*C.uint32_t)(rec))
	case 4: // by mode (asc)
		if unsafe.Pointer(listPtr.field_1) == unsafe.Pointer(listPtr) {
			return C.sub_425790((*C.int)(unsafe.Pointer(listPtr)), (*C.uint32_t)(rec))
		}
		v6 := C.nox_gui_wol_gameModeString_43BCB0(C.short(ldU16(rec, 163)))
		v3 := C.nox_common_list_getFirstSafe_425890(listPtr)
		if v3 == nil {
			C.nox_common_list_append_4258E0(listPtr, recItem)
			return 0
		}
		for {
			v7 := C.nox_gui_wol_gameModeString_43BCB0(C.short(ldU16(unsafe.Pointer(v3), 163)))
			if C.nox_wcscmp(v6, v7) <= 0 {
				C.nox_common_list_append_4258E0(v3, recItem)
				return v2
			}
			v2++
			v3 = C.nox_common_list_getNextSafe_4258A0(v3)
			if v3 == nil {
				C.nox_common_list_append_4258E0(listPtr, recItem)
				return v2
			}
		}
	case 5: // by mode (desc)
		if unsafe.Pointer(listPtr.field_1) == unsafe.Pointer(listPtr) {
			return C.sub_425790((*C.int)(unsafe.Pointer(listPtr)), (*C.uint32_t)(rec))
		}
		v8 := C.nox_gui_wol_gameModeString_43BCB0(C.short(ldU16(rec, 163)))
		v3 := C.nox_common_list_getFirstSafe_425890(listPtr)
		if v3 == nil {
			C.nox_common_list_append_4258E0(listPtr, recItem)
			return 0
		}
		for {
			v9 := C.nox_gui_wol_gameModeString_43BCB0(C.short(ldU16(unsafe.Pointer(v3), 163)))
			if C.nox_wcscmp(v8, v9) >= 0 {
				break
			}
			v2++
			v3 = C.nox_common_list_getNextSafe_4258A0(v3)
			if v3 == nil {
				C.nox_common_list_append_4258E0(listPtr, recItem)
				return v2
			}
		}
		C.nox_common_list_append_4258E0(v3, recItem)
		return v2
	case 6: // by ping (asc)
		recEnt.sort_key = C.int(recEnt.ping)
		return C.sub_425790((*C.int)(unsafe.Pointer(listPtr)), (*C.uint32_t)(rec))
	case 7: // by ping (desc)
		recEnt.sort_key = C.int(1000 - recEnt.ping)
		return C.sub_425790((*C.int)(unsafe.Pointer(listPtr)), (*C.uint32_t)(rec))
	case 8: // by status (asc)
		recEnt.sort_key = C.int(recEnt.status & 0x30)
		return C.sub_425790((*C.int)(unsafe.Pointer(listPtr)), (*C.uint32_t)(rec))
	case 9: // by status (desc)
		recEnt.sort_key = C.int(48 - (recEnt.status & 0x30))
		return C.sub_425790((*C.int)(unsafe.Pointer(listPtr)), (*C.uint32_t)(rec))
	default:
		return 0
	}
}

//export sub_4A0360
func sub_4A0360() *C.int {
	result := C.nox_common_list_getFirstSafe_425890(&C.nox_gui_wol_servers_list)
	for result != nil {
		C.nox_gui_wol_newServerLine_43B7C0((*C.nox_gui_server_ent_t)(unsafe.Pointer(result)))
		result = C.nox_common_list_getNextSafe_4258A0(result)
	}
	return (*C.int)(unsafe.Pointer(result))
}

//export sub_4A0390
func sub_4A0390() *C.int {
	v4, free4 := alloc.New(C.nox_list_item_t{})
	defer free4()
	C.nox_common_list_clear_425760(v4)
	v0 := C.nox_gui_wol_servers_list.field_1
	v4.field_0 = C.nox_gui_wol_servers_list.field_0
	v4.field_1 = v0
	if C.nox_gui_wol_servers_list.field_0 != nil {
		C.nox_gui_wol_servers_list.field_0.field_1 = v4
		v0 = v4.field_1
	}
	if v0 != nil {
		v0.field_0 = v4
	}
	C.nox_common_list_clear_425760(&C.nox_gui_wol_servers_list)
	v1 := C.nox_common_list_getFirstSafe_425890(v4)
	for v1 != nil {
		v2 := C.nox_common_list_getNextSafe_4258A0(v1)
		nox_wol_servers_addResult_4A0030((*C.nox_gui_server_ent_t)(unsafe.Pointer(v1)))
		v1 = v2
	}
	return sub_4A0360()
}
