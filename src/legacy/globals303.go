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
#include "GAME3_1.h"
#include "GAME4_1.h"
#include "client__gui__guimeter.h"
#include "client__video__draw_common.h"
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

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type meterSpan303 struct {
	XOff  uint8
	YOff  uint8
	Width uint8
	_     byte
	Seq   uint32
}

var (
	_ = [1]struct{}{}[8-unsafe.Sizeof(meterSpan303{})]
	_ = [1]struct{}{}[4-unsafe.Offsetof(meterSpan303{}.Seq)]
)

//export sub_471250
func sub_471250(a1 *C.uint32_t) C.int {
	idx := uint32(uintptr((*C.nox_window)(unsafe.Pointer(a1)).widget_data))
	v20 := &C.nox_windows_arr_1093036[idx]
	v1 := v20
	var v18u, v17u C.uint
	nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &v18u, &v17u)
	v18 := int32(v18u)
	v17 := int32(v17u)
	v2 := int32(1)
	if int32(v1.field_2) >= 1 {
		v15 := int32(1)
		v19 := uint32(nox_xxx_bookGet_430B40_get_mouse_prev_seq())
		v6 := int32(v1.field_2)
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
				if v16 >= int32(v1.field_1) {
					v9 = uint32(v1.color_2)
				} else {
					v9 = uint32(v1.color_1)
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
				nox_client_drawSetColor_434460(int(v9))
				nox_client_drawEnableAlpha_434560(1)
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
						span := (*meterSpan303)(memmap.PtrOff(0x587000, uintptr(off-1)))
						if span.Seq != v19 {
							xOff := int32(span.XOff)
							yOff := int32(span.YOff)
							w := int32(span.Width)
							nox_client_drawRectFilledOpaque_49CE30(int(v18+xOff), int(v17+yOff), int(w), 1)
							span.Seq = v19
						}
						off += 8
						v11--
					}
				}
				nox_client_drawEnableAlpha_434560(0)
				v16++
				if v16 >= int32(v20.field_2) {
					break
				}
				v2 = v15
				v1 = v20
			}
		}
		return 1
	}
	nox_client_drawSetColor_434460(int(v1.color_1))
	nox_client_drawEnableAlpha_434560(1)
	for off := 147905; off < 148393; off += 8 {
		xOff := int32(memmap.Uint8(0x587000, uintptr(off-1)))
		yOff := int32(memmap.Uint8(0x587000, uintptr(off)))
		w := int32(memmap.Uint8(0x587000, uintptr(off+1)))
		nox_client_drawRectFilledOpaque_49CE30(int(v18+xOff), int(v17+yOff), int(w), 1)
	}
	nox_client_drawEnableAlpha_434560(0)
	return 1
}

//export sub_471450
func sub_471450(a1 *C.uint32_t) C.int {
	wsBuf, freeWs := alloc.New([4]C.wchar2_t{})
	defer freeWs()
	idx := uint32(uintptr((*C.nox_window)(unsafe.Pointer(a1)).widget_data))
	nox_itow(C.int(C.nox_windows_arr_1093036[idx].field_1), &wsBuf[0], 10)
	nox_xxx_drawSetTextColor_434390(int(C.nox_color_white_2523948))
	var v3 C.int
	nox_xxx_drawGetStringSize_43F840(intPtr(C.int(C.dword_5d4594_1096288)), &wsBuf[0], &v3, nil, 0)
	var v4, y C.uint
	nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &v4, &y)
	nox_xxx_drawString_43F6E0(intPtr(C.int(C.dword_5d4594_1096288)), &wsBuf[0], int(int32(v4)-int32(v3)/2+8), int(int32(y)+1))
	return 1
}

//export nox_xxx_guiBottleSlotDrawFn_471A80
func nox_xxx_guiBottleSlotDrawFn_471A80(a1 *C.uint32_t) C.int {
	v1 := int(int32(uintptr((*C.nox_window)(unsafe.Pointer(a1)).widget_data)))
	var v8u, yu C.uint
	nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &v8u, &yu)
	v8 := int32(v8u)
	y := int32(yu)
	v2 := uintptr(536 * v1)
	if memmap.Uint16(0x5D4594, 1090312+v2) != 0 {
		v3 := memmap.Uint32(0x5D4594, 1090296+v2)
		if v3 != 0 {
			AsDrawableP(intPtr(C.int(v3))).PosVec.X = int(v8 + 14)
			v3 = memmap.Uint32(0x5D4594, 1090296+v2)
			AsDrawableP(intPtr(C.int(v3))).PosVec.Y = int(y + 15)
			v3 = memmap.Uint32(0x5D4594, 1090296+v2)
			fn := AsDrawableP(intPtr(C.int(v3))).DrawFuncPtr
			C.g303_call_draw_bottle(fn, memmap.PtrOff(0x5D4594, 1091908), C.uint32_t(v3))
		}
		nox_xxx_drawSetTextColor_434390(int(C.nox_color_white_2523948))
		v9Buf, freeV9 := alloc.New([8]C.wchar2_t{})
		defer freeV9()
		g303_swprintf_d(&v9Buf[0], C.int(memmap.Uint16(0x5D4594, 1090312+v2)))
		v4 := nox_xxx_guiFontHeightMB_43F320(intPtr(C.int(C.dword_5d4594_1096288)))
		nox_xxx_drawString_43F6E0(intPtr(C.int(C.dword_5d4594_1096288)), &v9Buf[0], int(v8-2), int(y-int32(v4)+10))
	}
	v5 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1090300+v2))
	if v5 != nil {
		v6 := nox_xxx_guiFontHeightMB_43F320(intPtr(C.int(C.dword_5d4594_1096288)))
		nox_xxx_drawString_43F6E0(intPtr(C.int(C.dword_5d4594_1096288)), v5, int(v8-2), int(y-int32(v6)+33))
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
		nox_window_set_hidden(C.nox_windows_arr_1093036[2].win, int(v3))
		if memmap.Uint8(0x85B3FC, 12254) != 0 {
			h3 := C.int(0)
			if C.dword_5d4594_1096252 == 0 {
				h3 = 1
			}
			nox_window_set_hidden(C.nox_windows_arr_1093036[3].win, int(h3))
		}
		nox_xxx_clientPlaySoundSpecial_452D80(901, 100)
		return 1
	case 8, 12, 16:
		return 0
	default:
		return 1
	}
}

//export nox_xxx_cliPrepareGameplay2_4721D0
func nox_xxx_cliPrepareGameplay2_4721D0() C.int {
	nox_xxx_windowDestroyMB_46C4E0((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1090276))))
	nox_xxx_windowDestroyMB_46C4E0(C.nox_windows_arr_1093036[2].win)
	if C.nox_windows_arr_1093036[3].win != nil {
		nox_xxx_windowDestroyMB_46C4E0(C.nox_windows_arr_1093036[3].win)
	}
	nox_xxx_guiHealthManaInit_4714E0()
	sub_472310()
	return sub_4721A0(C.int(nox_client_getRenderGUI()))
}

//export sub_472280
func sub_472280() *C.wchar2_t {
	result := (*C.wchar2_t)(intPtr(C.int(C.dword_8531A0_2576)))
	if C.dword_8531A0_2576 != 0 {
		v1 := sub_42E8E0(38, 1)
		nox_wcsncpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1091372)), (*C.wchar2_t)(unsafe.Pointer(v1)), 3)
		*memmap.PtrUint16(0x5D4594, 1091378) = 0
		v2 := sub_42E8E0(36, 1)
		nox_wcsncpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1090300)), (*C.wchar2_t)(unsafe.Pointer(v2)), 3)
		result = (*C.wchar2_t)(intPtr(C.int(C.dword_8531A0_2576)))
		*memmap.PtrUint16(0x5D4594, 1090306) = 0
		if uint8(AsPlayerP(intPtr(C.int(C.dword_8531A0_2576))).PlayerClass()) != 0 {
			v3 := sub_42E8E0(37, 1)
			result = nox_wcsncpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1090836)), (*C.wchar2_t)(unsafe.Pointer(v3)), 3)
			*memmap.PtrUint16(0x5D4594, 1090842) = 0
		}
	}
	return result
}

//export sub_472540
func sub_472540(a1 C.int) C.int {
	var a1a C.int2
	if uint32(a1) == memmap.Uint32(0x852978, 8) {
		nox_xxx_getSomeCoods_435670(&a1a)
	} else {
		p := intPtr(a1)
		a1a.field_0 = C.int(int32(AsDrawableP(p).PosVec.X))
		a1a.field_4 = C.int(int32(AsDrawableP(p).PosVec.Y))
	}
	v2 := nox_xxx_polygonGetIdxA_421790(&a1a, C.int(memmap.Int32(0x5D4594, 1096312)))
	if v2 != 0 {
		*memmap.PtrUint32(0x5D4594, 1096312) = uint32(v2)
	} else {
		v2 = C.int(memmap.Uint32(0x5D4594, 1096312))
	}
	if v2 != 0 {
		poly := nox_xxx_polygonGetByIdx_4214A0(v2)
		return C.int((*mapPolygon)(unsafe.Pointer(poly)).Region)
	}
	return 1
}

//export nox_xxx_drawMinimap4Sprite_4725C0
func nox_xxx_drawMinimap4Sprite_4725C0(a1 C.int) {
	if !bool(nox_client_drawable_testBuff_4356C0((*C.nox_drawable)(intPtr(C.int(memmap.Int32(0x852978, 8)))), 2)) {
		sub_437260()
		*memmap.PtrUint32(0x5D4594, 1096316) = uint32(sub_472540(a1))
		nox_xxx_cliDrawMinimap_472600(a1, C.int(memmap.Int32(0x5D4594, 1096316)))
		sub_437290()
	}
}

//export nox_xxx_cliDrawMinimap_472600
func nox_xxx_cliDrawMinimap_472600(a1 C.int, a2 C.int) C.int {
	v2 := unsafe.Pointer(nox_draw_getViewport_437250())
	if memmap.Uint8(0x5D4594, 1096300) == 0 {
		s1, f1 := alloc.CString("InvisibleWallSet")
		*memmap.PtrUint8(0x5D4594, 1096300) = uint8(nox_xxx_wallTileByName_410D60((*C.char)(unsafe.Pointer(s1))))
		f1()
		s2, f2 := alloc.CString("InvisibleBlockingWallSet")
		*memmap.PtrUint8(0x5D4594, 1096301) = uint8(nox_xxx_wallTileByName_410D60((*C.char)(unsafe.Pointer(s2))))
		f2()
	}
	nox_client_drawEnableAlpha_434560(0)
	nox_xxx_wndDraw_49F7F0()
	v3 := int32(C.nox_win_width) / 6
	v4 := int32(C.nox_win_height) - v3
	yTop := v4 / 2
	nox_client_copyRect_49F6F0(0, 0, C.nox_win_width, C.nox_win_height)
	v5 := *(*int32)(v2)
	if v5 <= 0 {
		nox_client_drawRectFilledAlpha_49CF10(0, int(yTop), int(v3), int(v3))
	} else {
		nox_client_drawSetColor_434460(int(C.nox_color_black_2650656))
		if v5 >= v3 {
			nox_client_drawRectFilledOpaque_49CE30(0, int(yTop), int(v3), int(v3))
		} else {
			nox_client_drawRectFilledOpaque_49CE30(0, int(yTop), int(v5), int(v3))
			nox_client_drawRectFilledAlpha_49CF10(int(v5), int(yTop), int(v3-v5), int(v3))
		}
	}
	nox_client_drawEnableAlpha_434560(1)
	nox_client_drawSetColor_434460(int(C.nox_color_black_2650656))
	nox_client_drawSetAlpha_434580(0x5A)
	nox_client_drawRectLines_473510(-1, C.int(yTop-1), C.int(v3+2), C.int(v3+2))
	nox_client_drawSetAlpha_434580(0x3C)
	nox_client_drawRectLines_473510(-2, C.int(yTop-2), C.int(v3+4), C.int(v3+4))
	nox_client_drawSetAlpha_434580(0x28)
	nox_client_drawRectLines_473510(-3, C.int(yTop-3), C.int(v3+6), C.int(v3+6))
	nox_client_drawEnableAlpha_434560(0)
	nox_client_copyRect_49F6F0(0, C.int(yTop), C.int(v3), C.int(v3))

	v6 := int32(C.nox_xxx_minimap_587000_149232)
	v7 := v3 * v6 / 100
	var v84 C.int2
	nox_xxx_getSomeCoods_435670(&v84)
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
		v11 := sub_4106A0(int(i))
		for v11 != nil {
			skip := false
			v12 := asWallP(v11).Tile1
			if v12 == memmap.Uint8(0x5D4594, 1096300) || v12 == memmap.Uint8(0x5D4594, 1096301) {
				skip = true
			} else if uint8(asWallP(v11).Field8) != 0 && int32(uint8(asWallP(v11).Field8)) != int32(a2) {
				skip = true
			}
			if !skip {
				v13 := int32(asWallP(v11).X5)
				if v13 < v81 {
					skip = true
				} else if v13 > v77 {
					break
				}
				if !skip {
					v14 := v74 + 23*(v13-v81)
					if (uint8(asWallP(v11).Flags4) & 0x10) != 0 {
						v15 := asWallP(v11).Field32
						if v15 != 0 {
							v15p := intPtr(C.int(v15))
							v69 := 0
							for off := 149244; off < 149276; off += 8 {
								dx := memmap.Int32(0x587000, uintptr(off-4))
								dy := memmap.Int32(0x587000, uintptr(off))
								wx := int32(asWallP(v11).X5)
								wy := int32(asWallP(v11).Y6)
								v17 := nox_server_getWallAtGrid_410580(int(dx+wx), int(dy+wy))
								drawDoor := false
								if v17 != nil {
									if asWallP(unsafe.Pointer(v17)).Field12 != 0 {
										drawDoor = true
									}
								} else {
									v18 := nox_server_getWallAtGrid_410580(int(dx+wx), int(wy))
									if v18 != nil && asWallP(unsafe.Pointer(v18)).Field12 != 0 {
										drawDoor = true
									} else {
										v19 := nox_server_getWallAtGrid_410580(int(wx), int(dy+wy))
										if v19 != nil && asWallP(unsafe.Pointer(v19)).Field12 != 0 {
											drawDoor = true
										}
									}
								}
								if drawDoor {
									if v69 < 4 {
										v20 := int32(C.nox_xxx_minimap_587000_149232)
										v21 := uintptr(8 * int(AsDrawableP(v15p).Field_74_4))
										v22 := 100 * (int32(AsDrawableP(v15p).PosVec.X) - int32(xLeft.field_0)) / v20
										v85 := 100 * (int32(AsDrawableP(v15p).PosVec.Y) - int32(xLeft.field_4)) / v20
										v23 := 100 * memmap.Int32(0x587000, 196184+v21) / v20
										v24 := 100 * memmap.Int32(0x587000, 196188+v21) / v20
										nox_client_drawSetColor_434460(int(memmap.Int32(0x85B3FC, 940)))
										nox_client_drawAddPoint_49F500(int(v22), int(yTop+v85))
										nox_xxx_rasterPointRel_49F570(int(v23), int(v24))
										nox_client_drawLineFromPoints_49E4B0()
										v8 = int32(xLeft.field_0)
									}
									break
								}
								v69++
							}
						}
						skip = true
					}
					if !skip && (bool(nox_common_gameFlags_check_40A5C0(0x10000)) || asWallP(v11).Field12 != 0) {
						v26 := int32(C.nox_xxx_minimap_587000_149232)
						var v76 C.int2
						v76.field_0 = C.int(100 * (v14 - v8) / v26)
						v76.field_4 = C.int(yTop + 100*(v80-v9)/v26)
						v27 := uint8(asWallP(v11).Flags4)
						ok := true
						if (v27 & 4) != 0 {
							v28 := (*server.SecretWallData)(asWallP(v11).Data).State
							if v28 == 3 || v28 == 2 {
								ok = false
							}
						}
						if ok && (v27&0x20) == 0 {
							sub_4730D0(&v76, C.uchar(asWallP(v11).Dir0), C.int(2300/v26))
						}
					}
				}
			}
			v11 = intPtr(C.int(uint32(uintptr(unsafe.Pointer(asWallP(v11).NextByY24)))))
			v9 = int32(xLeft.field_4)
		}
		v80 += 23
	}

	if bool(nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_SHOW_AI)) {
		v29 := int32(sub_50CB00())
		v30 := sub_50CB10()
		if v29 >= 2 {
			nox_client_drawSetColor_434460(int(C.dword_8531A0_2572))
			pts := unsafe.Slice((*C.float2)(v30), int(v29))
			for idx := int32(0); idx < v29-1; idx++ {
				v32 := int32(C.nox_xxx_minimap_587000_149232)
				x0 := int32(100*(int64(pts[idx].field_0)-int64(v8))) / v32
				y0 := yTop + int32(100*(int64(pts[idx].field_4)-int64(v9)))/v32
				xLeft.field_0 = C.int(x0)
				nox_client_drawAddPoint_49F500(int(x0), int(y0))
				v34 := int32(C.nox_xxx_minimap_587000_149232)
				x1 := int32(100*(int64(pts[idx+1].field_0)-int64(v8))) / v34
				y1 := yTop + int32(100*(int64(pts[idx+1].field_4)-int64(v9)))/v34
				xLeft.field_0 = C.int(x1)
				nox_client_drawAddPoint_49F500(int(x1), int(y1))
				nox_client_drawLineFromPoints_49E4B0()
			}
		}
		for j := intPtr(nox_xxx_minimapFirstMonster_50AAE0()); j != nil; j = intPtr(nox_xxx_minimapNextMonster_50AB10()) {
			nox_client_drawSetColor_434460(int(memmap.Int32(0x85B3FC, 940)))
			v37 := int32(C.nox_xxx_minimap_587000_149232)
			pt := (*C.float2)(j)
			xm := int32(100*(int64(pt.field_0)-int64(v8))) / v37
			ym := yTop + int32(100*(int64(pt.field_4)-int64(v9)))/v37
			xLeft.field_0 = C.int(xm)
			nox_xxx_minimapDrawPoint_473570(C.int(xm), C.int(ym))
		}
	}

	v73 := 0
	if memmap.Uint32(0x5D4594, 1096304) == 0 {
		s1, f1 := alloc.CString("Crown")
		*memmap.PtrUint32(0x5D4594, 1096304) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(s1))))
		f1()
		s2, f2 := alloc.CString("GameBall")
		*memmap.PtrUint32(0x5D4594, 1096308) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(s2))))
		f2()
	}
	v39 := nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
	v70 := C.int(uintptr(unsafe.Pointer(v39)))
	if v39 != nil && nox_xxx_servObjectHasTeam_419130(v70) != 0 {
		v73 = 1
	}

	for k := unsafe.Pointer(nox_xxx_cliFirstMinimapObj_459EB0()); k != nil; k = intPtr(nox_xxx_cliNextMinimapObj_459EC0(C.int(uintptr(k)))) {
		kp := k
		v41 := nox_xxx_polygonIsPlayerInPolygon_4217B0((*C.int2)(unsafe.Pointer(&asDrawable((*nox_drawable)(kp)).PosVec)), 0)
		if v41 != nil {
			if int32((*mapPolygon)(unsafe.Pointer(v41)).Region) != int32(a2) {
				continue
			}
		} else if a2 != 1 {
			continue
		}
		v42 := int32(C.nox_xxx_minimap_587000_149232)
		xLeft.field_0 = C.int(100 * (int32(AsDrawableP(kp).PosVec.X) - v8) / v42)
		xLeft.field_4 = C.int(yTop + 100*(int32(AsDrawableP(kp).PosVec.Y)-v9)/v42)
		var v43 uint32
		if (uint32(AsDrawableP(kp).ObjClass)&0x400000) == 0 || (uint8(AsDrawableP(kp).ObjSubClass)&8) == 0 {
			v43 = memmap.Uint32(0x85B3FC, 940)
		} else {
			v43 = uint32(C.nox_color_blue_2650684)
		}
		nox_client_drawSetColor_434460(int(v43))
		v44 := int32(AsDrawableP(kp).TypeIDVal)
		if v44 == memmap.Int32(0x5D4594, 1096304) {
			skipCrown := false
			if nox_server_teamFirst_418B10() == nil {
				for v45 := nox_xxx_cliGetSpritePlayer_45A000(); v45 != nil; v45 = sub_45A010(v45) {
					if bool(nox_client_drawable_testBuff_4356C0(v45, 30)) {
						skipCrown = true
						break
					}
				}
			}
			if skipCrown {
				continue
			}
			nox_client_drawSetColor_434460(int(C.dword_8531A0_2572))
			v46 := nox_xxx_objGetTeamByNetCode_418C80(C.int(AsDrawableP(kp).NetCode32))
			if v46 != nil {
				v47 := nox_xxx_getTeamByID_418AB0(int((*server.ObjectTeam)(unsafe.Pointer(v46)).ID))
				if v47 != nil {
					v48 := nox_xxx_materialGetTeamColor_418D50(v47)
					nox_client_drawSetColor_434460(int(v48))
				}
			}
			sub_473420((*C.uint32_t)(unsafe.Pointer(&xLeft)))
			continue
		}
		if v44 == memmap.Int32(0x5D4594, 1096308) {
			v49 := nox_xxx_objGetTeamByNetCode_418C80(C.int(AsDrawableP(kp).NetCode32))
			if v49 != nil && nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(v49)))) != 0 {
				v51 := nox_xxx_getTeamByID_418AB0(int((*server.ObjectTeam)(unsafe.Pointer(v49)).ID))
				if v51 != nil {
					v52 := nox_xxx_materialGetTeamColor_418D50(v51)
					nox_client_drawSetColor_434460(int(v52))
				}
			} else {
				nox_client_drawSetColor_434460(int(C.nox_color_white_2523948))
			}
			nox_video_drawCircleRad3_4734F0(&xLeft.field_0)
			continue
		}
		v53 := uint32(AsDrawableP(kp).ObjClass)
		if (v53 & 0x10000000) != 0 {
			if (uint32(AsDrawableP(kp).ObjFlags) & 0x1000000) != 0 {
				nox_client_drawSetColor_434460(int(C.nox_color_white_2523948))
				v54 := sub_4B9470((**C.char)(intPtr(C.int(AsDrawableP(kp).UnionEffect().Field_109))))
				v55 := nox_xxx_getTeamByID_418AB0(int(v54))
				if v55 != nil {
					v58 := nox_xxx_materialGetTeamColor_418D50(v55)
					nox_client_drawSetColor_434460(int(v58))
				}
				sub_4733B0((*C.uint32_t)(unsafe.Pointer(&xLeft)))
				continue
			}
		} else {
			if (v53 & 4) == 0 {
				nox_xxx_minimapDrawPoint_473570(xLeft.field_0, xLeft.field_4)
				continue
			}
			if !bool(nox_common_gameFlags_check_40A5C0(32)) {
				if uint32(uintptr(kp)) == memmap.Uint32(0x852978, 8) {
					sub_4735C0(xLeft.field_0, xLeft.field_4)
				} else {
					nox_xxx_minimapDrawPoint_473570(xLeft.field_0, xLeft.field_4)
				}
				continue
			}
			v56 := nox_common_playerInfoGetByID_417040(int(AsDrawableP(kp).NetCode32))
			if v56 != nil && (AsPlayerP(unsafe.Pointer(v56)).WeaponEquip&1) != 0 {
				nox_client_drawSetColor_434460(int(C.nox_color_white_2523948))
				v57 := nox_xxx_objGetTeamByNetCode_418C80(C.int(AsDrawableP(kp).NetCode32))
				if v57 != nil {
					var teamID C.int = 1
					if (*server.ObjectTeam)(unsafe.Pointer(v57)).ID == 1 {
						teamID = 2
					}
					v55 := nox_xxx_getTeamByID_418AB0(int(teamID))
					if v55 != nil {
						v58 := nox_xxx_materialGetTeamColor_418D50(v55)
						nox_client_drawSetColor_434460(int(v58))
					}
				}
				sub_4733B0((*C.uint32_t)(unsafe.Pointer(&xLeft)))
				continue
			}
		}
	}

	v79 := C.dword_8531A0_2572
	for l := nox_xxx_cliGetSpritePlayer_45A000(); l != nil; l = sub_45A010(l) {
		lp := unsafe.Pointer(l)
		v60 := bool(nox_client_drawable_testBuff_4356C0(l, 30))
		v61 := AsDrawableP(lp).NetCode32
		v62 := nox_xxx_objGetTeamByNetCode_418C80(C.int(v61))
		v75 := nox_common_playerInfoGetByID_417040(int(v61))
		sameTeam := C.int(0)
		if v70 != 0 && v62 != nil && v73 != 0 {
			sameTeam = nox_xxx_servCompareTeams_419150(v70, C.int(uintptr(unsafe.Pointer(v62))))
		}
		if sameTeam == 0 {
			if !(v60 || uint32(uintptr(lp)) == memmap.Uint32(0x852978, 8) || (uint8(AsPlayerP(intPtr(C.int(C.dword_8531A0_2576))).Field3680)&1) != 0) {
				continue
			}
		}
		v63 := nox_xxx_polygonIsPlayerInPolygon_4217B0((*C.int2)(unsafe.Pointer(&asDrawable((*nox_drawable)(lp)).PosVec)), 0)
		if (v63 == nil || int32((*mapPolygon)(unsafe.Pointer(v63)).Region) == int32(a2)) && v75 != nil && (uint8(AsPlayerP(unsafe.Pointer(v75)).Field3680)&1) != 1 {
			v64 := int32(C.nox_xxx_minimap_587000_149232)
			xLeft.field_0 = C.int(100 * (int32(AsDrawableP(lp).PosVec.X) - v8) / v64)
			xLeft.field_4 = C.int(yTop + 100*(int32(AsDrawableP(lp).PosVec.Y)-v9)/v64)
			if uint32(uintptr(lp)) == memmap.Uint32(0x852978, 8) || sameTeam != 0 {
				nox_client_drawSetColor_434460(int(v79))
			} else {
				nox_client_drawSetColor_434460(int(memmap.Int32(0x85B3FC, 940)))
			}
			if v60 {
				if v62 != nil {
					v65 := nox_xxx_getTeamByID_418AB0(int((*server.ObjectTeam)(unsafe.Pointer(v62)).ID))
					if v65 != nil {
						v66 := nox_xxx_materialGetTeamColor_418D50(v65)
						nox_client_drawSetColor_434460(int(v66))
					}
				}
				sub_473420((*C.uint32_t)(unsafe.Pointer(&xLeft)))
			} else {
				nox_xxx_minimapDrawPoint_473570(xLeft.field_0, xLeft.field_4)
			}
		}
	}
	return sub_49F860()
}

//export nox_xxx_drawMinimapAndLines_4738E0
func nox_xxx_drawMinimapAndLines_4738E0() C.int {
	if C.nox_client_gui_flag_1556112 == 1 {
		return 1
	}
	if (memmap.Uint8(0x5D4594, 1096424) & 1) != 0 {
		v1 := nox_xxx_netSpriteByCodeDynamic_45A6F0(int(C.nox_player_netCode_85319C))
		nox_xxx_drawMinimap4Sprite_4725C0(C.int(uintptr(unsafe.Pointer(v1))))
	}
	return nox_xxx_drawMessageLines_445530()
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
	v4 := uint8(asWallP(v3).Flags4)
	if (v4 & 1) == 0 {
		return
	}
	v5 := int32(asWallP(v3).Y6)
	v6 := int32(asViewportP(a1).Screen.Min.X) + 23*int32(asWallP(v3).X5) - int32(asViewportP(a1).World.Min.X)
	v82 := v6
	v7 := int32(asViewportP(a1).Screen.Min.Y) + 23*v5 - int32(asViewportP(a1).World.Min.Y)
	v74 := memmap.Int32(0x587000, uintptr(149364+4*int(asWallP(v3).Field3)))
	v8 := v74
	if v74 == -1 {
		v8 = int32(asWallP(v3).Dir0)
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
			if sub_4C42A0(&a1a, &a2a, (*int)(unsafe.Pointer(&a3)), (*int)(unsafe.Pointer(&a4))) != 0 {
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
			if sub_4C42A0(&a1a, &a2a, (*int)(unsafe.Pointer(&a3)), (*int)(unsafe.Pointer(&a4))) != 0 {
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
			if sub_4C42A0(&a1a, &a2a, (*int)(unsafe.Pointer(&a3)), (*int)(unsafe.Pointer(&a4))) == 0 {
				return
			}
			v19 = a3
		} else {
			v76 := C.int(v13)
			v75 := C.int(v12)
			v73b := false
			if sub_4C42A0(&a1a, &a2a, (*int)(unsafe.Pointer(&v75)), (*int)(unsafe.Pointer(&v76))) != 0 {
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
			v18 := sub_4C42A0(&v80, &v81, (*int)(unsafe.Pointer(&a3)), (*int)(unsafe.Pointer(&a4)))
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
			asWallP(v3).Field3 = 0
			asWallP(v3).Flags4 &= 0xFC
			return
		}
	}

	v27 := uint8(asWallP(v3).Flags4)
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
	if v28 != 0 && C.nox_client_translucentFrontWalls_805844 != 0 && (nox_xxx_wallFlags(int(asWallP(v3).Tile1))&4) == 0 {
		v72 |= 2
	} else {
		v72 |= 1
	}

	var v77 C.nox_point
	if memmap.Uint32(0x587000, 80816) != 0 {
		light, freeLight := alloc.New(noxrender.RGB{})
		defer freeLight()
		var v32 *noxrender.RGB
		var v34 unsafe.Pointer
		copyLight := func(p *C.char) *noxrender.RGB {
			return snapshotLight(light, (*noxrender.RGB)(unsafe.Pointer(p)))
		}
		switch v74 {
		case 0, 3:
			v77.x = C.int(23 * int32(asWallP(v3).X5))
			v77.y = C.int(23 * (int32(asWallP(v3).Y6) + 1))
			v32 = copyLight(sub_469920(&v77))
			v77.x += 23
			v77.y -= 23
			v34 = unsafe.Pointer(sub_469920(&v77))
		case 1, 4:
			v77.x = C.int(23 * int32(asWallP(v3).X5))
			v77.y = C.int(23 * int32(asWallP(v3).Y6))
			v32 = copyLight(sub_469920(&v77))
			v77.x += 23
			v77.y += 23
			v34 = unsafe.Pointer(sub_469920(&v77))
		case 7:
			v77.x = C.int(23 * int32(asWallP(v3).X5))
			v77.y = C.int(23 * int32(asWallP(v3).Y6))
			v32 = copyLight(sub_469920(&v77))
			v77.x += 23
			v34 = unsafe.Pointer(sub_469920(&v77))
		case 8:
			v77.x = C.int(23*int32(asWallP(v3).X5) + 11)
			v77.y = C.int(23*int32(asWallP(v3).Y6) + 11)
			v32 = copyLight(sub_469920(&v77))
			v77.x -= 34
			v77.y -= 34
			v34 = unsafe.Pointer(sub_469920(&v77))
		case 10:
			v77.x = C.int(23 * int32(asWallP(v3).X5))
			v77.y = C.int(23 * (int32(asWallP(v3).Y6) + 1))
			v32 = copyLight(sub_469920(&v77))
			v77.x += 11
			v77.y -= 11
			v34 = unsafe.Pointer(sub_469920(&v77))
		default:
			v77.x = C.int(23 * int32(asWallP(v3).X5))
			v77.y = C.int(23 * (int32(asWallP(v3).Y6) + 1))
			v32 = copyLight(sub_469920(&v77))
			v77.x += 23
			v34 = unsafe.Pointer(sub_469920(&v77))
		}
		var v45x, v45y C.int
		nox_xxx_getWallDrawOffset_46A3F0(int(asWallP(v3).Tile1), int(v84), int(asWallP(v3).Field2), int(v73), &v45x, &v45y)
		v46 := C.int(v82 + int32(v45x) - 51)
		v47 := C.int(-73 - int32(v45y) + v7)
		sub_4345F0(1)
		nox_draw_setColorMultAndIntensityRGB_433CD0(C.uchar(v32.R), C.uchar(v32.G), C.uchar(v32.B))
		if (v72 & 2) == 0 {
			v52 := nox_xxx_getWallSprite_46A3B0(int(asWallP(v3).Tile1), int(v84), int(asWallP(v3).Field2), int(v73))
			nox_xxx_edgeDraw_480EF0(C.int(uintptr(v52)), v46, v47, (*C.int)(unsafe.Pointer(v32)), (*C.int)(v34), C.nox_win_height, a3, a4, 0, C.int(v72))
		} else if sub_47D380(a3, a4) != 0 {
			nox_client_drawEnableAlpha_434560(1)
			nox_client_drawSetAlpha_434580(0x80)
			hr := C.int(0)
			if C.nox_client_highResFrontWalls_80820 == 0 {
				hr = 1
			}
			sub_47D400(int(hr), C.char(int32(asViewportP(a1).World.Min.Y)))
			v51 := nox_xxx_getWallSprite_46A3B0(int(asWallP(v3).Tile1), int(v84), int(asWallP(v3).Field2), int(v73))
			nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(v51), int(v46), int(v47))
			sub_47D400(0, 0)
			nox_client_drawEnableAlpha_434560(0)
		}
	} else {
		v77.x = C.int(23*int32(asWallP(v3).X5) + 11)
		v77.y = C.int(23*int32(asWallP(v3).Y6) + 11)
		v54 := (*noxrender.RGB)(unsafe.Pointer(sub_469920(&v77)))
		var v55x, v55y C.int
		nox_xxx_getWallDrawOffset_46A3F0(int(asWallP(v3).Tile1), int(v84), int(asWallP(v3).Field2), int(v73), &v55x, &v55y)
		v56 := C.int(v82 + int32(v55x) - 50)
		v57 := C.int(-72 - int32(v55y) + v7)
		sub_4345F0(1)
		nox_draw_setColorMultAndIntensityRGB_433CD0(C.uchar(v54.R), C.uchar(v54.G), C.uchar(v54.B))
		if (v72 & 2) == 0 {
			if sub_47D380(a3, a4) != 0 {
				hr := C.int(0)
				if C.nox_client_highResFrontWalls_80820 == 0 {
					hr = 1
				}
				sub_47D400(int(hr), C.char(int32(asViewportP(a1).World.Min.Y)))
				v61 := nox_xxx_getWallSprite_46A3B0(int(asWallP(v3).Tile1), int(v84), int(asWallP(v3).Field2), int(v73))
				nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(v61), int(v56), int(v57))
				sub_47D400(0, 0)
			}
		} else if sub_47D380(a3, a4) != 0 {
			nox_client_drawEnableAlpha_434560(1)
			nox_client_drawSetAlpha_434580(0x80)
			hr := C.int(0)
			if C.nox_client_highResFrontWalls_80820 == 0 {
				hr = 1
			}
			sub_47D400(int(hr), C.char(int32(asViewportP(a1).World.Min.Y)))
			v51 := nox_xxx_getWallSprite_46A3B0(int(asWallP(v3).Tile1), int(v84), int(asWallP(v3).Field2), int(v73))
			nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(v51), int(v56), int(v57))
			sub_47D400(0, 0)
			nox_client_drawEnableAlpha_434560(0)
		}
	}

	sub_4345F0(0)
	asWallP(v3).Field3 = 0
	asWallP(v3).Flags4 &= 0xFC
	asWallP(v3).Field12 = 1
}

//export nox_xxx_drawAllMB_475810_draw_B
func nox_xxx_drawAllMB_475810_draw_B(vp *C.nox_draw_viewport_t) C.int {
	if bool(nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_FLOOR_RENDERING)) {
		return 0
	}
	var v38 C.float2
	v38.field_0 = C.float(vp.field_6)
	v38.field_4 = C.float(vp.field_7)
	v11 := nox_xxx_tileNFromPoint_411160(&v38)
	if v11 == 255 || v11 == -1 {
		return 0
	}
	return 1
}

func g303_swprintf_d(dst *C.wchar2_t, v C.int) C.int {
	return C.int(noxSwprintfG(unsafe.Pointer(dst), "%d", v))
}

// The next light lookup may reuse the same storage.
func snapshotLight(dst, src *noxrender.RGB) *noxrender.RGB {
	if uintptr(unsafe.Pointer(src)) == 31 {
		return src
	}
	*dst = *src
	return dst
}
