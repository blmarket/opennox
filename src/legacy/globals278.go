package legacy

/*
#include <stdlib.h>
#include "GAME1.h"
#include "GAME2.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "client__draw__animdraw.h"
#include "client__draw__doordraw.h"
#include "client__draw__fx.h"
#include "client__draw__parse__parse.h"
#include "client__shell__selcolor.h"

extern uint32_t dword_5d4594_1304328;
extern nox_window* dword_5d4594_1522620;
extern nox_window* dword_5d4594_1522624;
extern nox_window* dword_5d4594_1522628;
extern uint32_t dword_5d4594_1522632;
extern uint32_t dword_5d4594_1522612;
extern uint32_t dword_5d4594_1522604;
extern uint32_t dword_5d4594_1045596;
extern uint32_t dword_5d4594_1045556;
extern uint32_t dword_5d4594_1045520;
extern uint32_t dword_5d4594_1045552;
extern uint32_t dword_5d4594_1045584;
extern uint32_t dword_5d4594_1045588;
extern uint32_t dword_5d4594_1045532;
extern uint32_t dword_5d4594_1045528;
extern uint32_t dword_5d4594_1045516;
extern uint32_t nox_server_sendMotd_108752;
extern uint32_t nox_server_connectionType_3596;
extern uint32_t dword_5d4594_1309812;
extern uint32_t dword_5d4594_1307724;
extern nox_gui_animation* nox_wnd_xxx_1307732;
extern uint32_t dword_5d4594_1307736;
extern uint32_t dword_8531A0_2576;
extern uint32_t nox_color_white_2523948;
extern int nox_win_width;
extern int nox_win_height;

static int nox_go_window_call_94_278(int w, int a1, int a2, int a3) {
	return nox_window_call_field_94(w, a1, a2, a3);
}
static void nox_go_wndSetDrawFn_278(void* w, void* fn) {
	nox_xxx_wndSetDrawFn_46B340((int)w, (int (*)(uint32_t*, int))fn);
}
static void* nox_go_ptr_door_draw_278() { return (void*)&nox_thing_door_draw; }
static void* nox_go_ptr_anim_state_draw_278() { return (void*)&nox_thing_animate_state_draw; }
static void* nox_go_ptr_gen_proc_278() { return (void*)&nox_xxx_windowServerOptionsGeneralProc_4AD5D0; }
static void* nox_go_ptr_sub_4AD570_278() { return (void*)&sub_4AD570; }
static void* nox_go_ptr_selcolor_278() { return (void*)&nox_game_showSelColor_4A5D00; }
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_thing_door_draw
func nox_thing_door_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	imgs := (*C.nox_thing_static_random_draw_t)(dr.field_76).images
	idx := uintptr(uint8(dr.field_74_4))
	img := unsafe.Slice((*unsafe.Pointer)(unsafe.Pointer(imgs)), int(idx)+1)[idx]
	C.nox_xxx_drawObject_4C4770_draw((*C.nox_draw_viewport_t)(unsafe.Pointer(a1)), dr, img)
	if !noxflags.HasGame(noxflags.GameFlag(4096)) || dr.field_108_1 != 1 {
		return 1
	}
	if dr.field_109 == 0 {
		dr.field_110 = C.uint32_t(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("DoorLockSilverSW")))))
		dr.field_109 = C.uint32_t(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("DoorLockSilverSE")))))
		dr.field_111 = C.uint32_t(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("DoorLockGoldSW")))))
		dr.field_112 = C.uint32_t(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("DoorLockGoldSE")))))
	}
	a3, freeA3 := alloc.New(C.int2{})
	defer freeA3()
	sub_4739E0(a1, (*C.int2)(unsafe.Pointer(&dr.pos)), a3)
	a3.field_0 -= 64
	a3.field_4 -= 79
	v2 := unsafe.Pointer(sub_469920((*C.nox_point)(unsafe.Pointer(&dr.pos))))
	sub_4345F0(1)
	nox_draw_setColorMultAndIntensityRGB_433CD0(C.uchar(*(*uint8)(v2)), C.uchar((*[9]uint8)(v2)[4]), C.uchar((*[9]uint8)(v2)[8]))
	v6 := int8(dr.field_74_4)
	switch v6 {
	case 0:
		a3.field_0 -= 15
		a3.field_4 -= 20
		if dr.field_108_2 == 1 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(C.int(dr.field_110))), int(a3.field_0), int(a3.field_4))
		} else {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(C.int(dr.field_111))), int(a3.field_0), int(a3.field_4))
		}
	case 8:
		a3.field_0 += 15
		a3.field_4 -= 20
		if dr.field_108_2 == 1 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(C.int(dr.field_109))), int(a3.field_0), int(a3.field_4))
		} else {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(C.int(dr.field_112))), int(a3.field_0), int(a3.field_4))
		}
	case 16:
		a3.field_0 += 8
		a3.field_4 += 2
		if dr.field_108_2 == 1 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(C.int(dr.field_110))), int(a3.field_0), int(a3.field_4))
		} else {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(C.int(dr.field_111))), int(a3.field_0), int(a3.field_4))
		}
	default:
		a3.field_0 -= 8
		a3.field_4 += 2
		if dr.field_108_2 == 1 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(C.int(dr.field_109))), int(a3.field_0), int(a3.field_4))
		} else {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(C.int(dr.field_112))), int(a3.field_0), int(a3.field_4))
		}
	}
	return 1
}

//export nox_things_door_draw_parse
func nox_things_door_draw_parse(obj *C.nox_thing, f *C.nox_memfile, attrValue *C.char) C.bool {
	obj.draw_func = (*[0]byte)(C.nox_go_ptr_door_draw_278())
	v3 := C.nox_xxx_spriteLoadStaticRandomData_44C000(attrValue, f)
	obj.field_5c = v3
	return C.bool(v3 != nil)
}

//export nox_thing_monster_gen_draw
func nox_thing_monster_gen_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	d := asDrawable(dr)
	countdown := (*uint32)(unsafe.Pointer(&d.Union))
	v3 := uint32(dr.flags70)
	anim := (*generatorAnimation)(unsafe.Pointer(dr.field_76))
	var v5 int
	if v3&0x100 != 0 {
		v5 = 1
	} else if v3&0x200 != 0 {
		v5 = 2
	} else if v3&0xC00 != 0 {
		v5 = 3
	} else {
		v5 = 0
	}
	v6 := int32(anim.Count[v5])
	v21 := uint32(anim.Delay[v5])
	if v6 == 0 {
		return 0
	}
	var v7 int32
	switch anim.Kind[v5] {
	case 0:
		v7 = 0
	case 2:
		v7 = int32((gameFrame() + d.NetCode32) / (v21 + 1))
		if v7 >= v6 {
			v7 %= v6
		}
	case 4:
		v7 = int32(nox_common_randomIntMinMax_415FF0(0, int(v6), internCStr("C:\\NoxPost\\src\\client\\Draw\\MGenDraw.c"), 86))
	case 5:
		v7 = int32(d.AnimFrameSlave)
	default:
		return 0
	}
	if d.Flags70Val&0x800 != 0 {
		d.ObjFlags &^= 0x20000000
		v7 = v6 - 1
		d.ObjClass &^= 0x80000

	}
	v10 := *countdown
	if v10 != 0 {
		v7 = int32(((v21+1)*uint32(v6) - v10) / (v21 + 1))
		if v7 >= v6 {
			v7 = v6 - 1
		}
		if v7 < 0 {
			v7 = 0
		}
		v11 := v10 - 1
		*countdown = v11
		if v11 == 0 {
			v12 := d.Flags70Val
			b1 := (uint8(v12>>8) & 0xFB) | 8
			d.Flags70Val = (v12 &^ 0xFF00) | (uint32(b1) << 8)
		}
	}
	img1 := anim.image(v5, v7)
	C.nox_xxx_drawObject_4C4770_draw((*C.nox_draw_viewport_t)(unsafe.Pointer(a1)), dr, img1)
	if d.Flags70Val&0xC00 == 0 && anim.Count[4] != 0 {
		v14 := int32(anim.Count[4])
		v15 := int32((gameFrame() + d.NetCode32) / (uint32(anim.Delay[4]) + 1))
		if v15 >= v14 {
			v15 %= v14
		}

		img2 := anim.image(4, v15)
		C.nox_xxx_drawObject_4C4770_draw((*C.nox_draw_viewport_t)(unsafe.Pointer(a1)), dr, img2)
	}
	if d.Flags70Val&0x800 != 0 {
		d.ObjFlags |= 1
	}
	return 1
}

//export nox_thing_bubble_draw
func nox_thing_bubble_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	p1 := unsafe.Pointer(a1)
	p2 := unsafe.Pointer(dr)
	if drawableEffectBytes(p2)[9] == 3 {
		if drawableEffectBytes(p2)[8] == 0 {
			nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
			return 0
		}
	} else {
		v2 := AsDrawableP(p2).Deadline
		if v2 != 0 && v2 <= gameFrame() {
			drawableEffectBytes(p2)[9] = 3
			drawableEffectBytes(p2)[10] = 4
			drawableEffectBytes(p2)[11] = 4
			nox_xxx_spriteTransparentDecay_49B950((*nox_drawable)(p2), int(gameFPS()))
		}
		if drawableEffectBytes(p2)[9] == 3 && drawableEffectBytes(p2)[8] == 0 {
			nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
			return 0
		}
	}
	xLeft, freeX := alloc.New(C.int2{})
	defer freeX()
	xLeft.field_0 = C.int(int32(uint32(asViewportP(p1).Screen.Min.X)) + int32(uint32(AsDrawableP(p2).PosVec.X)) - int32(uint32(asViewportP(p1).World.Min.X)))
	v5 := int32(drawableEffectBytes(p2)[8])
	xLeft.field_4 = C.int(int32(uint32(AsDrawableP(p2).PosVec.Y)) + int32(uint32(asViewportP(p1).Screen.Min.Y)) - int32(uint32(asViewportP(p1).World.Min.Y)) - int32(int16(AsDrawableP(p2).ZVal)))
	C.sub_4B6720(xLeft, C.int(AsDrawableP(p2).UnionEffect().Field_108), C.int(v5), C.char(v5+3))
	nox_client_drawSetColor_434460(int(AsDrawableP(p2).UnionEffect().Field_109))
	nox_xxx_drawPointMB_499B70(int(xLeft.field_0), int(xLeft.field_4), int(drawableEffectBytes(p2)[8]>>1))
	if uint8(gameFrame())&3 != 0 {
		AsDrawableP(p2).ZVal = uint16(int16(AsDrawableP(p2).ZVal) + int16(int8(drawableEffectBytes(p2)[14])))
	}
	v6 := drawableEffectBytes(p2)[10]
	if v6 != 0 {
		v7 := v6 - 1
		drawableEffectBytes(p2)[10] = v7
		if v7 == 0 {
			v8 := drawableEffectBytes(p2)[9]
			if v8 == 1 {
				v9 := drawableEffectBytes(p2)[8] + 1
				drawableEffectBytes(p2)[8] = v9
				if v9 >= 5 {
					drawableEffectBytes(p2)[9] = 2
				}
			} else if v8 == 2 {
				v15 := drawableEffectBytes(p2)[8] - 1
				drawableEffectBytes(p2)[8] = v15
				if v15 == 0 {
					drawableEffectBytes(p2)[9] = 1
				}
			} else {
				v16 := drawableEffectBytes(p2)[8] - 1
				drawableEffectBytes(p2)[8] = v16
				if v16 == 0 {
					nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
					return 0
				}
			}
			drawableEffectBytes(p2)[10] = drawableEffectBytes(p2)[11]
		}
	}
	v10 := drawableEffectBytes(p2)[13]
	if v10 != 0 {
		v11 := v10 - 1
		drawableEffectBytes(p2)[13] = v11
		if v11 == 0 {
			drawableEffectBytes(p2)[14] = uint8(-int8(drawableEffectBytes(p2)[14]))
			drawableEffectBytes(p2)[13] = drawableEffectBytes(p2)[12]
		}
	}
	if int16(AsDrawableP(p2).ZVal) >= 0 {
		return 1
	}
	nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
	return 0
}

//export nox_xxx_clientDrawAll_436100_draw_A
func nox_xxx_clientDrawAll_436100_draw_A() {
	if sub_436550() == 0 {
		noxflags.UnsetEngine(noxflags.EngineFlag9)
	} else {
		noxflags.SetEngine(noxflags.EngineFlag9)
	}
	if *memmap.PtrUint32(0x5D4594, 814540) == 0 {
		*memmap.PtrUint32(0x5D4594, 814540) = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("MenuSystemBG")))))
	}
	if noxflags.HasEngine(noxflags.EngineFlag9) {
		v10 := nox_xxx_guiFontPtrByName_43F360(internCStr("large"))
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(C.int(*memmap.PtrInt32(0x5D4594, 814540)))), 0, 0)
		v11 := nox_strman_loadString_40F1D0(internCStr("InProgress"), nil, internCStr("C:\\NoxPost\\src\\client\\System\\client.c"), 1550)
		szBuf, freeSz := alloc.New(C.int(0))
		defer freeSz()
		v22 := szBuf
		*v22 = 0
		nox_xxx_drawGetStringSize_43F840(v10, v11, v22, nil, 0)
		nox_xxx_drawSetTextColor_434390(int(C.nox_color_white_2523948))
		v21 := int(C.nox_win_height) / 2
		v20 := (int(C.nox_win_width) - int(*v22)) / 2
		v12 := nox_strman_loadString_40F1D0(internCStr("InProgress"), nil, internCStr("C:\\NoxPost\\src\\client\\System\\client.c"), 1553)
		nox_xxx_drawString_43F6E0(v10, v12, v20, v21)
	}
}

//export nox_xxx_clientDrawAll_436100_draw_B
func nox_xxx_clientDrawAll_436100_draw_B() {
	v25Buf, freeV25 := alloc.New([128]C.wchar2_t{})
	defer freeV25()
	v25 := &v25Buf[0]
	C.nox_wcscpy(v25, (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 811376)))
	v14 := (int(C.nox_win_width) - 310) / 2
	v16 := (int(C.nox_win_height) - 200) / 2
	idx := uintptr(*memmap.PtrUint32(0x5D4594, 811060))
	v15 := memmap.PtrUint32(0x5D4594, 811888+4*idx)
	if *v15 == 0 {
		name := (*C.char)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, 85712+4*idx)))
		*v15 = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(name))))
	}
	nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(C.int(*v15))), v14, v16)
	szBuf, freeSz := alloc.New(C.int2{})
	defer freeSz()
	v22 := &szBuf.field_0
	v23 := &szBuf.field_4
	*v22 = 0
	*v23 = 0
	nox_xxx_drawGetStringSize_43F840(nil, v25, v22, v23, 220)
	v17 := v14 + 45
	v18 := v16 + (49-int(*v23))/2 + 143
	nox_client_drawSetColor_434460(int(C.nox_color_white_2523948))
	delim := internWStr("\n\r")
	for tok := C.nox_wcstok(v25, delim); tok != nil; tok = C.nox_wcstok(nil, delim) {
		nox_xxx_drawSetTextColor_434390(int(C.nox_color_white_2523948))
		nox_xxx_drawGetStringSize_43F840(nil, tok, v22, nil, 0)
		nox_xxx_drawStringWrap_43FAF0(nil, tok, v17+(220-int(*v22))/2, v18, 220, 0)
		v18 += nox_xxx_guiFontHeightMB_43F320(nil)
	}
}

//export sub_436F50
func sub_436F50() C.int {
	v0 := nox_xxx_guiFontHeightMB_43F320(nil)
	rdr := nox_draw_getViewport_437250()
	v2 := int(rdr.x1) + 10
	v3 := int(rdr.y1) + 90
	nox_xxx_drawSetTextColor_434390(int(C.nox_color_white_2523948))
	v4 := nox_server_currentMapGetFilename_409B30()
	buf := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 811120))
	nox_go_swprintf_278_S(buf, v4)
	nox_xxx_drawString_43F6E0(nil, buf, v2, v3)
	drAddr := *memmap.PtrUint32(0x852978, 8)
	result := C.int(drAddr)
	v6 := v0 + v3
	if drAddr != 0 && C.dword_8531A0_2576 != 0 {
		drPtr := intPtr(C.int(drAddr))
		nox_go_swprintf_278_xy(buf, C.int(uint32(AsDrawableP(drPtr).PosVec.X)), C.int(uint32(AsDrawableP(drPtr).PosVec.Y)))
		nox_xxx_drawString_43F6E0(nil, buf, v2, v6)
		pInfo := intPtr(C.int(C.dword_8531A0_2576))
		clsKey := (*C.char)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, 29456+4*uintptr(uint8(AsPlayerP(pInfo).PlayerClass())))))
		v9 := nox_strman_loadString_40F1D0(clsKey, nil, internCStr("C:\\NoxPost\\src\\client\\System\\client.c"), 1357)
		v8 := C.int(int8(AsPlayerP(pInfo).Level))
		v7 := nox_strman_loadString_40F1D0(internCStr("PlayerInfo"), nil, internCStr("C:\\NoxPost\\src\\client\\System\\client.c"), 1355)
		nox_go_swprintf_278_iv(buf, v7, v8, unsafe.Pointer(v9))
		result = C.int(nox_xxx_drawString_43F6E0(nil, buf, v2, v0+v6))
	}
	return result
}

//export sub_4CBD30
func sub_4CBD30() *C.char {
	v12Buf, freeV12 := alloc.New([256]C.char{})
	defer freeV12()
	v12 := &v12Buf[0]

	v0 := (*[9]unsafe.Pointer)(unsafe.Pointer(C.dword_5d4594_1522620))[8]
	sub_42CD90()
	cnt := int(int16((*[23]uint16)(v0)[22]))
	w20 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1522620)))
	w24 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1522624)))
	w28 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1522628)))
	for i := 0; i < cnt; i++ {
		v2 := (*C.wchar2_t)(intPtr(C.nox_go_window_call_94_278(w20, 16406, C.int(i), 0)))
		v3 := nox_xxx_bindevent_bindNameByTitle_42EA40(v2)
		v4 := (*C.wchar2_t)(intPtr(C.nox_go_window_call_94_278(w24, 16406, C.int(i), 0)))
		v5 := nox_xxx_keybind_nameByTitle_42E960(v4)
		v6 := (*C.wchar2_t)(intPtr(C.nox_go_window_call_94_278(w28, 16406, C.int(i), 0)))
		v7 := nox_xxx_keybind_nameByTitle_42E960(v6)
		if v7 != nil {
			nox_go_sprintf_278_ss(v12, v7, v3)
			nox_client_parseConfigHotkeysLine_42CF50(v12)
		}
		if v5 != nil {
			nox_go_sprintf_278_ss(v12, v5, v3)
			nox_client_parseConfigHotkeysLine_42CF50(v12)
		}
	}
	v8 := nox_strman_loadString_40F1D0(internCStr("bindevent:ToggleQuitMenu"), nil, internCStr("C:\\NoxPost\\src\\Client\\shell\\InputCfg\\inputcfg.c"), 192)
	v9 := nox_xxx_bindevent_bindNameByTitle_42EA40(v8)
	v10 := nox_strman_loadString_40F1D0(internCStr("keybind:Esc"), nil, internCStr("C:\\NoxPost\\src\\Client\\shell\\InputCfg\\inputcfg.c"), 193)
	res := nox_xxx_keybind_nameByTitle_42E960(v10)
	if res != nil {
		nox_go_sprintf_278_ss(v12, res, v9)
		res = (*C.char)(intPtr(C.int(nox_client_parseConfigHotkeysLine_42CF50(v12))))
	}
	return res
}

//export sub_4CBF60
func sub_4CBF60(a1 C.int, a2 C.uint, a3 C.int, a4 C.int) C.int {
	w20 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1522620)))
	w24 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1522624)))
	w28 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1522628)))
	w1 := (*C.nox_window)(intPtr(a1))
	if a2 > 0x4007 {
		if a2 == 16393 {
			v7 := C.int((*[9]uint32)(intPtr(a1))[8])
			C.nox_xxx_wndListboxProcPre_4A30D0(w1, 0x4009, C.uint32_t(a3), a4)
			v8 := sub_4A4800(v7)
			C.nox_go_window_call_94_278(w20, 16412, v8, 0)
			C.nox_go_window_call_94_278(w24, 16412, v8, 0)
			C.nox_go_window_call_94_278(w28, 16412, v8, 0)
		} else if a2 == 16400 {
			v5 := (*[9]unsafe.Pointer)(intPtr(a3))[8]
			if int32((*[13]uint32)(v5)[12]) >= 0 {
				C.dword_5d4594_1522632 = C.uint32_t(a3)
				v9 := C.nox_go_window_call_94_278(w20, 16406, C.int((*[13]uint32)(v5)[12]), 0)
				v6 := nox_strman_loadString_40F1D0(internCStr("InputCfg.wnd:PressKey"), nil, internCStr("C:\\NoxPost\\src\\Client\\shell\\InputCfg\\inputcfg.c"), 424)
				nox_go_swprintf_278_presskey((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1522636)), v6, v9)
				w12 := (*nox_window)(intPtr(C.int(C.dword_5d4594_1522612)))
				nox_xxx_wndShowModalMB_46A8C0(w12)
				nox_xxx_windowFocus_46B500(w12)
				C.sub_46C690((*C.nox_window)(unsafe.Pointer(w12)))
				return C.nox_xxx_wndListboxProcPre_4A30D0(w1, 0x4010, C.uint32_t(a3), a4)
			}
		}
	} else {
		if a2 != 16391 {
			if a2 == 23 {
				return 1
			}
			if a2 != 0x4000 {
				return C.nox_xxx_wndListboxProcPre_4A30D0(w1, a2, C.uint32_t(a3), a4)
			}
		}
		w04 := (*nox_window)(intPtr(C.int(C.dword_5d4594_1522604)))
		c921 := nox_xxx_wndGetChildByID_46B0C0(w04, 921)
		c922 := nox_xxx_wndGetChildByID_46B0C0(w04, 922)
		if uintptr(intPtr(a3)) == uintptr(unsafe.Pointer(c921)) || uintptr(intPtr(a3)) == uintptr(unsafe.Pointer(c922)) {
			C.nox_go_window_call_94_278(w20, C.int(a2), a3, 0)
			C.nox_go_window_call_94_278(w24, C.int(a2), a3, 0)
			C.nox_go_window_call_94_278(w28, C.int(a2), a3, 0)
			return C.nox_xxx_wndListboxProcPre_4A30D0(w1, a2, C.uint32_t(a3), a4)
		}
	}
	return C.nox_xxx_wndListboxProcPre_4A30D0(w1, a2, C.uint32_t(a3), a4)
}

//export sub_4A22A0
func sub_4A22A0(a1 C.int, a2 *C.int) C.int {
	p1 := intPtr(a1)
	p2 := unsafe.Pointer(a2)
	nox_xxx_bookGet_430B40_get_mouse_prev_seq()
	posBuf, freePos := alloc.New(C.nox_point{})
	defer freePos()
	xLeft := (*C.uint)(unsafe.Pointer(&posBuf.x))
	yTop := (*C.uint)(unsafe.Pointer(&posBuf.y))
	nox_client_wndGetPosition_46AA60((*C.nox_window)(p1), xLeft, yTop)
	if int8((*[5]uint8)(p1)[4]) >= 0 {
		if (*[6]uint32)(p2)[5] != 0x80000000 {
			nox_client_drawSetColor_434460(int((*[6]uint32)(p2)[5]))
			nox_client_drawRectFilledOpaque_49CE30(int(int32(*xLeft)), int(int32(*yTop)), int((*[3]uint32)(p1)[2]), int((*[4]uint32)(p1)[3]))
		}
	} else {
		x := int(int32(*xLeft)) + int(int32((*[26]uint32)(p1)[24]))
		y := int(int32(*yTop)) + int(int32((*[26]uint32)(p1)[25]))
		if (*[37]uint8)(p1)[36]&2 != 0 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)((*[11]unsafe.Pointer)(p2)[10]), x, y)
		} else {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)((*[11]unsafe.Pointer)(p2)[6]), x, y)
		}
	}
	// Five menu entries precede a zero terminator at 169072.
	entries := memmap.PtrT[[5]menuAnimation](0x587000, 168832)
	for i := range entries {
		a := &entries[i]
		if a.Image == nil {
			break
		}
		a.tick(func(lo, hi, line int) uint32 {
			return uint32(nox_common_randomIntMinMax_415FF0(lo, hi, internCStr(`C:\NoxPost\src\Client\shell\mainmenu.c`), line))
		})
	}
	for _, a := range entries {
		if a.Name == nil {
			break
		}
		if a.Hidden == 0 && a.Blink == 0 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(a.Image), int(a.X), int(a.Y))
		}
	}
	return 1
}

//export nox_xxx_netDrawRays_49BDD0
func nox_xxx_netDrawRays_49BDD0(a1 *C.uchar) C.int {
	result := C.int(*memmap.PtrUint32(0x5D4594, 1304308))
	if *memmap.PtrInt32(0x5D4594, 1304308) < 96 {
		if *memmap.PtrUint32(0x5D4594, 1304316) == 0 {
			*memmap.PtrUint32(0x5D4594, 1304316) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("DynamicLightning")))
			*memmap.PtrUint32(0x5D4594, 1304320) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("DynamicChainLightning")))
			*memmap.PtrUint32(0x5D4594, 1304324) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("DynamicEnergyBolt")))
			*memmap.PtrUint32(0x5D4594, 1304348) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("GreenZap")))
			C.dword_5d4594_1304328 = C.uint32_t(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("OrbRay")))
			*memmap.PtrUint32(0x5D4594, 1304332) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("PlasmaRay")))
			*memmap.PtrUint32(0x5D4594, 1304336) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("DrainManaOrb")))
			*memmap.PtrUint32(0x5D4594, 1304340) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("HealOrb")))
			*memmap.PtrUint32(0x5D4594, 1304344) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("CharmOrb")))
		}
		packet := unsafe.Slice((*byte)(unsafe.Pointer(a1)), 9)
		v3 := unsafe.Pointer(&packet[1])
		x0 := int32(binary.LittleEndian.Uint16(packet[1:]))
		y0 := int32(binary.LittleEndian.Uint16(packet[3:]))
		x1 := int32(binary.LittleEndian.Uint16(packet[5:]))
		y1 := int32(binary.LittleEndian.Uint16(packet[7:]))
		v4 := int(x0 + (x1-x0)/2)
		op := packet[0]
		result = C.int(int32(op) - 125)
		v5 := int(y0 + (y1-y0)/2)
		var v20 int
		switch op {
		case 0x7D:
			v20 = int(*memmap.PtrUint32(0x5D4594, 1304332))
		case 0x8C:
			v20 = int(*memmap.PtrUint32(0x5D4594, 1304316))
		case 0x8D:
			v20 = int(*memmap.PtrUint32(0x5D4594, 1304324))
		case 0x8E:
			v20 = int(*memmap.PtrUint32(0x5D4594, 1304320))
		case 0x8F:
			v18 := int8(nox_common_randomIntMinMax_415FF0(6, 12, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 137))
			v20 = int(C.dword_5d4594_1304328)
			if nox_common_randomIntMinMax_415FF0(0, 100, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 140) < 50 {
				v15 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 143)
				v10 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 142)
				C.sub_499490(C.int(*memmap.PtrInt32(0x5D4594, 1304336)), (*C.uint16_t)(v3), C.int(v10), C.int(v15), C.char(v18), 0)
			}
		case 0x90:
			v16 := int8(nox_common_randomIntMinMax_415FF0(6, 12, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 101))
			v20 = int(C.dword_5d4594_1304328)
			if nox_common_randomIntMinMax_415FF0(0, 100, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 104) < 50 {
				v12 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 107)
				v6 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 106)
				C.sub_499490(C.int(*memmap.PtrInt32(0x5D4594, 1304344)), (*C.uint16_t)(v3), C.int(v6), C.int(v12), C.char(v16), 0)
			}
			v19Buf, freeV19 := alloc.New(orbEndpoints{})
			defer freeV19()
			v19Buf.setPacked(binary.LittleEndian.Uint32(packet[5:]), binary.LittleEndian.Uint32(packet[1:]))
			if nox_common_randomIntMinMax_415FF0(0, 100, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 112) < 50 {
				v13 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 115)
				v8 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 114)
				C.sub_499490(C.int(*memmap.PtrInt32(0x5D4594, 1304344)), (*C.uint16_t)(unsafe.Pointer(v19Buf)), C.int(v8), C.int(v13), C.char(v16), 0)
			}
		case 0x91:
			v17 := int8(nox_common_randomIntMinMax_415FF0(6, 12, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 123))
			v20 = int(C.dword_5d4594_1304328)
			if nox_common_randomIntMinMax_415FF0(0, 100, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 126) < 50 {
				v14 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 129)
				v9 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 128)
				C.sub_499490(C.int(*memmap.PtrInt32(0x5D4594, 1304340)), (*C.uint16_t)(v3), C.int(v9), C.int(v14), C.char(v17), 0)
			}
		default:
			return result
		}
		dr := nox_xxx_spriteLoadAdd_45A360_drawable(v20, v4, v5)
		result = C.int(uintptr(unsafe.Pointer(dr)))
		if dr != nil {
			bolt := (*boltData)(unsafe.Pointer(&AsDrawableP(unsafe.Pointer(dr)).Union))
			bolt.Mode = 0
			copy(bolt.Endpoints[:], packet[1:])
			v11 := *memmap.PtrUint32(0x5D4594, 1304308)
			*memmap.PtrUint32(0x5D4594, 1303540+4*uintptr(v11)) = uint32(result)
			*memmap.PtrUint32(0x5D4594, 1304308) = v11 + 1
		}
	}
	return result
}

//export sub_454740
func sub_454740() *C.int {
	wideBuf, freeWide := alloc.New([18]C.wchar2_t{})
	defer freeWide()
	wide := &wideBuf[0]

	v0 := (*server.Settings)(sub_416640())
	w516 := (*nox_window)(intPtr(C.int(C.dword_5d4594_1045516)))
	v1 := nox_xxx_wndGetChildByID_46B0C0(w516, 10136)
	v2 := nox_xxx_sysopGetPass_40A630()
	C.nox_go_window_call_94_278(C.int(uintptr(unsafe.Pointer(v1))), 16414, C.int(uintptr(unsafe.Pointer(v2))), 0)

	if int16(binary.LittleEndian.Uint16(v0.RestrictedPingMind105[:])) != -1 {
		nox_xxx_wnd_46ABB0((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1045584))), 1)
		p568 := intPtr(C.int(*memmap.PtrUint32(0x5D4594, 1045568)))
		(*[10]uint32)(p568)[9] = (*[10]uint32)(p568)[9] | 4
		C.nox_itow(C.int(binary.LittleEndian.Uint16(v0.RestrictedPingMind105[:])), wide, 10)
		C.nox_go_window_call_94_278(C.int(C.dword_5d4594_1045584), 16414, C.int(uintptr(unsafe.Pointer(wideBuf))), 0)
	}
	if int16(binary.LittleEndian.Uint16(v0.RestrictedPingMax107[:])) != -1 {
		nox_xxx_wnd_46ABB0((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1045588))), 1)
		p572 := intPtr(C.int(*memmap.PtrUint32(0x5D4594, 1045572)))
		(*[10]uint32)(p572)[9] = (*[10]uint32)(p572)[9] | 4
		C.nox_itow(C.int(binary.LittleEndian.Uint16(v0.RestrictedPingMax107[:])), wide, 10)
		C.nox_go_window_call_94_278(C.int(C.dword_5d4594_1045588), 16414, C.int(uintptr(unsafe.Pointer(wideBuf))), 0)
	}
	v3 := nox_xxx_wndGetChildByID_46B0C0(w516, 10124)
	if int8(byte(v0.Flags102)) < 0 {
		(*[10]uint32)(unsafe.Pointer(v3))[9] = (*[10]uint32)(unsafe.Pointer(v3))[9] | 4
	}
	if byte(v0.Flags100)&0x20 != 0 {
		nox_xxx_wnd_46ABB0((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1045556))), 1)
		p524 := intPtr(C.int(*memmap.PtrUint32(0x5D4594, 1045524)))
		(*[10]uint32)(p524)[9] = (*[10]uint32)(p524)[9] | 4
	}
	C.nox_go_window_call_94_278(C.int(C.dword_5d4594_1045556), 16414, C.int(uintptr(unsafe.Pointer(&v0.ServerPass78[0]))), 0)
	if sub_4D6F30() != 0 {
		nox_xxx_wnd_46ABB0((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1045520))), 0)
	} else {
		nox_xxx_wnd_46ABB0((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1045520))), 1)
		if byte(v0.Flags100)&0x10 != 0 {
			(*[10]uint32)(intPtr(C.int(C.dword_5d4594_1045520)))[9] = 4
		} else {
			v4 := nox_xxx_wndGetChildByID_46B0C0(w516, 10206)
			nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(v4)), 0)
		}
	}
	v5 := nox_xxx_wndGetChildByID_46B0C0(w516, 10207)
	(*[10]uint32)(unsafe.Pointer(v5))[9] = (*[10]uint32)(unsafe.Pointer(v5))[9] | 4
	C.dword_5d4594_1045596 = C.dword_5d4594_1045528

	v6 := nox_strman_loadString_40F1D0(internCStr("WARRIOR"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\access.c"), 242)
	C.nox_go_window_call_94_278(C.int(C.dword_5d4594_1045552), 16397, C.int(uintptr(unsafe.Pointer(v6))), -1)
	v7 := nox_strman_loadString_40F1D0(internCStr("WIZARD"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\access.c"), 243)
	C.nox_go_window_call_94_278(C.int(C.dword_5d4594_1045552), 16397, C.int(uintptr(unsafe.Pointer(v7))), -1)
	v8 := nox_strman_loadString_40F1D0(internCStr("CONJURER"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\access.c"), 244)
	C.nox_go_window_call_94_278(C.int(C.dword_5d4594_1045552), 16397, C.int(uintptr(unsafe.Pointer(v8))), -1)

	if byte(v0.Flags100)&0x10 != 0 {
		nox_window_set_hidden((*nox_window)(intPtr(C.int(C.dword_5d4594_1045532))), 0)
		nox_window_set_hidden((*nox_window)(intPtr(C.int(C.dword_5d4594_1045528))), 1)
	}
	v9 := byte(v0.Flags100)
	if v9 != 0 {
		v10 := 0
		v11 := (*[9]unsafe.Pointer)(intPtr(C.int(C.dword_5d4594_1045552)))[8]
		arr := (*[13]unsafe.Pointer)(v11)[12]
		if v9&1 != 0 {
			*(*uint32)(arr) = 0
			v10 = 1
			(*[2]uint32)(arr)[1] = 0xFFFFFFFF
		}
		if byte(v0.Flags100)&2 != 0 {
			v10++
			(*[4]uint32)(arr)[v10-1] = 1
			(*[4]uint32)(arr)[v10] = 0xFFFFFFFF
		}
		if byte(v0.Flags100)&4 != 0 {
			(*[4]uint32)(arr)[v10] = 2
			(*[4]uint32)(arr)[v10+1] = 0xFFFFFFFF
		}
	}
	C.nox_itow(C.int(v0.MaxPlayers104), wide, 10)
	C.nox_go_window_call_94_278(C.int(*memmap.PtrInt32(0x5D4594, 1045592)), 16414, C.int(uintptr(unsafe.Pointer(wideBuf))), 0)
	for i := nox_common_playerInfoGetFirst_416EA0(); i != nil; i = nox_common_playerInfoGetNext_416EE0(i) {
		p := unsafe.Pointer(i)
		if AsPlayerP(p).PlayerInd != 31 || !noxflags.HasEngine(noxflags.EngineNoRendering) {
			C.sub_455920((*C.wchar2_t)(unsafe.Pointer(&AsPlayerP(p).NameFinal[0])))
		}
	}
	return C.sub_455800()
}

//export nox_xxx_gui_4AD320
func nox_xxx_gui_4AD320(a1 C.int) C.int {
	v1 := nox_strman_get_lang_code()
	if nox_xxx_guiFontHeightMB_43F320(nil) > 10 {
		v1 = 2
	}
	if C.dword_5d4594_1309812 != 0 {
		return 0
	}
	fname := (*C.char)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, uintptr(173556+4*v1))))
	v3 := nox_new_window_from_file(fname, C.nox_go_ptr_gen_proc_278())
	C.dword_5d4594_1309812 = C.uint32_t(uintptr(unsafe.Pointer(v3)))
	sub_46B120(v3, (*nox_window)(intPtr(a1)))
	C.nox_go_wndSetDrawFn_278(unsafe.Pointer(v3), C.nox_go_ptr_sub_4AD570_278())
	v4 := nox_xxx_wndGetChildByID_46B0C0(v3, 10306)
	if noxflags.HasGame(noxflags.GameFlag(1056)) {
		nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(v4)), 0)
	}
	nox_xxx_wndRetNULL_46A8A0()
	sub_4AD840()
	v9 := nox_xxx_wndGetChildByID_46B0C0(v3, 10319)
	nox_window_set_hidden(v9, 1)
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		v10 := nox_xxx_wndGetChildByID_46B0C0(v3, 10304)
		nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(v10)), 0)
	}
	return C.int(C.dword_5d4594_1309812)
}

//export sub_4AD840
func sub_4AD840() C.int {
	result := C.int(C.dword_5d4594_1309812)
	if C.dword_5d4594_1309812 != 0 {
		w := (*nox_window)(intPtr(C.int(C.dword_5d4594_1309812)))
		if nox_server_doPlayersAutoRespawn_40A5F0() != 0 {
			v1 := nox_xxx_wndGetChildByID_46B0C0(w, 10301)
			(*[10]uint32)(unsafe.Pointer(v1))[9] = (*[10]uint32)(unsafe.Pointer(v1))[9] | 4
			if noxflags.HasGame(noxflags.GameFlag(1024)) {
				nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(v1)), 0)
			}
		}
		if C.nox_server_sendMotd_108752 != 0 {
			v2 := nox_xxx_wndGetChildByID_46B0C0(w, 10302)
			(*[10]uint32)(unsafe.Pointer(v2))[9] = (*[10]uint32)(unsafe.Pointer(v2))[9] | 4
		}
		if C.sub_4D0D70() != 0 {
			v3 := nox_xxx_wndGetChildByID_46B0C0(w, 10304)
			(*[10]uint32)(unsafe.Pointer(v3))[9] = (*[10]uint32)(unsafe.Pointer(v3))[9] | 4
		}
		if C.sub_409F40(2) != 0 {
			v4 := nox_xxx_wndGetChildByID_46B0C0(w, 10305)
			(*[10]uint32)(unsafe.Pointer(v4))[9] = (*[10]uint32)(unsafe.Pointer(v4))[9] | 4
		}
		if C.sub_409F40(0x2000) != 0 {
			v5 := nox_xxx_wndGetChildByID_46B0C0(w, 10306)
			(*[10]uint32)(unsafe.Pointer(v5))[9] = (*[10]uint32)(unsafe.Pointer(v5))[9] | 4
		}
	}
	return result
}

//export sub_4A4A20
func sub_4A4A20(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 != 16389 {
		if a2 != 16391 {
			return 0
		}
		v4 := nox_xxx_wndGetID_46B0A0((*nox_window)(unsafe.Pointer(a3)))
		if v4 >= 601 {
			if v4 <= 603 {
				return 1
			}
			if v4 == 610 {
				if noxflags.HasGame(noxflags.GameFlag(0x2000)) && !noxflags.HasGame(noxflags.GameFlag(4096)) {
					v5 := C.int(0)
					if nox_xxx_isQuest_4D6F50() != 0 || C.sub_4D6F70() != 0 {
						v5 = 1
					}
					sub_4A4B70(v5)
				}
				C.sub_4A4970()
				C.nox_wnd_xxx_1307732.field_13 = (*[0]byte)(C.nox_go_ptr_selcolor_278())
			}
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
		return 1
	}
	v7 := nox_xxx_wndGetID_46B0A0((*nox_window)(unsafe.Pointer(a3)))
	if v7 >= 601 && v7 <= 603 {
		nox_xxx_wnd_46ABB0((*C.nox_window)(intPtr(C.int(*memmap.PtrInt32(0x5D4594, 1307728)))), 1)
		v8 := nox_xxx_wndGetChildByID_46B0C0((*nox_window)(intPtr(C.int(C.dword_5d4594_1307736))), 605)
		cls := uint8(v7 - 89)
		(*[67]uint8)(intPtr(C.int(C.dword_5d4594_1307724)))[66] = cls
		key := (*C.char)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, 170208+4*uintptr(cls))))
		v9 := nox_strman_loadString_40F1D0(key, nil, internCStr("C:\\NoxPost\\src\\client\\shell\\SelClass.c"), 279)
		C.nox_go_window_call_94_278(C.int(uintptr(unsafe.Pointer(v8))), 16385, C.int(uintptr(unsafe.Pointer(v9))), 0)
		*memmap.PtrUint32(0x5D4594, 1307740) = uint32(v7)
	}
	C.nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
	return 1
}

//export sub_4A4B70
func sub_4A4B70(a1 C.int) unsafe.Pointer {
	cls := uint32((*[67]uint8)(intPtr(C.int(C.dword_5d4594_1307724)))[66])
	result := unsafe.Pointer(uintptr(cls))
	v3 := *(*unsafe.Pointer)(memmap.PtrOff(0x587000, 170156+4*uintptr(cls)))
	if *(*uint8)(v3) != 0 {
		v1 := uint8(0)
		for {
			v1++
			result = unsafe.Pointer(uintptr(v1)) //pointeraudit:ignore The native result carries the class row index.
			if unsafe.Slice((*[5]byte)(v3), int(v1)+1)[v1][0] == 0 {
				break
			}
		}
		if v1 != 0 {
			v9 := uint8(nox_common_randomIntMinMax_415FF0(0, int(v1)-1, internCStr("C:\\NoxPost\\src\\client\\shell\\SelClass.c"), 195))
			if (*[67]uint8)(intPtr(C.int(C.dword_5d4594_1307724)))[66] != 0 {
				for v10 := 0; v10 < 5; v10++ {
					C.nox_xxx_clientUpdateButtonRow_45E110(C.int(v10))
					for v6 := 0; v6 < 5; v6++ {
						if a1 == 1 {
							C.nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(2)), 0, C.int(v6))
						} else {
							C.nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(2)), C.int(unsafe.Slice((*[5]byte)(v3), int(v9)+1)[v9][v6]), C.int(v6))
						}
					}
				}
				result = unsafe.Pointer(uintptr(C.nox_xxx_clientUpdateButtonRow_45E110(0)))
			} else {
				C.nox_xxx_clientUpdateButtonRow_45E110(0)
				for v4 := 0; v4 < 5; v4++ {
					if a1 == 1 {
						result = unsafe.Pointer(C.nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(3)), 0, C.int(v4)))
					} else {
						result = unsafe.Pointer(C.nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(3)), C.int(unsafe.Slice((*[5]byte)(v3), int(v9)+1)[v9][v4]), C.int(v4)))
					}
				}
			}
		}
	}
	return result
}

//export nox_xxx_dieArmor_54E170_obj_die
func nox_xxx_dieArmor_54E170_obj_die(a1 C.int) {
	p1 := intPtr(a1)
	v2 := 0
	if nox_strman_get_lang_code() == 0 || nox_strman_get_lang_code() == 1 {
		v3 := nox_xxx_equipClothFindDefByTT_413270(int32(AsObjectP(p1).TypeInd))
		if v3 != nil {
			s := (*C.wchar2_t)((*[3]unsafe.Pointer)(v3)[2])
			n := int(C.nox_wcslen(s))
			v4 := unsafe.Slice((*uint16)(unsafe.Pointer(s)), n)[n-1]
			if v4 == 83 || v4 == 115 {
				v2 = 1
			}
		}
	}
	v5 := C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(p1).InvHolder))))
	var v10 *C.float2
	if v5 != 0 {
		v10 = (*C.float2)(unsafe.Pointer(&AsObjectP(intPtr(v5)).PosVec))
	} else {
		v10 = (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec))
	}
	v6 := AsObjectP(p1).Material
	var v7 *C.wchar2_t
	var v8 int32
	if v6&0x10 != 0 {
		if v2 != 0 {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieMetalPlural"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1536)
		} else {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieMetal"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1538)
		}
		v8 = 806
	} else if v6&8 != 0 {
		if v2 != 0 {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieWoodPlural"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1547)
		} else {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieWood"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1549)
		}
		v8 = 812
	} else if v6&4 != 0 {
		if v2 != 0 {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieHidePlural"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1558)
		} else {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieHide"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1560)
		}
		v8 = 809
	} else if v6&2 != 0 {
		if v2 != 0 {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieClothPlural"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1569)
		} else {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieCloth"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1571)
		}
		v8 = 815
	} else {
		v8 = int32(uintptr(unsafe.Pointer(v10)))
		v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieGeneric"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1579)
	}
	v9 := nox_xxx_itemGetName_4E77E0_obj_util(a1)
	nox_go_netSendLineMessage_278_p(v5, v7, unsafe.Pointer(v9))
	nox_xxx_audCreate_501A30(v8, v10, 0, 0)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

//export nox_xxx_dieWeapon_54E370_obj_die
func nox_xxx_dieWeapon_54E370_obj_die(a1 C.int) {
	p1 := intPtr(a1)
	v1 := C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(p1).InvHolder))))
	var v2 *C.float2
	if v1 != 0 {
		v2 = (*C.float2)(unsafe.Pointer(&AsObjectP(intPtr(v1)).PosVec))
	} else {
		v2 = (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec))
	}
	v3 := AsObjectP(p1).Material
	if v3&0x10 != 0 {
		v7 := nox_xxx_itemGetName_4E77E0_obj_util(a1)
		v4 := nox_strman_loadString_40F1D0(internCStr("WeaponDieMetal"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1626)
		nox_go_netSendLineMessage_278_p(v1, v4, unsafe.Pointer(v7))
		nox_xxx_audCreate_501A30(818, v2, 0, 0)
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		return
	}
	if v3&8 != 0 {
		v8 := nox_xxx_itemGetName_4E77E0_obj_util(a1)
		v5 := nox_strman_loadString_40F1D0(internCStr("WeaponDieWood"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1633)
		nox_go_netSendLineMessage_278_p(v1, v5, unsafe.Pointer(v8))
		nox_xxx_audCreate_501A30(819, v2, 0, 0)
	} else {
		v9 := sub_415B60((*nox_object_t)(p1))
		v6 := nox_strman_loadString_40F1D0(internCStr("WeaponDieGeneric"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1640)
		nox_go_netSendLineMessage_278_p(v1, v6, unsafe.Pointer(v9))
	}
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

//export nox_thing_animate_draw
func nox_thing_animate_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	v2 := (*C.nox_thing_animate_draw_t)(dr.field_76)
	var v3 int32
	switch v2.kind {
	case 0:
		v3 = int32((gameFrame() - uint32(dr.field_79)) / (uint32(v2.frame_dur) + 1))
		v7 := int32(v2.count)
		if v3 >= v7 {
			v3 = v7 - 1
		}
	case 1:
		v3 = int32((gameFrame() - uint32(dr.field_79)) / (uint32(v2.frame_dur) + 1))
		if v3 >= int32(v2.count) {
			nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
			return 0
		}
	case 2:
		if dr.flags30&0x1000000 != 0 {
			v3 = int32((gameFrame() + uint32(dr.field_32)) / (uint32(v2.frame_dur) + 1))
			v4 := int32(v2.count)
			if v3 >= v4 {
				v3 %= v4
			}
		} else if dr.flags28&0x10000000 != 0 {
			if noxflags.HasGame(noxflags.GameFlag(32)) {
				v3 = int32((gameFrame() + uint32(dr.field_32)) / (uint32(v2.frame_dur) + 1))
				v4 := int32(v2.count)
				if v3 >= v4 {
					v3 %= v4
				}
			} else {
				return 1
			}
		} else {
			v3 = 0
		}
	case 3:
		v6 := 2 * int32(v2.count)
		nox_client_drawEnableAlpha_434560(1)
		v3 = int32((gameFrame() - uint32(dr.field_79)) / (uint32(v2.frame_dur) + 1))
		if v3 >= v6 {
			nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
			return 0
		}
		nox_client_drawSetAlpha_434580(C.uchar(int8(-56 - 200*v3/v6)))
		v4 := int32(v2.count)
		if v3 >= v4 {
			v3 %= v4
		}
	case 4:
		v3 = int32(nox_common_randomIntMinMax_415FF0(0, int(v2.count)-1, internCStr("C:\\NoxPost\\src\\Client\\Draw\\animdraw.c"), 24))
	case 5:
		v3 = int32(dr.field_77)
	default:
		return 1
	}
	img := unsafe.Slice((*unsafe.Pointer)(unsafe.Pointer(v2.images)), int(v3)+1)[v3]
	C.nox_xxx_drawObject_4C4770_draw((*C.nox_draw_viewport_t)(unsafe.Pointer(a1)), dr, img)
	if v2.kind == 3 {
		nox_client_drawEnableAlpha_434560(0)
	}
	return 1
}

//export nox_things_animate_state_draw_parse
func nox_things_animate_state_draw_parse(obj *C.nox_thing, f *C.nox_memfile, attrValue *C.char) C.bool {
	data := nativeAlloc[client.AnimateStateDrawData]()
	if data == nil {
		return false
	}
	data.Size = uint32(unsafe.Sizeof(*data))
	defer func() {
		if data != nil {
			for _, state := range data.States {
				C.free(unsafe.Pointer(state.Frames[0]))
			}
			C.free(unsafe.Pointer(data))
		}
	}()
	for {
		cmd := C.nox_memfile_read_u32(f)
		if cmd == 0x454E4420 {
			break
		}
		params := C.nox_memfile_read_u32(f)
		if params&0xE == 0 {
			return false
		}
		n := C.nox_memfile_read_u8(f)
		C.nox_memfile_skip(f, C.int(n))
		n = C.nox_memfile_read_u8(f)
		C.nox_memfile_skip(f, C.int(n))

		var offsetIdx uint32
		if params&2 != 0 {
			offsetIdx = 0
		} else if params&4 != 0 {
			offsetIdx = 1
		} else if params&8 != 0 {
			offsetIdx = 2
		}
		state := &data.States[offsetIdx]
		C.free(unsafe.Pointer(state.Frames[0]))
		state.Frames[0] = nil
		v9 := C.int(uintptr(unsafe.Pointer(state)))
		if C.nox_xxx_loadVectorAnimated_44B8B0(v9, f) == 0 {
			return false
		}
		if C.sub_44BE90(v9, f) == 0 {
			return false
		}
	}
	obj.field_54 = 2
	obj.draw_func = (*[0]byte)(C.nox_go_ptr_anim_state_draw_278())
	obj.field_5c = unsafe.Pointer(data)
	data = nil
	return true
}

func nox_go_sprintf_278_ss(dst *C.char, s1 *C.char, s2 *C.char) C.int {
	return C.int(noxSprintfG(unsafe.Pointer(dst), "%s = %s", s1, s2))
}

func nox_go_swprintf_278_S(dst *C.wchar2_t, s *C.char) C.int {
	return C.int(noxSwprintfG(unsafe.Pointer(dst), "%S", s))
}

func nox_go_swprintf_278_xy(dst *C.wchar2_t, x C.int, y C.int) C.int {
	return C.int(noxSwprintfG(unsafe.Pointer(dst), "X:%d\tY:%d", x, y))
}

func nox_go_swprintf_278_iv(dst *C.wchar2_t, fmt *C.wchar2_t, a1 C.int, a2 unsafe.Pointer) C.int {
	return C.int(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1, a2))
}

func nox_go_swprintf_278_presskey(dst *C.wchar2_t, s1 *C.wchar2_t, s2 C.int) C.int {
	return C.int(noxSwprintfG(unsafe.Pointer(dst), "%s\n'%s'", s1, s2))
}

func nox_go_netSendLineMessage_278_p(a1 C.int, fmt *C.wchar2_t, p unsafe.Pointer) C.int {
	return C.int(nox_xxx_netSendLineMessage_4D9EB0(unsafe.Pointer(uintptr(a1)), fmt, p))
}
