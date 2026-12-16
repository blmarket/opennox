package legacy

/*
#include "GAME2_1.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__draw__staticdraw.h"
#include "client__drawable__drawable.h"
#include "client__gui__window.h"
#include "client__gui__guimeter.h"
#include "client__video__draw_common.h"
#include "common__system__team.h"
#include "client__system__ctrlevnt.h"
#include "input_common.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_8531A0_2572;
extern uint32_t dword_5d4594_1096288;
extern uint32_t dword_5d4594_1096252;
extern uint32_t dword_5d4594_1090276;
extern uint32_t nox_client_gui_flag_1556112;
extern unsigned int nox_client_translucentFrontWalls_805844;
extern uint64_t qword_581450_9512;
extern unsigned int nox_client_highResFloors_154952;
extern unsigned int nox_client_highResFrontWalls_80820;
extern uint32_t nox_xxx_minimap_587000_149232;
extern unsigned int nox_player_netCode_85319C;
extern int nox_win_width;
extern int nox_win_height;
extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_blue_2650684;
extern uint32_t nox_color_black_2650656;
extern nox_window_yyy nox_windows_arr_1093036[7];

void* sub_4106A0(int a1);
int sub_50CB00();
void* sub_50CB10();
uint32_t nox_xxx_wallFlags(int i);

static void g303_call_draw_bottle(void* fn, void* a1, uint32_t a2) {
	((void (*)(void*, uint32_t))fn)(a1, a2);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_471250
func sub_471250(a1 *C.uint32_t) C.int {
	idx := ldU32(unsafe.Pointer(a1), 32)
	v20 := unsafe.Pointer(&C.nox_windows_arr_1093036[idx])
	v1 := v20
	var v18u, v17u C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &v18u, &v17u)
	v18 := int32(v18u)
	v17 := int32(v17u)
	v2 := int32(1)
	if ldI32(v1, 8) >= 1 {
		v15 := int32(1)
		v19 := uint32(C.nox_xxx_bookGet_430B40_get_mouse_prev_seq())
		v6 := ldI32(v1, 8)
		if v6 > 30 {
			v15 = 0
			v2 = 0
		}
		v7 := (v2+61)/v6 - v2
		v8 := 61 - v7
		v22 := float32(0.001)
		v16 := int32(0)
		v21 := float32(float64(v2-v6*((v2+61)/v6)+61) / float64(v6))
		if v6 > 0 {
			q9512 := math.Float64frombits(uint64(C.qword_581450_9512))
			for {
				var v9 uint32
				if v16 >= ldI32(v1, 4) {
					v9 = ldU32(v1, 16)
				} else {
					v9 = ldU32(v1, 12)
				}
				v10 := v8
				v8 -= v7 + v2
				v11 := v7
				if v7 <= 0 {
					v11 = 1
				}
				v12 := float64(v22) + float64(v21)
				v22 = float32(v12)
				if v12 >= q9512 {
					v8--
					v10--
					v11++
					v22 = float32(float64(v22) - q9512)
				}
				C.nox_client_drawSetColor_434460(C.int(v9))
				C.nox_client_drawEnableAlpha_434560(1)
				if v10 < 0 {
					v13 := -v10
					v10 = 0
					v11 -= v13
				}
				if v11 > 0 {
					off := 147905 + 8*int(v10)
					for v11 > 0 {
						if off >= 148393 {
							break
						}
						v14 := memmap.PtrOff(0x587000, uintptr(off))
						if ldU32(v14, 3) != v19 {
							xOff := int32(memmap.Uint8(0x587000, uintptr(off-1)))
							yOff := int32(ldU8(v14, 0))
							w := int32(ldU8(v14, 1))
							C.nox_client_drawRectFilledOpaque_49CE30(C.int(v18+xOff), C.int(v17+yOff), C.int(w), 1)
							stU32(v14, 3, v19)
						}
						off += 8
						v11--
					}
				}
				C.nox_client_drawEnableAlpha_434560(0)
				v16++
				if v16 >= ldI32(v20, 8) {
					break
				}
				v2 = v15
				v1 = v20
			}
		}
		return 1
	}
	C.nox_client_drawSetColor_434460(C.int(ldU32(v1, 12)))
	C.nox_client_drawEnableAlpha_434560(1)
	for off := 147905; off < 148393; off += 8 {
		xOff := int32(memmap.Uint8(0x587000, uintptr(off-1)))
		yOff := int32(memmap.Uint8(0x587000, uintptr(off)))
		w := int32(memmap.Uint8(0x587000, uintptr(off+1)))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(v18+xOff), C.int(v17+yOff), C.int(w), 1)
	}
	C.nox_client_drawEnableAlpha_434560(0)
	return 1
}

//export sub_471450
func sub_471450(a1 *C.uint32_t) C.int {
	wsBuf, freeWs := alloc.Calloc(4, 2)
	defer freeWs()
	idx := ldU32(unsafe.Pointer(a1), 32)
	C.nox_itow(C.int(C.nox_windows_arr_1093036[idx].field_1), (*C.wchar2_t)(wsBuf), 10)
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	var v3 C.int
	C.nox_xxx_drawGetStringSize_43F840(intPtr(C.int(C.dword_5d4594_1096288)), (*C.ushort)(wsBuf), &v3, nil, 0)
	var v4, y C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &v4, &y)
	C.nox_xxx_drawString_43F6E0(intPtr(C.int(C.dword_5d4594_1096288)), (*C.wchar2_t)(wsBuf), C.int(int32(v4)-int32(v3)/2+8), C.int(int32(y)+1))
	return 1
}

//export nox_xxx_guiBottleSlotDrawFn_471A80
func nox_xxx_guiBottleSlotDrawFn_471A80(a1 *C.uint32_t) C.int {
	v1 := int(ldI32(unsafe.Pointer(a1), 32))
	var v8u, yu C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &v8u, &yu)
	v8 := int32(v8u)
	y := int32(yu)
	v2 := uintptr(536 * v1)
	if memmap.Uint16(0x5D4594, 1090312+v2) != 0 {
		v3 := memmap.Uint32(0x5D4594, 1090296+v2)
		if v3 != 0 {
			stU32(intPtr(C.int(v3)), 12, uint32(v8+14))
			v3 = memmap.Uint32(0x5D4594, 1090296+v2)
			stU32(intPtr(C.int(v3)), 16, uint32(y+15))
			v3 = memmap.Uint32(0x5D4594, 1090296+v2)
			fn := intPtr(C.int(ldU32(intPtr(C.int(v3)), 300)))
			C.g303_call_draw_bottle(fn, memmap.PtrOff(0x5D4594, 1091908), C.uint32_t(v3))
		}
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
		v9Buf, freeV9 := alloc.Calloc(8, 2)
		defer freeV9()
		g303_swprintf_d((*C.wchar2_t)(v9Buf), C.int(memmap.Uint16(0x5D4594, 1090312+v2)))
		v4 := C.nox_xxx_guiFontHeightMB_43F320(intPtr(C.int(C.dword_5d4594_1096288)))
		C.nox_xxx_drawString_43F6E0(intPtr(C.int(C.dword_5d4594_1096288)), (*C.wchar2_t)(v9Buf), C.int(v8-2), C.int(y-int32(v4)+10))
	}
	v5 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1090300+v2))
	if v5 != nil {
		v6 := C.nox_xxx_guiFontHeightMB_43F320(intPtr(C.int(C.dword_5d4594_1096288)))
		C.nox_xxx_drawString_43F6E0(intPtr(C.int(C.dword_5d4594_1096288)), v5, C.int(v8-2), C.int(y-int32(v6)+33))
	}
	return 1
}

//export nox_xxx_guiHealthManaTubeProc_472100
func nox_xxx_guiHealthManaTubeProc_472100(a1 C.int, a2 C.int) C.int {
	switch a2 {
	case 7:
		v3 := C.int(0)
		if C.dword_5d4594_1096252 == 1 {
			v3 = 1
		}
		C.dword_5d4594_1096252 = 1 - C.dword_5d4594_1096252
		C.nox_window_set_hidden(C.nox_windows_arr_1093036[2].win, v3)
		if memmap.Uint8(0x85B3FC, 12254) != 0 {
			h3 := C.int(0)
			if C.dword_5d4594_1096252 == 0 {
				h3 = 1
			}
			C.nox_window_set_hidden(C.nox_windows_arr_1093036[3].win, h3)
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(901, 100)
		return 1
	case 8, 12, 16:
		return 0
	default:
		return 1
	}
}

//export nox_xxx_cliPrepareGameplay2_4721D0
func nox_xxx_cliPrepareGameplay2_4721D0() C.int {
	C.nox_xxx_windowDestroyMB_46C4E0((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1090276))))
	C.nox_xxx_windowDestroyMB_46C4E0(C.nox_windows_arr_1093036[2].win)
	if C.nox_windows_arr_1093036[3].win != nil {
		C.nox_xxx_windowDestroyMB_46C4E0(C.nox_windows_arr_1093036[3].win)
	}
	C.nox_xxx_guiHealthManaInit_4714E0()
	C.sub_472310()
	return C.sub_4721A0(C.nox_client_getRenderGUI())
}

//export sub_472280
func sub_472280() *C.wchar2_t {
	result := (*C.wchar2_t)(intPtr(C.int(C.dword_8531A0_2576)))
	if C.dword_8531A0_2576 != 0 {
		v1 := C.sub_42E8E0(38, 1)
		C.nox_wcsncpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1091372)), (*C.wchar2_t)(unsafe.Pointer(v1)), 3)
		*memmap.PtrUint16(0x5D4594, 1091378) = 0
		v2 := C.sub_42E8E0(36, 1)
		C.nox_wcsncpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1090300)), (*C.wchar2_t)(unsafe.Pointer(v2)), 3)
		result = (*C.wchar2_t)(intPtr(C.int(C.dword_8531A0_2576)))
		*memmap.PtrUint16(0x5D4594, 1090306) = 0
		if ldU8(intPtr(C.int(C.dword_8531A0_2576)), 2251) != 0 {
			v3 := C.sub_42E8E0(37, 1)
			result = C.nox_wcsncpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1090836)), (*C.wchar2_t)(unsafe.Pointer(v3)), 3)
			*memmap.PtrUint16(0x5D4594, 1090842) = 0
		}
	}
	return result
}

//export sub_472540
func sub_472540(a1 C.int) C.int {
	var a1a C.int2
	if uint32(a1) == memmap.Uint32(0x852978, 8) {
		C.nox_xxx_getSomeCoods_435670(&a1a)
	} else {
		p := intPtr(a1)
		a1a.field_0 = C.int(ldI32(p, 12))
		a1a.field_4 = C.int(ldI32(p, 16))
	}
	v2 := C.nox_xxx_polygonGetIdxA_421790(&a1a, C.int(memmap.Int32(0x5D4594, 1096312)))
	if v2 != 0 {
		*memmap.PtrUint32(0x5D4594, 1096312) = uint32(v2)
	} else {
		v2 = C.int(memmap.Uint32(0x5D4594, 1096312))
	}
	if v2 != 0 {
		poly := C.nox_xxx_polygonGetByIdx_4214A0(v2)
		return C.int(ldU8(unsafe.Pointer(poly), 130))
	}
	return 1
}

//export nox_xxx_drawMinimap4Sprite_4725C0
func nox_xxx_drawMinimap4Sprite_4725C0(a1 C.int) {
	if !bool(C.nox_client_drawable_testBuff_4356C0((*C.nox_drawable)(intPtr(C.int(memmap.Int32(0x852978, 8)))), 2)) {
		C.sub_437260()
		*memmap.PtrUint32(0x5D4594, 1096316) = uint32(sub_472540(a1))
		nox_xxx_cliDrawMinimap_472600(a1, C.int(memmap.Int32(0x5D4594, 1096316)))
		C.sub_437290()
	}
}

//export nox_xxx_cliDrawMinimap_472600
func nox_xxx_cliDrawMinimap_472600(a1 C.int, a2 C.int) C.int {
	v2 := unsafe.Pointer(C.nox_draw_getViewport_437250())
	if memmap.Uint8(0x5D4594, 1096300) == 0 {
		s1, f1 := alloc.CString("InvisibleWallSet")
		*memmap.PtrUint8(0x5D4594, 1096300) = uint8(C.nox_xxx_wallTileByName_410D60((*C.char)(unsafe.Pointer(s1))))
		f1()
		s2, f2 := alloc.CString("InvisibleBlockingWallSet")
		*memmap.PtrUint8(0x5D4594, 1096301) = uint8(C.nox_xxx_wallTileByName_410D60((*C.char)(unsafe.Pointer(s2))))
		f2()
	}
	C.nox_client_drawEnableAlpha_434560(0)
	C.nox_xxx_wndDraw_49F7F0()
	v3 := int32(C.nox_win_width) / 6
	v4 := int32(C.nox_win_height) - v3
	yTop := v4 / 2
	C.nox_client_copyRect_49F6F0(0, 0, C.nox_win_width, C.nox_win_height)
	v5 := ldI32(v2, 0)
	if v5 <= 0 {
		C.nox_client_drawRectFilledAlpha_49CF10(0, C.int(yTop), C.int(v3), C.int(v3))
	} else {
		C.nox_client_drawSetColor_434460(C.int(C.nox_color_black_2650656))
		if v5 >= v3 {
			C.nox_client_drawRectFilledOpaque_49CE30(0, C.int(yTop), C.int(v3), C.int(v3))
		} else {
			C.nox_client_drawRectFilledOpaque_49CE30(0, C.int(yTop), C.int(v5), C.int(v3))
			C.nox_client_drawRectFilledAlpha_49CF10(C.int(v5), C.int(yTop), C.int(v3-v5), C.int(v3))
		}
	}
	C.nox_client_drawEnableAlpha_434560(1)
	C.nox_client_drawSetColor_434460(C.int(C.nox_color_black_2650656))
	C.nox_client_drawSetAlpha_434580(0x5A)
	C.nox_client_drawRectLines_473510(-1, C.int(yTop-1), C.int(v3+2), C.int(v3+2))
	C.nox_client_drawSetAlpha_434580(0x3C)
	C.nox_client_drawRectLines_473510(-2, C.int(yTop-2), C.int(v3+4), C.int(v3+4))
	C.nox_client_drawSetAlpha_434580(0x28)
	C.nox_client_drawRectLines_473510(-3, C.int(yTop-3), C.int(v3+6), C.int(v3+6))
	C.nox_client_drawEnableAlpha_434560(0)
	C.nox_client_copyRect_49F6F0(0, C.int(yTop), C.int(v3), C.int(v3))

	v6 := int32(C.nox_xxx_minimap_587000_149232)
	v7 := v3 * v6 / 100
	var v84 C.int2
	C.nox_xxx_getSomeCoods_435670(&v84)
	v8 := int32(v84.field_0) - v7/2
	v9 := int32(v84.field_4) - v7/2
	var xLeft C.int2
	xLeft.field_0 = C.int(v8)
	xLeft.field_4 = C.int(v9)
	v81 := v8 / 23
	v77 := (v8 + v7) / 23
	v78 := (v9 + v7) / 23
	v74 := 23 * v81
	v80 := 23 * (v9 / 23)
	for i := v9 / 23; i <= v78; i++ {
		v11 := C.sub_4106A0(C.int(i))
		for v11 != nil {
			skip := false
			v12 := ldU8(v11, 1)
			if v12 == memmap.Uint8(0x5D4594, 1096300) || v12 == memmap.Uint8(0x5D4594, 1096301) {
				skip = true
			} else if ldU8(v11, 8) != 0 && int32(ldU8(v11, 8)) != int32(a2) {
				skip = true
			}
			if !skip {
				v13 := int32(ldU8(v11, 5))
				if v13 < v81 {
					skip = true
				} else if v13 > v77 {
					break
				}
				if !skip {
					v14 := v74 + 23*(v13-v81)
					if (ldU8(v11, 4) & 0x10) != 0 {
						v15 := ldU32(v11, 32)
						if v15 != 0 {
							v15p := intPtr(C.int(v15))
							v69 := 0
							for off := 149244; off < 149276; off += 8 {
								dx := memmap.Int32(0x587000, uintptr(off-4))
								dy := memmap.Int32(0x587000, uintptr(off))
								wx := int32(ldU8(v11, 5))
								wy := int32(ldU8(v11, 6))
								v17 := C.nox_server_getWallAtGrid_410580(C.int(dx+wx), C.int(dy+wy))
								drawDoor := false
								if v17 != nil {
									if ldU32(unsafe.Pointer(v17), 12) != 0 {
										drawDoor = true
									}
								} else {
									v18 := C.nox_server_getWallAtGrid_410580(C.int(dx+wx), C.int(wy))
									if v18 != nil && ldU32(unsafe.Pointer(v18), 12) != 0 {
										drawDoor = true
									} else {
										v19 := C.nox_server_getWallAtGrid_410580(C.int(wx), C.int(dy+wy))
										if v19 != nil && ldU32(unsafe.Pointer(v19), 12) != 0 {
											drawDoor = true
										}
									}
								}
								if drawDoor {
									if v69 < 4 {
										v20 := int32(C.nox_xxx_minimap_587000_149232)
										v21 := uintptr(8 * int(ldU8(v15p, 299)))
										v22 := 100 * (ldI32(v15p, 12) - int32(xLeft.field_0)) / v20
										v85 := 100 * (ldI32(v15p, 16) - int32(xLeft.field_4)) / v20
										v23 := 100 * memmap.Int32(0x587000, 196184+v21) / v20
										v24 := 100 * memmap.Int32(0x587000, 196188+v21) / v20
										C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x85B3FC, 940)))
										C.nox_client_drawAddPoint_49F500(C.int(v22), C.int(yTop+v85))
										C.nox_xxx_rasterPointRel_49F570(C.int(v23), C.int(v24))
										C.nox_client_drawLineFromPoints_49E4B0()
										v8 = int32(xLeft.field_0)
									}
									break
								}
								v69++
							}
						}
						skip = true
					}
					if !skip && (bool(C.nox_common_gameFlags_check_40A5C0(0x10000)) || ldU32(v11, 12) != 0) {
						v26 := int32(C.nox_xxx_minimap_587000_149232)
						var v76 C.int2
						v76.field_0 = C.int(100 * (v14 - v8) / v26)
						v76.field_4 = C.int(yTop + 100*(v80-v9)/v26)
						v27 := ldU8(v11, 4)
						ok := true
						if (v27 & 4) != 0 {
							v28 := ldU8(intPtr(C.int(ldU32(v11, 28))), 21)
							if v28 == 3 || v28 == 2 {
								ok = false
							}
						}
						if ok && (v27&0x20) == 0 {
							C.sub_4730D0(&v76, C.uchar(ldU8(v11, 0)), C.int(2300/v26))
						}
					}
				}
			}
			v11 = intPtr(C.int(ldU32(v11, 24)))
			v9 = int32(xLeft.field_4)
		}
		v80 += 23
	}

	if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_SHOW_AI)) {
		v29 := int32(C.sub_50CB00())
		v30 := C.sub_50CB10()
		if v29 >= 2 {
			C.nox_client_drawSetColor_434460(C.int(C.dword_8531A0_2572))
			for idx := int32(0); idx < v29-1; idx++ {
				p := unsafe.Add(v30, uintptr(idx)*8)
				v32 := int32(C.nox_xxx_minimap_587000_149232)
				x0 := int32(100*(int64(ldF32(p, 0))-int64(v8))) / v32
				y0 := yTop + int32(100*(int64(ldF32(p, 4))-int64(v9)))/v32
				xLeft.field_0 = C.int(x0)
				C.nox_client_drawAddPoint_49F500(C.int(x0), C.int(y0))
				v34 := int32(C.nox_xxx_minimap_587000_149232)
				x1 := int32(100*(int64(ldF32(p, 8))-int64(v8))) / v34
				y1 := yTop + int32(100*(int64(ldF32(p, 12))-int64(v9)))/v34
				xLeft.field_0 = C.int(x1)
				C.nox_client_drawAddPoint_49F500(C.int(x1), C.int(y1))
				C.nox_client_drawLineFromPoints_49E4B0()
			}
		}
		for j := intPtr(C.nox_xxx_minimapFirstMonster_50AAE0()); j != nil; j = intPtr(C.nox_xxx_minimapNextMonster_50AB10()) {
			C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x85B3FC, 940)))
			v37 := int32(C.nox_xxx_minimap_587000_149232)
			xm := int32(100*(int64(ldF32(j, 0))-int64(v8))) / v37
			ym := yTop + int32(100*(int64(ldF32(j, 4))-int64(v9)))/v37
			xLeft.field_0 = C.int(xm)
			C.nox_xxx_minimapDrawPoint_473570(C.int(xm), C.int(ym))
		}
	}

	v73 := 0
	if memmap.Uint32(0x5D4594, 1096304) == 0 {
		s1, f1 := alloc.CString("Crown")
		*memmap.PtrUint32(0x5D4594, 1096304) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(s1))))
		f1()
		s2, f2 := alloc.CString("GameBall")
		*memmap.PtrUint32(0x5D4594, 1096308) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(s2))))
		f2()
	}
	v39 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
	v70 := C.int(uintptr(unsafe.Pointer(v39)))
	if v39 != nil && C.nox_xxx_servObjectHasTeam_419130(v70) != 0 {
		v73 = 1
	}

	for k := unsafe.Pointer(C.nox_xxx_cliFirstMinimapObj_459EB0()); k != nil; k = intPtr(C.nox_xxx_cliNextMinimapObj_459EC0(C.int(uintptr(k)))) {
		kp := k
		v41 := C.nox_xxx_polygonIsPlayerInPolygon_4217B0((*C.int2)(unsafe.Add(kp, 12)), 0)
		if v41 != nil {
			if int32(ldU8(unsafe.Pointer(v41), 130)) != int32(a2) {
				continue
			}
		} else if a2 != 1 {
			continue
		}
		v42 := int32(C.nox_xxx_minimap_587000_149232)
		xLeft.field_0 = C.int(100 * (ldI32(kp, 12) - v8) / v42)
		xLeft.field_4 = C.int(yTop + 100*(ldI32(kp, 16)-v9)/v42)
		var v43 uint32
		if (ldU32(kp, 112)&0x400000) == 0 || (ldU8(kp, 116)&8) == 0 {
			v43 = memmap.Uint32(0x85B3FC, 940)
		} else {
			v43 = uint32(C.nox_color_blue_2650684)
		}
		C.nox_client_drawSetColor_434460(C.int(v43))
		v44 := ldI32(kp, 108)
		if v44 == memmap.Int32(0x5D4594, 1096304) {
			skipCrown := false
			if C.nox_server_teamFirst_418B10() == nil {
				for v45 := C.nox_xxx_cliGetSpritePlayer_45A000(); v45 != nil; v45 = C.sub_45A010(v45) {
					if bool(C.nox_client_drawable_testBuff_4356C0(v45, 30)) {
						skipCrown = true
						break
					}
				}
			}
			if skipCrown {
				continue
			}
			C.nox_client_drawSetColor_434460(C.int(C.dword_8531A0_2572))
			v46 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(ldU32(kp, 128)))
			if v46 != nil {
				v47 := C.nox_xxx_getTeamByID_418AB0(C.int(ldU8(unsafe.Pointer(v46), 4)))
				if v47 != nil {
					v48 := C.nox_xxx_materialGetTeamColor_418D50(v47)
					C.nox_client_drawSetColor_434460(C.int(v48))
				}
			}
			C.sub_473420((*C.uint32_t)(unsafe.Pointer(&xLeft)))
			continue
		}
		if v44 == memmap.Int32(0x5D4594, 1096308) {
			v49 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(ldU32(kp, 128)))
			if v49 != nil && C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(v49)))) != 0 {
				v51 := C.nox_xxx_getTeamByID_418AB0(C.int(ldU8(unsafe.Pointer(v49), 4)))
				if v51 != nil {
					v52 := C.nox_xxx_materialGetTeamColor_418D50(v51)
					C.nox_client_drawSetColor_434460(C.int(v52))
				}
			} else {
				C.nox_client_drawSetColor_434460(C.int(C.nox_color_white_2523948))
			}
			C.nox_video_drawCircleRad3_4734F0(&xLeft.field_0)
			continue
		}
		v53 := ldU32(kp, 112)
		if (v53 & 0x10000000) != 0 {
			if (ldU32(kp, 120) & 0x1000000) != 0 {
				C.nox_client_drawSetColor_434460(C.int(C.nox_color_white_2523948))
				v54 := C.sub_4B9470((**C.char)(intPtr(C.int(ldU32(kp, 436)))))
				v55 := C.nox_xxx_getTeamByID_418AB0(v54)
				if v55 != nil {
					v58 := C.nox_xxx_materialGetTeamColor_418D50(v55)
					C.nox_client_drawSetColor_434460(C.int(v58))
				}
				C.sub_4733B0((*C.uint32_t)(unsafe.Pointer(&xLeft)))
				continue
			}
		} else {
			if (v53 & 4) == 0 {
				C.nox_xxx_minimapDrawPoint_473570(xLeft.field_0, xLeft.field_4)
				continue
			}
			if !bool(C.nox_common_gameFlags_check_40A5C0(32)) {
				if uint32(uintptr(kp)) == memmap.Uint32(0x852978, 8) {
					C.sub_4735C0(xLeft.field_0, xLeft.field_4)
				} else {
					C.nox_xxx_minimapDrawPoint_473570(xLeft.field_0, xLeft.field_4)
				}
				continue
			}
			v56 := C.nox_common_playerInfoGetByID_417040(C.int(ldU32(kp, 128)))
			if v56 != nil && (ldU32(unsafe.Pointer(v56), 4)&1) != 0 {
				C.nox_client_drawSetColor_434460(C.int(C.nox_color_white_2523948))
				v57 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(ldU32(kp, 128)))
				if v57 != nil {
					var teamID C.int = 1
					if ldU8(unsafe.Pointer(v57), 4) == 1 {
						teamID = 2
					}
					v55 := C.nox_xxx_getTeamByID_418AB0(teamID)
					if v55 != nil {
						v58 := C.nox_xxx_materialGetTeamColor_418D50(v55)
						C.nox_client_drawSetColor_434460(C.int(v58))
					}
				}
				C.sub_4733B0((*C.uint32_t)(unsafe.Pointer(&xLeft)))
				continue
			}
		}
	}

	v79 := C.dword_8531A0_2572
	for l := C.nox_xxx_cliGetSpritePlayer_45A000(); l != nil; l = C.sub_45A010(l) {
		lp := unsafe.Pointer(l)
		v60 := bool(C.nox_client_drawable_testBuff_4356C0(l, 30))
		v61 := ldU32(lp, 128)
		v62 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(v61))
		v75 := C.nox_common_playerInfoGetByID_417040(C.int(v61))
		sameTeam := C.int(0)
		if v70 != 0 && v62 != nil && v73 != 0 {
			sameTeam = C.nox_xxx_servCompareTeams_419150(v70, C.int(uintptr(unsafe.Pointer(v62))))
		}
		if sameTeam == 0 {
			if !(v60 || uint32(uintptr(lp)) == memmap.Uint32(0x852978, 8) || (ldU8(intPtr(C.int(C.dword_8531A0_2576)), 3680)&1) != 0) {
				continue
			}
		}
		v63 := C.nox_xxx_polygonIsPlayerInPolygon_4217B0((*C.int2)(unsafe.Add(lp, 12)), 0)
		if (v63 == nil || int32(ldU8(unsafe.Pointer(v63), 130)) == int32(a2)) && v75 != nil && (ldU8(unsafe.Pointer(v75), 3680)&1) != 1 {
			v64 := int32(C.nox_xxx_minimap_587000_149232)
			xLeft.field_0 = C.int(100 * (ldI32(lp, 12) - v8) / v64)
			xLeft.field_4 = C.int(yTop + 100*(ldI32(lp, 16)-v9)/v64)
			if uint32(uintptr(lp)) == memmap.Uint32(0x852978, 8) || sameTeam != 0 {
				C.nox_client_drawSetColor_434460(C.int(v79))
			} else {
				C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x85B3FC, 940)))
			}
			if v60 {
				if v62 != nil {
					v65 := C.nox_xxx_getTeamByID_418AB0(C.int(ldU8(unsafe.Pointer(v62), 4)))
					if v65 != nil {
						v66 := C.nox_xxx_materialGetTeamColor_418D50(v65)
						C.nox_client_drawSetColor_434460(C.int(v66))
					}
				}
				C.sub_473420((*C.uint32_t)(unsafe.Pointer(&xLeft)))
			} else {
				C.nox_xxx_minimapDrawPoint_473570(xLeft.field_0, xLeft.field_4)
			}
		}
	}
	return C.sub_49F860()
}

//export nox_xxx_drawMinimapAndLines_4738E0
func nox_xxx_drawMinimapAndLines_4738E0() C.int {
	if C.nox_client_gui_flag_1556112 == 1 {
		return 1
	}
	if (memmap.Uint8(0x5D4594, 1096424) & 1) != 0 {
		v1 := C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(C.nox_player_netCode_85319C))
		nox_xxx_drawMinimap4Sprite_4725C0(C.int(uintptr(unsafe.Pointer(v1))))
	}
	return C.nox_xxx_drawMessageLines_445530()
}

//export nox_xxx_drawWalls_473C10
func nox_xxx_drawWalls_473C10(vp *C.nox_draw_viewport_t, data unsafe.Pointer) {
	if data == nil {
		return
	}
	a1 := unsafe.Pointer(vp)
	v3 := data
	a4 := C.nox_win_width
	v72 := uint32(0)
	a3 := C.int(0)
	v4 := ldU8(v3, 4)
	if (v4 & 1) == 0 {
		return
	}
	v5 := int32(ldU8(v3, 6))
	v6 := ldI32(a1, 0) + 23*int32(ldU8(v3, 5)) - ldI32(a1, 16)
	v82 := v6
	v7 := ldI32(a1, 4) + 23*v5 - ldI32(a1, 20)
	v74 := memmap.Int32(0x587000, uintptr(149364+4*int(ldU8(v3, 3))))
	v8 := v74
	if v74 == -1 {
		v8 = int32(ldU8(v3, 0))
		v74 = v8
	}
	v84 := v8
	if v8 != 0 {
		if v8 == 1 && (v4&0x40) != 0 {
			v84 = 12
		}
	} else if (v4 & 0x40) != 0 {
		v84 = 11
	}

	if memmap.Uint32(0x587000, 80808) != 0 {
		v9 := uintptr(16 * int(v74))
		v10 := memmap.Int32(0x587000, 85440+v9)
		v11 := memmap.Int32(0x587000, 85448+v9)
		var a1a, a2a C.int2
		a1a.field_4 = C.int(v7 + memmap.Int32(0x587000, 85444+v9))
		v12 := v6 + v10
		a2a.field_4 = C.int(v7 + memmap.Int32(0x587000, 85452+v9))
		v13 := v6 + v11
		a1a.field_0 = C.int(v12)
		a2a.field_0 = C.int(v13)
		var v19 C.int
		if v74 == 7 || v74 == 9 {
			v22 := 0
			if C.sub_4C42A0(&a1a, &a2a, &a3, &a4) != 0 {
				v22 = 1
			} else {
				a3 = a2a.field_0
			}
			v23 := memmap.Int32(0x587000, 85508+v9)
			a1a.field_0 = C.int(v82 + memmap.Int32(0x587000, 85504+v9))
			v24 := v82 + memmap.Int32(0x587000, 85512+v9)
			v25 := memmap.Int32(0x587000, 85516+v9)
			a1a.field_4 = C.int(v7 + v23)
			a2a.field_0 = C.int(v24)
			a2a.field_4 = C.int(v7 + v25)
			if C.sub_4C42A0(&a1a, &a2a, &a3, &a4) != 0 {
				v19 = a3
			} else {
				if v22 == 0 {
					return
				}
				if a4 > a1a.field_0 {
					a4 = a1a.field_0
				}
				v19 = a3
			}
		} else if v74 != 8 && v74 != 10 {
			if C.sub_4C42A0(&a1a, &a2a, &a3, &a4) == 0 {
				return
			}
			v19 = a3
		} else {
			v76 := C.int(v13)
			v75 := C.int(v12)
			v73b := false
			if C.sub_4C42A0(&a1a, &a2a, &v75, &v76) != 0 {
				v73b = v76-v75 >= 3
			}
			v14 := memmap.Int32(0x587000, 85504+v9)
			v15 := memmap.Int32(0x587000, 85516+v9)
			var v80, v81 C.int2
			v80.field_4 = C.int(v7 + memmap.Int32(0x587000, 85508+v9))
			v16 := C.int(v6 + v14)
			v17 := C.int(v6 + memmap.Int32(0x587000, 85512+v9))
			v80.field_0 = v16
			a3 = v16
			v81.field_0 = v17
			a4 = v17
			v81.field_4 = C.int(v7 + v15)
			v18 := C.sub_4C42A0(&v80, &v81, &a3, &a4)
			v19 = a3
			v21 := v18 != 0 && a4-a3 >= 3
			if v73b {
				if v21 {
					if a3 > v75 {
						v19 = v75
						a3 = v75
					}
					if v19 <= v80.field_0 {
						v19 = 0
						a3 = 0
					}
					if a4 < v76 {
						a4 = v76
					}
					if a4 >= v81.field_0 {
						a4 = C.nox_win_width
					}
				} else {
					v19 = v75
					a3 = v75
					a4 = v76
					if v74 != 8 {
						v84 = 1
						if v19 == v80.field_0 {
							v19 = 0
							a3 = 0
						}
					} else {
						v84 = 0
						if v76 == v81.field_0 {
							a4 = C.nox_win_width
						}
					}
				}
			} else {
				if !v21 {
					return
				}
				if v74 != 8 {
					v84 = 14
				} else {
					v84 = 13
				}
				if a4 == v81.field_0 {
					a4 = C.nox_win_width
				}
				if v19 == v80.field_0 {
					v19 = 0
					a3 = 0
				}
			}
		}
		if v19 >= a4 {
			v26 := ldU8(v3, 4)
			stU8(v3, 3, 0)
			stU8(v3, 4, v26&0xFC)
			return
		}
	}

	v27 := ldU8(v3, 4)
	v28 := v27 & 2
	var v29 uint32
	if v28 == 0 {
		v29 = uint32((v27 >> 2) & 2)
	} else {
		skipHighRes := false
		if memmap.Uint32(0x5D4594, 805848) != 0 && C.nox_client_translucentFrontWalls_805844 != 0 {
			if C.nox_client_highResFrontWalls_80820 == 0 && C.nox_client_highResFloors_154952 != 0 {
				v72 |= 4
				skipHighRes = true
			} else {
				v72 = 8
			}
		}
		if !skipHighRes && C.nox_client_highResFrontWalls_80820 == 0 {
			v72 |= 4
		}
		v29 = uint32(v27&8|4) >> 2
	}
	v73 := C.int(v29)
	if v28 != 0 && C.nox_client_translucentFrontWalls_805844 != 0 && (C.nox_xxx_wallFlags(C.int(ldU8(v3, 1)))&4) == 0 {
		v72 |= 2
	} else {
		v72 |= 1
	}

	var v77 C.nox_point
	if memmap.Uint32(0x587000, 80816) != 0 {
		v83Buf, freeV83 := alloc.Calloc(3, 4)
		defer freeV83()
		var v32 unsafe.Pointer
		var v34 unsafe.Pointer
		copyLight := func(p *C.char) unsafe.Pointer {
			up := unsafe.Pointer(p)
			if uintptr(up) != 31 {
				stU32(v83Buf, 0, ldU32(up, 0))
				stU32(v83Buf, 4, ldU32(up, 4))
				stU32(v83Buf, 8, ldU32(up, 8))
				return v83Buf
			}
			return up
		}
		switch v74 {
		case 0, 3:
			v77.x = C.int(23 * int32(ldU8(v3, 5)))
			v77.y = C.int(23 * (int32(ldU8(v3, 6)) + 1))
			v32 = copyLight(C.sub_469920(&v77))
			v77.x += 23
			v77.y -= 23
			v34 = unsafe.Pointer(C.sub_469920(&v77))
		case 1, 4:
			v77.x = C.int(23 * int32(ldU8(v3, 5)))
			v77.y = C.int(23 * int32(ldU8(v3, 6)))
			v32 = copyLight(C.sub_469920(&v77))
			v77.x += 23
			v77.y += 23
			v34 = unsafe.Pointer(C.sub_469920(&v77))
		case 7:
			v77.x = C.int(23 * int32(ldU8(v3, 5)))
			v77.y = C.int(23 * int32(ldU8(v3, 6)))
			v32 = copyLight(C.sub_469920(&v77))
			v77.x += 23
			v34 = unsafe.Pointer(C.sub_469920(&v77))
		case 8:
			v77.x = C.int(23*int32(ldU8(v3, 5)) + 11)
			v77.y = C.int(23*int32(ldU8(v3, 6)) + 11)
			v32 = copyLight(C.sub_469920(&v77))
			v77.x -= 34
			v77.y -= 34
			v34 = unsafe.Pointer(C.sub_469920(&v77))
		case 10:
			v77.x = C.int(23 * int32(ldU8(v3, 5)))
			v77.y = C.int(23 * (int32(ldU8(v3, 6)) + 1))
			v32 = copyLight(C.sub_469920(&v77))
			v77.x += 11
			v77.y -= 11
			v34 = unsafe.Pointer(C.sub_469920(&v77))
		default:
			v77.x = C.int(23 * int32(ldU8(v3, 5)))
			v77.y = C.int(23 * (int32(ldU8(v3, 6)) + 1))
			v32 = copyLight(C.sub_469920(&v77))
			v77.x += 23
			v34 = unsafe.Pointer(C.sub_469920(&v77))
		}
		var v45x, v45y C.int
		C.nox_xxx_getWallDrawOffset_46A3F0(C.int(ldU8(v3, 1)), C.int(v84), C.int(ldU8(v3, 2)), v73, &v45x, &v45y)
		v46 := C.int(v82 + int32(v45x) - 51)
		v47 := C.int(-73 - int32(v45y) + v7)
		C.sub_4345F0(1)
		C.nox_draw_setColorMultAndIntensityRGB_433CD0(C.uchar(ldU8(v32, 0)), C.uchar(ldU8(v32, 4)), C.uchar(ldU8(v32, 8)))
		if (v72 & 2) == 0 {
			v52 := C.nox_xxx_getWallSprite_46A3B0(C.int(ldU8(v3, 1)), C.int(v84), C.int(ldU8(v3, 2)), v73)
			C.nox_xxx_edgeDraw_480EF0(C.int(uintptr(v52)), v46, v47, (*C.int)(v32), (*C.int)(v34), C.nox_win_height, a3, a4, 0, C.int(v72))
		} else if C.sub_47D380(a3, a4) != 0 {
			C.nox_client_drawEnableAlpha_434560(1)
			C.nox_client_drawSetAlpha_434580(0x80)
			hr := C.int(0)
			if C.nox_client_highResFrontWalls_80820 == 0 {
				hr = 1
			}
			C.sub_47D400(hr, C.char(ldI32(a1, 20)))
			v51 := C.nox_xxx_getWallSprite_46A3B0(C.int(ldU8(v3, 1)), C.int(v84), C.int(ldU8(v3, 2)), v73)
			C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(v51), v46, v47)
			C.sub_47D400(0, 0)
			C.nox_client_drawEnableAlpha_434560(0)
		}
	} else {
		v77.x = C.int(23*int32(ldU8(v3, 5)) + 11)
		v77.y = C.int(23*int32(ldU8(v3, 6)) + 11)
		v54 := unsafe.Pointer(C.sub_469920(&v77))
		var v55x, v55y C.int
		C.nox_xxx_getWallDrawOffset_46A3F0(C.int(ldU8(v3, 1)), C.int(v84), C.int(ldU8(v3, 2)), v73, &v55x, &v55y)
		v56 := C.int(v82 + int32(v55x) - 50)
		v57 := C.int(-72 - int32(v55y) + v7)
		C.sub_4345F0(1)
		C.nox_draw_setColorMultAndIntensityRGB_433CD0(C.uchar(ldU8(v54, 0)), C.uchar(ldU8(v54, 4)), C.uchar(ldU8(v54, 8)))
		if (v72 & 2) == 0 {
			if C.sub_47D380(a3, a4) != 0 {
				hr := C.int(0)
				if C.nox_client_highResFrontWalls_80820 == 0 {
					hr = 1
				}
				C.sub_47D400(hr, C.char(ldI32(a1, 20)))
				v61 := C.nox_xxx_getWallSprite_46A3B0(C.int(ldU8(v3, 1)), C.int(v84), C.int(ldU8(v3, 2)), v73)
				C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(v61), v56, v57)
				C.sub_47D400(0, 0)
			}
		} else if C.sub_47D380(a3, a4) != 0 {
			C.nox_client_drawEnableAlpha_434560(1)
			C.nox_client_drawSetAlpha_434580(0x80)
			hr := C.int(0)
			if C.nox_client_highResFrontWalls_80820 == 0 {
				hr = 1
			}
			C.sub_47D400(hr, C.char(ldI32(a1, 20)))
			v51 := C.nox_xxx_getWallSprite_46A3B0(C.int(ldU8(v3, 1)), C.int(v84), C.int(ldU8(v3, 2)), v73)
			C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(v51), v56, v57)
			C.sub_47D400(0, 0)
			C.nox_client_drawEnableAlpha_434560(0)
		}
	}

	C.sub_4345F0(0)
	stU8(v3, 3, 0)
	stU8(v3, 4, ldU8(v3, 4)&0xFC)
	stU32(v3, 12, 1)
}

//export nox_xxx_drawAllMB_475810_draw_B
func nox_xxx_drawAllMB_475810_draw_B(vp *C.nox_draw_viewport_t) C.int {
	if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_FLOOR_RENDERING)) {
		return 0
	}
	var v38 C.float2
	v38.field_0 = C.float(vp.field_6)
	v38.field_4 = C.float(vp.field_7)
	v11 := C.nox_xxx_tileNFromPoint_411160(&v38)
	if v11 == 255 || v11 == -1 {
		return 0
	}
	return 1
}

func g303_swprintf_d(dst *C.wchar2_t, v C.int) C.int {
	return C.int(noxSwprintfG(unsafe.Pointer(dst), "%d", v))
}
